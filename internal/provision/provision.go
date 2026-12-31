// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Package provision gives ha-airlock its own Home Assistant user.
//
// On the first start it creates the user through the Supervisor's proxy,
// logs in as that user once, directly at Core, and keeps the refresh token
// that login yields. The password it set is never stored. On every later
// start it finds the stored credential and only checks that Core still
// accepts it.
//
// It creates exactly one user and takes no input from an MCP client. It
// never touches a user it did not create: if a user with its username
// exists and no credential is stored, it stops; so does a user with its
// name and no login, which is what a start that stopped after creating the
// user leaves.
//
// Creating the user is a write like any other (ADR 0012): it is announced
// in the audit log, with the parameters the user is created with, before
// the first command that changes Home Assistant is sent, and the record
// after it is its outcome. A refusal before that command — the proxy cannot
// be reached, a user of its name exists — is one record, since nothing was
// written. The notification that follows a creation is not announced, nor
// is the one that tells the owner which user stopped the start (ADR 0041).
package provision

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
	"unicode/utf8"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/datafile"
	"github.com/SukramJ/ha-airlock/internal/hacore"
	"github.com/SukramJ/ha-airlock/internal/supervisor"
)

const (
	// Username is the login name of the user ha-airlock creates for itself.
	Username = "ha-airlock"
	// displayName is what Home Assistant shows for that user.
	displayName = "ha-airlock"
	// adminGroup is Core's group of administrators. The diagnostic commands
	// and event subscriptions ha-airlock needs require it.
	adminGroup = "system-admin"

	eventProvisioning = "provisioning"
	// decisionBootstrap is the decision of every provisioning record: the
	// user is created on the first start, before any rule of the owner
	// exists to decide it.
	decisionBootstrap = "bootstrap"
)

// UserExistsNotice is the id of the notification that tells the owner which
// user stops the start. A server that starts takes it away: its user exists
// by then, created or restored with a backup.
const UserExistsNotice = "ha_airlock_user_exists"

// Appender is what provisioning needs of the audit log. *audit.Log is one.
type Appender interface {
	Append(ctx context.Context, entry audit.Entry) (audit.Receipt, error)
}

// ErrUserExists reports a Home Assistant user with ha-airlock's username for
// which no credential is stored. ha-airlock did not create it, or lost what
// it created; either way it does not take the user over.
var ErrUserExists = errors.New("a home assistant user named " + Username + " exists, but no credential for it is stored")

// ErrNoAuditLog reports a Config without an audit log. Provisioning creates
// an administrator; it does not do so unrecorded.
var ErrNoAuditLog = errors.New("provision: no audit log to record the user in")

// ErrCredentialRefused reports a stored credential that Core no longer
// accepts.
var ErrCredentialRefused = errors.New("home assistant refused the stored credential")

// Credential is what ha-airlock keeps to act as its user.
type Credential struct {
	UserID       string `json:"user_id"`
	RefreshToken string `json:"refresh_token"`
	// ClientID is the client the refresh token was issued to; Core accepts
	// the token only together with it.
	ClientID string `json:"client_id"`
}

// Config is what provisioning needs.
type Config struct {
	// Supervisor is the way to the Supervisor's API, whose proxy to Core
	// acts as the Supervisor's own user.
	Supervisor supervisor.API
	// CoreURL is Core's own base URL, without a trailing slash.
	CoreURL string
	// CredentialPath is the file the credential is kept in.
	CredentialPath string
	// Audit records the creation of the user: its intent before, its
	// outcome after.
	Audit  Appender
	Logger *slog.Logger
	// timeout replaces provisionTimeout in tests.
	timeout time.Duration
}

const (
	// provisionTimeout bounds the creation of the user: a Home Assistant
	// that stops answering ends the start, and the Supervisor's log says
	// why, rather than holding it without a page.
	provisionTimeout = 2 * time.Minute
	// removalTimeout bounds the removal of a user after a start that failed.
	// It runs on after a stop, so it is shorter than the ten seconds the
	// Supervisor gives an App to stop (ATTR_TIMEOUT,
	// supervisor/apps/validate.py:575 @82c2aeb).
	removalTimeout = 8 * time.Second
)

