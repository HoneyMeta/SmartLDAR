package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/db"
)

// smartldar trial: a look at the system without installing anything. It keeps a private
// PostgreSQL and all files in one folder, loads the fictional demo enterprise, starts the server
// for this computer only and opens the browser. The Windows trial package carries the PostgreSQL
// programs in pgsql/ next to the executable; elsewhere they are taken from SMARTLDAR_PG_BIN or
// the PATH. Not for production: no service, no backup, a password kept in a file.

type trialState struct {
	Password   string `json:"password"`    // of admin and the demo-* accounts
	DBPassword string `json:"db_password"` // of the private database
	DBPort     int    `json:"db_port"`
	DBDir      string `json:"db_dir"` // folder of the finished database; empty before
	Port       int    `json:"port"`
	Ready      bool   `json:"ready"` // demo data loaded
}

func trialCmd(args []string) error {
	fs := flag.NewFlagSet("trial", flag.ExitOnError)
	dir := fs.String("dir", "", "folder for the trial's database and files (default: trial-data next to the program)")
	port := fs.Int("port", 18650, "port of the web interface; the next free one is taken when it is in use")
	lan := fs.Bool("lan", false, "let other devices on the network connect, e.g. the mobile app")
	noBrowser := fs.Bool("no-browser", false, "do not open the browser")
	_ = fs.Parse(args)

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = filepath.Join(filepath.Dir(exe), "trial-data")
	}
	root, err := filepath.Abs(*dir)
	if err != nil {
		return err
	}
	stateFile := filepath.Join(root, "trial.json")
	if err := ownFolder(root, stateFile); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, "logs"), 0o700); err != nil {
		return fmt.Errorf("不能在这个文件夹里写入，请把程序解压到别的位置再运行：%w", err)
	}
	pg, err := findPostgres(filepath.Dir(exe))
	if err != nil {
		return err
	}
	// One program at a time: a second double click waits for the first and opens the browser again.
	lock, free, err := lockFile(filepath.Join(root, "trial.lock"))
	if err != nil {
		return fmt.Errorf("不能在这个文件夹里写入，请把程序解压到别的位置再运行：%w", err)
	}
	if !free {
		return joinTrial(root, stateFile, *noBrowser)
	}
	defer lock.Close()

	st := trialState{}
	if b, err := os.ReadFile(stateFile); err == nil {
		if err := json.Unmarshal(b, &st); err != nil {
			return fmt.Errorf("%s: %w", stateFile, err)
		}
	}
	save := func() error {
		b, _ := json.MarshalIndent(st, "", "  ")
		return os.WriteFile(stateFile, b, 0o600)
	}

	fmt.Println("蜂元智能LDAR 体验版，数据都在这个文件夹里：", root)
	if st.Password == "" {
		st.Password, st.DBPassword = randomWord(10), randomWord(24)
		if err := save(); err != nil {
			return err
		}
	}
	tidy, err := pg.locate(root)
	if err != nil {
		return err
	}
	defer tidy()
	if st.DBDir != "" {
		pg.data = filepath.Join(pg.data, st.DBDir)
		_ = pg.stop() // left over from a program that was killed
	} else {
		fmt.Println("第一次运行：正在准备数据库，约需 1 分钟……")
		// A new folder for each attempt: a preparation that was cut short may still be at work in its own.
		old, _ := filepath.Glob(filepath.Join(root, "db-*"))
		for _, d := range old {
			_ = os.RemoveAll(d)
		}
		dir := "db-" + randomWord(6)
		pg.data = filepath.Join(pg.data, dir)
		if err := pg.init(st.DBPassword); err != nil {
			return err
		}
		st.DBDir, st.Ready = dir, false
		if err := save(); err != nil {
			return err
		}
	}
	if st.DBPort, err = freePort("127.0.0.1", st.DBPort, 0); err != nil {
		return err
	}
	if err := pg.start(st.DBPort); err != nil {
		return err
	}
	defer func() {
		if err := pg.stop(); err != nil {
			fmt.Fprintln(os.Stderr, "数据库没有正常停止：", err)
		}
	}()
	host := "127.0.0.1"
	if *lan {
		host = "0.0.0.0"
	}
	if st.Port, err = freePort(host, *port, 50); err != nil {
		return err
	}
	if err := save(); err != nil {
		return err
	}
	// The log goes to a file: a window someone clicked into holds up whatever writes to it.
	logFile, err := os.OpenFile(filepath.Join(root, "logs", "server.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	logOut = logFile

	dbURL := func(name string) string {
		u := url.URL{Scheme: "postgres", User: url.UserPassword("smartldar", st.DBPassword), Host: fmt.Sprintf("127.0.0.1:%d", st.DBPort), Path: name, RawQuery: "sslmode=disable"}
		return u.String()
	}
	if err := ensureDatabase(dbURL("postgres"), "smartldar"); err != nil {
		return err
	}
	for k, v := range map[string]string{"SMARTLDAR_DB_URL": dbURL("smartldar"), "SMARTLDAR_DATA": filepath.Join(root, "data"), "SMARTLDAR_ADDR": net.JoinHostPort(host, strconv.Itoa(st.Port)),
		"SMARTLDAR_PUBLIC_URL": "", "SMARTLDAR_SECURE_COOKIE": "0", "SMARTLDAR_ADMIN_PASSWORD": st.Password} {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}
	if !st.Ready {
		fmt.Println("正在写入演示数据（虚构的企业和检测记录）……")
		if err := withApp(func(a *app.App) error { return trialData(context.Background(), a, st.Password) }); err != nil {
			return err
		}
		st.Ready = true
		if err := save(); err != nil {
			return err
		}
	}
	go func() {
		for i := 0; i < 120; i++ {
			if trialRunning(st.Port) {
				printTrial(st, *lan)
				fmt.Println("\n看完后在这个窗口按 Ctrl+C，或直接关闭窗口。下次双击接着用；不要了就删掉整个文件夹。")
				if !*noBrowser {
					openBrowser(trialURL(st.Port))
				}
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
	return serve()
}

// trialPackage reports whether the program lies in the trial package, next to its database programs.
func trialPackage() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(filepath.Dir(exe), "pgsql", "bin"))
	return err == nil
}

// ownFolder makes sure that the folder is new, empty or an earlier trial's: what is in it gets
// changed and, after a first run that was cut short, deleted.
func ownFolder(root, stateFile string) error {
	if _, err := os.Stat(stateFile); err == nil {
		return nil
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if n := e.Name(); n != "trial.lock" && n != "logs" {
			return fmt.Errorf("文件夹 %s 里有别的内容（%s），请用 -dir 指定一个空文件夹", root, n)
		}
	}
	return nil
}

// joinTrial is the second start while another one holds the folder.
func joinTrial(root, stateFile string, noBrowser bool) error {
	fmt.Println("体验系统已经在运行或正在启动，请稍候……")
	for i := 0; i < 360; i++ {
		var st trialState
		if b, err := os.ReadFile(stateFile); err == nil && json.Unmarshal(b, &st) == nil && st.Ready && trialRunning(st.Port) {
			printTrial(st, false)
			if !noBrowser {
				openBrowser(trialURL(st.Port))
			}
			return nil
		}
		if lock, free, err := lockFile(filepath.Join(root, "trial.lock")); err == nil && free {
			_ = lock.Close()
			return errors.New("先前那次启动没有成功，请再试一次")
		}
		time.Sleep(500 * time.Millisecond)
	}
	return errors.New("等了 3 分钟还没有启动好，请关掉所有体验窗口再试一次")
}

// trialData creates the administrator and the demo enterprise. An earlier attempt that was cut
// short is dropped first: the trial database holds nothing else yet.
func trialData(ctx context.Context, a *app.App, pw string) error {
	if _, err := a.DB.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		return err
	}
	if err := db.Upgrade(ctx, a.DB, nil); err != nil {
		return err
	}
	if _, err := createOrgAdmin(ctx, a, "示例检测有限公司（演示）", "agency", "admin", "管理员", pw, false); err != nil {
		return err
	}
	demoOut = io.Discard
	if err := seedDemo(ctx, a); err != nil {
		return err
	}
	// Written out now, the database stops quickly when the window gets closed.
	_, err := a.DB.Exec(ctx, `CHECKPOINT`)
	return err
}

func printTrial(st trialState, lan bool) {
	fmt.Println("\n  地址：", trialURL(st.Port))
	if lan {
		for _, ip := range lanAddresses() {
			fmt.Printf("  手机端填：http://%s:%d\n", ip, st.Port)
		}
	}
	fmt.Println("  账号： admin（管理员）")
	fmt.Println("  密码：", st.Password)
	fmt.Println("  其他演示账号密码相同：demo-manager 项目经理、demo-detector 检测员、demo-qc 质控员、demo-repair 维修员、demo-client 委托企业")
}

func trialURL(port int) string { return fmt.Sprintf("http://127.0.0.1:%d/", port) }

func trialRunning(port int) bool {
	if port == 0 {
		return false
	}
	c := &http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(trialURL(port) + "api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var h struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	return resp.StatusCode == http.StatusOK && json.NewDecoder(resp.Body).Decode(&h) == nil && h.OK
}

// freePort returns want, or the next free port up to want+span; with want 0 any free port.
func freePort(host string, want, span int) (int, error) {
	for p := want; p <= want+span; p++ {
		l, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(p)))
		if err != nil {
			continue
		}
		got := l.Addr().(*net.TCPAddr).Port
		_ = l.Close()
		return got, nil
	}
	if span == 0 { // the port used last time is taken: any other will do
		return freePort(host, 0, 0)
	}
	return 0, fmt.Errorf("%d 到 %d 的端口都被占用，请用 -port 指定别的端口", want, want+span)
}

