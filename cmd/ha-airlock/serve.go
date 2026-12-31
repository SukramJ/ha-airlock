// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SukramJ/ha-airlock/internal/approval"
	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/build"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/changes"
	"github.com/SukramJ/ha-airlock/internal/confinement"
	"github.com/SukramJ/ha-airlock/internal/dashmodes"
	"github.com/SukramJ/ha-airlock/internal/gate"
	"github.com/SukramJ/ha-airlock/internal/hafiles"
	"github.com/SukramJ/ha-airlock/internal/halt"
	"github.com/SukramJ/ha-airlock/internal/lineage"
	"github.com/SukramJ/ha-airlock/internal/mcpserver"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/panel"
	"github.com/SukramJ/ha-airlock/internal/prefs"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/redact"
	"github.com/SukramJ/ha-airlock/internal/resolve"
	"github.com/SukramJ/ha-airlock/internal/restored"
	"github.com/SukramJ/ha-airlock/internal/rules"
	"github.com/SukramJ/ha-airlock/internal/rulestore"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
	"github.com/SukramJ/ha-airlock/internal/supervisor"
	"github.com/SukramJ/ha-airlock/internal/watch"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// toolTimeout bounds one tool's work in Home Assistant.
const toolTimeout = 30 * time.Second

// timeout is the environment's tool timeout, toolTimeout where none is set.
func (e *environment) timeout() time.Duration {
	if e.toolTimeout > 0 {
		return e.toolTimeout
	}
	return toolTimeout
}

// readTimeout is how long a request may take to arrive, headers and body. The
// largest body the server takes, 1 MiB, then needs 35 KB a second. net/http
// ends it with the body, so it cuts neither a held call nor a long answer.
const readTimeout = 30 * time.Second

// arrival is the environment's read timeout, readTimeout where none is set.
func (e *environment) arrival() time.Duration {
	if e.readTimeout > 0 {
		return e.readTimeout
	}
	return readTimeout
}

// holdFor is how long a call that waits for the owner is held on the line.
// A client gives a tool call a time of its own: Claude Code 2.1.358 left
// after 60 s, measured on 2026-12-29, which is also the default of the
// TypeScript SDK (DEFAULT_REQUEST_TIMEOUT_MSEC, 1.32.3). What is left of it
// is for the call to run after the approval.
const holdFor = 45 * time.Second

// shutdownGrace is how long a stop waits for the requests in flight, and
// then once more for those it cut. Both fit into the ten seconds the
// Supervisor gives an App without a timeout of its own before it kills
// it (supervisor@0097bc7 supervisor/apps/validate.py:558,
// supervisor/docker/interface.py:573-574); config.yaml sets none.
const shutdownGrace = 4 * time.Second

// grace is the environment's shutdown grace, shutdownGrace where none is
// set.
func (e *environment) grace() time.Duration {
	if e.shutdownGrace > 0 {
		return e.shutdownGrace
	}
	return shutdownGrace
}

// listener opens a listening socket: env.listen where set, the network's
// own otherwise.
func (e *environment) listener(ctx context.Context, network, addr string) (net.Listener, error) {
	if e.listen != nil {
		return e.listen(ctx, network, addr)
	}
	return (&net.ListenConfig{}).Listen(ctx, network, addr)
}

// roomEvery is how often the audit log's size and the free space beside it
// are looked at: not with every record, since a look asks the filesystem.
const roomEvery = 15 * time.Minute

// room looks at the room the audit log takes and has left, and returns what
// it found with what goes on looking until its context ends.
func (e *environment) room(ctx context.Context, auditLog *audit.Log, logger *slog.Logger) (room *panel.Room, goOn func(context.Context)) {
	free := e.freeSpace
	if free == nil {
		free = audit.FreeSpace
	}
	dir := e.dataDir
	room = panel.NewRoom(auditLog, func() (uint64, error) { return free(dir) }, logger)
	room.Look(ctx)
	every := cmp.Or(e.roomEvery, roomEvery)
	return room, func(ctx context.Context) { repeat(ctx, every, room.Look) }
}

// sweepEvery is how often expired approvals are looked for.
const sweepEvery = 20 * time.Second

// approvalNoticeID is the one notification ha-airlock keeps in Home
// Assistant while an approval is waiting; openedNoticeID the one it keeps
// while a change in Home Assistant opened an entity that no administrator
// has acknowledged; sessionNoticeID the one it keeps from the opening of a
// work session until its review.
const (
	approvalNoticeID = "ha_airlock_approval"
	openedNoticeID   = "ha_airlock_opened"
	sessionNoticeID  = "ha_airlock_session"
)

// changeLog is the journal of changes as the sidebar page uses it: the
// list comes from the journal, and an undo or a forget goes through the
// gate.
type changeLog struct {
	journal *changes.Journal
	gate    *gate.Gate
}

func (c changeLog) List() []changes.Change { return c.journal.List() }

func (c changeLog) CheckUndo(ctx context.Context, ids []string) map[string]gate.UndoCheck {
	return c.gate.CheckUndo(ctx, ids)
}

func (c changeLog) UndoReport(ctx context.Context, id string, by changes.Admin) ([]string, error) {
	return c.gate.UndoReport(ctx, id, by)
}

func (c changeLog) Forget(ctx context.Context, id string, by changes.Admin) ([]string, error) {
	return c.gate.Forget(ctx, id, by)
}

