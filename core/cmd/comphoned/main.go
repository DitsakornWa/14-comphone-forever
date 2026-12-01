package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/comphone/forever/core/artifacts"
	"github.com/comphone/forever/core/netutil"
	"github.com/comphone/forever/core/server"
	"github.com/comphone/forever/core/session"
	"github.com/comphone/forever/web"
)

func main() {
	port := flag.Int("port", 8765, "listen port")
	filesFlag := flag.String("files", "", "comma-separated file paths to send")
	artifactsDir := flag.String("artifacts", "artifacts", "dir with ComPhone.exe / ComPhone.apk")
	flag.Parse()

	paths := splitFiles(*filesFlag)
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "usage: comphoned -files a.txt,b.pdf [-port 8765]")
		os.Exit(2)
	}

	arts := artifacts.Discover(exeDir())
	if len(arts) == 0 {
		// Legacy fallback: artifacts dir next to cwd
		dir := *artifactsDir
		win := filepath.Join(dir, "ComPhone.exe")
		apk := filepath.Join(dir, "ComPhone.apk")
		arts = map[string]string{}
		if _, err := os.Stat(win); err == nil {
			arts["windows"] = win
		}
		if _, err := os.Stat(apk); err == nil {
			arts["android"] = apk
		}
	}

	mgr := session.NewManager()
	sess, err := mgr.Start(paths, 30*time.Minute, arts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	addrs := netutil.LANAddresses()
	ip := netutil.PreferJoinIP(addrs)
	fmt.Printf("ComPhone session %s\n", sess.ID)
	fmt.Printf("Join code: %s\n", sess.JoinCode)
	fmt.Printf("Open: %s\n", netutil.FormatJoinURL(ip, *port, sess.JoinCode))
	for _, a := range addrs {
		fmt.Printf("  also %s\n", netutil.FormatJoinURL(a, *port, sess.JoinCode))
	}
	fmt.Printf("  alias %s\n", netutil.FormatJoinURL(netutil.HostAlias, *port, sess.JoinCode))

	srv := &server.Server{
		Mgr:      mgr,
		StaticFS: web.ReceiveFS(),
		Port:     *port,
	}
	addr := fmt.Sprintf(":%d", *port)
	if err := srv.ListenAndServe(addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func splitFiles(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}
