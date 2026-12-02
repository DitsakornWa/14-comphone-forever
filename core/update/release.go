package update

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

const ExeName = "ComPhone.exe"
const ApkName = "ComPhone.apk"

//go:embed github.txt
var githubFile string

// Repo is the GitHub repository that publishes a release.
// Page is the address shown in the programs.
var Repo, Page = parseGithub(githubFile)

type Release struct {
	Version string
	ExeURL  string
	ApkURL  string
}

func parseGithub(raw string) (string, string) {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) < 2 {
		panic("core/update/github.txt needs a repository line and a page line")
	}
	repo := strings.TrimSpace(lines[0])
	page := strings.TrimSpace(lines[1])
	if repo == "" || !strings.HasPrefix(page, "https://") {
		panic("core/update/github.txt needs a repository line and a page line")
	}
	return repo, page
}

// RepoFromPage reads owner/name from a GitHub page address.
func RepoFromPage(page string) (string, error) {
	value := strings.TrimSpace(page)
	value = strings.TrimSuffix(value, ".git")
	value = strings.TrimRight(value, "/")
	const prefix = "https://github.com/"
	if len(value) < len(prefix) || !strings.EqualFold(value[:len(prefix)], prefix) {
		return "", fmt.Errorf("the address must be a GitHub page")
	}
	rest := value[len(prefix):]
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("the address must be a GitHub page")
	}
	return parts[0] + "/" + parts[1], nil
}

func VersionName(tag string) string {
	name := strings.TrimSpace(tag)
	name = strings.TrimPrefix(name, "v")
	name = strings.TrimPrefix(name, "V")
	return name
}

// Newer reports whether latest is a higher version name than current.
func Newer(current, latest string) bool {
	return compareVersions(latest, current) > 0
}

func compareVersions(a, b string) int {
	as := versionParts(a)
	bs := versionParts(b)
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(as) {
			av = as[i]
		}
		if i < len(bs) {
			bv = bs[i]
		}
		if av != bv {
			if av > bv {
				return 1
			}
			return -1
		}
	}
	return 0
}

func versionParts(name string) []int {
	var parts []int
	cur := -1
	flush := func() {
		if cur >= 0 {
			parts = append(parts, cur)
			cur = -1
		}
	}
	for _, r := range name {
		if r >= '0' && r <= '9' {
			if cur < 0 {
				cur = 0
			}
			cur = cur*10 + int(r-'0')
			continue
		}
		flush()
	}
	flush()
	return parts
}

type ghRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// ParseRelease reads a GitHub release and keeps the Windows executable and the Android package.
func ParseRelease(body []byte) (Release, error) {
	var raw ghRelease
	if err := json.Unmarshal(body, &raw); err != nil {
		return Release{}, fmt.Errorf("read the GitHub release: %w", err)
	}
	out := Release{Version: VersionName(raw.TagName)}
	for _, asset := range raw.Assets {
		switch asset.Name {
		case ExeName:
			out.ExeURL = asset.BrowserDownloadURL
		case ApkName:
			out.ApkURL = asset.BrowserDownloadURL
		}
	}
	if out.Version == "" || out.ExeURL == "" || out.ApkURL == "" {
		return Release{}, fmt.Errorf("the release does not contain %s and %s", ExeName, ApkName)
	}
	return out, nil
}
