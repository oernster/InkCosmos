package paint

import (
	"image"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/theme"
)

// rising draws when each body is up on a day, with when it rises and sets.
func (s *sheet) rising(of application.SkyPage) {
	const (
		headPx, namePx, timePx = 42, 46, 46
		hourPx, tick           = 34, 14
		thin, barEdge          = 2, 4
		barDown, barFoot       = 0.22, 0.78
		letterDown, apart      = 16, 10
	)
	at := s.g.Rising
	s.placed(at.Views, at.Place, at.Change, of.Views, of.Place.Short(), of.Place.Name)
	head := func(words string, x int, a canvas.Anchor) {
		s.StyledText(words, x, at.HeadY, headPx, canvas.SansBold, theme.Black, a)
	}
	head("Up between", at.From, canvas.Start)
	head("Rises", at.Rises, canvas.Middle)
	head("Sets", at.Sets, canvas.Middle)

	top, foot := at.Rows[0].Min.Y, at.Rows[len(at.Rows)-1].Max.Y
	x := func(along float64) int { return int(between(at.From, at.To, along)) }
	for _, dark := range of.Night {
		s.Fill(image.Rect(x(dark.From), top, x(dark.To), foot), theme.NightHours)
	}
	for _, h := range of.Hours {
		s.Fill(image.Rect(x(h.Along), top, x(h.Along)+thin, foot+tick), theme.Black)
		s.StyledText(h.Name, x(h.Along), at.HoursY, hourPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for i, row := range of.Rows {
		r := at.Rows[i]
		s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+thin), theme.Black)
		base := r.Min.Y + r.Dy()/2 + letterDown
		s.label(row.Name, r.Min.X, base, at.From-r.Min.X-apart, namePx, canvas.SansBold, canvas.Start)
		for _, up := range row.Up {
			bar := image.Rect(x(up.From), int(between(r.Min.Y, r.Max.Y, barDown)), max(x(up.To), x(up.From)+barEdge+barEdge), int(between(r.Min.Y, r.Max.Y, barFoot)))
			s.Panel(bar, 0, barEdge, theme.Wanderer(row.Body), theme.Black)
		}
		if row.Always != "" {
			middle, room := (at.Rises+at.Sets)/2, at.Sets-at.Rises+at.Each
			s.shrunk(row.Always, image.Pt(middle, base), room, canvas.SansBold, canvas.Middle, timePx, hourPx)
		} else {
			s.times(row.Rises, at.Rises, base, timePx)
			s.times(row.Sets, at.Sets, base, timePx)
		}
		s.Spot(r, Orb, int(row.Body))
	}
	s.label(of.Note, at.Rows[0].Min.X, at.NoteY, at.Rows[0].Dx(), at.NotePx, canvas.Sans, canvas.Start)
}

// times draws a time, else two one over the other, with one's baseline at y.
func (s *sheet) times(words string, x, y, px int) {
	const small, step, up = 36, 40, 19
	all := strings.Split(words, application.Twice)
	if len(all) > 1 {
		y, px = y-up-(screens.LabelDrop(px)-screens.LabelDrop(small)), small
	}
	for i, one := range all {
		s.StyledText(one, x, y+i*step, px, canvas.SansBold, theme.Black, canvas.Middle)
	}
}
