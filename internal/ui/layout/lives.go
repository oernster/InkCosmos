package layout

import "image"

// Lives is where the parts of the life of a star sit: of one star, else of two
// at one age.
type Lives struct{ One, Two Life }

// Life is one of those: the chart of brightness and heat over the line of ages
// and what chooses a mass, with the Box the stars are drawn in.
type Life struct {
	Chart image.Rectangle
	AgesY int
	// Masses are what chooses each star's mass, with a square button at each end.
	Masses []image.Rectangle
	Box    image.Rectangle
	// Column has the words, under the title on TitleY.
	Column
	// Sizes are what the words are tried at, the largest first.
	Sizes []Size
	// Facts start on the baseline FactsY; under the words where that is 0.
	FactsX, FactsY, FactsRoom, FactStep int
	Note                                Said
	Button                              image.Rectangle
}

// Size is letters of Px with Step from line to line, for Most lines.
type Size struct{ Px, Step, Most int }

// Said is a note's first baseline with its room and its letters.
type Said struct {
	image.Point
	Room int
	Size
}

// LifeAges is where a tap on the line of ages counts.
func (l Life) LifeAges() image.Rectangle {
	return rect(l.Chart.Min.X, l.AgesY-YearsUp, l.Chart.Dx(), YearsTall)
}

// MassEnds are the buttons for less and for more of a mass.
func MassEnds(r image.Rectangle) (less, more image.Rectangle) {
	return rect(r.Min.X, r.Min.Y, r.Dy(), r.Dy()), rect(r.Max.X-r.Dy(), r.Min.Y, r.Dy(), r.Dy())
}

const massApart = 24

func wideLives(side Column) (l Lives) {
	const buttonTall, massTall = 100, 100
	chart := image.Rect(190, 200, 1310, 930)
	masses := rect(chart.Min.X, 1180, chart.Dx(), massTall)
	side.TitleY, side.WordsY = 624, 696
	l.One = Life{
		Chart: chart, AgesY: 1094, Masses: across(1, 1, masses.Min.X, masses.Min.Y, masses.Dx(), massTall, massApart, 0),
		Box: rect(side.X, 150, side.Room, 400), Column: side, Sizes: []Size{{LongPx, LongStep, 6}, {LabelPx, 46, 8}},
		FactsX: side.X, FactsRoom: side.Room, FactStep: 68,
		Note:   Said{image.Pt(chart.Min.X, 1320), chart.Dx(), Size{34, 38, 3}},
		Button: rect(side.X, 1296, side.Room, buttonTall),
	}
	l.Two = l.One
	l.Two.Masses = across(2, 2, masses.Min.X, masses.Min.Y, masses.Dx(), massTall, massApart, 0)
	l.Two.Box = rect(side.X, 150, side.Room, 430)
	l.Two.FactsY, l.Two.FactStep = 650, 78
	l.Two.Note = Said{image.Pt(side.X, 1106), side.Room, Size{LabelPx, 48, 4}}
	return l
}

func tallLives(side Column) (l Lives) {
	const massTall = 104
	masses := rect(side.X, 1126, side.Room, massTall)
	side.TitleY, side.WordsY = 1300, 1702
	l.One = Life{
		Chart: image.Rect(190, 330, 1560, 880), AgesY: 1050, Masses: []image.Rectangle{masses},
		Box: rect(side.X, 1250, 560, 400), Column: side, Sizes: []Size{{ChoicePx, 54, 3}, {LabelPx, 46, 4}},
		FactsX: 660, FactsY: 1376, FactsRoom: 900, FactStep: 64,
		Note:   Said{image.Pt(660, 1570), 900, Size{34, 40, 3}},
		Button: rect(side.X, 1858, side.Room, 80),
	}
	l.Two = l.One
	l.Two.Chart = image.Rect(190, 330, 1560, 850)
	l.Two.AgesY = 1024
	l.Two.Masses = across(2, 2, side.X, 1104, side.Room, massTall, massApart, 0)
	l.Two.Box = rect(side.X, 1225, 700, 480)
	l.Two.FactsX, l.Two.FactsY, l.Two.FactsRoom, l.Two.FactStep = 800, 1271, 760, 78
	l.Two.Note = Said{image.Pt(side.X, 1765), 960, Size{38, 50, 4}}
	l.Two.Button = rect(1060, 1731, 500, massTall)
	return l
}
