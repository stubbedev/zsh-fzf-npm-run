//go:debug containermaxprocs=0
//go:debug updatemaxprocs=0
//go:debug decoratemappings=0
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	npmrun "github.com/stubbedev/zsh-fzf-npm-run"
	"github.com/stubbedev/zsh-fzf-npm-run/internal/complete"
	"github.com/stubbedev/zsh-fzf-npm-run/internal/help"
)

const (
	usage = "usage: npm-run-comp complete --cwd DIR --current N -- WORDS..."

	commandComplete = "complete"
	commandVersion  = "version"
	flagCwd         = "--cwd"
	flagCurrent     = "--current"
	wordsMarker     = "--"

	envCacheDir = "PACKAGE_COMPLETIONS_CACHE_DIR"
	envHome     = "HOME"
	envPath     = "PATH"
	cacheSubdir = "npm-run-comp"

	exitNothing = 1
	exitUsage   = 2
)

type invocation struct {
	cwd     string
	current int
	words   []string
}

func parseComplete(args []string) invocation {
	var inv invocation
	cwdSet := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case flagCwd:
			cwdSet = i+1 < len(args)
			if cwdSet {
				i++
				inv.cwd = args[i]
			}
		case flagCurrent:
			inv.current = 0
			if i+1 < len(args) {
				i++
				if n, err := strconv.Atoi(args[i]); err == nil && n >= 0 {
					inv.current = n
				}
			}
		case wordsMarker:
			inv.words = args[i+1:]
			i = len(args)
		}
	}
	if !cwdSet {
		inv.cwd = "."
		if wd, err := os.Getwd(); err == nil {
			inv.cwd = wd
		}
	}
	return inv
}

func cacheDir() string {
	if dir, ok := os.LookupEnv(envCacheDir); ok {
		return dir
	}
	return filepath.Join(os.Getenv(envHome), ".cache", cacheSubdir)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(exitUsage)
	}
	switch args[0] {
	case commandVersion:
		fmt.Println(npmrun.Version())
		return
	case commandComplete:
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(exitUsage)
	}

	inv := parseComplete(args[1:])
	scraper := help.NewScraper(cacheDir(), os.Getenv(envPath), npmrun.Version())
	out, ok := complete.Complete(scraper, inv.cwd, inv.current, inv.words)
	if !ok {
		os.Exit(exitNothing)
	}
	_, _ = os.Stdout.Write(out)
}
