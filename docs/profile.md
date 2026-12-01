# Where a commit's time went (`livy profile`)

```sh
livy profile <sha>              # one commit
livy profile A..B               # every commit in a range, then totals
livy profile --top 10 --all <sha>  # ten longest spans; every span in the tree
livy profile --json A..B        # one JSON document instead of text: json-output.md
```

For each session `livy why` finds behind a commit (a squash merge is traced to its pull request's
commits the same way), it splits the wall time, from the first of the prompts or agent briefs `livy why` lists (or the previous commit,
when a turn was still running) to the commit, into agent time (model calls and tools), time
waiting on the human (between turns, or for a tool approval) and the rest. It prints the span
tree, each turn with its model calls, tools and subagents and their durations, the longest of
them, and the rework it can see: a `fixup!`/`squash!`/`amend!` commit, a commit rewritten by
amend or rebase, and files the commit changes that earlier commits of its session changed. It
reads the OTEL spans Livy's receiver keeps (on by default, Claude Code and Codex) and the ledger,
on this machine only, and prints names, durations and counts, never prompt or tool text. A window
with no turn span (OTEL off, or the receiver down) gets its wall time only.

Agent time is split by who was working: the session's own tool calls, then its own model calls,
then subagents for the rest. Timed from Livy's ledger lines, a model call begins at the last thing
its agent waited on; a call that would then have run longer than 60 s plus 0.1 s per token it
wrote has an unknown start (its agent waited on something no line records: a call left out as out
of scope, a background subagent, a wake-up), so its time is left out rather than read as model
time.

The `--json` document is `livy.profile/1`: [Machine-readable output](json-output.md).
