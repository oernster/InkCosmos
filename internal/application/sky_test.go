package application_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/testkit"
)

// FR-164: the sky opens at the clock's own time by the place's clock with what is
// above the horizon on it.
func TestTheSkyNow(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Northend)
	p := d.Sky()
	same(t, "the time", p.Heading.Big, "25 Dec 2026, 10:00")
	same(t, "whose time it is", p.Heading.Small, "Northend time")
	if p.Rising || !p.Views[0].On || !p.Steps[ByHour].On || !p.Heading.Earlier || !p.Heading.Later {
		t.Errorf("the page opens as %+v", p.Heading)
	}
	if len(p.Stars) < 80 || len(p.Stars) > 120 {
		t.Errorf("%d of 200 stars are up", len(p.Stars))
	}
	names := 0
	for _, s := range p.Stars {
		if math.Hypot(s.At[0], s.At[1]) >= 1 {
			t.Errorf("a star is drawn at %v", s.At)
		}
		if s.Name != "" {
			names++
		}
	}
	if names == 0 || names == len(p.Stars) {
		t.Errorf("%d stars are named", names)
	}
	if p.Moon.Lit < 0 || p.Moon.Lit > 1 || p.Moon.Toward == [2]float64{} {
		t.Errorf("the Moon is %+v", p.Moon)
	}
	chosen := 0
	for _, b := range p.Bodies {
		if b.Chosen {
			chosen++
			same(t, "the one looked at", b.Name, p.Title)
		}
	}
	same(t, "how many are looked at", chosen, 1)
}

// What is overhead is in the middle, the north at the top and the east on the
// left, as on the sky looked up at.
func TestHowTheSkyIsDrawn(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Brook)
	enterSky(t, d, "211220261200")
	d.LookAt(sky.Sun)
	p := d.Sky()
	i := slices.IndexFunc(p.Bodies, func(b SkyBody) bool { return b.Body == sky.Sun })
	if i < 0 {
		t.Fatal("the Sun is not up at noon")
	}
	if at := p.Bodies[i].At; at[1] > -0.5 || math.Abs(at[0]) > 0.3 {
		t.Errorf("the Sun at noon is drawn at %v, not to the south", at)
	}
	if !strings.Contains(p.Note, "The Sun is up") {
		t.Errorf("the note is %q", p.Note)
	}
	same(t, "the direction", p.Facts[1].Value, "South")
	enterSky(t, d, "211220260000")
	p = d.Sky()
	if !strings.HasSuffix(p.Facts[0].Value, "° below the horizon") || strings.Contains(p.Note, "Sun is up") {
		t.Errorf("at midnight the Sun is %v: %s", p.Facts[0], p.Note)
	}
}

func enterSky(t *testing.T, d desk, digits string) {
	t.Helper()
	if p, ok := d.EnterDate(typed(d.Ask(false), digits)); !ok {
		t.Fatal(p.Note)
	}
}

// The arrows move by the hour through a clock being put on; by the day and the
// month they keep the time of day. They stop at the ends of the years held.
func TestMovingTheSky(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Brook)
	big := func() string { return d.Sky().Heading.Big }
	enterSky(t, d, "280320270030")
	d.Move(1)
	same(t, "an hour on, the clocks put on", big(), "28 Mar 2027, 02:30")
	d.Stride(int(ByMonth))
	d.Move(1)
	same(t, "a month on", big(), "28 Apr 2027, 02:30")
	d.Stride(int(ByDay))
	d.Move(-1)
	same(t, "a day back", big(), "27 Apr 2027, 02:30")
	enterSky(t, d, "01011900")
	same(t, "a date alone keeps the time", big(), "1 Jan 1900, 02:30")
	if d.Sky().Heading.Earlier {
		t.Error("there is a day before the first")
	}
	d.Move(-1)
	same(t, "the first day", big(), "1 Jan 1900, 02:30")
	if _, ok := d.EnterToday(d.Ask(false)); !ok {
		t.Fatal("now is refused")
	}
	same(t, "now", big(), "25 Dec 2026, 09:00")
	for digits, note := range map[string]string{
		"300220010101": "There is no such day in the calendar.", "010118991200": "The atlas runs from 1 January 1900 to 31 December 2100.",
		"010120272400": "There is no such time of day.", "010120272360": "There is no such time of day.",
	} {
		if p, ok := d.EnterDate(typed(d.Ask(false), digits)); ok || p.Note != note {
			t.Errorf("%s: %q", digits, p.Note)
		}
	}
	same(t, "after the refusals", big(), "25 Dec 2026, 09:00")
}

