# InkCosmos: Requirements

Appendix C will name the test behind each requirement as each is built.

## 1. Introduction

### 1.1 Purpose

An atlas of the universe for the reMarkable Paper Pro. It lets the reader move
through time and distance, from the first hour after the Big Bang to the far
future and from the planets to the galaxies; it always says whether what it
shows was observed, calculated or modelled. The figures are built in, so they
need no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Eleven subjects, in three phases. **All three phases are in scope.** Each phase
ends in a release and the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Cosmic history, Solar System, Exoplanets |
| 2 | 1.1.0 | Life of a star, Nearby stars, Nebulae, Kinds of star |
| 3 | 1.2.0 | Galaxies with quasars and supermassive black holes, Far future, Sky from here, Eclipses |

Won't this time:

- Moons of other planets, Pluto's Charon aside; comets, spacecraft and any single
  asteroid.
- Constellation figures, until a source for them is checked as the others were.
- Photographs of anything but nebulae, stars and galaxies; a map of the cosmic
  microwave background.
- The path of an eclipse drawn on a map.
- Star models of other compositions or of rotating stars.
- Downloads of newer data: newer data comes with a new version of the app.

Out of scope (decided, not deferred):

- Positions outside the years the source covers or a value the source lacks.
- Any claim that a planet could hold life.
- Text written or summarised by AI.
- Finding the reader's position by network, GPS or any means but their own entry.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One of the eleven parts of the atlas |
| Kind | What stands behind a figure: Catalogue (observed and listed), Calculated (from known motion), Modelled (from a physical model), Hypothetical (from a theory not confirmed) or Photographs |
| Model | The flat ΛCDM model of the universe with the Planck 2018 figures |
| Epoch | A named stretch of cosmic history, with its start and end |
| Redshift | How much light has been stretched by expansion since it left |
| Sol | The star we call the Sun, as the atlas names it (FR-014); this document says the Sun |
| au | The mean distance of the Earth from the Sun, 149,597,870.7 km |
| Parsec (pc) | 3.26156 light years |
| Track | One model star's changes from its birth to where its model stops |
| Place | A latitude, a longitude and a time zone, chosen by the reader |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Planck 2018 results VI: <https://arxiv.org/abs/1807.06209>
- JPL DE440: <https://ssd.jpl.nasa.gov/doc/de440_de441.html>; JPL Horizons:
  <https://ssd-api.jpl.nasa.gov/doc/horizons.html>
- NASA Exoplanet Archive: <https://exoplanetarchive.ipac.caltech.edu>
- Sample MESA tracks for METISSE: <https://doi.org/10.5281/zenodo.17513335>
- HYG star database, version 4.4: <https://codeberg.org/astronexus/hyg>
- Wikipedia's List of nearest stars, revision 1389954839:
  <https://en.wikipedia.org/w/index.php?oldid=1389954839>
- DESI Data Release 1: <https://data.desi.lbl.gov/doc/releases/dr1/>
- NASA eclipse pages: <https://eclipse.gsfc.nasa.gov>
- GeoNames: <https://www.geonames.org>
- InkEpoch: REQUIREMENTS.md, the nearest app in shape
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002
  (colours)
- The mock-ups at the root, one per layout (`LAYOUT` and `PORTRAIT`): the front
  page as first drawn, `-HISTORY`, `-SOLAR`, `-EXOPLANETS`; the front page with
  all three phases (`-ALL`) and the city lookup (`-PLACE`). Phase 2's are the front
  page (`-FRONT2`, then `-FRONT3` with Kinds of star), `-STAR`, `-STARS2`, `-NEAR15`,
  `-NEAR80`, `-NEBULAE` and `-NEBULA`; the Solar System's views (`-INNER`, `-OUTER`,
  `-PLUTO`, `-ORRERY`); Kinds of star (`-KINDS`, `-KINDM`, `-GROUP`, `-KINDW`,
  `-KINDD`, `-KINDP`, `-HOLE`, `-HOLE2`, `-STORY`). Phase 3's are Galaxies
  (`-SLICE`, `-SLICE2`, `-GALAXIES`, `-GALAXY`, `-QUASARS`, `-GIANTS`), Far future
  (`-FUTURE`, `-FUTURE2`), Sky from here (`-SKY`, `-RISING`), Eclipses (`-ECLIPSES`,
  `-ECLSUN`, `-ECLMOON`) and the front page with all eleven (`-FRONT4`)
- Wikimedia Commons: <https://commons.wikimedia.org>

## 2. Overall description

### 2.1 Product perspective

A sixth AppLoad application beside InkBoard, Inkquirer, CurioVault, InkEpoch and
WildFolio, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on
xovi, one 1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a
rotation code on connecting and on every turn.

The sources, measured on a computer on 2026-12-25:

| What | What was measured |
|---|---|
| The model | 13.79 billion years to today; 2,932 K at 380,000 years |
| Planets | The Sun, eight planets, Pluto and the Moon from 1900 to 2100 take 0.86 MB. Against DE440 the worst error is under 100 km, 3 km for the Moon |
| Charon | A circle round Pluto fitted to Horizons, turning once in 6.3872 days, is never more than 0.022 degrees out from 1900 to 2100 |
| DE440 as read here | Eight planets and the Moon agree with Horizons to 0.01 km on four dates |
| Exoplanets | 6,488 planets of 4,877 stars, found from 1992 to 2026. 50 have no size, 31 no mass, 358 no period and 28 no distance; 59 are marked as disputed |
| Star models | 85 masses from 0.1 to 300 Suns, one composition. The Sun's model at 4.58 billion years has 0.99 of the Sun's brightness and 1.01 of its width; it stops as a red giant at 12.38 billion years |
| Nearby stars | 3,071 within 25 pc, 323 within 10 pc; 1,328 of the 3,071 have a speed towards or away from the Sun |
| Maps of the galaxies | DESI measured 2,140,653 bright galaxies, red galaxies and quasars. A strip 1.5 degrees thick holds 40,106 of them within 3 billion light years; one 0.4 degrees thick holds 35,278 within 18 billion. Both take 0.21 MB |
| Galaxies | 173 with a picture that may be passed on, with 4 of quasars and black holes; whole and small copies take 54 MB |
| Nebulae | 172 with a picture that may be passed on; whole and small copies take 60 MB |
| Cities | 70,271 places of over 5,000 people in 245 countries and territories; about 64,700 once districts are left out. All of them take 1.1 MB |

Sources in the original plan that were turned down are in Appendix A.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named
  "InkCosmos"; its folder is `/home/root/xovi/exthome/appload/inkcosmos`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a
  `replace` directive to the sibling folder; a piece a second app needs moves
  there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100%
  coverage.