// approvalNotice returns what tells the owner, in Home Assistant, that an
// approval is waiting, and takes the notice away when none is. The notice
// names neither the action nor the application, and carries no button: an
// approval is given in the ha-airlock page and nowhere else.
func approvalNotice(core catalog.Core, logger *slog.Logger) approval.Notify {
	return notice(core, logger, approvalNoticeID,
		"An action is waiting for your approval. Open ha-airlock in Home Assistant to see it.")
}

// openedNotice returns what tells the owner, in Home Assistant, that a
// change there opened an entity to an application, and takes the notice
// away when none is pending. Like the approval notice it names nothing:
// which entity, which application and which rule are shown in the page.
func openedNotice(core catalog.Core, logger *slog.Logger) func(context.Context, bool) {
	return notice(core, logger, openedNoticeID,
		"A change in Home Assistant gave an application access to more. Open ha-airlock in Home Assistant to see it.")
}

// notice returns what keeps one persistent notification of the fixed id in
// Home Assistant while shown is true, and dismisses it otherwise.
func notice(core catalog.Core, logger *slog.Logger, id, message string) func(context.Context, bool) {
	send := sendNotice(core, logger, id, message)
	// The notice is sent even if the request that caused it has ended.
	return func(ctx context.Context, shown bool) { send(context.WithoutCancel(ctx), shown) }
}

// sendNotice is notice for a caller that sends again where it failed: it
// reports whether Home Assistant took the notice, and ends with ctx.
func sendNotice(core catalog.Core, logger *slog.Logger, id, message string) func(context.Context, bool) bool {
	type call struct {
		Domain      string            `json:"domain"`
		Service     string            `json:"service"`
		ServiceData map[string]string `json:"service_data"`
	}
	return func(ctx context.Context, shown bool) bool {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		c := call{Domain: "persistent_notification", Service: "dismiss", ServiceData: map[string]string{"notification_id": id}}
		if shown {
			c.Service = "create"
			c.ServiceData["title"] = "ha-airlock"
			c.ServiceData["message"] = message
		}
		var answer json.RawMessage
		if err := core.Call(ctx, "call_service", c, &answer); err != nil {
			// Without the notice the page still shows what it points at.
			logger.WarnContext(ctx, "a notice could not be updated in home assistant",
				slog.String("notice", id), slog.Bool("shown", shown), slog.Any("error", err))
			return false
		}
		return true
	}
}

// options are what the owner sets in the App's configuration.
type options struct {
	// PublicURL is the HTTPS address under which the owner's reverse proxy
	// serves ha-airlock.
	PublicURL string `json:"public_url"`
}

// loadOptions reads the options file the Supervisor writes. An App that
// was never configured has none.
func loadOptions(path string) (options, error) {
	var opts options
	data, err := os.ReadFile(path) //nolint:gosec // a fixed file in the App's data directory
	if errors.Is(err, os.ErrNotExist) {
		return opts, nil
	}
	if err != nil {
		return opts, fmt.Errorf("read options: %w", err)
	}
	if err := json.Unmarshal(data, &opts); err != nil {
		return opts, fmt.Errorf("read options: %w", err)
	}
	opts.PublicURL = strings.TrimRight(strings.TrimSpace(opts.PublicURL), "/")
	return opts, nil
}

// publicHost returns the host of a usable public URL: HTTPS, no path, no
// query. Anything else gives an error that says what is wrong.
func publicHost(publicURL string) (string, error) {
	u, err := url.Parse(publicURL)
	switch {
	case publicURL == "":
		return "", errors.New("public_url is not set")
	case err != nil || u.Host == "":
		return "", errors.New("public_url is not a URL")
	case u.Scheme != "https":
		return "", errors.New("public_url must be an https URL")
	case u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil:
		return "", errors.New("public_url must be a bare origin, without path, query or user")
	}
	return u.Host, nil
}

// startNotices returns how the process is confined, and what the page tells of
// the start: leftover policy files and a missing confinement, logged as well.
func startNotices(ctx context.Context, env environment, slug string, logger *slog.Logger) (confinement.State, []panel.Notice) {
	confined, unconfined := readConfinement(ctx, env, slug, logger)
	notices := append(policyFiles(env.configDir, env.dataDir), unconfined...)
	for _, notice := range notices {
		logger.WarnContext(ctx, notice.English())
	}
	return confined, notices
}

// readConfinement reads the process's AppArmor label, logs it, and returns
// a notice unless it is the App's own profile, named after slug, in
// enforce mode (ADR 0038).
func readConfinement(ctx context.Context, env environment, slug string, logger *slog.Logger) (confinement.State, []panel.Notice) {
	confined := confinement.Read(env.confinementFiles, slug)
	logger.InfoContext(ctx, "confinement read", slog.String("label", confined.Label), slog.Bool("enforced", confined.Enforced))
	if confined.Enforced {
		return confined, nil
	}
	return confined, []panel.Notice{{Key: panel.KeyNoticeNotConfined, Params: map[string]string{"label": cmp.Or(confined.Label, "unknown")}}}
}

// policyFiles returns a notice for each policy file an earlier version
// read. The owner's rules decide now (ADR 0007); a policy file is not
// migrated and not read, and the owner is told so rather than left to
// think it still holds.
func policyFiles(configDir, dataDir string) []panel.Notice {
	var notices []panel.Notice
	for _, path := range []string{filepath.Join(configDir, "policy.json"), filepath.Join(dataDir, "policy.json")} {
		if _, err := os.Stat(path); err == nil {
			notices = append(notices, panel.Notice{Key: panel.KeyNoticePolicyFile, Params: map[string]string{"path": path}})
		}
	}
	return notices
}

