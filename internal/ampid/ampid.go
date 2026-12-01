// Package ampid reads Amp's Amp-Thread-ID commit trailer: the thread a commit was made in,
// whose id is the session id Livy records Amp's lines under. Amp writes it on every commit it
// makes, hosted orbs included, where no Livy hook stamps Agent-Session.
package ampid

import (
	"net/url"
	"regexp"
	"strings"
)

// Trailer is the key Amp writes.
const Trailer = "Amp-Thread-ID"

// Harness is the harness name Livy records Amp's lines under.
const Harness = "amp"

// ValueSep joins a trailer's values in TrailerValues: a unit separator, which no URL holds (a
// comma can).
const ValueSep = "\x1f"

// TrailerValues is git log's format placeholder for every value of one trailer key, joined by
// ValueSep.
func TrailerValues(key string) string { return "%(trailers:key=" + key + ",valueonly,separator=%x1f)" }

// threadsSegment is the path segment that comes before a thread id in a thread URL.
const threadsSegment = "threads"

// idShape is a thread id as Amp writes it: "T-" and a lowercase UUID.
var idShape = regexp.MustCompile(`^T-[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// IsID reports whether s is an Amp thread id.
func IsID(s string) bool { return idShape.MatchString(s) }

// ID is the thread id one Amp-Thread-ID value names: a bare id, or an http(s) URL on any host
// whose path ends in /threads/<id> (the id written literally, never percent-encoded), its query,
// fragment and a trailing slash ignored. ok is false for anything else, which names no session.
func ID(value string) (id string, ok bool) {
	v := strings.TrimSpace(value)
	if IsID(v) {
		return v, true
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", false
	}
	// The escaped path, so an id is only ever read as written: the hook finds a session's
	// commits by grepping the message for the literal id.
	parts := strings.Split(strings.TrimSuffix(u.EscapedPath(), "/"), "/")
	if len(parts) < 2 || parts[len(parts)-2] != threadsSegment || !IsID(parts[len(parts)-1]) {
		return "", false
	}
	return parts[len(parts)-1], true
}
