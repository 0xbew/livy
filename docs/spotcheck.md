# Spot-checks (optional)

Spot-checks are optional setup, off until you add a key. They are log-only: a `PreToolUse`
hook (`livy spotcheck`, async, so Claude Code never waits for it) asks
[Jev](https://docs.typesafe.ai), TypeSafe's typed-decision model, a fixed set of questions about
two kinds of tool call, and writes the answer as a `check.decision` receipt. Nothing the agent
does changes.

- **`guard`**, every shell command (`guard@1`): how reversible is it, and does it delete,
  rewrite history, reach outside this computer, touch production or touch secrets? The receipt
  says `allow` or `ask` under a frozen policy, with every score.
- **`route`**, every subagent task (`route@1`): which model tier is enough? The receipt names
  the tier when Jev is confident (0.8 or more), otherwise `not_confident`.

To turn it on, get a key from TypeSafe and put it in `JEV_API_KEY` (or `TYPESAFE_API_KEY`) in
the environment Claude Code runs in, or in `jev.key` in the data folder (mode `600`). Remove
the key to turn it off.

What leaves the machine: the command or brief, scrubbed by
[`github.com/0xbew/scrub`](https://github.com/0xbew/scrub) (secrets, addresses, phone numbers
and your denylist's names), sent to `api.typesafe.ai` and nowhere else. The exact request body
is audited before it is sent, and a refusal sends nothing: the receipt is `skipped` with the
rule that fired. A subagent brief is also not sent if it repeats one of your own prompts. The
ledger keeps verdicts, scores and a hash of what was sent, never the text. A check that cannot
be made is a receipt with verdict `error` and the reason, and checks then pause on this
machine for an hour after a rejected key and five minutes after anything else.

The Jev model is pinned (`jev-1.13.0`), and the two question sets are frozen: a change is a new
contract id.
