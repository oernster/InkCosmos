package application

import (
	"inkcosmos/internal/domain/lives"
	"inkcosmos/internal/domain/stars"
)

// What a star is doing at a stage and after it, until the next. Every line holds
// for each star that has the stage; what does not is told apart in stageName.
var (
	stageAt = [lives.Marks]string{
		lives.Settled: "starts burning hydrogen", lives.Halfway: "core hydrogen half used", lives.Today: "as old as the Sun today",
		lives.Spent: "core hydrogen used up", lives.Climbing: "becoming a red giant", lives.Brightest: "helium about to light",
		lives.Helium: burnsHelium, lives.Burnt: "core helium used up", lives.Shells: twoShells,
	}
	stageAfter = [lives.Marks]string{
		lives.Settled: burnsHydrogen, lives.Halfway: burnsHydrogen, lives.Today: burnsHydrogen,
		lives.Spent: hydrogenShell, lives.Climbing: hydrogenShell, lives.Brightest: "helium has lit",
		lives.Helium: burnsHelium, lives.Burnt: "burning a helium shell", lives.Shells: twoShells,
	}
)

const (
	burnsHydrogen = "burning hydrogen"
	hydrogenShell = "burning a hydrogen shell"
	burnsHelium   = "burning helium"
	twoShells     = "two shells burn by turns"
	giantGrowing  = "a red giant, still growing"
	giantAtMost   = "a red giant at its largest"
	coolsSoon     = "about to cool down"
	cools         = "cooling down"
	swells        = "swelling to a supergiant"
	stops         = "the model stops here"
)

// giantWidth is how many times wider than the Sun a cool star is called a giant
// from.
const giantWidth = 10

// giant reports whether t is a red giant at an age.
func giant(t lives.Track, age float64) bool {
	p, _ := t.At(age)
	return t.Kind != lives.Great && p.Width >= giantWidth && stars.ClassOf(p.Surface) >= stars.K
}

// stageName is what a star is doing at an age.
func stageName(t lives.Track, age float64) string {
	s, at := t.Stage(age)
	red := giant(t, age)
	switch {
	case age == t.Ends():
		return stops
	case at && s.Mark == lives.Climbing && t.Kind == lives.Great:
		return swells
	case at && s.Mark == lives.Brightest && red && t.Widest(age):
		return giantAtMost
	case at && s.Mark == lives.Brightest && t.Kind == lives.Small:
		return coolsSoon
	case at:
		return stageAt[s.Mark]
	case s.Mark == lives.Brightest && t.Kind == lives.Small:
		return cools
	case (s.Mark == lives.Climbing || s.Mark == lives.Spent) && red:
		return giantGrowing
	}
	return stageAfter[s.Mark]
}

// The keys of the passages about a star's life.
const (
	toldMain       = "main"
	toldSun        = "sun"
	toldFaint      = "faint"
	toldSpent      = "spent"
	toldRedGiant   = "red-giant"
	toldHelium     = "helium"
	toldShells     = "shells"
	toldAsymptotic = "asymptotic"
	toldMassive    = "massive"
	toldCarbon     = "carbon"
)

// ToldLives are all of them.
var ToldLives = []string{toldMain, toldSun, toldFaint, toldSpent, toldRedGiant, toldHelium, toldShells, toldAsymptotic, toldMassive, toldCarbon}

// told is the key of the passage about what a star is doing at an age.
func told(t lives.Track, age float64) string {
	s, _ := t.Stage(age)
	great := t.Kind == lives.Great
	switch s.Mark {
	case lives.Spent, lives.Climbing, lives.Brightest:
		switch {
		case great && s.Mark == lives.Brightest:
			return toldMassive
		case giant(t, age):
			return toldRedGiant
		case s.Mark == lives.Brightest && t.Kind == lives.Small:
			return toldFaint
		}
		return toldSpent
	case lives.Helium:
		switch t.Kind {
		case lives.Small:
			return toldFaint
		case lives.Great:
			return toldMassive
		}
		return toldHelium
	case lives.Burnt:
		if great {
			return toldCarbon
		}
		return toldShells
	case lives.Shells, lives.Last:
		if great {
			return toldCarbon
		}
		return toldAsymptotic
	}
	switch {
	case t.Kind == lives.Small:
		return toldFaint
	case t.Suns():
		return toldSun
	}
	return toldMain
}
