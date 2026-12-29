package main

import (
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/SutraHsing/bonsai/internal/panel"
)

const mcpUsage = `usage: bonsai mcp [--directory <dir>] [--page <file>]

Serves the Bonsai panels over MCP on stdio: the session task snapshot, the
task docs, and change notifications. Run by the panel hosts, not by hand.`

// runMCP is the panel hosts' entry: an MCP server on stdio for one project
// directory. Everything ends in exit 0 — stdin's end, a signal, a closed
// stdout — since a panel that stops being watched has nothing to report.
func runMCP(args []string) error {
	return runMCPWith(args, os.Stdin, os.Stdout)
}

// runMCPWith is runMCP with the streams given, so tests can drive the server
// without a process around it.
func runMCPWith(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := cmdFlagSet("mcp", mcpUsage)
	directory := fs.String("directory", "", "project directory to read (default: the working directory)")
	page := fs.String("page", "", "file served as ui://bonsai/panel.html")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New(mcpUsage)
	}
	dir := *directory
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		dir = wd
	}
	// A signal ends the server quietly: the host that sent it has stopped,
	// and there is nothing to say on the way out.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	go func() {
		<-stop
		os.Exit(0)
	}()
	panel.New(dir, buildVersion(), *page).Serve(stdin, stdout)
	return nil
}
