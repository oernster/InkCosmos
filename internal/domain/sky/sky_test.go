package sky

import (
	"math"
	"testing"

	"inkcosmos/internal/domain/planets"
)

const near = 0.02 // degrees

// still is a system where nothing moves: the Sun is seen on the Earth's equator
// where it stands in March, the Moon over the north pole and every planet but one
// further out beyond the Sun. Neptune is over the south pole.
func still() *planets.System {
	one := func(x, y, z int32) planets.Series {
		return planets.Series{Days: 1e5, Step: 1e5, Terms: 1, Curve: []int32{x, y, z}}
	}
	const au = 1496 // steps
	var all [planets.Bodies]planets.Series
	for b := range all {
		all[b] = one(au*int32(b), 0, 0)
	}
	all[planets.Earth] = one(-au, 0, 0)
	all[planets.Neptune] = one(-au, 0, -30*au)
	return planets.NewSystem(all, one(0, 0, 4))
}

func about(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near {
		t.Errorf("%s: %.3f, not %.3f", what, got, want)
	}
}

// FR-164: at noon on 1 January 2000 the line due south of Greenwich is 280.46
// degrees round from where the Sun of March stands.
func TestWhereThingsStand(t *testing.T) {
	t.Parallel()
	d := Over(still(), Spot{}, noon)
	sun := d.Body(Sun)
	about(t, "the Sun's height", sun.Height, 10.46)
	about(t, "the Sun's direction", sun.Round, 90)
	star := d.Star(Star{Way: planets.Vec{X: 1}})
	about(t, "a star behind it", star.Height, sun.Height)
	west := Over(still(), Spot{Long: 169.54}, noon).Body(Sun)
	about(t, "its height further east", west.Height, 0)
	about(t, "its direction there", west.Round, 270)

	north := Over(still(), Spot{Lat: 60}, noon)
	about(t, "the pole star", north.Star(Star{Way: planets.Vec{Z: 1}}).Height, 60)
	// The Moon is near enough to stand lower than a star behind it.
	about(t, "the Moon", north.Body(Moon).Height, math.Atan2(4e5*math.Sin(60*degree)-earthHalf, 4e5*math.Cos(60*degree))/degree)
	about(t, "the planet over the south pole", north.Body(Neptune).Height, -60)
}

// The Moon is half lit when the Sun is to its side, on the side the Sun is.
func TestTheMoonsLight(t *testing.T) {
	t.Parallel()
	d := Over(still(), Spot{Lat: 60}, noon)
	part, side := d.Lit()
	if math.Abs(part-0.5) > 0.01 {
		t.Errorf("%.3f of it is lit", part)
	}
	// The Sun is to the east and the Moon to the north.
	if side.Round <= d.Body(Moon).Round || side.Round > 90 {
		t.Errorf("it is lit towards %+v", side)
	}
}

// The equator moves by about a third of a degree in 25 years; a direction beside
// the one then is turned back to the one of 2000.
func TestTheEquatorMoves(t *testing.T) {
	t.Parallel()
	at := precession(1)(planets.Vec{X: 1})
	// Right ascension 0 a century on was 1.281 degrees less in 2000, declination
	// 0.557 less (the IAU's yearly 46.1 and 20.04 seconds of arc).
	about(t, "round", math.Atan2(at.Y, at.X)/degree, -1.281)
	about(t, "up", math.Asin(at.Z)/degree, -0.557)
	if p := precession(0)(planets.Vec{X: 1, Y: 2, Z: 3}); p != (planets.Vec{X: 1, Y: 2, Z: 3}) {
		t.Errorf("at 2000 it is turned to %v", p)
	}
}

// FR-165: what rises and sets does so half a turn apart, a little more for the
// Sun's edge and the air; what never does is up all day or not at all.
func TestADay(t *testing.T) {
	t.Parallel()
	const start = 36524.0
	sun := DayOf(still(), Spot{}, Sun, start, 1)
	if len(sun.Rises) != 1 || len(sun.Sets) != 1 || len(sun.Up) != 1 {
		t.Fatalf("the Sun's day is %+v", sun)
	}
	const turnsADay = 360.98564736629
	about(t, "how long the Sun is up", (sun.Up[0].To-sun.Up[0].From)*turnsADay, 180+2*(34.0/60+0.2665))
	if s := (Span{sun.Rises[0], sun.Sets[0]}); s != sun.Up[0] {
		t.Errorf("up in %v, not %v", sun.Up[0], s)
	}
	// Six hours on, the day starts with the Sun up: it sets, then rises.
	split := DayOf(still(), Spot{}, Sun, start+0.75, 1)
	if len(split.Up) != 2 || split.Up[0].From != 0 || split.Up[1].To != 1 || split.Sets[0] >= split.Rises[0] {
		t.Errorf("a day that starts in light is %+v", split)
	}
	if up := DayOf(still(), Spot{Lat: 60}, Moon, start, 1); len(up.Rises)+len(up.Sets) != 0 || len(up.Up) != 1 || up.Up[0] != (Span{0, 1}) {
		t.Errorf("the Moon over the pole is %+v", up)
	}
	if down := DayOf(still(), Spot{Lat: -60}, Moon, start, 1); len(down.Up)+len(down.Rises)+len(down.Sets) != 0 {
		t.Errorf("seen from the south it is %+v", down)
	}
}

func TestNames(t *testing.T) {
	t.Parallel()
	for b, want := range map[Body]string{Sun: "Sol", Moon: "Moon", Venus: "Venus", Neptune: "Neptune"} {
		if b.String() != want {
			t.Errorf("%s, not %s", b, want)
		}
	}
}
