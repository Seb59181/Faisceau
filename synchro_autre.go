//go:build !windows

package main

func localRoots() []string { return nil }

func pickFile(dir, name string) string { return "" }

func pickFolder(title string) string { return "" }
