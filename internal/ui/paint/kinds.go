package paint

import (
	"fmt"
	"image"
	"image/color"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Kinds draws the chart of the stars with what leads on from it (FR-130).
func (p *Painter) Kinds(of application.KindsPage, credit string) Drawn {
	const noteStep, noteLines = 46, 2
	s, at := p.sheet(), p.g.Kinds.All
	s.head(application.Kinds)
	s.sky(at.Chart, of.Dots, stars.Nobody)
	s.Fit(of.Note, at.NoteRoom, noteLines, layout.AxisPx, canvas.Sans)
	low := s.Block(of.Note, at.Note, at.NoteRoom, noteStep, noteLines, layout.AxisPx, canvas.Sans) - noteStep
	for i, c := range of.Classes {
		s.class(at.Classes[i], c, at.Wide)
	}
	leads := make([]application.Choice, 0, layout.Groups+1)
	for _, name := range append(of.Groups, application.StoryName) {
		leads = append(leads, application.Choice{Name: name})
	}
	s.choices(at.Groups, leads, layout.ChoicePx, Group)
	last := &s.Spots[len(s.Spots)-1] // no group but a star's life
	last.Act, last.At = Tale, 0
	return s.foot(application.Kinds, credit, max(low, at.Groups[len(leads)-1].Max.Y))
}

// class draws the button of a class: its colour and its letter, with the heat of
// its surface where it is wide.
func (s *sheet) class(r image.Rectangle, c application.ClassRow, wide bool) {
	const (
		edge, dotEdge       = 4, 5
		dotIn, dotR         = 46, 24
		letterIn, letterUp  = 92, 20
		heatIn, heatUp      = 24, 23
		tallDot, tallR      = 58, 32
		tallLetter, tallUp  = 112, 44
		letterPx, narrowest = layout.NamePx, layout.LabelPx
	)
	s.Panel(r, 0, edge, theme.White, theme.Black)
	y := float64(r.Min.Y + r.Dy()/2)
	if wide {
		s.dot(float64(r.Min.X+dotIn), y, dotR, dotEdge, theme.Class(c.Class))
		s.StyledText(c.Class.String(), r.Min.X+letterIn, r.Max.Y-letterUp, layout.ReadPx, canvas.SansBold, theme.Black, canvas.Start)
		s.label(c.Surface, r.Max.X-heatIn, r.Max.Y-heatUp, r.Dx()-letterIn-heatIn-narrowest, layout.ChoicePx, canvas.Sans, canvas.End)
	} else {
		s.dot(float64(r.Min.X+tallDot), y, tallR, dotEdge, theme.Class(c.Class))
		s.StyledText(c.Class.String(), r.Min.X+tallLetter, r.Max.Y-tallUp, letterPx, canvas.SansBold, theme.Black, canvas.Start)
	}
	s.Spot(r, Class, int(c.Class))
}

// Class draws one class of the main sequence (FR-131).
func (p *Painter) Class(of application.ClassPage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Kinds.Class
	s.head(application.Kinds)
	s.strip(at.Strip, of.Class)
	s.label(application.AtTheMiddle, at.Strip.Min.X, at.NoteY, at.Strip.Dx(), layout.CreditPx, canvas.Sans, canvas.Start)
	s.shares(at, of.Shares, of.Class)
	low := s.told(at.Told, of.Name, of.Words, of.Facts, says)
	s.stepped(at.Told.Arrows, at.Count, of.Turning)
	s.clear(of.Name, low, at.Told, at.Shares)
	return s.footed(kindsControls, of.Name, credit, at.Arrows[0].Max.Y)
}

// Group draws a group's kinds, each a drawing or a photograph that leads to its
// page (FR-132).
func (p *Painter) Group(of application.GroupPage, credit string) Drawn {
	const edge, inside, in = 4, 10, 22
	s, at := p.sheet(), p.g.Kinds.Cells
	s.under(of.Name, application.Kinds)
	for i, cell := range of.Cells {
		s.shown(at[i], cell, in)
		s.Panel(at[i].Box, 0, edge, nil, theme.Black)
		s.shrunk(cell.Name, at[i].Name, at[i].Box.Dx()-inside-inside, canvas.SansBold, canvas.Middle, layout.NamePx, layout.LabelPx)
		s.Spot(at[i].Box, Look, i)
	}
	return s.footed(kindsControls, of.Name, credit, at[len(at)-1].Box.Max.Y)
}

// shown draws a cell's photograph, else its drawing, in from the edges.
func (s *sheet) shown(at layout.Tile, cell application.KindCell, in int) {
	if cell.Picture != "" {
		s.photographs(s.p.small, []string{cell.Picture}, []image.Rectangle{at.Art}, true)
		return
	}
	s.figure(cell.Key, at.Art.Inset(in), false)
}

// Kind draws one kind (FR-133 to FR-136).
func (p *Painter) Kind(of application.KindPage, credit, says string) Drawn {
	const noteStep, creditLines = 36, 2
	if of.Parts != nil {
		return p.hole(of, credit, says)
	}
	s, at := p.sheet(), p.g.Kinds.Kind
	s.head(application.Kinds)
	words := at.Told
	switch {
	case of.Lit == stars.WhiteDwarfs:
		words = at.Lit
		s.sky(at.Dwarfs, of.Dots, of.Lit)
		s.beside(at.Beside)
	case of.Lit != stars.Nobody:
		words = at.Lit
		s.sky(at.Chart, of.Dots, of.Lit)
	case of.Picture != "":
		s.photographs(p.whole, []string{of.Picture}, []image.Rectangle{at.Box}, true)
		s.label(of.Note, at.Box.Min.X, at.NoteY, at.Box.Dx(), layout.CreditPx, canvas.Sans, canvas.Start)
		s.Block(of.Credit, image.Pt(at.Box.Min.X, at.NoteY+noteStep), at.Box.Dx(), noteStep, creditLines, layout.LeastPx, canvas.Sans)
	default:
		s.Panel(at.Box, 0, markEdge, theme.White, theme.Black)
		s.figure(of.Key, at.Box, true)
		s.label(of.Note, at.Box.Min.X, at.NoteY, at.Box.Dx(), layout.CreditPx, canvas.Sans, canvas.Start)
	}
	low := s.told(words, of.Name, of.Words, of.Facts, says)
	s.stepped(words.Arrows, words.Count, of.Turning)
	s.clear(of.Name, low, words, words.Count)
	return s.footed(kindControls, of.Name, credit, words.Arrows[0].Max.Y)
}

// told draws a page's name, words and figures with the article's button and what
// came of asking for it; it answers how far down they go.
func (s *sheet) told(at layout.Told, name, words string, facts []application.Fact, says string) int {
	const mostLines, factStep, factGap, buttonUp, noteDown, apart = 16, 76, 28, 20, 46, 40
	s.title(at.Column, name)
	y := s.Block(words, image.Pt(at.X, at.WordsY), at.Room, at.Step, mostLines, at.Px, canvas.Sans)
	if len(facts) > 0 {
		y += factGap
		each := (at.Room - apart*(at.Across-1)) / at.Across
		for i := 0; i < len(facts); i += at.Across {
			row, next := facts[i:min(i+at.Across, len(facts))], y
			for j, f := range row {
				room := each
				if len(row) < at.Across { // the last alone has the whole width
					room = at.Room
				}
				next = max(next, s.figures([]application.Fact{f}, at.X+j*(each+apart), y, room, factStep, at.Px))
			}
			y = next
		}
	}
	read, low := at.Read, y
	if read.Min.Y < at.WordsY { // it follows the words
		read = read.Add(image.Pt(0, y-buttonUp))
		low = read.Max.Y
	}
	s.Button(read, readLabel, false, Read, 0)
	if says == "" {
		return low
	}
	if low == read.Max.Y {
		low += noteDown
	}
	return s.warn(says, image.Pt(at.X, low), at.Room, 2) - layout.LabelStep
}

// clear records what reaches into the arrows or into another part under it.
func (s *sheet) clear(name string, low int, at layout.Told, under image.Point) {
	top := at.Arrows[0].Min.Y
	if at.Read.Min.Y > at.WordsY { // it keeps its place under them
		top = min(top, at.Read.Min.Y)
	}
	if under.X >= at.X && under.X < at.X+at.Room && under.Y-layout.LabelPx > at.WordsY {
		top = min(top, under.Y-layout.LabelPx)
	}
	if low > top {
		s.Cut = append(s.Cut, fmt.Sprintf("what is under %s by %d px", name, low-top))
	}
}

// stepped draws the arrows from one page to the next with which of them shows.
func (s *sheet) stepped(arrows [2]image.Rectangle, count image.Point, t application.Turning) {
	s.Arrow(arrows[0], -1, t.Earlier, Move, -1)
	s.Arrow(arrows[1], 1, t.Later, Move, 1)
	s.StyledText(t.Place, count.X, count.Y, layout.ReadPx, canvas.Sans, theme.Black, canvas.Middle)
}

// beside draws a white dwarf by the Earth (FR-134).
func (s *sheet) beside(box image.Rectangle) {
	const (
		under, top, left, apart = 60, 24, 70, 90
		edge, nameUp            = 6, 22
		wordsX, wordsY, right   = 70, 70, 30
		px, step, lines         = layout.ChoicePx, layout.LongStep, 6
	)
	s.Panel(box, 0, markEdge, theme.White, theme.Black)
	r := box.Dy()/2 - under
	y := box.Min.Y + top + r
	x := box.Min.X + left + r
	for _, one := range []struct {
		name string
		hue  color.Color
	}{{application.Dwarf, theme.White}, {application.World, theme.World}} {
		s.dot(float64(x), float64(y), float64(r), edge, one.hue)
		s.StyledText(one.name, x, box.Max.Y-nameUp, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Middle)
		x += 2*r + apart
	}
	from := x - r - apart + wordsX
	room := box.Max.X - right - from
	s.Fit(application.AsWide, room, lines, px, canvas.Sans)
	s.Block(application.AsWide, image.Pt(from, box.Min.Y+wordsY), room, step, lines, px, canvas.Sans)
}

// named writes a name over its baseline, in two lines where one has no room.
func (s *sheet) named(name string, at image.Point, room, px int) {
	const most, step, up = 2, 38, 32
	if s.StyledWidth(name, px, canvas.SansBold) <= room {
		s.StyledText(name, at.X, at.Y, px, canvas.SansBold, theme.Black, canvas.Middle)
		return
	}
	s.Fit(name, room, most, up, canvas.SansBold)
	lines := s.Wrapped(name, room, most, up, canvas.SansBold)
	for i, l := range lines {
		s.StyledText(l, at.X, at.Y-step*(len(lines)-1-i), up, canvas.SansBold, theme.Black, canvas.Middle)
	}
}

// Life draws a star's life with the words of the stage chosen (FR-137).
func (p *Painter) Life(v application.StoryPage, credit, says string) Drawn {
	const edge, onEdge, inside, in, namePx = 4, 12, 8, 8, 38
	const arrowIn, arrowLong, arrowHalf = 12, 32, 22
	s, at := p.sheet(), p.g.Kinds.Story
	s.under(application.StoryName, application.Kinds)
	for i, words := range application.StoryRows {
		s.StyledText(words, at.Heads[i].X, at.Heads[i].Y, layout.LabelPx, canvas.SansBold, theme.Black, canvas.Start)
	}
	for i, cell := range v.Stages {
		t := at.Stages[i]
		s.shown(t, cell, in)
		wide := edge
		if cell.On {
			wide = onEdge
		}
		s.Panel(t.Box, 0, float64(wide), nil, theme.Black)
		s.named(cell.Name, t.Name, t.Box.Dx()-onEdge-onEdge-inside, namePx)
		s.Spot(t.Box, Stage, i)
		if (i+1)%stars.Across != 0 {
			x, y := float64(t.Box.Max.X+arrowIn), float64(t.Box.Min.Y+t.Box.Dy()/2)
			s.Polygon(line{{x, y - arrowHalf}, {x + arrowLong, y}, {x, y + arrowHalf}}, theme.Black)
		}
	}
	const followDown = 20
	follow := at.Follow
	low := s.told(at.Told, v.Name, v.Words, nil, says)
	if v.Leads != "" {
		read := s.Spots[len(s.Spots)-1].Box
		if s.g.Wide() {
			follow = follow.Add(image.Pt(0, read.Max.Y+followDown))
			if says != "" {
				follow = follow.Add(image.Pt(0, low-read.Max.Y))
			}
		} else {
			follow = follow.Add(image.Pt(0, read.Min.Y))
		}
		s.Fit(v.Leads, follow.Dx()-inside-inside, 1, layout.LongPx, canvas.SansBold)
		screens.Button(s.Canvas, follow, v.Leads, layout.LongPx)
		s.Spot(follow, Follow, 0)
		low = max(low, follow.Max.Y)
	}
	noteAt := canvas.Start
	if !s.g.Wide() {
		noteAt = canvas.End
	}
	s.StyledText(application.Unscaled, at.Note.X, at.Note.Y, layout.AxisPx, canvas.Sans, theme.Black, noteAt)
	return s.footed(kindsControls, application.StoryName, credit, low)
}
