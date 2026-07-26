# slopstop-multiagent-example

The companion repo for **[slopstop's annotated walkthrough](https://github.com/iansmith/slopstop/tree/master/walkthrough)** — a minute-by-minute reading of one real run of `/slopstop:design`, `/slopstop:tickets`, and `/slopstop:run`, the multi-agent orchestration layer built on top of the single-ticket loop taught in [QUICKSTART.md](https://github.com/iansmith/slopstop/blob/master/QUICKSTART.md).

Everything in this repo below `README.md` and `.project-conf.toml` — `cmd/`, `internal/`, `go.mod`, and the usage documentation further down this page — **was written by that run.** Nine tickets, seven of them implemented by parallel headless agents, none of the code touched by a human. The [walkthrough](https://github.com/iansmith/slopstop/tree/master/walkthrough) quotes the transcript at every point where the process caught something, and the tickets ([#1–#9](https://github.com/iansmith/slopstop-multiagent-example/issues?q=is%3Aissue)), the pull requests (#10–#16), and the agents' own progress comments are all still here to be read alongside it.

## Follow along yourself

Start from an **empty** repo of your own with a copy of this one's [`.project-conf.toml`](.project-conf.toml). ("Use this template" hands you the finished code, which defeats the exercise.)

Three stages, three sessions. **Each stage runs at a declared model tier and hard-stops if the session model does not match** — the orchestrator holds kill authority over headless agents, and the gate is what makes holding it safe. The tiers come from `[tiers.*]` in the config:

| Stage | Run it on | Why | Ends at |
|---|---|---|---|
| `/slopstop:design <brain-dump>` | `claude-opus-5` (huge) | The interview and the PRD set every contract the rest of the run is measured against; get it wrong here and nothing downstream can recover it. | **G-design** — approve the PRD + charter |
| `/slopstop:tickets <run-id>` | `claude-opus-5` (large) | Cuts the ticket tree, then runs a huge-tier adversary over it (≤3 rounds) whose job is to prove the tickets wrong. | **G-tickets** — approve the tree |
| `/slopstop:run <run-id>` | `claude-sonnet-5` (medium) | Orchestrates only; it never writes ticket code. Implementation goes to `[tiers.small]` = `haiku-4-5`. | **G-final** — accept the run |

`:design` prints the run-id and the next command; pass that run-id to `:tickets` and `:run`. Start each stage in a fresh session (`claude --model claude-sonnet-5` for `:run`) — a session cannot change its own model, so trying to continue in place just hits the gate.

Each gate is a report followed by "go ahead?". Nothing irreversible happens on the far side of one without your answer.

The brain-dump below is the entire input the recorded run was given — five sentences, no repo, no design doc:

> I want a small command-line tool that stores key-value pairs persisted to a
> local JSON file. It should support five commands: `set <key> <value>` (store
> a pair), `get <key>` (retrieve a value), `delete <key>` (remove a pair),
> `list` (print all keys, optionally with values), and `export <path>` (write
> the whole store out to a different file). Implement each command in its own
> module/file rather than one shared file, so the work can be decomposed into
> independent, parallel-friendly pieces with disjoint file maps.

**Expect your run to diverge.** You answer the design questions, and five of the thirteen answers in the recorded run went against the recommendation — including the one that produced its most interesting defect. Also expect failed agent attempts: `[tiers.small]` is Haiku deliberately, so the tamper check, handoff adversary, and rewrite loop have something real to catch. That costs wall-clock, not correctness.

## Usage

The `kv` tool is a file-backed key-value store for the command line.

### Building

```bash
go build -o kv ./cmd/kv
```

### Commands

**`kv set <key> <value>`** — Store a key-value pair.

```bash
$ kv set name Alice
$ kv set count 42
```

**`kv get <key>`** — Retrieve a value by key.

```bash
$ kv get name
Alice
```

Exits with code 1 if the key does not exist.

**`kv list`** — Print all keys, one per line.

```bash
$ kv list
name
count
```

**`kv list -v`** — Print all keys and values as tab-separated pairs.

```bash
$ kv list -v
name	Alice
count	42
```

**`kv delete <key>`** — Remove a key and its value. Idempotent (does not fail if the key does not exist).

```bash
$ kv delete name
$ kv delete name  # succeeds again
```

**`kv export <path>`** — Write the entire store to a JSON file.

```bash
$ kv export backup.json
$ cat backup.json
{
  "name": "Alice",
  "count": "42"
}
```

### Store location and path precedence

By default, `kv` stores data in `./kv.json` in the current working directory. You can override this in three ways, in order of precedence (highest to lowest):

1. **`--file` flag** — Place this flag **before** the command verb:
   ```bash
   kv --file /tmp/mystore.json set x 1
   ```

2. **`KV_STORE` environment variable** — Set the store path:
   ```bash
   export KV_STORE=/var/lib/kv.json
   kv set x 1
   ```

3. **Default** — `./kv.json` in the current working directory.

The `--file` flag takes precedence over the `KV_STORE` environment variable.

### Exit codes

- **0** — Command succeeded.
- **1** — Runtime error (e.g., `kv get <key>` when the key doesn't exist, `kv export` to a path with a missing parent directory, corrupt store file, or lock-acquisition failure on a read-only directory).
- **2** — Invalid usage (e.g., unknown command, missing arguments, invalid command format).

### Lock file

When writing to the store, `kv` creates a `<store>.lock` sidecar file to coordinate concurrent access. This file is automatically managed and is safe to ignore.

```bash
$ kv set x 1
$ ls -la kv.json*
-rw-r--r--  1 user  staff  20 Jul 25 12:00 kv.json
-rw-r--r--  1 user  staff   0 Jul 25 12:00 kv.json.lock
```

### Limitations

`kv` is designed for Unix-like systems (Linux, macOS) and does not run on Windows.
