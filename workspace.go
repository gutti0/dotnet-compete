package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

func configPath() (string, error) {
	root, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(root, "dotnet-compete", "template.path"), nil
}

func readTemplate(path string) ([]byte, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	if !utf8.Valid(b) || strings.TrimSpace(string(b)) == "" {
		return nil, fmt.Errorf("expected nonempty UTF-8 template: %s", path)
	}
	return b, nil
}
func templateCommand(args []string) error {
	cfg, e := configPath()
	if e != nil {
		return e
	}
	switch {
	case len(args) == 0 || len(args) == 1 && args[0] == "show":
		b, e := os.ReadFile(cfg)
		if os.IsNotExist(e) {
			fmt.Println("No registered template (local template.cs or built-in)")
			return nil
		}
		if e != nil {
			return e
		}
		fmt.Println(string(b))
		return nil
	case len(args) == 1 && args[0] == "reset":
		if e = os.Remove(cfg); os.IsNotExist(e) {
			return nil
		}
		return e
	case len(args) == 2 && args[0] == "set":
		path, e := filepath.Abs(args[1])
		if e != nil {
			return e
		}
		if _, e = readTemplate(path); e != nil {
			return e
		}
		if e = os.MkdirAll(filepath.Dir(cfg), 0700); e != nil {
			return e
		}
		if e = os.WriteFile(cfg, []byte(path), 0600); e != nil {
			return e
		}
		fmt.Println("Registered:", path)
		return nil
	}
	return errors.New("template [show | set FILE | reset]")
}
func loadTemplate(override string) ([]byte, error) {
	if override != "" {
		return readTemplate(override)
	}
	cfg, e := configPath()
	if e != nil {
		return nil, e
	}
	b, e := os.ReadFile(cfg)
	if e == nil {
		return readTemplate(string(b))
	}
	if !os.IsNotExist(e) {
		return nil, e
	}
	b, e = readTemplate("template.cs")
	if !os.IsNotExist(e) {
		return b, e
	}
	return templates.ReadFile("templates/Program.cs")
}

type task struct {
	label, id string
	samples   map[string]string
}

func newContest(args []string) error {
	var offline, chrome bool
	var override string
	var params []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--chrome":
			chrome = true
		case "--offline":
			offline = true
		case "--template":
			i++
			if i == len(args) || args[i] == "" {
				return errors.New("--template needs a file")
			}
			override = args[i]
		default:
			params = append(params, args[i])
		}
	}
	if len(params) < 1 || len(params) > 2 || !nameRE.MatchString(params[0]) {
		return errors.New("new CONTEST [LETTERS] [--offline] [--template FILE]")
	}
	root := strings.ToLower(params[0])
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		return fmt.Errorf("cannot create %s: check existing directory", root)
	}
	letters := ""
	if len(params) == 2 {
		letters = strings.ToUpper(params[1])
	}
	if !regexp.MustCompile("^[A-Z]*$").MatchString(letters) {
		return errors.New("expected letters like ABCD")
	}
	code, err := loadTemplate(override)
	if err != nil {
		return err
	}
	var tasks []task
	if chrome && offline {
		return errors.New("choose either --chrome or --offline")
	}
	if chrome {
		tasks, err = bridgeWait("https://atcoder.jp/contests/"+root+"/tasks?lang=ja", transfer{Kind: "new", Contest: root}, letters, "")
		if err != nil {
			return err
		}
	} else if offline {
		if letters == "" {
			letters = "ABCDEFG"
		}
		for _, label := range strings.Split(letters, "") {
			tasks = append(tasks, task{label: label})
		}
	} else {
		tasks, err = downloadContest(root, letters)
		if err != nil {
			return fmt.Errorf("%w (use --offline for local creation)", err)
		}
	}
	return writeContest(root, tasks, code)
}
func writeContest(root string, tasks []task, code []byte) error {
	if err := os.Mkdir(root, 0755); err != nil {
		return err
	}
	put := func(sub, file string, data []byte) error {
		dst := filepath.Join(root, sub)
		if err := os.MkdirAll(dst, 0755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, file), data, 0644)
	}
	for _, name := range []string{"tasks.json", "launch.json", "settings.json"} {
		data, err := templates.ReadFile("templates/" + name)
		if err != nil {
			return err
		}
		if err = put(".vscode", name, data); err != nil {
			return err
		}
	}
	proj, err := templates.ReadFile("templates/Main.csproj")
	if err != nil {
		return err
	}
	var links strings.Builder
	for _, t := range tasks {
		if err = put(t.label, "Program.cs", code); err != nil {
			return err
		}
		if err = put(t.label, "Main.csproj", proj); err != nil {
			return err
		}
		if t.id != "" {
			if err = put(t.label, ".task-id", []byte(t.id)); err != nil {
				return err
			}
			fmt.Fprintf(&links, "- [%s](https://atcoder.jp/contests/%s/tasks/%s)\n", t.label, root, t.id)
			if err = saveSamples(filepath.Join(root, t.label), t.samples); err != nil {
				return err
			}
		}
	}
	if links.Len() > 0 {
		if err = put("", "TASKS.md", []byte(links.String())); err != nil {
			return err
		}
	}
	fmt.Println("code", root)
	return nil
}
