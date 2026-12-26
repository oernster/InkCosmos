package app

import (
	"image"
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

func (p drawn) Nearby(of application.NearbyPage, credit, says string) paint.Drawn {
	larger := ""
	if of.Zoomed {
		larger = " larger"
	}
	return p.said(p.Painter.Nearby(of, credit, says), "nearby %s, %d within %v%s, %s: %s", of.Heading.Big, len(of.Stars), of.Reach, larger, of.Name, says)
}

func (p drawn) Listed(of application.Search, page int) paint.Drawn {
	return p.said(p.Painter.Listed(of, page), "listed %s page %d: %s", of.Title, page, namesOf(of.Rows))
}

// starred taps the map of the nearby stars at a place in parts of its reach.
func (r *rig) starred(right, down float64) {
	r.t.Helper()
	n := layout.Portrait.Nearby
	x, y := n.Middle()
	r.box(paint.Touch, 0) // the map is there to tap
	r.screen.Tap(image.Pt(int(x+right*n.Radius()), int(y+down*n.Radius())))
}

// FR-100 to FR-105: the distances, a tap on one star, on several and on none,
// the arrows and a star found.
func TestTheNearbyStars(t *testing.T) {
	t.Parallel()
	const further, furthest = 1, 2
	r := opened(t, application.Nearby)
	r.starred(0.8, 0)
	r.sees("nearby Today, 3 within 15, Drift")
	r.starred(-0.02, -0.6)
	r.sees("listed Which star? page 0: Spark, " + testkit.Frost)
	r.does(paint.Look, r.star("Spark"))
	r.sees("nearby Today, 3 within 15, Spark")
	r.starred(0.8, 0.8) // on none, so it tells of the same one
	r.sees("Spark")
	r.does(paint.Move, 1)
	r.sees("nearby In 1,000 years, 2 within 15, Spark")
	r.does(paint.Reach, further)
	r.sees("3 within 30, Spark")
	r.does(paint.Zoom, 1)
	r.sees("3 within 30 larger, Spark")
	r.starred(0, 0) // on the star it is about
	r.sees("3 within 30 larger, Spark")
	r.does(paint.Zoom, 0)
	r.sees("3 within 30, Spark")
	r.does(paint.Reach, furthest)
	r.sees("nearby In 1,000 years, 3 within 80, Spark")
	r.does(paint.Go, layout.NavFirst)
	r.sees("find")
}

func (r *rig) star(name string) int {
	r.t.Helper()
	i, ok := testkit.Sources().Stars.Named(name)
	if !ok {
		r.t.Fatal("no star is called ", name)
	}
	return i
}