// A clock that ran odd seconds beside universal time, as Oslo's 43 minutes
// before 1895 and New York's 4 hours 56 before 1883 did, shows what is entered:
// here Sao Paulo's 3 hours 6 minutes 28 seconds until 1914.
func TestAClockWithOddSeconds(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Springs)
	enterSky(t, d, "050619002115")
	same(t, "the time", d.Sky().Heading.Big, "5 Jun 1900, 21:15")
	d.Stride(int(ByDay))
	d.Move(1)
	d.Move(1)
	same(t, "two days on", d.Sky().Heading.Big, "7 Jun 1900, 21:15")
}

// The one looked at is the first above the horizon until another is chosen; with
// no place it is the Sun.
func TestLookingAtTheSky(t *testing.T) {
	t.Parallel()
	d := on(Sky)
	same(t, "with no place", d.Article(), "Sun (made up)")
	settle(t, d, testkit.Brook)
	enterSky(t, d, "210620261200")
	same(t, "at noon", d.Sky().Title, "Sun")
	same(t, "its article", d.Article(), "Sun (made up)")
	d.LookAt(sky.Jupiter)
	p := d.Sky()
	same(t, "the one chosen", p.Title, "Jupiter")
	if !strings.Contains(p.Words, "Jupiter") || d.Article() != "Jupiter (made up)" {
		t.Errorf("of Jupiter it says %q", p.Words)
	}
	d.View(1)
	d.LookAt(sky.Moon)
	if p := d.Sky(); p.Rising || p.Title != "Moon" {
		t.Errorf("a row of the table shows %s", p.Title)
	}
	// In the far south in June, with the outer planets where they start, none is up
	// while the Moon is to the north.
	d = clocked(State{Place: Place{Name: "x", Zone: "UTC", Lat: -89}}, func() time.Time { return time.Date(1900, 6, 10, 0, 0, 0, 0, time.UTC) })
	d.Show(Sky)
	for range 30 {
		if len(d.Sky().Bodies) == 0 {
			same(t, "with none up", d.Sky().Title, "Sun")
			return
		}
		d.Stride(int(ByDay))
		d.Move(1)
	}
	t.Error("something is always up")
}

// FR-165: what rises and sets when, in local time; the Sun in the far north in
// June does not set.
func TestRisingAndSetting(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Brook)
	d.View(1)
	enterSky(t, d, "21032027")
	p := d.Sky()
	if !p.Rising || len(p.Rows) != int(sky.Bodies) || p.Heading.Big != "21 Mar 2027" || !p.Views[1].On {
		t.Fatalf("the page is %+v", p.Heading)
	}
	sun := p.Rows[sky.Sun]
	if sun.Always != "" || len(sun.Rises) != 5 || len(sun.Sets) != 5 || sun.Rises >= sun.Sets {
		t.Errorf("the Sun's row is %+v", sun)
	}
	if len(p.Night) != 2 || p.Night[0].From != 0 || p.Night[0].To != sun.Up[0].From || p.Night[1] != (sky.Span{From: sun.Up[0].To, To: 1}) {
		t.Errorf("the night is %v", p.Night)
	}
	if len(p.Hours) != 5 || p.Hours[0] != (SkyHour{0, "00:00"}) || p.Hours[2] != (SkyHour{0.5, "12:00"}) || p.Hours[4] != (SkyHour{1, "24:00"}) {
		t.Errorf("the hours are %v", p.Hours)
	}
	d.Stride(int(ByMonth)) // which this page does not go by
	d.Move(1)
	same(t, "the next day", d.Sky().Heading.Big, "22 Mar 2027")
	d.View(0)
	facts := values(d.Sky().Facts)
	if !strings.Contains(facts, "Rises: ") || !strings.Contains(facts, "Sets: ") {
		t.Errorf("the figures are %s", facts)
	}

	north := settled(t, testkit.Northend)
	north.View(1)
	enterSky(t, north, "21062027")
	p = north.Sky()
	if sun := p.Rows[sky.Sun]; sun.Always != "up all day" || len(p.Night) != 0 {
		t.Errorf("in June the Sun is %+v with nights %v", sun, p.Night)
	}
	north.LookAt(sky.Sun)
	if facts := values(north.Sky().Facts); !strings.HasSuffix(facts, "This day: up all day") {
		t.Errorf("the figures are %s", facts)
	}
	north.View(1)
	enterSky(t, north, "21122027")
	p = north.Sky()
	if sun := p.Rows[sky.Sun]; sun.Always != "not up all day" || len(p.Night) != 1 || p.Night[0] != (sky.Span{From: 0, To: 1}) {
		t.Errorf("in December the Sun is %+v with nights %v", sun, p.Night)
	}
}