// Ensure returns the credential of ha-airlock's user, creating the user if
// this is the first start. created reports whether it did.
func Ensure(ctx context.Context, cfg Config) (cred Credential, created bool, err error) {
	if cfg.Audit == nil {
		return Credential{}, false, ErrNoAuditLog
	}
	// A write killed between its temp file and the rename left the temp
	// file, which holds the refresh token. Removing it is safe because
	// Ensure runs under the data directory's lock (ADR 0014).
	if err := datafile.Sweep(cfg.CredentialPath, credentialTemp); err != nil {
		return Credential{}, false, fmt.Errorf("remove leftover credential files: %w", err)
	}
	core := newCoreAuth(cfg.CoreURL)

	cred, err = loadCredential(cfg.CredentialPath)
	switch {
	case err == nil:
		if _, err := core.accessToken(ctx, cred); err != nil {
			return Credential{}, false, err
		}
		return cred, false, nil
	case !errors.Is(err, os.ErrNotExist):
		return Credential{}, false, err
	}

	within, cancel := context.WithTimeout(ctx, cmp.Or(cfg.timeout, provisionTimeout))
	defer cancel()
	cred, err = provisionUser(within, cfg, core)
	if err != nil {
		return Credential{}, false, err
	}
	notify(ctx, cfg, core, cred)
	return cred, true, nil
}

// provisionUser checks that the user can be created, announces it, creates
// it and records the outcome. Every return leaves the audit log in one of
// three states: one record of a refusal before anything was written; an
// intent and its outcome; or, when the log refused the outcome, an intent
// that the next start closes as unknown.
func provisionUser(ctx context.Context, cfg Config, core *coreAuth) (Credential, error) {
	proxy, err := dialProxy(ctx, cfg)
	if err != nil {
		return Credential{}, refused(ctx, cfg.Audit, err)
	}
	defer func() { _ = proxy.Close() }()
	leftover, err := findExistingUser(ctx, proxy)
	if err != nil {
		return Credential{}, refused(ctx, cfg.Audit, err)
	}
	if leftover != nil {
		refusal := leftover.err()
		// refused returns the refusal itself once the log took it, and
		// joins the log's error to it otherwise: without the record, nothing
		// more is sent to Home Assistant.
		if err := refused(ctx, cfg.Audit, refusal); err != refusal { //nolint:errorlint // identity, not a match
			return Credential{}, err
		}
		tellOwner(ctx, cfg, proxy, *leftover)
		return Credential{}, refusal
	}

	user := newUser()
	arguments, err := json.Marshal(announcedUser{userParams: user, Username: Username})
	if err != nil {
		return Credential{}, fmt.Errorf("provision: encode the user: %w", err)
	}
	receipt, err := cfg.Audit.Append(ctx, audit.Entry{
		Event: eventProvisioning, Decision: decisionBootstrap,
		Phase: audit.PhaseIntent, Arguments: arguments,
	})
	if err != nil {
		// The log did not take the announcement: nothing is sent.
		return Credential{}, fmt.Errorf("provision: announce the user: %w", err)
	}

	start := time.Now()
	cred, err := create(ctx, cfg, core, proxy, user)
	outcome := audit.Entry{
		Event: eventProvisioning, Decision: decisionBootstrap, Intent: receipt.Seq,
		Result: resultOf(cred, err), DurationMS: time.Since(start).Milliseconds(),
	}
	// The outcome is written even when the start was interrupted: a user may
	// exist by now, and the log must say what became of it.
	if _, auditErr := cfg.Audit.Append(context.WithoutCancel(ctx), outcome); auditErr != nil {
		// The user and the credential, if made, stay: removing them would be
		// a second write the log cannot take either. The intent stays open
		// and the next start closes it as unknown.
		return Credential{}, errors.Join(err, fmt.Errorf("provision: record the outcome in the audit log: %w", auditErr))
	}
	if err != nil {
		return Credential{}, err
	}
	return cred, nil
}

// refused records a provisioning that stopped before anything was written
// to Home Assistant, as one record without a phase, and returns its error.
// It is recorded also when the start was stopped or ran out of time.
func refused(ctx context.Context, log Appender, provisionErr error) error {
	entry := audit.Entry{Event: eventProvisioning, Decision: decisionBootstrap, Result: resultOf(Credential{}, provisionErr)}
	if _, err := log.Append(context.WithoutCancel(ctx), entry); err != nil {
		return errors.Join(provisionErr, fmt.Errorf("provision: record in the audit log: %w", err))
	}
	return provisionErr
}

