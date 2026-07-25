# slopstop-multiagent-example

The companion repo for **[MULTIAGENT.md](https://github.com/iansmith/slopstop/blob/master/MULTIAGENT.md)** — slopstop's tutorial on `/slopstop:design`, `/slopstop:tickets`, and `/slopstop:run`, the multi-agent orchestration layer built on top of the single-ticket loop taught in [QUICKSTART.md](https://github.com/iansmith/slopstop/blob/master/QUICKSTART.md).

This repo starts **greenfield** — empty except this README and `.project-conf.toml` — on purpose. `MULTIAGENT.md` walks through handing `/slopstop:design` a one-paragraph brain-dump for a small file-backed key-value CLI (`set`/`get`/`delete`/`list`/`export`) and watching it get designed, broken into tickets, and built by a fleet of agents. If you want to follow along yourself rather than just read the annotated transcript, use this repo as your template ("Use this template" above) and start from `MULTIAGENT.md`.

## Get started

From a clone of this repo, on a session whose model matches the `huge`/`large`
tiers in `.project-conf.toml` (currently `claude-opus-5`), run `/slopstop:design`
and paste this brain-dump:

> I want a small command-line tool that stores key-value pairs persisted to a
> local JSON file. It should support five commands: `set <key> <value>` (store
> a pair), `get <key>` (retrieve a value), `delete <key>` (remove a pair),
> `list` (print all keys, optionally with values), and `export <path>` (write
> the whole store out to a different file). Implement each command in its own
> module/file rather than one shared file, so the work can be decomposed into
> independent, parallel-friendly pieces with disjoint file maps.

Then continue with `/slopstop:tickets` and `/slopstop:run` as `:design` directs.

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
