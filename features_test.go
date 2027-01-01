package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRegisteredTemplate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("HOME", root)
	t.Chdir(root)
	path := "いつもの CSharp.cs"
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "before")
	write("template.cs", "local")
	if err := cli([]string{"template", "set", path}); err != nil {
		t.Fatal(err)
	}
	write(path, "after")
	for _, tc := range []struct{ arg, want string }{{"", "after"}, {"template.cs", "local"}} {
		b, err := loadTemplate(tc.arg)
		if err != nil || string(b) != tc.want {
			t.Fatal(string(b), err)
		}
	}
	if err := cli([]string{"new", "abc350", "AB", "--offline"}); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"A", "B"} {
		b, err := os.ReadFile(filepath.Join("abc350", label, "Program.cs"))
		if err != nil || string(b) != "after" {
			t.Fatal(string(b), err)
		}
	}
	if err := cli([]string{"template", "reset"}); err != nil {
		t.Fatal(err)
	}
	if b, err := loadTemplate(""); err != nil || string(b) != "local" {
		t.Fatal(err)
	}
}
func TestBatch(t *testing.T) {
	t.Chdir(t.TempDir())
	list := `<a href="/contests/abc001/tasks/abc001_1">A</a><a href="/contests/abc001/tasks/abc001_1">Name</a><a href="/contests/abc001/tasks/abc001_2">B</a>`
	stmt := `<span class="h2">%s - Name</span><div id="task-statement"><h3>入力例 1</h3><pre>%s</pre><h3>出力例 1</h3><pre>out</pre></div>`
	page := fmt.Sprintf(stmt, "A", "first") + fmt.Sprintf(stmt, "B", "second")
	tasks, e := contestTasks("abc001", list, page, "")
	if e != nil || len(tasks) != 2 || tasks[1].samples["1.in"] != "second" {
		t.Fatal(tasks, e)
	}
	if e = writeContest("abc001", tasks, []byte("test")); e != nil {
		t.Fatal(e)
	}
	if p, e := identify(filepath.Join("abc001", "A"), ""); e != nil || p.id != "abc001_1" {
		t.Fatal(p, e)
	}
	if _, e = contestTasks("abc001", list, page, "C"); e == nil {
		t.Fatal("missing task accepted")
	}
}
func TestArchive(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("dotnet-compete.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("MZtest")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	sum := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(buf.Bytes()), releaseFile))
	data, err := unpack(buf.Bytes(), sum)
	if err != nil || string(data) != "MZtest" {
		t.Fatal(err)
	}
	if _, err = unpack([]byte("changed"), sum); err == nil {
		t.Fatal("corrupted asset accepted")
	}
}
func TestRunningReplacement(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("COMPETE_TEST_CHILD") == "1" && filepath.Base(exe) == "replace-test.exe" {
		if err = install(exe, []byte("replacement")); err != nil {
			t.Fatal(err)
		}
		return
	}
	dst := filepath.Join(t.TempDir(), "replace-test.exe")
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dst, b, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(dst, "-test.run=^TestRunningReplacement$")
	cmd.Env = append(os.Environ(), "COMPETE_TEST_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	if data, err := os.ReadFile(dst); err != nil || string(data) != "replacement" {
		t.Fatal("not replaced", err)
	}
}
