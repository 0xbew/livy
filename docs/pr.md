# One pull request, fast (`livy pr`, `livy reindex`)

```sh
livy pr --json --repo OWNER/NAME --branch B --commits SHA,SHA   # run in the repo's clone
livy pr --json --repo OWNER/NAME --branch B                     # the commits recorded on B
livy reindex                                                     # build or rebuild the index
```

`livy pr --json` writes one `livy.pr/1` document for a pull request's commits: the `livy why` and
`livy profile` answers, the skills used and listed, and an estimated cost. Every field is in
[Machine-readable output](json-output.md#livypr1). Its commits' sessions come from the same
`commit.recorded` lines and `Agent-Session` and `Amp-Thread-ID` trailers `livy why` reads, and
trailers are unauthenticated text ([`livy why`](why.md)); a session they name with no line on this
machine is listed in `unrecorded_sessions[]`, its work and cost unknown, not none.

The index (`index/` in the data folder) keeps each ledger line and span a second time, in small
files keyed by session, by repo and branch, and by commit sha. Every hook, extraction and the OTEL
receiver add to it as they write; the daily job builds it when it is missing and prunes files
older than `emit.keep_uploaded_days`. `livy reindex` rebuilds it from the ledger, segments and the
OTEL stream. With no usable index, `livy pr` reads everything, as `livy why` does, and
`source.kind` is `scan` with the reason; `--scan` asks for that. The index holds the same lines as
the files it is built from, with the same permissions; `livy uninstall --purge` deletes it.