// resultOf is the result a provisioning record carries.
func resultOf(cred Credential, provisionErr error) string {
	if provisionErr != nil {
		return bounded("failed: " + provisionErr.Error())
	}
	return "created home assistant user " + cred.UserID
}

// maxResult bounds a record's result, as the gate bounds a tool call's: an
// error can carry Home Assistant's text, and an outcome too large for a
// line of the log would leave its intent open.
const maxResult = 64 << 10

func bounded(result string) string {
	if len(result) <= maxResult {
		return result
	}
	const marker = " … (cut)"
	cut := maxResult - len(marker)
	for cut > 0 && !utf8.RuneStart(result[cut]) {
		cut--
	}
	return result[:cut] + marker
}

// create makes the user, logs in as it and stores the credential. A user it
// created is removed again if any later step fails, so that a failed start
// does not leave a user behind that the next start would refuse to touch;
// the error says whether the removal succeeded.
func create(ctx context.Context, cfg Config, core *coreAuth, proxy *hacore.Conn, user userParams) (Credential, error) {
	userID, err := createUser(ctx, proxy, user)
	if err != nil {
		return Credential{}, err
	}
	cred, err := finish(ctx, cfg, core, proxy, userID)
	if err != nil {
		if delErr := removeUser(ctx, cfg, userID); delErr != nil {
			return Credential{}, fmt.Errorf("%w; the user %s it created was NOT removed: %w", err, userID, delErr)
		}
		return Credential{}, fmt.Errorf("%w; the user %s it created was removed", err, userID)
	}
	return cred, nil
}

// finish is everything after the user exists.
func finish(ctx context.Context, cfg Config, core *coreAuth, proxy *hacore.Conn, userID string) (Credential, error) {
	password, err := randomPassword()
	if err != nil {
		return Credential{}, err
	}
	setPassword := struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
		Password string `json:"password"`
	}{UserID: userID, Username: Username, Password: password}
	if err := proxy.Call(ctx, "config/auth_provider/homeassistant/create", setPassword, nil); err != nil {
		return Credential{}, fmt.Errorf("provision: give the user a login: %w", err)
	}

	cred, err := core.login(ctx, Username, password)
	if err != nil {
		return Credential{}, err
	}
	cred.UserID = userID
	if err := storeCredential(cfg.CredentialPath, cred); err != nil {
		return Credential{}, err
	}
	return cred, nil
}

// existingUser is a user that stops the start: it holds ha-airlock's
// username, or ha-airlock's name and no login.
type existingUser struct {
	ID string
	// NoLogin is the second case: a start that stopped after creating the
	// user and before giving it a login leaves one.
	NoLogin bool
	// Protected is a user Core does not delete: the owner or a system user
	// (homeassistant/components/config/auth.py:61-77 @4bd327bcfb7).
	Protected bool
}

func (u existingUser) err() error {
	if u.NoLogin {
		return fmt.Errorf("%w: the user %q has no login, as a start that stopped after creating it leaves one", ErrUserExists, u.ID)
	}
	return fmt.Errorf("%w: the user %q holds the login", ErrUserExists, u.ID)
}

// findExistingUser finds a user with ha-airlock's username, or a user with
// its name and no login. Core lists a user's username from its
// homeassistant credential and null without one
// (homeassistant/components/config/auth.py:169-183 @7cabde12812), and that
// credential is added by a second command after the user is created
// (config/auth_provider_homeassistant.py:77-82): a start that stopped
// between the two leaves a user of ha-airlock's name with a null username,
// and creating another would leave a second administrator nobody uses.
func findExistingUser(ctx context.Context, proxy *hacore.Conn) (*existingUser, error) {
	var users []struct {
		ID              string  `json:"id"`
		Name            string  `json:"name"`
		Username        *string `json:"username"`
		IsOwner         bool    `json:"is_owner"`
		SystemGenerated bool    `json:"system_generated"`
	}
	if err := proxy.Call(ctx, "config/auth/list", nil, &users); err != nil {
		return nil, fmt.Errorf("provision: list users: %w", err)
	}
	for _, u := range users {
		holdsLogin := u.Username != nil && *u.Username == Username
		noLogin := u.Username == nil && u.Name == displayName
		if holdsLogin || noLogin {
			return &existingUser{ID: u.ID, NoLogin: noLogin, Protected: u.IsOwner || u.SystemGenerated}, nil
		}
	}
	return nil, nil
}

