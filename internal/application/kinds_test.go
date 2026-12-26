package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/testkit"
)

// The places of the made-up guide's own.
const (
	largeOnes = iota
	lastOnes
)

const (
	dwarf = iota
	windy
	pulsar
	hole
)

// kind is a desk with a kind of a group showing.
func kind(group, at int) desk {
	d := on(Kinds)
	d.Group(group)
	d.Look(at)
	return d
}

// FR-130: the chart holds every star whose type says where it stands and leads to
// each class and each group.
func TestTheChartOfTheKinds(t *testing.T) {
	t.Parallel()
	d := on(Kinds)
	p := d.Kinds()
	same(t, "the page", d.KindsView(), EveryKind)
	same(t, "the dots", len(p.Dots), len(testkit.Suns())-2) // two have no type
	same(t, "the note", p.Note, "Each dot is one of 7 stars: those bright enough to see by eye and those within 80 light years.")
	same(t, "the classes", len(p.Classes), int(stars.Classes))
	same(t, "the hottest", p.Classes[0].Surface, "33,000 K and over")
	same(t, "the next", p.Classes[1].Surface, "10,000 to 33,000 K")
	if !slices.Equal(p.Groups, []string{"Large ones", "Last ones"}) {
		t.Errorf("the groups are %q", p.Groups)
	}
	same(t, "what is read about", d.Article(), "")
	d.Move(1) // there is nothing to turn to
	same(t, "the page after an arrow", d.KindsView(), EveryKind)
}

// FR-131: a class says what its stars are like and how many are; the arrows go
// from one to the next and stop at the ends.
func TestAClass(t *testing.T) {
	t.Parallel()
	d := on(Kinds)
	d.Class(stars.K)
	p := d.ClassShown()
	same(t, "the page", d.KindsView(), OneClass)
	same(t, "the name", p.Name, "K stars")
	same(t, "the article", d.Article(), "K stars (made up)")
	same(t, "the place", p.Place, "6 of 7")
	if want := []Fact{{Name: "Surface", Value: "3,900 to 5,300 K"}, {Name: "Mass", Value: "0.45 to 0.8 Suns"}, {Name: "Width", Value: "0.7 to 0.96 Suns"}, {Name: "Brightness", Value: "0.08 to 0.6 Suns"}}; !slices.Equal(p.Facts, want) {
		t.Errorf("the figures are %v", p.Facts)
	}
	if want := []string{"0.00003%", "0.12%", "0.61%", "3%", "7.6%", "12%", "76%"}; !slices.Equal(p.Shares, want) {
		t.Errorf("the shares are %q", p.Shares)
	}
	d.Move(1)
	p = d.ClassShown()
	same(t, "the last", p.Name, "M stars")
	same(t, "its width", p.Facts[2].Value, "up to 0.7 Suns")
	if !p.Earlier || p.Later {
		t.Error("the arrows of the last are wrong")
	}
	d.Move(1)
	same(t, "after the last", d.ClassShown().Class, stars.M)
	d.Class(stars.O)
	d.Move(-1)
	same(t, "before the first", d.ClassShown().Class, stars.O)
	d.Leave()
	same(t, "the page left for", d.KindsView(), EveryKind)
}

// FR-132 and FR-133: a group leads to its kinds, which the arrows go between; a
// kind goes back to its group and that to the chart.
func TestAGroupAndItsKinds(t *testing.T) {
	t.Parallel()
	d := on(Kinds)
	d.Group(lastOnes)
	g := d.GroupShown()
	same(t, "the group", g.Name, "Last ones")
	same(t, "a photograph", g.Cells[windy], KindCell{Key: "wolf-rayet", Name: "Windy star", Picture: testkit.Kettle})
	d.Look(windy)
	p := d.KindShown()
	same(t, "the page", d.KindsView(), OneKind)
	same(t, "the picture", p.Picture, testkit.Kettle)
	same(t, "its note", p.Note, "A star in its cloud.")
	same(t, "its credit", p.Credit, "Picture: Somebody, CC BY 4.0.")
	same(t, "the place", p.Place, "2 of 4")
	d.Move(1)
	same(t, "the next", d.KindShown().Name, "Pulsar")
	same(t, "what a drawing says", d.KindShown().Note, "A drawing, not to scale.")
	d.Move(-1)
	d.Move(-1)
	d.Move(-1)
	same(t, "the first", d.KindShown().Name, "White dwarf")
	d.Leave()
	same(t, "the page left for", d.KindsView(), OneGroup)
	d.Leave()
	same(t, "the page left for then", d.KindsView(), EveryKind)
}

