# Amp and Amp orbs

When `~/.config/amp` exists, install also writes an Amp plugin, `~/.config/amp/plugins/livy.ts`
(`--no-amp` skips it, and removes one an earlier install wrote). Its handlers return at once and
hand each event to `livy amp`, run in the thread's folder (Amp's workspace root, else the folder
the thread's first shell command ran in; a thread's events wait until one is known, and are
counted in a `ledger.error` if none ever is), which writes `session.started`, `prompt.submitted`, `tool.call`,
`skill.loaded`, `work.pr_opened`, `turn.ended` and `usage.api_call` lines with `harness: amp`. Amp reports no
loaded instruction files, model switch or session end, so none is written, and every Amp
`session.started` lists them in `not_observable`. A `livy.ts` without Livy's marker line is left
alone. Restart Amp after installing. In an orb (`AMP_ORB=1`), the plugin's last upload runs 3
minutes after a turn, unthrottled, before the orb pauses; [`deploy/amp-orbs/`](../deploy/amp-orbs/README.md) records orb threads.

A hosted orb has no cloud credential, so it pushes its record to a private git sink repository
(`sink.type: git`), and `livy drain` on your own machine moves it into your sink, under the keys
`livy emit` gives the same bytes. Set it with `{"drain": {"source": {"type": "git", "remote": ...,
"branch": "main"}}}`; the daily job runs it when that is set.

An Amp skill load is written from the `skill` tool's result, scoped by where Amp loaded it: `user` or
`workspace` for the person's or the workspace's Amp skill repo, `other` for any other owner in Amp's
skill cache (never that owner's name); see [What Livy records](recording.md).

A commit an Amp orb makes carries an `Amp-Thread-ID` trailer naming its thread. [`livy why`](why.md)
and [`livy pr`](pr.md) read it as that thread's session, and a thread with no line on this machine
is listed in `livy pr`'s `unrecorded_sessions[]` ([Machine-readable output](json-output.md#livypr1)).
Trailers are unauthenticated text: a cherry-pick, a revert or a reused message copies them, and
credits the thread's window to the new commit too.

Amp reports a turn's model calls only when the turn ends, so every `usage.api_call` line of a turn
carries the turn's end time, later than any commit the agent made during it. `livy why` and
`livy pr` count those calls in the window of the first commit the thread made during the turn (by
its `prompt.submitted` line and the commit times on the commit's first-parent line), once: a
second commit in the same turn gets none of them. Claude Code's calls carry their own times, so a
turn there is split at each commit instead.
