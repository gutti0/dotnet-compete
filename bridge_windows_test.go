package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Microsoft/go-winio"
)

func TestChromeNativeHost(t *testing.T) {
	if os.Getenv("COMPETE_NATIVE_CHILD") == "1" {
		if err := nativeHost("chrome-extension://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/"); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	t.Setenv("APPDATA", t.TempDir())
	path, err := hostPath()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	cfg, _ := json.Marshal(map[string][]string{"allowed_origins": {"chrome-extension://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/"}})
	if err = os.WriteFile(path, cfg, 0600); err != nil {
		t.Fatal(err)
	}
	name, acl, err := endpoint()
	if err != nil {
		t.Fatal(err)
	}
	l, err := winio.ListenPipe(name, &winio.PipeConfig{SecurityDescriptor: acl})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	timer := time.AfterFunc(15*time.Second, func() { l.Close() })
	defer timer.Stop()
	req := transfer{Kind: "submit", Contest: "abc350", Task: "abc350_a"}
	result := make(chan error, 1)
	go func(l net.Listener) {
		c, e := l.Accept()
		if e == nil {
			_, e = exchange(c, req, "", "hello")
		}
		result <- e
	}(l)
	var stdin bytes.Buffer
	if err = writeFrame(&stdin, req, nativeLimit); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestChromeNativeHost$")
	cmd.Env = append(os.Environ(), "COMPETE_NATIVE_CHILD=1")
	cmd.Stdin = &stdin
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var r reply
	if err = readFrame(bytes.NewReader(out), &r, nativeLimit); err != nil || r.Source != "hello" {
		t.Fatal(err, r, string(out))
	}
	if err = <-result; err != nil {
		t.Fatal(err)
	}
}
