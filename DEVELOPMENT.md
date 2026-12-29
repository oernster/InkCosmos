# Development

How to work on InkCosmos from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkCosmos.git
```

```powershell
Set-Location InkCosmos
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkcosmos`.
4. Builds `cmd/inkcosmos` for `linux/arm64` with no C code into
   `build\inkcosmos\inkcosmos`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkCosmos first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkcosmos/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkcosmos\inkcosmos).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkcosmos/inkcosmos"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/inkcosmos/` |
| The log | `/home/root/.cache/inkcosmos/inkcosmos.log` |
| The bookmarks and the place | `/home/root/.config/inkcosmos/state.json` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkcosmos/inkcosmos.log"
```

Its screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## The data

`internal/infrastructure/packed/data` is made by a command, never by hand. It
downloads JPL's positions, the HYG stars, the star models, NASA's 44 pages of eclipses, GeoNames' towns and three tables of DESI's (232 MB), checks each against
the SHA-256 written in it, then checks every sentence of `words.json` and `kinds.json` against its
article's revision and makes the photographs:

```powershell
go run ./cmd/packcosmos
```

The near stars HYG lacks, the familiar names and the stars left out are kept by hand in
`stars/neighbours.json`, each star left out with its reason. After changing it, make the stars
again:

```powershell
go run ./cmd/packcosmos -stars
```

`-from <folder>` reads files already downloaded; else they are kept in
`build\sources`.

GeoNames serves only the towns of today, so their SHA-256 soon differs from the one
written here. To take today's:

```powershell
go run ./cmd/packcosmos -cities -newer
```

It prints the new SHA-256, which goes into `cmd/packcosmos/cities.go`.

The photographs are those of `nebulae/list.json`, `galaxies/list.json` and
`galaxies/centres.json` (the quasars and black holes): each with its article, its revision
and its sentences. Where the article's own picture will not do, it names another
file of Wikimedia Commons. To make them alone, with SOURCES.md:

```powershell
go run ./cmd/packcosmos -pictures
```

It names every one it refuses and why: a picture that may not be passed on, one
with no maker or a sentence its article does not hold. Commons makes no smaller copy of a
JPEG over 512 MiB: name a smaller file there of the same picture.

The positions, the stars, their lives, the eclipses, the towns, the maps of the galaxies or the check of the sentences can be
run alone:

```powershell
go run ./cmd/packcosmos -positions
```

```powershell
go run ./cmd/packcosmos -stars
```

```powershell
go run ./cmd/packcosmos -eclipses
```

```powershell
go run ./cmd/packcosmos -lives
```

```powershell
go run ./cmd/packcosmos -galaxies
```

```powershell
go run ./cmd/packcosmos -cities
```

```powershell
go run ./cmd/packcosmos -words
```

To pick sentences for `words.json` or `kinds.json`, see an article's with its revision:

```powershell
go run ./cmd/packcosmos -tell "Mars"
```

## Removing it

These delete the app, then everything it kept, bookmarks and the place included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkcosmos"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkcosmos /home/root/.cache/inkcosmos"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read about it" again; the log says why |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the rest of the app is not affected |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkCosmos, deploy again |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- A figure the source does not have is "not known"; nothing is worked out past a
  source's end.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
