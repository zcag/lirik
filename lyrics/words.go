package lyrics

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zcag/lirik/now"
)

const (
	lastWordMs = 600
	leastEndMs = 60
)

// WordsKey names the word times of these lines: they fit only lines with
// the same words at the same times.
func WordsKey(lines []now.Line) string {
	h := sha256.New()
	for _, l := range lines {
		fmt.Fprintf(h, "%d %s\n", l.AtMs, strings.TrimSpace(l.Text))
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// FitWords cuts text into the words given, so that put together they are
// text exactly, spaces and all, and gives each an end: its own, no later
// than the next word's start, else that start. next is when the next line
// is sung, 0 for the last one.
func FitWords(text string, words []now.Word, next int64) ([]now.Word, error) {
	if len(words) == 0 {
		return nil, nil
	}
	out := make([]now.Word, len(words))
	rest := text
	for i, w := range words {
		if w.AtMs < 0 || i > 0 && w.AtMs < words[i-1].AtMs {
			return nil, fmt.Errorf("word %d is before the one before it", i+1)
		}
		if w.EndMs != 0 && w.EndMs < w.AtMs {
			return nil, fmt.Errorf("word %d ends before it starts", i+1)
		}
		n, err := spelled(rest, w.Text)
		if err != nil {
			return nil, fmt.Errorf("word %d, %q, is not what the line says there", i+1, w.Text)
		}
		out[i] = now.Word{AtMs: w.AtMs, EndMs: w.EndMs, Text: rest[:n]}
		rest = rest[n:]
	}
	if strings.TrimSpace(rest) != "" {
		return nil, fmt.Errorf("the words stop before %q", rest)
	}
	for i := range out {
		w := &out[i]
		switch {
		case i+1 < len(out):
			if w.EndMs == 0 || w.EndMs > out[i+1].AtMs {
				w.EndMs = out[i+1].AtMs
			}
		case w.EndMs == 0:
			w.EndMs = w.AtMs + lastWordMs
			if next > w.AtMs {
				w.EndMs = min(w.EndMs, next)
			}
			w.EndMs = max(w.EndMs, w.AtMs+leastEndMs)
		}
	}
	return out, nil
}

// FitAll fits the words that came with l's lines to them, dropping those
// that do not fit and those of lyrics that are not synced. l.Lines are its
// own.
func FitAll(l *now.Lyrics) {
	for i := range l.Lines {
		if x := &l.Lines[i]; x.Words != nil {
			if x.Words, _ = FitWords(x.Text, x.Words, NextAt(l.Lines, i)); !l.Synced {
				x.Words = nil
			}
		}
	}
}

// NextAt is when the line after line i is sung, 0 after the last.
func NextAt(lines []now.Line, i int) int64 {
	if i+1 < len(lines) {
		return lines[i+1].AtMs
	}
	return 0
}

var errSpelling = errors.New("not spelled so")

// spelled is how many bytes of s word takes, with the spaces after it;
// spaces inside either do not count.
func spelled(s, word string) (int, error) {
	n, some := 0, false
	for _, r := range word {
		if unicode.IsSpace(r) {
			continue
		}
		n += spaces(s[n:])
		got, size := utf8.DecodeRuneInString(s[n:])
		if size == 0 || got != r {
			return 0, errSpelling
		}
		n, some = n+size, true
	}
	if !some {
		return 0, errSpelling
	}
	return n + spaces(s[n:]), nil
}

func spaces(s string) int { return len(s) - len(strings.TrimLeftFunc(s, unicode.IsSpace)) }
