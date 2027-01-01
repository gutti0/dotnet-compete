package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/html"
)

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

var labelRE = regexp.MustCompile("^[A-Z][A-Z0-9_-]{0,15}$")

func contestTasks(contest, list, printPage, letters string) ([]task, error) {
	index, e := html.Parse(strings.NewReader(list))
	if e != nil {
		return nil, e
	}
	prefix := "/contests/" + contest + "/tasks/"
	var tasks []task
	seen := map[string]bool{}
	for n := range index.Descendants() {
		if n.Data != "a" {
			continue
		}
		id, ok := strings.CutPrefix(attr(n, "href"), prefix)
		if !ok || !nameRE.MatchString(id) || seen[id] {
			continue
		}
		label := strings.TrimSpace(nodeText(n))
		if !labelRE.MatchString(label) {
			continue
		}
		seen[id] = true
		tasks = append(tasks, task{label: label, id: id})
	}
	if len(tasks) == 0 {
		return nil, errors.New("task list unavailable; check start time and registration")
	}
	page, e := html.Parse(strings.NewReader(printPage))
	if e != nil {
		return nil, e
	}
	statements := map[string]*html.Node{}
	label := ""
	for n := range page.Descendants() {
		if strings.Contains(" "+attr(n, "class")+" ", " h2 ") {
			label, _, _ = strings.Cut(strings.TrimSpace(nodeText(n)), " - ")
		}
		if attr(n, "id") == "task-statement" && label != "" {
			statements[label] = n
			label = ""
		}
	}
	var result []task
	for _, t := range tasks {
		if letters != "" && !strings.Contains(letters, t.label) {
			continue
		}
		stmt := statements[t.label]
		if stmt == nil {
			return nil, fmt.Errorf("missing statement for %s", t.label)
		}
		t.samples, e = sampleNodes(stmt)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", t.label, e)
		}
		result = append(result, t)
	}
	if len(result) == 0 || letters != "" && len(result) != len(letters) {
		return nil, fmt.Errorf("check requested tasks %q", letters)
	}
	return result, nil
}

func publicPage(url string) (string, error) {
	client := http.Client{Timeout: 20 * time.Second}
	res, e := client.Get(url)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.Request.URL.Path == "/login" {
		return "", fmt.Errorf("task access: %s", res.Status)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	return string(b), e
}

func downloadContest(contest, letters string) ([]task, error) {
	base := "https://atcoder.jp/contests/" + contest
	index, printURL := base+"/tasks?lang=ja", base+"/tasks_print?lang=ja"
	list, e := publicPage(index)
	var all string
	if e == nil && strings.Contains(list, "/contests/"+contest+"/tasks/") {
		all, e = publicPage(printURL)
		if e == nil && strings.Contains(all, "task-statement") {
			return contestTasks(contest, list, all, letters)
		}
	}
	fmt.Println("Trying signed-in browser for", contest)
	e = browser(index, func(ctx context.Context, user string) error {
		return chromedp.Run(ctx, chromedp.OuterHTML("html", &list, chromedp.ByQuery),
			chromedp.Navigate(printURL), chromedp.OuterHTML("html", &all, chromedp.ByQuery))
	})
	if e != nil {
		return nil, e
	}
	return contestTasks(contest, list, all, letters)
}
