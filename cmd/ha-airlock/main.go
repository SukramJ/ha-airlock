// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

// Command ha-airlock is the MCP server and the composition root of the
// module. So far it reports its version, measures as "ha-airlock probe" from
// inside the App container which ways to Home Assistant Core are open, and
// checks an audit log as "ha-airlock audit verify PATH", gives itself a Home
// Assistant user as "ha-airlock provision", and as "ha-airlock serve" is the
// server: the sidebar page for the Supervisor, and the authorization server
// and MCP endpoint behind the owner's reverse proxy.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/SukramJ/ha-airlock/internal/audit"
	"github.com/SukramJ/ha-airlock/internal/build"
	"github.com/SukramJ/ha-airlock/internal/catalog"
	"github.com/SukramJ/ha-airlock/internal/confinement"
	"github.com/SukramJ/ha-airlock/internal/hafiles"
	"github.com/SukramJ/ha-airlock/internal/oauth"
	"github.com/SukramJ/ha-airlock/internal/probe"
	"github.com/SukramJ/ha-airlock/internal/provision"
	"github.com/SukramJ/ha-airlock/internal/snapshot"
	"github.com/SukramJ/ha-airlock/internal/supervisor"
	"github.com/SukramJ/ha-airlock/internal/watch"
	"github.com/SukramJ/ha-airlock/internal/worksession"
)

// environment is what the process takes from its surroundings. Of the names
// under which an App reaches the two, the Supervisor writes its own
// ("supervisor", "hassio") into the container's hosts
// (supervisor/docker/app.py:362-368 @2a4af0b); Core's ("homeassistant") is
// answered by its DNS plugin (supervisor/plugins/dns.py:425-429).
type environment struct {
	// supervisorAPI is the way to the Supervisor's API: its socket where
	// the Supervisor names one, else TCP with the App's token.
	supervisorAPI supervisor.API
	coreHost      string
	// dataDir is the directory the Supervisor keeps for the App across
	// restarts and updates.
	dataDir string
	// configDir is the App's own configuration folder, where the owner
	// keeps the policy file. The App only reads it.
	configDir string
	// haConfigDir is Home Assistant's configuration folder, hafiles.Mount
	// in the App; empty opens none, and every file tool refuses.
	haConfigDir string
	// secretsHelper is the program that searches haConfigDir for a
	// secrets.yaml that includes other files, hafiles.HelperPath in the
	// App; empty refuses every file read.
	secretsHelper string
	// ingressAddr is where the Supervisor reaches the sidebar page,
	// publicAddr where the owner's reverse proxy reaches everything else.
	ingressAddr string
	publicAddr  string
	// supervisorPeers returns the addresses from which the Supervisor
	// connects to the ingress listener.
	supervisorPeers func(ctx context.Context) ([]netip.Addr, error)
	// clientMetadata fetches the metadata document of an OAuth client from
	// the internet.
	clientMetadata oauth.MetadataFetcher
	// onListening, if set, is told the bound addresses once the listeners
	// are up.
	onListening func(map[string]net.Addr)
	// now is the clock by which approvals expire; sweepEvery is how often
	// the server looks for expired ones.
	now        func() time.Time
	sweepEvery time.Duration
	// noticeAgain is how long until a notice of the work session that Home
	// Assistant did not take is sent again.
	noticeAgain time.Duration
	// sessionClock is the clock of the work session; nil is the machine's.
	sessionClock worksession.Clock
	// tools is the catalogue the server offers: catalog.All() in every
	// server main starts. A test sets it to show what the gate does with a
	// tool that misbehaves.
	tools []catalog.Tool
	// watchPace is how often the registries are read: watch.DefaultPace()
	// in every server main starts. A test quickens it.
	watchPace watch.Pace
	// toolTimeout bounds one tool's work in Home Assistant, and an
	// administrator's wait for the turn to undo or forget; zero is the
	// server's own, toolTimeout. A test shortens it.
	toolTimeout time.Duration
	// holdFor is how long a call that waits for the owner is held on the
	// line (ADR 0056): holdFor in every server main starts; zero holds
	// none. Most tests leave it out and see a waiting call answered.
	holdFor time.Duration
	// readTimeout is how long a request may take to arrive; zero is the
	// server's own, readTimeout. A test shortens it.
	readTimeout time.Duration
	// shutdownGrace is how long a stop waits for the requests in flight,
	// and once more for those it cut; zero is the server's own,
	// shutdownGrace. A test shortens it.
	shutdownGrace time.Duration
	// confinementFiles are where the kernel tells the process its AppArmor
	// label: confinement.Files in every server main starts; none reads
	// as unknown.
	confinementFiles []string
	// statusFile is where the kernel states the process's capabilities:
	// confinement.StatusFile in the binary main starts.
	statusFile string
	// probePlaces are where "probe confinement" makes its attempts:
	// confinement.AppPlaces in the binary main starts.
	probePlaces confinement.Places
	// freeSpace says how many bytes are free where dataDir is; nil is
	// audit.FreeSpace. roomEvery is how often it and the audit log's size
	// are looked at; zero is the server's own, roomEvery. A test sets both.
	freeSpace func(dir string) (uint64, error)
	roomEvery time.Duration
	// segmentBytes is how much a segment of the audit log holds before it
	// is closed; zero is the log's own. A test makes it small.
	segmentBytes int64
	// standing are the audit log's standing events; nil is standingEvents().
	// A test takes one away to show that the start does not go on without.
	standing map[string]audit.Kind
	// listen opens a listener; nil is the network's own. A test wraps it
	// to make a listener fail.
	listen func(ctx context.Context, network, addr string) (net.Listener, error)
}