// tellOwner leaves a notification in Home Assistant that names the user
// that stopped the start and what the owner can do. The sidebar page is
// not served at this point; without it the reason is only in the App's log.
// It goes through the proxy, which acts as the Supervisor's user: the
// second and last use of the proxy besides creating the user (ADR 0041).
// It changes nothing that acts, so a failure is logged and the refusal
// stays as it is. It is bounded in time and ends with the start.
func tellOwner(ctx context.Context, cfg Config, proxy *hacore.Conn, u existingUser) {
	ctx, cancel := context.WithTimeout(ctx, noticeTimeout)
	defer cancel()
	notification := serviceCall{Domain: "persistent_notification", Service: "create", ServiceData: map[string]string{
		"title": "ha-airlock cannot start", "message": leftoverText(u), "notification_id": UserExistsNotice,
	}}
	if err := proxy.Call(ctx, "call_service", notification, nil); err != nil {
		cfg.Logger.WarnContext(ctx, "the owner could not be told in home assistant which user stops the start", slog.Any("error", err))
	}
}

// noticeTimeout bounds telling the owner: of a leftover user, or of the new
// one.
const noticeTimeout = 15 * time.Second

// leftoverText is the notification's message. It is markdown in Home
// Assistant's frontend, so the user's id enters it only in the form Core
// gives ids (uuid4().hex, homeassistant/auth/models.py:63 @4bd327bcfb7).
func leftoverText(u existingUser) string {
	user := "A Home Assistant user"
	if isCoreID(u.ID) {
		user += " (id `" + u.ID + "`)"
	}
	var text string
	if u.NoLogin {
		text = user + " is named \"" + displayName + "\" and has no login: a start of ha-airlock stopped after creating it. "
	} else {
		text = user + " holds the login \"" + Username + "\", and ha-airlock has no credential for it: " +
			"ha-airlock did not create it, or its data was removed, for example when the App was uninstalled. "
	}
	text += "ha-airlock does not take a user over, so it does not start.\n\n"
	if u.Protected {
		// Core deletes neither the owner nor a system user, changes no
		// system user (homeassistant/components/config/auth.py:61-77,
		// :136-143 @4bd327bcfb7), and lets only the owner change a username
		// (config/auth_provider_homeassistant.py:223).
		text += "Home Assistant does not delete this user, because it is the owner or a system user. "
		if u.NoLogin {
			return text + "If it is the owner, give it another name under Settings > People, then start the App again."
		}
		return text + "If it is the owner, give it another username, then start the App again."
	}
	return text + "Delete this user under Settings > People > Users, then start the App again. " +
		"If a backup of the App holds its data, restoring that backup brings ha-airlock's credential back instead."
}

// isCoreID reports whether id has the form of Core's ids: 32 lowercase hex
// digits.
func isCoreID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// userParams are the parameters of config/auth/create.
type userParams struct {
	Name      string   `json:"name"`
	GroupIDs  []string `json:"group_ids"`
	LocalOnly bool     `json:"local_only"`
}

// announcedUser is what the intent of the creation carries: the parameters
// as they are sent, and the username the login gets after it.
type announcedUser struct {
	userParams
	Username string `json:"username"`
}

func newUser() userParams {
	return userParams{Name: displayName, GroupIDs: []string{adminGroup}, LocalOnly: true}
}

func createUser(ctx context.Context, proxy *hacore.Conn, params userParams) (string, error) {
	var result struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := proxy.Call(ctx, "config/auth/create", params, &result); err != nil {
		return "", fmt.Errorf("provision: create user: %w", err)
	}
	if result.User.ID == "" {
		return "", errors.New("provision: create user: home assistant returned no user id")
	}
	return result.User.ID, nil
}

