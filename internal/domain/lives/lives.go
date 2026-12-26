// Package lives is how stars of different masses change as they age, each from
// the track a model of stars has worked out for its mass. Nothing is worked out
// between two masses.
package lives

import (
	"cmp"
	"math"
	"slices"
)

// Point is a star at an age in years: its mass, light and width beside the Sun's
// and the heat of its surface in kelvin.
type Point struct{ Age, Mass, Light, Surface, Width float64 }

// Mark is what a stage of a life is known by, in the order they come.
type Mark int

const (
	Settled   Mark = iota // to burning hydrogen
	Halfway               // half of the core's hydrogen is burnt
	Today                 // as old as the Sun is: on the Sun's own track alone
	Spent                 // no hydrogen is left in the core
	Climbing              // the star starts up the red giants' branch
	Brightest             // the end of that climb
	Helium                // helium burns; a small star has none lit and cools
	Burnt                 // no helium is left in the core
	Shells                // two shells burn by turns, else the core's carbon runs out
	Last                  // of the outer layers
	Marks
)

// Stage is the age a mark comes at.
type Stage struct {
	Mark Mark
	Age  float64
}

// Kind is how a life ends, which its mass decides.
type Kind int

const (
	Small    Kind = iota // never lights helium: the track goes on as it cools
	Middling             // lights helium and sheds its outer layers
	Great                // goes on to burn carbon
	Kinds
)

// Track is one star's life: Mass is the one it starts with. Its points are in
// the order of their ages, no two of one age; its stages are too.
type Track struct {
	Mass   float64
	Kind   Kind
	Points []Point
	Stages []Stage
}

// Sun is the Sun as it is: 1 of its own mass, light and width.
var Sun = Point{Age: 4.58e9, Mass: 1, Light: 1, Surface: 5772, Width: 1}

// Tracks are every mass with a track, the least first.
type Tracks struct{ All []Track }

// New puts tracks in order and marks the Sun's age on its own.
func New(all []Track) *Tracks {
	all = slices.Clone(all)
	slices.SortFunc(all, func(a, b Track) int { return cmp.Compare(a.Mass, b.Mass) })
	for i, t := range all {
		if t.Suns() {
			to, _ := slices.BinarySearchFunc(t.Stages, Sun.Age, func(s Stage, age float64) int { return cmp.Compare(s.Age, age) })
			all[i].Stages = slices.Insert(slices.Clone(t.Stages), to, Stage{Today, Sun.Age})
		}
	}
	return &Tracks{all}
}

// Suns reports whether t is the Sun's own: that of a star of its mass.
func (t Track) Suns() bool {
	const near = 0.01 // of a Sun
	return math.Abs(t.Mass-Sun.Mass) < near
}

// Nearest is the place of the track whose mass is nearest by its ratio.
func (t *Tracks) Nearest(mass float64) int {
	best, least := 0, math.Inf(1)
	for i, one := range t.All {
		if off := math.Abs(math.Log(one.Mass / mass)); off < least {
			best, least = i, off
		}
	}
	return best
}

// State is whether a star has a track at an age.
type State int

const (
	Unsettled State = iota // younger than the track starts
	Alive
	Ended
)

// Begins and Ends are the ages the track runs between.
func (t Track) Begins() float64 { return t.Points[0].Age }
func (t Track) Ends() float64   { return t.Points[len(t.Points)-1].Age }

// At is the star at an age: between two points of the track its mass is part of
// the way by the age and the rest by ratio. One without a track then is the end of
// it that is nearest.
func (t Track) At(age float64) (Point, State) {
	switch {
	case age < t.Begins():
		return t.Points[0], Unsettled
	case age > t.Ends():
		return t.Points[len(t.Points)-1], Ended
	}
	i, exact := slices.BinarySearchFunc(t.Points, age, func(p Point, age float64) int { return cmp.Compare(p.Age, age) })
	if exact {
		return t.Points[i], Alive
	}
	a, b := t.Points[i-1], t.Points[i]
	part := (age - a.Age) / (b.Age - a.Age)
	by := func(from, to float64) float64 { return from * math.Pow(to/from, part) }
	return Point{
		Age: age, Mass: a.Mass + part*(b.Mass-a.Mass),
		Light: by(a.Light, b.Light), Surface: by(a.Surface, b.Surface), Width: by(a.Width, b.Width),
	}, Alive
}

// Stage is the last to have come by an age, else the first; at says that it is
// that very age's.
func (t Track) Stage(age float64) (s Stage, at bool) {
	s = t.Stages[0]
	for _, one := range t.Stages {
		if one.Age <= age {
			s = one
		}
	}
	return s, s.Age == age
}

// Widest reports whether the star is as wide at an age as it ever is, to within a
// hundredth.
func (t Track) Widest(age float64) bool {
	const near = 0.99
	most := 0.0
	for _, p := range t.Points {
		most = max(most, p.Width)
	}
	p, state := t.At(age)
	return state == Alive && p.Width >= near*most
}

// Next is the age of the nearest stage of any of the tracks that is later, else
// earlier for a negative n; false when there is none.
func Next(tracks []Track, age float64, n int) (to float64, ok bool) {
	for _, t := range tracks {
		for _, s := range t.Stages {
			later := s.Age > age && n > 0 && (!ok || s.Age < to)
			earlier := s.Age < age && n < 0 && (!ok || s.Age > to)
			if later || earlier {
				to, ok = s.Age, true
			}
		}
	}
	return to, ok
}
