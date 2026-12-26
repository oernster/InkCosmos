package layout

import (
	"image"

	"inkcosmos/internal/domain/stars"
)

// Kinds is where the parts of the pages of the kinds of star sit.
type Kinds struct {
	All   KindsAll
	Class Class
	// Cells are a group's kinds.
	Cells []Tile
	Kind  Kind
	Hole  Hole
	Story Story
}

// Groups is how many groups of kinds there is room for beside a star's life.
const Groups = 7

// KindsAll is the chart with the classes' buttons and the groups', the last of
// them being a star's life.
type KindsAll struct {
	Chart           image.Rectangle
	Note            image.Point
	NoteRoom        int
	Classes, Groups []image.Rectangle
	// Wide says that a class has its heat beside its letter.
	Wide bool
}

// Told is where a page's words go with the buttons under them: Read follows the
// words where its top is 0. Px and Step are the words' own; the figures' names are
// in Across columns.
type Told struct {
	Column
	Px, Step, Across int
	Read             image.Rectangle
	Arrows           [2]image.Rectangle
	Count            image.Point
}

// Class is one class of the main sequence: the seven side by side over a note on
// the baseline NoteY and the shares of them, the first on the baseline of Shares.
type Class struct {
	Told
	Strip             image.Rectangle
	NoteY             int
	Shares            image.Point
	SharesRoom, Share int
}

// Kind is one kind: Box holds its photograph or its drawing, else Chart the
// others it is among. Dwarfs is that chart where Beside is under it.
type Kind struct {
	Told
	Box                   image.Rectangle
	NoteY                 int
	Lit                   Told // where the words go under or beside a chart
	Chart, Dwarfs, Beside image.Rectangle
}

// Hole is the black hole: the drawing over what can be known and its scale, with
// the buttons of its parts between its name and the words.
type Hole struct {
	Told
	Box           image.Rectangle
	KnownY, NoteY int
	Parts         []image.Rectangle
}

// Story is a star's life: a row of stages under each of Heads and the words of
// the one chosen. Note is the end of the note's baseline.
type Story struct {
	Told
	Stages []Tile
	Heads  []image.Point
	Follow image.Rectangle
	Note   image.Point
}

const (
	// partCount is how many parts of a black hole have a button.
	partCount = 8
	stageRows = 3
	nameTall  = 90 // from a drawing to the foot of its tile
	nameRise  = 34
)

// told is a column of words over arrows on y.
func told(c Column, y, across int) Told {
	const w = 160
	t := Told{Column: c, Px: LongPx, Step: LongStep, Across: across}
	t.turning(y, c.Room, w)
	return t
}

func (t *Told) turning(y, room, w int) {
	t.Arrows = [2]image.Rectangle{rect(t.X, y, w, arrowTall), rect(t.X+room-w, y, w, arrowTall)}
	t.Count = image.Pt(t.X+room/2, y+countDown)
}

// across places n boxes of a height in rows of so many from x, y.
func across(n, each, x, y, room, tall, apartX, apartY int) (out []image.Rectangle) {
	w := (room - (each-1)*apartX) / each
	for i := range n {
		out = append(out, rect(x+i%each*(w+apartX), y+i/each*(tall+apartY), w, tall))
	}
	return out
}

// tiles are boxes with a drawing over a name.
func tiles(boxes []image.Rectangle, tall, rise int) (out []Tile) {
	for _, b := range boxes {
		out = append(out, Tile{Box: b, Art: image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Max.Y-tall), Name: image.Pt(b.Min.X+b.Dx()/2, b.Max.Y-rise)})
	}
	return out
}

