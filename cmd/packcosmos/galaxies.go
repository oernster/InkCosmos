package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"strings"

	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikipedia"
	"remarkablepro-common/ui/canvas"

	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/infrastructure/sources"
)

// desiTables is where the first release of DESI has its catalogues for studies of
// structure; those read are of the southern part of its sky.
const desiTables = "https://data.desi.lbl.gov/public/dr1/survey/catalogs/dr1/LSS/iron/LSScats/v1.5/%s_SGC_clustering.dat.fits"

// surveys are the catalogues in the order of the sorts of galaxies.Sort.
var surveys = []struct{ name, sum string }{
	{"BGS_BRIGHT", "1a411153ebb6f492f45d55ac7347fc702665994c8fd94ffe71f29a160c3fe053"},
	{"LRG", "ae478557d9ef70257cc689197052515f5ebbc0b23359c81159a8ad3289332e69"},
	{"QSO", "875c67fe9ef5c03c1daf9fe5606f254b3ab6e91c4fb01ef304f6fa9a7a2c1bc4"},
}

// thanks is the acknowledgement DESI asks for.
const thanks = "galaxies/thanks.txt"

// survey makes the map of the galaxies (FR-120).
func survey(ctx context.Context, from string) error {
	said, err := os.ReadFile(thanks)
	if err != nil {
		return err
	}
	tables := make([][]sources.Measured, len(surveys))
	for i, s := range surveys {
		body, err := checked(ctx, pinned.Source{Name: s.name + ".fits", Address: fmt.Sprintf(desiTables, s.name), Sum: s.sum}, from)
		if err != nil {
			return err
		}
		if tables[i], err = sources.ReadMeasured(body); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
	}
	of := sources.SurveyOf(tables, strings.TrimSpace(string(said)))
	raw, err := packed.EncodeSurvey(of)
	if err != nil {
		return err
	}
	fmt.Println(of.Measured, "galaxies and quasars measured")
	return write(packed.SurveyFile, raw)
}

// albums are the photographs made with the list of each.
var albums = []struct {
	packed.Album
	list, title, one string
}{
	{packed.Nebulae, "nebulae/list.json", "The nebulae", "Nebula"},
	{packed.Galaxies, "galaxies/list.json", "The galaxies", "Galaxy"},
	{packed.Centres, "galaxies/centres.json", "The quasars and the black holes", "Name"},
}

// photographs makes those listed with their pictures and credits (FR-011, FR-115,
// FR-124). Every fault of every list is told at once and nothing is then written.
func photographs(ctx context.Context, wiki wikipedia.Source, pictures freepicture.Images) error {
	filled := func(img image.Image, room image.Point) image.Image { return canvas.Fit(img, room) }
	made := make([]sources.Credited, len(albums))
	var faults error
	for i, a := range albums {
		raw, err := os.ReadFile(a.list)
		if err != nil {
			return err
		}
		entries, err := sources.ReadList(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", a.list, err)
		}
		all, files, err := sources.Album{
			Of: a.Album, Articles: wiki,
			Whole: freepicture.Maker{Images: pictures, Room: sources.WholeRoom, Within: sources.AtMost(canvas.Whole), Quality: sources.PictureQuality},
			Small: freepicture.Maker{Images: pictures, Room: sources.SmallRoom, Within: filled, Quality: sources.PictureQuality},
		}.All(ctx, entries)
		faults = errors.Join(faults, err)
		made[i] = sources.Credited{Title: a.title, One: a.one, All: all, Files: files}
	}
	if faults != nil {
		return faults
	}
	for i, a := range albums {
		size := 0
		for _, n := range made[i].All {
			size += len(n.Whole) + len(n.Small)
		}
		fmt.Println(a.title+":", len(made[i].All), "photographs,", size, "bytes")
		if err := a.Write(target, made[i].All); err != nil {
			return err
		}
	}
	return os.WriteFile(credits, []byte(sources.Credits(made...)), 0o644)
}
