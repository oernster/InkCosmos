# InkCosmos

![The Solar System on 20 July 1969 in landscape: the orbits out to Mars with the asteroid belt to scale, the Earth ringed with its words and distance beside it](cmd/screenshot/testdata/inkcosmos-solar-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkcosmos-solar-portrait.png).
The other subjects are [Cosmic history](cmd/screenshot/testdata/inkcosmos-history-light-landscape.png),
[Exoplanets](cmd/screenshot/testdata/inkcosmos-exoplanets-landscape.png),
[Nearby stars](cmd/screenshot/testdata/inkcosmos-nearby-landscape.png),
[Life of a star](cmd/screenshot/testdata/inkcosmos-life-landscape.png),
[Kinds of star](cmd/screenshot/testdata/inkcosmos-kinds-landscape.png),
[Galaxies](cmd/screenshot/testdata/inkcosmos-galaxies-near-landscape.png),
[Far future](cmd/screenshot/testdata/inkcosmos-future-landscape.png),
[Sky from here](cmd/screenshot/testdata/inkcosmos-sky-landscape.png) and
[Eclipses](cmd/screenshot/testdata/inkcosmos-eclipse-total-landscape.png).*

Explore the universe through space and time: an atlas for the reMarkable Paper
Pro. Its figures are built in, so it needs no network.

> **Commercial licences available.** InkCosmos is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the astronomical data, the
> photographs and Wikipedia's words keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes to wander through the universe.

## Who it is not for

- An unmodified tablet.
- Anyone who needs a figure for navigation, for pointing a telescope or for
  looking at the Sun safely.

## What it does

- **Cosmic history:** how big the universe was and what it was made of, from one
  hour after the Big Bang to today, with its named events. Tap a chart, step
  between events or enter a time.
- **Solar System:** where the planets are on any date from 1900 to 2100, with
  their distances and how long their light takes. Four views: the inner planets with
  the asteroid belt, the outer ones, Pluto with Charon and an orrery. Run moves the
  date by itself.
- **Exoplanets:** the planets found in each year and how, their sizes and orbits,
  a page for each planet. Find one by name or filter by size, distance and way of
  finding.
- **Nearby stars:** the stars within 15, 30 or 80 light years around Sol (the Sun), seen from
  above the Galaxy. Every one within 15 is named; so is every one within 30 on a map
  four times larger. Tap one to be told about it or find it by name. The arrows move them
  up to 20,000 years either side of today.
- **Life of a star:** how a star of any of 85 masses, from a tenth of Sol's to 300
  times it, changes in width, heat and brightness from its birth on, beside Sol.
- **Nebulae:** 172 photographs by kind or by name, from the Horsehead to the Webb
  telescope's Cosmic Cliffs and the first from the Roman telescope. Each has a few
  words and its maker. Any of them fills the screen.
- **Galaxies:** two maps of a thin strip of the sky, out to 3 and to 18 billion light years,
  with over 35,000 measured galaxies and quasars on each. Tap one to be told how far that is
  and when its light left. Beside them are 173 photographs by kind or by name, the parts
  of a quasar and the greatest black holes to one scale.
- **Kinds of star:** the classes from O to M, 34 other kinds from giants to pulsars,
  the parts of a black hole and the story of a star, with a chart of 10,995 real stars.
- **Far future:** ten things to come, from the Earth's oceans boiling away to the last black
  holes, on a line that reaches 10¹⁰⁰ years. Each says whether it is modelled or only
  hypothetical.
- **Sky from here:** Sol, the Moon, the planets and the 520 brightest stars over your place
  at any hour from 1900 to 2100 and when each rises and sets. Choose from 64,770 towns
  around the world by the first letters of their names or enter a latitude and longitude.
- **Eclipses:** all 909 of Sol and the Moon from 1901 to 2100, starting with the next.
  Each is drawn at its greatest with how long it lasts and the parts of the world that
  see it. Once a place is set it says whether Sol or the Moon is up there.
- **Compare** puts two times, two dates or two stars side by side.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says whether it shows figures that are modelled, calculated or from a
catalogue or shows photographs. A figure the source does not have is written "not known". About these
figures, in the corner menu, gives the sources and what they leave out.

It asks for no account and uses no AI. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks. Your place stays on the tablet; Forget this place removes it.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Cosmic history, Far future | a model with the [Planck 2018](https://arxiv.org/abs/1807.06209) figures |
| Planets, Moon | [JPL DE440](https://ssd.jpl.nasa.gov/doc/de440_de441.html), refitted to within 100 km |
| Exoplanets | the [NASA Exoplanet Archive](https://exoplanetarchive.ipac.caltech.edu): 6,488 planets |
| Life of a star | the [sample star models](https://doi.org/10.5281/zenodo.17513335) of METISSE, made with MESA |
| Nearby stars, Kinds of star, the stars of the sky | the [HYG star database](https://codeberg.org/astronexus/hyg) 4.4, with the nearest it lacks from Wikipedia's [List of nearest stars](https://en.wikipedia.org/wiki/List_of_nearest_stars) |
| Places | [GeoNames](https://www.geonames.org): towns of over 5,000 people |
| Eclipses | [NASA's tables](https://eclipse.gsfc.nasa.gov): Eclipse Predictions by Fred Espenak (NASA's GSFC) |
| Maps of the galaxies | [DESI Data Release 1](https://data.desi.lbl.gov/doc/releases/dr1/): 2,140,653 galaxies and quasars measured |
| Nebulae, Galaxies | photographs from Wikimedia Commons, each under its own free licence: [SOURCES.md](SOURCES.md) |
| Words and articles | Wikipedia's own sentences; its MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

**It cannot be built from a fresh clone yet.** The exoplanet table is not in this
repository, since its archive has still to say whether copies may be passed on.
The build runs the tests first; they need that table.
[DEVELOPMENT.md](DEVELOPMENT.md#the-data) says how to take today's from the archive
and what must then be brought up to date.

Once the table is here, the steps are these:

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Prepare the tablet with
   [SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md):
   developer mode, SSH, then xovi and AppLoad.
3. Clone this repository and run its build and deploy scripts. The shared module
   is fetched beside it automatically the first time.

With Go 1.26 installed and the tablet prepared:

```powershell
git clone https://github.com/oernster/InkCosmos.git
```

```powershell
Set-Location InkCosmos
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/InkCosmos.git
cd InkCosmos
./build.sh
./deploy.sh <tablet address>
```

Then start InkCosmos from AppLoad. After a reMarkable software update, AppLoad
does not come back until xovi is set up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Supporting the project

InkCosmos is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkCosmos" width="120"></a>

## Licence

© Oliver Ernster. InkCosmos's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The data and the words built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.

This research has made use of the NASA Exoplanet Archive, which is operated by the
California Institute of Technology, under contract with the National Aeronautics
and Space Administration under the Exoplanet Exploration Program.
