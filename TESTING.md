# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The tests over the real data need the exoplanet table, which this repository does
not hold: [The data](DEVELOPMENT.md#the-data) says how to make it.

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. It runs these in
order, stopping at the first failure:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor
   and naming every function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through a hand-written store |
| `internal/infrastructure` | none | measured at 96% and 98%; the lines left are failures that files built into the binary do not give |
| `internal/ui` | none | the run loop measures 97%; the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain`: the model gives its source's age and shares; events and epochs
are in order; dates, leap years and the years held; series summed and fitted;
the catalogue counted, filtered and searched; every planet of a year in order; a star
placed by its type; a star's figures at any age and its stages in order; Charon held against its source;
towns found by letters; where things stand over a place and when they rise and set.

`internal/application`: every way each page changes, its words and what it saves;
times and dates refused with the reason; a missing figure, a limit and a range
each told as such; a bookmark that cannot be saved is said to be.

`internal/infrastructure/packed` reads the data built in. The positions are held
against 200 of the source's own for each planet; the examples in REQUIREMENTS.md
come out as written. The sky over three places is held against JPL's Horizons to within half a degree, rising
and setting against a published almanac to within 3 minutes. A damaged file is refused.

`internal/infrastructure/sources` makes the data from small made-up sources, whole
and broken.

`internal/ui/layout`: nothing overlaps on any screen in either layout, every key
answers in its middle, no text is under its size.

`internal/ui/paint`: no two planets' marks can touch in the nearest view; black
words stand out on every colour they are on; a photograph that cannot be read is
said to be so.

`internal/ui/app` runs the real loop on a fake screen that taps, turns and closes:
every control, each screen turned and then tapped, a restart, an article fetched,
kept, late or refused, a place asked for, entered and forgotten, a nebula filling the screen, faults in drawing and beside the loop. It counts the
requests: none before an article is asked for. No request and no line of the log
holds the place.

`tests/fit` draws every event, every planet, every nebula, every galaxy with its maps, the quasar and the black holes, every kind of star, every stage of all 85 lives, every nearby star with an article, the map of 15 light years at every time and the larger map about each star within 30 with every star named, everything in the far future, every year of the
catalogue, the 40 planets with the longest words, of each kind of eclipse those with the
most to say, every eclipse as told from the longest-named town, that town with others like it on the pages of the sky and the sky from the far north to the far south, in both layouts: nothing may be cut. The font
must hold every letter, those of every town included.

`cmd/screenshot` compares 63 screens in both layouts with their golden images,
a plain stand-in in the photographs' places.

`tests/structural` reads every word of the atlas's own, which may call our star the Sun
in four places alone, then runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Beyond what is built into
the app they hold no copied text or table: other words, planets and stars are made
up.

`cmd/packcosmos` does reach the network. It is run by hand when a source or a
sentence changes ([DEVELOPMENT.md](DEVELOPMENT.md#the-data)) and is not part of the
gate. How the colours and the text read on the panel is checked by hand on a real
tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept. The README shows
some of them:

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times the front page, each chart, the photographs and the loading of the data. It
holds no checks, so read the times against the 2 seconds of NFR-SPEED-001. Close
every other app first:

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/domain/...
```

```powershell
go test -run TestTurning ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
