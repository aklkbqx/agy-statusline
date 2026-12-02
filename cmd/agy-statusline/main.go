package main

import (
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/aklkbqx/agy-statusline/internal/cli"
	"github.com/aklkbqx/agy-statusline/internal/hud"
)

var (
	version = "0.2.0"
	buildID = "dev"
)

func main() {
	// Hot path when invoked by Antigravity CLI with piped JSON on stdin and no CLI flags.
	if len(os.Args) == 1 {
		if info, err := os.Stdin.Stat(); err == nil && (info.Mode()&os.ModeCharDevice) == 0 {
			runtime.GOMAXPROCS(1)
			debug.SetGCPercent(-1)
			if out := hud.RenderReader(os.Stdin, time.Now().UTC(), os.Getenv); out != "" {
				_, _ = os.Stdout.WriteString(out + "\n")
			}
			return
		}
	}
	if len(os.Args) >= 2 && (os.Args[1] == "render" || os.Args[1] == "_refresh-git") {
		runtime.GOMAXPROCS(1)
		debug.SetGCPercent(-1)
	}

	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, version, buildID, os.Getenv))
}
