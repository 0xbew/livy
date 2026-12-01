package why

import (
	"slices"
	"time"

	"github.com/0xbew/livy/internal/ampid"
)

// ampTurnCalls is when each of session id's Amp usage.api_call lines counts, by index into
// events, for the lines whose turn holds one of commits. Amp reports a turn's calls only when the
// turn ends, so every such line carries the turn's end, later than a commit the agent made during
// the turn; read as written, that commit's window holds none of its own turn's calls. Such a line
// counts at the first commit in its turn instead: once, in that commit's window, as each Claude
// Code call counts in the one window its own time falls in. A line whose turn has no commit, or
// whose turn's start the ledger lacks, counts at its own time.
//
// commits are the session's commits this window and its predecessors end at: the commit's own
// time and its first-parent ancestors made in the session. The first commit in a turn is the
// earliest, so every later commit's window sees the same one through its ancestors.
func ampTurnCalls(events []Event, id string, commits []time.Time) map[int]time.Time {
	started := turnStarts(events, id)
	out := map[int]time.Time{}
	for i, e := range events {
		if e.Event != eventUsage || e.SessionID != id || e.Harness != ampid.Harness || e.PromptID == "" {
			continue
		}
		start, ok := started[e.PromptID]
		end, parsed := parseTS(e.TS)
		if !ok || !parsed {
			continue
		}
		if first, ok := firstWithin(commits, start, end); ok {
			out[i] = first
		}
	}
	return out
}

// turnStarts is when each of session id's turns started: its prompt.submitted line's time, by
// prompt id.
func turnStarts(events []Event, id string) map[string]time.Time {
	out := map[string]time.Time{}
	for _, e := range events {
		if e.Event != eventSubmitted || e.SessionID != id || e.PromptID == "" {
			continue
		}
		if _, seen := out[e.PromptID]; seen {
			continue
		}
		if t, ok := parseTS(e.TS); ok {
			out[e.PromptID] = t
		}
	}
	return out
}

// firstWithin is the earliest of times in (from, to], and whether there is one. A commit in the
// same whole second as the turn's prompt was made in the turn before it, which ended by then.
func firstWithin(times []time.Time, from, to time.Time) (time.Time, bool) {
	var in []time.Time
	for _, t := range times {
		if t.After(from) && !t.After(to) {
			in = append(in, t)
		}
	}
	if len(in) == 0 {
		return time.Time{}, false
	}
	return slices.MinFunc(in, time.Time.Compare), true
}

// sessionCommits is the times of c and of its first-parent ancestors made in session s, up to
// s.To: the commits s's window and the windows before it end at. A replayed pick is not one.
func sessionCommits(c Commit, s Session, notPrevious map[string]bool) []time.Time {
	out := []time.Time{s.To}
	for _, a := range c.Ancestors {
		if slices.Contains(a.Sessions, s.ID) && !a.Committed.After(s.To) && !notPrevious[a.SHA] {
			out = append(out, a.Committed.UTC())
		}
	}
	return out
}
