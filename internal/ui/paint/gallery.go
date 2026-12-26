package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/album"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

const (
	fillLabel = "Fill the screen"
	tapToGo   = "Tap the picture to go back."
	ofRows    = "%d to %d of %d"
	noPicture = "This picture cannot be shown."
	// FrontPicture is the nebula on the front page's tile.
	FrontPicture = "ring-nebula"
)

// Pictures reads the photographs by their keys, the whole one or the
// gallery's small one.
type Pictures struct {
	Read func(key string, small bool) (image.Image, error)
	Log  application.Logger
}

// How many pictures are held ready: some pages of small ones and few of the
// large, which take several megabytes each.
const (
	smallHeld = 24
	wholeHeld = 3
)

type wanted = album.Want[string]

func (from Pictures) albums() (whole, small *album.Album[string]) {
	of := func(small bool) func(string) (image.Image, error) {
		return func(key string) (image.Image, error) { return from.Read(key, small) }
	}
	return album.New(of(false), wholeHeld, from.Log), album.New(of(true), smallHeld, from.Log)
}

// photographs draws pictures in their boxes, each cut to fill its own, with a
// thin edge; one that cannot be read says so. Where they do not fill them, all of
// each is shown on black.
func (s *sheet) photographs(from *album.Album[string], keys []string, boxes []image.Rectangle, fills bool) {
	const edge, inside = 3, 20
	page := make([]wanted, len(keys))
	for i, key := range keys {
		page[i] = wanted{Key: key, Room: boxes[i].Size(), Fills: fills}
	}
	for i, img := range from.All(page) {
		r := boxes[i]
		if img != nil {
			s.Fill(r, theme.Black)
			s.picture(img, r)
		} else {
			s.Block(noPicture, image.Pt(r.Min.X+inside, r.Min.Y+r.Dy()/2), r.Dx()-inside-inside, layout.LabelStep, 2, layout.LabelPx, canvas.Sans)
		}
		s.Panel(r, 0, edge, nil, theme.Black)
	}
}

const choiceInside = 6

// choices draws buttons that belong together in letters of one size, px at most.
func (s *sheet) choices(at []image.Rectangle, of []application.Choice, px int, act Act) {
	for _, c := range of {
		for px > layout.LeastPx && s.StyledWidth(c.Name, px, canvas.SansBold) > at[0].Dx()-choiceInside-choiceInside {
			px--
		}
	}
	for i, c := range of {
		s.pressed(at[i], c, px, act, i)
	}
}

func (s *sheet) pressed(r image.Rectangle, of application.Choice, px int, act Act, at int) {
	s.Fit(of.Name, r.Dx()-choiceInside-choiceInside, 1, px, canvas.SansBold)
	draw := screens.Button
	if of.On {
		draw = screens.ButtonOn
	}
	draw(s.Canvas, r, of.Name, px)
	s.Spot(r, act, at)
}

// Gallery draws a page of a gallery (FR-110, FR-123).
func (p *Painter) Gallery(of application.GalleryPage, credit string) Drawn {
	s, at := p.sheet(), p.g.Nebulae
	if len(of.Views) > 0 {
		at = p.g.Galaxies.Gallery
		s.galaxiesHead(application.GalaxyPhotographs, of.Views)
		s.choices(at.Kinds, of.Kinds, layout.ChoicePx, Sort)
	} else {
		s.head(of.Subject)
		for i, kind := range of.Kinds {
			s.pressed(at.Kinds[i], kind, layout.ChoicePx, Sort, i)
		}
	}
	count := len(at.Cells)
	from := of.From / count * count
	last := min(from+count, len(of.Cells))
	keys, boxes := make([]string, 0, count), make([]image.Rectangle, 0, count)
	for i, cell := range of.Cells[from:last] {
		keys, boxes = append(keys, cell.Key), append(boxes, at.Cells[i].Picture)
	}
	s.photographs(p.small, keys, boxes, true)
	for i, cell := range of.Cells[from:last] {
		c := at.Cells[i]
		s.shrunk(cell.Name, c.Name, c.Box.Dx(), canvas.SansBold, canvas.Middle, layout.LabelPx, layout.LeastPx)
		s.Spot(c.Box, Look, cell.At)
	}
	s.Arrow(at.Arrows[0], -1, from > 0, From, from-count)
	s.Arrow(at.Arrows[1], 1, last < len(of.Cells), From, from+count)
	s.StyledText(fmt.Sprintf(ofRows, from+1, last, len(of.Cells)), at.Count.X, at.Count.Y, layout.ReadPx, canvas.Sans, theme.Black, canvas.Middle)
	return s.footed(galleryControls, of.Subject.String(), credit, at.Arrows[0].Max.Y)
}

