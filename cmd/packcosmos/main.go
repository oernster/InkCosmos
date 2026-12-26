// Command packcosmos makes the data built into the atlas from the published
// sources, which it downloads or reads from a folder holding them already. Each
// must have the SHA-256 written here, so the atlas is only ever made from the
// versions it names (REQUIREMENTS.md C-7):
//
//	go run ./cmd/packcosmos
//	go run ./cmd/packcosmos -from C:\somewhere
//
// The archive of exoplanets and GeoNames serve their tables of today only. To take
// newer ones, say so; the SHA-256 of each is told, to be written here with the day:
//
//	go run ./cmd/packcosmos -newer
//
// It checks every sentence of words.json against its article's revision and
// makes the photographs that nebulae\list.json, galaxies\list.json and
// galaxies\centres.json list with SOURCES.md. To make those alone:
//
//	go run ./cmd/packcosmos -pictures
//
// or the map of the galaxies:
//
//	go run ./cmd/packcosmos -galaxies
//
// or the positions of the planets and the Moon:
//
//	go run ./cmd/packcosmos -positions
//
// or the stars, with what stars\neighbours.json gives them:
//
//	go run ./cmd/packcosmos -stars
//
// or the cities:
//
//	go run ./cmd/packcosmos -cities
//
// or the eclipses:
//
//	go run ./cmd/packcosmos -eclipses
//
// or to check the sentences of words.json and kinds.json alone:
//
//	go run ./cmd/packcosmos -words
//
// To pick sentences, see an article's:
//
//	go run ./cmd/packcosmos -tell "Mars" -revision 1392803379
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/answers"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkcosmos"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/infrastructure/sources"
)

const (
	target = "internal/infrastructure/packed/data"
	kept   = "build/sources"
	// neighbours is what the star catalogue is given beside its own lines.
	neighbours = "stars/neighbours.json"
	// credits is written with the photographs.
	credits = "SOURCES.md"
	// patience is how long everything may take.
	patience = 20 * time.Minute
	// dated is the day the table was taken.
	dated = "25 December 2026"
)

// The sources: JPL's planetary ephemeris DE440 in its short form, the NASA
// Exoplanet Archive's composite table, the HYG star database and METISSE's sample
// tracks of stars. NASA's tables of eclipses are in eclipses.go and
// DESI's of galaxies in galaxies.go.
var (
	ephemeris = pinned.Source{Name: "de440s.bsp", Address: "https://naif.jpl.nasa.gov/pub/naif/generic_kernels/spk/planets/de440s.bsp",
		Sum: "c1c7feeab882263fc493a9d5a5b2ddd71b54826cdf65d8d17a76126b260a49f2"}
	table = pinned.Source{Name: "exoplanets.csv", Address: sources.TableAddress,
		Sum: "4453f29d235dc502b96ca17fa05b40102684306a9ecf36c5fbaa0a8e85402ac8"}
	hyg = pinned.Source{Name: "hyg_v44.csv.gz", Address: "https://codeberg.org/astronexus/hyg/media/branch/main/data/hyg/CURRENT/hyg_v44.csv.gz",
		Sum: "00b349893b9a53106dd488d8371e8d2fa586043e500bb3cdb8bff3931682197d"}
	metisse = pinned.Source{Name: "sample_tracks_solarZ.zip", Address: "https://zenodo.org/records/17513335/files/sample_tracks_solarZ.zip?download=1",
		Sum: "64f9b79c51481fe3d3f922569a9377af96ad5d83e46afb5e87d1c8b1db80853e"}
)

// rules are the pace each source is asked at.
var rules = pace.Rules{Gap: 300 * time.Millisecond, Limit: time.Minute, Patience: time.Minute, Rest: time.Minute}

