package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const regPath = `Software\Google\Chrome\NativeMessagingHosts\` + hostName

func hostPath() (string, error) {
	p, e := os.UserConfigDir()
	return filepath.Join(p, "dotnet-compete", "chrome-host.json"), e
}
func chromeSetup(args []string) error {
	path, e := hostPath()
	if e != nil {
		return e
	}
	if len(args) == 1 && args[0] == "remove" {
		if e = registry.DeleteKey(registry.CURRENT_USER, regPath); e != nil && !errors.Is(e, registry.ErrNotExist) {
			return e
		}
		if e = os.Remove(path); os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if len(args) != 2 || args[0] != "install" || !regexp.MustCompile("^[a-p]{32}$").MatchString(args[1]) {
		return errors.New("chrome install EXTENSION_ID | chrome remove")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	cfg := map[string]any{"name": hostName, "description": "dotnet-compete Chrome bridge", "type": "stdio", "path": exe, "allowed_origins": []string{"chrome-extension://" + args[1] + "/"}}
	data, e := json.Marshal(cfg)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	if e = os.WriteFile(path, data, 0600); e != nil {
		return e
	}
	key, _, e := registry.CreateKey(registry.CURRENT_USER, regPath, registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer key.Close()
	return key.SetStringValue("", path)
}
func endpoint() (string, string, error) {
	user, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return "", "", e
	}
	sid := user.User.Sid.String()
	return `\\.\pipe\dotnet-compete-` + sid, "D:P(A;;GA;;;" + sid + ")", nil
}
func nativeHost(origin string) error {
	p, e := hostPath()
	if e != nil {
		return e
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return e
	}
	var cfg struct {
		Origins []string `json:"allowed_origins"`
	}
	if json.Unmarshal(b, &cfg) != nil || len(cfg.Origins) != 1 || cfg.Origins[0] != origin {
		return errors.New("unregistered extension")
	}
	var req transfer
	if e = readFrame(os.Stdin, &req, 16<<20); e != nil {
		return e
	}
	name, _, e := endpoint()
	if e != nil {
		return e
	}
	timeout := 2 * time.Second
	conn, e := winio.DialPipe(name, &timeout)
	if e != nil {
		return writeFrame(os.Stdout, reply{Error: "先に CLI で --chrome を指定して実行してください。"}, nativeLimit)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	if e = writeFrame(conn, req, 16<<20); e != nil {
		return e
	}
	var resp reply
	if e = readFrame(conn, &resp, nativeLimit); e != nil {
		return e
	}
	return writeFrame(os.Stdout, resp, nativeLimit)
}
func bridgeWait(url string, want transfer, letters, source string) ([]task, error) {
	path, e := hostPath()
	if e != nil {
		return nil, e
	}
	if _, e = os.Stat(path); e != nil {
		return nil, errors.New("run chrome install EXTENSION_ID first")
	}
	name, acl, e := endpoint()
	if e != nil {
		return nil, e
	}
	listener, e := winio.ListenPipe(name, &winio.PipeConfig{SecurityDescriptor: acl})
	if e != nil {
		return nil, e
	}
	defer listener.Close()
	return waitTab(listener, url, want, letters, source)
}
func waitTab(listener net.Listener, url string, want transfer, letters, source string) ([]task, error) {
	fmt.Println("Open in Chrome and click the dotnet-compete extension within 5 minutes:", url)
	u, e := windows.UTF16PtrFromString(url)
	if e != nil {
		return nil, e
	}
	_ = windows.ShellExecute(0, nil, u, nil, nil, windows.SW_SHOWNORMAL)
	timer := time.AfterFunc(5*time.Minute, func() { listener.Close() })
	defer timer.Stop()
	conn, e := listener.Accept()
	if e != nil {
		return nil, e
	}
	return exchange(conn, want, letters, source)
}
