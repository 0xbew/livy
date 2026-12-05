# Livy


Livy tells you which agent work is behind a commit. It records facts available only as they happen, including session and model timelines, instruction files and skills loaded, commits, PRs opened, turn ends, and Livy's own errors. Hooks in Claude Code, Codex, and Amp append one JSON line per event to a local ledger. Livy ships the ledger to storage you own.

**Status: pre-1.0, tagged releases (`go install`).** Livy is a test-first Go rewrite of an earlier Python recorder. There are no release binaries yet.

- **Record** with `livy hook` (Claude Code, or Codex with `--harness codex`), `livy amp`, and the `livy git` hooks `post-checkout`, `prepare-commit-msg`, `post-commit`, and `post-rewrite`. `livy extract` reads token use from Claude Code and Codex transcripts.
- **Ship** with `livy emit` (local folder, Google Cloud Storage, S3, or git), `livy drain` (from a git sink into yours), or `livy relay` (the OTEL receiver or forwarder). Claude Code runs `livy otel-headers` to send OTEL headers.
- **Set up and check** with `livy install`, `livy uninstall`, `livy doctor`, and `livy version`.
- **Read** with `livy why`, `livy profile`, `livy pr`, `livy reindex`, `livy incident`, `livy show`, `livy vault backfill`, and `livy prompts`.
- **Spot-check** with `livy spotcheck`, which uses a fast judgment model for log-only checks and stays off without a key.

## Quickstart

Build from source with git and **Go 1.27 or later**, as specified in `go.mod`.

```sh
git clone https://github.com/0xbew/livy && cd livy
go build -o livy ./cmd/livy
cat > profile.json <<EOF2
{"scope":    {"orgs": ["your-org"]},
 "identity": {"handle": "your-github-handle"},
 "sink":     {"type": "local", "path": "$HOME/livy-data"}}
EOF2
./livy install --config profile.json --repo ~/src/your-repo   # --dry-run first if you like
~/.livy/bin/livy doctor                                     # exit 0 = capture is alive
```

Use an absolute `sink.path`. The unquoted `EOF2` lets the shell expand `$HOME`. Livy does not expand `~`.

Install adds Livy's hooks, preserves existing hooks and settings, and makes no further changes when rerun. `livy uninstall` removes exactly what install added and keeps the data unless you pass `--purge`. See [installation details](docs/install.md).

Then, in the repo:

```sh
livy why <sha>        # the agent sessions, prompts, tools and tokens behind a commit
livy profile <sha>    # where that commit's time went
```

## What it records, and what it never records

- **Ledger fields.** Event name, UTC time, repo (`owner/name`), branch, session and prompt IDs, model names, hook and tool names, hook input size, paths of loaded instruction files, commits and rewrites, PRs opened, skill loads (names and hashes only), and a ticket key from the branch name.
- **Excluded from the ledger.** Prompt and reply text, tool inputs and outputs, shell commands, the working folder, transcript paths, and PR numbers read from `gh pr create` output.
- **Recording scope.** Livy records only the orgs and repos you name. With none configured, it records nothing. An out-of-scope repo leaves no trace in the ledger.
- **OTEL scope.** Livy's receiver keeps every session's token and timing data, with identity and text removed, unless the project is listed in `otel.ignore`. See [OTEL export](docs/otel.md).
- **Prompt text.** Livy keeps prompt text only in a local vault and never sends it from the vault. Prompt text upload is off by default. Text leaves the machine only if the engineer enables upload on that machine. Livy scrubs and audits every field before it leaves.

See the [full field list by harness and event](docs/recording.md).

## Guarantees

- **Never blocks.** Every hook path exits 0 within Claude Code's hook timeout.
- **Never fails silently.** If Livy can't write an event or the input is malformed, it writes a `ledger.error` line with the reason. Before the line is written, local paths are cut out of the reason, and the scrubber hides email addresses and secrets in it.
- **No network.** Hooks only append to local files. If a line can't acquire the ledger lock in time, it goes to its own file under `spill/` in the data folder rather than being written unlocked.
- **Create-only sinks.** Livy ships each segment under a key derived from the hash of its bytes. Retries use the same key, and "already there" counts as shipped. Nothing is overwritten.
- **Additive-only schema.** `schema/ledger-event.schema.json` never removes a field or changes its type. CI checks every change against `main`.

## Documentation

### Setup

- [Install in detail](docs/install.md): what install writes, how to uninstall, and OTEL flags.
- [Where the data goes](docs/sinks.md): segments, keys, and the `local`, `gcs`, `s3`, and `git` sinks.
- [Settings](docs/settings.md): every setting, its environment variable, and the managed file.
- [OTEL export](docs/otel.md): Livy's receiver (on by default), your collector, or no export.
- [Amp and Amp orbs](docs/amp.md)
- [Denylist](docs/denylist.md): names scrubbed from any text Livy sends.

### Recording

- [What Livy records](docs/recording.md)
- [Prompt capture, upload, and the local vault](docs/prompts.md): `livy prompts` and `livy show`.
- [Optional spot-checks](docs/spotcheck.md)

### Reading the record

- [`livy why`](docs/why.md): the agent work behind a commit.
- [`livy profile`](docs/profile.md): where a commit's time went.
- [`livy pr` and `livy reindex`](docs/pr.md): a quick look at one pull request, with an estimated cost.
- [`livy incident`](docs/incident.md): an evidence pack for an incident review.
- [Machine-readable output](docs/json-output.md): the `livy.why/1`, `livy.profile/1`, and `livy.pr/1` JSON documents.

### Contributing

- [Build and test](docs/development.md)

## Security

Report vulnerabilities privately. See [SECURITY.md](SECURITY.md).

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
