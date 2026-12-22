// Bonsai's SessionStart hook for OpenCode 2. `bonsai init` installs this file
// and `bonsai update` syncs it: a local edit is reported as a conflict.
//
// OpenCode has no hook configuration of its own — its hooks are plugins — so
// this one runs `bonsai hook session-start` and adds the line it prints to the
// system instructions. It is the line Claude Code and ZCode get at session
// start, resume, and compact: the session's task, or the pointer to
// /bonsai-start. Here it is computed before the first model request of each
// turn — a new user message is where a session that lives on in the
// background service is picked up again — and repeats in every request of
// that turn, compaction included. Subagents run as child sessions with no
// task of their own and get nothing.
//
// To switch the hook off, add "-bonsai.session-start" to `plugins` in
// opencode.json(c).
import { Plugin } from "@opencode/plugin"
import { spawn } from "node:child_process"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"

// TIMEOUT_MS bounds the hook the way the `timeout` of the entry the other
// platforms get bounds theirs.
const TIMEOUT_MS = 10_000

// OTHER_HARNESS_ENV are the variables the hook reads to tell the other
// harnesses apart and to find their project root (task.SessionIdentity,
// internal/task/session.go). An OpenCode server inherits them from whatever
// session started it, so they are cleared: the hook sees only the session
// named on its stdin.
const OTHER_HARNESS_ENV = [
  "CLAUDECODE",
  "CLAUDE_CODE_SESSION_ID",
  "CLAUDE_SESSION_ID",
  "ZCODE_SESSION_ID",
  "MCODE_APP_SCHEME",
  "MINIMAX_HOOKS_DIR",
  "MINIMAX_PROJECT_DIR",
  "CLAUDE_PROJECT_DIR",
]

// FIRST names the turn of a session that has not been asked anything yet.
const FIRST = Symbol("first")

export default Plugin.define({
  id: "bonsai.session-start",
  async setup(ctx) {
    // Installed at <project>/.opencode/plugins/, so the project root — where
    // the hook looks for .bonsai — is two levels up.
    const root = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..")
    const seen = new Map() // sessionID → { child, turn, line }

    await ctx.session.hook("context", async (event) => {
      // A hook that throws fails the model request, so nothing in here is
      // let to: whatever goes wrong, the request goes on without a line.
      try {
        const sessionID = event.sessionID
        let state = seen.get(sessionID)
        if (state === undefined) {
          const { parentID } = await ctx.session.get({ sessionID })
          state = { child: parentID !== undefined, turn: FIRST, line: "" }
          seen.set(sessionID, state)
        }
        if (state.child) return

        const turn = lastTurn(event.messages)
        if (state.turn !== turn) {
          state.line = await hookLine(sessionID, root)
          state.turn = turn
        }
        if (state.line !== "") event.system.push({ type: "text", text: state.line })
      } catch {
        // the request goes on without the line
      }
    })
  },
})

// lastTurn names the turn a request belongs to: the id of its latest user
// message — a prompt, a steer, a subagent's report — or null when it has none.
function lastTurn(messages) {
  const last = messages.findLast((message) => message.role === "user")
  return last === undefined ? null : last.id
}

// hookLine runs the SessionStart hook for sessionID, in the project root, and
// returns the line it prints — "" when it prints none. The hook is silent
// outside a bonsai project and with nothing to say; a bonsai that is missing,
// slow, or unintelligible is silent the same way.
function hookLine(sessionID, root) {
  const env = { ...process.env }
  for (const key of OTHER_HARNESS_ENV) delete env[key]
  env.OPENCODE = "1"
  env.OPENCODE_SESSION_ID = sessionID
  return new Promise((done) => {
    const child = spawn("bonsai", ["hook", "session-start"], { cwd: root, env, stdio: ["pipe", "pipe", "pipe"] })
    let stdout = ""
    let timer
    const finish = (line) => {
      clearTimeout(timer)
      done(line)
    }
    timer = setTimeout(() => {
      child.kill()
      finish("")
    }, TIMEOUT_MS)
    child.stdout.setEncoding("utf8")
    child.stdout.on("data", (chunk) => {
      if (stdout.length < 65536) stdout += chunk
    })
    child.stderr.resume()
    child.on("error", () => finish(""))
    child.on("close", () => finish(contextOf(stdout)))
    child.stdin.on("error", () => {})
    child.stdin.end(JSON.stringify({ session_id: sessionID, hook_event_name: "SessionStart", cwd: root }))
  })
}

// contextOf returns the additionalContext of the hookSpecificOutput envelope
// the hook prints (cmd/bonsai's sessionStartOutput); anything else is no line.
function contextOf(stdout) {
  try {
    const context = JSON.parse(stdout).hookSpecificOutput.additionalContext
    return typeof context === "string" ? context : ""
  } catch {
    return ""
  }
}
