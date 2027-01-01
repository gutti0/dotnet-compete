package main

import (
	"bytes"
	"net"
	"testing"
)

func TestBridge(t *testing.T) {
	want := transfer{Contest: "abc350", Kind: "submit", Task: "abc350_a"}
	for _, tc := range []struct {
		contest, id string
		ok          bool
	}{{"abc350", "abc350_a", true}, {"abc350", "abc350_b", false}, {"abc351", "abc350_a", false}} {
		server, client := net.Pipe()
		done := make(chan error, 1)
		go func() { _, e := exchange(server, want, "", "Console.WriteLine(1);"); done <- e }()
		if err := writeFrame(client, transfer{Contest: tc.contest, Kind: "submit", Task: tc.id}, nativeLimit); err != nil {
			t.Fatal(err)
		}
		var r reply
		if err := readFrame(client, &r, nativeLimit); err != nil {
			t.Fatal(err)
		}
		client.Close()
		if err := <-done; (err == nil) != tc.ok || (r.Source != "") != tc.ok {
			t.Fatal(r, err)
		}
	}
}
func TestImportValidation(t *testing.T) {
	p := importProblem{Label: "A", ID: "abc350_a", Samples: map[string]string{"1.in": "a", "1.out": "b"}}
	if _, e := imported([]importProblem{p}, ""); e != nil {
		t.Fatal(e)
	}
	p.Samples["../Program.cs"] = "bad"
	if _, e := imported([]importProblem{p}, ""); e == nil {
		t.Fatal("accepted unsafe sample")
	}
	var msg transfer
	if readFrame(bytes.NewReader([]byte{255, 255, 255, 255}), &msg, 16<<20) == nil {
		t.Fatal("oversized message")
	}
}
