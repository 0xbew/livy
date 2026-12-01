# Where the data goes

`livy emit` rotates the ledger into segments and ships each as
`source=agent-hooks/dt=<UTC day>/handle=<handle>/<sha256[:16] of its bytes>.jsonl.gz`,
create-only: a retry targets the same key, "already there" counts as shipped, and a
segment leaves `segments/` only once the sink confirms it. A shipped ledger segment is then
kept under `uploaded/` in the data folder for `emit.keep_uploaded_days` (30 by default, counted
from the upload) so `livy why` can still read it, and pruned after that. Emit runs at session end,
at most every 5 minutes mid-session, and daily. The otel stream's shipped segments are kept the
same way, under `otel/uploaded/`, so `livy profile` can still read their spans. A refused upload keeps everything, writes one
`ledger.error`, and does not grow the backlog. The sink is one setting.

**When no sink is set, install sets a local one:** `{"type": "local", "path": "<home>/livy-data"}` in
`~/.livy/config.json`, with the folder made owner-only (0700), so segments and OTEL ship there
instead of piling up in the data folder (where the OTEL stream would fill its cap and refuse
exports). A sink set anywhere (the managed file, `LIVY_SINK_*`, the config, a profile) always
wins, and a re-install keeps the sink already recorded. `livy doctor` shows it as
`sink local · ~/livy-data`.

| `sink.type` | Keys | Credentials (never stored by Livy) |
|---|---|---|
| `local` | `path` (absolute folder) | none |
| `gcs` | `bucket`, `prefix`, `auth` (`gcloud` / `adc` / `command`), `writer_sa`, `account`, `token_command`, `endpoint` | a short-lived token per pass: `gcloud auth print-access-token` (impersonating `writer_sa`), Application Default Credentials, or a command that prints a token |
| `s3` | `bucket`, `prefix`, `region`, `profile`, `credential_command`, `endpoint` | the AWS chain: env, `credential_command` (credential_process JSON), the aws CLI (SSO, profiles), container or instance role |
| `git` | `remote` (an https URL with no user or token, or an absolute path), `branch` (default `main`) | git's own credential helper; each object is one commit, pushed |

`endpoint` points either at an emulator or an S3-compatible server (MinIO, R2, RustFS).
