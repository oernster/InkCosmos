package application

// Subject is a part of the atlas with a page of its own. What is kept has its
// number, so a new one goes at the end.
type Subject int

const (
	// Front is the front page, which is no subject.
	Front Subject = iota
	History
	Solar
	Exoplanets
	Nebulae
	Kinds
	Lives
	Nearby
	Future
	Eclipses
	Galaxies
	Sky
	subjects
)

// Subjects are those with a tile on the front page (FR-001).
var Subjects = []Subject{History, Solar, Exoplanets, Nearby, Kinds, Lives, Nebulae, Galaxies, Future, Sky, Eclipses}

// Page is what is showing with where every subject was left since the atlas
// opened. A bookmark is one with its own subject's place alone.
type Page struct {
	Subject    Subject
	History    HistoryAt
	Solar      SolarAt
	Exoplanets ExoplanetsAt
	Nebulae    GalleryAt
	Kinds      KindsAt
	Lives      LivesAt
	Nearby     NearbyAt
	Future     FutureAt
	Eclipses   EclipsesAt
	Galaxies   GalaxiesAt
	Sky        SkyAt
}

// alone is p with nothing of the subjects not showing.
func (p Page) alone() Page {
	one := Page{Subject: p.Subject}
	switch p.Subject {
	case History:
		one.History = p.History
	case Solar:
		one.Solar = p.Solar
	case Exoplanets:
		one.Exoplanets = p.Exoplanets
		one.Exoplanets.From = 0
	case Nebulae:
		one.Nebulae = p.Nebulae
	case Kinds:
		one.Kinds = p.Kinds
	case Lives:
		one.Lives = p.Lives
	case Nearby:
		one.Nearby = p.Nearby
	case Future:
		one.Future = p.Future
	case Eclipses:
		one.Eclipses = p.Eclipses
	case Galaxies:
		one.Galaxies = p.Galaxies.alone()
	case Sky:
		one.Sky = p.Sky
	}
	return one
}

// usable is p with whatever does not hold replaced by where its subject opens
// the first time.
func (d *Desk) usable(p Page) Page {
	p.History, p.Solar, p.Exoplanets = d.usableHistory(p.History), d.usableSolar(p.Solar), d.usableExoplanets(p.Exoplanets)
	p.Nebulae, p.Kinds = usableGallery(p.Nebulae, d.Sources.Nebulae), d.usableKinds(p.Kinds)
	p.Lives, p.Nearby = d.usableLives(p.Lives), d.usableNearby(p.Nearby)
	p.Future, p.Eclipses = d.usableFuture(p.Future), d.usableEclipses(p.Eclipses)
	p.Galaxies, p.Sky = d.usableGalaxies(p.Galaxies), d.usableSky(p.Sky)
	return p
}

// Return shows the bookmark in place i.
func (d *Desk) Return(i int) {
	m := d.marks[i]
	d.page.Subject = m.Subject
	switch m.Subject {
	case History:
		d.page.History = m.History
	case Solar:
		d.page.Solar = m.Solar
	case Exoplanets:
		d.page.Exoplanets = m.Exoplanets
	case Nebulae:
		d.page.Nebulae = m.Nebulae
	case Kinds:
		d.page.Kinds = m.Kinds
	case Lives:
		d.page.Lives = m.Lives
	case Nearby:
		d.page.Nearby = m.Nearby
	case Future:
		d.page.Future = m.Future
	case Eclipses:
		d.page.Eclipses = m.Eclipses
	case Galaxies:
		d.page.Galaxies = d.usableGalaxies(m.Galaxies)
	case Sky:
		d.page.Sky = m.Sky
	}
}
