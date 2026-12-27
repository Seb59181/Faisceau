//go:build !windows

package main

import "runtime"

var usingNative bool

func nativeVersion() string          { return "" }
func openNative(url string) *window_ { return nil }
func osVersion() string              { return runtime.GOOS }
func needWebView()                   {}
func showExisting() bool             { return false }
