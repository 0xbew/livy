package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0xbew/livy/internal/clock"
	"github.com/0xbew/livy/internal/extract/claudecode"
	"github.com/0xbew/livy/internal/extract/cli"
	"github.com/0xbew/livy/internal/ledger"
)

// checkHeldTranscripts fails while the extractor holds any transcript before a record it does not
// read: that file's calls from there on are not captured, and nothing else on the machine says so.
// Files an older Livy held at a record this one reads only warn: the next extract writes them.
func checkHeldTranscripts(r *Report, dir string) {
	h := claudecode.LoadProgress(dir).Held(cli.Roots(nil))
	stuck := h.Files - h.Released
	switch {
	case h.Files == 0 && h.Unlisted > 0:
		r.add(Warn, "held transcripts", "%d transcript director(y/ies) could not be listed: whether Livy holds a "+
			"transcript there is unknown", h.Unlisted)
	case h.Files == 0:
		r.add(OK, "held transcripts", "none: no transcript is held at a record Livy does not read")
	case stuck == 0:
		r.add(Warn, "held transcripts", "%d transcript(s) held by an older Livy at a record this one reads: their usage, "+
			"call.detail and tool.outcome lines are written on the next extract%s", h.Released, unlisted(h))
	default:
		r.add(Fail, "held transcripts", "%d transcript(s) held and not read past the hold (%s): their usage, call.detail "+
			"and tool.outcome lines from there on are NOT captured; once Livy reads them, its next extract catches up%s",
			stuck, heldWhy(h), unlisted(h))
	}
}

// heldWhy names what holds the stuck files: each unknown record type with its file count, then
// the files held at another shape and the ones that could not be read.
func heldWhy(h claudecode.Held) string {
	var why []string
	for _, kind := range slices.Sorted(maps.Keys(h.Types)) {
		why = append(why, fmt.Sprintf("unknown type %s in %d", kind, h.Types[kind]))
	}
	if h.Shapes > 0 {
		why = append(why, fmt.Sprintf("a record shape Livy does not read in %d", h.Shapes))
	}
	if h.Unread > 0 {
		why = append(why, fmt.Sprintf("%d that could not be read", h.Unread))
	}
	if h.Released > 0 {
		why = append(why, fmt.Sprintf("plus %d held by an older Livy, written on the next extract", h.Released))
	}
	return strings.Join(why, "; ")
}

// unlisted notes the transcript directories that could not be listed, where a hold is unknown.
func unlisted(h claudecode.Held) string {
	if h.Unlisted == 0 {
		return ""
	}
	return fmt.Sprintf("; plus %d transcript director(y/ies) that could not be listed", h.Unlisted)
}

// usageWindow is how far back the usage check looks for Claude Code turns and their usage lines.
const usageWindow = 24 * time.Hour

// usageSettle is how old a turn must be before its usage is expected: the extractor reads a
// transcript at the next emit, which waits on a throttle.
const usageSettle = 30 * time.Minute

// checkUsageWritten warns when Claude Code turns ended in the last usageWindow but no
// usage.api_call line was written for that window: the extractor is not reading transcripts.
// Turns, not session starts: a session opened and closed without a prompt makes no API call.
func checkUsageWritten(r *Report, dir string) {
	now := clock.Now()
	c := usageCounts{from: now.Add(-usageWindow), settled: now.Add(-usageSettle)}
	c.read(filepath.Join(dir, ledger.FileName))
	for _, sub := range []string{ledger.SpillDir, ledger.SegmentsDir, ledger.UploadedDir} {
		c.walk(filepath.Join(dir, sub))
	}
	switch {
	case c.turns > 0 && c.usage == 0 && c.unread:
		r.add(Warn, "usage lines", "%d Claude Code turn(s) ended in the last %.0fh and no usage.api_call line, but a ledger "+
			"file could not be read to its end, so whether usage was written is unknown", c.turns, usageWindow.Hours())
	case c.turns > 0 && c.usage == 0:
		r.add(Warn, "usage lines", "%d Claude Code turn(s) ended in the last %.0fh and no usage.api_call line: "+
			"transcripts are not being read; see `livy doctor --errors`", c.turns, usageWindow.Hours())
	case c.turns == 0:
		r.add(OK, "usage lines", "no Claude Code turn in the last %.0fh", usageWindow.Hours())
	default:
		r.add(OK, "usage lines", "%d usage.api_call line(s) for %d Claude Code turn(s) in the last %.0fh",
			c.usage, c.turns, usageWindow.Hours())
	}
}

// usageCounts is the Claude Code turns and usage lines in the window, from the ledger
// files this machine keeps.
type usageCounts struct {
	from, settled time.Time
	turns, usage  int
	unread        bool // a file or folder not read to its end: a missing usage line proves nothing
}

// walk reads every .jsonl file under root modified inside the window: a line from the window
// reached its file no earlier than the line's own time.
func (c *usageCounts) walk(root string) {
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			c.unread = c.unread || p != root || !errors.Is(err, fs.ErrNotExist)
		case !d.IsDir() && strings.HasSuffix(p, ".jsonl"):
			if info, err := d.Info(); err != nil || !info.ModTime().Before(c.from) {
				c.read(p)
			}
		}
		return nil
	})
}

func (c *usageCounts) read(path string) {
	c.unread = !eachLine(path, c.count) || c.unread
}

// count adds one line when it is a Claude Code turn.ended or usage line inside the window. Codex's
// lines carry a harness; Claude Code's do not.
func (c *usageCounts) count(line []byte) {
	var rec struct {
		Event   string `json:"event"`
		TS      string `json:"ts"`
		Harness string `json:"harness"`
	}
	if json.Unmarshal(line, &rec) != nil || (rec.Harness != "" && rec.Harness != "claude-code") {
		return
	}
	ts, err := time.Parse(time.RFC3339, rec.TS)
	if err != nil || ts.Before(c.from) {
		return
	}
	switch rec.Event {
	case "usage.api_call":
		c.usage++
	case "turn.ended":
		if !ts.After(c.settled) {
			c.turns++
		}
	}
}