- C-7: All data is built into the application. Commands run by the maintainer
  make it from named versions of the sources, each checked by its SHA-256.
- C-8: No data is released until its source's terms allow it to be passed on.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The charts' areas of pure colour and the thin orbits read well on the panel | The user, on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every
requirement is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkCosmos shall show a front page with one tile for each subject in that
release, each tile of the same size; a tap on a tile opens its subject as it was
last left.
Acceptance: 1.0.0 shows three tiles, 1.1.0 seven and 1.2.0 eleven.

**FR-002 Kind of figure** (Must, phase 1)
InkCosmos shall show on every subject's page the word Catalogue, Calculated,
Modelled, Hypothetical or Photographs for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkCosmos shall name on every subject's page the source of its figures. Where
Wikipedia's words show, it shall name Wikipedia and its licence as well.
Acceptance: inspection of the golden images.

**FR-004 About this data** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkCosmos shall show
the subject's sources, their versions and licences, what they leave out and the
model's assumptions.
Acceptance: a test finds every source of figures on exactly one subject's page
and Wikipedia on the page of each subject that has its words.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkCosmos shall write "not known" in
its place.
Acceptance: a planet with no mass shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkCosmos shall list the bookmarks, the latest first, each with its subject and
its time or object, offer "Keep this page" above them and a cross on each that
removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkCosmos shall say so on the screen and log
the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkCosmos shall draw whatever is showing again
in the landscape layout for codes 1 and 2 and in the portrait layout for codes 0
and 3, keeping the time, the object, the view and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of
the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkCosmos starts, it shall show the front page and each subject as it first
shows. Until it is closed, a subject opened again shall show the place where it
was left.
Acceptance: close on Mars in 1969, open on the front page; the Solar System then
shows Earth today.

**FR-010 Corner menu** (Must, phase 1)
InkCosmos shall offer in the shared corner menu: About these figures, About,
Licence, Close InkCosmos and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkCosmos shall describe each epoch, each planet of the Solar System, each
nebula, each kind of star and each kind of event with whole sentences of its Wikipedia article, unchanged, taken
from a revision whose number is recorded.
Acceptance: a test compares every built-in sentence with its recorded revision.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkCosmos shall show the Wikipedia article
of what is showing in the reader CurioVault uses (its credits at the
end) and keep it with its pictures.
Acceptance: Back returns to the same page; the article opens again with the
network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkCosmos shall say on the
page whether Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it
the first time.

**FR-014 Sol** (Must)
InkCosmos shall call our star Sol wherever the words are its own, since every star is
somebody's sun. The eclipse list, the place page, the Solar System's distances and About
this data say that Sol is the Sun. The articles, the sentences taken from them and the
warning about eclipse glasses say the Sun.
Acceptance: no other words of the atlas name the Sun.

### 3.2 Phase 1: Cosmic history

**FR-020 Two charts** (Must)
InkCosmos shall draw, against one logarithmic line of time from one hour after
the Big Bang to today, how big the universe was beside today and the shares of
radiation, matter and dark energy in it, with a marker at the time shown.
Acceptance: at 380,000 years the size is 1/1,076 of today's and matter is 76%.

**FR-021 Named epochs** (Must)
InkCosmos shall draw the epochs in their places along the line of time and shall
write "about" before a start or an end that is not known to two figures.
Acceptance: the Dark Ages end at "about 200 million years".

**FR-022 Going to a time** (Must)
When the reader taps a chart, InkCosmos shall show the time at that point.
When the time is within 14 pixels of a named event's, the event's own time is
shown.
Acceptance: a tap beside the marker for recombination shows 380,000 years.

**FR-023 Earlier and later** (Must)
When the reader taps an arrow, InkCosmos shall show the nearest named event in
that direction.
Acceptance: from recombination the later arrow shows the Dark Ages.

**FR-024 No further event** (Must; the failure path of FR-023)
If there is no event in that direction, then InkCosmos shall draw that arrow in
grey and stay where it is.
Acceptance: today's later arrow is grey.

**FR-025 Before the model** (Must)
While the event showing is earlier than one hour after the Big Bang, InkCosmos
shall show its words with no chart marker and say that the chart starts later.
Acceptance: nucleosynthesis shows no figure for size.

**FR-026 Figures at a time** (Must)
InkCosmos shall show the temperature, the redshift and the size beside today at
the time shown, each to at most four figures.
Acceptance: today is 2.725 K, redshift 0 and size 1.

**FR-027 Entering a time** (Must)
When the reader taps Time, InkCosmos shall show a number pad with years,
thousand, million and billion and show the time entered.
Acceptance: 1, billion shows 1 billion years.

**FR-028 Time out of range** (Must; the failure path of FR-027)
If the time entered is under one hour or after today, then InkCosmos shall stay
on the number pad and say which times it holds.
Acceptance: 20 billion shows the words.

**FR-029 Two times compared** (Must)
When the reader taps Compare and gives a second time, InkCosmos shall show both
markers on the charts and the figures of both times side by side, the earlier
first.
Acceptance: golden images in both layouts.

### 3.3 Phase 1: Solar System

**FR-040 Planets on a date** (Must)
InkCosmos shall draw the Sun, the planets and their orbits as seen from above
the Sun's north, at midnight universal time on the date shown, with the orbits
to scale in the views Inner and Outer.
Acceptance: on 25 December 2026 Mars is 246 million km from the Sun and 145
million km from the Earth.

**FR-041 Marks not to scale** (Must)
InkCosmos shall say on the page that the Sun and the planets are drawn larger
than they are beside their orbits.
Acceptance: inspection of the golden images.

**FR-042 Four views** (Must)
When the reader taps Inner, Outer, Pluto or Orrery, InkCosmos shall show the orbits
out to Mars with the asteroid belt, those from Jupiter out to Pluto, Pluto with
Charon (FR-050) or every planet in the orrery (FR-048).
Acceptance: no two marks touch in Inner.

**FR-043 A planet's figures** (Must)
When the reader taps a planet, InkCosmos shall ring it and show its words, its
distances from the Sun and the Earth and how long its light takes to reach the
Earth.
Acceptance: Mars on 25 December 2026 gives 8.1 minutes.

**FR-044 Moving through dates** (Must)
When the reader taps an arrow, InkCosmos shall move the date by the day, month or
year chosen on the page; when they tap the line of years, it shows that year with
the same day and month.
Acceptance: 31 January plus one month is 28 February (29 in a leap year).

**FR-045 Entering a date** (Must)
When the reader taps Date, InkCosmos shall show a pad for day, month and year
with a button for today.
Acceptance: 20, 7, 1969 shows 20 July 1969.