func wideKinds(side Column, bottom int) (k Kinds) {
	const (
		most, readTall = 6, 100
		turnY          = 1294
		cellGap        = 28
		stageGap       = 56
		stageTop, step = 210, 412
		stageTall      = 330
	)
	side.TitleY, side.WordsY = 200, 276
	k.All = KindsAll{
		Chart: rect(170, 150, 1160, 1020), Note: image.Pt(60, 1310), NoteRoom: 1270, Wide: true,
		Classes: across(int(stars.Classes), 1, side.X, 150, side.Room, 76, 0, 8),
		Groups:  across(Groups+1, 2, side.X, 758, side.Room, readTall, 20, 14),
	}
	words := told(side, turnY, 1)
	words.Read = rect(side.X, 0, side.Room, readTall)
	k.Class = Class{Told: words, Strip: rect(40, 150, 1290, 560), NoteY: 758, Shares: image.Pt(40, 840), SharesRoom: 1290, Share: 72}
	k.Cells = tiles(across(most, 3, Margin, 150, 2080, (bottom-150-cellGap)/2, cellGap, cellGap), nameTall, nameRise)
	k.Kind = Kind{Told: words, Box: rect(40, 150, 1290, 1110), NoteY: 1304, Lit: words, Chart: rect(170, 150, 1160, 1080), Dwarfs: rect(170, 150, 1160, 760), Beside: rect(40, 1030, 1290, 350)}

	hole := words
	hole.Px, hole.Step, hole.WordsY, hole.Read = LabelPx, 46, 632, rect(side.X, 1190, side.Room, 90)
	k.Hole = Hole{Told: hole, Box: rect(40, 150, 1290, 1104), KnownY: 1300, NoteY: 1346, Parts: across(partCount, 2, side.X, 226, side.Room, 78, 18, 10)}

	k.Story = Story{Told: words, Follow: rect(side.X, 0, side.Room, readTall), Note: image.Pt(side.X, 1376)}
	k.Story.stages(across(stageRows*stars.Across, stars.Across, Margin, stageTop, 1290, stageTall, stageGap, step-stageTall))
	return k
}

func tallKinds(side Column, bottom int) (k Kinds) {
	const (
		most, readTall = 6, 96
		turnY          = 1832
		turnRoom       = 700
		cellGap        = 28
		stageGap       = 56
		stageTop, step = 210, 384
		stageTall      = 302
	)
	k.All = KindsAll{
		Chart: rect(190, 150, 1370, 850), Note: image.Pt(60, 1142), NoteRoom: 1500,
		Classes: across(int(stars.Classes), int(stars.Classes), side.X, 1220, side.Room, 130, 16, 0),
		Groups:  across(Groups+1, 2, side.X, 1374, side.Room, 112, 24, 18),
	}
	at := func(title, words int) Told {
		side.TitleY, side.WordsY = title, words
		t := told(side, turnY, 2)
		t.turning(turnY, turnRoom, 160)
		t.Read = rect(800, turnY, 760, readTall)
		return t
	}
	k.Class = Class{Told: at(790, 862), Strip: rect(60, 150, 1500, 504), NoteY: 700, Shares: image.Pt(60, 1376), SharesRoom: 1500, Share: 58}
	k.Cells = tiles(across(most, 2, side.X, 150, side.Room, (bottom-150-2*cellGap)/3, cellGap, cellGap), nameTall, nameRise)
	k.Kind = Kind{Told: at(1300, 1376), Box: rect(60, 150, 1500, 970), NoteY: 1162, Lit: at(1290, 1360), Chart: rect(190, 150, 1370, 920), Dwarfs: rect(190, 150, 1370, 620), Beside: rect(60, 880, 1500, 330)}

	hole := at(1284, 1548)
	hole.Px, hole.Step = LabelPx, 46
	k.Hole = Hole{Told: hole, Box: rect(60, 150, 1500, 966), KnownY: 1160, NoteY: 1204, Parts: across(partCount, 4, side.X, 1310, side.Room, 84, 18, 14)}

	k.Story = Story{Told: at(1352, 1422), Follow: rect(822, 0, 738, 92), Note: image.Pt(1560, 1352)}
	k.Story.Read = rect(side.X, 0, 738, 92)
	k.Story.stages(across(stageRows*stars.Across, stars.Across, side.X, stageTop, side.Room, stageTall, stageGap, step-stageTall))
	return k
}

// stages places a star's life with a heading over each row.
func (s *Story) stages(boxes []image.Rectangle) {
	const tall, rise, headUp = 66, 20, 16
	s.Stages = tiles(boxes, tall, rise)
	for i := 0; i < len(boxes); i += stars.Across {
		s.Heads = append(s.Heads, image.Pt(boxes[i].Min.X, boxes[i].Min.Y-headUp))
	}
}