func main() {
	from := flag.String("from", "", "the folder holding the sources; they are downloaded when none is named")
	newer := flag.Bool("newer", false, "take the tables of exoplanets and cities whatever their SHA-256 and tell it")
	only := flag.Bool("pictures", false, "make the photographs alone")
	far := flag.Bool("galaxies", false, "make the map of the galaxies alone")
	places := flag.Bool("positions", false, "make the positions of the planets and the Moon alone")
	suns := flag.Bool("stars", false, "make the stars alone")
	towns := flag.Bool("cities", false, "make the cities alone")
	aging := flag.Bool("lives", false, "make the lives of stars alone")
	dark := flag.Bool("eclipses", false, "make the eclipses alone")
	said := flag.Bool("words", false, "check the sentences alone")
	tell := flag.String("tell", "", "show the sentences of the article of this title instead")
	revision := flag.Int64("revision", 0, "the revision to show")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	paced := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, inkcosmos.Agent())
	client := func(kind string) *http.Client {
		return &http.Client{Transport: answers.Kept{Folder: kept, Next: paced.Client(kind).Transport}}
	}
	wiki, pictures := wikipedia.New(client(wikipedia.Kind), wikipedia.API, log.Default()), picture.New(client("image/"))
	err := error(nil)
	switch {
	case *tell != "":
		err = wikipedia.Tell(ctx, os.Stdout, sources.Pinned{Articles: wiki, Revision: *revision}, *tell)
	case *only:
		err = photographs(ctx, wiki, pictures)
	case *far:
		err = survey(ctx, *from)
	case *places:
		err = ephemerides(ctx, *from)
	case *suns:
		err = catalogue(ctx, *from)
	case *towns:
		err = gazetteer(ctx, *from, *newer)
	case *aging:
		err = lives(ctx, *from)
	case *dark:
		err = eclipseTables(ctx, *from, client(wikipedia.Kind))
	case *said:
		err = words(ctx, wiki)
	default:
		if err = pack(ctx, wiki, pictures, *from, *newer); err == nil {
			err = eclipseTables(ctx, *from, client(wikipedia.Kind))
		}
		if err == nil {
			err = words(ctx, wiki)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func pack(ctx context.Context, wiki wikipedia.Source, pictures freepicture.Images, from string, newer bool) error {
	if err := ephemerides(ctx, from); err != nil {
		return err
	}
	if err := exoplanets(ctx, from, newer); err != nil {
		return err
	}
	if err := catalogue(ctx, from); err != nil {
		return err
	}
	if err := gazetteer(ctx, from, newer); err != nil {
		return err
	}
	if err := lives(ctx, from); err != nil {
		return err
	}
	if err := survey(ctx, from); err != nil {
		return err
	}
	return photographs(ctx, wiki, pictures)
}

// newest is a source's file, whose SHA-256 is told where a newer one is asked for
// and else must be the one named.
func newest(ctx context.Context, of pinned.Source, from string, newer bool) ([]byte, error) {
	if !newer {
		return checked(ctx, of, from)
	}
	body, err := of.Read(ctx, from)
	if err == nil {
		fmt.Println(of.Name+"'s SHA-256 is", pinned.Sum(body))
	}
	return body, err
}

// checked is a source's file, which must be the version named.
func checked(ctx context.Context, of pinned.Source, from string) ([]byte, error) {
	body, err := of.Read(ctx, from)
	if err != nil {
		return nil, err
	}
	return body, pinned.Check(of.Name, of.Sum, body)
}

// catalogue makes the stars.
func catalogue(ctx context.Context, from string) error {
	body, err := checked(ctx, hyg, from)
	if err != nil {
		return err
	}
	list, err := os.ReadFile(neighbours)
	if err != nil {
		return err
	}
	beside, err := sources.ReadNeighbours(list)
	if err != nil {
		return err
	}
	all, err := sources.ReadStars(body, beside)
	if err != nil {
		return err
	}
	night, err := sources.ReadNight(body)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "stars,", len(night), "of them in the sky's drawing")
	raw, err := packed.EncodeStars(all)
	if err != nil {
		return err
	}
	if err := write(packed.StarsFile, raw); err != nil {
		return err
	}
	if raw, err = packed.EncodeNight(night); err != nil {
		return err
	}
	return write(packed.NightFile, raw)
}

// lives makes the lives of stars.
func lives(ctx context.Context, from string) error {
	body, err := checked(ctx, metisse, from)
	if err != nil {
		return err
	}
	all, err := sources.ReadTracks(body)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "lives of stars")
	raw, err := packed.EncodeTracks(all)
	if err != nil {
		return err
	}
	return write(packed.TracksFile, raw)
}

func ephemerides(ctx context.Context, from string) error {
	body, err := checked(ctx, ephemeris, from)
	if err != nil {
		return err
	}
	e, err := sources.ReadEphemeris(body)
	if err != nil {
		return err
	}
	fitted, err := e.Fit()
	if err != nil {
		return err
	}
	fmt.Printf("the planets and the Moon are kept within %.0f km, Mercury first\n", fitted.Worst)
	raw, err := packed.EncodePlanets(fitted.Series, fitted.Moon)
	if err != nil {
		return err
	}
	if err := write(packed.PlanetsFile, raw); err != nil {
		return err
	}
	refs, err := e.References()
	if err != nil {
		return err
	}
	if raw, err = json.Marshal(refs); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(filepath.Dir(target), packed.References), raw, 0o644)
}

func exoplanets(ctx context.Context, from string, newer bool) error {
	body, err := newest(ctx, table, from, newer)
	if err != nil {
		return err
	}
	all, err := sources.ReadTable(body)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "exoplanets")
	raw, err := packed.EncodeExoplanets(dated, all)
	if err != nil {
		return err
	}
	return write(packed.ExoplanetsFile, raw)
}

// words checks what is said against the articles it is from (FR-011).
func words(ctx context.Context, wiki wikipedia.Source) error {
	d, err := packed.Read(os.DirFS(target))
	if err != nil {
		return err
	}
	kinds := d.Guide.Passages()
	if err := sources.Check(ctx, wiki, d.Book.Events, d.Book.Planets, d.Book.Lives, d.Book.Stars, d.Book.Ahead, d.Book.Galaxies, d.Book.Sky, kinds); err != nil {
		return err
	}
	fmt.Println(len(d.Book.Events)+len(d.Book.Planets)+len(d.Book.Lives)+len(d.Book.Stars)+len(d.Book.Ahead)+len(d.Book.Galaxies)+len(d.Book.Sky)+len(kinds), "passages are as their articles have them")
	return nil
}

func write(name string, raw []byte) error {
	fmt.Println(name, len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, name), raw, 0o644)
}
