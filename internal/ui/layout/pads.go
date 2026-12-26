package layout

import (
	"image"
	"slices"

	"remarkablepro-common/ui/keys"

	"inkcosmos/internal/application"
)

// What the pads' own keys do: a unit by its place among the application's,
// else the date is entered or today's.
const (
	Unit  = keys.Own
	Enter = keys.Own + 100 + iota
	Today
	// Swap counts the first of a position's numbers the other way and the next
	// key the second.
	Swap
)

// Pad is a pad: the fields typed in, its keys and the baselines of the lines
// under them, each with its name over it.
type Pad struct {
	Fields []image.Rectangle
	Keys   []keys.Key
	// HeldY is the baseline of what may be entered, NoteY of what to do.
	HeldY, NoteY int
}

// pads places the pads: digits in three columns, w by h each, with the keys
// that enter beside them.
func (g *Geometry) pads(w, h, fieldsTop, top int) {
	const (
		apart   = 24
		halves  = 2
		three   = 3
		nine    = 9
		rows    = 4
		besideW = 440
		fieldH  = 120
		noteUp  = 60
		heldBy  = 46 // under the fields
	)
	left := (g.Width - three*(w+apart) - besideW) / 2
	digit := func(column, row, wide int) image.Rectangle {
		return rect(left+column*(w+apart), top+row*(h+apart), wide*w+(wide-1)*apart, h)
	}
	beside := func(row, tall int) image.Rectangle {
		return rect(left+three*(w+apart), top+row*(h+apart), besideW, tall*h+(tall-1)*apart)
	}
	var digits []keys.Key
	for i := range nine {
		digits = append(digits, keys.Key{Box: digit(i%three, i/three, 1), Types: string(rune('1' + i))})
	}
	digits = append(digits, keys.Key{Box: digit(0, three, 1), Types: "0"})
	digits = digits[:len(digits):len(digits)] // each pad adds its own
	width := three*(w+apart) + besideW
	pad := Pad{HeldY: fieldsTop + fieldH + heldBy, NoteY: g.Reader.StoryBack.Min.Y - noteUp}

	g.Time, g.Date = pad, pad
	g.Time.Fields = []image.Rectangle{rect(left, fieldsTop, width, fieldH)}
	g.Time.Keys = append(digits, keys.Key{Box: digit(1, three, 1), Types: application.Point}, keys.Key{Box: digit(2, three, 1), Does: keys.Delete, Label: "Delete"})
	for i, u := range application.Units {
		g.Time.Keys = append(g.Time.Keys, keys.Key{Box: beside(i, 1), Does: Unit + keys.Doing(i), Label: u.Name})
	}
	each := (width - (three-1)*apart) / three
	for i := range three {
		g.Date.Fields = append(g.Date.Fields, rect(left+i*(each+apart), fieldsTop, each, fieldH))
	}
	g.Date.Keys = append(digits, keys.Key{Box: digit(1, three, 2), Does: keys.Delete, Label: "Delete"},
		keys.Key{Box: beside(0, rows/2), Does: Enter, Label: "Enter"}, keys.Key{Box: beside(rows/2, rows/2), Does: Today, Label: "Today"})

	// The sky's asks for the time of day as well, the year being the widest.
	const parts, year, share, whole = 5, 2, 7, 40
	g.Moment = g.Date
	g.Moment.Fields = nil
	small := (width - (parts-1)*apart) * share / whole
	x := left
	for i := range parts {
		w := small
		if i == year {
			w = width - (parts-1)*(small+apart)
		}
		g.Moment.Fields = append(g.Moment.Fields, rect(x, fieldsTop, w, fieldH))
		x += w + apart
	}
	g.Moment.Keys = slices.Clone(g.Date.Keys)
	g.Moment.Keys[len(g.Moment.Keys)-1].Label = "Now"

	g.Position = pad
	g.Position.Fields = across(halves, halves, left, fieldsTop, width, fieldH, apart, 0)
	g.Position.Keys = append(digits, keys.Key{Box: digit(1, three, 1), Types: application.Point}, keys.Key{Box: digit(2, three, 1), Does: keys.Delete, Label: "Delete"})
	for i := range halves {
		g.Position.Keys = append(g.Position.Keys, keys.Key{Box: beside(i, 1), Does: Swap + keys.Doing(i)})
	}
	g.Position.Keys = append(g.Position.Keys, keys.Key{Box: beside(rows/halves, rows/halves), Does: Enter, Label: "Enter"})
}
