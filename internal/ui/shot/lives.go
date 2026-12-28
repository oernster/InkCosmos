package shot

import (
	"remarkablepro-common/ui/atlas/shots"

	"inkcosmos/internal/application"
	"inkcosmos/internal/ui/paint"
)

// lives draws the life of a star: the Sun at its largest as a red giant, a star
// smaller than the Sun and the Sun beside a heavier star while both shine.
func lives(d *application.Desk, p *paint.Painter) (out []shots.Shot) {
	const (
		toGiant  = 3    // stages on from today
		smaller  = 4    // masses less than the Sun's
		together = 0.48 // along the two's line of ages
	)
	add := func(name string) {
		out = append(out, shots.Shot{Name: name, Image: p.Lives(d.Lives(), d.Credit(), "").Frame})
	}
	d.Show(application.Lives)
	for range toGiant {
		d.Move(1)
	}
	d.Keep()
	add("life")
	for range toGiant {
		d.Move(-1)
	}
	for range smaller {
		d.Mass(0, -1)
	}
	add("life-small")
	for range smaller {
		d.Mass(0, 1)
	}
	d.Compare()
	d.Age(together, 0)
	add("life-two")
	d.Alone()
	return out
}
