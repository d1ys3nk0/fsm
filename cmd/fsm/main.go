package main

import (
	"github.com/d1ys3nk0/fsm/internal/fsm"
	_ "github.com/d1ys3nk0/fsm/internal/gitext"
	"os"
)

var version = "dev"
var commit = "unknown"

func main() {
	fsm.Version = version
	fsm.Commit = commit
	os.Exit(fsm.Run(os.Args[1:], os.Stdout, os.Stderr))
}
