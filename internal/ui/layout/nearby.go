package layout

import "image"

// Nearby is the page of the nearby stars: the map with its key and the buttons
// that choose how far it goes, with what is told of one star.
type Nearby struct {
	Map image.Rectangle
	// KeyY and SortsY are the baselines of the key and of what explains it.
	KeyY, SortsY int
	Reaches      []image.Rectangle
	// Zooms are the buttons that draw the map whole and larger, in its corner.
	Zooms [2]image.Rectangle
	// Column has the star's name with its words in one of Sizes; there are none
	// where there is no room for them.
	Column
	Sizes []Size
	// The facts are in Facts columns from the baseline FactsY; under the words
	// where that is 0.
	FactsY, Facts, FactStep, FactApart int
	// Read is the button's place, from the baseline after the facts where the
	// words are over them.
	Read image.Rectangle
	// Listed is how the count of the stars is set, its first baseline where that
	// is known.
	Listed Said
}

// TouchNear is how near a tap a star is touched, in pixels (FR-102).
const TouchNear = 30

const mapEdge = 24 // from the furthest ring to the edge of the map

// Radius is how many pixels the map's reach is.
func (n Nearby) Radius() float64 { return float64(n.Map.Dy())/2 - mapEdge }

// Taps are where a tap is on the map: all of it, else above and beside its
// buttons.
func (n Nearby) Taps(zooms bool) []image.Rectangle {
	if !zooms {
		return []image.Rectangle{n.Map}
	}
	above, beside, corner := n.Map, n.Map, n.Zooms[0].Min
	above.Max.Y, beside.Min.Y, beside.Max.X = corner.Y, corner.Y, corner.X
	return []image.Rectangle{above, beside}
}

// Middle is the map's, where Sol is on a whole one.
func (n Nearby) Middle() (x, y float64) {
	const middle = 2.0
	return float64(n.Map.Min.X+n.Map.Max.X) / middle, float64(n.Map.Min.Y+n.Map.Max.Y) / middle
}

// Touched is where a tap is, right of the map's middle and below it, with how near
// a star must be, all in parts of its radius.
func (n Nearby) Touched(at image.Point) (right, down, near float64) {
	x, y := n.Middle()
	return (float64(at.X) - x) / n.Radius(), (float64(at.Y) - y) / n.Radius(), n.Near()
}

// Near is TouchNear in parts of the map's radius.
func (n Nearby) Near() float64 { return TouchNear / n.Radius() }

const (
	reachesOffered = 3
	keyDown        = 60 // from the map to the key's baseline
	sortsDown      = 120
	reachesDown    = 134
	zoomSide       = 96
	zoomApart      = 10
	zoomInside     = 14 // from the map's edge
)

func (n *Nearby) under(tall int) {
	bottom := n.Map.Max.Y
	for i := range n.Zooms {
		n.Zooms[i] = rect(n.Map.Max.X-zoomInside-(len(n.Zooms)-i)*(zoomSide+zoomApart)+zoomApart, bottom-zoomInside-zoomSide, zoomSide, zoomSide)
	}
	n.KeyY, n.SortsY = bottom+keyDown, bottom+sortsDown
	n.Reaches = across(reachesOffered, reachesOffered, n.Map.Min.X, bottom+reachesDown, n.Map.Dx(), tall, massApart, 0)
}

func wideNearby(side Column) Nearby {
	side.TitleY, side.WordsY = 220, 298
	n := Nearby{
		Map: rect(40, 150, 1290, 1030), Column: side, Sizes: []Size{{ReadPx, Step, 3}, {LongPx, LongStep, 4}, {LabelPx, 48, 6}, {34, 44, 8}},
		Facts: 1, FactStep: 74, Read: rect(side.X, 0, side.Room, 104), Listed: Said{Room: side.Room, Size: Size{LabelPx, 50, 5}},
	}
	n.under(76)
	return n
}

func tallNearby(side Column) Nearby {
	const button = 560
	side.TitleY, side.Room = 1540, side.Room-button-Margin
	n := Nearby{
		Map: rect(60, 270, 1500, 960), Column: side, FactsY: 1616, Facts: 2, FactStep: 74, FactApart: 40,
		Read: rect(1000, 1478, button, 84), Listed: Said{Point: image.Pt(60, 1766), Room: 1500, Size: Size{38, 50, 3}},
	}
	n.under(84)
	return n
}
