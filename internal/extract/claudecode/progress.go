package claudecode

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0xbew/livy/internal/extract"
)

// Progress is how far the extractor has read each transcript, from its state file.
type Progress struct {
	files, held map[string]any
}

// LoadProgress reads the extractor's state in dataDir; with none, nothing has been read.
func LoadProgress(dataDir string) Progress {
	s := loadState(filepath.Join(dataDir, stateName), func(string) {})
	return Progress{files: extract.SubMap(s, "files"), held: extract.SubMap(s, "held")}
}

// Through is the byte offset the extractor has read the transcript at path (under root) up to,
// for the generation it holds now; false when it has never read this generation.
func (p Progress) Through(root, path string) (int64, bool) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return 0, false
	}
	fp, err := firstLineHash(path)
	if err != nil || fp == "" {
		return 0, false
	}
	gen, _ := p.files[pathKey(filepath.ToSlash(rel))].(map[string]any)
	return extract.Offset(gen[fp])
}

// Held is the transcripts the extractor holds before a record it does not read, as its state
// records them. Of its Files, Types counts those held at each unknown record type, by name;
// Shapes those at a known type in a shape this reader does not recognise, or an unnamed type;
// Unread those that could not be read; and Released those with no such record near the hold:
// an older Livy held them, and this one reads past it on its next pass. Unlisted counts the
// transcript directories that could not be listed, so holds inside them are not known.
type Held struct {
	Files, Shapes, Unread, Released, Unlisted int
	Types                                     map[string]int
}

// heldLookahead bounds how many records past a held offset are read for the one that holds the
// file: the offset rewinds only to the start of the last message before that record, so a
// record this reader would hold at is within a few records of it.
const heldLookahead = 1000

// Held is the live transcripts under roots that the extractor's state holds, and why. It reads
// only the held files, from their held offset. A file deleted or rewritten since it was held is
// not counted: the state keeps its old entry.
func (p Progress) Held(roots []string) Held {
	h := Held{Types: map[string]int{}}
	if len(p.held) == 0 {
		return h
	}
	for _, root := range roots {
		var unreadable int
		if _, err := os.Stat(root); err != nil && !errors.Is(err, fs.ErrNotExist) {
			unreadable++
		}
		for _, tf := range transcriptFiles(root, &unreadable) {
			gens, _ := p.held[pathKey(tf.relative)].(map[string]any)
			if len(gens) == 0 {
				continue
			}
			fp, err := firstLineHash(tf.path)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				h.Files++
				h.Unread++
				continue
			}
			if at, ok := extract.Offset(gens[fp]); ok && fp != "" {
				h.add(tf.path, at)
			}
		}
		h.Unlisted += unreadable
	}
	return h
}

// add counts one held file by the first record at or after offset that this reader would hold
// before.
func (h *Held) add(path string, offset int64) {
	h.Files++
	kind, held, err := driftFrom(path, offset)
	switch {
	case err != nil:
		h.Unread++
	case !held:
		h.Released++
	case !knownTypes[kind] && extract.IsName(kind):
		h.Types[kind]++
	default:
		h.Shapes++
	}
}

// driftFrom is the type of the first record within heldLookahead records from offset in path
// that this reader does not recognise ("" when it has none), and whether there is one before the
// lookahead or the file ends (a last line still being written is not read).
func driftFrom(path string, offset int64) (string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, fmt.Errorf("open: %w", err)
	}
	defer func() { _ = f.Close() }() // read-only: a close error loses nothing
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return "", false, fmt.Errorf("seek: %w", err)
	}
	r := bufio.NewReader(f)
	for range heldLookahead {
		line, err := r.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return "", false, nil
		}
		if err != nil {
			return "", false, fmt.Errorf("read: %w", err)
		}
		v, derr := extract.Decode(line)
		rec, ok := v.(map[string]any)
		if derr != nil || !ok {
			continue
		}
		kind, _ := rec["type"].(string)
		if recordDrift(rec, kind, true, true) != "" {
			return kind, true, nil
		}
	}
	return "", false, nil
}
