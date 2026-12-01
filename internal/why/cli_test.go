package why

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0xbew/livy/internal/oldnames"
)

// twoCommitRepo is a repo with two commits, the test running inside it, Livy's data folder
// under the test's temp dir and no org in scope, so nothing reaches the network.
func twoCommitRepo(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	t.Setenv("HOME", root)
	t.Setenv("LIVY_DIR", filepath.Join(root, "data"))
	for _, k := range []string{"LIVY_SCOPE_ORGS", oldnames.LivyEnv("SCOPE_ORGS"), oldnames.RecorderEnv("ORGS")} {
		if k != "" {
			t.Setenv(k, "")
		}
	}
	gitRun(t, "init", "-q", "-b", "main", repo)
	t.Chdir(repo)
	gitRun(t, "commit", "-q", "--allow-empty", "-m", "first")
	gitRun(t, "commit", "-q", "--allow-empty", "-m", "second")
}

func gitRun(t *testing.T, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@example.test", "-c", "core.hooksPath=/dev/null"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// Guards #142: `livy why HEAD --per-prompt` printed the usage line, because flag parsing
// stopped at the revision; people write flags last.
func TestFlagsAfterTheRevision(t *testing.T) {
	twoCommitRepo(t)
	var out, errb bytes.Buffer
	if code := Main([]string{"HEAD", "--per-prompt"}, &out, &errb); code != 0 || !strings.HasPrefix(out.String(), "commit ") {
		t.Errorf("why HEAD --per-prompt = exit %d, stdout %q, stderr %q; want exit 0 and a report", code, out.String(), errb.String())
	}
}

// Guards: an A..B written the wrong way round said only that it names no commits, and the
// user had to work out that B was behind A.
func TestEmptyRangeSaysWhy(t *testing.T) {
	twoCommitRepo(t)
	for _, tc := range []struct{ rng, want string }{
		{"HEAD..HEAD~1", "did you mean HEAD~1..HEAD?"},
		{"HEAD..HEAD", "the same commit"},
	} {
		var out, errb bytes.Buffer
		if code := Main([]string{tc.rng}, &out, &errb); code != 2 || !strings.Contains(errb.String(), tc.want) {
			t.Errorf("why %s = exit %d, stderr %q; want exit 2 and %q", tc.rng, code, errb.String(), tc.want)
		}
	}
}

// Guards: a tool reading `livy why` by parsing its text, which breaks on any wording change.
// `--json` writes one document whose field names are the contract (schema livy.why/1); the
// expected shape here is written out by hand, not taken from the package's own types.
func TestWhyJSON(t *testing.T) {
	twoCommitRepo(t)
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.TrimSpace(string(out))
	ledgerLines := `{"event":"prompt.submitted","ts":"2026-11-12T10:00:00+00:00","session_id":"s-1","prompt_id":"p-1"}
{"event":"commit.recorded","ts":"2026-11-12T10:10:00+00:00","session_id":"s-1","prompt_id":"p-1","repo":"o/r","branch":"main","harness":"claude-code","commit_sha":"` + sha + `"}
`
	if err := os.MkdirAll(os.Getenv("LIVY_DIR"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(os.Getenv("LIVY_DIR"), "ledger.jsonl"), []byte(ledgerLines), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Main([]string{"--json", "HEAD"}, &stdout, &stderr)
	var got struct {
		Schema  string `json:"schema"`
		Commits []struct {
			SHA      string `json:"sha"`
			Sessions []struct {
				ID         string         `json:"session_id"`
				WindowFrom *string        `json:"window_from"`
				WindowTo   string         `json:"window_to"`
				Prompts    []string       `json:"prompt_ids"`
				Tools      map[string]int `json:"tools"`
			} `json:"sessions"`
		} `json:"commits"`
		Read struct {
			Unread []string `json:"unread"`
		} `json:"read"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || code != 0 {
		t.Fatalf("why --json HEAD = exit %d, %v; stdout %q, stderr %q", code, err, stdout.String(), stderr.String())
	}
	if got.Schema != "livy.why/1" || len(got.Commits) != 1 || got.Commits[0].SHA != sha || len(got.Commits[0].Sessions) != 1 {
		t.Fatalf("why --json HEAD = %+v, want schema livy.why/1 and one commit %s with one session", got, sha)
	}
	s := got.Commits[0].Sessions[0]
	if s.ID != "s-1" || s.WindowFrom != nil || s.WindowTo != "2026-11-12T10:10:00Z" || len(s.Prompts) != 1 || s.Prompts[0] != "p-1" || s.Tools == nil || got.Read.Unread == nil {
		t.Errorf("session = %+v, read.unread %v; want s-1 from the session's start (null) to 10:10:00Z, prompt p-1, tools {} and unread [] not null", s, got.Read.Unread)
	}
}

// Guards: every commit Amp makes in a hosted orb showed no session and $0, because Amp marks its
// commits with an Amp-Thread-ID trailer (a thread URL, the message below is the real one's shape)
// and why read only Agent-Session. A URL may carry a query, a fragment, a trailing slash or a
// comma, which the old comma separator split; anything not a thread names no session.
func TestAmpThreadTrailer(t *testing.T) {
	twoCommitRepo(t)
	const id = "T-01a00000-0000-7000-8000-00000000a001"
	const other = "T-01a00000-0000-7000-8000-00000000a002"
	const url = "https://ampcode.com/threads/" + id
	for _, tc := range []struct {
		name, msg, harness string
		sessions           []string
	}{
		{name: "the orb's commit", msg: "Greet empty name as stranger\n\nAmp-Thread-ID: " + url +
			"\nCo-authored-by: <owner> <<owner email>>\n", sessions: []string{id}, harness: "amp"},
		{name: "neither trailer", msg: "Greet empty name as stranger\n\nCo-authored-by: <owner> <<owner email>>\n"},
		{name: "both trailers, Agent-Session first", msg: "x\n\nAgent-Session: s-1\nAgent-Harness: claude-code@2.1.319\nAmp-Thread-ID: " + url + "\n",
			sessions: []string{"s-1", id}, harness: "claude-code@2.1.319"},
		{name: "both trailers, no Agent-Harness: no harness guessed", msg: "x\n\nAgent-Session: s-1\nAmp-Thread-ID: " + url + "\n",
			sessions: []string{"s-1", id}},
		{name: "one thread in both trailers counts once", msg: "x\n\nAgent-Session: " + id + "\nAmp-Thread-ID: " + url + "\n",
			sessions: []string{id}, harness: "amp"},
		{name: "query, fragment and trailing slash", msg: "x\n\nAmp-Thread-ID: " + url + "/?x=1#y\n", sessions: []string{id}, harness: "amp"},
		{name: "a comma in the URL", msg: "x\n\nAmp-Thread-ID: " + url + "?a=1,2\n", sessions: []string{id}, harness: "amp"},
		{name: "a bare thread id", msg: "x\n\nAmp-Thread-ID: " + id + "\n", sessions: []string{id}, harness: "amp"},
		{name: "every Amp-Thread-ID line", msg: "x\n\nAmp-Thread-ID: " + url + "\nAmp-Thread-ID: https://amp.example.test/threads/" + other + "\n",
			sessions: []string{id, other}, harness: "amp"},
		{name: "a comma-joined Agent-Session still splits", msg: "x\n\nAgent-Session: s-1, s-2\n", sessions: []string{"s-1", "s-2"}},
		{name: "not a thread URL", msg: "x\n\nAmp-Thread-ID: https://ampcode.com/settings/" + id + "\n"},
		{name: "a thread URL with no thread id", msg: "x\n\nAmp-Thread-ID: https://ampcode.com/threads/T-abc\n"},
		{name: "a percent-encoded thread id, which the hook's grep cannot find", msg: "x\n\nAmp-Thread-ID: https://ampcode.com/threads/T-01a00000%2D0000-7000-8000-00000000a001\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gitRun(t, "commit", "-q", "--allow-empty", "--cleanup=verbatim", "-m", tc.msg)
			c, err := commitFacts("HEAD")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(c.Sessions, tc.sessions) || c.Harness != tc.harness {
				t.Errorf("commit %q: sessions %q, harness %q; want %q, %q", tc.msg, c.Sessions, c.Harness, tc.sessions, tc.harness)
			}
		})
	}
}
