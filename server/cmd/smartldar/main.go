// Command smartldar is the SmartLDAR server: one binary with subcommands.
//
//	smartldar serve              run the web server
//	smartldar db upgrade         apply database migrations
//	smartldar db status          list pending migrations
//	smartldar admin create       create the first organisation and administrator
//	smartldar seed-demo          load the fictional demo enterprise
//	smartldar trial              try it out: private database, demo data, browser (not for production)
//	smartldar audit verify       recompute the audit hash chain
//	smartldar backup <dir>       dump database and files
//	smartldar restore <dir>      restore a backup into an empty database
//	smartldar mcp                serve the MCP tools over stdio
//	smartldar pack list|verify|sign|keygen   standard packs (see params/packs/README.md)
//	smartldar health             exit 0 if the local server answers /api/health (container checks)
//	smartldar version
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/agent"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ai"
	"github.com/HoneyMeta/SmartLDAR/server/internal/api"
	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/audit"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/config"
	"github.com/HoneyMeta/SmartLDAR/server/internal/db"
	"github.com/HoneyMeta/SmartLDAR/server/internal/files"
	"github.com/HoneyMeta/SmartLDAR/server/internal/kb"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
	"github.com/HoneyMeta/SmartLDAR/server/internal/webui"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

func main() {
	if len(os.Args) < 2 {
		if !trialPackage() { // a double click in the trial package starts the trial
			usage()
			os.Exit(2)
		}
		os.Args = append(os.Args, "trial")
	}
	var err error
	switch os.Args[1] {
	case "version":
		fmt.Println("SmartLDAR", app.Version, app.Edition)
	case "serve":
		err = serve()
	case "db":
		err = dbCmd(os.Args[2:])
	case "admin":
		err = adminCmd(os.Args[2:])
	case "seed-demo":
		err = withApp(func(a *app.App) error {
			if err := db.Upgrade(context.Background(), a.DB, nil); err != nil {
				return err
			}
			return seedDemo(context.Background(), a)
		})
	case "trial":
		if err = trialCmd(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "\n体验系统没有启动成功：", err)
			holdWindow()
			os.Exit(1)
		}
	case "audit":
		err = withApp(func(a *app.App) error {
			res, err := audit.Verify(context.Background(), a.DB)
			if err != nil {
				return err
			}
			fmt.Printf("rows=%d ok=%v head=%s", res.Rows, res.OK, res.Head)
			if !res.OK {
				fmt.Printf(" broken_at=%d", res.BrokenAt)
			}
			fmt.Println()
			if !res.OK {
				os.Exit(1)
			}
			return nil
		})
	case "backup":
		err = backupCmd(os.Args[2:])
	case "restore":
		err = restoreCmd(os.Args[2:])
	case "eval-marking":
		err = evalMarking(os.Args[2:])
	case "mcp":
		err = mcpProxy(os.Args[2:])
	case "pack":
		err = packCmd(os.Args[2:])
	case "health":
		err = healthCmd()
	case "seed-perf":
		err = seedPerf(os.Args[2:])
	case "perf-probe":
		err = perfProbe(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// logOut receives the log; the trial sends it to a file.
var logOut io.Writer = os.Stderr

func usage() {
	fmt.Fprintln(os.Stderr, "usage: smartldar serve | db upgrade|status | admin create|reset-password | seed-demo | trial | audit verify | backup DIR | restore FILE.zip | eval-marking | mcp | pack | health | version")
}

func newApp(ctx context.Context) (*app.App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	pool, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return nil, err
	}
	lib, err := params.Load()
	if err != nil {
		return nil, err
	}
	logLevel := slog.LevelInfo
	if os.Getenv("SMARTLDAR_DEBUG") != "" {
		logLevel = slog.LevelDebug
	}
	a := &app.App{
		Cfg: cfg, DB: pool, Params: lib, Loc: cfg.Location,
		Files: &files.Store{Dir: cfg.DataDir, DB: pool},
		AI:    ai.New(cfg.AI, pool),
		Log:   slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{Level: logLevel})),
		Now:   time.Now,
	}
	loaded, problems := lib.LoadDir(filepath.Join(cfg.DataDir, "packs"))
	for _, p := range problems {
		a.Log.Warn("standard pack not loaded", "error", p)
	}
	if len(loaded) > 0 {
		a.Log.Info("standard packs loaded", "packs", strings.Join(loaded, ","))
	}
	return a, nil
}

func withApp(f func(*app.App) error) error {
	a, err := newApp(context.Background())
	if err != nil {
		return err
	}
	defer a.DB.Close()
	return f(a)
}

