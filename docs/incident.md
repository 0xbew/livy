# An evidence pack for an incident (`livy incident`)

```sh
livy incident INC-1 --range A..B              # Markdown on stdout
livy incident INC-1 --range A..B --out INC-1.md --data DIR
livy incident INC-1 --range A..B --excerpts   # plus scrubbed prompt text, through livy show
```

`A..B` is the deploy range (the commits after the last good deploy, up to the bad one). The pack
is `livy why` over every commit in it, as one file to hand an incident review: totals at a glance
(commits, how many have an agent session, sessions, distinct prompts, tickets), one row per
commit, each session's window, prompt ids, tools, models and tokens, the commits no agent session
was found for, and what was read. Text-free: ids, names and counts only (a trailer or ledger value
that is not an id or a name prints as `(not a name)`); `--out` writes a new 0600 file and never
overwrites one. The "what was read" line names any `--data` folder as you gave it.

`--excerpts` adds each prompt's text, only by `livy show`'s rules: the kept text from this machine's
vault, scrubbed with the denylist and audited (a prompt the audit refuses is listed, not shown), one
`prompt.revealed` ledger line per commit and repo written before any text, and no pack at all
without a denylist or when that line cannot be written. Excerpts sit in fenced blocks no prompt can
close. Text not in this machine's vault (another author's) is listed as missing; ask its author.