// removeUser deletes the user a failed start created. What failed may have
// been the start's context or its connection, so it uses neither: it has a
// time of its own, also after a stop, and a new connection.
func removeUser(ctx context.Context, cfg Config, userID string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), removalTimeout)
	defer cancel()
	proxy, err := dialProxy(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = proxy.Close() }()
	return deleteUser(ctx, proxy, userID)
}

// dialProxy connects to Core through the Supervisor's proxy.
func dialProxy(ctx context.Context, cfg Config) (*hacore.Conn, error) {
	proxy, err := hacore.DialVia(ctx, cfg.Supervisor.NetDial(), cfg.Supervisor.WebSocketURL("/core/websocket"), cfg.Supervisor.Token)
	if err != nil {
		return nil, fmt.Errorf("provision: %w", err)
	}
	return proxy, nil
}

func deleteUser(ctx context.Context, proxy *hacore.Conn, userID string) error {
	params := struct {
		UserID string `json:"user_id"`
	}{UserID: userID}
	if err := proxy.Call(ctx, "config/auth/delete", params, nil); err != nil {
		return fmt.Errorf("provision: delete user: %w", err)
	}
	return nil
}

// notify tells the owner, inside Home Assistant and as the new user, that
// the user was created. The user and its credential exist at this point, so
// a failure here is logged and does not undo them.
//
// It is not announced in the audit log: the user's creation is on record
// before it, and the notification changes nothing that acts.
func notify(ctx context.Context, cfg Config, core *coreAuth, cred Credential) {
	ctx, cancel := context.WithTimeout(ctx, noticeTimeout)
	defer cancel()
	err := func() error {
		token, err := core.accessToken(ctx, cred)
		if err != nil {
			return err
		}
		conn, err := hacore.Dial(ctx, core.webSocketURL(), token)
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()

		const text = "ha-airlock created the Home Assistant user \"" + displayName +
			"\" for itself. Everything ha-airlock does in Home Assistant is done as this user."
		logbook := serviceCall{Domain: "logbook", Service: "log", ServiceData: map[string]string{
			"name": displayName, "message": text,
		}}
		if err := conn.Call(ctx, "call_service", logbook, nil); err != nil {
			return fmt.Errorf("logbook entry: %w", err)
		}
		notification := serviceCall{Domain: "persistent_notification", Service: "create", ServiceData: map[string]string{
			"title": "ha-airlock", "message": text, "notification_id": "ha_airlock_provisioned",
		}}
		if err := conn.Call(ctx, "call_service", notification, nil); err != nil {
			return fmt.Errorf("notification: %w", err)
		}
		return nil
	}()
	if err != nil {
		cfg.Logger.WarnContext(ctx, "the owner could not be told of the new user in home assistant", slog.Any("error", err))
	}
}

// serviceCall is the body of Core's call_service command.
type serviceCall struct {
	Domain      string            `json:"domain"`
	Service     string            `json:"service"`
	ServiceData map[string]string `json:"service_data"`
}

// randomPassword returns 32 random bytes in URL-safe base64.
func randomPassword() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("provision: generate password: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func loadCredential(path string) (Credential, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the path is the operator's configuration, not client input
	if err != nil {
		return Credential{}, fmt.Errorf("read credential: %w", err)
	}
	var cred Credential
	if err := json.Unmarshal(data, &cred); err != nil {
		return Credential{}, fmt.Errorf("read credential: %w", err)
	}
	if cred.UserID == "" || cred.RefreshToken == "" || cred.ClientID == "" {
		return Credential{}, errors.New("read credential: the file is incomplete")
	}
	return cred, nil
}

// credentialTemp is the pattern of the credential's temp file.
const credentialTemp = ".credential-*" //nolint:gosec // a file name pattern, not a credential

// storeCredential writes the credential so that the file is either complete
// or absent, and readable by its owner only.
func storeCredential(path string, cred Credential) error {
	data, err := json.Marshal(cred) //nolint:gosec // storing the refresh token is this function's purpose; the file is 0600
	if err != nil {
		return fmt.Errorf("store credential: %w", err)
	}
	if err := datafile.Write(path, credentialTemp, data); err != nil {
		return fmt.Errorf("store credential: %w", err)
	}
	return nil
}
