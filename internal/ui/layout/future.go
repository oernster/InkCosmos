package layout

import "image"

// Future is the far future's page: the two bands of the time ahead over the list
// of what comes, with what is told of one.
type Future struct {
	// Line is where the bands and the list go; BandsY are the tops of the bands
	// and RowsY the first row's baseline.
	Line   Column
	BandsY [2]int
	RowsY  int

	Title Said
	// In is when it comes: under the title, else at the end of its line.
	In     Size
	Beside bool
	Words  Next
	Doubt  Next
	Facts  Next
	Note   Next
	Read   image.Rectangle
	Arrows [2]image.Rectangle
	Count  image.Point
}

// Next is how something is set that goes under whatever is over it, Down from
// the next baseline.
type Next struct {
	Down int
	Size
}

// ComingStep is from one row of what is ahead to the next.
const ComingStep = 62

// Coming is where a tap on row i counts.
func (f Future) Coming(i int) image.Rectangle {
	const aside, up = 20, 45
	return rect(f.Line.X-aside, f.RowsY+i*ComingStep-up, f.Line.Room+aside+aside, ComingStep-2)
}

// turnWide is how wide an arrow between pages is.
const turnWide = 160

// turningIn places arrows w wide from y at the ends of a column with the middle of the
// count's baseline.
func turningIn(x, y, room, w int) (arrows [2]image.Rectangle, count image.Point) {
	return [2]image.Rectangle{rect(x, y, w, arrowTall), rect(x+room-w, y, w, arrowTall)}, image.Pt(x+room/2, y+countDown)
}

// Where the article's button and the arrows are on a page told in a column: over
// each other in landscape, beside each other in portrait.
const (
	wideReadY, wideTurnY = 1174, 1294
	tallTurnY            = 1836
)

func wideTurning(side Column) (read image.Rectangle, arrows [2]image.Rectangle, count image.Point) {
	arrows, count = turningIn(side.X, wideTurnY, side.Room, turnWide)
	return rect(side.X, wideReadY, side.Room, 100), arrows, count
}

func tallTurning(side Column) (read image.Rectangle, arrows [2]image.Rectangle, count image.Point) {
	const turn, apart, tall = 700, 40, 92
	arrows, count = turningIn(side.X, tallTurnY, turn, turnWide)
	return rect(side.X+turn+apart, tallTurnY, side.Room-turn-apart, tall), arrows, count
}

func wideFuture(side Column) Future {
	f := Future{
		Line: Column{X: 60, Room: 1250}, BandsY: [2]int{200, 500}, RowsY: 776,
		Title: Said{image.Pt(side.X, 206), side.Room, Size{56, 66, 2}}, In: Size{46, 0, 1},
		Words: Next{82, Size{46, 60, 9}}, Doubt: Next{30, Size{ChoicePx, 54, 4}}, Facts: Next{40, Size{ReadPx, 76, 0}}, Note: Next{20, Size{LabelPx, 52, 3}},
	}
	f.Read, f.Arrows, f.Count = wideTurning(side)
	return f
}

func tallFuture(side Column) Future {
	f := Future{
		Line: Column{X: 80, Room: 1460}, BandsY: [2]int{196, 476}, RowsY: 752,
		Title: Said{image.Pt(side.X, 1394), side.Room, Size{54, 0, 1}}, In: Size{ChoicePx, 0, 1}, Beside: true,
		Words: Next{72, Size{LongPx, LongStep, 4}}, Doubt: Next{16, Size{LabelPx, 52, 2}}, Facts: Next{20, Size{ReadPx, 66, 0}}, Note: Next{4, Size{LabelPx, 52, 1}},
	}
	f.Read, f.Arrows, f.Count = tallTurning(side)
	return f
}