const (
	exitOK = iota
	exitFailed
	exitUsage
	// exitUnfinished is "audit verify" on a log whose chain holds but that
	// records writes without a known outcome: announced, and then closed as
	// unknown at a start or still open (ADR 0012).
	exitUnfinished
	// exitNewer is "audit verify" on a log a newer ha-airlock wrote: the
	// chain holds up to a line of a format this one does not read
	// (ADR 0037). It is not a break; a newer ha-airlock checks it whole.
	exitNewer
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	env := environment{
		supervisorAPI: supervisor.FromEnvironment(os.Getenv),
		coreHost:      "homeassistant",
		dataDir:       "/data",
		configDir:     "/config",
		haConfigDir:   hafiles.Mount,
		secretsHelper: hafiles.HelperPath,
		ingressAddr:   ":8099",
		publicAddr:    ":8443",
		supervisorPeers: func(ctx context.Context) ([]netip.Addr, error) {
			return lookupSupervisor(ctx, "supervisor")
		},
		clientMetadata: oauth.NewFetcher(),
		now:            time.Now,
		sweepEvery:     sweepEvery,
		noticeAgain:    time.Minute,
		watchPace:      watch.DefaultPace(),
		tools:          catalog.All(),
		holdFor:        holdFor,

		confinementFiles: confinement.Files,
		probePlaces:      confinement.AppPlaces,
		statusFile:       confinement.StatusFile,
	}
	code := run(ctx, os.Args[1:], env, os.Stdout)
	stop()
	os.Exit(code)
}

// run is the whole program behind main, so that a test drives the same
// wiring the binary uses.
func run(ctx context.Context, args []string, env environment, stdout io.Writer) int {
	if len(args) == 0 {
		if _, err := fmt.Fprintf(stdout, "ha-airlock %s\n", build.Version); err != nil {
			return exitFailed
		}
		return exitOK
	}

	if args[0] == "tools" {
		// Plain output, not log lines: this is the published tools page.
		if err := writeToolsDoc(stdout); err != nil {
			return exitFailed
		}
		return exitOK
	}

	logger := slog.New(slog.NewTextHandler(stdout, nil))
	switch args[0] {
	case "probe":
		if slices.Equal(args, []string{"probe", "confinement"}) {
			return runConfinementProbe(ctx, env, stdout)
		}
		return runProbe(ctx, env, logger)
	case "serve":
		return runServe(ctx, env, logger)
	case "provision":
		return runProvision(ctx, env, logger)
	case "audit":
		return runAudit(ctx, args[1:], stdout, logger)
	case "backup":
		return runBackup(ctx, args[1:], env, logger)
	default:
		logger.ErrorContext(ctx, "unknown command", slog.String("command", args[0]))
		return exitUsage
	}
}

