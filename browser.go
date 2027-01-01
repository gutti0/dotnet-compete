package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

const accountJS = `location.origin === "https://atcoder.jp" && typeof userScreenName === "string" ? userScreenName : ""`

func browser(target string, action func(context.Context, string) error) error {
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	profile := filepath.Join(root, "dotnet-compete", "browser")
	if err = os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	opts := []chromedp.ExecAllocatorOption{chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck, chromedp.UserDataDir(profile), chromedp.Flag("disable-background-mode", true)}
	if bin := os.Getenv("DOTNET_COMPETE_BROWSER"); bin != "" {
		opts = append(opts, chromedp.ExecPath(bin))
	} else if _, err := os.Stat(filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe")); os.Getenv("ProgramFiles(x86)") != "" && err == nil {
		opts = append(opts, chromedp.ExecPath(filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe")))
	}
	alloc, stop := chromedp.NewExecAllocator(context.Background(), opts...)
	defer stop()
	ctx, closeTab := chromedp.NewContext(alloc)
	defer closeTab()
	deadline, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	fmt.Println("Sign in on atcoder.jp if prompted (5 min). Dedicated profile:", profile)
	if err = chromedp.Run(deadline, chromedp.Navigate(target)); err != nil {
		return fmt.Errorf("open Chrome/Edge (set DOTNET_COMPETE_BROWSER to its executable): %w", err)
	}
	defer chromedp.Cancel(ctx)
	var user string
	for {
		if err = chromedp.Run(deadline, chromedp.Evaluate(accountJS, &user)); err == nil && user != "" {
			break
		}
		select {
		case <-deadline.Done():
			return fmt.Errorf("sign-in incomplete: %w", deadline.Err())
		case <-time.After(500 * time.Millisecond):
		}
	}
	fmt.Println("AtCoder:", user)
	if action == nil {
		return nil
	}
	var current string
	if err = chromedp.Run(deadline, chromedp.Location(&current)); err != nil {
		return err
	}
	if current != target {
		if err = chromedp.Run(deadline, chromedp.Navigate(target)); err != nil {
			return err
		}
	}
	var actual string
	if err = chromedp.Run(deadline, chromedp.Location(&current), chromedp.Evaluate(accountJS, &actual)); err != nil {
		return err
	}
	if strings.Split(current, "?")[0] != strings.Split(target, "?")[0] || actual != user {
		return errors.New("check sign-in, contest registration and task access")
	}
	return action(deadline, user)
}

func browserSamples(url string) (map[string]string, error) {
	var body string
	err := browser(url, func(ctx context.Context, _ string) error {
		return chromedp.Run(ctx, chromedp.Evaluate(`document.querySelector("#task-statement")?.outerHTML || ""`, &body))
	})
	if err != nil {
		return nil, err
	}
	return parseSamples(strings.NewReader(body))
}

// Both calls run in the signed-in tab. Only the second call has source text.
const submitJS = `async ({base, task, user, language, source}) => {
 const endpoint = base + "/submit";
 if (location.origin !== "https://atcoder.jp" || location.origin + location.pathname !== endpoint ||
     window.userScreenName !== user) throw Error("Page or account changed");
 const field = document.querySelector('select[name="data.TaskScreenName"], input[name="data.TaskScreenName"]');
 if (!field || field.value !== task) throw Error("Task mismatch. Check TASK_ID");
 const form = field.form;
 const token = form.querySelector('[name="csrf_token"]')?.value;
 const options = [...form.querySelectorAll('select[name="data.LanguageId"] option, #select-lang select option')];
 const lang = options.find(x => /^C#\s/i.test(x.text.trim()) && /\.NET/i.test(x.text) && !/AOT/i.test(x.text) && !x.disabled);
 if (!lang || !token || !/^\d+$/.test(lang.value)) throw Error("C# or submission form unavailable");
 if (source === undefined) return {id:lang.value, label:lang.text.trim()};
 if (language !== lang.value) throw Error("Language changed");
 const body = new URLSearchParams({"data.TaskScreenName":task,"data.LanguageId":language,sourceCode:source,csrf_token:token});
 const res = await fetch(endpoint,{method:"POST",mode:"same-origin",body});
 const url = new URL(res.url);
 if (res.ok && res.redirected && url.origin + url.pathname === base+"/submissions/me") return {url:res.url};
 const dom = new DOMParser().parseFromString(await res.text(),"text/html");
 const msg = dom.querySelector(".alert-danger,.error-text,.has-error .help-block")?.textContent.trim().slice(0,250);
 return {error:msg || "Unexpected response (HTTP "+res.status+")"};
}`

type request struct {
	Base     string `json:"base"`
	Task     string `json:"task"`
	User     string `json:"user"`
	Language string `json:"language,omitempty"`
	Source   string `json:"source,omitempty"`
}
type response struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	URL   string `json:"url"`
	Error string `json:"error"`
}

func formRequest(ctx context.Context, r request) (response, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return response{}, err
	}
	var result response
	err = chromedp.Run(ctx, chromedp.Evaluate("("+submitJS+")("+string(data)+")", &result, func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }))
	if err == nil && result.Error != "" {
		err = errors.New(result.Error)
	}
	return result, err
}

func submit(dir, id string, preview bool) error {
	p, err := identify(dir, id)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "Program.cs")
	code, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !utf8.Valid(code) || len(bytes.TrimSpace(code)) == 0 {
		return errors.New("expected non-empty UTF-8 Program.cs")
	}
	return browser(p.base()+"/submit?taskScreenName="+p.id, func(ctx context.Context, user string) error {
		req := request{Base: p.base(), Task: p.id, User: user}
		info, err := formRequest(ctx, req)
		if err != nil {
			return err
		}
		if info.ID == "" {
			return errors.New("no language selected")
		}
		fmt.Printf("%s / %s / %s\n%s (%d bytes)\n", p.contest, p.id, info.Label, path, len(code))
		if preview {
			fmt.Println("Preview only. Nothing sent.")
			return nil
		}
		fmt.Print("Submit? Type yes: ")
		answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil || strings.TrimSpace(answer) != "yes" {
			return errors.New("cancelled")
		}
		current, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(current, code) {
			return errors.New("file changed; cancelled")
		}
		req.Language = info.ID
		req.Source = string(code)
		result, err := formRequest(ctx, req)
		if err != nil || result.URL == "" {
			return fmt.Errorf("submission unconfirmed (%v); check %s/submissions/me before retrying", err, p.base())
		}
		fmt.Println("Submitted. Check verdict:", result.URL)
		return nil
	})
}