**FR-046 Date out of range** (Must; the failure path of FR-044 and FR-045)
If the date is not in the calendar or is outside 1900 to 2100, then InkCosmos
shall keep the date shown and say why.
Acceptance: 30 February is refused; the later arrow is grey on 31 December 2100.

**FR-047 Two dates compared** (Must)
When the reader taps Compare and gives a second date, InkCosmos shall show both
dates' planets in the same view: side by side in landscape, one above the other
in portrait.
Acceptance: golden images in both layouts.

**FR-048 The orrery** (Must)
When the reader taps Orrery, InkCosmos shall draw the eight planets, Pluto and the
asteroid belt on evenly spaced rings, each in its true direction from the Sun on the
date shown; it says that the rings are evenly spaced.
Acceptance: the rings are the same distance apart; a planet keeps the direction of its
position.

**FR-049 The asteroid belt** (Must)
InkCosmos shall show where the main asteroid belt lies, 2.06 to 3.27 au from the Sun,
with dots that are no asteroids of their own; About these figures says so.
Acceptance: Mars's orbit is inside the belt and Jupiter's outside it.

**FR-050 Pluto and Charon** (Must)
When the reader taps Pluto among the views, InkCosmos shall draw Pluto and Charon at
one scale going round the point between them, seen from above the plane of their
orbit, with both widths.
Acceptance: Charon is within 20 km of JPL's own position on three dates from 1900 to
2100.

**FR-051 Run and Stop** (Must)
When the reader taps Run, InkCosmos shall move the date on by the step chosen, again
and again, until they tap Stop, do anything but choose a view, a planet or a step or
the years held end. Decision: each step is a whole page drawn once, so this is no
animation.
Acceptance: on 31 December 2100 it stops by itself.

**FR-052 The dates and times held are said** (Must)
InkCosmos shall give the first day and the last it holds at the ends of the line
of years; the pads for a date and for a time shall say what may be entered before
anything is.
Rationale: Decision: a reader should not have to be refused to learn the limits.
Acceptance: the line of years starts at 1 Jan 1900 and ends at 31 Dec 2100.

### 3.4 Phase 1: Exoplanets

**FR-060 Found each year** (Must)
InkCosmos shall draw how many planets were found in each year, divided by the way
they were found, with a marker on the year shown and the number known by its
end.
Acceptance: 2016 has 1,503 with 3,441 known by its end.

**FR-061 What a year means** (Must)
InkCosmos shall say on the page that the years are those of discovery as the
catalogue lists them today.
Acceptance: inspection of the golden images.

**FR-062 Size and orbit** (Must)
When the reader taps Size and orbit, InkCosmos shall draw every planet found up to
the year shown by its width and its period on logarithmic axes (the Earth
and Jupiter marked and named) and say how many are left out for want of a figure.
Acceptance: the count drawn plus the count left out is the number known.

**FR-063 The year's planets** (Must)
InkCosmos shall list the planets found in the year shown, the nearest first and
those with no distance last, a page at a time.
Acceptance: 2016 starts with Proxima Cen b.

**FR-064 One planet** (Must)
When the reader taps a planet, InkCosmos shall show its star, width, mass, year's
length, distance, the year and way it was found and the range of error the
catalogue gives, with a drawing of its orbit beside those of the planets of the
same star.
Acceptance: TRAPPIST-1 b shows its star's other planets.

**FR-065 Disputed planet** (Must)
If the catalogue marks a planet as disputed, then InkCosmos shall say so on its
page and in every list.
Acceptance: 59 planets of the catalogue measured in 2.3 carry the word.

**FR-066 Find** (Must)
When the reader enters letters or figures, InkCosmos shall list the planets and
stars with a word starting with them.
Acceptance: "trap" lists TRAPPIST-1's planets.

**FR-067 Filter** (Must)
When the reader taps Filter, InkCosmos shall offer the way of finding, the width
(smaller than 1.5 Earths, 1.5 to 4, larger) and the distance (within 50 light
years, within 500, any) with an "Apply filter" button saying how many planets they let
through. When the reader taps that button, InkCosmos shall apply the answers to
the charts and lists and name them on the page; Back leaves everything as it was.
Acceptance: the chart's total is the number that pass the filter; after an answer
and Back, nothing is filtered.

**FR-068 Nothing found** (Must; the failure path of FR-063, FR-066 and FR-067)
If nothing matches, then InkCosmos shall say so and keep the letters or choices.
Acceptance: 1993 says that no planet of that year is listed.

### 3.5 Phase 2: Life of a star

**FR-080 A star's path** (Must)
InkCosmos shall draw the track of a star of the mass chosen by brightness and
surface temperature, hotter to the left, with the star's age marked on it and the
Sun of today shown. Each track starts as the star settles to burning hydrogen: 63
million years for the Sun's.
Acceptance: the Sun's model at 4.58 billion years lies on the Sun's own mark to
within 1% in width and 2% in brightness.

**FR-081 The star drawn** (Must)
InkCosmos shall draw the star at the age shown beside the Sun at one scale, else say
how many times larger it is when both do not fit; beside it go its age, width, surface
temperature, brightness and mass.
Acceptance: golden images of a giant and of a star smaller than the Sun.

**FR-082 Choosing a mass** (Must)
When the reader taps + or − beside the mass, InkCosmos shall show the next mass
that has a track of its own, keeping the age where the star still exists.
Acceptance: every mass shown is one of the 85; none is worked out between two.

**FR-083 Moving through a life** (Must)
When the reader taps an arrow, InkCosmos shall show the next named stage of the
star's life; when they tap the line of ages, the age there.
Acceptance: the Sun's stages include its time as a red giant.

**FR-084 Where the model stops** (Must; the failure path of FR-083)
If the track ends, then InkCosmos shall say that the model stops there and shall
not say what the star becomes as if the model showed it.
Acceptance: the Sun's last stage says that no white dwarf is in this model.

**FR-085 Two stars compared** (Must)
When the reader taps Compare and gives a second mass, InkCosmos shall show both
tracks and both stars at one age, saying so when one has ended by then. For an age
greater than the universe's it says that no star has lived so long.
Acceptance: at 1 billion years a star of 5 Suns has ended.

### 3.6 Phase 2: Nearby stars

**FR-100 The neighbourhood** (Must)
InkCosmos shall draw the stars within the distance chosen (15, 30 or 80 light
years) around the Sun, seen from above the plane of the Galaxy, coloured by type
with the type's letter in the key. Within 80 light years it draws those at least a
tenth as bright as the Sun and says how many of how many that is.
Acceptance: the Sun is at the middle; Proxima Centauri is the nearest; 777 of the
2,970 within 80 light years are drawn.

