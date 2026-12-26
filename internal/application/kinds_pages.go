package application

import (
	"fmt"
	"strconv"

	"inkcosmos/internal/domain/stars"
)

// Kinds is the chart of all of them.
func (d *Desk) Kinds() KindsPage {
	p := KindsPage{Dots: d.Stars.Dots, Note: fmt.Sprintf(
		"Each dot is one of %s stars: those bright enough to see by eye and those within %d light years.", Count(len(d.Stars.Dots)), stars.Near)}
	for _, c := range stars.AllClasses() {
		p.Classes = append(p.Classes, ClassRow{c, ranged(c.Figures().Surface, " K")})
	}
	for _, g := range d.Guide.Groups {
		p.Groups = append(p.Groups, g.Name)
	}
	return p
}

// ranged writes a range with what it is counted in.
func ranged(r stars.Range, unit string) string {
	switch {
	case r.Most == 0:
		return figure(r.Least, most) + unit + " and over"
	case r.Least == 0:
		return "up to " + figure(r.Most, most) + unit
	}
	return figure(r.Least, most) + " to " + figure(r.Most, most) + unit
}

// ClassShown is the page of the class chosen.
func (d *Desk) ClassShown() ClassPage {
	const suns = " Suns"
	c := d.page.Kinds.Class
	f, k := c.Figures(), d.Guide.Main[c]
	p := ClassPage{Class: c, Name: k.Name, Words: k.Text(), Turning: turning(int(c), int(stars.Classes)), Facts: []Fact{
		{Name: "Surface", Value: ranged(f.Surface, " K")}, {Name: "Mass", Value: ranged(f.Mass, suns)},
		{Name: "Width", Value: ranged(f.Width, suns)}, {Name: "Brightness", Value: ranged(f.Light, suns)},
	}}
	for _, c := range stars.AllClasses() {
		p.Shares = append(p.Shares, strconv.FormatFloat(c.Figures().Share, 'f', -1, 64)+"%")
	}
	return p
}

// GroupShown is the page of the group chosen.
func (d *Desk) GroupShown() GroupPage {
	g := d.Guide.Groups[d.Guide.Group(d.page.Kinds.Group)]
	p := GroupPage{Name: g.Name}
	for _, k := range g.Kinds {
		p.Cells = append(p.Cells, KindCell{Key: k.Key, Name: k.Name, Picture: k.Picture})
	}
	return p
}

// KindShown is the page of the kind chosen.
func (d *Desk) KindShown() KindPage {
	at := d.page.Kinds
	group, i, _ := d.Guide.Find(at.Kind)
	of := d.Guide.Groups[group].Kinds
	k := of[i]
	p := KindPage{Key: k.Key, Name: k.Name, Words: d.kindsPassage().Text(), Note: notToScale, Turning: turning(i, len(of))}
	switch {
	case k.Lit != stars.Nobody:
		p.Lit, p.Dots, p.Facts, p.Note = k.Lit, d.Stars.Dots, d.litFacts(k.Lit), ""
	case k.Picture != "":
		p.Picture, p.Note, p.Credit = k.Picture, k.Caption, d.pictureCredit(k.Picture)
	case k.Key == stars.BlackHole:
		p.Note = oneScale
		for i, part := range d.Guide.Hole {
			p.Parts = append(p.Parts, Choice{part.Name, i+1 == at.Part})
		}
	}
	return p
}

// pictureCredit credits a nebula's picture shown elsewhere.
func (d *Desk) pictureCredit(key string) string {
	if i := d.Sources.Nebulae.Keyed(key); i >= 0 {
		return credited(d.Sources.Nebulae.All[i])
	}
	return ""
}

// litFacts are the figures of the stars a kind is lit up by. No white dwarf is
// seen by eye, so the nearest stands for them.
func (d *Desk) litFacts(f stars.Family) []Fact {
	listed := d.Stars.Of(f)
	if len(listed) == 0 {
		return nil
	}
	one, how, where := listed[0], "Brightest seen", "Listed here"
	if f == stars.WhiteDwarfs {
		one, how, where = stars.Nearest(listed), "Nearest", fmt.Sprintf("Listed to %d light years", stars.Near)
	}
	return []Fact{
		{Name: how, Value: one.Name}, {Name: distanceName, Value: lightYears(one.Away)}, {Name: where, Value: Count(len(listed))},
	}
}

// StoryShown is the page of a star's life.
func (d *Desk) StoryShown() StoryPage {
	at := d.page.Kinds.Stage
	s := d.Guide.Story[at]
	p := StoryPage{Name: s.Name, Words: s.Text()}
	for i, s := range d.Guide.Story {
		p.Stages = append(p.Stages, KindCell{Key: s.Key, Name: s.Name, Picture: s.Picture, On: i == at})
	}
	if s.See != "" {
		p.Leads = seeKind
	} else if d.Sources.Nebulae.Keyed(s.Picture) >= 0 {
		p.Leads = seeNebula
	}
	return p
}

// kindsCredit is the credit of the page showing (FR-138).
func (d *Desk) kindsCredit() string {
	const said = "Wikipedia, CC BY-SA 4.0."
	at := d.page.Kinds
	switch at.View {
	case OneClass:
		return "Words and ranges: " + said
	case OneGroup:
		return "Pictures: credited on their own pages. Drawings: not to scale."
	case Story:
		return "Pictures: credited on their own pages. Words: " + said
	case OneKind:
		switch k := d.KindShown(); {
		case k.Picture != "":
			return creditPicture
		case k.Lit == stars.Nobody:
			return "Words: " + said
		}
	}
	return "Stars: HYG 4.4, CC BY-SA 4.0. Words and ranges: " + said
}

// nameKinds is what a bookmark of the kinds shows.
func (d *Desk) nameKinds(at KindsAt) string {
	switch at.View {
	case OneClass:
		return d.Guide.Main[at.Class].Name
	case OneGroup:
		return at.Group
	case OneKind:
		group, i, _ := d.Guide.Find(at.Kind)
		return d.Guide.Groups[group].Kinds[i].Name
	case Story:
		return StoryName + ": " + d.Guide.Story[at.Stage].Name
	}
	return everyKind
}
