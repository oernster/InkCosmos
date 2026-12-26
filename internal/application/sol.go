package application

import "inkcosmos/internal/domain/sky"

// SolName is what the atlas calls our own star. Every star is somebody's sun, so
// its own name is used; only the articles, their sentences and the warning to
// guard the eyes say the Sun.
const (
	SolName = "Sol"
	// solTheSun says who Sol is where there is room for no more.
	solTheSun = SolName + " (the Sun)"
	inSol     = " " + SolName // after a width, a brightness or a mass beside Sol's
	aboutSol  = "Sol is the star we call the Sun. The articles and the words taken from them call it the Sun."
)

// called is how a sentence names a body of the sky: the Moon takes an article,
// Sol has a name of its own.
func called(name string) string {
	if name == sky.Moon.String() {
		return "the " + name
	}
	return name
}
