package lyrics

import (
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zcag/lirik/now"
	"golang.org/x/text/width"
)

const (
	// A line up to longLine wide takes at most two rows of big letters on a
	// car's screen. Past it a line is cut where its words say so (stops,
	// brackets, a capital a run-together line kept, a pause); only past
	// veryLongLine also before a word like "but" or "when".
	longLine     = 44
	veryLongLine = 55
	leastPart    = 12
	leastClause  = 18
	leastPartMs  = 700
	pauseMs      = 350
	letterMs     = 100
)

// Split is l with its long lines cut where a phrase ends, each part a line
// with its own time: its first word's where words are timed, else by how
// much of the line comes before it. A line no phrase ends in stays whole.
// Parts after a line's first have Cont set; Whole puts them back.
func Split(l *now.Lyrics) *now.Lyrics {
	if l == nil || !l.Synced || !slices.ContainsFunc(l.Lines, func(x now.Line) bool { return wide(x.Text) > longLine }) {
		return l
	}
	c := *l
	c.Lines = make([]now.Line, 0, len(l.Lines)+8)
	pace := paceOf(l.Lines)
	for i, x := range l.Lines {
		c.Lines = append(c.Lines, cut(x, NextAt(l.Lines, i), pace)...)
	}
	return &c
}

// Whole is lines as they were before Split.
func Whole(lines []now.Line) []now.Line {
	var out []now.Line
	for _, x := range lines {
		n := len(out) - 1
		if !x.Cont || n < 0 {
			out = append(out, x)
			continue
		}
		if w := slices.Clone(out[n].Words); w != nil && x.Words != nil {
			w[len(w)-1].Text += " "
			out[n].Words = append(w, x.Words...)
		}
		out[n].Text += " " + x.Text
	}
	return out
}

// sung is a line's tokens with when each starts, one more for the line's
// end, and when each ends where words are timed.
type sung struct {
	toks         []string
	starts, ends []int64
}

func cut(x now.Line, next, pace int64) []now.Line {
	if wide(x.Text) <= longLine {
		return []now.Line{x}
	}
	s, ok := timesOf(x, next, pace)
	if !ok {
		return []now.Line{x}
	}
	at := s.breaks(0, len(s.toks))
	out := make([]now.Line, 0, len(at)+1)
	from := 0
	for _, to := range append(at, len(s.toks)) {
		p := x
		p.Text, p.Cont = strings.Join(s.toks[from:to], " "), from > 0
		if from > 0 {
			p.AtMs = s.starts[from]
		}
		if x.Words != nil {
			p.Words = wordsOf(x.Words, from, to)
		}
		out = append(out, p)
		from = to
	}
	if len(out) == 1 {
		return []now.Line{x}
	}
	return out
}

// paceOf is how long this song's singer takes for a letter: the middle one
// of its lines, from each to the next.
func paceOf(lines []now.Line) int64 {
	var all []int64
	for i, x := range lines {
		if n := wide(x.Text); n >= leastPart && NextAt(lines, i) > x.AtMs {
			all = append(all, (NextAt(lines, i)-x.AtMs)/int64(n+1))
		}
	}
	if len(all) < 5 {
		return letterMs
	}
	slices.Sort(all)
	return all[len(all)/2]
}

// timesOf is when x's tokens are sung. Each timed word must be one token,
// or the line is left alone.
func timesOf(x now.Line, next, pace int64) (sung, bool) {
	s := sung{toks: strings.Fields(x.Text)}
	if x.Words != nil {
		if len(x.Words) != len(s.toks) {
			return s, false
		}
		for i, w := range x.Words {
			if strings.TrimSpace(w.Text) != s.toks[i] {
				return s, false
			}
			s.starts, s.ends = append(s.starts, w.AtMs), append(s.ends, w.EndMs)
		}
		s.starts = append(s.starts, s.ends[len(s.ends)-1])
		return s, true
	}
	all := wide(strings.Join(s.toks, " ")) + 1
	span := int64(all) * pace
	if next > 0 {
		span = min(span, next-x.AtMs)
	}
	done := 0
	for _, t := range s.toks {
		s.starts = append(s.starts, x.AtMs+span*int64(done)/int64(all))
		done += wide(t) + 1
	}
	s.starts = append(s.starts, x.AtMs+span)
	return s, span > 0
}

func wordsOf(ws []now.Word, a, b int) []now.Word {
	out := slices.Clone(ws[a:b])
	out[len(out)-1].Text = strings.TrimSpace(out[len(out)-1].Text)
	return out
}

