package editor

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Finding in files walks a directory and reports the lines that match, so a project
// can be searched without opening its files one at a time. The matching itself is
// the find bar's matcher, so the query language is the same in both places.

const (
	// searchMaxFileBytes is the largest file a search reads. Beyond it the cost of a
	// stray binary or a database dump is not worth the one match it might hold.
	searchMaxFileBytes = 8 << 20
	// searchMaxHits bounds the list: a common word in a big tree can match a file's
	// worth of lines, and nobody scrolls through that.
	searchMaxHits = 2000
	// searchLineMax caps how much of a matching line is carried back for the list.
	searchLineMax = 200
	// searchSniff is how much of a file is looked at to tell text from binary.
	searchSniff = 8000
)

var (
	// errSearchCancelled stops a walk whose results are no longer wanted.
	errSearchCancelled = errors.New("search cancelled")
	// errSearchFull stops a walk that has all the hits it will show.
	errSearchFull = errors.New("search full")
)

// searchHit is one matching line.
type searchHit struct {
	path string
	line int    // 1-based line number
	col  int    // 1-based byte column of the match
	text string // the line, trimmed, cut to searchLineMax
}

// searchOpts is one find-in-files request.
type searchOpts struct {
	root      string
	query     string
	regex     bool
	matchCase bool
}

// searchDir walks root and reports each matching line in file order, returning how
// many files were read and how many lines matched. Hidden entries are skipped - the
// same rule the file tree uses - as are files too big to be text and files that look
// binary. cancelled, when not nil, is asked between files and between hits, so a
// search can be abandoned without waiting for it.
func searchDir(o searchOpts, emit func(searchHit), progress func(files, hits int), cancelled func() bool) (files, hits int, err error) {
	m, err := newLineMatcher(o.query, o.regex, o.matchCase)
	if err != nil {
		return 0, 0, err
	}
	if strings.TrimSpace(o.query) == "" {
		return 0, 0, nil
	}
	stop := func() bool { return cancelled != nil && cancelled() }

	err = filepath.WalkDir(o.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // an unreadable entry is skipped, not a failed search
		}
		if stop() {
			return errSearchCancelled
		}
		if path != o.root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > searchMaxFileBytes {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || looksBinary(data) {
			return nil
		}
		files++
		text := string(data)

		line, lineStart := 1, 0
		from := 0
		for {
			if stop() {
				return errSearchCancelled
			}
			start, length, ok := m.next(text, from)
			if !ok {
				break
			}
			// Count the lines between the last match and this one, so the whole file
			// is walked once no matter how many matches it holds.
			for i := lineStart; i < start; i++ {
				if text[i] == '\n' {
					line++
					lineStart = i + 1
				}
			}
			hits++
			emit(searchHit{
				path: path,
				line: line,
				col:  start - lineStart + 1,
				text: hitLine(text, lineStart),
			})
			if hits >= searchMaxHits {
				return errSearchFull
			}
			from = start + length
			if length == 0 {
				from++ // a pattern that can match nothing must still move on
			}
		}
		if progress != nil {
			progress(files, hits)
		}
		return nil
	})
	if errors.Is(err, errSearchFull) {
		err = nil
	}
	if err != nil {
		return files, hits, err
	}
	return files, hits, nil
}

// hitLine is the line starting at lineStart, trimmed and cut for the list. Fyne
// needs valid UTF-8, and a cut must not split a rune.
func hitLine(text string, lineStart int) string {
	end := len(text)
	if i := strings.IndexByte(text[lineStart:], '\n'); i >= 0 {
		end = lineStart + i
	}
	s := strings.TrimSpace(text[lineStart:end])
	if len(s) > searchLineMax {
		cut := searchLineMax
		for cut > 0 && !utf8Start(s[cut]) {
			cut--
		}
		s = s[:cut] + "…"
	}
	return strings.ToValidUTF8(s, "")
}

// utf8Start reports whether b begins a UTF-8 sequence, which is where a string may
// be cut.
func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// looksBinary reports whether a file is text: a NUL byte in its first few kilobytes
// means it is not something to show in a list of lines.
func looksBinary(data []byte) bool {
	if len(data) > searchSniff {
		data = data[:searchSniff]
	}
	return bytes.IndexByte(data, 0) >= 0
}