// A photograph that is not among the nebulae has no credit to give.
func TestAPhotographNobodyMade(t *testing.T) {
	t.Parallel()
	d := kind(lastOnes, windy)
	d.Guide.Groups[lastOnes].Kinds[windy].Picture = "nothing"
	same(t, "the credit", d.KindShown().Credit, "")
}

// FR-133 and FR-134: a kind the chart shows is lit up on it by its own stars, of
// which the brightest is named; no white dwarf is bright, so it is the nearest.
func TestAKindLitUp(t *testing.T) {
	t.Parallel()
	p := kind(largeOnes, 0).KindShown()
	same(t, "the family", p.Lit, stars.RedGiants)
	if want := []Fact{{Name: "Brightest seen", Value: testkit.Ember}, {Name: "Distance", Value: "36 light years"}, {Name: "Listed here", Value: "2"}}; !slices.Equal(p.Facts, want) || len(p.Dots) == 0 {
		t.Errorf("the giants' figures are %v", p.Facts)
	}
	p = kind(lastOnes, dwarf).KindShown()
	if want := []Fact{{Name: "Nearest", Value: testkit.Frost}, {Name: "Distance", Value: "9 light years"}, {Name: "Listed to 80 light years", Value: "2"}}; !slices.Equal(p.Facts, want) {
		t.Errorf("the white dwarfs' figures are %v", p.Facts)
	}
	if p := kind(largeOnes, 1).KindShown(); p.Facts != nil {
		t.Errorf("a kind with no star listed has the figures %v", p.Facts)
	}
}

// FR-136: a black hole is told as a whole or by the part chosen; choosing that
// again goes back to the whole.
func TestTheBlackHole(t *testing.T) {
	t.Parallel()
	d := kind(lastOnes, hole)
	p := d.KindShown()
	same(t, "the article", d.Article(), "Black hole (made up)")
	same(t, "the scale", p.Note, "Distances to scale for a black hole that does not spin.")
	if want := []Choice{{Name: "Horizon"}, {Name: "Disc"}}; !slices.Equal(p.Parts, want) {
		t.Errorf("the parts are %v", p.Parts)
	}
	d.Part(1)
	p = d.KindShown()
	same(t, "the part's article", d.Article(), "Disc (made up)")
	if !p.Parts[1].On || p.Parts[0].On || !strings.Contains(p.Words, "about Disc") {
		t.Errorf("the part chosen is told as %v", p)
	}
	d.Part(1)
	same(t, "the article of the whole again", d.Article(), "Black hole (made up)")
}

// FR-137: a stage of a star's life is chosen and leads to where it is told
// further.
func TestTheStoryOfAStar(t *testing.T) {
	t.Parallel()
	for i, c := range []struct {
		leads string
		to    Subject
		shows func(desk) string
		want  string
	}{
		{"See this nebula", Nebulae, func(d desk) string { n, _ := d.Photograph(); return n.Name }, testkit.Kettle},
		{"", Kinds, func(d desk) string { return d.StoryShown().Name }, "Protostar"},
		{"See it as a kind of star", Kinds, func(d desk) string { return d.ClassShown().Name }, "G stars"},
		{"See it as a kind of star", Kinds, func(d desk) string { return d.KindShown().Name }, "Red giant"},
	} {
		d := on(Kinds)
		d.Story()
		same(t, "the page", d.KindsView(), Story)
		d.Stage(i)
		p := d.StoryShown()
		same(t, "where it leads", p.Leads, c.leads)
		if on := slices.IndexFunc(p.Stages, func(s KindCell) bool { return s.On }); on != i || !strings.HasPrefix(d.Article(), p.Name+" stage") {
			t.Errorf("stage %d is chosen for %d and reads about %s", on, i, d.Article())
		}
		d.Follow()
		same(t, "the subject followed to", d.Subject(), c.to)
		same(t, "what it shows", c.shows(d), c.want)
	}
}

