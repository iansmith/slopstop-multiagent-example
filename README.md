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
