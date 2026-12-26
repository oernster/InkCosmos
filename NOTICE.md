# What each licence covers

InkCosmos's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data and words built into it are separate
works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkCosmos.

## Words

`words.json` and `kinds.json`, in `internal/infrastructure/packed/data`, hold whole
sentences of Wikipedia's articles, unchanged, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of
  the revision its sentences are from; the article's history names who wrote it.
- **Changed here:** nothing within a sentence; the sentences around it are left out.

You may use them under CC BY-SA 4.0 alone, without the GPL.

## Planets of the Solar System

`internal/infrastructure/packed/data/planets.bin` holds positions fitted to
[JPL's DE440](https://ssd.jpl.nasa.gov/doc/de440_de441.html), in its short form
DE440s. It is InkCosmos's own approximation, within 100 km from 1900 to 2100. It
is not JPL's file and must not be passed on as one.

- **Described in:** Park, Folkner, Williams and Boggs, "The JPL Planetary and Lunar
  Ephemerides DE440 and DE441", The Astronomical Journal, 2021,
  <https://doi.org/10.3847/1538-3881/abd414>.

Charon's circle round Pluto is InkCosmos's own fit to
[JPL Horizons](https://ssd.jpl.nasa.gov/horizons/).

## Stars

`internal/infrastructure/packed/data/stars.bin` is a part of the
[HYG star database](https://codeberg.org/astronexus/hyg), version 4.4, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** astronexus.
- **Changed here:** only the stars bright enough to see by eye and those within 80
  light years are kept, each with its name, type, distance and brightness, the near ones with place and speed
  turned to face the Galaxy's centre; distances
  are in light years; a companion with no name of its own is named after its main star;
  one with no speed of its own towards us or away is given its main star's.

You may use the file under CC BY-SA 4.0 alone, without the GPL.

## Lives of stars

`internal/infrastructure/packed/data/tracks.bin` is made from the
[sample MESA tracks for METISSE](https://doi.org/10.5281/zenodo.17513335), under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

- **By:** Poojan Agrawal.
- **Changed here:** of each of the 85 tracks only the age, mass, brightness, surface
  temperature and width are kept, from where the star settles to burning hydrogen,
  with fewer points and shorter numbers. Where a track's ages step back, the earlier
  points are left out.

You may use the file under CC BY 4.0 alone, without the GPL.

## Eclipses

`internal/infrastructure/packed/data/eclipses.json` is made from the tables on
[NASA's eclipse pages](https://eclipse.gsfc.nasa.gov), which may be reproduced with
this acknowledgement:

> Eclipse Predictions by Fred Espenak (NASA's GSFC)

- **Changed here:** only the eclipses from 1901 to 2100 are kept; their times are turned
  to universal time and the short forms of the parts of the world are written out.

## Exoplanets

The table of planets is the [NASA Exoplanet Archive](https://exoplanetarchive.ipac.caltech.edu)'s
Planetary Systems Composite Parameters. The archive asks for its acknowledgement:

> This research has made use of the NASA Exoplanet Archive, which is operated by
> the California Institute of Technology, under contract with the National
> Aeronautics and Space Administration under the Exoplanet Exploration Program.

No licence to pass on copies was found, so this repository does not hold the
table; `cmd/packcosmos` fetches it.

## Nebulae

`internal/infrastructure/packed/data/nebulae.json` holds sentences of Wikipedia's
articles on the same terms as the words above. The folder `nebulae` beside it holds
photographs from [Wikimedia Commons](https://commons.wikimedia.org), each under its
own licence: a Creative Commons one that allows passing it on or the public domain.
None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, file and licence; the
  app shows the maker and licence under the picture.
- **Changed here:** each is made smaller; the gallery's copy is cut to its middle
  when shown.

You may use each under its own licence alone, without the GPL.

## Cosmic history

The model uses published figures, cited: Planck 2018 results VI,
<https://arxiv.org/abs/1807.06209>.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