// runServe is the server: it makes sure ha-airlock has its Home Assistant
// user, then serves the sidebar page to the Supervisor and, if a public URL
// is configured, the authorization server and the MCP endpoint.
func runServe(ctx context.Context, env environment, logger *slog.Logger) int {
	if !env.supervisorAPI.Reachable() {
		logger.ErrorContext(ctx, "neither SUPERVISOR_SOCKET nor SUPERVISOR_TOKEN is set; the server runs inside the App container")
		return exitUsage
	}
	app, err := newApp(ctx, env, logger)
	if errors.Is(err, audit.ErrInUse) {
		logger.ErrorContext(ctx, "cannot start: the audit log is in use by another ha-airlock process on this data directory",
			slog.Any("error", err))
		return exitFailed
	}
	if errors.Is(err, audit.ErrNewer) {
		logger.ErrorContext(ctx, "cannot start: the audit log was written by a newer ha-airlock; install that version again, "+
			"or move the log aside, audit.jsonl and the folder audit, to start a new one", slog.Any("error", err))
		return exitFailed
	}
	if err != nil {
		logger.ErrorContext(ctx, "cannot start", slog.Any("error", err))
		return exitFailed
	}
	defer app.close()
	if err := app.serve(ctx, env); err != nil {
		logger.ErrorContext(ctx, "server stopped with an error", slog.Any("error", err))
		return exitFailed
	}
	return exitOK
}

// app is everything the server is made of, built in one place.
type app struct {
	logger *slog.Logger
	audit  *audit.Log
	// dataDir is the data directory, whose backup snapshot a stop removes.
	dataDir string
	// started is set once the server is built. From then on every end but a
	// kill removes the snapshot, a listener that fails included: a backup
	// that still copies when the container is gone loses the App whatever is
	// left, as its post hook finds none, and the next backup of the stopped
	// App would hold an instant older than its files. A start that fails before leaves it, as
	// a start does (ADR 0047, decision 6).
	started bool
	ingress http.Handler
	// peers are the addresses the Supervisor connects to ingress from.
	peers []netip.Addr
	// public is nil when no usable public URL is configured.
	public http.Handler
	// watchRoom looks at the audit log's room until its context ends.
	watchRoom func(context.Context)
	// sweep lets what has expired be noticed while nothing else happens.
	sweep func(context.Context)
	// watch watches Home Assistant's registries until its ctx ends.
	watch func(context.Context)
	// tellSessions keeps the notice of the work session until its ctx ends.
	tellSessions func(context.Context)
	// requests is the context of everything a client started: the HTTP
	// requests' base context and, through mcpserver, every tool call. cut
	// ends it; shutdown calls cut when it closes the connections.
	requests context.Context
	cut      context.CancelFunc
	// serving ends when a stop begins, before requests does: the calls held
	// for the owner's decision are answered then, and do not use up the
	// grace of the calls that run (ADR 0056). stopping ends it.
	serving  context.Context
	stopping context.CancelFunc
	// files is Home Assistant's configuration folder, nil where it is
	// not mounted.
	files *hafiles.Root
}

// close ends the server's hold on the data directory. A snapshot a
// backup's post hook did not remove is removed first, under the lock
// (ADR 0047): left, a backup taken while the App is stopped would hold it,
// and its restore would put back an instant older than the files.
func (a *app) close() {
	a.stopping()
	a.cut()
	if a.started {
		if err := snapshot.Remove(a.dataDir); err != nil {
			a.logger.Error("the backup snapshot is not removed", slog.Any("error", err))
		}
	}
	_ = a.audit.Close()
	if a.files != nil {
		_ = a.files.Close()
	}
}

// openFiles opens Home Assistant's configuration folder at dir, mounted
// read-only by the map homeassistant_config (ADR 0020). Without it the
// server runs on and every file tool refuses: the start-up says why. Before
// every read the helper at helper searches the folder for a secrets.yaml
// that includes other files: the App's AppArmor profile lets only the
// helper read one. Without a helper every read refuses.
func openFiles(ctx context.Context, dir, helper string, logger *slog.Logger) *hafiles.Root {
	if dir == "" {
		logger.WarnContext(ctx, "no file is read: no folder of Home Assistant's configuration is named")
		return nil
	}
	var scan hafiles.Scanner
	if helper != "" {
		scan = hafiles.Helper(helper)
	} else {
		logger.WarnContext(ctx, "no file is read: no helper to search for a secrets.yaml is named")
	}
	root, err := hafiles.Open(dir, scan)
	if err != nil {
		logger.WarnContext(ctx, "no file is read: Home Assistant's configuration folder is not mounted", slog.String("folder", dir), slog.Any("reason", err))
		return nil
	}
	logger.InfoContext(ctx, "Home Assistant's configuration folder is mounted, read-only", slog.String("folder", dir))
	return root
}

// state is what the server keeps in the App's data directory beside the
// audit log.
type state struct {
	grants   *oauth.Store
	halt     *halt.Switch
	journal  *changes.Journal
	rules    *rulestore.Store
	prefs    *prefs.Store
	lineage  *lineage.Lineage
	modes    *dashmodes.Modes
	restores *restored.Restores
	sessions *worksession.Store
}