func lanAddresses() []string {
	var out []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			out = append(out, n.IP.String())
		}
	}
	return out
}

// randomWord makes a password from letters and digits that are not mistaken for one another.
func randomWord(n int) string {
	const set = "abcdefghjkmnpqrstuvwxyz23456789"
	b := make([]byte, n)
	for i := range b {
		k, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
		if err != nil {
			panic(err)
		}
		b[i] = set[k.Int64()]
	}
	return string(b)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err == nil {
		go func() { _ = cmd.Wait() }()
	}
}

func ensureDatabase(adminURL, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	var ok bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)`, name).Scan(&ok); err != nil || ok {
		return err
	}
	_, err = conn.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize())
	return err
}

// localPG is the private PostgreSQL of a trial.
type localPG struct{ bin, data, logs string }

func findPostgres(exeDir string) (*localPG, error) {
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	dirs := []string{os.Getenv("SMARTLDAR_PG_BIN"), filepath.Join(exeDir, "pgsql", "bin")}
	if p, err := exec.LookPath("initdb"); err == nil {
		dirs = append(dirs, filepath.Dir(p))
	}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		all := true
		for _, f := range []string{"initdb", "pg_ctl", "postgres"} {
			if _, err := os.Stat(filepath.Join(d, f+suffix)); err != nil {
				all = false
			}
		}
		if all {
			return &localPG{bin: d}, nil
		}
	}
	return nil, errors.New("没有找到 PostgreSQL 程序。Windows 请下载带“trial”的体验包；其他系统请先安装 PostgreSQL 14 以上，或用 SMARTLDAR_PG_BIN 指定它的 bin 目录")
}

// locate sets the folders, as paths the database programs can handle; data is the folder that
// holds the database folder. The function returned
// takes back what was set up for that.
func (l *localPG) locate(root string) (func(), error) {
	grantFolder(root)
	programs, tidy1, err := pgPath(filepath.Dir(l.bin))
	if err != nil {
		return nil, err
	}
	files, tidy2, err := pgPath(root)
	if err != nil {
		tidy1()
		return nil, err
	}
	l.bin, l.data, l.logs = filepath.Join(programs, filepath.Base(l.bin)), files, filepath.Join(files, "logs")
	return func() { tidy1(); tidy2() }, nil
}

// run starts a PostgreSQL program with its output in a log file. The output must not be a pipe:
// the database server started by pg_ctl would keep it open and the call would never return.
func (l *localPG) run(program string, args ...string) error {
	name := filepath.Join(l.logs, program+".log")
	f, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	cmd := exec.Command(filepath.Join(l.bin, program), args...)
	cmd.Stdout, cmd.Stderr = f, f
	cmd.Dir = l.logs
	// PostgreSQL on macOS needs a valid locale in the environment; C is valid everywhere.
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	detach(cmd)
	if err := cmd.Run(); err != nil {
		b, _ := os.ReadFile(name)
		msg := strings.TrimSpace(string(b))
		if len(msg) > 1500 {
			msg = msg[len(msg)-1500:]
		}
		if msg == "" && runtime.GOOS == "windows" {
			msg = "可能缺少 Microsoft Visual C++ 运行库，请安装后重试：https://aka.ms/vs/17/release/vc_redist.x64.exe"
		}
		return fmt.Errorf("%s: %w\n%s", program, err, msg)
	}
	return nil
}

func (l *localPG) init(password string) error {
	pwFile := filepath.Join(l.logs, "pw.tmp")
	if err := os.WriteFile(pwFile, []byte(password+"\n"), 0o600); err != nil {
		return err
	}
	defer os.Remove(pwFile)
	return l.run("initdb", "-D", l.data, "-U", "smartldar", "-A", "scram-sha-256", "--pwfile="+pwFile, "-E", "UTF8", "--locale=C", "-N")
}

func (l *localPG) start(port int) error {
	opts := fmt.Sprintf("-p %d -h 127.0.0.1 -c max_connections=60 -c logging_collector=off -c synchronous_commit=off", port)
	if runtime.GOOS != "windows" {
		opts += " -c unix_socket_directories=''"
	}
	err := l.run("pg_ctl", "-D", l.data, "-l", filepath.Join(l.logs, "postgresql.log"), "-o", opts, "-w", "-t", "90", "start")
	if err != nil {
		return fmt.Errorf("数据库没有启动，日志在 %s\n%w", l.logs, err)
	}
	if b, err := os.ReadFile(filepath.Join(l.data, "postmaster.pid")); err == nil {
		first, _, _ := strings.Cut(string(b), "\n")
		if pid, err := strconv.Atoi(strings.TrimSpace(first)); err == nil {
			endTogether(pid)
		}
	}
	return nil
}

func (l *localPG) stop() error {
	if _, err := os.Stat(filepath.Join(l.data, "postmaster.pid")); err != nil {
		return nil // not running
	}
	return l.run("pg_ctl", "-D", l.data, "-m", "fast", "-w", "-t", "30", "stop")
}
