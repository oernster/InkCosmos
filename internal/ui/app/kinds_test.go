package app

import (
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
	"inkcosmos/testkit"
)

func (p drawn) Kinds(of application.KindsPage, credit string) paint.Drawn {
	return p.said(p.Painter.Kinds(of, credit), "kinds of %d stars", len(of.Dots))
}

func (p drawn) Class(of application.ClassPage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Class(of, credit, says), "class %s: %s", of.Name, says)
}

func (p drawn) Group(of application.GroupPage, credit string) paint.Drawn {
	return p.said(p.Painter.Group(of, credit), "group %s", of.Name)
}

func (p drawn) Kind(of application.KindPage, credit, says string) paint.Drawn {
	part := ""
	for _, c := range of.Parts {
		if c.On {
			part = c.Name
		}
	}
	return p.said(p.Painter.Kind(of, credit, says), "kind %s %s, %s: %s", of.Name, of.Place, part, says)
}

func (p drawn) Life(v application.StoryPage, credit, says string) paint.Drawn {
	return p.said(p.Painter.Life(v, credit, says), "life at %s: %s", v.Name, says)
}

// FR-130 to FR-137: from the chart to a class, a group, a kind, the parts of the
// black hole and a star's life and back.
func TestTheKindsOfStar(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Kinds)
	r.does(paint.Class, int(stars.G))
	r.sees("class G stars")
	r.does(paint.Move, 1)
	r.sees("class K stars")
	r.does(paint.Go, layout.NavAll)
	r.sees("kinds of")
	r.does(paint.Group, 1)
	r.sees("group Last ones")
	r.does(paint.Look, 0)
	r.sees("kind White dwarf 1 of 4")
	r.does(paint.Move, 1)
	r.sees("kind Windy star")
	r.does(paint.Move, 1)
	r.sees("kind Pulsar")
	r.does(paint.Move, 1)
	r.sees("kind Black hole", ", :")
	r.does(paint.Part, 1)
	r.sees("kind Black hole", "Disc:")
	r.does(paint.Go, layout.NavAll)
	r.sees("group Last ones")
	r.does(paint.Go, layout.NavAll)
	r.sees("kinds of")
	r.does(paint.Tale, 0)
	r.sees("life at Cloud")
	r.does(paint.Stage, 3)
	r.sees("life at Red giant")
	r.does(paint.Follow, 0)
	r.sees("kind Red giant 1 of 2")
	r.does(paint.Go, layout.NavContents)
	r.sees("front")
	r.does(paint.Open, r.tile(application.Kinds))
	r.sees("kind Red giant")
	r.does(paint.Go, layout.NavAll)
	r.sees("group Large ones")
	r.does(paint.Go, layout.NavAll)
	r.sees("kinds of")
	r.does(paint.Tale, 0)
	r.sees("life at Cloud")
	r.does(paint.Follow, 0)
	r.sees("photograph " + testkit.Kettle)
}