// openState opens the grants, the kill switch, the journal of changes, the
// owner's rules, what each administrator chose for the page, the record of
// each entity id's lineage and the work session, which a start ends.
func openState(ctx context.Context, env environment, auditLog *audit.Log, logger *slog.Logger) (state, error) {
	var st state
	var err error
	if st.restores, err = restored.Open(ctx, auditLog); err != nil {
		return state{}, err
	}
	if st.grants, err = oauth.Open(ctx, filepath.Join(env.dataDir, grantsFile), auditLog); err != nil {
		return state{}, err
	}
	if st.halt, err = halt.Open(ctx, filepath.Join(env.dataDir, "halted"), auditLog); err != nil {
		return state{}, err
	}
	if st.journal, err = changes.Open(filepath.Join(env.dataDir, changesFile), env.now); err != nil {
		return state{}, err
	}
	if st.rules, err = openRules(ctx, env.dataDir, auditLog, logger); err != nil {
		return state{}, err
	}
	if st.prefs, err = prefs.Open(filepath.Join(env.dataDir, "preferences.json")); err != nil {
		return state{}, err
	}
	if st.lineage, err = openLineage(ctx, env, auditLog, st.restores, logger); err != nil {
		return state{}, err
	}
	if st.modes, err = openModes(ctx, env, auditLog, logger); err != nil {
		return state{}, err
	}
	clock := env.sessionClock
	if clock == nil {
		clock = worksession.SystemClock()
	}
	if st.sessions, err = worksession.Load(ctx, auditLog, clock); err != nil {
		return state{}, err
	}
	return st, nil
}

// openModes opens the record of the url_paths Core lists in YAML (ADR
// 0048). A record begun anew is recorded in the audit log with the
// reason: until the watcher has read Core's list, the dashboard tools
// refuse.
func openModes(ctx context.Context, env environment, auditLog *audit.Log, logger *slog.Logger) (*dashmodes.Modes, error) {
	m, reason, err := dashmodes.Open(filepath.Join(env.dataDir, "dashboard-modes.json"))
	if err != nil {
		return nil, err
	}
	if reason == "" {
		return m, nil
	}
	message, _ := redact.String(reason)
	logger.InfoContext(ctx, "the record of the dashboards' modes is begun", slog.String("reason", message))
	if _, err := auditLog.Append(ctx, audit.Entry{Event: "dashboard_modes", Result: message}); err != nil {
		return nil, fmt.Errorf("record the begun modes: %w", err)
	}
	return m, nil
}

// openLineage opens the record of when each entity id was first observed
// and last removed (ADR 0036). A record begun anew, at the first start or
// in place of one that could not be read, is recorded in the audit log
// with the reason: from then on is all it knows.
func openLineage(ctx context.Context, env environment, auditLog *audit.Log, restores *restored.Restores, logger *slog.Logger) (*lineage.Lineage, error) {
	l, reason, err := lineage.Open(filepath.Join(env.dataDir, "entity-lineage.json"), env.now(), restores.Times(), restores.LogBegun())
	if err != nil {
		return nil, err
	}
	if reason == "" {
		return l, nil
	}
	message, _ := redact.String(reason)
	logger.InfoContext(ctx, "the record of entity ids is begun", slog.String("reason", message))
	if _, err := auditLog.Append(ctx, audit.Entry{Event: "entity_lineage", Result: message}); err != nil {
		return nil, fmt.Errorf("record the begun lineage: %w", err)
	}
	return l, nil
}

// openRules opens the owner's rules. Rules that are not the ones last
// recorded are not an error: the server starts, refuses every tool call,
// and says so here and on the sidebar page.
func openRules(ctx context.Context, dataDir string, log *audit.Log, logger *slog.Logger) (*rulestore.Store, error) {
	ruleSet, err := rulestore.Open(ctx, filepath.Join(dataDir, "rules.json"), log)
	if err != nil {
		return nil, err
	}
	if _, err := ruleSet.Current(); err != nil {
		logger.ErrorContext(ctx, "every tool call is refused until an administrator accepts or resets the rules", slog.Any("reason", err))
	}
	return ruleSet, nil
}

// closeLeftOpen closes, as unknown, what a process before this one
// announced and never closed, before anything else is written or served,
// so that the file itself says the write did not finish (ADR 0012).
func closeLeftOpen(ctx context.Context, auditLog *audit.Log, logger *slog.Logger) error {
	closed, err := auditLog.CloseLeftOpen(ctx)
	if err != nil {
		return fmt.Errorf("close the intents left open: %w", err)
	}
	for _, seq := range closed {
		logger.WarnContext(ctx, "a write announced before this start has no known outcome", slog.Uint64("intent", seq))
	}
	return nil
}

// unconfirmLeftOpen notes as unconfirmed every change in the journal
// whose intent the audit log holds closed as unknown and that was never
// settled as failed: it may have been made, so it stays standing and
// undoable, never read as made (ADR 0016, decision 9). It reads every
// intent closed as unknown, not only those closeLeftOpen closed now, so
// that a start that failed after closing them is made good by the next.
func unconfirmLeftOpen(ctx context.Context, auditLog *audit.Log, journal *changes.Journal, logger *slog.Logger) error {
	noted, err := journal.UnconfirmUnknown(ctx, auditLog.ClosedUnknown(), "the server stopped before the outcome was recorded")
	if err != nil {
		return fmt.Errorf("note the changes whose outcome is unknown: %w", err)
	}
	for _, id := range noted {
		logger.WarnContext(ctx, "a change made before this start has no known outcome; it is kept as unconfirmed", slog.String("change", id))
	}
	return nil
}

