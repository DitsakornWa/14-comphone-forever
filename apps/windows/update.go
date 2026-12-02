package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/comphone/forever/core/update"
	"github.com/comphone/forever/core/version"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type UpdateStatus struct {
	Page      string `json:"page"`
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Message   string `json:"message"`
}

func (a *App) GithubPage() string {
	return update.Page
}

func (a *App) VersionName() string {
	return version.Name
}

func (a *App) CheckUpdate() UpdateStatus {
	status := UpdateStatus{Page: update.Page, Current: version.Name}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rel, err := update.FetchLatest(ctx, nil, update.Repo)
	if errors.Is(err, update.ErrNoRelease) {
		status.Message = "GitHub has no release yet."
		return status
	}
	if err != nil {
		status.Message = "The update check could not reach GitHub."
		return status
	}
	status.Latest = rel.Version
	if !update.Newer(version.Name, rel.Version) {
		status.Message = "This program is the current release."
		return status
	}
	status.Available = true
	status.Message = fmt.Sprintf("Version %s is on GitHub. The download is the Windows program and the Android package.", rel.Version)
	return status
}

func (a *App) ApplyUpdate(page string) error {
	repo, err := update.RepoFromPage(page)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	rel, err := update.FetchLatest(ctx, nil, repo)
	if err != nil {
		return err
	}
	if !update.Newer(version.Name, rel.Version) {
		return fmt.Errorf("this program is the current release")
	}
	dir, err := os.MkdirTemp("", "comphone-update-")
	if err != nil {
		return err
	}
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}
	newExe := filepath.Join(dir, update.ExeName)
	newApk := filepath.Join(dir, update.ApkName)
	if err := update.Download(ctx, nil, rel.ExeURL, newExe); err != nil {
		return err
	}
	if err := update.Download(ctx, nil, rel.ApkURL, newApk); err != nil {
		return err
	}
	apkDest := filepath.Join(filepath.Dir(exePath), "artifacts", update.ApkName)
	if err := startReplacer(exePath, newExe, newApk, apkDest); err != nil {
		return err
	}
	runtime.Quit(a.ctx)
	return nil
}

func startReplacer(exePath, newExe, newApk, apkDest string) error {
	script := filepath.Join(filepath.Dir(newExe), "apply-update.ps1")
	body := fmt.Sprintf(`$ErrorActionPreference = "Stop"
Start-Sleep -Seconds 1
$deadline = (Get-Date).AddSeconds(30)
while ((Get-Date) -lt $deadline) {
  try {
    $fs = [System.IO.File]::Open('%s', 'Open', 'ReadWrite', 'None')
    $fs.Close()
    break
  } catch {
    Start-Sleep -Milliseconds 400
  }
}
New-Item -ItemType Directory -Force -Path (Split-Path -Parent '%s') | Out-Null
Copy-Item -LiteralPath '%s' -Destination '%s' -Force
Copy-Item -LiteralPath '%s' -Destination '%s' -Force
Start-Process -FilePath '%s'
`, psQuote(exePath), psQuote(apkDest), psQuote(newExe), psQuote(exePath), psQuote(newApk), psQuote(apkDest), psQuote(exePath))
	if err := os.WriteFile(script, []byte(body), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000 | 0x00000200,
	}
	return cmd.Start()
}

func psQuote(path string) string {
	return filepath.Clean(path)
}
