package artifacts

import (
	"os"
	"path/filepath"
)

// Discover finds ComPhone.exe and ComPhone.apk relative to the running binary.
// exeDir is the directory containing the executable (use "." if unknown).
func Discover(exeDir string) map[string]string {
	if exeDir == "" {
		exeDir = "."
	}
	out := map[string]string{}

	winNames := []string{"ComPhone.exe", "ComPhone-setup.exe"}
	apkNames := []string{"ComPhone.apk", "app-debug.apk"}

	dirs := uniqueDirs(
		filepath.Join(exeDir, "artifacts"),
		filepath.Join(exeDir, "..", "artifacts"),
		"artifacts",
		filepath.Join(exeDir),
	)

	for _, dir := range dirs {
		if out["windows"] == "" {
			for _, n := range winNames {
				p := filepath.Join(dir, n)
				if isFile(p) && !isSelfExe(p, exeDir) {
					out["windows"] = p
					break
				}
			}
		}
		if out["android"] == "" {
			for _, n := range apkNames {
				p := filepath.Join(dir, n)
				if isFile(p) {
					out["android"] = p
					break
				}
			}
		}
	}

	// Prefer portable copies beside the exe (bin/artifacts) over project root when both exist.
	if p := filepath.Join(exeDir, "artifacts", "ComPhone.exe"); isFile(p) {
		out["windows"] = p
	}
	if p := filepath.Join(exeDir, "artifacts", "ComPhone.apk"); isFile(p) {
		out["android"] = p
	}
	if p := filepath.Join(exeDir, "..", "artifacts", "ComPhone.exe"); isFile(p) && out["windows"] == "" {
		out["windows"] = p
	}
	if p := filepath.Join(exeDir, "..", "artifacts", "ComPhone.apk"); isFile(p) && out["android"] == "" {
		out["android"] = p
	}

	return out
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func isSelfExe(p, exeDir string) bool {
	self := filepath.Join(exeDir, "ComPhone.exe")
	return filepath.Clean(p) == filepath.Clean(self)
}

func uniqueDirs(dirs ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range dirs {
		clean := filepath.Clean(d)
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, d)
	}
	return out
}
