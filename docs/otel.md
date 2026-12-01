# OTEL export (on by default)

Claude Code and Codex can export their own telemetry: logs, metrics and traces, with
tokens, cost and timing per API call. Livy sends it to one of three places
(`otel.destination` in the config is `sink`, `collector` or `none`). **`livy install` turns Livy's
own receiver on by default**, so a machine records OTEL from its first install; `livy install
--otel-to none` turns it off and records `otel.destination: none`, which later installs keep.
With `--no-schedule`, or where there is no launch agent or systemd user service to keep it
running, it stays off and install says so.

- **Livy's own receiver** (the default; `livy install --otel-to sink`). The OTEL stays on this
  machine unless the sink you configured is remote: it leaves only through that sink. A background
  service on `127.0.0.1:14319` takes both clients' exports (OTLP/JSON, with a key from the
  data folder), removes identity and content by the same rules as the collector below, and
  writes them to disk (the service is `livy relay --sink`). `livy emit` ships them through the sink you configured, under
  `source=otel/dt=<day>/handle=<handle>/`. An export is accepted once it is on disk, so a
  network outage loses nothing. **An export made while the receiver is down is lost**,
  because neither client queues one across a refused connection. The service restarts
  itself, and `livy doctor` fails while it is not answering.
  The receiver also keeps each tool decision (OTEL's `tool_decision`: accepted or rejected, and by
  config, a hook or the user) as one text-free line under `tool-decisions/` in the data folder,
  kept 90 days and never shipped, so `livy why --per-prompt` can count what each prompt had
  approved, not only what was refused.
- **What the receiver keeps:** every session's export, in any folder or repository, a personal
  project's included: token counts, cost, model names, tool names and decisions, timings and
  session ids, with identity and prompt, reply and tool text removed. To leave projects out,
  list them in `otel.ignore`, in `~/.livy/config.json` or the managed file (a managed list
  replaces the user's): a folder (`"~/personal"`, `"/abs/path"`, a glob allowed in any
  segment), which covers it and everything under it, or a repository as `"owner/repo"`
  (`"me/*"`), matched against the origin of the repository the session works in, on any host.
  Anything else, or a malformed glob, matches nothing (doctor says so), though it still counts as a list.
  The receiver drops a listed project's records before anything is written: nothing of them is
  stored or shipped, and no ledger line names them. It places a Claude Code session by the
  folder Claude Code runs its header helper in (`livy otel-headers`, sent with each export and
  never stored), and a Codex record by the folder its conversation's rollout records. While the
  list names anything, a record whose project cannot be told is dropped too: Codex's metrics
  and most of its spans name no conversation, so they are dropped for every project, and a
  Claude Code session started before this version loses its exports until Claude Code runs the
  helper again (about every 29 minutes) or restarts. The list is read on each export, so a
  change needs no restart. `livy doctor` shows it and counts the exports it cut.
- **An OTLP endpoint you already have** (your own collector, or a vendor): `livy install
  --otel-to <endpoint> --otel-header-env NAME` (`--otel <endpoint>` is the same). Nothing is
  deployed. `otel.ignore` does not apply: Claude Code exports straight to the endpoint and Livy
  never sees it (doctor warns when the list names anything).
- **A fresh collector in your own cloud**: `deploy/otel/gcp.sh up` or
  `deploy/otel/aws.sh up` runs the upstream OpenTelemetry Collector. It stores every signal
  in the bucket Livy's uploads use, with identity and free text removed first. See
  [`deploy/otel/README.md`](../deploy/otel/README.md). `otel.ignore` does not apply here either: only Livy's own receiver
  applies it (doctor warns when the list names anything).
