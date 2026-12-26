package packed

import (
	"math"
	"testing"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/lives"
	"inkcosmos/internal/domain/stars"
)

// FR-080 and FR-082: every track built in and the Sun's own against the Sun.
func TestTheTracksBuiltIn(t *testing.T) {
	t.Parallel()
	const masses, inWidth, inLight = 85, 0.01, 0.02
	all := loaded(t).Tracks
	if len(all.All) != masses {
		t.Errorf("%d masses", len(all.All))
	}
	if least, most := all.All[0].Mass, all.All[masses-1].Mass; least != 0.1 || math.Round(most) != 300 {
		t.Errorf("from %v to %v Suns", least, most)
	}
	sun := all.All[all.Nearest(1)]
	p, state := sun.At(lives.Sun.Age)
	if state != lives.Alive || math.Abs(p.Width-1) > inWidth || math.Abs(p.Light-1) > inLight {
		t.Errorf("the model's Sun is %+v", p)
	}
	if first := sun.Begins(); math.Round(first/1e6) != 63 {
		t.Errorf("the Sun's track starts at %v", first)
	}
	today := 0
	for i, one := range all.All {
		if i > 0 && one.Mass <= all.All[i-1].Mass {
			t.Errorf("%v Suns after %v", one.Mass, all.All[i-1].Mass)
		}
		for j, s := range one.Stages {
			if j > 0 && s.Age <= one.Stages[j-1].Age {
				t.Errorf("%v Suns: stage %d is no later", one.Mass, j)
			}
			if s.Mark == lives.Today {
				today++
			}
		}
		if one.Stages[0].Age != one.Begins() || one.Stages[len(one.Stages)-1].Age != one.Ends() {
			t.Errorf("%v Suns: the stages do not reach the ends", one.Mass)
		}
	}
	if today != 1 {
		t.Errorf("%d tracks are the Sun's", today)
	}
}

// FR-084: what the pages call the stages holds for every star that has them: the
// small end as white dwarfs, the others do not; none of the middling becomes a
// red giant while hot; a star of 5 Suns has ended at 1 billion years (FR-085).
func TestWhatTheStagesAreCalled(t *testing.T) {
	t.Parallel()
	const (
		dwarf    = 0.05 // widths of the Sun
		giant    = 10
		billion  = 1e9
		suns     = 5
		hotStars = 5400
	)
	all := loaded(t).Tracks
	for _, one := range all.All {
		end, _ := one.At(one.Ends())
		if small := end.Width < dwarf; small != (one.Kind == lives.Small) {
			t.Errorf("%v Suns of kind %d end %v wide", one.Mass, one.Kind, end.Width)
		}
		for _, s := range one.Stages {
			p, _ := one.At(s.Age)
			class := stars.ClassOf(p.Surface)
			switch {
			case s.Mark == lives.Climbing && one.Kind == lives.Middling:
				if p.Surface > hotStars || !one.Suns() && one.Mass > 1 && class < stars.G {
					t.Errorf("%v Suns become a red giant at %v K", one.Mass, p.Surface)
				}
			case s.Mark == lives.Climbing && one.Kind == lives.Great:
				if p.Width < giant*giant {
					t.Errorf("%v Suns swell to %v", one.Mass, p.Width)
				}
			case s.Mark == lives.Brightest && one.Kind == lives.Small:
				if next, _ := one.At(one.Ends()); next.Light >= p.Light || next.Surface >= p.Surface && next.Width >= p.Width {
					t.Errorf("%v Suns do not cool down", one.Mass)
				}
			}
		}
	}
	if _, state := all.All[all.Nearest(suns)].At(billion); state != lives.Ended {
		t.Error("a star of 5 Suns still has a track")
	}
}

// Every passage a page may ask for is in the book.
func TestTheWordsOfALife(t *testing.T) {
	t.Parallel()
	book := loaded(t).Book.Lives
	for _, key := range application.ToldLives {
		if p := book[key]; p.Text() == "" || p.Revision == 0 {
			t.Errorf("nothing is said of %s", key)
		}
	}
	if len(book) != len(application.ToldLives) {
		t.Errorf("%d passages", len(book))
	}
}

func TestTracksAreReadAsPacked(t *testing.T) {
	t.Parallel()
	one := lives.Track{Mass: 2.5, Kind: lives.Great,
		Points: []lives.Point{{Age: 10.25, Mass: 2.5, Light: 100, Surface: 10000, Width: 0.1}, {Age: 3e9, Mass: 1.25, Light: 0.01, Surface: 1000, Width: 1}},
		Stages: []lives.Stage{{Mark: lives.Settled, Age: 10.25}, {Mark: lives.Last, Age: 3e9}},
	}
	file, err := EncodeTracks([]lives.Track{one})
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeTracks(file)
	if err != nil {
		t.Fatal(err)
	}
	back := got.All[0]
	if back.Mass != one.Mass || back.Kind != one.Kind || len(back.Points) != 2 || back.Points[1] != one.Points[1] || back.Stages[1] != one.Stages[1] {
		t.Errorf("%+v", back)
	}
	packs := func(all ...lives.Track) []byte {
		file, err := EncodeTracks(all)
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	backwards := one
	backwards.Points = []lives.Point{one.Points[1], one.Points[0]}
	bare := lives.Track{Mass: 1}
	var over packing.Writer
	over.Count(1)
	tooMany, err := over.Packed(tracksMagic)
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{
		"nothing": nil, "no star": packs(), "a star growing younger": packs(backwards), "a star with no life": packs(bare), "cut short": file[:len(file)/2], "a count alone": tooMany,
	} {
		if _, err := DecodeTracks(file); err == nil {
			t.Errorf("%s is read", name)
		}
	}
}
