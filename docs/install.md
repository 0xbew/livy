# Install in detail

The short version is in the [README](../README.md#quickstart). `livy install -h` lists every flag.

There are no release binaries yet: build from source. That needs **Go 1.27 or later** (the
`go` line in `go.mod`; check with `go version`) and git.

```sh
git clone https://github.com/0xbew/livy && cd livy
go build -o livy ./cmd/livy
cat > profile.json <<EOF2
{"scope":    {"orgs": ["your-org"]},
 "identity": {"handle": "your-github-handle"},
 "sink":     {"type": "local", "path": "$HOME/livy-data"}}
EOF2
./livy install --config profile.json --repo ~/src/your-repo   # --dry-run first if you like
~/.livy/bin/livy doctor                                        # exit 0 = capture is alive
```

`sink.path` must be absolute: Livy does not expand `~`, and install (not its dry run) fails
on a path it cannot use. The example's unquoted `EOF2` lets the shell write your home folder in.

`livy install` copies the binary to `~/.livy/bin/livy`, merges the profile into
`~/.livy/config.json`, adds Livy's hooks to `~/.claude/settings.json` (every other hook and
setting is left as it was), adds them to Codex's `~/.codex/hooks.json` (`$CODEX_HOME`) when
Codex is on the machine (Codex runs a hook only once you trust it: run `/hooks` in Codex after
installing), writes `post-checkout`, `post-commit`, `post-rewrite` and `prepare-commit-msg` hooks into
each in-scope repo (named with `--repo`, or found from the folders Claude Code has worked in), and schedules a daily
flush (launchd on macOS, a systemd user timer or a crontab line on Linux). Running it again
changes nothing. `livy uninstall` removes exactly that and keeps the captured data
(`--purge` deletes it). `--otel <endpoint>` also turns on Claude Code's and Codex's own OTEL
export to that collector, every signal (logs, metrics and traces) for both; `--otel-logs none`,
`--otel-metrics none` and `--otel-traces none` turn a signal off for both, and prompt, reply
and tool text are never turned on; `--otel-header-env NAME` makes Claude Code send an Authorization
header read from `$NAME` at export time, so no secret is written to its settings. Codex reads
export headers only literally, so for Codex the value is written into `~/.codex/config.toml`,
which install makes mode 0600 (doctor shows it, and which signals are on).

`prepare-commit-msg` stamps a commit an agent makes with attribution trailers; a commit made by
hand is left exactly as written. `--no-trailers` leaves it out (and removes Livy's) and sets
`trailers.enabled` false.

Where the data goes, and the default local sink: [sinks.md](sinks.md). Settings and the managed
file: [settings.md](settings.md). OTEL: [otel.md](otel.md). Amp: [amp.md](amp.md).