// breaks are the tokens to cut toks[a:b] before, each time where a clear
// phrase end and even halves go together best.
func (s sung) breaks(a, b int) []int {
	whole := wide(strings.Join(s.toks[a:b], " "))
	if whole <= longLine {
		return nil
	}
	best, least, open, left := 0, math.Inf(1), 0, 0
	if whole > veryLongLine && s.bracketed(a, b) {
		open = -1
	}
	for k := a; k < b; k++ {
		right := whole - left
		if small := min(left-1, right); open <= 0 && small >= leastPart && s.starts[k]-s.starts[a] >= leastPartMs && s.starts[b]-s.starts[k] >= leastPartMs {
			if cost, ok := s.edge(k, whole, small); ok {
				if cost += math.Abs(float64(left-1-right)) / float64(whole); cost < least {
					best, least = k, cost
				}
			}
		}
		open += depth(s.toks[k])
		left += wide(s.toks[k]) + 1
	}
	if best == 0 {
		return nil
	}
	return slices.Concat(s.breaks(a, best), []int{best}, s.breaks(best, b))
}

// bracketed says whether toks[a:b] opens with a bracket that nothing in it
// closes before its end.
func (s sung) bracketed(a, b int) bool {
	open := 0
	for k := a; k < b-1; k++ {
		if open += depth(s.toks[k]); open <= 0 {
			return false
		}
	}
	return true
}

func depth(tok string) int { return strings.Count(tok, "(") - strings.Count(tok, ")") }

// edge says whether a phrase ends before token k, and at what cost: the
// less clear, the higher.
func (s sung) edge(k, whole, small int) (float64, bool) {
	prev, tok := strings.TrimRight(s.toks[k-1], "\"'\u201d\u2019\u00bb"), s.toks[k]
	last, _ := utf8.DecodeLastRuneInString(prev)
	switch {
	case strings.HasPrefix(tok, "("), last == ')', strings.ContainsRune("!?;:\u2026\u3002\uff01\uff1f", last), last == '.' && !short[strings.ToLower(prev)]:
		return 0, true
	case strings.ContainsRune(",-\uff0c\u3001\u2013\u2014", last), capital(tok):
		return 0.1, true
	case s.ends != nil && s.starts[k]-s.ends[k-1] >= pauseMs:
		return 0.3, true
	case whole > veryLongLine && small >= leastClause && s.clause(k):
		return 0.35, true
	}
	return 0, false
}

func (s sung) clause(k int) bool {
	t := plain(s.toks[k])
	return splits[t] || joins[t] && k+1 < len(s.toks) && opens[plain(s.toks[k+1])]
}

// capital tells a capital that began a line before lines were run
// together: on a word no name begins with.
func capital(tok string) bool {
	t, p := letters(tok), plain(tok)
	r, _ := utf8.DecodeRuneInString(t)
	return unicode.IsUpper(r) && t != strings.ToUpper(t) && !strings.HasPrefix(p, "i'") && (splits[p] || joins[p] || opens[p])
}

func letters(t string) string {
	return strings.TrimFunc(t, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func plain(t string) string { return strings.ReplaceAll(strings.ToLower(letters(t)), "\u2019", "'") }

func set(words string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(words) {
		out[w] = true
	}
	return out
}

// splits start a clause by themselves; joins only before one of opens,
// since they also hold a phrase together ("hearts and flowers").
var (
	short  = set("mr. mrs. ms. dr. st. jr. vs.")
	splits = set(`but because cause cos cuz when while until till where before though although
		ama fakat çünkü sanki belki
		mais quand parce puisque lorsque
		aber weil wenn dass denn
		pero porque cuando aunque ma perché quando mas`)
	joins = set("and or ve et ou und oder y o e")
	opens = set(`i i'm i'll i've i'd you you're you'll we we're we'll they they're he he's she she's it it's the my your our their this that there then
		ben sen biz siz o bu
		je j'ai tu il elle on nous vous ils elles le la les mon ma mes
		ich du er sie wir ihr der die das
		yo tú él ella el los las mi io lui`)
)

// wide is how many letters' room s takes; a Chinese, Japanese or Korean
// one takes two.
func wide(s string) int {
	n := 0
	for _, r := range s {
		if k := width.LookupRune(r).Kind(); k == width.EastAsianWide || k == width.EastAsianFullwidth {
			n++
		}
		n++
	}
	return n
}
