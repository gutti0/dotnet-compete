package main

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed templates/*
var templates embed.FS
var version = "dev"
var nameRE = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]*$")

const usage = `dotnet compete new CONTEST [LETTERS]     create workspace (default ABCDEFG)
dotnet compete fetch A [TASK_ID]        download samples (login fallback)
dotnet compete live A [TASK_ID]         fetch in signed-in browser
dotnet compete login                    sign in to the dedicated browser
dotnet compete submit A [TASK_ID]       confirm and submit Program.cs
dotnet compete preview A [TASK_ID]      check form without submitting
dotnet compete run A [CASE]             run interactively or with test/CASE.in
dotnet compete test A [CASE]            compare samples (3s per case)
dotnet compete build A                  build for VS Code debugging
dotnet compete version`

func main() {
	if err := cli(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func cli(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		fmt.Println(usage)
		return nil
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Println(version)
		return nil
	}
	if len(args) == 1 && args[0] == "login" {
		return browser("https://atcoder.jp/login", nil)
	}
	if len(args) < 2 || len(args) > 3 {
		return fmt.Errorf("%s", usage)
	}
	op, target := args[0], args[1]
	extra := ""
	if len(args) == 3 {
		extra = args[2]
		if !nameRE.MatchString(extra) {
			return fmt.Errorf("invalid argument %q", extra)
		}
	}
	if op == "new" {
		return create(target, extra)
	}
	if len(target) == 1 {
		target = strings.ToUpper(target)
	}
	dir, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(dir, "Main.csproj")); err != nil {
		return err
	}
	switch op {
	case "fetch", "live":
		return fetch(dir, extra, op == "live")
	case "preview", "submit":
		return submit(dir, extra, op == "preview")
	case "build", "run", "test":
	default:
		return fmt.Errorf("%s", usage)
	}
	config := "Release"
	if op == "build" {
		config = "Debug"
	}
	cmd := exec.Command("dotnet", "build", "Main.csproj", "-c", config, "--nologo", "-v:q")
	cmd.Dir = dir
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil || op == "build" {
		return err
	}
	dll := filepath.Join("bin", config, "net10.0", "Main.dll")
	if op == "test" {
		return testSamples(dir, dll, extra)
	}
	cmd = exec.Command("dotnet", dll)
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if extra != "" {
		f, err := os.Open(filepath.Join(dir, "test", extra+".in"))
		if err != nil {
			return err
		}
		defer f.Close()
		cmd.Stdin = f
	}
	return cmd.Run()
}

func create(root, letters string) error {
	if !nameRE.MatchString(root) {
		return fmt.Errorf("invalid contest name")
	}
	if letters == "" {
		letters = "ABCDEFG"
	}
	letters = strings.ToUpper(letters)
	if !regexp.MustCompile("^[A-Z]+$").MatchString(letters) {
		return fmt.Errorf("expected letters like ABCD")
	}
	if err := os.Mkdir(root, 0755); err != nil {
		return err
	}
	files := map[string]string{}
	for _, f := range []string{"tasks.json", "launch.json", "settings.json"} {
		files[filepath.Join(".vscode", f)] = f
	}
	for _, p := range strings.Split(letters, "") {
		for _, f := range []string{"Main.csproj", "Program.cs"} {
			files[filepath.Join(p, f)] = f
		}
	}
	for path, src := range files {
		data, err := templates.ReadFile("templates/" + src)
		if err != nil {
			return err
		}
		if src == "Program.cs" {
			if custom, e := os.ReadFile("template.cs"); e == nil {
				data = custom
			} else if !os.IsNotExist(e) {
				return e
			}
		}
		dst := filepath.Join(root, path)
		if err = os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		if err = os.WriteFile(dst, data, 0644); err != nil {
			return err
		}
	}
	fmt.Println("code", root)
	return nil
}
