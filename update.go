package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"

	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const releaseFile = "dotnet-compete-windows-amd64.zip"
const repository = "gutti0/dotnet-compete"

func download(url string, limit int64) ([]byte, error) {
	client := http.Client{Timeout: 90 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("unexpected redirect")
		}
		return nil
	}}
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("asset too large")
	}
	return b, err
}
func unpack(data, sums []byte) ([]byte, error) {
	fields := strings.Fields(string(sums))
	if len(fields) != 2 || fields[1] != releaseFile || fields[0] != fmt.Sprintf("%x", sha256.Sum256(data)) {
		return nil, errors.New("release SHA256 mismatch")
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return nil, e
	}
	for _, f := range z.File {
		if f.Name != "dotnet-compete.exe" {
			continue
		}
		if f.UncompressedSize64 > 64<<20 || !f.Mode().IsRegular() {
			return nil, errors.New("invalid executable entry")
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		defer r.Close()
		b, e := io.ReadAll(io.LimitReader(r, (64<<20)+1))
		if e != nil {
			return nil, e
		}
		if len(b) > 64<<20 || !bytes.HasPrefix(b, []byte("MZ")) {
			return nil, errors.New("invalid executable")
		}
		return b, nil
	}
	return nil, errors.New("missing executable")
}
func install(exe string, data []byte) error {
	// Windows allows renaming a running executable but may delay its deletion.
	dir, err := os.MkdirTemp(filepath.Dir(exe), ".compete-update-")
	if err != nil {
		return err
	}
	next, old := filepath.Join(dir, "new.exe"), filepath.Join(dir, "previous.exe")
	defer os.Remove(dir)
	defer os.Remove(next)
	if err = os.WriteFile(next, data, 0755); err != nil {
		return err
	}
	if err = os.Rename(exe, old); err != nil {
		return err
	}
	if err = os.Rename(next, exe); err != nil {
		if restore := os.Rename(old, exe); restore != nil {
			return fmt.Errorf("%w; restore %s manually: %v", err, old, restore)
		}
		return err
	}
	if err = os.Remove(old); err != nil {
		fmt.Println("After exit you can remove:", dir)
	}
	return nil
}

// Resolve the stable release without consuming the unauthenticated REST API quota.
func latestTag() (string, error) {
	base := "https://github.com/" + repository + "/releases/"
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(base + "latest")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 300 || res.StatusCode >= 400 {
		return "", fmt.Errorf("release lookup: %s", res.Status)
	}
	loc, err := res.Location()
	if err != nil {
		return "", err
	}
	tag, ok := strings.CutPrefix(loc.String(), base+"tag/")
	if !ok || !semver.IsValid(tag) || semver.Canonical(tag) != tag || semver.Prerelease(tag) != "" {
		return "", errors.New("invalid release version")
	}
	return tag, nil
}
func update(args []string) error {
	if len(args) > 1 || len(args) == 1 && args[0] != "--check" {
		return errors.New("update [--check]")
	}
	tag, e := latestTag()
	if e != nil {
		return e
	}
	fmt.Println("Installed:", version, "Latest:", tag)
	if len(args) > 0 {
		return nil
	}
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" || !semver.IsValid(version) {
		return errors.New("self-update requires a Windows x64 release build")
	}
	if semver.Compare(tag, version) <= 0 {
		fmt.Println("Already up to date")
		return nil
	}
	base := "https://github.com/" + repository + "/releases/download/" + tag + "/"
	sums, e := download(base+"SHA256SUMS", 4096)
	if e != nil {
		return e
	}
	data, e := download(base+releaseFile, 40<<20)
	if e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	bin, e := unpack(data, sums)
	if e != nil {
		return e
	}
	if e = install(exe, bin); e != nil {
		return e
	}
	fmt.Println("Updated to", tag)
	return nil
}