// newApp builds the server from its parts. This is the composition root:
// the only place where the gate is given its rules and its audit log, and
// the only place where a handler is given a listener's trust.
//
// The audit log's lock is the data directory's lock (ADR 0014): nothing in
// the data directory is opened, written or swept above audit.Open, so a
// second process on the same directory stops there and touches nothing.
func newApp(ctx context.Context, env environment, logger *slog.Logger) (*app, error) {
	logger.InfoContext(ctx, "the supervisor is reached", slog.String("way", env.supervisorAPI.Way()))
	coreURL, err := supervisor.CoreURL(ctx, env.supervisorAPI, env.coreHost)
	if err != nil {
		return nil, fmt.Errorf("learn where Core listens: %w", err)
	}
	auditLog, err := openAudit(ctx, env, logger)
	if err != nil {
		return nil, fmt.Errorf("open the audit log: %w", err)
	}
	// Requests run on their own context, so that a stop lets them finish
	// rather than cancelling them.
	requests, cut := context.WithCancel(context.WithoutCancel(ctx))
	serving, stopping := context.WithCancel(requests)
	a := &app{logger: logger, audit: auditLog, dataDir: env.dataDir, requests: requests, cut: cut, serving: serving, stopping: stopping}
	defer func() {
		if !a.started {
			a.close()
		}
	}()

	if err := closeLeftOpen(ctx, auditLog, logger); err != nil {
		return nil, err
	}

	cred, created, err := provision.Ensure(ctx, provision.Config{
		Supervisor:     env.supervisorAPI,
		CoreURL:        coreURL,
		CredentialPath: filepath.Join(env.dataDir, "core-credential.json"),
		Audit:          auditLog,
		Logger:         logger,
	})
	if err != nil {
		return nil, fmt.Errorf("provision the Home Assistant user: %w", err)
	}
	logger.InfoContext(ctx, "home assistant user is ready", slog.String("user_id", cred.UserID), slog.Bool("created", created))

	// Without the App's slug its own entities cannot be told apart; the
	// gate then controls and configures nothing, and the server runs on.
	// Nor can its profile be told from another, so the page warns.
	slug, err := supervisor.AppSlug(ctx, env.supervisorAPI)
	if err != nil {
		logger.ErrorContext(ctx, "no entity is controlled or configured: the App's own cannot be told apart", slog.Any("reason", err))
	}
	confined, notices := startNotices(ctx, env, slug, logger)
	st, err := openState(ctx, env, auditLog, logger)
	if err != nil {
		return nil, err
	}
	store, killSwitch, journal, ruleSet := st.grants, st.halt, st.journal, st.rules
	if err := unconfirmLeftOpen(ctx, auditLog, journal, logger); err != nil {
		return nil, err
	}
	core := provision.NewCore(coreURL, cred)
	// The user exists by now, created or restored with a backup: what told
	// the owner of a leftover user is done (ADR 0041). Core ignores the
	// dismissal of a notification that is not there
	// (homeassistant/components/persistent_notification/helpers.py:92-93
	// @4bd327bcfb7).
	notice(core, logger, provision.UserExistsNotice, "")(ctx, false)
	notice := approvalNotice(core, logger)
	// Waiting requests are kept in memory only: after a restart none
	// waits, and a notice left from before would point at nothing.
	notice(ctx, false)
	approvals := approval.New(auditLog, notice, env.now)
	a.sweep = func(ctx context.Context) {
		approvals.Sweep(ctx)
		st.sessions.Sweep(ctx)
	}
	a.tellSessions = sessionNotice(core, st.sessions, env.noticeAgain, logger)
	ends := sessionEnds{st.sessions, approvals, logger}
	store.OnChange(ends.access)
	a.files = openFiles(ctx, env.haConfigDir, env.secretsHelper, logger)
	// A folder that is not mounted is no folder, never a nil root in the
	// interface: the gate refuses every file tool.
	var folder gate.Folder
	if a.files != nil {
		folder = a.files
	}
	g := gate.New(gate.Config{
		Audit: auditLog, Core: core, Tools: env.tools,
		Timeout: env.timeout(), Halted: killSwitch.Engaged, Approvals: approvals, Sessions: st.sessions, Journal: journal,
		Rules: ruleSet, App: slug, Now: env.now, Files: folder, Lineage: st.lineage,
		Modes: st.modes, End: store.RevokeClient, Granted: store.Stands,
	})
	watcher, err := watch.Open(watch.Config{
		Path: filepath.Join(env.dataDir, "registry-baseline.json"), Core: core, Listen: core.Listen, App: slug,
		Rules: ruleSet, Lineage: st.lineage, Modes: st.modes, Callers: callersOf(store), Audit: auditLog, Notify: openedNotice(core, logger),
		Scenes: g.ScenesReloaded, Logger: logger, Now: env.now, Pace: env.watchPace,
	})
	if err != nil {
		return nil, err
	}
	a.watch = watcher.Run
	room, watchRoom := env.room(ctx, auditLog, logger)
	a.watchRoom = watchRoom
	sidebar, err := newSidebar(st, endingSwitch{killSwitch, ends}, pokingRules{ruleSet, watcher.Poke, ends}, watcher, auditLog, env.dataDir, endingApprovals{approvals, ends}, changeLog{journal, g}, core, slug, g, g, env.tools, notices, room.Notices, confined, logger)
	if err != nil {
		return nil, err
	}
	if err := a.serveSidebar(ctx, env, sidebar); err != nil {
		return nil, err
	}

	if a.public, err = a.publicHandler(ctx, env, store, g, env.tools, mcpserver.Holding{For: env.holdFor, Until: a.serving, Await: approvals.Await}); err != nil {
		return nil, err
	}
	a.started = true
	return a, nil
}

