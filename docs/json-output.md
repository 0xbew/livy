# Machine-readable output (`--json`)

## `livy.why/1` and `livy.profile/1`

`livy why --json` and `livy profile --json` write one JSON document to stdout instead of text, for
tools that would otherwise parse the text. Its `schema` field names its shape: `livy.why/1` and
`livy.profile/1`. Fields are only ever added; a change that removes or retypes one gets a new
schema value. Times are RFC 3339 UTC (a span's may carry fractional seconds); a window that runs
from the session's start has `window_from: null`; durations are whole milliseconds (`*_ms`).
Every field is always present: lists and count maps are `[]` and `{}` when empty, strings `""`.
Sentences for people (`window_basis`, `label`, `summary`, `problem`) sit beside fixed words and
counts for code (`window_basis_kind`, `kind`, `read.events`); read the latter. The exit status is
the text report's: 1 when `read.unread` names something that could not be read.

- `livy.why/1`: `commits[]` (`sha`, `committed`, `trailers` (`agent_sessions`: the `Agent-Session`
  values, then the `Amp-Thread-ID` threads, each once; `agent_harness`: `amp` when there is no
  `Agent-Harness` and every session is an Amp thread; `agent_model`), `sessions[]` with `session_id`, `harness`, `ticket_key`, `window_from`,
  `window_to`, `window_basis_kind` (`recorded`, `trailer`, `checkout`, `any_branch`, `none` or
  `other`) and `window_basis_sha` (the commit `recorded`, `trailer` and `any_branch` name; `""`
  for the others), every `prompt_ids`, `tools`, `models` (calls and tokens per model) and
  `per_prompt[]`; `squash` (null unless the commit's pull request was looked up): its `pr` and the same
  for each of its `commits`), and `read` (`events`, `files` by source, `oldest_event`,
  `duplicate_lines`, `unreadable_files_or_lines`, `unread`, and `summary`, the text's last lines).
- `livy.profile/1`: `commits[]` (`sha`, `committed`, `rework`, `sessions[]` with the window and its `window_basis_kind` and `window_basis_sha`,
  `start`, `wall_ms`, `timed`, `turns_inferred` (true when a window timed from Livy's hooks has no
  prompt line: each turn runs from its first call to its last, and the wait before it holds its
  first call), `agent_ms`, `model_ms` (every model call, subagents' included, so it can overlap
  tool time), `split` (`agent_ms` cut three ways that sum to it: `tool_ms`, the session's own tool
  calls; `model_ms`, its own model calls outside them; `subagent_ms`, the time only subagents
  worked; summed in `totals`), `waiting_on_human_ms`, `other_ms`,
  `turns`, span counts, the `longest` spans (`kind`: `model`, `tool` or `subagent`; `name`;
  `agent`: `main` or the subagent's id, `agent_type` when the ledger names it; `starts_agent`, the
  subagent a `subagent` span ran; `outcome`: `ok`, `failed`, `rejected` or `""` when the spans do not
  say), `turn_times[]` (`start`, `end`) and `waits[]` (`kind`: `between_turns` or `approval`;
  `start`, `end`), which never overlap and whose `end - start` sum to `waiting_on_human_ms` (each
  `duration_ms` is rounded down on its own); `squash` as above),
  `totals`, and `read` (`spans`, `span_files`, `unread`, and `summary`, the ledger lines read).
  Each session also counts the window's `prompts` and `agent_briefs`, the lengths of `livy.why/1`'s
  `prompt_ids` and `agent_brief_ids`.
  A timed window's trace: `spans[]`, every span in its turns' trees in tree order (`id`, unique in
  the window; `parent`, `""` for a turn; `kind`: `turn`, `model`, `tool`, `subagent` or `approval`;
  `name`, `start`, `end`, `duration_ms`, `agent`, `starts_agent`, `outcome`, and for a model span
  `call`: its `usage.api_call` joined by message or request id, with `model`, the token counts,
  `context_tokens` (uncached input plus cache reads and writes) and `cache` as below; null when no
  line matches); `agents[]`, one lane per agent (`id`, `type`, `launched_by`: the span that ran it,
  `parent`: that span's agent; `label`: its task label, when kept); a tool or subagent span's
  `target` is its kept tool target ([tool targets](recording.md)), `""` when none; and `markers[]` (`kind` `skill` or `compaction`, `ts`, `agent`,
  `name`: the skill, `method`: as `livy pr`'s `skills[]`).
  `--top N` sets how many spans `longest` lists. The span tree is in the text report only.

  A call's `cache` (`class`, `cause`, `previous_prefix`, `tokens_rewritten`, `gap_ms`,
  `mid_burst_drop`) compares its cache reads with the prefix the previous call on the same cache
  left (that call's reads plus writes; a cache is one session's thread or one subagent, on one
  model). `class` is `first` (nothing to reuse before it), `hit` (it read back all of that prefix
  it still sent), `partial_miss`, or `full_miss` (it read back at most a tenth). A miss has a
  `cause`, the first that applies: `compaction` (its thread compacted between the two calls),
  `model_switch` (the first call on its model in a thread whose previous call was on another; it is
  judged against that call), `idle_past_1h` or `idle_past_5m` (the gap passed the lifetime the cache
  was last written with) or `unexplained`.
  `tokens_rewritten` is the part of the previous prefix a miss wrote again.

## `livy.pr/1`

Written by [`livy pr --json`](pr.md).

`livy pr --json` writes one `livy.pr/1` document for a pull request's commits: `why` (a
`livy.why/1` document), `profile` (a `livy.profile/1` document; `--top N` as there), `skills[]` (each
`skill.loaded` line inside a commit's window: `ts`, `session_id`, `agent_id`, `skill`, `scope`,
`trigger`, `sha256`, `tree_sha256`, the `commits` whose windows hold it, `method`: how the skill
was used, `skill_tool`, `read` or `slash`, and `source`: `hook` or `transcript`; one entry per use),
`skills_in_context` (the skills the commits' sessions had listed by their windows' end: `sessions`,
how many sessions the windows hold, `listed`, how many of them have a listing, and `skills[]`, each
`skill` with the number of `sessions` that listed it, `used` when a `skills[]` entry used it, and
the listed `digest` of a used one; a skill used but never listed has `sessions` 0),
and `source`. It reads
only the lines the commits need from Livy's local index, so its cost follows the pull request,
not the machine's history; the answer is the one `livy why` and `livy profile` give, except that
it never looks a commit up as a squash merge on GitHub (`squash` is always null).

`cost` is an estimate of what the pull request's API calls cost at the vendors' list prices:
`estimated_usd`, `calls`, `unpriced_calls`, `unpriced_models` and `basis`, for the pull request
(each call once) and for each commit's windows (`cost.commits[]`). Prices come from one table built
into the binary, `internal/price/prices.json`, each row with its source and the date it was read. A
call to a model the table lacks, at a tier or speed other than standard, or with a prompt longer than
the vendor gives a rate for (Sonnet 4.5 and 4 over 200K tokens), is counted as unpriced
and never priced at $0 (`unpriced_models` names the unpriced calls' models, `basis` the reasons);
`estimated_usd` is null when no call was priced. Cache writes are priced at
the 5-minute or 1-hour rate the call records, and at the 5-minute rate when it records no split
(`basis` says how many). Your plan or contract may bill differently.

`cost` also says how well the calls reused the prompt cache, for the pull request and each commit:
`cache_hit_rate` is cache reads over all input tokens (reads, writes and uncached input; null with
none); `cache_classes` counts the calls by cache class (and `unclassified`, a call with no id), and
`cache_misses` gives each cause's `count` and `tokens_rewritten`. `cache_drops_mid_burst` (`count`,
`tokens_rewritten`) is the `unexplained` misses under 5 minutes after the previous call that wrote
at least 10,000 tokens to the cache while reading back under half of the previous prefix. No miss
is priced.

`unrecorded_sessions[]` lists each session the commits name that has no line on this machine
(`session_id`, and the `commits` naming it): a teammate's thread, or one recorded on another machine.
Its work and cost are unknown, not none.

`empty_windows[]` lists each commit's session window with no model call in the ledger (`commit`,
`session_id`, `kind`, `reason`), so a reader shows that window's calls, tools and time as unknown,
never as 0. `kind` is `not_extracted` (the session's transcript on this machine has calls in the
window the extractor has not read yet: run `livy extract`), `out_of_scope` (they were read, but worked
outside every in-scope repo), `no_calls` (the transcript has no model call in the window: a commit by
a hook, a script or a command the model did not run), `no_transcript` (no transcript of the session
on this machine: another machine, or an app whose transcripts Livy does not read), `harness` (a
Codex or other session whose usage Livy reads another way) or `unreadable` (no call was found, but a
transcript could not be read in full, so the cause is unknown). It reads the session's transcripts for
their model calls' ids and times only, never their text.
