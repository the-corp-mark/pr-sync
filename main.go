package main

import (
	"pr-sync/cmd"
)

var (
	Version = "dev"
	Commit  = "unknown"
)

func main() {
	cmd.SetVersion(Version, Commit)
	cmd.Execute()
}