// serveSidebar gives the sidebar page and its API to the Supervisor alone:
// they believe the user headers. serve refuses every other peer as it
// connects; the handler looks again.
func (a *app) serveSidebar(ctx context.Context, env environment, sidebar http.Handler) error {
	peers, err := env.supervisorPeers(ctx)
	if err != nil {
		return fmt.Errorf("learn the Supervisor's address: %w", err)
	}
	a.peers = peers
	a.ingress = onlyFrom(peers, logged(sidebar, a.logger), a.logger)
	return nil
}

// publicHandler builds what the public listener serves: the authorization
// server and the MCP endpoint, whose tool calls end when a.requests ends.
// It is nil, and the listener stays closed, without a usable public URL.
func (a *app) publicHandler(ctx context.Context, env environment, store *oauth.Store, g *gate.Gate, tools []catalog.Tool, hold mcpserver.Holding) (http.Handler, error) {
	opts, err := loadOptions(filepath.Join(env.dataDir, "options.json"))
	if err != nil {
		return nil, err
	}
	host, err := publicHost(opts.PublicURL)
	if err != nil {
		a.logger.WarnContext(ctx, "no MCP access: the public listener stays closed", slog.Any("reason", err))
		return nil, nil
	}
	// The requests' context is detached from ctx on purpose: a stop lets
	// tool calls finish for one grace before the cut ends them (ADR 0015).
	mcpServer, err := mcpserver.New(a.requests, g, tools, build.Version, hold) //nolint:contextcheck // see above
	if err != nil {
		return nil, err
	}
	authz := oauth.NewServer(store, env.clientMetadata, opts.PublicURL, a.logger)
	publicMux := http.NewServeMux()
	authz.Register(publicMux)
	publicMux.Handle(oauth.PathMCP, mcpserver.Handler(mcpServer, authz.Verifier(), authz.ResourceMetadataURL(), host))
	return loggedPublic(onlyHost(host, publicMux), env.now, a.logger), nil
}

// pageLog is the audit log as the page has it: removing its oldest segments
// is refused while a backup of the data directory is under way.
type pageLog struct {
	*audit.Log
	dataDir string
}

// RemoveSegments removes the segments up to the record through, for the
// administrator by.
func (l pageLog) RemoveSegments(ctx context.Context, through uint64, by string) error {
	return l.Remove(ctx, through, by, func() error { return snapshot.Free(l.dataDir) })
}

// newSidebar builds the sidebar page: the application and its JSON
// interface, behind one guard, so there is one administrator check and one
// token.
func newSidebar(
	st state, killSwitch panel.KillSwitch, ruleSet panel.Rules, watcher panel.Watcher, auditLog *audit.Log, dataDir string, approvals panel.Approvals, made panel.Changes,
	core resolve.Core, app string, forecaster panel.Forecaster, writer panel.Writer, tools []catalog.Tool, notices []panel.Notice, standing func() []panel.Notice,
	confined confinement.State, logger *slog.Logger,
) (*http.ServeMux, error) {
	guard, err := panel.NewGuard(logger)
	if err != nil {
		return nil, err
	}
	api, err := panel.New(panel.Config{
		Guard: guard, Version: build.Version, Halt: killSwitch, Rules: ruleSet, Audit: pageLog{auditLog, dataDir},
		Core: core, App: app, Clients: clients{st.grants}, Changes: made, Approvals: approvals, Forecaster: forecaster, Tools: tools,
		Writer: writer, Notices: notices, Standing: standing, Prefs: st.prefs, Watcher: watcher, Restores: st.restores, Sessions: st.sessions, Confinement: confined, Logger: logger,
	})
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	api.Register(mux)
	return mux, nil
}

// ingressListener is the name of the listener the Supervisor connects to.
const ingressListener = "ingress"

