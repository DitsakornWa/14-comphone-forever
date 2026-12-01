package version

import (
	_ "embed"
	"strconv"
	"strings"
)

// VERSION is the only current ComPhone version. The first line is the name.
// The second line is the version code. The Android build reads this same file.
//
//go:embed VERSION
var file string

var Name, Code = parse(file)

func parse(raw string) (string, int) {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) < 2 {
		panic("core/version/VERSION needs a name line and a code line")
	}
	name := strings.TrimSpace(lines[0])
	code, err := strconv.Atoi(strings.TrimSpace(lines[1]))
	if name == "" || err != nil || code < 1 {
		panic("core/version/VERSION needs a name line and a code line")
	}
	return name, code
}
