//go:build essai

package main

import (
	"os"
	"os/exec"
	"time"
)

// Compilé seulement avec « -tags essai » : serveur local et fausse fenêtre. Absent de la version publiée.
func init() {
	if len(os.Args) > 1 && os.Args[1] == "--dort" {
		d, _ := time.ParseDuration(os.Getenv("FAISCEAU_DORT"))
		time.Sleep(d)
		os.Exit(0)
	}
	if u := os.Getenv("FAISCEAU_MAJ"); u != "" {
		releases = u
		anyPort = true
		firstPage, idle = 3*time.Second, 3*time.Second
		exe, _ := os.Executable()
		fakeWindow = func() *window_ {
			c := exec.Command(exe, "--dort")
			if c.Start() != nil {
				return nil
			}
			return &window_{pid: c.Process.Pid, wait: func() { c.Wait() }}
		}
	}
}
