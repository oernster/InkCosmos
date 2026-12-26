package sources

import (
	"archive/zip"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"inkcosmos/internal/domain/cities"
	"inkcosmos/internal/domain/planets"
	"inkcosmos/internal/domain/sky"
)

// The file in GeoNames' archive of cities and its columns, as its readme names
// them.
const (
	citiesTable = "cities5000.txt"

	cityName    = 1
	cityLat     = 4
	cityLong    = 5
	cityKind    = 7
	cityCountry = 8
	cityRegion  = 10
	cityPeople  = 14
	cityZone    = 17
	cityColumns = 19

	regionName  = 1
	countryName = 4
)

// noCity are the kinds of place left out: a section of a city, one abandoned, one
// destroyed and two of historical ones.
var noCity = []string{"PPLX", "PPLQ", "PPLW", "PPLH", "PPLCH"}

// respelled are the letters that are not one of a to z with a mark on it.
var respelled = strings.NewReplacer("ı", "i", "ł", "l", "ß", "ss", "ø", "o", "đ", "d", "æ", "ae", "ð", "d", "ħ", "h", "œ", "oe", "ə", "e", "þ", "th")

const apostrophes = "'’‘ʻ`"

// hoursInHalf are the hours of right ascension in half a turn.
const hoursInHalf = 12

// Plain is a name as a search reads it: in letters from a to z and figures, its
// words parted by single spaces. A word with an apostrophe is there twice, whole
// and in its parts, since it may be entered either way.
func Plain(name string) string {
	bare := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(name)))
	words := func(s string) string {
		return strings.Join(strings.FieldsFunc(respelled.Replace(s), func(r rune) bool { return r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
	}
	parted := words(bare)
	joined := words(strings.Map(func(r rune) rune {
		if strings.ContainsRune(apostrophes, r) {
			return -1
		}
		return r
	}, bare))
	if joined == parted {
		return parted
	}
	return joined + " " + parted
}

// longestShown is how many letters of a name a page has room for.
const longestShown = 60

// shown is a name without its words in letters that are not Latin; one that lists
// what a township was made of is cut after the first.
func shown(name string) string {
	words := slices.DeleteFunc(strings.Fields(name), func(w string) bool {
		return strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) && !unicode.In(r, unicode.Latin, unicode.Lm) })
	})
	name = strings.Join(words, " ")
	if len([]rune(name)) > longestShown {
		name, _, _ = strings.Cut(name, ",")
	}
	return name
}

// tabbed are a table's lines in their columns, those that start with # left out.
func tabbed(file []byte, columns int) ([][]string, error) {
	var out [][]string
	for line := range strings.Lines(string(file)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < columns {
			return nil, fmt.Errorf("%w: %q has %d columns of %d", ErrSource, line, len(parts), columns)
		}
		out = append(out, parts)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: nothing in the table", ErrSource)
	}
	return out, nil
}

// calledBy is what each line of a table with a key is called.
func calledBy(file []byte, column int) (map[string]string, error) {
	lines, err := tabbed(file, column+1)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, l := range lines {
		out[l[0]] = l[column]
	}
	return out, nil
}

// ReadCities reads GeoNames' archive of cities with its tables of regions and of
// countries, those of the most people first.
func ReadCities(archive, regions, countries []byte) ([]cities.City, error) {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	f, err := z.Open(citiesTable)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	defer f.Close()
	table, err := io.ReadAll(io.LimitReader(f, largestTable))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSource, err)
	}
	lines, err := tabbed(table, cityColumns)
	if err != nil {
		return nil, err
	}
	region, err := calledBy(regions, regionName)
	if err != nil {
		return nil, err
	}
	country, err := calledBy(countries, countryName)
	if err != nil {
		return nil, err
	}
	var all []cities.City
	for _, l := range lines {
		name := shown(l[cityName])
		c := cities.City{Name: name, Plain: Plain(name), Region: region[l[cityCountry]+"."+l[cityRegion]], Country: country[l[cityCountry]], Zone: l[cityZone]}
		var faults [3]error
		c.Lat, faults[0] = strconv.ParseFloat(l[cityLat], 64)
		c.Long, faults[1] = strconv.ParseFloat(l[cityLong], 64)
		c.People, faults[2] = strconv.Atoi(l[cityPeople])
		if c.Country == "" || c.Zone == "" || faults != [3]error{} {
			return nil, fmt.Errorf("%w: %s, %s: %v", ErrSource, c.Name, l[cityCountry], faults)
		}
		// A few names are not in Latin letters, which no key enters; one has an
		// address in it.
		if !slices.Contains(noCity, l[cityKind]) && c.Plain != "" && !strings.Contains(c.Name, "://") {
			all = append(all, c)
		}
	}
	slices.SortStableFunc(all, func(a, b cities.City) int { return cmp.Compare(b.People, a.People) })
	return unnumbered(all), nil
}

// numbered is a name that goes on with a number, as Paris 05 does.
var numbered = regexp.MustCompile(`^(.+?) \d`)

// unnumbered are cities, the most people first, without the numbered parts of a
// larger one close by that bears its name.
func unnumbered(all []cities.City) (out []cities.City) {
	const nearby = 20.0 // km
	larger := map[string][]cities.City{}
	for _, c := range all {
		of := numbered.FindStringSubmatch(c.Name)
		if of != nil && slices.ContainsFunc(larger[of[1]], func(o cities.City) bool { return apart(c, o) < nearby }) {
			continue
		}
		larger[c.Name] = append(larger[c.Name], c)
		out = append(out, c)
	}
	return out
}

// apart is about how many kilometres are between two cities near each other.
func apart(a, b cities.City) float64 {
	const degree = 111.2 // km from north to south
	return degree * math.Hypot(a.Lat-b.Lat, (a.Long-b.Long)*math.Cos(a.Lat*math.Pi/180))
}

// ReadNight reads the HYG catalogue for the stars drawn on the sky (FR-164), the
// brightest first. Only a name of its own is kept.
func ReadNight(file []byte) ([]sky.Star, error) {
	lines, err := hygRows(file)
	if err != nil {
		return nil, err
	}
	var out []sky.Star
	for _, r := range lines {
		seen := r.number("mag")
		if r.text("id") != theSun && seen < sky.Faintest {
			sinDec, cosDec := math.Sincos(r.number("dec") * math.Pi / 180)
			sinRA, cosRA := math.Sincos(r.number("ra") * math.Pi / hoursInHalf)
			out = append(out, sky.Star{Name: r.text("proper"), Seen: seen, Way: planets.Vec{X: cosDec * cosRA, Y: cosDec * sinRA, Z: sinDec}})
		}
		if r.err != nil {
			return nil, r.err
		}
	}
	slices.SortStableFunc(out, func(a, b sky.Star) int { return cmp.Compare(a.Seen, b.Seen) })
	return out, nil
}
