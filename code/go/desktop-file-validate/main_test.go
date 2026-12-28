package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	const ok = "[Desktop Entry]\nType=Application\nName=A\nExec=a\nIcon=a\nCategories=Utility;\n"
	for _, c := range []struct {
		name, content string
		status        int
		output        string // a part of the output, "" for none at all
	}{
		{"valid", ok, 0, ""},
		{"unknown keys", ok + "SomeNewKey=1\nNewName[de]=x\n[Desktop Action a]\nName=a\nExec=a\nNew=1\n", 1,
			"there is no matching action \"a\""},
		{"unknown key only", ok + "SomeNewKey=1\n", 0, ""},
		{"unknown group", ok + "[Foo]\n", 1, "groups extending the format"},
		{"invalid key name", ok + "a_b=1\n", 1, "key names must contain only"},
		{"bad boolean", ok + "Terminal=yes\n", 1, "boolean values must be"},
		{"no name", "[Desktop Entry]\nType=Application\nExec=a\n", 1, "required key \"Name\""},
	} {
		file := filepath.Join(t.TempDir(), "a.desktop")
		if err := os.WriteFile(file, []byte(c.content), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		status := run([]string{file}, &out, &errOut)
		if status != c.status || (c.output == "") != (out.Len() == 0) || !strings.Contains(out.String(), c.output) {
			t.Errorf("%s: status %d, output %q %q", c.name, status, out.String(), errOut.String())
		}
	}
}
