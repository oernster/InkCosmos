package application_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/exoplanets"
	"inkcosmos/testkit"
)

// FR-060 and FR-063: a year's count, its planets with the nearest first and the
// chart's scale.
func TestAYearOfExoplanets(t *testing.T) {
	t.Parallel()
	d := on(Exoplanets)
	d.Year(2001)
	p := d.Exoplanets()
	if p.Title != "2 found in 2001" || p.Heading.Small != "2 known by then" || p.Heading.Earlier || !p.Heading.Later || p.Rows[0].Name != testkit.Near {
		t.Errorf("2001 is %q, %q", p.Title, p.Heading.Small)
	}
	same(t, "how far", p.Rows[0].Under, "13.05 light years away")
	if b := p.Bars; b.First != 2001 || len(b.Counts) != 5 || b.Top != 2 || b.Each != 1 {
		t.Errorf("the bars are %+v", b)
	}
	d.Move(-1)
	same(t, "before the first", d.Exoplanets().Heading.Big, "2001")
	d.From(7)
	same(t, "past the end", d.Exoplanets().From, 1)
	d.Move(1)
	d.Move(1)
	p = d.Exoplanets()
	same(t, "an empty year", p.None, "No planet found in 2003 is listed.")
	d.Move(1)
	same(t, "a disputed one", d.Exoplanets().Rows[1].Under, "disputed, 6,523 light years away")
	d.Move(1)
	same(t, "one with no distance", d.Exoplanets().Rows[1].Under, "distance not known")
}

// FR-062: those drawn and those left out are all that are known; the Earth and
// Jupiter are on the chart.
func TestWidthAndOrbit(t *testing.T) {
	t.Parallel()
	d := on(Exoplanets)
	d.BySize(true)
	p := d.Exoplanets()
	same(t, "said", p.Dots.Said, "5 drawn; 3 left out, their width or year not known.")
	if !p.BySize || len(p.Dots.Dots) != 5 || p.Dots.Marks[0].Name != "Earth" || p.Dots.Marks[1].Name != "Jupiter" {
		t.Errorf("the chart is %+v", p.Dots)
	}
	for _, dot := range p.Dots.Dots {
		if dot.X < 0 || dot.X > 1 || dot.Y < 0 || dot.Y > 1 {
			t.Errorf("a planet is off the chart at %v, %v", dot.X, dot.Y)
		}
	}
	s := p.Dots.Scale
	if s.Along[0] != (Tick{"0.1", 0}) || s.Along[len(s.Along)-1] != (Tick{"10,000", 1}) || len(s.Up) != 3 {
		t.Errorf("the ticks are %v, %v", s.Along, s.Up)
	}
}

// FR-067 and FR-068: the filter's answers are named, reach the charts and the
// lists and are kept when nothing passes.
func TestTheFilter(t *testing.T) {
	t.Parallel()
	d := on(Exoplanets)
	d.Year(2001)
	f := Answer(d.Filter(), 1, exoplanets.MiddleWidth)
	f = Answer(f, 2, exoplanets.Near)
	f = Answer(f, 0, 1+int(exoplanets.RadialVelocity))
	same(t, "one", d.Choices(f).Apply, "Apply filter: shows 1 planet")
	same(t, "nothing yet", d.Exoplanets().Chosen, "")
	same(t, "all", d.Choices(d.Filter()).Apply, fmt.Sprintf("Apply filter: shows %d planets", len(d.Catalogue.Planets)))
	none := d.Choices(Answer(f, 0, 1+int(exoplanets.Imaging)))
	same(t, "none", none.Apply+none.None, NoneLikeThat)
	d.Look(0)
	d.Only(f)
	if _, ok := d.Looking(); ok {
		t.Error("a planet still covers what was chosen")
	}
	p := d.Exoplanets()
	same(t, "named", p.Chosen, "Only those found by radial velocity, 1.5 to 4 Earths wide, within 50 light years")
	total := 0
	for _, n := range p.Bars.Counts {
		total += n.Total()
	}
	if total != 1 || len(p.Rows) != 1 || p.Rows[0].Name != "Ash c" {
		t.Errorf("%d pass: %v", total, p.Rows)
	}
	for _, g := range d.Choices(d.Filter()).Groups {
		if g.On == 0 || g.On >= len(g.Labels) || g.Title == "" {
			t.Errorf("%s has %d chosen", g.Title, g.On)
		}
	}
	d.Move(1)
	same(t, "nothing passes", d.Exoplanets().None, "No planet found in 2002 is listed among those chosen.")
	if len(d.Choices(d.Filter()).Groups[0].Labels) != 1+int(exoplanets.Ways) || d.Exoplanets().Chosen == "" {
		t.Error("the choices are gone")
	}
}