// FR-138: each page credits what is on it.
func TestTheKindsAreCredited(t *testing.T) {
	t.Parallel()
	on := on(Kinds)
	for what, c := range map[string]struct {
		to   func()
		says string
	}{
		"the chart":     {on.Leave, "Stars: HYG 4.4, CC BY-SA 4.0. Words and ranges: Wikipedia, CC BY-SA 4.0."},
		"a class":       {func() { on.Class(stars.G) }, "Words and ranges: Wikipedia, CC BY-SA 4.0."},
		"a group":       {func() { on.Group(lastOnes) }, "Pictures: credited on their own pages. Drawings: not to scale."},
		"a life":        {on.Story, "Pictures: credited on their own pages. Words: Wikipedia, CC BY-SA 4.0."},
		"a photograph":  {func() { on.Group(lastOnes); on.Look(windy) }, "Picture: from Wikimedia Commons. Words: Wikipedia, CC BY-SA 4.0."},
		"a drawing":     {func() { on.Group(lastOnes); on.Look(pulsar) }, "Words: Wikipedia, CC BY-SA 4.0."},
		"a kind lit up": {func() { on.Group(largeOnes); on.Look(0) }, "Stars: HYG 4.4, CC BY-SA 4.0. Words and ranges: Wikipedia, CC BY-SA 4.0."},
	} {
		on.Leave()
		on.Leave()
		c.to()
		same(t, what, on.Credit(), c.says)
	}
}

// FR-006: each page of the kinds can be kept and is shown again by its bookmark;
// one kept of what the guide no longer has shows the chart.
func TestTheKindsAreKept(t *testing.T) {
	t.Parallel()
	d := on(Kinds)
	d.Keep()
	d.Class(stars.G)
	d.Keep()
	d.Group(lastOnes)
	d.Keep()
	d.Look(windy)
	d.Keep()
	d.Story()
	d.Stage(2)
	d.Keep()
	again := opened(d.kept.State)
	rows, _ := again.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	if want := []string{"Story of a star: Main sequence", "Windy star", "Last ones", "G stars", "Every kind of star"}; !slices.Equal(names, want) {
		t.Errorf("the bookmarks are %q", names)
	}
	again.Return(1)
	same(t, "the kind", again.KindShown().Name, "Windy star")
	var bad []Page
	for _, k := range []KindsAt{
		{View: -1}, {View: 99}, {Class: -1}, {Class: 99}, {View: OneGroup, Group: "None"}, {View: OneKind, Kind: "none"},
		{Part: -1}, {Part: 99}, {Stage: -1}, {Stage: 99},
	} {
		bad = append(bad, Page{Subject: Kinds, Kinds: k})
	}
	wrong := opened(State{Bookmarks: bad})
	for i := range bad {
		wrong.Return(i)
		same(t, "the page of what is not there", wrong.KindsView(), EveryKind)
	}
	// A kind goes back to the group it is in, whatever the bookmark says.
	moved := opened(State{Bookmarks: []Page{{Subject: Kinds, Kinds: KindsAt{View: OneKind, Kind: "pulsar", Group: "None"}}}})
	moved.Return(0)
	moved.Leave()
	same(t, "the group", moved.GroupShown().Name, "Last ones")
}
