# Denylist

The denylist names the people (and vendors) whose names are scrubbed from any text Livy sends.
Livy keeps a local copy at `denylist.json` in the data folder (`denylist.path` moves it), mode
`600`. No source is built in: name yours under `denylist.source` in the config, and Livy
refreshes the copy from it.

| `denylist.source.type` | Keys | Holds |
|---|---|---|
| `file` | `path` (absolute) | the copy's own shape: `{"identities": [...], "vendors": [...], "version": N}` |
| `gcs` | `bucket`, `object`, plus the gcs sink's `auth`, `writer_sa`, `account`, `token_command`, `endpoint`, `gcloud` | the same shape |
| `s3` | `bucket`, `object`, plus the s3 sink's `region`, `profile`, `credential_command`, `endpoint` | the same shape |
| `secretmanager` | `secret`, `project`, plus the gcs sink's credential keys | the payload without `version`; the secret version's number becomes the version |

```json
{"denylist": {"source": {"type": "secretmanager", "secret": "my-denylist", "project": "my-project",
                         "auth": "gcloud", "writer_sa": "writer@my-project.iam.gserviceaccount.com"}}}
```

Credentials work as they do for the sinks and are never stored. With `auth: gcloud` the secret
is read with one `gcloud secrets versions access latest` call, so the identity needs only
`secretAccessor`. `livy install` refreshes the copy, `livy install --refresh-denylist` refreshes
only the copy, and the daily flush refreshes it once a day. A hook never fetches it. A fetch that
fails, finds no version, or gets something that is not a whole valid denylist keeps the copy as
it was and says why. The copy is replaced atomically, and only after it has been read back the
way every sender reads it. `livy doctor`'s `denylist` row shows the copy's version and age,
and warns when the last refresh failed or the copy has not been confirmed for 3 days. A copy kept
by hand (no source) or copied from a local file is never called stale.

Without a copy, names are not scrubbed: spot-checks still remove secrets, addresses and phone
numbers, but send names as written. A copy that cannot be used stops spot-checks sending
anything until it is replaced. The list's text never appears in output, the ledger or the refresh
record (`denylist-refresh.json`), only its version and why a refresh failed.
