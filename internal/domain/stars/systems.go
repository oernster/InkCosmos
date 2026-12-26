package stars

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Full is a star's name with the familiar one in brackets where it has one:
// Rigil Kentaurus (Alpha Centauri A).
func (s Star) Full() string { return bracketed(s.Name, s.Familiar) }

func bracketed(name, familiar string) string {
	if familiar == "" {
		return name
	}
	return name + " (" + familiar + ")"
}

// System is what a star shares with those it goes round with: the name of its
// main star, else its own.
func (s Star) System() string { return cmp.Or(s.Main, s.Name) }

// Lit reports whether the light the eye sees of a star is listed: that of the
// coolest is told in heat alone.
func (s Star) Lit() bool { return s.Light > 0 }

// lettered is a name that ends with its letter among its companions: a space or a
// number is before it.
var lettered = regexp.MustCompile(`^(.*?(?:\d|( )))([A-D][ab]?)$`)

// parted is a name without its letter, the letter and what is between them. A
// main star may go without one.
func parted(name string) (stem, between, letter string) {
	m := lettered.FindStringSubmatch(name)
	if m == nil {
		return name, " ", ""
	}
	return strings.TrimSuffix(m[1], " "), m[2], m[3]
}

// Lines are the names of stars that stand together, a line for each name they
// share: Gliese 473A, B (Wolf 424). Short lines go by the familiar name alone
// where stars share that: Alpha Centauri A, B.
func Lines(of []Star, short bool) (out []string) {
	type line struct {
		first         Star
		stem, between string
		letters       []string
		familiar      bool
	}
	shared := map[string]int{}
	for _, s := range of {
		stem, _, _ := parted(s.Familiar)
		shared[stem]++
	}
	var lines []*line
	at := map[string]*line{}
	for _, s := range of {
		name := s.Name
		known, _, _ := parted(s.Familiar)
		familiar := short && known != "" && shared[known] > 1
		if familiar {
			name = s.Familiar
		}
		stem, between, letter := parted(name)
		key := bracketed(stem, known)
		l := at[key]
		if l == nil {
			l = &line{first: s, stem: stem, between: between, familiar: familiar}
			at[key], lines = l, append(lines, l)
		}
		if letter != "" {
			l.between = between
		}
		l.letters = append(l.letters, cmp.Or(letter, "A"))
	}
	for _, l := range lines {
		if len(l.letters) == 1 {
			out = append(out, l.first.Full())
			continue
		}
		slices.Sort(l.letters)
		stem, _, _ := parted(l.first.Familiar)
		if l.familiar {
			stem = ""
		}
		out = append(out, bracketed(l.stem+l.between+strings.Join(l.letters, ", "), stem))
	}
	return out
}