// FR-066 and FR-068: letters find planets by their own names and their stars'.
func TestFind(t *testing.T) {
	t.Parallel()
	d := on(Exoplanets)
	found := d.Find("ash")
	rows, none := found.Rows, found.None
	if len(rows) != 3 || none != "" || rows[0].Name != testkit.Near || rows[0].Under != "of Ash, 2001" {
		t.Errorf("ash finds %v", rows)
	}
	if rows := d.Find("cedar").Rows; rows[1].Under != "disputed, of Cedar, 2004" {
		t.Errorf("a disputed planet is %q", rows[1].Under)
	}
	if s := d.Find("zz"); len(s.Rows) != 0 || s.None != "No planet or star has a word starting with zz." {
		t.Errorf("zz finds %+v", s)
	}
	if s := d.Find(""); len(s.Rows) != 0 || s.None != "" {
		t.Error("nothing typed finds something")
	}
	same(t, "a letter", Entered("as", "h", false), "ash")
}

// card is the card of the planet of a name.
func card(t *testing.T, d desk, name string) Card {
	t.Helper()
	i, ok := d.Catalogue.Named(name)
	if !ok {
		t.Fatalf("no %s", name)
	}
	d.Look(i)
	c, ok := d.Looking()
	if !ok {
		t.Fatalf("%s has no card", name)
	}
	return c
}

// FR-005, FR-064 and FR-065: a planet's figures with their ranges and what they
// rest on, its star's other planets and the words for what is not known.
func TestAPlanetsCard(t *testing.T) {
	t.Parallel()
	d := on(Exoplanets)
	c := card(t, d, testkit.Near)
	same(t, "the figures", values(c.Facts), "Star: Ash; Width: 1.2 × Earth; Mass: 1.5 × Earth; Its year: 12 hours; Distance: 13.05 light years; Found in: 2001")
	var under []string
	for _, f := range c.Facts {
		under = append(under, f.Under)
	}
	same(t, "beneath them", strings.Join(under, "|"),
		"|between 1 × Earth and 1.3 × Earth|at least; it may be more|between 11.8 hours and 12.2 hours||by transit")
	if len(c.Orbits) != 2 || !c.Orbits[0].Chosen || c.Orbits[0].Name != "b" || math.Abs(c.Orbits[0].Size-0.2) > 1e-9 || c.Orbits[1].Size != 1 {
		t.Errorf("the orbits are %+v", c.Orbits)
	}
	if !strings.HasSuffix(c.Note, "Orbits of a size not known: 1.") || c.Disputed != "" || c.Year != 2001 {
		t.Errorf("the note is %q", c.Note)
	}
	if got := card(t, d, "Ash c").Facts[2].Under; got != "between 7 × Earth and 9 × Earth; at least; it may be more" {
		t.Errorf("a range and its basis: %q", got)
	}
	c = card(t, d, testkit.Limited)
	same(t, "limits", c.Facts[1].Value+", "+c.Facts[2].Value+", "+c.Facts[3].Value, "under 13 × Earth, over 900 × Earth, 328.5 years")
	if got := card(t, d, testkit.Long).Facts[3]; got.Value != "6.845 years" || got.Under != "known more closely than this" {
		t.Errorf("a narrow range is told as %+v", got)
	}
	c = card(t, d, testkit.Bare)
	same(t, "nothing known", values(c.Facts[1:5]), "Width: not known; Mass: not known; Its year: not known; Distance: not known")
	same(t, "no orbit", c.Note, "The size of its orbit is not known.")
	if card(t, d, testkit.Disputed).Disputed == "" {
		t.Error("a disputed planet does not say so")
	}
	same(t, "its year", d.Exoplanets().Heading.Big, "2004")
	d.Leave()
	if _, ok := d.Looking(); ok {
		t.Error("the card is still open")
	}
}