// serve runs the listeners until ctx ends or a listener fails, then shuts
// them down. Each listener has one goroutine, which ends when its server
// is shut down; the watcher, the sweeper, the watch over the audit log's
// room and the notice of the work session end with the serve context.
//
// serve returns once no handler runs any more, because its caller then
// releases the data directory's lock (ADR 0014): a stop lets the requests
// in flight finish for one grace, then closes every connection, ends the
// requests' context and waits one grace more for the handlers it cut.
// That context reaches every MCP tool call too, which the SDK otherwise
// detaches from its request (ADR 0015): a call that honours it ends
// inside the second grace, and a write it announced has its outcome on
// record. What outlives the second grace — a handler that ignores its
// context, or the gate's detached tail of a write — is logged and left.
// The caller closes the audit log before the process exits, so such a
// call can append nothing; a Home Assistant write it announced stays
// open and is closed as unknown at the next start (ADR 0012).
//
// Every listener is opened before any is served: when one cannot be
// opened, no handler has run and serve returns without waiting.
func (a *app) serve(ctx context.Context, env environment) error {
	ctx, cancelServe := context.WithCancel(ctx)
	defer cancelServe()
	var flight inFlight
	type listener struct {
		name    string
		addr    string
		handler http.Handler
	}
	listeners := []listener{{ingressListener, env.ingressAddr, a.ingress}}
	if a.public != nil {
		listeners = append(listeners, listener{"public", env.publicAddr, a.public})
	}

	opened := make([]net.Listener, 0, len(listeners))
	for _, l := range listeners {
		ln, err := env.listener(ctx, "tcp", l.addr)
		if err != nil {
			for _, o := range opened {
				_ = o.Close()
			}
			return fmt.Errorf("listen for %s on %s: %w", l.name, l.addr, err)
		}
		if l.name == ingressListener {
			ln = &peerListener{Listener: ln, allowed: a.peers, refused: logRefusedPeers(ctx, env.now, a.logger)}
		}
		opened = append(opened, ln)
	}

	var (
		servers []*http.Server
		addrs   = map[string]net.Addr{}
		wg      sync.WaitGroup
		errs    = make(chan error, len(listeners))
	)
	for i, l := range listeners {
		ln := opened[i]
		srv := &http.Server{
			Handler: flight.track(l.handler), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: env.arrival(), IdleTimeout: 2 * time.Minute,
			BaseContext: func(net.Listener) context.Context { return a.requests },
		}
		servers = append(servers, srv)
		addrs[l.name] = ln.Addr()
		a.logger.InfoContext(ctx, "listening", slog.String("listener", l.name), slog.String("address", ln.Addr().String()))
		wg.Go(func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errs <- fmt.Errorf("%s listener: %w", l.name, err)
			}
		})
	}
	if env.onListening != nil {
		env.onListening(addrs)
	}
	// The check of the audit log's closed segments, which the start left
	// aside, ends with ctx or when it is through.
	wg.Go(func() { a.checkLog(ctx) })
	// The watch over the registries ends with ctx.
	wg.Go(func() { a.watch(ctx) })
	// The notice of the work session is kept until ctx ends.
	wg.Go(func() { a.tellSessions(ctx) })
	// The sweeper ends with ctx.
	wg.Go(func() { repeat(ctx, env.sweepEvery, a.sweep) })
	// So does the watch over the audit log's room.
	wg.Go(func() { a.watchRoom(ctx) })

	var failure error
	select {
	case <-ctx.Done():
	case failure = <-errs:
		a.logger.ErrorContext(ctx, "a listener failed; the server stops", slog.Any("error", failure))
	}
	cancelServe()
	a.shutdown(context.WithoutCancel(ctx), servers, &flight, env.grace())
	wg.Wait()
	return failure
}

// repeat does do at every interval until ctx ends.
func repeat(ctx context.Context, every time.Duration, do func(context.Context)) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			do(ctx)
		}
	}
}

// checkLog verifies the whole audit log once, beside the running server
// (ADR 0054, decision 6). What it finds stops nothing: a break in a closed
// segment cannot be buried, because no line is appended to it.
func (a *app) checkLog(ctx context.Context) {
	whole, err := a.audit.Check(ctx)
	switch {
	case ctx.Err() != nil:
	case errors.Is(err, audit.ErrMissing):
		a.logger.WarnContext(ctx, "the audit log is not whole", slog.Any("error", err))
	case err != nil:
		a.logger.ErrorContext(ctx, "the audit log does not verify; the server runs on, and appends to the active segment, which does", slog.Any("error", err))
	default:
		a.logger.InfoContext(ctx, "the audit log verifies", slog.Uint64("records", whole.Records), slog.Int("segments", whole.Segments))
	}
}

// shutdown stops the servers: gracefully for one grace, then by closing
// every connection, and waits one grace more for the handlers so cut.
func (a *app) shutdown(ctx context.Context, servers []*http.Server, flight *inFlight, grace time.Duration) {
	graceCtx, cancel := context.WithTimeout(ctx, grace)
	defer cancel()
	a.stopping()
	// Every server stops accepting at once; one that drained first must
	// not accept while another drains.
	shut := make([]error, len(servers))
	var wg sync.WaitGroup
	for i, srv := range servers {
		wg.Go(func() { shut[i] = srv.Shutdown(graceCtx) })
	}
	wg.Wait()
	failed := errors.Join(shut...)
	if failed == nil {
		flight.close()
		return
	}
	a.logger.WarnContext(ctx, "requests still ran after the shutdown grace; their connections are closed", slog.Any("error", failed))
	for _, srv := range servers {
		_ = srv.Close()
	}
	a.cut()
	flight.close()
	if !flight.wait(grace) {
		a.logger.ErrorContext(ctx, "a request outlived its closed connection; the server stops beside it",
			slog.Int("requests", flight.running()), slog.Duration("grace", grace))
	}
}

// inFlight counts the handlers that run. Once closed, a request that only
// now reaches its handler is answered 503 and not run, so that the count
// can only fall.
type inFlight struct {
	mu     sync.Mutex
	n      int
	closed bool
	idle   chan struct{} // closed when closed and n is zero
}

// track wraps a handler so that it is counted while it runs.
func (f *inFlight) track(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !f.enter() {
			http.Error(w, "the server is stopping", http.StatusServiceUnavailable)
			return
		}
		defer f.leave()
		next.ServeHTTP(w, r)
	})
}

func (f *inFlight) enter() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return false
	}
	f.n++
	return true
}

func (f *inFlight) leave() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n--
	if f.closed && f.n == 0 {
		close(f.idle)
	}
}

// close refuses every handler that has not yet started.
func (f *inFlight) close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}
	f.closed = true
	f.idle = make(chan struct{})
	if f.n == 0 {
		close(f.idle)
	}
}

// wait waits, after close, until no handler runs, or for d; it reports
// whether none does.
func (f *inFlight) wait(d time.Duration) bool {
	f.mu.Lock()
	idle := f.idle
	f.mu.Unlock()
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-idle:
		return true
	case <-timer.C:
		return false
	}
}

