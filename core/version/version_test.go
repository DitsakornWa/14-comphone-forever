package version

import "testing"

func TestNameAndCodeComeFromTheVersionFile(t *testing.T) {
	name, code := parse(file)
	if Name != name || Code != code {
		t.Fatalf("package has %s %d, file has %s %d", Name, Code, name, code)
	}
}
