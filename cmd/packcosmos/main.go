// Command packcosmos makes the data built into the atlas from the published
// sources, which it downloads or reads from a folder holding them already. Each
// must have the SHA-256 written here, so the atlas is only ever made from the
// versions it names (REQUIREMENTS.md C-7):
//
//	go run ./cmd/packcosmos
//	go run ./cmd/packcosmos -from C:\somewhere
//
// The archive of exoplanets serves its table of today only. To take a newer
// one, say so; its SHA-256 is told, to be written here with the day:
//
//	go run ./cmd/packcosmos -newer
//
// It checks every sentence of words.json against its article's revision. To
// pick sentences, see an article's:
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
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkcosmos"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/infrastructure/sources"
)

const (
	target = "internal/infrastructure/packed/data"
	kept   = "build/sources"
	// patience is how long everything may take.
	patience = 20 * time.Minute
	// dated is the day the table was taken.
	dated = "25 December 2026"
)

// The sources: JPL's planetary ephemeris DE440 in its short form and the NASA
// Exoplanet Archive's composite table.
var (
	ephemeris = pinned.Source{Name: "de440s.bsp", Address: "https://naif.jpl.nasa.gov/pub/naif/generic_kernels/spk/planets/de440s.bsp",
		Sum: "c1c7feeab882263fc493a9d5a5b2ddd71b54826cdf65d8d17a76126b260a49f2"}
	table = pinned.Source{Name: "exoplanets.csv", Address: sources.TableAddress,
		Sum: "4453f29d235dc502b96ca17fa05b40102684306a9ecf36c5fbaa0a8e85402ac8"}
)

// rules are the pace each source is asked at.
var rules = pace.Rules{Gap: 300 * time.Millisecond, Limit: time.Minute, Patience: time.Minute, Rest: time.Minute}

func main() {
	from := flag.String("from", "", "the folder holding the sources; they are downloaded when none is named")
	newer := flag.Bool("newer", false, "take the exoplanet table whatever its SHA-256 and tell that")
	tell := flag.String("tell", "", "show the sentences of the article of this title instead")
	revision := flag.Int64("revision", 0, "the revision to show")
	flag.Parse()
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	paced := pace.New(http.DefaultTransport, rules, pace.SystemClock{}, inkcosmos.Agent())
	wiki := wikipedia.New(&http.Client{Transport: answers.Kept{Folder: kept, Next: paced.Client(wikipedia.Kind).Transport}}, wikipedia.API, log.Default())
	err := error(nil)
	if *tell != "" {
		err = wikipedia.Tell(ctx, os.Stdout, sources.Pinned{Articles: wiki, Revision: *revision}, *tell)
	} else {
		err = pack(ctx, wiki, *from, *newer)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func pack(ctx context.Context, wiki wikipedia.Source, from string, newer bool) error {
	if err := ephemerides(ctx, from); err != nil {
		return err
	}
	if err := exoplanets(ctx, from, newer); err != nil {
		return err
	}
	return words(ctx, wiki)
}

func ephemerides(ctx context.Context, from string) error {
	body, err := ephemeris.Read(ctx, from)
	if err != nil {
		return err
	}
	if err := pinned.Check(ephemeris.Name, ephemeris.Sum, body); err != nil {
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
	fmt.Printf("the planets are kept within %.0f km, Mercury first\n", fitted.Worst)
	raw, err := packed.EncodePlanets(fitted.Series)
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
	body, err := table.Read(ctx, from)
	if err != nil {
		return err
	}
	if newer {
		fmt.Println("the table's SHA-256 is", pinned.Sum(body))
	} else if err := pinned.Check(table.Name, table.Sum, body); err != nil {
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
	if err := sources.Check(ctx, wiki, d.Book); err != nil {
		return err
	}
	fmt.Println(len(d.Book.Events)+len(d.Book.Planets), "passages are as their articles have them")
	return nil
}

func write(name string, raw []byte) error {
	fmt.Println(name, len(raw), "bytes")
	return os.WriteFile(filepath.Join(target, name), raw, 0o644)
}
