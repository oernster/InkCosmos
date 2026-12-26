package application_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	commonkit "remarkablepro-common/testkit"

	. "inkcosmos/internal/application"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/testkit"
)

var errFull = errors.New("the disk is full")

type desk struct {
	*Desk
	kept *testkit.Kept
	log  *commonkit.Log
}

// opened is the desk over the made-up universe, with st kept from before.
func opened(st State) desk { return clocked(st, testkit.Now) }

// clocked is opened with the tablet's clock at now.
func clocked(st State, now func() time.Time) desk {
	return over(testkit.Sources(), st, now)
}

// over is clocked over other sources.
func over(from Sources, st State, now func() time.Time) desk {
	d := desk{kept: &testkit.Kept{State: st}, log: &commonkit.Log{}}
	d.Desk = Open(from, Ports{Store: d.kept, Log: d.log, Now: now, Zone: time.LoadLocation})
	return d
}

// on is a desk opened the first time with a subject showing.
func on(s Subject) desk {
	d := opened(State{})
	d.Show(s)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-009: every start shows the front page and each subject as it first shows;
// until it is closed a subject is shown again as it was left.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(State{})
	same(t, "the first page", d.Subject(), Front)
	d.Show(Solar)
	d.Choose(planets.Mars)
	p := AskDate(false)
	for _, digit := range []string{"2", "0", "0", "7", "1", "9", "6", "9"} {
		p = p.Typed(digit)
	}
	if _, ok := d.EnterDate(p); !ok {
		t.Fatal("the date is refused")
	}
	d.Show(History)
	d.Move(-1)
	d.Show(Solar)
	page := d.Solar()
	same(t, "the date", page.Maps[0].Date, "20 July 1969")
	same(t, "the planet", page.Title, "Mars")
	again := opened(d.kept.State)
	same(t, "the page after a restart", again.Subject(), Front)
	same(t, "the date after it", again.Solar().Maps[0].Date, "25 December 2026")
	same(t, "the planet after it", again.Solar().Title, "Earth")
	same(t, "the time after it", again.History().Heading.Big, "Today")
}

// A state that cannot be read or holds what cannot be shown, starts afresh.
func TestAStateThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	kept, log := &testkit.Kept{Err: errFull}, &commonkit.Log{}
	d := Open(testkit.Sources(), Ports{Store: kept, Log: log, Now: testkit.Now})
	if d.Subject() != Front || !log.Says("the bookmarks and the place: "+errFull.Error()) {
		t.Errorf("an unreadable state shows %v", d.Subject())
	}
	held := planets.Date{Year: 2000, Month: 2, Day: 3}
	bad := opened(State{Bookmarks: []Page{
		{Subject: 99}, {Subject: Front}, {Subject: Exoplanets},
		{Subject: History, History: HistoryAt{Time: 5e12}},
		{Subject: Solar, Solar: SolarAt{Date: held, Also: planets.Date{Year: 1500, Month: 1, Day: 1}, View: 9, Planet: -1, Step: 9}},
		{Subject: Exoplanets, Exoplanets: ExoplanetsAt{Year: 2004, From: -5, Planet: "Nowhere b"}},
		{Subject: History, History: HistoryAt{Time: 1e6, Also: 5e12}},
	}})
	rows, _ := bad.Bookmarks()
	if len(rows) != 5 || rows[0].Name != "Found by 2005" {
		t.Fatalf("the bookmarks are %v", rows)
	}
	bad.Return(1)
	same(t, "the time", bad.History().Heading.Big, "Today")
	bad.Return(2)
	s := bad.Solar()
	same(t, "the date", s.Maps[0].Date, "3 February 2000")
	if len(s.Maps) != 1 || s.Title != "Earth" || !s.Views[0].On || s.Step != planets.Month {
		t.Errorf("the Solar System is %d maps of %s", len(s.Maps), s.Title)
	}
	bad.Return(3)
	if _, ok := bad.Looking(); ok || bad.Exoplanets().From != 0 {
		t.Error("a planet that is not in the catalogue is looked at")
	}
	bad.Return(4)
	same(t, "the times", len(bad.History().Marks), 1)
}