**FR-101 A star's card** (Must)
When the reader taps a star, InkCosmos shall ring it and show its name, distance,
type, brightness seen from the Earth and beside the Sun; Read about it is offered
for the stars that have an article.
Acceptance: Sirius gives 8.6 light years.

**FR-102 Stars that cannot be told apart** (Must; the failure path of FR-101)
If more than one star lies within 30 pixels of a tap, then InkCosmos shall list
them, the nearest to the tap first.
Acceptance: a tap on Alpha Centauri lists its stars.

**FR-103 Stars moving** (Must)
When the reader taps an arrow, InkCosmos shall move the stars along their known
motion by 1,000 years, up to 20,000 years either side of today. A companion whose
speed towards or away from the Sun is not known moves with its main star; other
such stars are left out, with their count shown.
Acceptance: at today none is left out; Sirius B stays beside Sirius.

**FR-104 Not every star** (Must)
InkCosmos shall say on the page that the list is not complete and that faint stars
are missing.
Acceptance: inspection of the golden images.

**FR-105 Finding a star** (Must)
When the reader enters letters, InkCosmos shall list the stars with a word
starting with them whatever their accents; it says so when there is none.
Acceptance: "barn" lists Barnard's Star; "alpha cen" lists both its stars.

**FR-106 Every near star named** (Must)
InkCosmos shall name on the map every star it draws within 15 light years of the
Sun, with a line from the name to the star where they cannot stand side by side.
Stars going round each other that are drawn together share a line; on the whole
map of 30 light years InkCosmos names Proxima Centauri with Alpha Centauri first,
then the others there is room for. The name astronomers agreed comes first, the
familiar one after it in brackets.
Acceptance: at each of the 41 times the arrows reach, no name is left out within
15 light years; "Rigil Kentaurus (Alpha Centauri A)" is named beside Proxima
Centauri.

**FR-107 Neighbours from two lists** (Must)
Within 20 light years InkCosmos shall add to the HYG stars those of Wikipedia's
List of nearest stars that HYG lacks, brown dwarfs with an entry of their own in
the key. If the satellite Gaia puts a star HYG lists as near far away or finds
none there, then InkCosmos shall leave it out and record why.
Acceptance: 34 are added, among them both of Luhman 16; nine are left out, HIP
82724 and HIP 82725 among them.

**FR-108 A larger map** (Must)
When the reader taps + on the map of 30 light years, InkCosmos shall draw it four
times larger about the star told of and name every star whose dot is wholly on it;
a tap on a star moves the map to that star; − shows the whole map again.
Acceptance: about each of the 293 stars, in both layouts, no name is left out.

### 3.7 Phase 2: Nebulae

**FR-110 The gallery** (Must)
InkCosmos shall show the photographs of the nebulae, a page at a time, each with
its name under it, all of them or those of the kind the reader taps (planetary,
glowing, dark, reflection or supernova remnant), with how many there are of each.
Acceptance: the first page shows the Horsehead Nebula; Dark shows 14.

**FR-111 One nebula** (Must)
When the reader taps a nebula, InkCosmos shall show its photograph, name, kind,
constellation, words and place in the gallery, with arrows to the ones beside it.
"Fill the screen" shows the whole photograph as large as the screen lets it be; a
tap goes back.
Acceptance: golden images in both layouts; the arrows stay within the kind chosen.

**FR-112 A photograph's credit** (Must)
InkCosmos shall show under each photograph who made it and its licence.
Acceptance: a test over every nebula finds a maker, a licence that allows passing it
on and room for both on the page.

**FR-113 Finding a nebula** (Must)
When the reader enters letters or figures, InkCosmos shall list the nebulae whose
name or article's name has a word starting with them, whatever their accents; it
says so when there is none.
Acceptance: "but" lists the Butterfly Nebula, with NGC 6302 beside it.

**FR-114 A photograph that cannot be read** (Must; the failure path of FR-110 and
FR-111)
If a photograph cannot be read, then InkCosmos shall say so in its place, log the
reason and show the rest of the page.
Acceptance: a test with pictures that cannot be read.

**FR-115 Only free photographs** (Must)
The command that makes the data shall refuse a photograph with no maker or under a
licence that does not allow passing it on and changing it, naming each one refused.
It shall list every one it takes in SOURCES.md.
Acceptance: a test with a licence that forbids commercial use.

### 3.8 Phase 2: Kinds of star

**FR-130 The chart of the stars** (Must)
InkCosmos shall draw every star it holds by type, hotter to the left, with brighter
stars higher; white dwarfs, giants, supergiants, the main sequence and the Sun are
named on it. It says how many stars that is and which. A tap on a class, a group or
Story of a star opens it.
Acceptance: 10,995 stars are drawn, each on the chart.

**FR-131 A class** (Must)
When the reader taps a class from O to M, InkCosmos shall show its words, the range
of its surface, mass, width and brightness, the seven classes' widths to one scale
and how many of a hundred main-sequence stars are of each. The arrows go to the
hotter and the cooler class.
Acceptance: G gives 5,300 to 6,000 K and 7.6%.

**FR-132 A group** (Must)
When the reader taps a group, InkCosmos shall show its kinds, each with its name
under a drawing or a photograph.
Acceptance: the seven groups hold 34 kinds; Ends of stars holds six.

**FR-133 A kind** (Must)
When the reader taps a kind, InkCosmos shall show its words with a photograph, a
drawing or the chart with its own stars lit up; the arrows go to the kinds beside it
in its group.
Acceptance: Wolf-Rayet star shows a photograph with its maker and licence; Pulsar a
drawing.

**FR-134 A kind on the chart** (Must)
Where a star's listed type names its kind, InkCosmos shall light up those stars on
the chart and give the one that seems brightest, its distance and how many are
listed. For white dwarfs it gives the nearest and draws one beside the Earth.
Acceptance: White dwarf gives Sirius B at 8.6 light years.

**FR-135 Drawings not to scale** (Must)
InkCosmos shall say on the page of every drawing that it is not to scale, the black
hole's distances and the classes' widths aside.
Acceptance: inspection of the golden images.

**FR-136 The parts of a black hole** (Must)
InkCosmos shall draw and name the singularity, event horizon, photon sphere, nearest
steady orbit, disc and jets of a black hole that does not spin, with the horizon, the
sphere and the orbit to one scale at 1, 1.5 and 3 radii. Its Schwarzschild radius is a
measured line; Hawking radiation is marked as predicted and too faint to see. The page says that only
mass, spin and electric charge can be known from outside. When the reader taps a
part's button, it shows that part's words; the same button again goes back.
Acceptance: the radius given for ten Suns is 30 km.

