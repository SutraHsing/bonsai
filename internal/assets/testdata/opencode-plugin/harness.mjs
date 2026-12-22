// harness.mjs runs Bonsai's OpenCode plugin under a stand-in for OpenCode 2
// and checks one scenario of its contract. TestOpenCodePluginContract
// (plugin_test.go) runs it as
//
//	node harness.mjs <plugin.js> <work dir> <scenario>
//
// with the plugin at <work dir>/project/.opencode/plugins/bonsai.js, where
// `bonsai init` puts it, so the project root it computes from its own
// location is <work dir>/project. OpenCode is stood in for on every side the
// plugin touches: @opencode/plugin resolves — through module.registerHooks,
// the mechanism OpenCode resolves it with — to a module whose Plugin.define
// is the identity function; ctx offers session.get and session.hook, the
// latter recording the callback for the harness to fire; and a fake bonsai
// comes first on PATH, leaving what it was given under <work dir>/fake.
//
// The harness's own environment carries a stale OPENCODE_SESSION_ID and the
// other harnesses' variables, as a server started from inside another
// harness does, so the scenarios can check that the plugin clears them.
//
// Exit 0 when the scenario holds; 1 with the failed checks on stderr; 3 when
// this node has no module.registerHooks (below 22.15).
import * as nodeModule from "node:module"
import { chmodSync, existsSync, mkdirSync, readFileSync, realpathSync, rmSync, writeFileSync } from "node:fs"
import { delimiter, dirname, join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

const [pluginArg, workArg, scenario] = process.argv.slice(2)
if (!pluginArg || !workArg || !scenario) {
  console.error("usage: node harness.mjs <plugin.js> <work dir> <scenario>")
  process.exit(2)
}
if (typeof nodeModule.registerHooks !== "function") {
  console.error(`node ${process.version} has no module.registerHooks; the harness needs 22.15 or later`)
  process.exit(3)
}

// The stand-in for the plugin SDK: Plugin.define hands the definition back.
nodeModule.registerHooks({
  resolve(specifier, context, nextResolve) {
    if (specifier === "@opencode/plugin") {
      const source = "export const Plugin = { define: (definition) => definition }"
      return { url: "data:text/javascript," + encodeURIComponent(source), shortCircuit: true }
    }
    return nextResolve(specifier, context)
  },
})

const pluginPath = resolve(pluginArg)
const work = resolve(workArg)
const PROJECT = resolve(dirname(pluginPath), "..", "..") // the root the plugin computes
const BIN = join(work, "bin") // the fake bonsai, first on PATH
const EMPTY = join(work, "empty") // a PATH with no bonsai of any kind
const FAKE = join(work, "fake") // where the fake bonsai leaves what it saw

// LINE is the line the fake bonsai prints by default, inside the envelope
// `bonsai hook session-start` prints it in.
const LINE = "[bonsai] session task: 12-22-demo (planning) → bonsai-plan"
const envelope = (line) =>
  JSON.stringify({ hookSpecificOutput: { hookEventName: "SessionStart", additionalContext: line } })

// OTHER_HARNESS_ENV are the variables the hook reads to tell the other
// harnesses apart and to find their project root. Each is set here to a
// stale value, and the hook's subprocess must carry none of them.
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

// The fake bonsai: it records a call, what reached its stdin, its working
// directory and environment, then prints FAKE_STDOUT — or hangs.
const FAKE_BONSAI = [
  "#!/bin/sh",
  'echo call >> "$FAKE/log"',
  'cat > "$FAKE/stdin"',
  'pwd -P > "$FAKE/cwd"',
  'env > "$FAKE/env"',
  'if [ -n "${FAKE_HANG:-}" ]; then exec sleep 30; fi',
  "printf '%s\\n' \"$FAKE_STDOUT\"",
  "",
].join("\n")

const realPath = process.env.PATH ?? ""
for (const dir of [BIN, EMPTY]) {
  mkdirSync(dir, { recursive: true })
}
rmSync(FAKE, { recursive: true, force: true })
mkdirSync(FAKE, { recursive: true })
writeFileSync(join(BIN, "bonsai"), FAKE_BONSAI)
chmodSync(join(BIN, "bonsai"), 0o755)

process.env.PATH = [BIN, realPath].join(delimiter)
process.env.FAKE = FAKE
process.env.FAKE_STDOUT = envelope(LINE)
for (const key of OTHER_HARNESS_ENV) {
  process.env[key] = "stale"
}
process.env.OPENCODE = "stale"
process.env.OPENCODE_SESSION_ID = "ses_stale"

const failures = []
const check = (ok, message) => {
  if (!ok) failures.push(message)
}

// read returns what the fake bonsai left under name.
const read = (name) => readFileSync(join(FAKE, name), "utf8")

// ran checks how many times the fake bonsai ran.
const ran = (want) => check(calls() === want, `bonsai ran ${calls()} time(s), want ${want}`)
const calls = () => (existsSync(join(FAKE, "log")) ? read("log").trim().split("\n").length : 0)

// childEnv is the environment the fake bonsai ran under, as `env` listed it.
function childEnv() {
  const env = {}
  for (const line of read("env").split("\n")) {
    const eq = line.indexOf("=")
    if (eq > 0) {
      env[line.slice(0, eq)] = line.slice(eq + 1)
    }
  }
  return env
}

// BASE is the system instructions a request arrives with.
const BASE = [{ type: "text", text: "You are a coding agent." }]

// request is what a context hook receives: the session, the system
// instructions, and the messages so far.
function request(sessionID, messages) {
  return {
    sessionID,
    model: { providerID: "stub", modelID: "stub" },
    system: BASE.map((part) => ({ ...part })),
    messages,
    options: {},
    agent: "build",
    tools: {},
  }
}

const user = (id) => ({ id, role: "user", content: [{ type: "text", text: "hello" }] })
const assistant = (id) => ({ id, role: "assistant", content: [{ type: "tool-call", toolCallID: id, toolName: "bash" }] })
const tool = (id) => ({ id, role: "tool", content: [{ type: "tool-result", toolCallID: id, output: "ok" }] })

// gained checks that the hook added exactly the lines to the request's
// system — each as one text part at the end — and nothing else.
function gained(event, lines) {
  const got = event.system.slice(BASE.length)
  const want = lines.map((text) => ({ type: "text", text }))
  check(JSON.stringify(got) === JSON.stringify(want), `system gained ${JSON.stringify(got)}, want ${JSON.stringify(want)}`)
}

// fire runs the hook on event the way OpenCode does. One that throws fails
// the model request there, so a throw fails the scenario.
async function fire(hook, event) {
  try {
    await hook(event)
  } catch (err) {
    failures.push(`the hook threw: ${err && err.stack ? err.stack : err}`)
  }
}

// ask fires the hook on a request of sessionID carrying messages, and
// leaves the event to be read.
async function ask(hook, sessionID, messages) {
  const event = request(sessionID, messages)
  await fire(hook, event)
  return event
}

// standIn sets the plugin up on a ctx whose session answers from table —
// table.child names a subagent's session, which has a parentID; table.fork
// a forked one, which has fork.sessionID and no parentID — and throws for
// its first blind lookups. It returns the hooks the plugin registered.
async function standIn(table, blind = 0) {
  const registered = []
  let lookups = 0
  const session = {
    async hook(name, fn) {
      registered.push({ name, fn })
    },
    async get({ sessionID }) {
      lookups++
      if (lookups <= blind) {
        throw new Error("session not found (yet)")
      }
      const info = { id: sessionID }
      if (table.child === sessionID) {
        info.parentID = "ses_parent"
      }
      if (table.fork === sessionID) {
        info.fork = { sessionID: "ses_forked" }
      }
      return info
    },
  }
  const plugin = (await import(pathToFileURL(pluginPath).href)).default
  await plugin.setup({ session })
  check(
    registered.length === 1 && registered[0].name === "context",
    `setup registered [${registered.map((h) => h.name).join(", ")}], want one context hook`,
  )
  return registered.map((h) => h.fn)
}

const scenarios = {
  // The first request of a top-level session: the line is there, the hook
  // ran once, and it ran as the plugin promises to — for this session, in
  // the project root, knowing nothing of any other harness.
  async "first-request"() {
    const [hook] = await standIn({})
    const event = await ask(hook, "ses_a", [user("m1")])
    gained(event, [LINE])
    ran(1)

    const input = JSON.parse(read("stdin"))
    check(input.session_id === "ses_a", `stdin session_id = ${JSON.stringify(input.session_id)}, want "ses_a"`)
    check(input.hook_event_name === "SessionStart", `stdin hook_event_name = ${JSON.stringify(input.hook_event_name)}, want "SessionStart"`)

    const env = childEnv()
    for (const key of OTHER_HARNESS_ENV) {
      check(!(key in env), `${key} reached the hook's environment as ${JSON.stringify(env[key])}`)
    }
    check(env.OPENCODE === "1", `OPENCODE = ${JSON.stringify(env.OPENCODE)}, want "1"`)
    check(
      env.OPENCODE_SESSION_ID === "ses_a",
      `OPENCODE_SESSION_ID = ${JSON.stringify(env.OPENCODE_SESSION_ID)}, want "ses_a", not the inherited ses_stale`,
    )

    const cwd = read("cwd").trim()
    check(realpathSync(cwd) === realpathSync(PROJECT), `cwd = ${cwd}, want the project root ${PROJECT}`)
  },

  // A tool call goes on in the same turn: the line is recomputed for none
  // of the requests that follow the user message.
  async "tool-continuation"() {
    const [hook] = await standIn({})
    const first = await ask(hook, "ses_a", [user("m1")])
    const second = await ask(hook, "ses_a", [user("m1"), assistant("a1"), tool("a1")])
    gained(first, [LINE])
    gained(second, [LINE])
    ran(1)
  },

  // A new user message is a new turn, where a session living on in the
  // background service is picked up again: the line is computed afresh.
  async "new-turn"() {
    const [hook] = await standIn({})
    await ask(hook, "ses_a", [user("m1")])
    const second = await ask(hook, "ses_a", [user("m1"), assistant("a1"), user("m2")])
    gained(second, [LINE])
    ran(2)
  },

  // Requests without a user message belong to one turn as well.
  async "no-user-message"() {
    const [hook] = await standIn({})
    const first = await ask(hook, "ses_a", [assistant("a1"), tool("a1")])
    const second = await ask(hook, "ses_a", [assistant("a1"), tool("a1"), assistant("a2"), tool("a2")])
    gained(first, [LINE])
    gained(second, [LINE])
    ran(1)
  },

  // A subagent is a child session with no task of its own: nothing for it.
  async "child-session"() {
    const [hook] = await standIn({ child: "ses_child" })
    const first = await ask(hook, "ses_child", [user("m1")])
    const second = await ask(hook, "ses_child", [user("m2")])
    gained(first, [])
    gained(second, [])
    ran(0)
  },

  // A forked session has no parentID, and is a top-level session.
  async "fork-session"() {
    const [hook] = await standIn({ fork: "ses_fork" })
    const event = await ask(hook, "ses_fork", [user("m1")])
    gained(event, [LINE])
    ran(1)
  },

  // Sessions are told apart: each gets its own line, from its own run.
  async "two-sessions"() {
    const [hook] = await standIn({})
    const a = await ask(hook, "ses_a", [user("m1")])
    const b = await ask(hook, "ses_b", [user("m1")])
    gained(a, [LINE])
    gained(b, [LINE])
    ran(2)
  },

  // No bonsai on PATH at all — a server started from the Dock, say.
  async "missing-bonsai"() {
    process.env.PATH = EMPTY
    const [hook] = await standIn({})
    const event = await ask(hook, "ses_a", [user("m1")])
    gained(event, [])
    ran(0)
  },

  // Not the envelope: an older bonsai, or one reading another harness's
  // variables and answering in that platform's plain text.
  async "unintelligible-output"() {
    process.env.FAKE_STDOUT = "[bonsai] session task: 12-22-demo (planning) → bonsai-plan"
    const [hook] = await standIn({})
    const event = await ask(hook, "ses_a", [user("m1")])
    gained(event, [])
    ran(1)
  },

  // The hook is silent when it has nothing to say: an empty line is none.
  async "empty-line"() {
    process.env.FAKE_STDOUT = envelope("")
    const [hook] = await standIn({})
    const event = await ask(hook, "ses_a", [user("m1")])
    gained(event, [])
    ran(1)
  },

  // The hook reports an error for the agent to pass on, in the line's
  // place: that line goes in as it is.
  async "error-line"() {
    const error = "[bonsai] hook error: boom · tell the user"
    process.env.FAKE_STDOUT = envelope(error)
    const [hook] = await standIn({})
    const event = await ask(hook, "ses_a", [user("m1")])
    gained(event, [error])
    ran(1)
  },

  // A hook that does not exit is given up on: TIMEOUT_MS scaled to a
  // hundredth, the request goes on without the line after about 100 ms.
  async timeout() {
    process.env.FAKE_HANG = "1"
    const realSetTimeout = globalThis.setTimeout
    globalThis.setTimeout = (fn, ms, ...args) => realSetTimeout(fn, ms / 100, ...args)
    const [hook] = await standIn({})
    const started = performance.now()
    const event = await ask(hook, "ses_a", [user("m1")])
    const elapsed = performance.now() - started
    gained(event, [])
    check(elapsed >= 90 && elapsed <= 5_000, `the hook returned after ${Math.round(elapsed)} ms, want about 100`)
  },

  // A session OpenCode cannot tell about yet costs this request its line,
  // and no more: the next one, once it can, has it.
  async "lookup-fails"() {
    const [hook] = await standIn({}, 1)
    const first = await ask(hook, "ses_a", [user("m1")])
    const second = await ask(hook, "ses_a", [user("m1")])
    gained(first, [])
    gained(second, [LINE])
  },

  // A request with no system instructions to add to is let through, and
  // the one after it is served as usual.
  async "broken-event"() {
    const [hook] = await standIn({})
    await fire(hook, { sessionID: "ses_a", messages: [user("m1")] })
    const event = await ask(hook, "ses_a", [user("m1")])
    gained(event, [LINE])
  },
}

const run = scenarios[scenario]
if (!run) {
  console.error(`unknown scenario ${JSON.stringify(scenario)}; known: ${Object.keys(scenarios).join(", ")}`)
  process.exit(2)
}
await run()
if (failures.length > 0) {
  console.error(`${scenario}: ${failures.length} check(s) failed`)
  for (const failure of failures) {
    console.error(`  - ${failure}`)
  }
}
process.exit(failures.length > 0 ? 1 : 0)
