//go:build !windows

package main

import (
	"fmt"
	"syscall"
	"time"
)

func openWindow(url string) *window_ {
	if fakeWindow != nil {
		return fakeWindow()
	}
	fmt.Println(url)
	return nil
}

func openDir(d string) { fmt.Println("open", d) }

func waitPID(pid int) {
	for syscall.Kill(pid, 0) == nil {
		time.Sleep(200 * time.Millisecond)
	}
}

func alert(title, text string) { fmt.Println(title+" :", text) }

func registerVersion() {}
