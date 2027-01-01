package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const hostName = "jp.gutti0.dotnet_compete"
const nativeLimit = 1 << 20

type transfer struct {
	Contest  string          `json:"contest"`
	Task     string          `json:"task"`
	Kind     string          `json:"kind"`
	Problems []importProblem `json:"problems,omitempty"`
}
type importProblem struct {
	Label   string            `json:"label"`
	ID      string            `json:"id"`
	Samples map[string]string `json:"samples"`
}
type reply struct {
	Error  string `json:"error,omitempty"`
	Source string `json:"source,omitempty"`
}

func readFrame(r io.Reader, v any, limit uint32) error {
	var n uint32
	if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
		return err
	}
	if n == 0 || n > limit {
		return errors.New("invalid message size")
	}
	data := make([]byte, n)
	if _, err := io.ReadFull(r, data); err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
func writeFrame(w io.Writer, v any, limit int) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if len(b) > limit {
		return errors.New("message too large")
	}
	if e = binary.Write(w, binary.LittleEndian, uint32(len(b))); e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}

var sampleName = regexp.MustCompile(`^[0-9]{1,6}\.(in|out)$`)

func imported(ps []importProblem, letters string) ([]task, error) {
	seen := map[string]bool{}
	var tasks []task
	for _, p := range ps {
		if !labelRE.MatchString(p.Label) || !filepath.IsLocal(p.Label) || !nameRE.MatchString(p.ID) || seen[p.Label] {
			return nil, errors.New("invalid problem metadata")
		}
		seen[p.Label] = true
		if letters != "" && !strings.Contains(letters, p.Label) {
			continue
		}
		if len(p.Samples) == 0 {
			return nil, fmt.Errorf("%s: no samples", p.Label)
		}
		for file := range p.Samples {
			if !sampleName.MatchString(file) {
				return nil, errors.New("invalid sample name")
			}
			stem, _, _ := strings.Cut(file, ".")
			for _, suffix := range []string{".in", ".out"} {
				if _, ok := p.Samples[stem+suffix]; !ok {
					return nil, errors.New("missing sample pair")
				}
			}
		}
		tasks = append(tasks, task{label: p.Label, id: p.ID, samples: p.Samples})
	}
	if len(tasks) == 0 || letters != "" && len(tasks) != len(letters) {
		return nil, errors.New("missing tasks")
	}
	return tasks, nil
}

// One foreground command accepts one user-triggered exchange. No file paths
// or commands are supplied by the browser.
func exchange(c net.Conn, want transfer, letters, source string) ([]task, error) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	var got transfer
	var tasks []task
	err := readFrame(c, &got, 16<<20)
	if err == nil {
		switch {
		case got.Kind != want.Kind || got.Contest != want.Contest || got.Task != want.Task:
			err = errors.New("wrong page or task; restart the CLI command")
		case want.Kind == "submit":
			if len(got.Problems) > 0 || source == "" {
				err = errors.New("invalid source request")
			}
		case want.Kind == "new" || want.Kind == "fetch":
			tasks, err = imported(got.Problems, letters)
			if err == nil && want.Kind == "fetch" && (len(tasks) != 1 || tasks[0].id != want.Task) {
				err = errors.New("task mismatch")
			}
		default:
			err = errors.New("unknown operation")
		}
	}
	if err != nil {
		_ = writeFrame(c, reply{Error: err.Error()}, nativeLimit)
		return nil, err
	}
	return tasks, writeFrame(c, reply{Source: source}, nativeLimit)
}
func chromeProblem(dir, id, op string) error {
	p, e := identify(dir, id)
	if e != nil {
		return e
	}
	target := p.base() + "/tasks/" + p.id + "?lang=ja"
	var src string
	if op == "submit" {
		b, e := os.ReadFile(filepath.Join(dir, "Program.cs"))
		if e != nil {
			return e
		}
		if !utf8.Valid(b) || len(b) == 0 {
			return errors.New("expected UTF-8 Program.cs")
		}
		src = string(b)
		target = p.base() + "/submit?taskScreenName=" + p.id
		fmt.Println("Share saved Program.cs with the extension for", p.id, "(manual submission only)")
	}
	tasks, e := bridgeWait(target, transfer{Kind: op, Contest: p.contest, Task: p.id}, "", src)
	if e != nil {
		return e
	}
	if op == "submit" {
		fmt.Println("Sent to extension. Review and submit in Chrome.")
		return nil
	}
	return saveSamples(dir, tasks[0].samples)
}
