package application_test

import (
	"math"
	"strings"
	"testing"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/stars"
)

func names(ticks []Tick) string {
	var out []string
	for _, k := range ticks {
		out = append(out, k.Name)
	}
	return strings.Join(out, "; ")
}

// FR-080 and FR-081: it opens on the Sun as it is.
func TestALifeOpensOnTheSunToday(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	p := d.Lives()
	same(t, "the age", p.Heading.Big, "4.58 billion years")
	same(t, "the stage", p.Heading.Small, "as old as the Sun today")
	same(t, "the width", p.Title, "As wide as the Sun")
	same(t, "the mass", p.Masses[0].Name, "1 Sun")
	same(t, "the masses", p.Masses[0].Of, "4 masses, 0.2 to 40 Suns")
	same(t, "the figures", values(p.Facts), "Surface: 5,770 K; Brightness: 1 Sun; Mass left: 1 Sun")
	same(t, "the note", p.Note, "")
	same(t, "the heats", names(p.Heats), "6,000; 5,000; 4,000; 3,000")
	same(t, "the light", names(p.Lights), "0.1; 1; 10; 100; 1,000; 10,000")
	same(t, "the ages", names(p.Ages), "born; 5 billion years; 10")
	same(t, "the stages", len(p.Stages), 10)
	at, today := *p.Tracks[0].At, *p.Today
	if at.Class != stars.G || today.Class != stars.G || at.Across-today.Across > 0.01 || today.Across <= 0 || today.Down <= 0 || today.Down >= 1 {
		t.Errorf("the star is at %+v, the Sun at %+v", at, today)
	}
	if math.Abs(p.Pair[0].Width-1) > 1e-6 || p.Pair[1].Width != 1 || p.Pair[1].Name != "The Sun" {
		t.Errorf("the pair is %+v", p.Pair)
	}
	same(t, "the article", d.Article(), "sun (made up)")
	same(t, "the kind of figure", Lives.Kind(), "Modelled")
	if !strings.HasPrefix(d.Credit(), "Model: METISSE") {
		t.Errorf("the credit is %s", d.Credit())
	}
}

// FR-083 and FR-084: the arrows go from stage to stage to the end of the model.
func TestTheStagesOfTheSun(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	for _, want := range []struct{ small, article string }{
		{"core hydrogen used up", "spent"}, {"becoming a red giant", "red-giant"}, {"a red giant at its largest", "red-giant"}, {"burning helium", "helium"},
		{"core helium used up", "shells"}, {"two shells burn by turns", "asymptotic"}, {"the model stops here", "asymptotic"},
	} {
		d.Move(1)
		same(t, "the stage", d.Lives().Heading.Small, want.small)
		same(t, "the article", d.Article(), want.article+" (made up)")
	}
	p := d.Lives()
	if p.Heading.Later || !p.Heading.Earlier || p.Note != "The model stops here: no white dwarf is in it." {
		t.Errorf("the end says %q", p.Note)
	}
	d.Move(1)
	same(t, "the end", d.Lives().Heading.Big, "12.4 billion years")
	for range 9 {
		d.Move(-1)
	}
	p = d.Lives()
	same(t, "the start", p.Heading.Small, "starts burning hydrogen")
	same(t, "nothing is earlier", p.Heading.Earlier, false)
	same(t, "the width", p.Title, "0.9 of the Sun's width")
}

// FR-083: a tap on the line of ages, near a stage and away from one.
func TestAnAgeOnTheLine(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	for _, c := range []struct {
		along, reach float64
		big, small   string
	}{
		{0, 0, "60 million years", "starts burning hydrogen"}, {0.2, 0, "2.48 billion years", "burning hydrogen"},
		{0.73, 0.01, "9 billion years", "core hydrogen used up"}, {0.8, 0, "9.92 billion years", "burning a hydrogen shell"},
		{0.95, 0, "11.8 billion years", "a red giant, still growing"}, {0.97, 0, "12 billion years", "helium has lit"},
		{0.98, 0, "12.2 billion years", "burning helium"}, {0.985, 0, "12.2 billion years", "burning a helium shell"},
		{0.995, 0, "12.3 billion years", "two shells burn by turns"}, {1, 0, "12.4 billion years", "the model stops here"},
	} {
		d.Age(c.along, c.reach)
		p := d.Lives()
		if p.Heading.Big != c.big || p.Heading.Small != c.small {
			t.Errorf("at %v: %s, %s", c.along, p.Heading.Big, p.Heading.Small)
		}
	}
}

