# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the `LAYOUT` and `PORTRAIT` mock-ups at the root, one for each layout.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | The data is made only from the source files whose SHA-256 is written in `cmd/packcosmos` | the shared `pinned` tests |
| I-7 | Every built-in position is within 100 km of its source | `cmd/packcosmos` refuses a worse fit; `packed_test.go` (`TestPositionsAgreeWithTheirSource`) |
| I-8 | Every built-in sentence is in its article's recorded revision word for word | `cmd/packcosmos` refuses any other; `sources/make_test.go` (`TestCheckingTheWords`) |
| I-9 | A figure its source does not have is "not known", never 0 | `internal/application/exoplanets_test.go` (`TestAPlanetsCard`) |
| I-10 | Nothing is fetched until the reader asks for an article | `internal/ui/app/reading_test.go` (`TestReading`) |
| I-11 | An article that comes once the reader has moved on never takes the screen | `reading_test.go` (`TestAnArticleThatComesLate`) |
| I-12 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `reading_test.go` (`TestReadingFaults`), `app_test.go` (`TestAFault`) |
| I-13 | Every screen draws exactly as its golden image; no word is cut or runs off its place | `cmd/screenshot/main_test.go`, `tests/fit` |

## 2. Layers

```
internal/domain/
  cosmos                    the model of a flat universe: size, temperature and shares at
                            a time; the named events and epochs; the line of time; what
                            lies ahead; how far off a redshift is
  planets                   dates; positions from series; the inner and outer
                            planets, Pluto with Charon and the orrery
  exoplanets                the catalogue: years, ways of finding, filters, finding by
                            letters, a star's planets
  gallery                   photographs, of nebulae and of galaxies, by kind and by letters
  galaxies                  the strips of the sky that are mapped; how large the greatest
                            black holes are
  stars                     where a star stands by its type; the classes and the other
                            kinds, a black hole's parts, the stages of a life; the
                            neighbours of the Sun and how they move
  lives                     the tracks of the stars: a star at an age, its named stages
  eclipses                  the eclipses in order, the next one, how wide the Earth's
                            shadows are
  cities                    finding a town by letters; the one nearest to a position
  sky                       where the Sun, the Moon, the planets and the stars stand over a
                            place; when they rise and set; how much of the Moon is lit
  passage                   sentences of an article with its revision
internal/application        what the app does: Desk (the page of each subject, the
                            bookmarks, the place, saved at every change), the pads, the lists and
                            every word a page shows
internal/infrastructure/
  packed                    the data built in and the format it is written and read in
  sources                   the published files made into that data
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout; the type sizes
  paint                     every page, list and pad
  app                       the run loop
  shot                      one of each screen in both layouts
cmd/inkcosmos               the composition root
cmd/packcosmos              makes the data from the published sources
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
stars/                      the neighbours, names and stars left out beside HYG's
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    the small made-up universe the tests share
tests/fit                   every page over the real data: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

`cmd/packcosmos` checks each source file's SHA-256. JPL's positions become short
series of 13 terms for each planet, Pluto and the Moon from 1900 to 2100, each tried at 40,000 dates
against the source. The archive's table becomes one record a planet, its errors,
limits and missing values kept. HYG's stars that the eye can see or that are
near are kept with their types, the near ones with where they are and how they move; those
brighter than magnitude 4 are kept once more with their directions, for the sky.
`stars/neighbours.json` stands beside HYG: the near stars it lacks, the familiar names and the
stars it lists as near that are not, each with the reason. METISSE's 85 star models are cut to
the figures shown, from where each star settles to burning hydrogen; where a track's ages
step back, the earlier points go. NASA's tables of
eclipses are joined by their dates, their clock turned to universal time and the short
forms of the parts of the world written out; Wikipedia is asked which eclipses have an
article of their own. The sentences are read against the articles they
name. GeoNames' towns lose the sections of a city, the abandoned and historical ones and
the numbered parts of a larger one, then are put in order of their people. Of the galaxies and quasars DESI measured, those in two thin strips of the sky
are kept with their direction, redshift and sort. Each photograph of a nebula or a
galaxy is fetched from Wikimedia Commons, refused unless its licence lets it be passed
on, then made smaller twice: whole and for the gallery.

| File | Holds | Size |
|---|---|---|
| `planets.bin` | eight planets, Pluto and the Moon | 0.53 MB |
| `exoplanets.bin` | 6,488 planets; not in this repository (REQUIREMENTS.md C-8) | 0.24 MB |
| `tracks.bin` | the lives of 85 stars | 0.41 MB |
| `words.json` | 577 passages, 530 of them of the nearby stars | 0.13 MB |
| `stars.bin` | 11,297 stars | 0.25 MB |
| `night.bin` | the 520 stars of the sky | 7 kB |
| `cities.bin` | 64,770 towns with their places and time zones | 1.35 MB |
| `kinds.json` | the kinds of star, a black hole's parts and the stages of a life with their words | 26 kB |
| `eclipses.json` | 909 eclipses | 0.23 MB |
| `nebulae.json` | 172 photographs of nebulae with their words and credits | 0.1 MB |
| `galaxies.json`, `centres.json` | 173 photographs of galaxies, 4 of quasars and black holes, likewise | 0.1 MB |
| `nebulae/` | two photographs of each | 60 MB |
| `galaxies/`, `centres/` | two photographs of each | 54 MB |
| `survey.bin` | the 75,384 galaxies and quasars on the two maps | 0.21 MB |

`packed.Load` reads them at the start and trusts nothing in them: every count is
capped before memory is set aside. Without the exoplanet table the code still
compiles; the tests over the real data fail, naming the command that makes it. Photographs are
read only when a page shows them; a few are held ready.

### 3.2 The model

The history is worked out, not stored: the size of the universe is followed step
by step from the expansion rate that its matter, radiation and dark energy give.
It starts one hour after the Big Bang. Earlier events have words and no figures. The
same model runs on for 100 billion years past today, taking dark energy to stay as it is.
It also turns a redshift into a distance today and the time since the light left, for the
maps of the galaxies.

### 3.3 The sky

The day is taken from the place's own clock, by the time zone tables built into the
binary, then turned to universal time. A body's place comes from the same series as the
Solar System's, seen from the Earth's surface at the place, which moves the Moon by up to
a degree. Rising and setting are when its upper edge meets a level horizon, the air lifting it by 34
minutes of arc as almanacs take it. A day is walked in steps, then each crossing is closed in on.

### 3.4 The loop

One goroutine, `app.Run`, owns the desk and the screen. A subject's page is at the
bottom; a pad, a list or an article opens over it and Back returns to it. A page
records the places on it that answer a tap as it draws them, so what is drawn and
what answers cannot differ.

An article is fetched beside the loop, the tablet held awake until it ends.
Asking for another gives the first up.

While the Solar System runs, the loop draws a page, waits, then moves the date a step.
A tap that is no choice of view, planet or step stops it.

### 3.5 What is kept

| File | Holds |
|---|---|
| `~/.config/inkcosmos/state.json` | the bookmarks; the place, until it is forgotten |
| `~/.cache/inkcosmos/articles/` | one file an article, with an index |
| `~/.cache/inkcosmos/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/article`, `application/reading`, `infrastructure/shelf`, `ui/reader` | fetching, keeping and showing a Wikipedia article |
| `domain/letters`, `ui/keys` | finding by letters, the keys |
| `infrastructure/packing`, `pinned`, `answers`, `wikipedia`, `freepicture` | the data's format, its sources by SHA-256, checking the sentences, the photographs' licences and credits |
| `ui/album` | the photographs held ready |
| `infrastructure/launch`, `statefile`, `awake`, `genicon` | the start, the state file, staying awake while fetching, the launcher icon |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns and taps |
| `ui/canvas`, `ui/theme`, `ui/spots` | drawing, the pure hues, the places that answer a tap |
| `ui/screens` | the menu, About, Licence, messages, the controls along the foot, the paged story that an article is |
| `testkit`, `archtest` | golden images, the fake screen, the stand-in Wikipedia, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Planets | JPL's positions, refitted and built in | asking JPL from the app | it works with no network and tells nobody what is looked at |
| Past the source's end | nothing shown | working the motions out further | a guess would look as exact as the rest |
| History | a model worked out as asked | a stored table | any time can be shown, not only the stored ones |
| Words | Wikipedia's sentences, unchanged | text written for the app | each can be checked against its article |
| Exoplanets | the archive's composite table, dated | the live table | every figure on screen can be traced to one version |
| Photographs | built in, made smaller | fetched when looked at | they are there with no network |
| Kind of figure | a word on every page | one note in About | a model and a measurement look alike on a chart |
| The orbits | to scale, with larger marks | everything to scale | a planet to scale is too small to see |
| Kinds of star | drawn by the app where no free photograph shows the kind itself | a picture that only suggests it | most kinds are a point of light in any telescope |
| Lives of stars | only the 85 masses the source worked out | masses between them | a life worked out between two could show a stage neither has |
| Stars moving | in a straight line at the speed listed | leaving out every companion with no speed of its own | a companion goes with its main star, whose speed is listed |
| Stars within 80 light years | those a tenth as bright as the Sun or more, counted on the page | all 2,970 | so many dots hide each other |
| Names on the map of the stars | each looks for the free place nearest its star, others move aside for one with none and a line joins the two | a number by each star with a list | a name can be read where the star is |
| The chart of the stars | each by the type it is listed under | by a temperature worked out from its colour | the type is what the catalogue says |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