func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a, err := newApp(ctx)
	if err != nil {
		return err
	}
	defer a.DB.Close()
	if err := db.Upgrade(ctx, a.DB, func(f string, v ...any) { a.Log.Info(fmt.Sprintf(f, v...)) }); err != nil {
		return err
	}
	if err := os.MkdirAll(a.Cfg.DataDir, 0o755); err != nil {
		return err
	}
	lsvc := &ldar.Service{A: a}
	rsvc := &report.Service{A: a, L: lsvc}
	srv := &api.Server{A: a, Store: &meta.Store{DB: a.DB}, L: lsvc, R: rsvc, G: agent.New(a, lsvc, rsvc, &kb.Store{DB: a.DB})}
	go api.RunJobs(ctx, a)
	startPprof(a.Log)
	hs := &http.Server{Addr: a.Cfg.Addr, Handler: srv.Router(webui.FS()), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hs.Shutdown(sctx)
	}()
	a.Log.Info("SmartLDAR listening", "addr", a.Cfg.Addr, "version", app.Version, "edition", app.Edition, "ai", a.AI.Enabled(), "demo", a.Cfg.Demo)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func dbCmd(args []string) error {
	if len(args) == 0 {
		return errors.New("db upgrade | db status")
	}
	return withApp(func(a *app.App) error {
		ctx := context.Background()
		switch args[0] {
		case "upgrade":
			return db.Upgrade(ctx, a.DB, func(f string, v ...any) { fmt.Printf(f+"\n", v...) })
		case "status":
			applied, pending, err := db.Status(ctx, a.DB)
			if err != nil {
				return err
			}
			fmt.Printf("applied: %d\n", len(applied))
			for _, m := range pending {
				fmt.Println("pending:", m.Name)
			}
			return nil
		}
		return fmt.Errorf("unknown db command %q", args[0])
	})
}

func adminCmd(args []string) error {
	if len(args) > 0 && args[0] == "reset-password" {
		return resetPasswordCmd(args[1:])
	}
	fs := flag.NewFlagSet("admin create", flag.ExitOnError)
	org := fs.String("org", "", "organisation name")
	kind := fs.String("kind", "enterprise", "agency or enterprise")
	user := fs.String("user", "admin", "user name")
	name := fs.String("name", "管理员", "display name")
	if len(args) == 0 || args[0] != "create" {
		return errors.New("admin create -org NAME -kind agency|enterprise -user admin (password from SMARTLDAR_ADMIN_PASSWORD)\n  or: admin reset-password -user NAME")
	}
	_ = fs.Parse(args[1:])
	pw := os.Getenv("SMARTLDAR_ADMIN_PASSWORD")
	if *org == "" || pw == "" {
		return errors.New("-org and SMARTLDAR_ADMIN_PASSWORD are required")
	}
	if *kind != "agency" && *kind != "enterprise" {
		return errors.New("-kind must be agency or enterprise")
	}
	return withApp(func(a *app.App) error {
		ctx := context.Background()
		if err := db.Upgrade(ctx, a.DB, nil); err != nil {
			return err
		}
		id, err := createOrgAdmin(ctx, a, strings.TrimSpace(*org), *kind, *user, *name, pw, false)
		if err != nil {
			return err
		}
		fmt.Println("created organisation", id, "and user", *user)
		return nil
	})
}

// resetPasswordCmd gives a user a temporary password from the command line, for when the only
// administrator is locked out. It unlocks the account, ends its sessions and is audited.
func resetPasswordCmd(args []string) error {
	fs := flag.NewFlagSet("admin reset-password", flag.ExitOnError)
	user := fs.String("user", "", "user name")
	_ = fs.Parse(args)
	if *user == "" {
		return errors.New("admin reset-password -user NAME")
	}
	return withApp(func(a *app.App) error {
		ctx := context.Background()
		var id string
		var active bool
		if err := a.DB.QueryRow(ctx, `SELECT id::text, active FROM app_user WHERE username = $1`, *user).Scan(&id, &active); err != nil {
			return fmt.Errorf("user %q not found", *user)
		}
		b := make([]byte, 9)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		pw := base64.RawURLEncoding.EncodeToString(b)
		hash, err := auth.HashPassword(pw)
		if err != nil {
			return err
		}
		err = a.Tx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE app_user SET password_hash = $2, must_change_pw = true, failed_logins = 0, locked_until = NULL WHERE id = $1`, id, hash); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM app_session WHERE user_id = $1`, id); err != nil {
				return err
			}
			return a.Audit(ctx, tx, nil, "reset_password", "app_user", id, "", map[string]any{"via": "command line"})
		})
		if err != nil {
			return err
		}
		fmt.Printf("temporary password for %s: %s\n(shown once; it must be changed at the first sign-in)\n", *user, pw)
		if !active {
			fmt.Println("note: this account is disabled; another administrator must enable it")
		}
		return nil
	})
}

// healthCmd asks the server on SMARTLDAR_ADDR for /api/health.
func healthCmd() error {
	addr := os.Getenv("SMARTLDAR_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18650"
	}
	host, port, ok := strings.Cut(addr, ":")
	if !ok {
		return fmt.Errorf("SMARTLDAR_ADDR %q", addr)
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "127.0.0.1"
	}
	c := &http.Client{Timeout: 5 * time.Second}
	resp, err := c.Get("http://" + host + ":" + port + "/api/health")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health: %s", resp.Status)
	}
	return nil
}
