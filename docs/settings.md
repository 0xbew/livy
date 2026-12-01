# Settings and the managed file

Highest first: an admin's managed file, then `LIVY_*` environment variables, then
`~/.livy/config.json`, then built-in defaults. A key the managed file sets cannot be
changed by a lower layer, and a managed key under `sink`, `prompts.sink` or `denylist` locks
that whole section (a managed `sink` key locks `prompts.sink` too). A managed
file that sets one of `scope.orgs` and `scope.repos` decides both: the other key from a lower
layer is ignored, as it would widen what the admin scoped.

| Setting | File key | Environment |
|---|---|---|
| Orgs in scope | `scope.orgs` (list) | `LIVY_SCOPE_ORGS` (comma-separated) |
| Single repos in scope | `scope.repos` (list of `owner/repo`; default none) | `LIVY_SCOPE_REPOS` (comma-separated) |
| Hosts in scope | `scope.hosts` (list; default `github.com`) | `LIVY_SCOPE_HOSTS` |
| Handle | `identity.handle` | `LIVY_IDENTITY_HANDLE` |
| Sink | `sink.*` ([sinks](sinks.md)) | `LIVY_SINK_TYPE`, `LIVY_SINK_BUCKET` |
| Ticket key pattern | `ticket.regex` (Go RE2; default `(?:^\|[^A-Za-z0-9])([A-Z][A-Z0-9]+-\d+)`, case-sensitive) | `LIVY_TICKET_REGEX` |
| Days a shipped segment is kept locally | `emit.keep_uploaded_days` (default 30; 0 keeps none) | |
| Projects whose OTEL the receiver drops | `otel.ignore` (list; default none; see [OTEL export](otel.md)) | |
| Data folder | | `LIVY_DIR` (default `~/.livy`) |

The managed file is `/etc/livy/managed.json` on Linux, `/Library/Application Support/Livy/managed.json`
on macOS and `%ProgramData%\Livy\managed.json` on Windows. A file that repeats a key is refused
as a whole.

A data folder other than the one `livy install` set up (a scratch `LIVY_DIR` for a test or a
probe) never ships to the user file's sinks: it uploads only to a sink its own `config.json`
names (or the managed file or the environment sets). `livy doctor` says when the folder in use
is such a folder. Re-run `livy install` with `LIVY_DIR` set to move the installed folder.
