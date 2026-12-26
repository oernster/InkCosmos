package testkit

import "inkcosmos/internal/domain/lives"

// life is a made-up track with a point at each stage and one between.
func life(mass float64, kind lives.Kind, at map[lives.Mark]lives.Point) lives.Track {
	t := lives.Track{Mass: mass, Kind: kind}
	for m := range lives.Marks {
		if p, ok := at[m]; ok {
			t.Points = append(t.Points, p)
			t.Stages = append(t.Stages, lives.Stage{Mark: m, Age: p.Age})
		}
	}
	return t
}

// Lives are made-up lives of stars of 0.2, 1, 5 and 40 Suns; the one of 1 has
// the Sun's own light, heat and width at the Sun's age.
func Lives() *lives.Tracks {
	return lives.New([]lives.Track{
		life(0.2, lives.Small, map[lives.Mark]lives.Point{
			lives.Settled: {Age: 4e9, Mass: 0.2, Light: 0.01, Surface: 3600, Width: 0.2}, lives.Halfway: {Age: 5e11, Mass: 0.2, Light: 0.02, Surface: 3900, Width: 0.25},
			lives.Spent: {Age: 9e11, Mass: 0.2, Light: 0.06, Surface: 5000, Width: 0.3}, lives.Brightest: {Age: 9.8e11, Mass: 0.2, Light: 8, Surface: 4800, Width: 5},
			lives.Helium: {Age: 1e12, Mass: 0.2, Light: 0.0001, Surface: 3100, Width: 0.02},
		}),
		life(1, lives.Middling, map[lives.Mark]lives.Point{
			lives.Settled: {Age: 6e7, Mass: 1, Light: 0.7, Surface: 5600, Width: 0.9}, lives.Halfway: {Age: lives.Sun.Age - 1, Mass: 1, Light: 1, Surface: 5772, Width: 1},
			lives.Spent: {Age: 9e9, Mass: 1, Light: 1.7, Surface: 5750, Width: 1.3}, lives.Climbing: {Age: 1.1e10, Mass: 1, Light: 40, Surface: 4500, Width: 10},
			lives.Brightest: {Age: 1.2e10, Mass: 0.95, Light: 2500, Surface: 3100, Width: 170}, lives.Helium: {Age: 1.21e10, Mass: 0.95, Light: 50, Surface: 4600, Width: 11},
			lives.Burnt: {Age: 1.22e10, Mass: 0.95, Light: 120, Surface: 4300, Width: 20}, lives.Shells: {Age: 1.23e10, Mass: 0.9, Light: 480, Surface: 3700, Width: 52},
			lives.Last: {Age: 1.24e10, Mass: 0.6, Light: 1800, Surface: 3200, Width: 130},
		}),
		life(5, lives.Middling, map[lives.Mark]lives.Point{
			lives.Settled: {Age: 1e6, Mass: 5, Light: 570, Surface: 17300, Width: 2.7}, lives.Spent: {Age: 9e7, Mass: 5, Light: 1600, Surface: 14000, Width: 6.7},
			lives.Brightest: {Age: 9.5e7, Mass: 5, Light: 2800, Surface: 4000, Width: 110}, lives.Last: {Age: 1.1e8, Mass: 1, Light: 22000, Surface: 3300, Width: 440},
		}),
		life(40, lives.Great, map[lives.Mark]lives.Point{
			lives.Settled: {Age: 4e4, Mass: 40, Light: 2.3e5, Surface: 43000, Width: 8}, lives.Spent: {Age: 4.6e6, Mass: 35, Light: 4.9e5, Surface: 13000, Width: 140},
			lives.Climbing: {Age: 4.7e6, Mass: 34, Light: 5.4e5, Surface: 5000, Width: 980}, lives.Brightest: {Age: 4.8e6, Mass: 33, Light: 5.7e5, Surface: 4900, Width: 1000},
			lives.Helium: {Age: 4.9e6, Mass: 25, Light: 7e5, Surface: 5900, Width: 800}, lives.Burnt: {Age: 5.2e6, Mass: 15, Light: 5e5, Surface: 160000, Width: 0.9},
			lives.Shells: {Age: 5.3e6, Mass: 14, Light: 7e5, Surface: 250000, Width: 0.4},
		}),
	})
}