func (f *inFlight) running() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.n
}

// onlyFrom lets a request through only if it comes from one of the given
// addresses. A refused peer is logged: its request never reaches the page.
func onlyFrom(allowed []netip.Addr, next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := isPeer(r.RemoteAddr, allowed); ok {
			next.ServeHTTP(w, r)
			return
		}
		logger.WarnContext(r.Context(), "sidebar request from a peer that is not the Supervisor",
			slog.String("peer", r.RemoteAddr), slog.String("method", r.Method), slog.String("path", r.URL.Path))
		http.Error(w, "This address is served to the Home Assistant Supervisor only.", http.StatusForbidden)
	})
}

// logged writes a line for every request to the sidebar page that is not a
// read, and for every path or method the page does not serve. A press of a
// button then leaves a line with its answer; no line at all means the
// request did not reach the App. The line names the method, the path, the
// status and the user, never the query or the body.
func logged(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		level := slog.LevelInfo
		switch {
		case rec.status == http.StatusNotFound || rec.status == http.StatusMethodNotAllowed:
			level = slog.LevelWarn
		case r.Method == http.MethodGet || r.Method == http.MethodHead:
			return
		}
		logger.LogAttrs(r.Context(), level, "sidebar request",
			slog.String("method", r.Method), slog.String("path", r.URL.Path),
			slog.Int("status", rec.status), slog.String("user", r.Header.Get("X-Remote-User-Id")))
	})
}

// statusRecorder remembers the status a handler answered with.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.written {
		s.status, s.written = code, true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	s.written = true
	return s.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the connection's writer.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// onlyHost lets a request through only if it names the configured public
// host. A browser that was led to this port under another name — DNS
// rebinding — is turned away, and so is a proxy that does not pass the
// Host header on.
func onlyHost(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.EqualFold(r.Host, host) {
			http.Error(w, "This server answers under its configured public address only.", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// lookupSupervisor resolves the Supervisor's addresses on the App network.
func lookupSupervisor(ctx context.Context, name string) ([]netip.Addr, error) {
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", name)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", name, err)
	}
	for i := range addrs {
		addrs[i] = addrs[i].Unmap()
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("resolve %s: no address", name)
	}
	return addrs, nil
}

// clients are the grant store as the sidebar page shows and operates it.
// Each grant is listed with the profile it was approved with: the page
// decides by it as the gate decides by the token's.
type clients struct{ store *oauth.Store }

func (c clients) Approved() []panel.Client {
	grants := c.store.Grants()
	out := make([]panel.Client, len(grants))
	for i := range grants {
		g := &grants[i]
		out[i] = panel.Client{
			ID: g.ClientID, Name: g.ClientName, Profile: g.Profile, Grant: g.ID, Created: g.CreatedAt, LastUsed: g.LastUsed,
		}
	}
	return out
}

func (c clients) Waiting() []panel.WaitingClient {
	pending := c.store.PendingRequests()
	out := make([]panel.WaitingClient, len(pending))
	for i := range pending {
		p := &pending[i]
		out[i] = panel.WaitingClient{
			Code: p.UserCode, ClientID: p.Request.ClientID, Name: p.Request.ClientName,
			RedirectURI: p.Request.RedirectURI, Created: p.CreatedAt,
		}
	}
	return out
}

func (c clients) Decide(ctx context.Context, code string, approve bool, profile, userID string) error {
	err := c.store.Decide(ctx, code, approve, profile, userID)
	if errors.Is(err, oauth.ErrUnknownRequest) {
		return fmt.Errorf("%w: %w", panel.ErrNotWaiting, err)
	}
	return err
}

// Revoke ends the grant; its grant_revoked record says "revoked by user
// <id>", which tells it from a grant the store ends itself.
func (c clients) Revoke(ctx context.Context, grant, userID string) error {
	err := c.store.Revoke(ctx, grant, "user "+userID)
	if errors.Is(err, oauth.ErrUnknownGrant) {
		return fmt.Errorf("%w: %w", panel.ErrNotApproved, err)
	}
	return err
}

// callersOf are the approved clients as the watcher decides for them: each
// client once with the profile of each of its grants, as the gate decides
// a call by the profile of the token's grant.
func callersOf(store *oauth.Store) func() []rules.Caller {
	return func() []rules.Caller {
		var out []rules.Caller
		grants := store.Grants()
		for i := range grants {
			c := rules.Caller{Profile: grants[i].Profile, Client: grants[i].ClientID}
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
		return out
	}
}

// pokingRules is the rule set as the page changes it: after a change the
// watcher decides again what is pending, so that what the rules no longer
// open leaves the count and the notice without waiting for an event. A change
// ends the work session, which was opened under the set before.
type pokingRules struct {
	*rulestore.Store
	poke func()
	ends sessionEnds
}

func (p pokingRules) Apply(ctx context.Context, base string, text []byte, by rulestore.Administrator) error {
	err := p.ends.changedRules(ctx, p.Store, func() error { return p.Store.Apply(ctx, base, text, by) })
	p.poke()
	return err
}

func (p pokingRules) Accept(ctx context.Context, shown string, by rulestore.Administrator) error {
	err := p.Store.Accept(ctx, shown, by)
	p.poke()
	return err
}

func (p pokingRules) Reset(ctx context.Context, by rulestore.Administrator) error {
	err := p.Store.Reset(ctx, by)
	p.poke()
	return err
}
