package packed

import (
	"cmp"
	"errors"
	"math"
	"slices"

	"remarkablepro-common/infrastructure/packing"

	"inkcosmos/internal/domain/galaxies"
)

// SurveyFile holds the galaxies measured in the strips of the sky.
const SurveyFile = "survey.bin"

const surveyMagic = "InkCosmos survey 1\n"

// How finely a galaxy is kept: in thousandths of a degree and hundred-thousandths
// of redshift, each less than the map can show.
const (
	turnParts     = 1000 * 180 / math.Pi
	redshiftParts = 100000
	mostMeasured  = 1 << 30
	mostRedshift  = 10 * redshiftParts
)

// EncodeSurvey packs a survey: the galaxies of each sort in each strip from its
// left end to its right.
func EncodeSurvey(s galaxies.Survey) ([]byte, error) {
	var w packing.Writer
	w.Count(s.Measured)
	w.Text(s.Thanks)
	for _, strip := range s.Strips {
		var of [galaxies.Sorts][]galaxies.Dot
		for _, dot := range strip {
			of[dot.Sort] = append(of[dot.Sort], dot)
		}
		for _, dots := range of {
			slices.SortFunc(dots, func(a, b galaxies.Dot) int {
				return cmp.Or(cmp.Compare(a.Turn, b.Turn), cmp.Compare(a.Redshift, b.Redshift))
			})
			w.Count(len(dots))
			last := 0
			for _, dot := range dots {
				at := int(math.Round((dot.Turn + galaxies.Half) * turnParts))
				w.Count(at - last)
				last = at
			}
			for _, dot := range dots {
				w.Count(int(math.Round(dot.Redshift * redshiftParts)))
			}
		}
	}
	return w.Packed(surveyMagic)
}

// DecodeSurvey reads a file EncodeSurvey wrote.
func DecodeSurvey(file []byte) (s galaxies.Survey, err error) {
	r, err := packing.Open(file, surveyMagic)
	if err != nil {
		return s, err
	}
	s.Measured, s.Thanks = r.Count(mostMeasured), r.Text()
	const wide = 2 * galaxies.Half * turnParts
	most := int(math.Ceil(wide))
	for range galaxies.Strips {
		var strip []galaxies.Dot
		for sort := range galaxies.Sorts {
			dots := make([]galaxies.Dot, r.Count(r.Left()))
			at := 0
			for i := range dots {
				at += r.Count(most)
				dots[i] = galaxies.Dot{Turn: float64(at)/turnParts - galaxies.Half, Sort: sort}
			}
			for i := range dots {
				dots[i].Redshift = float64(r.Count(mostRedshift)) / redshiftParts
			}
			if at > most {
				r.Fail(errors.New("a galaxy outside its strip"))
			}
			strip = append(strip, dots...)
		}
		if len(strip) == 0 {
			r.Fail(errors.New("a strip with no galaxy"))
		}
		s.Strips = append(s.Strips, strip)
	}
	return s, r.Done()
}
