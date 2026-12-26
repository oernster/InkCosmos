package sources

import (
	"fmt"
	"regexp"
	"strings"
)

// spelled are the short forms and the slips of NASA's tables beside what is
// written instead, in the order they are put right: a longer form goes before
// one it holds.
var spelled = strings.NewReplacer(
	"N., C. & S. America", "North, Central and South America",
	"Dem. Rep. Congo", "DR Congo", "D. R. Congo", "DR Congo",
	"C. African Rep.", "Central African Republic", "C. A. Rep.", "Central African Republic", "C.A.R.", "Central African Republic", "CAR", "Central African Republic",
	"Dominican Rep.", "Dominican Republic", "Dom.Rep.", "Dominican Republic",
	"N. Zealand", "New Zealand", "N.Z.", "New Zealand", "N. Z.", "New Zealand",
	"N. Dakota", "North Dakota", "N. Pole", "North Pole",
	"N Guinea", "New Guinea",
	"N.America", "North America", "N.A.", "North America", "S.America", "South America",
	"U.S>", "US", "U.S.", "US", "U.S", "US", "U.K.", "UK", "UAE", "United Arab Emirates",
	"Fr. Guyana", "French Guiana", "F. Guiana", "French Guiana", "French Guyana", "French Guiana",
	"Afghan.", "Afghanistan", "Afganistan", "Afghanistan", "Pak.", "Pakistan", "Phil.", "Philippines",
	"Indon.", "Indonesia", "Indondesia", "Indonesia",
	"E. Indies", "East Indies", "e Indies", "East Indies", "w Indies", "West Indies",
	"Indian Oc.", "Indian Ocean",
	"Mid East", "the Middle East", "Middle East", "the Middle East",
	"Carribean", "Caribbean", "Madgascar", "Madagascar", "Nambia", "Namibia", "Vietnma", "Vietnam", "Quatar", "Qatar",
	"Libia", "Libya", "Kazkhstan", "Kazakhstan", "Kyrgistan", "Kyrgyzstan", "Scandanavia", "Scandinavia",
	"Cote D'Ivoire", "Ivory Coast", "Cote d'Ivoire", "Ivory Coast", "Faeroe Is", "Faroe Islands",
	"Easter Is.", "Easter Island", "Solomon Is.", "Solomon Islands",
	"W. Sahara", "Western Sahara", "W Sahara", "Western Sahara",
	"America's", "Americas", "The Americas", "Americas",
	"Aus.", "Australia", "Austraia", "Australia", "Austrlia", "Australia",
	// Two with nothing between them.
	"Africa Asia", "Africa, Asia", "Colombia Brazil", "Colombia, Brazil", "Chile Argentina", "Chile, Argentina",
	"s Atlantic s Africa", "s Atlantic, s Africa",
	// Neither north nor south alone is meant; which is not said.
	"ns S. America", "South America",
	"SE Asia", "se Asia", "s. India", "s India", "n. China", "n China",
)

// sides are the parts of a place by the letters the tables write them in, small
// before any place and large in a continent's own name.
var (
	sides = map[string]string{
		"n": "northern", "s": "southern", "e": "eastern", "w": "western", "c": "central",
		"ne": "northeastern", "nw": "northwestern", "se": "southeastern", "sw": "southwestern", "midwest": "midwestern",
		"N": "North", "S": "South", "C": "Central", "N.": "North", "S.": "South", "C.": "Central", "&": "and",
	}
	stops     = regexp.MustCompile(`\. ?`)
	slip      = regexp.MustCompile(`[.<>]|\b[a-z]{1,2}\b`)
	wholeKind = regexp.MustCompile(`^(.*?)(?:\[\w+:(.*)\])?$`)
)

// joining are the small words a part of the world may hold.
var joining = strings.NewReplacer(" and ", " ", "near ", "", "the ", "")

// regions are the parts of the world a row names: those that see any of an
// eclipse and those in its path.
func regions(row string) (seen, best string, err error) {
	parts := wholeKind.FindStringSubmatch(row)
	if parts == nil {
		return "", "", fmt.Errorf("the parts of the world %q", row)
	}
	if seen, err = places(parts[1]); err != nil {
		return "", "", err
	}
	best, err = places(parts[2])
	return seen, best, err
}

// places writes a list of the tables' places in full.
func places(list string) (string, error) {
	var out []string
	// A full stop left after the short forms is one written for a comma.
	for _, place := range strings.Split(spelled.Replace(list), ",") {
		var words []string
		for _, word := range strings.Fields(place) {
			if whole, ok := sides[word]; ok {
				word = whole
			}
			words = append(words, word)
		}
		for _, p := range stops.Split(strings.Join(words, " "), -1) {
			if p == "" {
				continue
			}
			if strings.HasSuffix(p, "Indian") {
				p += " Ocean"
			}
			if slip.MatchString(joining.Replace(p + " ")) {
				return "", fmt.Errorf("the place %q", p)
			}
			out = append(out, p)
		}
	}
	return strings.Join(out, ", "), nil
}