**FR-137 The story of a star** (Must)
When the reader taps Story of a star, InkCosmos shall show the stages of a star's
life in three rows: what every star does, then a star of up to about 8 Suns, then a
heavier one. A tap on a stage shows its words and a button to its kind or its nebula,
where there is one.
Acceptance: Main sequence leads to the class G.

**FR-138 The kinds' credits** (Must)
InkCosmos shall name Wikipedia on each of these pages and HYG where its stars show.
Under a photograph it shall name who made it and its licence.
Acceptance: a test over each sort of page.

### 3.9 Phase 3: Galaxies

**FR-120 A slice of the universe** (Must)
InkCosmos shall draw a thin slice of the galaxies DESI measured, by direction and
distance with the Earth at the point. It says how thick the slice is and how many
galaxies are drawn out of how many measured.
Acceptance: the counts on the page match the built-in data.

**FR-121 Looking back** (Must)
When the reader taps the slice, InkCosmos shall show the redshift there, how long
ago the light left and the distance today by the model.
Acceptance: redshift 0.1 gives 1.35 billion years.

**FR-122 What the slice is not** (Must)
InkCosmos shall say on the page that each distance is seen at a different time and
that empty edges are parts of the sky not measured.
Acceptance: inspection of the golden images.

**FR-123 Photographs of galaxies** (Must)
InkCosmos shall show a gallery of photographs of galaxies, all of them or those of
one kind: spiral, elliptical, lenticular, irregular, ring, colliding or clusters.
Among them are the Roman telescope's of the middle of the Milky Way, the Large
Magellanic Cloud, Fornax A and Abell 3128.
Acceptance: Ring lists Hoag's Object and the Cartwheel; those four of Roman's are
in the gallery.

**FR-124 One galaxy** (Must)
When the reader taps a photograph, InkCosmos shall show it with its name, kind,
words, maker and licence, Fill the screen, Read about it and arrows to those before
and after.
Acceptance: the Whirlpool's page names its photograph's maker; none is shown whose
licence does not let it be passed on.

**FR-125 A quasar** (Must)
InkCosmos shall draw the parts of a quasar by name, marked Modelled, with
photographs of 3C 273 and the Einstein Cross and what is known of each.
Acceptance: the disc, the clouds of gas, the ring of dust and the jets are named;
the page says that only some quasars have jets.

**FR-126 Supermassive black holes** (Must)
InkCosmos shall draw TON 618, M87* and Sagittarius A* to one scale beside the orbit
of Neptune, each with its mass and radius, with the Event Horizon Telescope's
pictures of the two that have one.
Acceptance: a mass of 6.5 billion Suns gives a radius of 128 times the Earth's
distance from the Sun.

### 3.10 Phase 3: Far future

**FR-140 The line ahead** (Must)
InkCosmos shall draw a logarithmic line from today with named events to come, each
marked Modelled or Hypothetical, with its words and Read about it.
Acceptance: the Sun's time as a red giant is Modelled; the decay of protons is
Hypothetical.

**FR-141 Expansion ahead** (Must)
While the time shown is within 100 billion years of today, InkCosmos shall show
the model's size and temperature, saying that it assumes dark energy stays as it
is; after that it shows neither.
Acceptance: a time past the limit shows the event's words alone.

### 3.11 Phase 3: Sky from here

**FR-160 Choosing a city** (Must)
When the reader enters letters on the place screen, InkCosmos shall list the cities
anywhere in the world with a word starting with them, whatever their accents, each
with its region and country: names that start with the letters first, the most
people first within that. A tap on one sets its latitude, longitude and time zone.
Acceptance: "paris" lists Paris in France, then Paris in Texas; "sao p" lists São
Paulo; no district of Paris is listed.

**FR-161 Entering a position** (Must)
When the reader taps "Enter latitude and longitude", InkCosmos shall take degrees
north or south and east or west and use the time zone of the nearest listed city,
naming that city.
Acceptance: 51.5 north, 0.1 west gives London's zone.

**FR-162 No such city or position** (Must; the failure path of FR-160 and FR-161)
If no city matches, a latitude is over 90 or a longitude is over 180, then
InkCosmos shall say so and keep what was entered.
Acceptance: "zzzz" shows the words; 91 north is refused.

**FR-163 The place stays here** (Must)
InkCosmos shall keep the place in its own settings on the tablet, send it nowhere,
write it in no log and offer "Forget this place".
Acceptance: a test searches the log and every request for the place; after
Forget, the settings do not hold it.

**FR-164 The sky at a time** (Must)
InkCosmos shall draw the sky over the place at the date and local time shown, with
the horizon around it and north, east, south and west named: the Sun, the Moon,
the planets and the stars brighter than magnitude 4.
Acceptance: test positions agree with Horizons to within 0.5 degrees.

**FR-165 Rising and setting** (Must)
InkCosmos shall list when the Sun, the Moon and each planet rise and set at the
place on the date shown, in its local time; for one that does not,
it says so.
Acceptance: test times agree with a published almanac to within 3 minutes; the
Sun in Tromsø on 21 June does not set.

**FR-166 No place yet** (Must)
While no place is set, InkCosmos shall show the place screen when Sky from here is
opened, saying what the place is for.
Acceptance: the first opening shows it; no place is assumed.

### 3.12 Phase 3: Eclipses

**FR-180 Eclipses listed** (Must)
InkCosmos shall list the eclipses of the Sun and the Moon from 1901 to 2100 from
NASA's tables, starting with the next one, each with its date, kind and greatest
time in universal time, with arrows to those before and after. The Moon and
both of the Earth's shadows are drawn whole. The reader can list
those of the Sun or of the Moon alone or start the list at a date.
Acceptance: 2 August 2027 is a total eclipse of the Sun; a date outside the years
held is refused, saying which are held.

