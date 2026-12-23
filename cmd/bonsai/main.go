// Command bonsai is the CLI entrypoint for the Bonsai agent workflow toolkit.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/SutraHsing/bonsai/internal/assets"
	"github.com/SutraHsing/bonsai/internal/task"
)

// version is overridden at build time via:
//
//	go build -ldflags "-X main.version=v1.2.3"
var version = "dev"

const rootUsage = `usage: bonsai <command> [args]

commands:
  init    install the workflow assets into the current directory
  update  sync installed assets against .bonsai/assets.json
  task    task lifecycle: new, list, status, advance, bind
  hook    SessionStart hook: one line naming the session task, or silence`

const taskUsage = `usage: bonsai task <command> [args]

commands:
  new <slug> <title>    create a planning task in .bonsai/tasks/{MM-DD-slug}
  list                  list unfinished tasks
  status [task]         print a task's status, title, base, branch and worktree
  advance [--worktree <dir>] [task]
                        move a task to its next status; finished archives the task directory
  bind [--session <id>] <task>
                        bind this session to a task
  refs [task]           print the task docs' inline refs as JSONL

A task argument is the full directory name or its unique slug (the name
without the MM-DD- prefix); without one, the single unfinished task is used.`

const (
	advanceUsage = "usage: bonsai task advance [--worktree <dir>] [task]"
	hookUsage    = "usage: bonsai hook session-start [--session <id>]"
	bindUsage    = "usage: bonsai task bind [--session <id>] <task>"
)

// hookTrustLine is what init and update tell the user about trusting the hook
// they just registered on platform p.
func hookTrustLine(p assets.Platform) string {
	switch p {
	case assets.PlatformClaude:
		return "Claude Code holds the hook until you accept this workspace's trust prompt; review it with /hooks"
	case assets.PlatformZCode:
		return "ZCode will ask you to trust this workspace's hook at the next session start"
	case assets.PlatformMCode:
		return "MCode needs this project's hook turned on: Settings → Hooks → Project"
	}
	return ""
}

// openCodeHookLine is what init and update say on a pass that wrote OpenCode's
// plugin. OpenCode asks for no trust: it loads the plugin by itself, so the
// one thing to tell the user is where the hook now lives and how it is
// switched off.
const openCodeHookLine = "OpenCode runs the SessionStart hook through .opencode/plugins/bonsai.js, which it loads by itself; to switch the hook off, add \"-bonsai.session-start\" to plugins in .opencode/opencode.json"

// wroteOpenCodePlugin reports whether files — what a pass wrote — holds
// OpenCode's plugin.
func wroteOpenCodePlugin(files []assets.File) bool {
	for _, f := range files {
		if f.Path == assets.OpenCodePlugin {
			return true
		}
	}
	return false
}

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("bonsai " + buildVersion())
		return
	}

	if err := run(flag.Args()); err != nil {
		var ec *exitError
		if errors.As(err, &ec) { // output already printed (conflict report)
			os.Exit(ec.code)
		}
		fmt.Fprintln(os.Stderr, "bonsai:", err)
		os.Exit(1)
	}
}

// exitError carries a non-zero exit whose report has already been printed by
// the command (the update conflict summary) — main exits with the code
// instead of re-printing the message with the bonsai: error prefix.
type exitError struct{ code int }

func (e *exitError) Error() string { return fmt.Sprintf("exit code %d", e.code) }

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(rootUsage)
	}
	switch args[0] {
	case "init":
		return runInit(args[1:])
	case "update":
		return runUpdate(args[1:])
	case "task":
		return runTask(args[1:])
	case "hook":
		return runHook(args[1:])
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], rootUsage)
	}
}

const (
	initUsage   = "usage: bonsai init [--platform claude,opencode,codex,zcode,mcode|all]"
	updateUsage = "usage: bonsai update [--force] [--platform claude,opencode,codex,zcode,mcode|all]"
)

// platformFlag collects repeated --platform values.
type platformFlag []string

func (p *platformFlag) String() string { return strings.Join(*p, ",") }

func (p *platformFlag) Set(v string) error {
	*p = append(*p, v)
	return nil
}

func joinPlatforms(platforms []assets.Platform) string {
	names := make([]string, len(platforms))
	for i, p := range platforms {
		names[i] = string(p)
	}
	return strings.Join(names, ", ")
}

