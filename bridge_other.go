//go:build !windows

package main

import "errors"

var errWindows = errors.New("Chrome bridge requires Windows")

func chromeSetup([]string) error                                  { return errWindows }
func nativeHost(string) error                                     { return errWindows }
func bridgeWait(string, transfer, string, string) ([]task, error) { return nil, errWindows }
