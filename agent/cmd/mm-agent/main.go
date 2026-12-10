// SPDX-License-Identifier: GPL-3.0-or-later

// Command mm-agent runs on every MishMesh Box.
//
//	mm-agent boot            apply mm.conf and provisioning (systemd oneshot, every boot)
//	mm-agent serve           run the local web panel
//	mm-agent status          print the node status as JSON
//	mm-agent hash-password   read a password on stdin, print its panel hash
//	mm-agent -version        print the version
//
// Every command accepts -root DIR to run against a fake root directory
// (tests, development on a laptop); the default is "/".
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/mishmesh-network/net/agent/internal/node"
	"github.com/mishmesh-network/net/agent/internal/panel"
	"github.com/mishmesh-network/net/agent/internal/passwd"
	"github.com/mishmesh-network/net/agent/internal/paths"
	"github.com/mishmesh-network/net/agent/internal/system"
	"github.com/mishmesh-network/net/agent/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = usage
	flag.Parse()
	if *showVersion {
		fmt.Println("mm-agent", version.Version)
		return
	}
	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}
	cmd, args := flag.Arg(0), flag.Args()[1:]
	var err error
	switch cmd {
	case "boot":
		err = runBoot(args)
	case "serve":
		err = runServe(args)
	case "status":
		err = runStatus(args)
	case "hash-password":
		err = runHash()
	case "version":
		fmt.Println("mm-agent", version.Version)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mm-agent:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "usage: mm-agent [-version] boot|serve|status|hash-password [-root DIR] [-listen ADDR] [-dry-run]\n")
}

type common struct {
	root   string
	dryRun bool
}

func flags(name string, args []string, extra func(*flag.FlagSet)) (common, error) {
	var c common
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.StringVar(&c.root, "root", "/", "root directory (use a fake root for development)")
	fs.BoolVar(&c.dryRun, "dry-run", false, "record OS commands instead of running them")
	if extra != nil {
		extra(fs)
	}
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	if c.root != "/" {
		c.dryRun = true // never touch the real system from a fake root
	}
	return c, nil
}

func open(c common) (*node.Node, error) {
	var r system.Runner = system.Exec{}
	if c.dryRun {
		r = &logRunner{}
	}
	p := paths.New(c.root)
	if !c.dryRun {
		if err := p.MigrateLegacy(); err != nil {
			log.Printf("migrate: %v", err)
		}
	}
	return node.Open(p, r)
}

// logRunner prints commands instead of running them.
type logRunner struct{ system.Recorder }

func (l *logRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	log.Printf("dry-run: %s %s", name, strings.Join(args, " "))
	return l.Recorder.Run(ctx, name, args...)
}

func runBoot(args []string) error {
	c, err := flags("boot", args, nil)
	if err != nil {
		return err
	}
	n, err := open(c)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	prov, perr := loadProvision(n.P)
	notes, err := n.Boot(ctx, prov)
	if perr != nil {
		notes = strings.TrimPrefix(notes+"; provisioning: "+perr.Error(), "; ")
	}
	if notes != "" {
		log.Printf("boot: %s", notes)
	}
	if err != nil {
		return err
	}
	if prov != nil {
		// The secrets are now in the encrypted store: wipe the slot and file.
		if err := clearProvision(n.P); err != nil {
			log.Printf("boot: %v", err)
		}
	}
	line := fmt.Sprintf("MM-BOOT-OK %s %s", n.ID.ID(), version.Version)
	fmt.Println(line)
	if !c.dryRun {
		if f, err := os.OpenFile("/dev/console", os.O_WRONLY, 0); err == nil {
			fmt.Fprintln(f, line)
			f.Close()
		}
	}
	return nil
}

// loadProvision reads a personal image's provisioning data and
// clearProvision erases it once applied (see provision.go).
var (
	loadProvision  = func(paths.Paths) (*node.Provisioned, error) { return nil, nil }
	clearProvision = func(paths.Paths) error { return nil }
)

func runServe(args []string) error {
	var listen string
	c, err := flags("serve", args, func(fs *flag.FlagSet) {
		fs.StringVar(&listen, "listen", ":80", "listen address")
	})
	if err != nil {
		return err
	}
	n, err := open(c)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              listen,
		Handler:           panel.New(n).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      7 * time.Minute, // router drivers may take minutes
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	log.Printf("panel: %s (node %s, root %s)", listen, n.ID.ID(), filepath.Clean(c.root))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func runStatus(args []string) error {
	c, err := flags("status", args, nil)
	if err != nil {
		return err
	}
	n, err := open(c)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(n.Status(context.Background()))
}

func runHash() error {
	pw, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && pw == "" {
		return errors.New("no password on stdin")
	}
	h, err := passwd.Hash(strings.TrimRight(pw, "\r\n"))
	if err != nil {
		return err
	}
	fmt.Println(h)
	return nil
}