func runProbe(ctx context.Context, env environment, logger *slog.Logger) int {
	if !env.supervisorAPI.Reachable() {
		logger.ErrorContext(ctx, "neither SUPERVISOR_SOCKET nor SUPERVISOR_TOKEN is set; the probe runs inside the App container")
		return exitUsage
	}
	logger.InfoContext(ctx, "probe starts", slog.String("version", build.Version))
	report := probe.New(probe.Config{
		Supervisor: env.supervisorAPI,
		CoreHost:   env.coreHost,
		Timeout:    10 * time.Second,
		Logger:     logger,
	}).Run(ctx)
	if !report.OK() {
		logger.WarnContext(ctx, "probe finished: not every way is open")
		return exitFailed
	}
	logger.InfoContext(ctx, "probe finished: every way is open")
	return exitOK
}

// runConfinementProbe handles "probe confinement": it prints the
// process's AppArmor label and makes each attempt a confined server must
// not succeed in, one JSON object per line (ADR 0038). It changes nothing
// it does not remove, and it exits 0 whatever the outcomes: they are the
// measurement, not a failure of the command.
func runConfinementProbe(ctx context.Context, env environment, stdout io.Writer) int {
	if err := ctx.Err(); err != nil {
		return exitFailed
	}
	encoder := json.NewEncoder(stdout)
	// The App's slug names its profile; without the Supervisor the label
	// is printed, never called enforced.
	slug := ""
	if env.supervisorAPI.Reachable() {
		slug, _ = supervisor.AppSlug(ctx, env.supervisorAPI)
	}
	if err := encoder.Encode(confinement.Read(env.confinementFiles, slug)); err != nil {
		return exitFailed
	}
	if err := encoder.Encode(map[string]string{"capabilities_effective": confinement.Effective(env.statusFile)}); err != nil {
		return exitFailed
	}
	for _, a := range confinement.Try(env.probePlaces) {
		if err := encoder.Encode(a); err != nil {
			return exitFailed
		}
	}
	return exitOK
}

// runAudit handles "audit verify PATH": it checks the hash chain of an audit
// log and prints how many records it holds and the hash of the last one,
// and the writes whose outcome the log does not know. A file is one segment
// of a log, which may be all of it; a directory is the data directory, and
// every segment of its log is checked with how each follows the one before
// (ADR 0054).
func runAudit(ctx context.Context, args []string, stdout io.Writer, logger *slog.Logger) int {
	if len(args) != 2 || args[0] != "verify" {
		logger.ErrorContext(ctx, "usage: ha-airlock audit verify PATH")
		return exitUsage
	}
	summary, where, err := verifyAudit(ctx, args[1])
	if errors.Is(err, audit.ErrNewer) {
		logger.ErrorContext(ctx, "audit log's chain holds, and it holds lines of a newer format: their content is checked by the ha-airlock that wrote them",
			slog.Uint64("records_checked", summary.Records), slog.Any("error", err))
		return exitNewer
	}
	if err != nil {
		logger.ErrorContext(ctx, "audit log does not verify", slog.Any("error", err))
		return exitFailed
	}
	if len(summary.Open)+len(summary.Unknown) == 0 {
		if _, err := fmt.Fprintf(stdout, "ok: %d records, head %s%s\n", summary.Records, summary.Head, where); err != nil {
			return exitFailed
		}
		return exitOK
	}
	open := make([]uint64, 0, len(summary.Open))
	for i := range summary.Open {
		open = append(open, summary.Open[i].Seq)
	}
	if _, err := fmt.Fprintf(stdout, "chain holds: %d records, head %s; writes without a known outcome: closed as unknown %s; still open %s%s\n",
		summary.Records, summary.Head, seqList(summary.Unknown), seqList(open), where); err != nil {
		return exitFailed
	}
	return exitUnfinished
}

