package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var heading = regexp.MustCompile(`^(入力例|出力例|Sample Input|Sample Output)\s*([0-9]+)$`)

func parseSamples(r io.Reader) (map[string]string, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	return sampleNodes(doc)
}
func sampleNodes(doc *html.Node) (map[string]string, error) {
	files := map[string]string{}
	for n := range doc.Descendants() {
		if n.Data != "h3" {
			continue
		}
		match := heading.FindStringSubmatch(strings.Join(strings.Fields(nodeText(n)), " "))
		if match == nil {
			continue
		}
		ext := ".in"
		if match[1] == "出力例" || match[1] == "Sample Output" {
			ext = ".out"
		}
		for p := n.NextSibling; p != nil; p = p.NextSibling {
			if p.Data == "h3" {
				break
			}
			if p.Data == "pre" {
				files[match[2]+ext] = strings.ReplaceAll(nodeText(p), "\r\n", "\n")
				break
			}
		}
	}
	if len(files) == 0 {
		return nil, errors.New("no samples found; check task ID or access, or add test/1.in and test/1.out manually")
	}
	for k := range files {
		base, _, _ := strings.Cut(k, ".")
		for _, ext := range []string{".in", ".out"} {
			if _, ok := files[base+ext]; !ok {
				return nil, fmt.Errorf("missing sample %s%s", base, ext)
			}
		}
	}
	return files, nil
}
func nodeText(n *html.Node) string {
	var b strings.Builder
	for x := range n.Descendants() {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		} else if x.Data == "br" {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

type problem struct{ contest, id string }

func identify(dir, id string) (problem, error) {
	contest := filepath.Base(filepath.Dir(dir))
	if id == "" {
		b, err := os.ReadFile(filepath.Join(dir, ".task-id"))
		if err == nil {
			id = strings.TrimSpace(string(b))
		} else if !os.IsNotExist(err) {
			return problem{}, err
		}
	}
	if id == "" {
		id = strings.ReplaceAll(contest, "-", "_") + "_" + strings.ToLower(filepath.Base(dir))
	}
	if !nameRE.MatchString(contest) || !nameRE.MatchString(id) {
		return problem{}, errors.New("invalid contest or task ID")
	}
	return problem{contest, id}, nil
}
func (p problem) base() string { return "https://atcoder.jp/contests/" + p.contest }
func publicSamples(url string) (map[string]string, error) {
	client := http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return parseSamples(io.LimitReader(resp.Body, 4<<20))
}
func fetch(dir, id string, live bool) error {
	p, err := identify(dir, id)
	if err != nil {
		return err
	}
	url := p.base() + "/tasks/" + p.id + "?lang=ja"
	var files map[string]string
	if !live {
		files, err = publicSamples(url)
	}
	if live || err != nil {
		if err != nil {
			fmt.Fprintln(os.Stderr, "Public fetch failed:", err, "Trying browser login.")
		}
		files, err = browserSamples(url)
		if err != nil {
			return err
		}
	}
	return saveSamples(dir, files)
}
func saveSamples(dir string, files map[string]string) error {
	var err error
	dest := filepath.Join(dir, "test")
	if err = os.MkdirAll(dest, 0755); err != nil {
		return err
	}
	for name, s := range files {
		path := filepath.Join(dest, name)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(err) {
			fmt.Println("keep", path)
			continue
		}
		if err != nil {
			return err
		}
		_, e := f.WriteString(s)
		err = f.Close()
		if e != nil {
			return e
		}
		if err != nil {
			return err
		}
		fmt.Println("saved", path)
	}
	return nil
}

// Keep draining stdout after the limit so a noisy solution cannot fill memory.
type output struct {
	buf      bytes.Buffer
	overflow bool
}

func (o *output) Write(p []byte) (int, error) {
	n := len(p)
	if left := 1<<20 - o.buf.Len(); n > left {
		p = p[:left]
		o.overflow = true
	}
	o.buf.Write(p)
	return n, nil
}
func equal(a, b string) bool {
	return strings.Join(strings.Fields(a), " ") == strings.Join(strings.Fields(b), " ")
}
func testSamples(dir, dll, id string) error {
	entries, err := os.ReadDir(filepath.Join(dir, "test"))
	if err != nil {
		return fmt.Errorf("%w; fetch samples first", err)
	}
	total, failed := 0, 0
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".in")
		if !ok || e.IsDir() || id != "" && name != id {
			continue
		}
		total++
		path := filepath.Join(dir, "test", name)
		in, err := os.ReadFile(path + ".in")
		if err != nil {
			return err
		}
		want, err := os.ReadFile(path + ".out")
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		cmd := exec.CommandContext(ctx, "dotnet", dll)
		cmd.Dir = dir
		cmd.Stdin = bytes.NewReader(in)
		var got output
		cmd.Stdout = &got
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		timedOut := ctx.Err() != nil
		cancel()
		switch {
		case timedOut:
			fmt.Println(name, "TLE")
		case err != nil:
			fmt.Println(name, "RE", err)
		case got.overflow:
			fmt.Println(name, "output > 1 MiB")
		case !equal(got.buf.String(), string(want)):
			fmt.Printf("%s WA\nwant: %.300q\n got: %.300q\n", name, want, got.buf.String())
		default:
			fmt.Println(name, "AC")
			continue
		}
		failed++
	}
	if total == 0 {
		return errors.New("no matching .in samples")
	}
	if failed > 0 {
		return fmt.Errorf("%d/%d failed", failed, total)
	}
	return nil
}
