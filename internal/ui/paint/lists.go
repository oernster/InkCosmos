package paint

import (
	"image"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// titled is a sheet with a title at its head.
func (p *Painter) titled(title string) *sheet {
	s := p.sheet()
	s.StyledText(title, s.g.Width/2, screens.StoryTitleY, screens.StoryTitlePx, canvas.SansBold, theme.Black, canvas.Middle)
	return s
}

// bar draws the buttons that leave and turn pages.
func (s *sheet) bar(page, pages int) {
	s.p.reader.PageBar(s.Canvas, page, pages, screens.BackLabel)
	s.Turns(s.g.Reader, page, pages, Back, Turn)
}

// Bookmarks draws a page of the pages kept with the button that keeps the one
// behind it; note says what came of the last tap (FR-006, FR-007).
func (p *Painter) Bookmarks(rows []application.Row, keeps bool, note string, page int) Drawn {
	s, at := p.titled(application.BookmarksTitle), p.g.Lists
	if keeps {
		s.Button(at.Action, application.KeepLabel, false, Keep, 0)
	}
	if note == "" && len(rows) == 0 {
		note = application.NoBookmarks
	}
	list := at.Rows
	if note != "" { // the last row's place says it
		foot := list[len(list)-1]
		list = list[:len(list)-1]
		s.warn(note, image.Pt(foot.Min.X, foot.Min.Y+foot.Dy()/2), foot.Dx(), 2)
	}
	pages := screens.Pages(len(rows), len(list))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(rows), len(list), page)
	for i, row := range rows[from:to] {
		s.row(list[i], row, Bookmark)
	}
	s.bar(page, pages)
	return s.menu()
}

// Find draws the search: what has been typed, a page of what it found, else
// what is said when it finds none and the keyboard (FR-066, FR-068, FR-113).
func (p *Painter) Find(of application.Search, page int) Drawn {
	s, at := p.titled(of.Title), p.g.Lists
	keys.Typed(s.Canvas, at.Typed, of.Typed, keys.Px)
	pages := screens.Pages(len(of.Rows), len(at.Found))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(of.Rows), len(at.Found), page)
	for i, row := range of.Rows[from:to] {
		s.row(at.Found[i], row, Look)
	}
	if of.None != "" {
		first := at.Found[0]
		s.warn(of.None, image.Pt(first.Min.X, first.Min.Y+layout.Step), first.Dx(), 3)
	}
	s.board(at.Keys)
	s.bar(page, pages)
	return s.menu()
}

// Listed draws a page of a list to choose from (FR-102).
func (p *Painter) Listed(of application.Search, page int) Drawn {
	s, at := p.titled(of.Title), p.g.Lists.Rows
	pages := screens.Pages(len(of.Rows), len(at))
	from, to := screens.OnPage(len(of.Rows), len(at), page)
	for i, row := range of.Rows[from:to] {
		s.row(at[i], row, Look)
	}
	s.bar(page, pages)
	return s.menu()
}

func (s *sheet) board(board []keys.Key) {
	keys.Draw(s.Canvas, board)
	for i, k := range board {
		s.Spot(k.Box, Key, i)
	}
}

// row draws a line of a list: its name over the smaller line, with a cross
// that removes it if it may be.
func (s *sheet) row(r image.Rectangle, row application.Row, act Act) {
	const nameDown, underDown, side, reach = 66, 122, 120, 22
	tap := r
	if row.Removable {
		b := image.Rect(r.Max.X-side, r.Min.Y, r.Max.X, r.Max.Y)
		tap.Max.X = b.Min.X
		cross(s.Canvas, float64(b.Min.X+side/2), float64(b.Min.Y+b.Dy()/2), reach)
		s.Spot(b, Remove, row.At)
	}
	s.shrunk(row.Name, image.Pt(r.Min.X, r.Min.Y+nameDown), tap.Dx(), canvas.SansBold, canvas.Start, layout.ReadPx, layout.LeastPx)
	s.shrunk(row.Under, image.Pt(r.Min.X, r.Min.Y+underDown), tap.Dx(), canvas.Sans, canvas.Start, layout.LabelPx, layout.LeastPx)
	s.thin(r.Min.X, r.Max.X, r.Max.Y-2)
	s.Spot(tap, act, row.At)
}

// Filter draws the questions with the answers chosen in black and the button
// that applies them, else says that no planet is like that (FR-067, FR-068).
func (p *Painter) Filter(of application.Choices) Drawn {
	s := p.titled(application.FilterTitle)
	for q, group := range of.Groups {
		at := p.g.Filter[q]
		s.StyledText(group.Title, at[0].Min.X, at[0].Min.Y-layout.FilterUp, layout.ReadPx, canvas.Sans, theme.Black, canvas.Start)
		for i, label := range group.Labels {
			s.Button(at[i], label, i == group.On, Pick, q*answers+i)
		}
	}
	if r := p.g.Apply; of.None == "" {
		s.Button(r, of.Apply, false, Apply, 0)
	} else {
		s.warn(of.None, image.Pt(r.Min.X, r.Min.Y+r.Dy()/2+screens.LabelDrop(layout.ReadPx)), r.Dx(), 1)
	}
	s.bar(0, 1)
	return s.menu()
}

// Pad draws the pad for a time or a date, with what is wrong with the last one
// entered in place of what to do (FR-027, FR-028, FR-045, FR-046).
func (p *Painter) Pad(pad application.Pad) Drawn {
	const nameUp, chosen, digitPx = 20, 10, 90
	s, at := p.titled(pad.Title), p.PadOf(pad)
	for i, f := range pad.Fields {
		r := at.Fields[i]
		shown := f.Digits
		if len(pad.Fields) == 1 || i == pad.At {
			keys.Typed(s.Canvas, r, shown, digitPx)
		} else {
			screens.Boxed(s.Canvas, r, screens.ButtonEdge)
			s.StyledText(shown, r.Min.X+chosen*2, r.Min.Y+r.Dy()/2+screens.LabelDrop(digitPx), digitPx, canvas.SansBold, theme.Black, canvas.Start)
		}
		if f.Name != "" {
			s.StyledText(f.Name, r.Min.X, r.Min.Y-nameUp, layout.LabelPx, canvas.Sans, theme.Black, canvas.Start)
			s.Spot(r, Field, i)
		}
	}
	s.board(at.Keys)
	left := at.Fields[0].Min.X
	s.shrunk(pad.Held, image.Pt(left, at.HeldY), s.g.Width-left-left, canvas.SansBold, canvas.Start, layout.LabelPx, layout.LeastPx)
	if pad.Note != "" {
		s.warn(pad.Note, image.Pt(left, at.NoteY), s.g.Width-left-left, 2)
	} else {
		s.label(pad.Hint, left, at.NoteY, s.g.Width-left-left, layout.LabelPx, canvas.Sans, canvas.Start)
	}
	s.bar(0, 1)
	return s.menu()
}

// PadOf is where the parts of pad sit.
func (p *Painter) PadOf(pad application.Pad) layout.Pad {
	switch {
	case pad.Position:
		at := p.g.Position
		at.Keys = slices.Clone(at.Keys)
		for i, k := range at.Keys {
			if n := int(k.Does - layout.Swap); n >= 0 && n < len(pad.Fields) {
				at.Keys[i].Label = pad.Instead(n)
			}
		}
		return at
	case pad.Timed():
		return p.g.Moment
	case pad.Dates():
		return p.g.Date
	}
	return p.g.Time
}