// FR-006: bookmarks are listed the latest first, are there after a restart,
// each show their page and can be removed; the front page is not one to keep.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened(State{})
	if rows, keeps := d.Bookmarks(); len(rows) != 0 || keeps {
		t.Error("the front page can be kept")
	}
	d.Show(History)
	d.Move(-1)
	same(t, "keeping", d.Keep(), NoteKept)
	d.Along(0.5, 0)
	between := d.History().Heading.Big
	d.Keep()
	enter(t, d, "2", millions)
	d.Keep()
	d.Show(Solar)
	d.Keep()
	p, _ := d.EnterToday(AskDate(true))
	same(t, "the same day", p.Note, "25 December 2026 is already showing.")
	d.Move(1)
	d.EnterToday(AskDate(true))
	d.Keep()
	d.Show(Exoplanets)
	d.Keep()
	d.Only(Answer(d.Filter(), 0, 1))
	d.Keep()
	d.Look(0)
	d.Keep()
	d.Keep() // twice is once

	again := opened(d.kept.State)
	rows, keeps := again.Bookmarks()
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
		if !r.Removable || r.Under == "" {
			t.Errorf("%s has no cross or no subject", r.Name)
		}
	}
	want := []string{
		testkit.Near, "Found by 2005, some only", "Found by 2005", "25 Jan 2027 with 25 Dec 2026", "Earth, 25 December 2026",
		between + " with 2 million years", between, "Dark energy takes over",
	}
	if keeps || !slices.Equal(names, want) {
		t.Errorf("the bookmarks are %q", names)
	}
	again.Return(0)
	if c, ok := again.Looking(); !ok || c.Name != testkit.Near {
		t.Error("a planet's bookmark does not show it")
	}
	again.Return(3)
	same(t, "the two dates", len(again.Solar().Maps), 2)
	again.Return(7)
	same(t, "the event", again.History().Title, "Dark energy takes over")
	same(t, "removing", again.Drop(0), "")
	if rows, _ := again.Bookmarks(); len(rows) != len(want)-1 || rows[0].Name != want[1] {
		t.Error("the bookmark is still there")
	}
}

// FR-007: a bookmark that cannot be saved is said so and is not listed.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := on(History)
	d.Keep()
	d.kept.Err = errFull
	same(t, "keeping", d.Keep(), NoteNotKept)
	same(t, "removing", d.Drop(0), NoteNotKept)
	if rows, _ := d.Bookmarks(); len(rows) != 1 {
		t.Errorf("%d bookmarks", len(rows))
	}
	if !d.log.Says(errFull.Error()) {
		t.Error("the reason is not in the log")
	}
}

// FR-004: every source is on the pages of the subjects it is used for alone; the front page has all of them. FR-003: each credit names
// the same ones.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	said := func(s Subject) string {
		var out []string
		for _, b := range on(s).Figures().Body {
			out = append(out, b.Text)
		}
		return strings.Join(out, "\n")
	}
	all := said(Front)
	for source, want := range map[string][]Subject{
		"Planck 2018": {History, Future, Galaxies}, "DESI": {Galaxies}, "DE440": {Solar, Sky}, "NASA Exoplanet Archive": {Exoplanets}, "Wikimedia Commons": {Nebulae, Galaxies}, "HYG": {Kinds, Nearby, Sky}, "GeoNames": {Sky}, "METISSE": {Lives},
		"Espenak": {Eclipses}, "Wikipedia": {History, Solar, Nearby, Kinds, Lives, Nebulae, Future, Galaxies, Sky},
	} {
		if !strings.Contains(all, source) {
			t.Errorf("the front page's figures leave out %s", source)
		}
		for _, s := range Subjects {
			has := slices.Contains(want, s)
			if strings.Contains(said(s), source) != has {
				t.Errorf("%s: the figures name %s: %v", s, source, !has)
			}
			// The galaxies' map has no photograph; the cities are credited where they are listed.
			has = has && (s != Galaxies || source != "Wikimedia Commons") && source != "GeoNames"
			if strings.Contains(on(s).Credit(), source) != has {
				t.Errorf("%s: the credit names %s: %v", s, source, !has)
			}
		}
	}
	rising := on(Sky)
	rising.View(1)
	if c := rising.Credit(); !strings.Contains(c, "level horizon") || strings.Contains(c, "HYG") {
		t.Errorf("rising and setting are credited as %q", c)
	}
	same(t, "the front page's credit", on(Front).Credit(), "")
	same(t, "the credit", on(Exoplanets).Credit(), "Data: NASA Exoplanet Archive, 8 confirmed planets, 1 January 2006.")
}

// FR-001 and FR-002: every subject has a name and a word for its kind.
func TestEverySubjectIsNamed(t *testing.T) {
	t.Parallel()
	kinds := map[Subject]string{History: "Modelled", Solar: "Calculated", Exoplanets: "Catalogue", Nearby: "Catalogue", Kinds: "Catalogue", Lives: "Modelled", Nebulae: "Photographs", Future: "Modelled", Eclipses: "Calculated", Galaxies: "Catalogue", Sky: "Calculated"}
	for _, s := range Subjects {
		if s.String() == "" || s.Kind() != kinds[s] {
			t.Errorf("subject %d is %q, %q", s, s, s.Kind())
		}
	}
}

// FR-012: what can be read about is what is showing.
func TestTheArticle(t *testing.T) {
	t.Parallel()
	d := on(History)
	d.Move(-1)
	same(t, "the history's", d.Article(), "Dark energy takes over (made up)")
	d.Show(Solar)
	d.Choose(planets.Venus)
	same(t, "the planet's", d.Article(), "Venus (made up)")
	d.Show(Exoplanets)
	same(t, "a list's", d.Article(), "")
}

// A tablet whose clock is out of the years held opens on a day that is not.
func TestAClockOutOfTheYearsHeld(t *testing.T) {
	t.Parallel()
	d := Open(testkit.Sources(), Ports{Store: &testkit.Kept{}, Log: &commonkit.Log{}, Now: func() time.Time { return testkit.Now().AddDate(900, 0, 0) }})
	same(t, "the day", d.Solar().Maps[0].Date, "1 January 2000")
}
