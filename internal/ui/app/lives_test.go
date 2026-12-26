package app

import (
	"testing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/layout"
	"inkcosmos/internal/ui/paint"
)

func (p drawn) Lives(of application.LivesPage, credit, says string) paint.Drawn {
	masses := ""
	for _, m := range of.Masses {
		masses += m.Name + ", "
	}
	return p.said(p.Painter.Lives(of, credit, says), "star of %sat %s: %s", masses, of.Heading.Big, of.Heading.Small)
}

// FR-080 to FR-085: the stages, the line of ages, the masses and two stars.
func TestTheLifeOfAStar(t *testing.T) {
	t.Parallel()
	const more, less, second = 1, 0, 2
	r := opened(t, application.Lives)
	r.does(paint.Move, 1)
	r.sees("star of 1 Sun, at 9 billion years: core hydrogen used up")
	r.does(paint.Move, -1)
	r.sees("star of 1 Sun, at 4.58 billion years: as old as the Sun today")
	r.does(paint.Age, 0) // the middle of the line
	r.sees("star of 1 Sun, at 6.2 billion years: burning hydrogen")
	r.does(paint.Weigh, less)
	r.sees("star of 0.2 Suns, at 6.2 billion years: burning hydrogen")
	r.does(paint.Weigh, more)
	r.sees("star of 1 Sun, at 6.2 billion years")
	r.does(paint.Go, layout.NavSecond)
	r.sees("star of 1 Sun, 5 Suns, at 6.2 billion years: two stars at one age")
	r.does(paint.Weigh, second+more)
	r.sees("star of 1 Sun, 40 Suns, at 6.2 billion years")
	r.does(paint.Alone, 0)
	r.sees("star of 1 Sun, at 6.2 billion years")
}