func platformLabel(p assets.Platform) string {
	switch p {
	case assets.PlatformClaude:
		return "Claude Code"
	case assets.PlatformOpenCode:
		return "OpenCode"
	case assets.PlatformCodex:
		return "Codex"
	case assets.PlatformZCode:
		return "ZCode"
	case assets.PlatformMCode:
		return "MCode"
	}
	return string(p)
}

// platformNumber reports a 1-based menu choice; ok is false for non-numeric
// tokens.
func platformNumber(tok string) (int, bool) {
	if tok == "" {
		return 0, false
	}
	for _, r := range tok {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, _ := strconv.Atoi(tok)
	return n, true
}

// selectPlatforms resolves --platform values, or prompts on stdin for a line
// selection (blank/all = all, otherwise menu numbers or platform IDs).
func selectPlatforms(raw []string, stdin io.Reader) ([]assets.Platform, error) {
	if len(raw) > 0 {
		return assets.ParsePlatforms(raw)
	}
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	fmt.Println("Select platforms to install:")
	for i, p := range assets.AllPlatforms {
		fmt.Printf("  %d) %s (%s)\n", i+1, p, platformLabel(p))
	}
	fmt.Print("Platforms [all]: ")
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	input := strings.TrimSpace(line)
	if input == "" {
		if err == io.EOF {
			return nil, errors.New("no platform selected: pass --platform claude,opencode,codex,zcode,mcode or --platform all")
		}
		return assets.ParsePlatforms([]string{"all"})
	}
	tokens := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	if len(tokens) == 0 {
		return nil, errors.New("no platform selected: pass --platform claude,opencode,codex,zcode,mcode or --platform all")
	}
	values := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		if n, ok := platformNumber(tok); ok {
			if n < 1 || n > len(assets.AllPlatforms) {
				return nil, fmt.Errorf("invalid platform number %q (choose 1-%d or: claude, opencode, codex, zcode, mcode)", tok, len(assets.AllPlatforms))
			}
			values = append(values, string(assets.AllPlatforms[n-1]))
			continue
		}
		values = append(values, tok)
	}
	return assets.ParsePlatforms(values)
}

// runInit installs the workflow assets into the current directory — the
// command that establishes a project's .bonsai, so no root is looked up.
func runInit(args []string) error {
	return runInitWith(args, os.Stdin)
}

func runInitWith(args []string, stdin io.Reader) error {
	fs := cmdFlagSet("init", initUsage)
	var raw platformFlag
	fs.Var(&raw, "platform", "platforms to install (comma-separated or all; repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New(initUsage)
	}
	platforms, err := selectPlatforms(raw, stdin)
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	v := buildVersion()
	res, err := assets.Init(dir, v, platforms)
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
	fmt.Printf("manifest: %s (version %s)\n", filepath.Join(".bonsai", "assets.json"), v)
	fmt.Printf("platforms: %s\n", joinPlatforms(res.Platforms))
	if res.MCodeAgentsDir != "" {
		fmt.Printf("MCode custom agents: %s (user-level, outside the project)\n", res.MCodeAgentsDir)
	}
	for _, note := range res.HookNotes {
		fmt.Println(note)
	}
	for _, p := range res.HooksAdded {
		if line := hookTrustLine(p); line != "" {
			fmt.Println(line)
		}
	}
	if wroteOpenCodePlugin(res.Files) { // init selected opencode: the plugin was written
		fmt.Println(openCodeHookLine)
	}
	fmt.Println("\nRestart the session, then run /bonsai-start")
	return nil
}

