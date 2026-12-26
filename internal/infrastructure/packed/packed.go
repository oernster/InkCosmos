// Package packed holds the data built into the atlas and the format it is
// written and read in. cmd/packcosmos makes the files from the published
// sources (REQUIREMENTS.md C-7).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"strconv"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/application"
	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/cosmos"
	"inkcosmos/internal/domain/eclipses"
	"inkcosmos/internal/domain/galaxies"
	"inkcosmos/internal/domain/gallery"
	"inkcosmos/internal/domain/lives"
	"inkcosmos/internal/domain/passage"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
	"inkcosmos/internal/domain/stars"
)

// The files, in the folder data beside this one. The folder is built in rather
// than each file, so that cmd/packcosmos compiles while one is still to be made.
const (
	PlanetsFile = "planets.bin"
	WordsFile   = "words.json"
	folder      = "data"
)

//go:embed data
var files embed.FS

// ErrMissing is a file that is still to be made.
var ErrMissing = errors.New("missing: go run ./cmd/packcosmos makes it")

// References is the file, beside this one, of positions as the source has them,
// which are not built in: a test holds the packed ones against them.
const References = "testdata/references.json"

// TheMoon is the Moon's place after the planets', about the Earth and not the Sun.
const TheMoon = planets.Bodies

// Reference is where a planet or the Moon is so many days after the first held, in the
// source's own clock and axes.
type Reference struct {
	Body planets.Body
	Day  float64
	At   planets.Vec
}

// Data is what the atlas is built from.
type Data struct {
	System   *planets.System
	Nebulae  *gallery.Atlas
	Galaxies *gallery.Atlas
	Centres  *gallery.Atlas
	Survey   galaxies.Survey
	Stars    *stars.Catalogue
	Guide    stars.Guide
	Tracks   *lives.Tracks
	Shadows  *eclipses.Catalogue
	Cities   *cities.Atlas
	Night    []sky.Star
	Book     passage.Book
}

// Sources are d with the model of the cosmic history, which needs no file.
func (d Data) Sources() application.Sources {
	return application.Sources{
		Model: cosmos.New(), System: d.System, Nebulae: d.Nebulae, Galaxies: d.Galaxies, Centres: d.Centres, Survey: d.Survey,
		Stars: d.Stars, Guide: d.Guide, Tracks: d.Tracks, Shadows: d.Shadows, Cities: d.Cities, Night: d.Night, Book: d.Book,
	}
}

// Load reads what is built in. A failure is a build defect, since the files are
// part of the binary.
func Load() (Data, error) {
	in, err := fs.Sub(files, folder)
	if err != nil {
		return Data{}, err
	}
	return Read(in)
}

// Read reads the files in a folder.
func Read(in fs.FS) (d Data, err error) {
	read := func(name string, into func([]byte) error) {
		if err != nil {
			return
		}
		raw, fault := fs.ReadFile(in, name)
		if errors.Is(fault, fs.ErrNotExist) {
			fault = ErrMissing
		}
		if fault == nil {
			fault = into(raw)
		}
		if fault != nil {
			err = fmt.Errorf("%s: %w", name, fault)
		}
	}
	read(PlanetsFile, func(raw []byte) (err error) { d.System, err = DecodePlanets(raw); return })
	for _, a := range []struct {
		Album
		into **gallery.Atlas
	}{{Nebulae, &d.Nebulae}, {Galaxies, &d.Galaxies}, {Centres, &d.Centres}} {
		read(a.File, func(raw []byte) (err error) { *a.into, err = a.decode(raw); return })
	}
	read(SurveyFile, func(raw []byte) (err error) { d.Survey, err = DecodeSurvey(raw); return })
	read(StarsFile, func(raw []byte) (err error) { d.Stars, err = DecodeStars(raw); return })
	read(TracksFile, func(raw []byte) (err error) { d.Tracks, err = DecodeTracks(raw); return })
	read(EclipsesFile, func(raw []byte) (err error) { d.Shadows, err = DecodeEclipses(raw); return })
	read(CitiesFile, func(raw []byte) (err error) { d.Cities, err = DecodeCities(raw); return })
	read(NightFile, func(raw []byte) (err error) { d.Night, err = DecodeNight(raw); return })
	read(KindsFile, func(raw []byte) (err error) { d.Guide, err = decodeKinds(raw); return })
	read(WordsFile, func(raw []byte) error { return json.Unmarshal(raw, &d.Book) })
	return d, err
}

// The first line of each packed file, which names its format.
const (
	planetsMagic = "InkCosmos planets 3\n"
)

// More than any one number of a file is.
const (
	mostDays  = 1000
	mostStep  = 1000
	mostTerms = 32
)

// curves are the planets' series with the Moon's last.
type curves = [planets.Bodies + 1]planets.Series

// EncodePlanets packs a series for each planet and one for the Moon. Each term is
// written as how far it is from the same term a piece before, which packs small.
func EncodePlanets(series [planets.Bodies]planets.Series, moon planets.Series) ([]byte, error) {
	var w packing.Writer
	for _, s := range append(series[:], moon) {
		each := s.Terms * planets.Axes
		w.Count(int(s.Days))
		w.Count(int(s.Step))
		w.Count(s.Terms)
		w.Count(len(s.Curve) / each)
		for term := range each {
			last := 0
			for i := term; i < len(s.Curve); i += each {
				w.Signed(int(s.Curve[i]) - last)
				last = int(s.Curve[i])
			}
		}
	}
	return w.Packed(planetsMagic)
}

// DecodePlanets reads a file EncodePlanets wrote.
func DecodePlanets(file []byte) (*planets.System, error) {
	series, err := decodeSeries(file)
	if err != nil {
		return nil, err
	}
	return planets.NewSystem([planets.Bodies]planets.Series(series[:TheMoon]), series[TheMoon]), nil
}

func decodeSeries(file []byte) (series curves, err error) {
	r, err := packing.Open(file, planetsMagic)
	if err != nil {
		return series, err
	}
	for b := range series {
		s := planets.Series{Days: float64(r.Count(mostDays)), Step: float64(r.Count(mostStep)), Terms: r.Count(mostTerms)}
		pieces := r.Count(r.Left())
		if s.Days == 0 || s.Terms == 0 || pieces == 0 {
			r.Fail(errors.New("a planet with no curve"))
			return series, r.Done()
		}
		each := s.Terms * planets.Axes
		s.Curve = make([]int32, pieces*each)
		for term := range each {
			last := 0
			for i := term; i < len(s.Curve); i += each {
				last += r.Signed()
				s.Curve[i] = int32(last)
			}
		}
		series[b] = s
	}
	return series, r.Done()
}

// digits is how many figures of a number are kept: more than are ever shown.
const digits = 6

func number(w *packing.Writer, v float64) { w.Text(strconv.FormatFloat(v, 'g', digits, 64)) }

func readNumber(r *packing.Reader) float64 {
	v, err := strconv.ParseFloat(r.Text(), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		r.Fail(errors.New("a figure that is no number"))
		return 0
	}
	return v
}
