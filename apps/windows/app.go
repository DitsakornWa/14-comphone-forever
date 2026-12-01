package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/comphone/forever/core/artifacts"
	"github.com/comphone/forever/core/host"
	"github.com/comphone/forever/core/netutil"
	"github.com/comphone/forever/core/qrscan"
	"github.com/skip2/go-qrcode"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx  context.Context
	host *host.Host
}

func NewApp() *App {
	return &App{host: host.New()}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	_ = a.host.Stop()
}

func (a *App) PickFiles() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Files to send",
	})
}

func (a *App) StartSession(files []string, ssidHint string, useInternetLink bool) (*host.StartResult, error) {
	return a.host.Start(files, artifacts.Discover(exeDir()), ssidHint, 8765, useInternetLink)
}

func (a *App) StopSession() error {
	return a.host.Stop()
}

func (a *App) SessionStatus() map[string]any {
	return a.host.Status()
}

func (a *App) TunnelAvailable() bool {
	return a.host.TunnelAvailable()
}

func (a *App) CurrentSSID() string {
	return netutil.CurrentSSID()
}

func (a *App) ScanQR(imageBase64 string) string {
	raw, err := base64.StdEncoding.DecodeString(imageBase64)
	if err != nil {
		return ""
	}
	text, err := qrscan.Decode(raw)
	if err != nil {
		return ""
	}
	return text
}

func (a *App) OpenURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("not a web link")
	}
	runtime.BrowserOpenURL(a.ctx, u.String())
	return nil
}

func (a *App) QRDataURL(text string) (string, error) {
	pngBytes, err := qrcode.Encode(text, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes), nil
}

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}
