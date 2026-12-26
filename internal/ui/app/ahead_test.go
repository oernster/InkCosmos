package app

import (
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

func (p drawn) Future(of application.FuturePage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Future(of, credit, says), "future %s, %s: %s", of.Title, of.Kind, says)
}

func (p drawn) Eclipses(of application.EclipsesPage, credit string) paint.Drawn {
	return p.said(p.Painter.Eclipses(of, credit), "eclipses %d, from %s", len(of.Rows), of.Rows[of.From].Date)
}

func (p drawn) Eclipse(of application.EclipsePage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Eclipse(of, credit, says), "eclipse %s, %s: %s", of.Date, of.Kind, says)
}

// FR-140 and FR-141: the arrows and a tap on the list.
func TestTheFarFuture(t *testing.T) {
	t.Parallel()
	const protons = 7
	r := opened(t, application.Future)
	r.does(paint.Move, 1)
	r.sees("future Andromeda may meet the Milky Way, Modelled")
	r.does(paint.Look, protons)
	r.sees("future Protons may decay, Hypothetical")
}

// FR-180 and FR-181: the bodies, one eclipse, its arrows and a date.
func TestTheEclipses(t *testing.T) {
	t.Parallel()
	const moons, whole = 2, 3
	r := opened(t, application.Eclipses)
	r.does(paint.Eclipsed, moons)
	r.sees("eclipses 3, from 24 January 2027")
	r.does(paint.Look, whole)
	r.sees("eclipse 24 January 2027, Total eclipse of the Moon")
	r.does(paint.Move, 1)
	r.sees("eclipse 5 July 2027, Partial")
	r.does(paint.Go, layout.NavAll)
	r.sees("eclipses 3, from 5 July 2027")
	r.does(paint.Go, layout.NavFirst)
	r.sees("pad")
	r.types(dates, "02032020")
	r.key(dates, "", layout.Enter)
	r.sees("eclipses 3, from 10 December 2026")
}
