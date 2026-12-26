package paint

// Act is what a tap asks for. The comment beside one that needs it says what a
// Spot's At is.
type Act int

const (
	Go       Act = iota + 1 // the control along the foot
	Menu                    // the corner menu
	Back                    // to what was showing before
	Turn                    // the page to turn to
	Open                    // the subject's place among those with a tile
	Move                    // -1 for earlier, 1 for later
	Read                    // the article
	Alone                   // one time again
	Chart                   // the place along the history's charts
	Year                    // the place along the line of years
	Body                    // the planet
	View                    // the view's place among those offered
	Stride                  // the step of the arrows
	Run                     // the date by itself or stop it
	Found                   // the place along the chart of years
	BySize                  // 1 for the chart of width and orbit
	From                    // the list's first row
	Look                    // the thing's place in its catalogue
	ToList                  // from a planet to its year
	Sort                    // the kind of photograph, 0 for all
	Fill                    // the screen with the picture
	Pick                    // the answer; the question is over it in the hundreds
	Apply                   // the filter's answers
	Key                     // the key's place on the keyboard or pad showing
	Field                   // the date's field
	Keep                    // the page
	Bookmark                // the bookmark
	Remove                  // the bookmark
	Class                   // the class of star
	Group                   // the group's place
	Tale                    // a star's life
	Part                    // the black hole's part
	Stage                   // the stage of a star's life
	Follow                  // to where the stage is told further
	Age                     // the place along a star's ages
	Reach                   // the distance's place among those offered
	Touch                   // the map of the nearby stars or of the galaxies, where it is tapped
	Zoom                    // 1 to draw the map of the nearby stars larger, 0 whole
	Eclipsed                // 0 for all eclipses, else one more than the body
	Weigh                   // the star and whether less or more: Weighed tells
	Orb                     // the Sun, the Moon or the planet on the sky
	Place                   // the screen that asks for a place
	City                    // the place of the city among those listed
	Position                // the pad for a latitude and a longitude
	Forget                  // the place
)

// answers is how far apart the questions' answers are numbered.
const answers = 100

// Picked is the question and the answer a Pick is of.
func Picked(at int) (question, answer int) { return at / answers, at % answers }