// Photograph draws one photograph's page (FR-111, FR-112, FR-124). says is what
// came of asking for its article, empty for nothing.
func (p *Painter) Photograph(n application.PhotographPage, credit, says string) Drawn {
	s, at := p.sheet(), p.g.Photograph
	s.titled(n.Subject.String(), application.GalaxyPhotographs.Kind())
	box := at.Picture
	box.Max.Y -= s.caption(n.Credit, box, at.CaptionY)
	s.photographs(p.whole, []string{n.Key}, []image.Rectangle{box}, !n.Whole)

	s.shrunk(n.Name, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, canvas.Start, layout.NamePx, layout.LabelPx)
	s.shrunk(n.What, image.Pt(at.X, at.WhatY), at.Room, canvas.Sans, canvas.Start, layout.ReadPx, layout.LeastPx)
	px, step := s.wordsFor(at, n.Words)
	down := image.Pt(0, s.Block(n.Words, image.Pt(at.X, at.WordsY), at.Room, step, mostLines, px, canvas.Sans)-buttonsUp)
	fill, read := at.Fill.Add(down), at.Read.Add(down)
	s.Button(fill, fillLabel, false, Fill, 0)
	s.Button(read, readLabel, false, Read, 0)
	low := read.Max.Y
	if says != "" {
		low = s.warn(says, image.Pt(at.X, low+at.NoteDown), at.Room, warnLines) - layout.LabelStep
	}
	if top := at.Arrows[0].Min.Y; low > top {
		s.Cut = append(s.Cut, fmt.Sprintf("the arrows of %s by %d px", n.Name, low-top))
	}
	s.stepped(at.Arrows, at.Count, n.Turning)
	return s.footed([]control{back, {n.All, framed, layout.NavAll}, bookmarked}, n.Name, credit, at.Arrows[0].Max.Y)
}

const (
	mostLines = 16 // of what is said of a photograph
	buttonsUp = 14 // the buttons start a little over the next baseline
	warnLines = 2
)

// wordsFor is how large what is said of a photograph is written and how far apart
// its lines are: smaller where the whole of it would leave the buttons and a
// warning under them no room.
func (s *sheet) wordsFor(at layout.Photograph, words string) (px, step int) {
	room := at.Arrows[0].Min.Y - at.WordsY + buttonsUp - at.Read.Max.Y - at.NoteDown - (warnLines-1)*layout.LabelStep
	for px, step = at.WordsPx, at.Step; px > layout.CreditPx; px, step = px-1, step-1 {
		if len(s.Wrapped(words, at.Room, mostLines, px, canvas.Sans))*step <= room {
			break
		}
	}
	return px, step
}

// caption draws a picture's credit under it, the last line on the baseline y; it
// answers how much of the picture's height the lines past the first take.
func (s *sheet) caption(credit string, under image.Rectangle, y int) int {
	const most, step = 6, 36
	up := step * (len(s.Wrapped(credit, under.Dx(), most, layout.LeastPx, canvas.Sans)) - 1)
	s.Block(credit, image.Pt(under.Min.X, y-up), under.Dx(), step, most, layout.LeastPx, canvas.Sans)
	return up
}

// Filled draws a photograph's picture whole, as large as the screen lets it be
// (FR-111); a tap goes back.
func (p *Painter) Filled(n application.PhotographPage) Drawn {
	const foot, wordsUp = 60, 18
	s := p.sheet()
	room := image.Rect(0, 0, s.g.Width, s.g.Height-foot)
	if img := p.whole.All([]wanted{{Key: n.Key, Room: room.Size()}})[0]; img != nil {
		s.picture(img, room)
	} else {
		s.StyledText(noPicture, s.g.Width/2, s.g.Height/2, layout.ReadPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	s.StyledText(tapToGo, s.g.Width/2, s.g.Height-wordsUp, layout.LabelPx, canvas.Sans, theme.Black, canvas.Middle)
	s.Spot(image.Rect(0, 0, s.g.Width, s.g.Height), Back, 0)
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}
