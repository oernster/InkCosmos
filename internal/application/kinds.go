package application

import (
	"fmt"

	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/stars"
)

// KindsView is which page of the kinds of star shows.
type KindsView int

const (
	EveryKind KindsView = iota // the chart with all there is to choose
	OneClass                   // of the main sequence
	OneGroup                   // the kinds told together
	OneKind
	Story // of a star's life
	kindsViews
)

// KindsAt is where the kinds of star stand. Group and Kind are the names of the
// guide's own; Part is 0 for a black hole as a whole, else one more than the part
// chosen; Stage is that of a star's life.
type KindsAt struct {
	View        KindsView
	Class       stars.Class
	Group, Kind string
	Part, Stage int
}

// KindsPage is the chart of every star with a type and what leads on from it: the
// classes and the groups (FR-130).
type KindsPage struct {
	Dots    []stars.Dot
	Classes []ClassRow
	Groups  []string
	Note    string
}

// ClassRow is a class with the heat of its surface.
type ClassRow struct {
	Class   stars.Class
	Surface string
}

// ClassPage is one class of the main sequence (FR-131). Shares are every class's
// part of all such stars.
type ClassPage struct {
	Class       stars.Class
	Name, Words string
	Facts       []Fact
	Shares      []string
	Turning
}

// Turning is which page of several shows and whether there is one either side.
type Turning struct {
	Place          string
	Earlier, Later bool
}

func turning(at, of int) Turning {
	return Turning{fmt.Sprintf("%d of %d", at+1, of), at > 0, at < of-1}
}

// GroupPage is a group's kinds (FR-132), each shown by a photograph where
// Picture names one.
type GroupPage struct {
	Name  string
	Cells []KindCell
}

// KindCell is a kind, else a stage, among others.
type KindCell struct {
	Key, Name, Picture string
	On                 bool
}

// KindPage is one kind (FR-133 to FR-135): lit up among the Dots, else shown by
// the photograph Picture names with its Credit, else drawn. Parts are a black
// hole's.
type KindPage struct {
	Key, Name, Words string
	Facts            []Fact
	Lit              stars.Family
	Dots             []stars.Dot
	Picture, Credit  string
	Note             string
	Parts            []Choice
	Turning
}

// StoryPage is a star's life (FR-137): Leads says where the stage chosen is told
// further, empty for nowhere.
type StoryPage struct {
	Stages             []KindCell
	Name, Words, Leads string
}

const (
	// StoryName is what the page of a star's life is called.
	StoryName = "Story of a star"
	everyKind = "Every kind of star"
	seeKind   = "See it as a kind of star"
	seeNebula = "See this nebula"

	notToScale = "A drawing, not to scale."
	oneScale   = "Distances to scale for a black hole that does not spin."
	// WhatIsKnown stands under the drawing of a black hole (FR-136).
	WhatIsKnown = "From outside, only its mass, spin and electric charge can be known."
	// AtTheMiddle says how large the classes are drawn (FR-131).
	AtTheMiddle = "Each is drawn at the middle of its range, O at its least."
	// AsWide stands beside the Earth and a white dwarf (FR-134).
	Dwarf  = "A white dwarf"
	World  = "Earth"
	AsWide = "About as wide as the Earth. Sol is 109 times wider: too wide for this page."
	// Unscaled stands on a star's life.
	Unscaled = "Not to scale."
)

// StoryRows are what stands over each row of a star's life.
var StoryRows = []string{"Every star begins", "Then a star of up to about 8 times Sol's mass", "Or a heavier one"}

// usableKinds is k without what the guide does not have.
func (d *Desk) usableKinds(k KindsAt) KindsAt {
	g := d.Guide
	switch {
	case k.View < EveryKind || k.View >= kindsViews,
		k.Class < 0 || k.Class >= stars.Classes,
		k.View == OneGroup && g.Group(k.Group) < 0,
		k.Part < 0 || k.Part > len(g.Hole),
		k.Stage < 0 || k.Stage >= len(g.Story):
		return KindsAt{}
	case k.View == OneKind:
		group, _, ok := g.Find(k.Kind)
		if !ok {
			return KindsAt{}
		}
		k.Group = g.Groups[group].Name
	}
	return k
}

// KindsView is the page showing.
func (d *Desk) KindsView() KindsView { return d.page.Kinds.View }

// Class, Group and Story open a class, a group by its place and a star's life.
func (d *Desk) Class(c stars.Class) { d.page.Kinds = KindsAt{View: OneClass, Class: c} }

func (d *Desk) Group(i int) {
	d.page.Kinds = KindsAt{View: OneGroup, Group: d.Guide.Groups[i].Name}
}

func (d *Desk) Story() { d.page.Kinds = KindsAt{View: Story} }

// lookKind opens a kind of the group showing.
func (d *Desk) lookKind(i int) {
	g := d.Guide.Groups[d.Guide.Group(d.page.Kinds.Group)]
	d.page.Kinds = KindsAt{View: OneKind, Group: g.Name, Kind: g.Kinds[i].Key}
}

// leaveKind goes back from a kind to its group and from anything else to the
// chart.
func (d *Desk) leaveKind() {
	k := &d.page.Kinds
	if k.View == OneKind {
		*k = KindsAt{View: OneGroup, Group: k.Group}
	} else {
		*k = KindsAt{}
	}
}

func (d *Desk) moveKinds(n int) {
	k := &d.page.Kinds
	switch k.View {
	case OneClass:
		if to := k.Class + stars.Class(n); to >= 0 && to < stars.Classes {
			k.Class = to
		}
	case OneKind:
		group, at, _ := d.Guide.Find(k.Kind)
		if to := at + n; to >= 0 && to < len(d.Guide.Groups[group].Kinds) {
			d.lookKind(to)
		}
	}
}

// Part tells of a part of the black hole, else of the whole again when it is the
// one told of (FR-136).
func (d *Desk) Part(i int) {
	k := &d.page.Kinds
	if k.Part == i+1 {
		k.Part = 0
	} else {
		k.Part = i + 1
	}
}

// Stage chooses one of a star's life.
func (d *Desk) Stage(i int) { d.page.Kinds.Stage = i }

// Follow goes to where the stage chosen is told further: a class, a kind or the
// nebula of its photograph.
func (d *Desk) Follow() {
	s := d.Guide.Story[d.page.Kinds.Stage]
	if c := stars.Place(d.Guide.Main, s.See); c >= 0 {
		d.Class(stars.Class(c))
	} else if group, _, ok := d.Guide.Find(s.See); ok {
		d.page.Kinds = KindsAt{View: OneKind, Group: d.Guide.Groups[group].Name, Kind: s.See}
	} else if i := d.Sources.Nebulae.Keyed(s.Picture); i >= 0 {
		d.Show(Nebulae)
		d.lookPhotograph(i)
	}
}

// kindsPassage is what is said on the page showing.
func (d *Desk) kindsPassage() passage.Passage {
	k, g := d.page.Kinds, d.Guide
	switch k.View {
	case OneClass:
		return g.Main[k.Class].Passage
	case OneKind:
		group, at, _ := g.Find(k.Kind)
		if of := g.Groups[group].Kinds[at]; of.Key != stars.BlackHole || k.Part == 0 {
			return of.Passage
		}
		return g.Hole[k.Part-1].Passage
	case Story:
		return g.Story[k.Stage].Passage
	}
	return passage.Passage{}
}
