# What Livy records

The summary and the guarantees are in the [README](../README.md). This page is the full list.

- **Records facts only:** event name, UTC time, repo (`owner/name`), branch, session and
  prompt ids, model names, the hook and tool names, the size of the hook's input, and the
  paths of instruction files that loaded (repo-relative inside the repo, `~/...` under
  your home folder, otherwise as given).
- **Ticket key:** `work.started`, `prompt.captured` and `commit.recorded` carry `ticket_key`: the
  first match of `ticket.regex` in the branch name (for a commit, then in its message's subject),
  upper-cased (a capture group, when the pattern has one), or `no-ticket` when none matches. A
  pattern that does not compile is said in a `ledger.error` and the default decides.
- **Codex:** through Codex's hooks (`livy hook --harness codex <event>`), session start and end,
  each prompt's id (its turn id), each tool call, subagent launches and turn ends, every line
  `harness: codex` with its model. A subagent's brief is not taken for a prompt, and a
  `gh pr create` counts as a PR opened only when its call exited 0 in the rollout. Codex reports
  no loaded instruction file, model switch or skill load, so none is recorded for it.
- **Commits:** `commit.recorded` for each commit (its SHA, and for an agent's commit the
  harness, the session and that session's newest prompt id), and `commit.rewritten` for each
  old -> new SHA pair after an amend or a rebase. A pick a rebase replays is recorded too, and
  its `commit.rewritten` rebase line marks it as a replay. A Codex commit's prompt id is the
  turn it was made in (Codex has no prompt id; its turn id stands for one).
- **Skills:** `skill.loaded` each time Claude Code or Amp loads a skill, `trigger` `agent` (the model
  called the Skill tool) or `slash` (a person typed `/name`), with its scope, the sha256 of its
  SKILL.md as read from disk right after the load (`hash_method` `disk-after-load`) and of the
  whole folder (`tree_sha256`, the shasum listing of every file, sorted). Never the skill's text,
  the words typed after `/name`, a path, or a folder or plugin name: a folder-scoped skill's
  folder goes out as `scope_dir_hash`, and a plugin's name as its sha256 unless it is public.
  A Skill tool load Livy cannot hash (a built-in skill, a plugin's files) is recorded without a
  hash, and a `ledger.error` says why. A typed `/name` is recorded only when a SKILL.md for it is
  on disk: otherwise it is a built-in command or ordinary text. Amp's plugin events fire for its
  `skill` tool, and an Amp load is written from that tool's result (`trigger` `agent`). Amp names the
  folder it loaded a skill from, so its loads are hashed from that folder, built-in ones too (`scope`
  `builtin`). A skill from the person's or the workspace's Amp skill repo is `user` or `workspace`,
  and one from any other owner in Amp's skill cache is `other`, never that owner's name.
  Extraction also writes a Claude Code agent's skill uses from its transcript (`source`
  `transcript`): each Skill tool call that worked (`trigger` `agent`) and each Read of a
  `skills/<name>/SKILL.md` (`trigger` `read`), with no hash. It catches what the hook cannot see: a
  session started outside the repo (its hooks are scoped by that folder) and an agent that reads a
  skill instead of calling it. A use is placed by the call's folder or the folder it named, else by
  the skill's folder in an in-scope repo, else by the same agent's next call (waiting for it while
  the transcript may still grow); with none it is out of scope and leaves nothing. Readers keep one line per use (the hook's, when both wrote one).
- **Skills in context:** `skills.listed` for each skill listing Claude Code writes into a transcript:
  the skills it offered the model as available, used or not, at a session's start
  (`listing_initial` true) and when more became available later (an update, naming only the new
  ones). It carries `listed_skills` (each `skill`, named as a Skill call's is, and Claude Code's
  `digest` for it when the transcript has one), `skill_count`, `listing_id`, the session and agent.
  Never a skill's description, which the listing also holds. Placed by the record's folder, as a
  call is, else by the same agent's next call in an in-scope repo, as a skill use is (waiting for
  it while the transcript may still grow): one line per listing, in the repo of that call, and a
  pull request joins listings by session. With none it leaves nothing. Each transcript is read for its listings from its first byte once, so an upgrade
  recovers the listings of every transcript still on disk at its next extraction; Claude Code
  deletes transcripts after `cleanupPeriodDays` (30 days unless set), and `livy doctor` warns
  below 60.
- **Never records** prompt or reply text, tool inputs or outputs, shell commands, the
  working folder, transcript paths, or a PR number read from `gh pr create` output.
  (Prompt text is kept only in the [local vault](prompts.md#prompt-text-kept-on-this-machine-livy-show), never in the ledger, and never sent from it.)
- **Tool targets, on this machine only:** for each Claude Code tool call, a short target in
  `tool-targets/` in the data folder (owner-only, one file per day, kept 90 days, never shipped):
  the file a read or edit named (repo-relative, or `~/` under home), the folder a search ran in, the
  program a shell command ran (with its subcommand for `git`, `go`, `gh`, `npm`, `pnpm`, `yarn`,
  `cargo`, `docker`, `kubectl`, `gcloud` and `uv`), a fetch's host, a subagent's task label (the
  Agent call's description, never its prompt) and a skill's name. Never an argument's value, a
  search pattern, a URL's path or query, or any output. Each is scrubbed and audited with the
  denylist and dropped when the audit refuses it; with no denylist none is kept. `livy pr` and
  `livy profile` show them on a trace's spans.
  `work.pr_opened` is written only when a Bash command, read as the shell reads it,
  actually runs `gh pr create`.
- **Only the orgs and repos you name.** A repo is in scope only when its `origin` is on
  a configured host (`github.com` unless `scope.hosts` says otherwise; SSH aliases resolved)
  under an org you configured (`scope.orgs`), or is one you named as `owner/repo`
  (`scope.repos`), which brings in that repository and none of its owner's others. No org is
  built in: with neither configured nothing is recorded. An out-of-scope repo leaves no trace in the ledger.
  OTEL is not scoped this way: see [OTEL export](otel.md) and `otel.ignore`.
  Hooks are scoped by the folder Claude Code was started in: started outside the repo (a parent
  folder, the home folder) and working in it by path, a session records its calls and tools but no
  prompt, and `livy doctor`'s `prompt capture` row counts such sessions from the last 7 days.