// Over a year every planet rises twice on one day and the Moon misses days.
func TestDaysOutOfTheOrdinary(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Brook)
	d.View(1)
	enterSky(t, d, "01012027")
	twice, none := 0, 0
	for range 366 {
		for _, r := range d.Sky().Rows {
			if strings.Contains(r.Rises, ", ") {
				twice++
			}
			if r.Rises == "none" || r.Sets == "none" {
				none++
			}
		}
		d.Move(1)
	}
	if twice < 5 || none < 20 {
		t.Errorf("%d rise twice, %d not at all", twice, none)
	}
}

// Where the clocks are put on at midnight, the day starts at 1.
func TestADayWithoutAMidnight(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Springs)
	d.View(1)
	enterSky(t, d, "15102017")
	p := d.Sky()
	same(t, "the day", p.Heading.Big, "15 Oct 2017")
	if p.Hours[0].Along != 0 || math.Abs(p.Hours[1].Along-5.0/23) > 1e-9 || p.Hours[4].Along != 1 {
		t.Errorf("a day of 23 hours is marked at %v", p.Hours)
	}
}

// FR-006: a bookmark keeps the moment it was made at and names no place; one that
// cannot be is put right.
func TestKeepingTheSky(t *testing.T) {
	t.Parallel()
	d := settled(t, testkit.Brook)
	d.LookAt(sky.Moon)
	d.Keep()
	d.View(1)
	d.Keep()
	marks := append(slices.Clone(d.kept.State.Bookmarks), Page{Subject: Sky, Sky: SkyAt{Minute: -5, Step: 9, Body: 99}})
	later := func() time.Time { return testkit.Now().Add(5 * time.Hour) }
	again := clocked(State{Bookmarks: marks, Place: d.kept.State.Place}, later)
	rows, _ := again.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	if want := []string{"Rise and set, 25 December 2026", "25 December 2026, 09:00", "25 December 2026, 14:00"}; !slices.Equal(names, want) {
		t.Errorf("the bookmarks are %q", names)
	}
	again.Return(1)
	p := again.Sky()
	if p.Title != "Moon" || p.Heading.Big != "25 Dec 2026, 09:00" {
		t.Errorf("it shows %s at %s", p.Title, p.Heading.Big)
	}
	// Without a place its time is universal time.
	same(t, "with no place", func() string { r, _ := opened(State{Bookmarks: marks}).Bookmarks(); return r[1].Name }(), "25 December 2026, 09:00 UT")
}

// A tablet whose clock is out of the years held opens on a day that is not.
func TestASkyOutOfTheYearsHeld(t *testing.T) {
	t.Parallel()
	d := clocked(State{}, func() time.Time { return testkit.Now().AddDate(900, 0, 0) })
	d.Show(Sky)
	settle(t, d, testkit.Brook)
	same(t, "the time", d.Sky().Heading.Big, "1 Jan 2000, 00:00")
}

// FR-182: an eclipse says whether what is eclipsed is up at the place; of the Moon
// at noon it is not.
func TestAnEclipseFromThePlace(t *testing.T) {
	t.Parallel()
	d := on(Eclipses)
	here := func(i int) string {
		d.Look(i)
		p, _ := d.EclipseShown()
		return p.Here
	}
	same(t, "with no place", here(sunWhole), "")
	settle(t, d, testkit.Brook)
	const ends = " when it is greatest. This does not say how much is covered there."
	if got := here(sunWhole); !strings.HasPrefix(got, "At "+testkit.Brook+" the Sun is ") || !strings.HasSuffix(got, "° above the horizon"+ends) {
		t.Errorf("the Sun at 10:07 in January: %q", got)
	}
	if got := here(sunRing); got != "At "+testkit.Brook+" the Sun is below the horizon"+ends {
		t.Errorf("the Sun at midnight: %q", got)
	}
	if got := here(moonHalf); !strings.Contains(got, " the Moon is ") {
		t.Errorf("the Moon: %q", got)
	}
}
