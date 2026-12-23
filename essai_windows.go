//go:build essai

package main

import "os"

func init() {
	if a := os.Getenv("FAISCEAU_ARGS"); a != "" {
		moreArgs = " " + a
	}
}
