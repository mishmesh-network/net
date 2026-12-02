// Command mmn-agent runs on every MMN Box: role selection, channel and power
// control, health checks, map reporting and points. Pre-alpha skeleton.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mishmesh-network/net/agent/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("mmn-agent", version.Version)
		return
	}
	fmt.Fprintln(os.Stderr, "mmn-agent: not implemented yet (pre-alpha). See docs/architecture/overview.md")
	os.Exit(2)
}