// runUpdate syncs the installed assets against the .bonsai/assets.json
// baseline — init's counterpart for an already initialized project. A clean
// sync exits 0; conflicts are reported as the final output line and exit 1.
func runUpdate(args []string) error {
	fset := cmdFlagSet("update", updateUsage)
	force := fset.Bool("force", false, "overwrite conflicting local changes")
	var raw platformFlag
	fset.Var(&raw, "platform", "platforms to install (comma-separated or all; repeatable)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() > 0 {
		return errors.New(updateUsage)
	}
	var platforms []assets.Platform
	if len(raw) > 0 {
		var err error
		if platforms, err = assets.ParsePlatforms(raw); err != nil {
			return err
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	files, err := assets.Manifest()
	if err != nil {
		return err
	}
	v := buildVersion()
	res, err := assets.Update(dir, v, assets.FS(), files, assets.HarnessBlock(), *force, platforms)
	if err != nil {
		return err
	}
	for _, f := range res.Files {
		fmt.Println(f.Path)
	}
	for _, p := range res.Removed {
		fmt.Printf("- %s\n", p)
	}
	fmt.Printf("AGENTS.md: harness block %s\n", res.Agents)
	fmt.Printf("manifest: %s (version %s)\n", filepath.Join(".bonsai", "assets.json"), v)
	fmt.Printf("platforms: %s\n", joinPlatforms(res.Platforms))
	if res.MCodeAgentsDir != "" {
		fmt.Printf("MCode custom agents: %s (user-level, outside the project)\n", res.MCodeAgentsDir)
	}
	for _, note := range res.HookNotes {
		fmt.Println(note)
	}
	for _, p := range res.HooksAdded { // only when this pass wrote the entry: trust is asked once
		if line := hookTrustLine(p); line != "" {
			fmt.Println(line)
		}
	}
	if wroteOpenCodePlugin(res.Files) { // only when this pass wrote the plugin
		fmt.Println(openCodeHookLine)
	}
	if n := len(res.Conflicts); n > 0 {
		noun := "conflicts"
		if n == 1 {
			noun = "conflict"
		}
		fmt.Printf("\n%d %s (use --force to overwrite): %s\n", n, noun, strings.Join(res.Conflicts, ", "))
		return &exitError{code: 1}
	}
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
	case "bind":
		return runBind(rest)
	case "refs":
		return runRefs(rest)
	default:
		return fmt.Errorf("unknown task command %q\n\n%s", cmd, taskUsage)
	}
}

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
	if t.Base != "" {
		fmt.Printf("Base: %s\n", t.Base)
		if t.Branch != "" {
			fmt.Printf("Branch: %s\n", t.Branch)
		}
	}
	if t.Worktree != "" {
		fmt.Printf("Worktree: %s\n", t.Worktree)
	}
	return nil
}

// runAdvance moves a task to its next status. --worktree names the linked
// git worktree holding the task's code, recorded by the one transition that
// takes it, into coding; the options come before the task, as everywhere in
// bonsai. Given an empty value it is a usage error, not the option left
// out: Advance reads an empty string as no option at all, and would record
// the checkout without a word.
func runAdvance(args []string) error {
	fs := cmdFlagSet("task advance", advanceUsage)
	worktree := fs.String("worktree", "", "linked worktree holding the task's code")
	if err := fs.Parse(args); err != nil {
		return err
	}
	worktreeGiven := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "worktree" {
			worktreeGiven = true
		}
	})
	if worktreeGiven && *worktree == "" {
		return fmt.Errorf("--worktree needs a directory (omit it when the code lives in the checkout)\n\n%s", advanceUsage)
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
	t, err := s.Advance(name, *worktree)
	if err != nil {
		return err
	}
	fmt.Printf("%s -> %s\n", name, t.Status)
	if t.Base != "" {
		fmt.Println(baseLine(t))
	}
	if t.Worktree != "" {
		fmt.Printf("worktree: %s\n", t.Worktree)
	}
	if t.Status == task.StatusFinished {
		fmt.Printf("archived: %s\n", archivePath(name, t.FinishedAt))
	}
	return nil
}

// archivePath is where Advance moved a finished task directory:
// .bonsai/tasks/archive/<YYYY-MM>/<name>, the month read from finishedAt —
// the same moment the directory's month came from.
func archivePath(name, finishedAt string) string {
	month := finishedAt
	if len(month) > 7 {
		month = month[:7]
	}
	return filepath.Join(".bonsai", "tasks", "archive", month, name)
}

// baseLine is the line under an advance's status for a task with a base: the
// commit its changes start from, with the branch — or, where none is
// recorded, the detached HEAD it started at.
func baseLine(t task.Task) string {
	if t.Branch == "" {
		return fmt.Sprintf("base: %s (detached HEAD)", t.Base)
	}
	return fmt.Sprintf("base: %s on %s", t.Base, t.Branch)
}

