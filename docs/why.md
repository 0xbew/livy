# Which agent work is behind a commit (`livy why`)

```sh
livy why <sha>          # one commit
livy why A..B           # every commit in a range, e.g. between two deploys
livy why --data DIR A..B  # also read ledger files copied from the bucket
livy why --per-prompt <sha>  # also one line per prompt
livy why --json A..B    # one JSON document instead of text: json-output.md
```

For each commit it prints the agent sessions behind it (from its `commit.recorded` line, its
`Agent-Session` trailers and the Amp threads its `Amp-Thread-ID` trailers name: an http(s) thread
URL on any host, or a bare `T-…` id as Amp writes it; any other value names no session) and, per session, the work since the session's previous commit on the
same branch: the prompt ids, the tools run, the calls and tokens per model, and the ticket key.
A prompt is one a person typed. Claude Code's prompt hook also fires for a subagent's hand-back, a
task notification and a scheduled or meta prompt, so a `prompt.submitted` line counts only when
transcript extraction wrote a prompt `interaction` line within 5 s of it, or has not read that far
into the session yet (nor ever, for a harness it does not read). A prompt queued while a turn was
running can land further from its transcript record than that, and is then not counted.
The opening prompt of a session another session launched (its `session.started` line names a
parent session, from the launcher's `LIVY_PARENT_SESSION`) was written by that launcher's agent,
not a person: it is listed apart, as `agent briefs` (`agent_brief_ids` in `--json`), and is not one
of the window's prompts.
Trailers are unauthenticated text that a cherry-pick, a revert or a reused message copies, so a
copied `Agent-Session` or `Amp-Thread-ID` credits that session's window to the new commit too.
The first commit a session makes on a branch takes the work since the branch was last checked out (its newest
`work.started` line) or since the session's previous commit by trailers, whichever is later; with
neither, since the session's previous commit on any branch; only with none of these, the whole session. A commit a
rebase replayed is read as the commit it replays, and never ends another commit's window.
Each window line names its start in a fixed word, the same as `--json`'s `window_basis_kind`:
`recorded` (the session's previous commit on the branch), `trailer` (its previous commit by
`Agent-Session` trailers), `checkout` (the branch's last checkout), `any_branch` (the session's
previous commit on any branch) or `none` (the session's start), then the detail. `livy profile`
prints the same word when a turn was already running at the window's start.
With `--per-prompt` it adds one line per prompt in each window: the tools it ran, how they ended
(`ran`, `blocked:<category>` such as `classifier_denied` or `user_rejected`, `not_run:<category>`,
`tool_error`; or `ok`/`error` where `tool.call` lines exist), its tool decisions by decision and
source (`accept:config`, `accept:user_temporary`, `reject:user_reject`; from the OTEL receiver), the
permission mode it was sent in, and calls and tokens per model. Every line between a prompt and the session's next one is that prompt's;
an API call goes to the prompt its `call.detail` names, and lines before a window's first prompt
(work a prompt from before the previous commit was still doing) go to `(a prompt before this window)`. These come from transcript extraction, so a
prompt shows them once `livy extract` has read it. It prints ids, names and counts only, never prompt text. It reads what is still on this
machine: the ledger, unshipped segments, the uploaded segments emit keeps (30 days by default),
and a `local` sink's folder. Older segments are not read; pass `--data` with a downloaded copy.
A folder it should read but cannot list (a `--data` folder, the sink's, or a spill or segments
folder that exists but is unreadable), or a ledger that exists but cannot be opened, is named under the report, and `livy why` exits 1. A file or
folder below one that cannot be read is counted in the report's "unreadable" tally.

The `--json` document is `livy.why/1`: [Machine-readable output](json-output.md).
