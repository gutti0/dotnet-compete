package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspace(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := create("abc350", "ab"); err != nil {
		t.Fatal(err)
	}
	if create("abc350", "AB") == nil || create("../bad", "A") == nil {
		t.Fatal("unsafe destination")
	}
	for _, name := range []string{"tasks", "launch", "settings"} {
		data, err := os.ReadFile("abc350/.vscode/" + name + ".json")
		if err != nil || !json.Valid(data) {
			t.Fatal(name, err)
		}
	}
	if _, err := os.Stat("abc350/B/Program.cs"); err != nil {
		t.Fatal(err)
	}
}
func TestSamples(t *testing.T) {
	doc := "<h3>入力例 1</h3><pre>1 2\r\n</pre><h3>出力例 1</h3><pre>&lt;3<br>4</pre>"
	m, err := parseSamples(strings.NewReader(doc))
	if err != nil || m["1.in"] != "1 2\n" || m["1.out"] != "<3\n4" {
		t.Fatal(m, err)
	}
	for _, s := range []string{"Login", "<h3>Sample Input 1</h3><pre>1</pre>"} {
		if _, err := parseSamples(strings.NewReader(s)); err == nil {
			t.Fatal("accepted incomplete samples")
		}
	}
	if !equal("a  b\r\n", "a\nb") || equal("10", "1 0") {
		t.Fatal("token comparison")
	}
}
func TestDotnet(t *testing.T) {
	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skip("requires .NET 10 SDK")
	}
	t.Chdir(t.TempDir())
	if err := create("abc350", "A"); err != nil {
		t.Fatal(err)
	}
	t.Chdir("abc350")
	if err := cli([]string{"build", "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("A/bin/Debug/net10.0/Main.dll"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("A/test", 0755); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]string{"1.in": "42\n", "1.out": "42", "2.in": "2", "2.out": "3"} {
		if err := os.WriteFile(filepath.Join("A/test", name), []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := cli([]string{"test", "A", "1"}); err != nil {
		t.Fatal(err)
	}
	if err := cli([]string{"test", "A"}); err == nil || err.Error() != "1/2 failed" {
		t.Fatal(err)
	}
}

func create(root, letters string) error { return newContest([]string{root, letters, "--offline"}) }