**FR-181 One eclipse** (Must)
When the reader taps an eclipse, InkCosmos shall draw it at its greatest time
(the Sun and Moon; for an eclipse of the Moon, the whole of the Earth's shadow) with how long it lasts and the parts
of the world NASA names for it. On an eclipse of the Sun it warns never to look at the Sun
without proper eclipse glasses.
Acceptance: golden images of a total, a partial and an annular eclipse.

**FR-182 Seen from the place** (Must)
While a place is set, InkCosmos shall say whether the eclipsed body is above the
horizon there at the greatest time and that this does not say how much is covered.
Acceptance: an eclipse of the Moon at local noon says it is below the horizon.

### 3.13 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Built-in positions are within 100 km of DE440 at 40,000 dates drawn at random per body, the pieces' joins included | A test over the packed data against kept reference positions; the full 40,000 whenever the data is made |
| NFR-ACCURATE-002 | The model's age of the universe is 13.79 billion years to within 0.02; the shares add to 1 to within 1e-9; size rises with time throughout | Domain tests |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme, as InkEpoch's |
| NFR-COLOUR-002 | Text on a colour is black with a white edge; without an edge it is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: a word, a shape or a place says it too | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are 52 px; labels on charts and drawings, notes, counts and credits may be smaller, never below 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for, at CurioVault's pace and limits | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request; review of every request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it is fit for navigation, for pointing a telescope or for
looking at the Sun safely. Universal time after today is not known to the second,
since the Earth's turning cannot be foretold; the atlas is not that exact.

### 3.14 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.15 Data requirements

- **Planets:** positions of the eight planets and Pluto from DE440 kept as short
  series of curves, for 1900 to 2100. Jupiter and all beyond it are the middle of each
  with its moons. Charon's circle comes from JPL Horizons.
- **Stars:** 11,297: those of HYG 4.4 bright enough to see by eye (magnitude 6.5) and
  those within 80 light years, with the neighbours FR-107 adds, each with its name, type, distance and the light it gives
  that the eye can see; the near ones with where they are and how they move.
- **Lives of stars:** METISSE's 85 sample tracks, from 0.1 to 300 Suns, each with its
  ages, mass, brightness, surface temperature and width and the points where its
  named stages start.
- **Exoplanets:** the archive's composite table, one row for each planet, with its
  errors and missing values kept as they are.
- **Maps of the galaxies:** the galaxies and quasars of DESI Data Release 1 in two strips
  102 degrees long from the sky's equator north, each with its direction, redshift and
  sort.
- **Nebulae and galaxies:** a photograph at most 1,280 pixels wide and a smaller one for the
  gallery, with its words, maker and licence.
- **Eclipses:** the 909 from 1901 to 2100, 452 of the Sun and 457 of the Moon, each with
  its time, kind, size, how long it lasts and the parts of the world that see it.
- **Cities:** places of over 5,000 people. Left out: those the source marks as a
  section of a city, abandoned, destroyed or historical; a numbered part of a
  larger city within 20 km that bears its name; one whose name has no Latin letters.
- **State kept on the tablet:** the bookmarks, articles
  and the place. Kept articles stay until the reader deletes them, as
  DEVELOPMENT.md shows; there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md
sets out:

| Source | Terms as read on 2026-12-25 |
|---|---|
| Planck 2018 figures | Published numbers, cited |
| JPL DE440 | Files may be passed on; a changed one must not carry JPL's name as its maker |
| NASA Exoplanet Archive | Asks for its acknowledgement; no licence found (OQ-1) |
| METISSE star models | CC BY 4.0 |
| HYG | CC BY-SA 4.0 |
| DESI | CC BY 4.0 |
| NASA eclipse tables | May be reproduced with the acknowledgement they give |
| GeoNames | CC BY 4.0 |
| Wikipedia | CC BY-SA 4.0; pictures carry their own licences |
| Photographs of nebulae and galaxies | Each its own, all allowing commercial use and changes; SOURCES.md lists them |

InkCosmos is not connected with any of them and uses no emblem of theirs. Tests use
made-up planets, stars and text.

### 4.2 Localisation

English only. Cities are written as GeoNames has them, accents included; they
are found without them.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a figure that is
wrong while looking exact. Positions and the model are tested against published
values, every page says what kind of figure it shows and nothing is guessed past a
source's end.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Gaia for nearby stars | HYG with Wikipedia's nearest | Gaia's data is licensed for non-commercial use only; it only checked which stars are near |
| MIST for star models | METISSE's sample tracks | MIST states no licence |
| MPA's grids as the other choice | METISSE's sample tracks | Those grids start at 3 to 5 Suns, so they hold no Sun |
| SDSS for galaxies | DESI | No terms were found for the SDSS catalogue |
| Data packs, downloaded apart | Built into the app | The largest is 58 MB; the tablet has the space |
| Requests to JPL from the app | None | Positions are built in |
| Original articles | Wikipedia's own sentences and articles | No text written by AI |
| Muted colours on off-white | Pure colours on white | Muted shades read as grey on this panel |
| Observer's latitude and longitude typed in | A worldwide city lookup, with typing them as the other way | A city is what a reader knows |

## Appendix B: Open questions

| ID | Question | Answered by | Needed for |
|---|---|---|---|
| OQ-1 | May the app carry a copy of the exoplanet table? The archive will be asked | The user, by the archive's reply | Release 1.0.0 |

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under `internal`
unless they start with `cmd` or `tests`; the golden images are those of
`cmd/screenshot`: `TestTheScreensMatchTheirGoldens`.

| Requirement | Test |
|---|---|
| FR-001 | `application`: `TestEverySubjectIsNamed`, `TestOpensOnTheFrontPage`; the golden images |
| FR-002, FR-003 | the golden images |
| FR-004 | `application`: `TestAboutTheseFigures` |
| FR-005 | `application`: `TestAPlanetsCard` |
| FR-006 | `application`: `TestBookmarks`, `TestAStateThatCannotBeUsed`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved` |
| FR-008 | `ui/app`: `TestTurning` |
| FR-009 | `application`: `TestOpensOnTheFrontPage`; `ui/app`: `TestBookmarks` |
| FR-010 | `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `infrastructure/sources`: `TestCheckingTheWords`; `infrastructure/packed`: `TestTheWordsBuiltIn`; `cmd/packcosmos` over the articles themselves |
| FR-012 | `application`: `TestTheArticle`; `ui/app`: `TestReading`; the shared `reading` and `library` tests |
| FR-013 | `ui/app`: `TestAnArticleThatCannotBeHad` |
| FR-014 | `tests/structural`: `TestOurStarIsCalledSol`; the golden images |
| FR-020 | `domain/cosmos`: `TestFiguresAtATime`, `TestTheLineOfTime`; the golden images |
| FR-021 | `domain/cosmos`: `TestEpochsFollowOneAnother`; `application`: `TestTheHistoryAtATime`; the golden images |
| FR-022 | `application`: `TestATapOnTheCharts`; `ui/app`: `TestTheHistory` |
| FR-023, FR-024 | `application`: `TestTheHistorysArrows`; `ui/app`: `TestTheHistory` |
| FR-025, FR-026 | `application`: `TestTheHistoryAtATime` |
| FR-027, FR-028 | `application`: `TestTimesRefused`; `ui/app`: `TestTheHistory` |
| FR-029 | `application`: `TestTwoTimes`; the golden images |
| FR-040 | `domain/planets`: `TestPositionsAreTurnedToTheEarthsOrbit`; `infrastructure/packed`: `TestMarsOnADay`; the golden images |
| FR-041 | the golden images |
| FR-042 | `domain/planets`: `TestViews`; `ui/paint`: `TestMarksNeverTouch`; `ui/app`: `TestTheSolarSystem` |
| FR-043 | `application`: `TestTheSolarSystem`; `infrastructure/packed`: `TestMarsOnADay` |
| FR-044 | `domain/planets`: `TestDates`; `application`: `TestMovingThroughDates` |
| FR-045, FR-046 | `application`: `TestTheDatePad`, `TestMovingThroughDates`; `ui/app`: `TestTheSolarSystem` |
| FR-047 | `application`: `TestTheDatePad`; `ui/layout`: `TestTheDatesOfTwoMapsAreClear`; the golden images |
| FR-048 | `domain/planets`: `TestTheOrrery`; `application`: `TestTheOrreryAndPluto`; the golden images |
| FR-049 | `domain/planets`: `TestTheOrrery`; `application`: `TestAboutTheseFigures`; the golden images |
| FR-050 | `domain/planets`: `TestCharonIsWhereItsSourceHasIt`; `application`: `TestTheOrreryAndPluto`; the golden images |
| FR-051 | `application`: `TestRunningTheDate`; `ui/app`: `TestRunning` |
| FR-052 | `application`: `TestWhatTheAtlasHoldsIsSaid`; the golden images |
| FR-060, FR-061, FR-063 | `application`: `TestAYearOfExoplanets`; `infrastructure/packed`: `TestTheCatalogueBuiltIn`; the golden images |
| FR-062 | `application`: `TestWidthAndOrbit`; the golden images |
| FR-064, FR-065 | `application`: `TestAPlanetsCard`; `domain/exoplanets`: `TestAStarsPlanets`; `infrastructure/packed`: `TestTheCatalogueBuiltIn` |
| FR-066 | `domain/exoplanets`: `TestFind`; `application`: `TestFind`; `ui/app`: `TestTheExoplanets` |
| FR-067 | `domain/exoplanets`: `TestFilters`; `application`: `TestTheFilter`; `ui/app`: `TestTheExoplanets` |
| FR-068 | `application`: `TestAYearOfExoplanets`, `TestFind`, `TestTheFilter` |
| FR-080 | `domain/lives`: `TestAStarAtAnAge`; `application`: `TestALifeOpensOnTheSunToday`; `infrastructure/packed`: `TestTheTracksBuiltIn`; `infrastructure/sources`: `TestReadingATrack`, `TestATrackWhoseAgesStepBack`; the golden images |
| FR-081 | `application`: `TestALifeOpensOnTheSunToday`, `TestOtherLives`; the golden images |
| FR-082 | `domain/lives`: `TestTheTracks`; `application`: `TestChangingTheMass`; `ui/app`: `TestTheLifeOfAStar` |
| FR-083 | `domain/lives`: `TestStages`; `application`: `TestTheStagesOfTheSun`, `TestAnAgeOnTheLine`; `infrastructure/packed`: `TestWhatTheStagesAreCalled`; `ui/app`: `TestTheLifeOfAStar` |
| FR-084 | `application`: `TestTheStagesOfTheSun`, `TestOtherLives` |
| FR-085 | `application`: `TestTwoLives`; `ui/app`: `TestTheLifeOfAStar`; the golden images |
| FR-100 | `domain/stars`: `TestTheSortOfAStar`, `TestTheNeighbours`; `application`: `TestTheNearbyStars`; `infrastructure/packed`: `TestTheNeighbourhoodBuiltIn`; `tests/fit`: `TestTheNearbyStarsFit`; the golden images |
| FR-101 | `domain/stars`: `TestAStarDims`; `application`: `TestTheNearbyStars`, `TestFindingAStar`; `ui/app`: `TestTheNearbyStars`; the golden images |
| FR-102 | `application`: `TestStarsTouched`; `ui/app`: `TestTheNearbyStars`; the golden images |
| FR-103 | `domain/stars`: `TestAStarMoves`; `application`: `TestTheStarsMove`; `infrastructure/sources`: `TestAStarsMotion`; `infrastructure/packed`: `TestTheNeighbourhoodBuiltIn` |
| FR-104 | `application`: `TestTheNearbyStars`; the golden images |
| FR-105 | `domain/stars`: `TestTheNeighbours`; `application`: `TestFindingAStar`; `infrastructure/sources`: `TestStarNames`; `infrastructure/packed`: `TestTheNeighbourhoodBuiltIn` |
| FR-106 | `domain/stars`: `TestTheLinesOfASystem`, `TestWhatAStarIsCalled`; `application`: `TestTheNamesOnTheMap`; `tests/fit`: `TestEveryNearStarIsNamed`; the golden images |
| FR-107 | `infrastructure/sources`: `TestWhatIsBesideTheCatalogue`, `TestAListBesideThatIsWrong`; `infrastructure/packed`: `TestTheNeighbourhoodBuiltIn` |
| FR-108 | `application`: `TestALargerMap`; `ui/app`: `TestTheNearbyStars`; `tests/fit`: `TestEveryStarIsNamedOnTheLargerMap`; the golden images |
| FR-110 | `domain/gallery`; `application`: `TestTheGallery`; `infrastructure/packed`: `TestThePhotographsBuiltIn`; the golden images |
| FR-111 | `application`: `TestANebula`; `ui/app`: `TestTheNebulae`; the golden images |
| FR-112 | `infrastructure/packed`: `TestThePhotographsBuiltIn`; `tests/fit`: `TestTheNebulaeFit` |
| FR-113 | `application`: `TestFindingANebula`; `ui/app`: `TestTheNebulae` |
| FR-114 | `ui/paint`: `TestAPhotographThatCannotBeRead` |
| FR-115 | `infrastructure/sources`: `TestMakingANebula`, `TestPhotographsThatAreNotMade` |
| FR-120, FR-122 | `domain/galaxies`: `TestWhereADotIs`; `application`: `TestTheMapOfTheGalaxies`; `infrastructure/sources`: `TestReadingTheSurvey`, `TestWhatIsInEachStrip`; `infrastructure/packed`: `TestTheSurveyBuiltIn`; the golden images |
| FR-121 | `domain/cosmos`: `TestDistanceByRedshift`; `application`: `TestATapOnTheMapOfTheGalaxies`; `ui/layout`: `TestATapOnTheGalaxies`; `ui/app`: `TestTheGalaxies` |
| FR-123 | `application`: `TestTheGalaxiesGallery`; `infrastructure/packed`: `TestThePhotographsBuiltIn`; the golden images |
| FR-124 | `application`: `TestTheGalaxiesGallery`; `infrastructure/packed`: `TestThePhotographsBuiltIn`; `ui/app`: `TestTheGalaxies`; `tests/fit`: `TestTheGalaxiesFit`; the golden images |
| FR-125 | `application`: `TestAQuasar`; `ui/app`: `TestTheGalaxies`; the golden images |
| FR-126 | `domain/galaxies`: `TestHowLargeTheGiantsAre`; `application`: `TestTheGreatBlackHoles`; `ui/app`: `TestTheGalaxies`; the golden images |
| FR-130 | `domain/stars`: `TestWhereAStarStands`; `application`: `TestTheChartOfTheKinds`; `infrastructure/packed`: `TestTheStarsBuiltIn`; the golden images |
| FR-131 | `domain/stars`: `TestTheClasses`; `application`: `TestAClass`; the golden images |
| FR-132, FR-133 | `application`: `TestAGroupAndItsKinds`; `ui/app`: `TestTheKindsOfStar`; `infrastructure/packed`: `TestTheGuideBuiltIn`; the golden images |
| FR-134 | `domain/stars`: `TestTheFamilies`, `TestWhereAWhiteDwarfStands`; `application`: `TestAKindLitUp`; the golden images |
| FR-135 | the golden images |
| FR-136 | `application`: `TestTheBlackHole`; `ui/app`: `TestTheKindsOfStar`; the golden images |
| FR-137 | `application`: `TestTheStoryOfAStar`; `ui/app`: `TestTheKindsOfStar`; the golden images |
| FR-138 | `application`: `TestTheKindsAreCredited`; `tests/fit`: `TestTheKindsFit` |
| FR-140 | `domain/cosmos`: `TestWhatLiesAhead`; `application`: `TestTheFarFuture`, `TestTheBandsAhead`; `infrastructure/packed`: `TestTheWordsOfTheFarFuture`; `ui/app`: `TestTheFarFuture`; `tests/fit`: `TestTheFarFutureFits`; the golden images |
| FR-141 | `domain/cosmos`: `TestTheUniverseAhead`; `application`: `TestTheFarFuture`; the golden images |
| FR-160 | `domain/cities`: `TestCitiesAreFound`; `application`: `TestChoosingACity`; `infrastructure/sources`: `TestReadingCities`; `infrastructure/packed`: `TestTheCitiesBuiltIn`; `ui/app`: `TestAPlaceIsAskedFor`; `tests/fit`: `TestThePlacesFit`, `TestEveryCityCanBeShown`; the golden images |
| FR-161 | `domain/cities`: `TestTheNearestCity`; `application`: `TestEnteringAPosition`; `infrastructure/packed`: `TestTheCitiesBuiltIn`; `ui/app`: `TestAPositionIsEntered` |
| FR-162 | `application`: `TestChoosingACity`, `TestEnteringAPosition`; `ui/app`: `TestAPlaceIsAskedFor`, `TestAPositionIsEntered` |
| FR-163 | `application`: `TestThePlaceStaysHere`; `ui/app`: `TestThePlaceIsNeverSent`, `TestAPlaceThatCannotBeKept` |
| FR-164 | `domain/sky`: `TestWhereThingsStand`, `TestTheMoonsLight`; `application`: `TestTheSkyNow`, `TestHowTheSkyIsDrawn`; `infrastructure/packed`: `TestTheSkyAgreesWithHorizons`, `TestTheNightBuiltIn`; `ui/app`: `TestTheSkyAnswers`; `tests/fit`: `TestTheSkyFits`; the golden images |
| FR-165 | `domain/sky`: `TestADay`; `application`: `TestRisingAndSetting`, `TestDaysOutOfTheOrdinary`; `infrastructure/packed`: `TestRisingAndSettingAgreeWithAnAlmanac`; the golden images |
| FR-166 | `application`: `TestChoosingACity`; `ui/app`: `TestAPlaceIsAskedFor`; the golden images |
| FR-180 | `domain/eclipses`: `TestTheEclipsesInOrder`, `TestTheNextEclipse`; `application`: `TestTheListOfEclipses`, `TestTurningThroughTheEclipses`, `TestADateOfEclipses`; `infrastructure/sources`: `TestReadingEclipses`; `infrastructure/packed`: `TestTheEclipsesBuiltIn`; `ui/app`: `TestTheEclipses`; `ui/paint`: `TestTheShadowIsWhole` |
| FR-181 | `domain/eclipses`: `TestTheShadows`; `ui/paint`: `TestTheShadowIsWhole`; `application`: `TestOneEclipse`; `infrastructure/sources`: `TestEclipsesWithAnArticle`; `tests/fit`: `TestTheEclipsesFit`; the golden images |
| FR-182 | `application`: `TestAnEclipseFromThePlace`; `tests/fit`: `TestThePlacesFit`; the golden images |
| NFR-SPEED-001, NFR-START-001 | `tests/speed`: `BenchmarkPages`, `BenchmarkLoad`, run on the tablet: 0.07 to 1.0 seconds a page, 1.2 to load the data |
| NFR-ACCURATE-001 | `cmd/packcosmos`, which refuses to write a worse fit; `infrastructure/packed`: `TestPositionsAgreeWithTheirSource`, over 200 kept positions a planet |
| NFR-ACCURATE-002 | `domain/cosmos`: `TestTheModelAgreesWithItsSource`, `TestFiguresAtATime`, `TestTheStepsAreFineEnough` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys` |
| NFR-COLOUR-002 | `ui/paint`: `TestWordsStandOutOnTheirColours` |
| NFR-COLOUR-003 | the shared `TestTheRefreshModeMessages` |
| NFR-COLOUR-004 | review of the golden images |
| NFR-LEGIBLE-001 | `ui/layout`: `TestTheSizesOfTheWords` |
| NFR-NET-001, NFR-AWAKE-001 | `ui/app`: `TestReading`, `TestAnArticleThatComesLate`; the shared `pace` and `awake` tests |
| NFR-PRIV-001 | the root's `TestTheAppNamesItselfAndItsPage`; `ui/app`: `TestThePlaceIsNeverSent` |
| NFR-DATA-001, NFR-LOG-001 | the shared `atomic` and `runtime` tests |
| C-6 | `tests/structural`: `TestTheTreeKeepsEveryInvariant` |
| C-7 | the shared `pinned` tests; `infrastructure/packed`: `TestAMissingFileNamesItsCommand` |