// verifyAudit checks the log at path, a file or the data directory, and
// says where in the whole log what it checked stands.
func verifyAudit(ctx context.Context, path string) (summary audit.Summary, where string, err error) {
	info, err := os.Stat(path) //nolint:gosec // the path is the operator's own argument
	if err != nil {
		return audit.Summary{}, "", fmt.Errorf("open audit log: %w", err)
	}
	if info.IsDir() {
		whole, err := audit.VerifyLog(ctx, filepath.Join(path, snapshot.LogName))
		if err != nil {
			return whole.Summary, "", err
		}
		if whole.Closed {
			return whole.Summary, "", fmt.Errorf("%w: the last segment is closed, and the one that begins at record %d is not there; "+
				"it was taken away, or the server stopped before it wrote it and does so when it starts", audit.ErrMissing, whole.Last+1)
		}
		if whole.Segments > 1 {
			where = fmt.Sprintf("; %d segments", whole.Segments)
		}
		if r := whole.Removed; r != nil {
			where += fmt.Sprintf("; the records up to %d were removed by %s on %s, as record %d says", r.Through, r.By, r.At.UTC().Format(time.RFC3339), r.Record)
			if len(r.Missing) > 0 {
				gone := make([]string, 0, len(r.Missing))
				for _, g := range r.Missing {
					gone = append(gone, fmt.Sprintf("%d to %d", g.First, g.Last))
				}
				where += "; missing before that were the records " + strings.Join(gone, ", ")
			}
		}
		return whole.Summary, where, nil
	}
	if summary, err = audit.VerifyFile(path); err != nil {
		return summary, "", err
	}
	if summary.Moved {
		where += "; this file holds no record: it stands for segments that are gone, and the log is in " + audit.SegmentsDir + " beside it"
	}
	if summary.First > 1 {
		where += fmt.Sprintf("; a segment that begins at record %d, anchored by its own first line only", summary.First)
	}
	if summary.Closed {
		where += fmt.Sprintf("; closed, the log goes on at record %d in %s", summary.Last+1, audit.SegmentFile(summary.Last+1))
	}
	return summary, where, nil
}

// seqList writes sequence numbers for a person: comma-separated, or "none".
func seqList(seqs []uint64) string {
	if len(seqs) == 0 {
		return "none"
	}
	parts := make([]string, len(seqs))
	for i, seq := range seqs {
		parts[i] = strconv.FormatUint(seq, 10)
	}
	return strings.Join(parts, ", ")
}

// runProvision handles "provision": it makes sure ha-airlock has its own
// Home Assistant user and a credential for it, and announces a creation in
// the audit log before it and records its outcome after. It does not close
// intents a process before it left open: ADR 0012 gives that to the
// server's start. It cannot run beside a running server: the server holds
// the audit log, and Open refuses a second writer.
func runProvision(ctx context.Context, env environment, logger *slog.Logger) int {
	if !env.supervisorAPI.Reachable() {
		logger.ErrorContext(ctx, "neither SUPERVISOR_SOCKET nor SUPERVISOR_TOKEN is set; provisioning runs inside the App container")
		return exitUsage
	}
	coreURL, err := supervisor.CoreURL(ctx, env.supervisorAPI, env.coreHost)
	if err != nil {
		logger.ErrorContext(ctx, "cannot learn where Core listens", slog.Any("error", err))
		return exitFailed
	}
	auditLog, err := openAudit(ctx, env, logger)
	if errors.Is(err, audit.ErrInUse) {
		logger.ErrorContext(ctx, "the audit log is in use: another ha-airlock process, as a rule the server, runs on this data directory. "+
			"Provisioning is the server's own first step; stop the server to run it by hand.", slog.Any("error", err))
		return exitFailed
	}
	if err != nil {
		logger.ErrorContext(ctx, "cannot open the audit log", slog.Any("error", err))
		return exitFailed
	}
	defer func() { _ = auditLog.Close() }()

	// Below audit.Open: the audit log's lock is the data directory's
	// (ADR 0014), and Ensure sweeps and writes the credential there.
	cred, created, err := provision.Ensure(ctx, provision.Config{
		Supervisor:     env.supervisorAPI,
		CoreURL:        coreURL,
		CredentialPath: filepath.Join(env.dataDir, "core-credential.json"),
		Audit:          auditLog,
		Logger:         logger,
	})
	if err != nil {
		logger.ErrorContext(ctx, "provisioning failed", slog.Any("error", err))
		return exitFailed
	}
	logger.InfoContext(ctx, "home assistant user is ready",
		slog.String("user_id", cred.UserID), slog.Bool("created", created))
	return exitOK
}