// runBind records that this session works on the task, for the SessionStart
// hook to name at every session boundary. The session is --session's, else
// the environment's (task.SessionIdentity); with no valid id anywhere it is
// an error — an agent that ran it silently unbound would never know.
//
// The options come before the task, as everywhere in bonsai: flag stops at
// the first non-flag argument, so one written after the task name is left
// among the arguments, and the command answers with the usage.
func runBind(args []string) error {
	fs := cmdFlagSet("task bind", bindUsage)
	session := fs.String("session", "", "session id (default: the environment's)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(bindUsage)
	}
	envID, envPlatform := task.SessionIdentity(os.Getenv)
	id, prefix := task.ResolveSession(envID, envPlatform, *session, envID)
	if id == "" {
		if *session != "" {
			return fmt.Errorf("invalid session id %q", *session)
		}
		return errors.New("no session id (pass --session <id>)")
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	name, err := s.Resolve(fs.Arg(0))
	if err != nil {
		return err
	}
	t, err := s.Load(name)
	if err != nil {
		return err
	}
	if t.Status == task.StatusFinished {
		return fmt.Errorf("task %s is finished", name)
	}
	if err := s.Bind(name, prefix, id); err != nil {
		return err
	}
	fmt.Printf("%s -> session %s\n", name, id)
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

// runHook is the harness's entry into bonsai. The commands speak hook
// protocols on stdin and stdout rather than to a person.
func runHook(args []string) error {
	if len(args) == 0 {
		return errors.New(hookUsage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "session-start":
		return runSessionStartHook(rest, os.Stdin)
	default:
		return fmt.Errorf("unknown hook command %q\n\n%s", cmd, hookUsage)
	}
}

// sessionStartOutput is the SessionStart hook's stdout: strict JSON, the line
// offered to the agent as additional context.
type sessionStartOutput struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

// runSessionStartHook prints the one line naming the session's task — or
// nothing. A hook must never make a session start worse: outside a bonsai
// project, without a session id, or with nothing to say, it is silent and
// exits 0. An unexpected error exits 0 as well and is reported on stdout in
// place of the line, for the agent to pass on: stdout is what the harness
// reads back from a hook that exits 0 — ZCode, for one, sends that hook's
// stderr nowhere. The line is a bare plain-text line on MCode and the
// hookSpecificOutput JSON envelope elsewhere. Only a usage error, a person
// typing in a terminal, exits non-zero, through the regular path.
//
// The session id comes from the hook's stdin first, then the environment,
// then --session; task.ResolveSession takes the first valid one.
func runSessionStartHook(args []string, stdin io.Reader) error {
	fs := cmdFlagSet("hook session-start", hookUsage)
	session := fs.String("session", "", "session id (default: the hook input, else the environment)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return errors.New(hookUsage)
	}

	// The hook runs in the session's current directory, which follows a cd
	// into a task worktree — where a .bonsai/ sits with no tasks or session
	// records of its own. An anchor names the session's root: MCode sets
	// MINIMAX_PROJECT_DIR (and CLAUDE_PROJECT_DIR too), Claude Code sets
	// CLAUDE_PROJECT_DIR, and neither drifts; MINIMAX_PROJECT_DIR is tried
	// first so the intent is explicit on MCode, then CLAUDE_PROJECT_DIR, then
	// the current directory when a candidate is unset, missing, or leads
	// nowhere (ZCode sets no such variable). Bonsai's OpenCode plugin needs
	// no anchor: it starts the hook in the project root, both variables
	// cleared.
	var root string
	for _, dir := range []string{os.Getenv("MINIMAX_PROJECT_DIR"), os.Getenv("CLAUDE_PROJECT_DIR")} {
		if dir == "" {
			continue
		}
		if r, err := task.FindRootFrom(dir); err == nil {
			root = r
			break
		}
	}
	if root == "" {
		r, err := task.FindRoot()
		if err != nil {
			return nil // not a bonsai project: nothing to say
		}
		root = r
	}
	envID, envPlatform := task.SessionIdentity(os.Getenv)
	id, prefix := task.ResolveSession(envID, envPlatform, task.HookSessionID(stdin), envID, *session)
	if id == "" {
		return nil
	}
	line, err := task.NewStore(root).SessionLine(prefix, id)
	if err != nil {
		line = task.HookErrorLine(err)
	}
	if line == "" {
		return nil
	}
	// MCode injects a SessionStart hook's plain stdout, exit 0, into the
	// session context — it has no hookSpecificOutput envelope — so its line is
	// written bare; every other platform gets the JSON envelope. An error line
	// takes the same form as a normal one.
	if envPlatform == task.PlatformMCode {
		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			return hookFailed(err)
		}
		return nil
	}
	var out sessionStartOutput
	out.HookSpecificOutput.HookEventName = "SessionStart"
	out.HookSpecificOutput.AdditionalContext = line
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		return hookFailed(err)
	}
	return nil
}

// hookFailed reports a failure to write the hook's output on stderr, for
// whoever goes looking, and swallows it so the hook still exits 0 — the one
// error stdout cannot carry.
func hookFailed(err error) error {
	fmt.Fprintf(os.Stderr, "bonsai hook session-start: %v\n", err)
	return nil
}
