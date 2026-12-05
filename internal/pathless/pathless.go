// Package pathless takes local file paths out of error text that leaves the machine: a home
// folder names a person, and a repository's folder names a project.
package pathless

import (
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

const (
	// openers are what may stand right before a cause in place of ": ", as a caller's text
	// opens a quote, bracket or value there.
	openers = "\"'`([<{=,"
	quotes  = "\"'`"
	// closers may end the text after the path, as a caller's wrapping leaves them; opens
	// pairs each with what opens it.
	closers = ")]}>\"'`"
	opens   = "([{<\"'`"
	// wordPunct are the punctuation marks that join a slash to the word before it, as in
	// "fork/exec", "a.b/c" or "x-y/z"; any other character before a slash ends a word.
	wordPunct = "._-~@+"
	// fileURL is the scheme a git remote on this machine may be written with.
	fileURL = "file:"
	// removed stands where a path was cut when no known cause ends the text.
	removed = "(path removed)"
)

// networkSchemes are the URL schemes whose "//" begins a host, never this machine's folders:
// the hosted sinks' and their APIs'. Any other scheme's "//" is cut as a path.
var networkSchemes = []string{"http", "https", "gs", "s3"}

// causes is every text an OS error may end with: the system's errno texts, the io/fs ones and
// io's EOFs.
var causes = func() []string {
	out := []string{fs.ErrInvalid.Error(), fs.ErrPermission.Error(), fs.ErrExist.Error(),
		fs.ErrNotExist.Error(), fs.ErrClosed.Error(), os.ErrDeadlineExceeded.Error(),
		io.EOF.Error(), io.ErrUnexpectedEOF.Error()}
	for e := syscall.Errno(1); e < 256; e++ {
		if t := e.Error(); !strings.HasPrefix(t, "errno ") {
			out = append(out, t)
		}
	}
	return out
}()

// Text is s cut from its first local path to its end, so "open /a/b: permission denied" reads
// "open: permission denied". Nothing after the path's start is copied: a folder name may hold
// any byte but "/" and NUL, so no rule can tell where a path ends. What follows the cut is
// only a known cause the text ends with, or "(path removed)", and any closing brackets.
func Text(s string) string {
	i := pathStart(s)
	if i < 0 {
		return s
	}
	head, rest := strings.TrimSuffix(s[:i], fileURL), s[i:]
	body := strings.TrimRight(rest, closers)
	tail := rest[len(body):]
	if n := len(head); n > 0 && strings.IndexByte(quotes, head[n-1]) >= 0 {
		head = head[:n-1]
	}
	tail = closing(head, tail)
	trimmed := strings.TrimRightFunc(head, unicode.IsSpace)
	spaced := len(trimmed) < len(head)
	head = trimmed
	if h, ok := strings.CutSuffix(head, ":"); ok {
		head, spaced = h, true
	}
	opened := head == "" || strings.IndexByte(openers, head[len(head)-1]) >= 0
	switch c := cause(body); {
	case c != "" && opened:
		return head + c + tail
	case c != "":
		return head + ": " + c + tail
	case spaced:
		return head + " " + removed + tail
	}
	return head + removed + tail
}

// closing is the closers of tail that close what head left open.
func closing(head, tail string) string {
	var b strings.Builder
	for k := 0; k < len(tail); k++ {
		c, o := tail[k], opens[strings.IndexByte(closers, tail[k])]
		kept := strings.Count(b.String(), string(c))
		if o == c && (quoteMarks(head, c)+kept)%2 == 1 ||
			o != c && strings.Count(head, string(o)) > strings.Count(head, string(c))+kept {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// quoteMarks is how many times q opens or closes a quote in s: an apostrophe between two
// letters, as in "can't", does neither.
func quoteMarks(s string, q byte) int {
	n := 0
	for k := 0; k < len(s); k++ {
		inWord := k > 0 && k+1 < len(s) && wordByte(s[k-1]) && wordByte(s[k+1])
		if s[k] == q && !inWord {
			n++
		}
	}
	return n
}

// Error is err's text with every absolute path cut out, as Text cuts it.
func Error(err error) string { return Text(err.Error()) }

// pathStart is the index of the first local path in s, or -1: a "/" that begins a word,
// whatever follows it, a "~" that begins a word and runs to a "/" ("~/", "~alice/"), or a
// Windows path that begins a word (windowsPath). A word begins at the start of s or after any
// character but a letter, a digit or wordPunct, so "fork/exec", "owner/repo" and "MB/s" stay,
// and a path after a colon, backtick, brace or curly quote is cut. A file URL's path begins
// after "file:", a colon. The "//" of a networkSchemes URL is skipped: what follows it is a
// host, not this machine's folders.
func pathStart(s string) int {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '/' && c != '~' && c != '\\' && !asciiLetter(c) || !wordStart(s, i) {
			continue
		}
		switch {
		case c == '/' && networkURL(s, i):
			i++
		case c == '/', c == '~' && tildePath(s[i+1:]), windowsPath(s[i:]):
			return i
		}
	}
	return -1
}

// windowsPath is whether s begins with a Windows path: a drive (`C:\`, "C:/") or a share
// (`\\host\`), as a Windows OS error names a home folder (`C:\Users\alice\...`).
func windowsPath(s string) bool {
	if len(s) >= 3 && asciiLetter(s[0]) && s[1] == ':' && (s[2] == '\\' || s[2] == '/') {
		return true
	}
	host, ok := strings.CutPrefix(s, `\\`)
	if !ok {
		return false
	}
	for i, r := range host {
		if r == '\\' {
			return i > 0
		}
		if !wordRune(r) {
			return false
		}
	}
	return false
}

func asciiLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

// networkURL is whether s[i:] is the "//" after a networkSchemes scheme, a whole word.
func networkURL(s string, i int) bool {
	if !strings.HasPrefix(s[i:], "//") || i == 0 || s[i-1] != ':' {
		return false
	}
	j := i - 1
	for !wordStart(s, j) {
		_, n := utf8.DecodeLastRuneInString(s[:j])
		j -= n
	}
	return slices.Contains(networkSchemes, strings.ToLower(s[j:i-1]))
}

// wordStart is whether s[i] begins a word: nothing, or a character that is not a letter, a
// digit or wordPunct, comes before it.
func wordStart(s string, i int) bool {
	if i == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return !wordRune(r)
}

// tildePath is whether s, the text after a "~", names a home folder: word characters, then "/".
func tildePath(s string) bool {
	for _, r := range s {
		if r == '/' {
			return true
		}
		if !wordRune(r) {
			return false
		}
	}
	return false
}

// wordRune is whether r joins a slash to the word it ends.
func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r < utf8.RuneSelf && strings.ContainsRune(wordPunct, r)
}

// wordByte is wordRune for one byte; a byte of a multi-byte character counts as a letter.
func wordByte(c byte) bool { return c >= utf8.RuneSelf || wordRune(rune(c)) }

// cause is the longest known cause that ends body after a ": ", or "": matched against the
// end only, so a cause's text inside a folder name is never taken for it.
func cause(body string) string {
	best := ""
	for _, c := range causes {
		if len(c) > len(best) && strings.HasSuffix(body, ": "+c) {
			best = c
		}
	}
	return best
}