// FR-082: the next mass keeps the age where its star still exists.
func TestChangingTheMass(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	d.Mass(0, -1)
	p := d.Lives()
	same(t, "the mass", p.Masses[0].Name, "0.2 Suns")
	same(t, "the age", p.Heading.Big, "4.58 billion years")
	same(t, "there is less", p.Masses[0].Less, false)
	same(t, "the article", d.Article(), "faint (made up)")
	d.Mass(0, -1)
	same(t, "the least mass", d.Lives().Masses[0].Name, "0.2 Suns")
	same(t, "the ages", names(p.Ages), "born; 500 billion years; 1,000")
	d.Mass(0, 1)
	d.Mass(0, 1)
	p = d.Lives()
	same(t, "the next mass", p.Masses[0].Name, "5 Suns")
	same(t, "its last age", p.Heading.Big, "110 million years")
	same(t, "its ages", names(p.Ages), "born; 50 million years; 100")
	d.Mass(0, 1)
	p = d.Lives()
	same(t, "there is more", p.Masses[0].More, false)
	same(t, "the end of a great star", p.Note, "The model stops here: what comes next is not in it.")
	same(t, "the heats", names(p.Heats), "300,000; 150,000; 70,000; 30,000; 15,000; 8,000; 4,000")
}

// The stages of the least and of the greatest are told as they are.
func TestOtherLives(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	d.Mass(0, -1)
	seen := func() string { return d.Lives().Heading.Small + ", " + strings.TrimSuffix(d.Article(), " (made up)") }
	for _, want := range []string{"core hydrogen half used, faint", "core hydrogen used up, spent", "about to cool down, faint", "the model stops here, faint"} {
		d.Move(1)
		same(t, "the least star", seen(), want)
	}
	p := d.Lives()
	same(t, "its note", p.Note, "The model stops here, the star cooling as a white dwarf. No star has lived so long: the universe is 13.79 billion years old.")
	d.Age(0.99, 0)
	same(t, "the least star", seen(), "cooling down, faint")
	d = on(Lives)
	d.Mass(0, 1)
	d.Mass(0, 1)
	for range 9 {
		d.Move(-1)
	}
	same(t, "the greatest star", seen(), "starts burning hydrogen, main")
	for _, want := range []string{
		"core hydrogen used up, spent", "swelling to a supergiant, spent", "helium about to light, massive", "burning helium, massive",
		"core helium used up, carbon", "the model stops here, carbon",
	} {
		d.Move(1)
		same(t, "the greatest star", seen(), want)
	}
}

// FR-085: two stars at one age.
func TestTwoLives(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	d.Compare()
	p := d.Lives()
	same(t, "two show", d.Comparing(), true)
	same(t, "the second", p.Masses[1].Name+", "+p.Masses[1].Of, "5 Suns, one of 4 masses")
	same(t, "it has ended", p.Note, "The star of 5 Suns ended at 110 million years.")
	if p.Tracks[1].At != nil || p.Tracks[0].At == nil || p.Pair[1].Width != 0 || p.Compared[0].Of != [2]string{"1", "ended"} || p.Today != nil {
		t.Errorf("the pair is %+v", p.Pair)
	}
	same(t, "nothing is read", d.Article(), "")
	same(t, "the ages", names(p.Ages), "1 million; 10 million; 100 million; 1 billion; 10 billion")
	for range 3 {
		d.Move(-1)
	}
	p = d.Lives()
	same(t, "the age of a stage of the second", p.Heading.Big, "95 million years")
	same(t, "both live", p.Note, "The star of 5 Suns ends at 110 million years in this model.")
	same(t, "its width", p.Compared[0].Of[1], "110")
	d.Age(0.2, 0)
	same(t, "one is not there yet", d.Lives().Note, "The star of 1 Sun forms until 60 million years.")
	d.Mass(1, -1) // over the Sun
	same(t, "the other's mass is passed over", d.Lives().Masses[1].Name, "0.2 Suns")
	d.Mass(1, -1)
	d.Mass(1, 1)
	d.Mass(0, -1)
	same(t, "the first passes over none", d.Lives().Masses[0].Name, "0.2 Suns")
	d.Compare()
	same(t, "the second stays", d.Lives().Masses[1].Name, "5 Suns")
	d.Alone()
	same(t, "one shows", d.Comparing(), false)
	d.Mass(0, 1)
	d.Mass(0, 1)
	d.Compare()
	same(t, "beside a star of 5", d.Lives().Masses[1].Name, "1 Sun")
	same(t, "the one that ends first", d.Lives().Note, "The star of 5 Suns ends at 110 million years in this model.")
}

// FR-006: a life is kept as it stands; one that cannot be is made whole.
func TestLivesKept(t *testing.T) {
	t.Parallel()
	d := on(Lives)
	d.Keep()
	d.Compare()
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the first", rows[1].Name, "1 Sun at 4.58 billion years")
	same(t, "the second", rows[0].Name, "1 Sun with 5 Suns at 4.58 billion years")
	d.Return(1)
	same(t, "one again", d.Comparing(), false)
	bad := opened(State{Bookmarks: []Page{{Subject: Lives, Lives: LivesAt{Mass: 41, Also: 39, Age: -4}}}})
	bad.Return(0)
	p := bad.Lives()
	if bad.Comparing() || p.Masses[0].Name != "40 Suns" || p.Heading.Small != "starts burning hydrogen" {
		t.Errorf("it is %s of %s", p.Heading.Small, p.Masses[0].Name)
	}
	if text := d.Figures().Body; len(text) < 6 || !strings.Contains(text[2].Text, "Each of the 4 masses") {
		t.Errorf("the figures say %v", text)
	}
}
