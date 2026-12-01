# Prompt capture, upload and the local vault

## Prompt capture and upload (optional, off by default)

Livy records one text-free `prompt.captured` line for every new human prompt in an in-scope
repo, from Claude Code transcripts and Codex rollouts: its id, session, repo, branch, whether
it was a relay of another session's agent output, and a `text_status`. No text.

Prompt text leaves the machine only if the engineer turns it on, on that machine:

```sh
livy prompts --upload on        # off again with --upload off
livy prompts --backfill-days 30 # with upload on: send earlier prompts once, at most 120 days back (as far as the prompt id store remembers)
livy prompts --dry-run          # counts only
```

- Every field is scrubbed with [`github.com/0xbew/scrub`](https://github.com/0xbew/scrub) and the local
  denylist before it is cut, then audited when written to the local queue and again, with the
  current denylist, just before it leaves. A record the audit refuses is never sent: its event says
  `refused_audit`, a `ledger.error` names the prompt id and rule (never the text), and the record
  is held in `prompt-rejected/` while the rest of its segment ships. No denylist, no text.
- Text from a session outside your orgs is withheld: a context field that came from one is replaced,
  and a prompt that is a relay of one is not uploaded (`outside_relay`).
- Upload goes through its own sink, `prompts.sink` (same keys as `sink`, no default). It is refused
  if it names the same bucket as `sink` (whatever the prefix) or a folder that contains, or is inside, the ledger's. A managed
  `sink` also locks `prompts.sink`: set it in the managed file too. Nothing is sent without it; the text stays queued.
- Context from another project's session is withheld, judged on the source's own words as well as on what would leave; a
  prompt that cannot be shown to be in scope is not sent.

```json
{"prompts": {"sink": {"type": "gcs", "bucket": "my-prompts-bucket"}}}
```

- **Retention is 180 days.** Set it on the bucket, on the `source=prompt-text/` prefix (so keep
  `prompts.sink.prefix` empty). `deploy/otel/gcp.sh` and `deploy/otel/aws.sh` create the bucket and
  set that rule when `LIVY_PROMPTS_BUCKET` is given.
- `livy doctor` shows the opt-in, the queue, held records and the last prompt upload.

## Prompt text kept on this machine (`livy show`)

Transcripts are cleaned up by the harness, so Livy keeps each new prompt's text in a local vault,
`prompt-vault/` in the data folder: one owner-only (0600) file per UTC day, the folder 0700, kept
**90 days** from when the prompt was sent. A day's file is deleted whole once its last possible
prompt is 90 days old, so a prompt sent early in a day can stay up to a day longer. It fills whether or not upload is on,
from the first pass after install onwards, and nothing reads it to send anywhere. To copy what the
transcripts on disk still hold from before that, run once:

```sh
livy vault backfill            # the last 90 days (--days N for fewer)
```

It reads every transcript from its start, copies in-scope prompts sent inside the window, skips any
prompt already kept (a second run copies nothing new), and prints its counts. It exits 1, with a
`ledger.error`, when anything was not copied: a transcript held at a user message Livy cannot read
(the file stops there until Livy reads it), a transcript or line it could not read, a git
timeout scoping a folder, or a prompt with no session, time or text; run it again after the
cause is fixed. A record with no id, time or text is never written, and a transcript user message of a
shape Livy does not recognise stops that file's prompt capture before it, with one `ledger.error`.

```sh
livy show --prompt <id>     # prompt capture's id (prompt:...) or Claude Code's own prompt id
livy show --commit <sha>    # every prompt `livy why` finds behind that commit
```

`livy show` prints the text, repo and branch exactly as they would be shared: scrubbed whole with
[`github.com/0xbew/scrub`](https://github.com/0xbew/scrub) and the local denylist, then audited; a
text the audit still refuses is not shown. It refuses to run without a usable denylist. Each reveal
first writes one `prompt.revealed` ledger line per repo with the prompt ids shown (never the text);
if that line cannot be written, nothing is shown. When the vault, or a folder `livy why` reads for
`--commit`, exists but cannot be read, `livy show` names it, shows what it could read, and exits 1.
`uninstall --purge` deletes the vault.
