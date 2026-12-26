package application

import (
	"cmp"
	"math"
	"slices"

	"inkcosmos/internal/domain/stars"
)

// naming is which of its stars a map names (FR-106).
type naming int

const (
	everyStar   naming = iota // each of them
	whatFits                  // those there is room for, the best known first
	theToldOnly               // the one told about
)

// reach is a distance the map may go out to, in light years, with its rings and
// the least light, in Suns, of a star drawn on it (FR-100). zoom is how many
// times larger it can be drawn, 0 where it cannot (FR-108).
type reach struct {
	far, least float64
	rings      []float64
	names      naming
	zoom       float64
}

var reaches = []reach{
	{far: 15, rings: []float64{5, 10, 15}},
	{far: 30, rings: []float64{10, 20, 30}, names: whatFits, zoom: 4},
	{far: stars.Near, rings: []float64{20, 40, 60, 80}, least: 0.1, names: theToldOnly},
}

// MapStar is a star on the map: how far right of its middle and below it in
// parts of the map's radius. Size is 0 for a dim one to 2 for a bright one; -1 for
// a companion whose light is not listed, so that its main star shows round it.
type MapStar struct {
	Across, Down float64
	Size         int
	Sort         stars.Sort
	Name         string
}

// MapName is a name on the map, in lines where stars that stand together do not
// share one. Stars are their places among the map's. First is one that must be on
// the map; Told is that of the star told about.
type MapName struct {
	Lines       []string
	Stars       []int
	First, Told bool
}

// frame is how a map is drawn: what is at its middle, right of Sol and below it
// in parts of its reach, with how many times larger it is than the whole.
type frame struct{ far, x, y, larger float64 }

// on is where a place in space is on the map, seen from north of the Galaxy's
// plane with its middle at the top.
func (f frame) on(at stars.Vec) (right, down float64) {
	return (-at[1]/f.far - f.x) * f.larger, (-at[0]/f.far - f.y) * f.larger
}

// frame is that of the map shown: a zoomed one is about the star told of, else
// about Sol when that is not on it.
func (d *Desk) frame(at NearbyAt) frame {
	f := frame{far: reaches[at.Far].far, larger: 1}
	if !at.Zoomed {
		return f
	}
	if i, _ := d.Stars.Named(at.Star); d.absent(d.Stars.All[i], at) == "" {
		where, _, _ := d.Stars.All[i].After(at.years())
		f.x, f.y = f.on(where)
	}
	f.larger = reaches[at.Far].zoom
	return f
}

// Zoom draws the map larger about the star told of or whole again (FR-108).
func (d *Desk) Zoom(in bool) {
	at := &d.page.Nearby
	at.Zoomed = in
	*at = d.usableNearby(*at)
}

// drawMap puts the stars and their names on the page.
func (d *Desk) drawMap(p *NearbyPage, at NearbyAt, m mapped) {
	r, f := reaches[at.Far], d.frame(at)
	p.Reach, p.Rings, p.Larger = r.far, r.rings, f.larger
	p.SolAcross, p.SolDown = f.on(stars.Vec{})
	p.Zooms, p.Zoomed, p.EveryName = r.zoom > 0, at.Zoomed, r.names == everyStar || at.Zoomed
	counts := [stars.Sorts]int{}
	for _, sp := range m.spots {
		s := d.Stars.All[sp.i]
		one := MapStar{Name: s.Name}
		one.Across, one.Down = f.on(sp.at)
		one.Sort, _ = s.Sort()
		counts[one.Sort]++
		if s.Light >= dim {
			one.Size++
		}
		if s.Main != "" && !s.Lit() {
			one.Size--
		}
		if s.Light >= bright {
			one.Size++
		}
		p.Stars = append(p.Stars, one)
		if s.Name == at.Star {
			p.Chosen = &one
		}
	}
	for _, sort := range d.Stars.Sorts() {
		p.Key = append(p.Key, SortCount{sort, Count(counts[sort])})
	}
	p.Names = d.mapNames(*p, at, m)
	if r.names == theToldOnly {
		p.Names = slices.DeleteFunc(p.Names, func(n MapName) bool { return !n.Told })
	}
}

// mapNames are the names of the stars drawn, the one told about before those of
// the landmarks and then the nearest first (FR-106).
func (d *Desk) mapNames(p NearbyPage, at NearbyAt, m mapped) (out []MapName) {
	const together = 0.1 // of the map's radius: as far apart as stars with one name are drawn
	order := make([]int, len(m.spots))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(m.spots[a].at.Long(), m.spots[b].at.Long()) })
	of := func(i int) stars.Star { return d.Stars.All[m.spots[i].i] }
	bySystem := map[string][]int{}
	for _, i := range order {
		system := of(i).System()
		placed := false
		for _, n := range bySystem[system] {
			first := p.Stars[out[n].Stars[0]]
			if math.Hypot(first.Across-p.Stars[i].Across, first.Down-p.Stars[i].Down) <= together {
				out[n].Stars, placed = append(out[n].Stars, i), true
				break
			}
		}
		if !placed {
			bySystem[system] = append(bySystem[system], len(out))
			out = append(out, MapName{Stars: []int{i}})
		}
	}
	rank := func(n MapName) int {
		if n.Told {
			return -1
		}
		best := len(stars.Landmarks)
		for _, i := range n.Stars {
			if at := slices.Index(stars.Landmarks, of(i).Name); at >= 0 {
				best = min(best, at)
			}
		}
		return best
	}
	for i := range out {
		n := &out[i]
		slices.SortStableFunc(n.Stars, func(a, b int) int { return cmp.Compare(of(a).Name, of(b).Name) })
		var all []stars.Star
		for _, j := range n.Stars {
			all = append(all, of(j))
			n.Told = n.Told || of(j).Name == at.Star
		}
		n.Lines = stars.Lines(all, !p.EveryName)
	}
	slices.SortStableFunc(out, func(a, b MapName) int { return cmp.Compare(rank(a), rank(b)) })
	for i := range out {
		out[i].First = rank(out[i]) <= 0
	}
	return out
}

// Touched are the places in the catalogue of the stars on the map within near of
// a point of it, all in parts of the map's radius, the nearest to it first
// (FR-102).
func (d *Desk) Touched(right, down, near float64) (out []int) {
	at := d.page.Nearby
	f, off := d.frame(at), map[int]float64{}
	for _, s := range d.mapped(at).spots {
		x, y := f.on(s.at)
		if o := math.Hypot(x-right, y-down); o <= near {
			off[s.i] = o
			out = append(out, s.i)
		}
	}
	slices.SortStableFunc(out, func(a, b int) int { return cmp.Compare(off[a], off[b]) })
	return out
}
