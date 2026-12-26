package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/theme"
)

// Place draws the screen that asks where the reader is (FR-160 to FR-163, FR-166).
// says is what came of the last tap, empty for nothing.
func (p *Painter) Place(of application.PlacePage, says string) Drawn {
	s, at := p.sheet(), p.g.Place
	mid := s.g.Width / 2
	s.StyledText(of.Title, mid, layout.TitleY, layout.TitlePx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(p.about.Title, mid, layout.AppNameY, layout.CreditPx, canvas.SerifItalic, theme.Black, canvas.Middle)
	s.Fill(image.Rect(0, layout.HeadRule, s.g.Width, layout.HeadRule+ruleWidth), theme.Black)
	keys.Typed(s.Canvas, at.Typed, of.Typed, keys.Px)

	for i, row := range of.Rows {
		s.city(at.Rows[i], row, i)
	}
	told := at.Told
	switch {
	case of.None != "":
		s.warn(of.None, told.Point, told.Room, 2)
	case of.Purpose != "":
		y := s.Block(of.Purpose, told.Point, told.Room, told.Step, told.Most, told.Px, canvas.Sans)
		if of.Now != "" {
			s.placeName(at.Now, canvas.SansBold, of.Now)
			s.Button(at.Forget, application.ForgetLabel, false, Forget, 0)
			s.above(of.Title, y-told.Step, at.Forget)
		}
	}
	s.Button(at.Position, application.PositionLabel, false, Position, 0)
	if says != "" {
		s.warn(says, image.Pt(at.TextX, at.Note.Y), at.Note.Room, 2)
	} else {
		s.label(of.Note, at.Note.X, at.Note.Y, at.Note.Room, at.Note.Px, canvas.Sans, canvas.Middle)
	}
	s.board(at.Keys)
	s.Button(at.Back, screens.BackLabel, false, Back, 0)
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

// city draws a city found: its name, then where it is, further on for a long name.
func (s *sheet) city(r image.Rectangle, of application.PlaceRow, i int) {
	const apart, longest = 30, 0.6 // of the row a name may take
	at := s.g.Place
	y, end := r.Min.Y+at.NameDown, r.Max.X-(at.TextX-r.Min.X)
	room, px := at.InX-apart, layout.ReadPx
	for px > layout.LabelPx && s.StyledWidth(of.Name, px, canvas.SansBold) > room {
		px--
	}
	in := at.TextX + at.InX
	if s.StyledWidth(of.Name, px, canvas.SansBold) > room {
		room = int(longest * float64(r.Dx()))
	}
	s.shrunk(of.Name, image.Pt(at.TextX, y), room, canvas.SansBold, canvas.Start, px, layout.LeastPx)
	in = max(in, at.TextX+min(room, s.StyledWidth(of.Name, px, canvas.SansBold))+apart)
	s.shrunk(of.In, image.Pt(in, y), end-in, canvas.Sans, canvas.Start, layout.ReadPx, layout.LeastPx)
	s.thin(r.Min.X, r.Max.X, r.Max.Y-2)
	s.Spot(r, City, i)
}
