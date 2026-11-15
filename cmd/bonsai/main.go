// Command bonsai is the CLI entrypoint for the Bonsai agent workflow toolkit.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SutraHsing/bonsai/internal/assets"
	"github.com/SutraHsing/bonsai/internal/task"
)

// version is overridden at build time via:
//
//	go build -ldflags "-X main.version=x.y.z"
var version = "dev"

const rootUsage = `usage: bonsai <command> [args]

commands:
  init    install the workflow assets into the current directory
  task    task lifecycle: new, list, status, advance`

const taskUsage = `usage: bonsai task <command> [args]

commands:
  new <slug> <title>    create a planning task in .bonsai/tasks/{MM-DD-slug}
  list                  list unfinished tasks
  status [task]         print a task's status and title
  advance [task]        move a task to its next status
  refs [task]           print the task docs' inline refs as JSONL

A task argument is the full directory name or its unique slug (the name
without the MM-DD- prefix); without one, the single unfinished task is used.`

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("bonsai " + version)
		return
	}

	if err := run(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "bonsai:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(rootUsage)
	}
	switch args[0] {
	case "init":
		return runInit(args[1:])
	case "task":
		return runTask(args[1:])
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], rootUsage)
	}
}

// runInit installs the workflow assets into the current directory — the
// command that establishes a project's .bonsai, so no root is looked up.
func runInit(args []string) error {
	fs := cmdFlagSet("init", "usage: bonsai init")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New("usage: bonsai init")
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	res, err := assets.Init(dir, version)
	if err != nil {
		return err
	}
	for _, f := range res.Files {
		fmt.Println(f.Path)
	}
	for _, l := range res.Links {
		fmt.Printf("%s -> %s\n", l.Path, l.Target)
	}
	fmt.Printf("AGENTS.md: harness block %s\n", res.Agents)
	if res.CLAUDE {
		fmt.Println("CLAUDE.md -> AGENTS.md")
	}
	fmt.Printf("manifest: %s (version %s)\n", filepath.Join(".bonsai", "assets.json"), version)
	fmt.Println("\nRestart the session, then run /bonsai:start")
	return nil
}

func runTask(args []string) error {
	if len(args) == 0 {
		return errors.New(taskUsage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "new":
		return runNew(rest)
	case "list":
		return runList(rest)
	case "status":
		return runStatus(rest)
	case "advance":
		return runAdvance(rest)
	case "refs":
		return runRefs(rest)
	default:
		return fmt.Errorf("unknown task command %q\n\n%s", cmd, taskUsage)
	}
}

// cmdFlagSet builds one FlagSet per subcommand; none take flags yet.
func cmdFlagSet(name, usage string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Usage = func() { fmt.Fprintln(fs.Output(), usage) }
	return fs
}

// openStore locates the project root and returns its task store.
func openStore() (*task.Store, error) {
	root, err := task.FindRoot()
	if err != nil {
		return nil, err
	}
	return task.NewStore(root), nil
}

func runNew(args []string) error {
	fs := cmdFlagSet("task new", "usage: bonsai task new <slug> <title>")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) < 2 {
		return errors.New("usage: bonsai task new <slug> <title>")
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	name, err := s.New(rest[0], strings.Join(rest[1:], " "))
	if err != nil {
		return err
	}
	fmt.Println(filepath.Join(".bonsai", "tasks", name))
	return nil
}

func runList(args []string) error {
	fs := cmdFlagSet("task list", "usage: bonsai task list")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New("usage: bonsai task list")
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	entries, err := s.List()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Task.Status == task.StatusFinished {
			continue
		}
		fmt.Printf("%s\t%s\t%s\n", e.Dir, e.Task.Status, e.Task.Title)
	}
	return nil
}

// taskArg returns the optional task argument, empty when absent.
func taskArg(fs *flag.FlagSet) (string, error) {
	if fs.NArg() > 1 {
		return "", fmt.Errorf("too many arguments\n\n%s", taskUsage)
	}
	if fs.NArg() == 1 {
		return fs.Arg(0), nil
	}
	return "", nil
}

func runStatus(args []string) error {
	fs := cmdFlagSet("task status", "usage: bonsai task status [task]")
	if err := fs.Parse(args); err != nil {
		return err
	}
	arg, err := taskArg(fs)
	if err != nil {
		return err
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	name, err := s.Resolve(arg)
	if err != nil {
		return err
	}
	t, err := s.Load(name)
	if err != nil {
		return err
	}
	fmt.Printf("Status: %s\n", t.Status)
	fmt.Printf("Title: %s\n", t.Title)
	return nil
}

func runAdvance(args []string) error {
	fs := cmdFlagSet("task advance", "usage: bonsai task advance [task]")
	if err := fs.Parse(args); err != nil {
		return err
	}
	arg, err := taskArg(fs)
	if err != nil {
		return err
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	name, err := s.Resolve(arg)
	if err != nil {
		return err
	}
	t, err := s.Advance(name)
	if err != nil {
		return err
	}
	fmt.Printf("%s -> %s\n", name, t.Status)
	return nil
}

func runRefs(args []string) error {
	fs := cmdFlagSet("task refs", "usage: bonsai task refs [task]")
	if err := fs.Parse(args); err != nil {
		return err
	}
	arg, err := taskArg(fs)
	if err != nil {
		return err
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	name, err := s.Resolve(arg)
	if err != nil {
		return err
	}
	refs, err := s.Refs(name)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	for _, r := range refs {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return nil
}
