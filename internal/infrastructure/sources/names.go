package sources

import (
	"cmp"
	"slices"
	"strings"
)

// greek are the letters the catalogue names stars by, as it shortens them.
var greek = map[string]string{
	"Alp": "Alpha", "Bet": "Beta", "Gam": "Gamma", "Del": "Delta", "Eps": "Epsilon", "Zet": "Zeta", "Eta": "Eta", "The": "Theta",
	"Iot": "Iota", "Kap": "Kappa", "Lam": "Lambda", "Mu": "Mu", "Nu": "Nu", "Xi": "Xi", "Omi": "Omicron", "Pi": "Pi",
	"Rho": "Rho", "Sig": "Sigma", "Tau": "Tau", "Ups": "Upsilon", "Phi": "Phi", "Chi": "Chi", "Psi": "Psi", "Ome": "Omega",
}

// genitives are the constellations as a star's name has them: Tau Ceti is of
// Cetus.
var genitives = map[string]string{
	"And": "Andromedae", "Ant": "Antliae", "Aps": "Apodis", "Aql": "Aquilae", "Aqr": "Aquarii", "Ara": "Arae", "Ari": "Arietis", "Aur": "Aurigae",
	"Boo": "Boötis", "CMa": "Canis Majoris", "CMi": "Canis Minoris", "CVn": "Canum Venaticorum", "Cae": "Caeli", "Cam": "Camelopardalis",
	"Cap": "Capricorni", "Car": "Carinae", "Cas": "Cassiopeiae", "Cen": "Centauri", "Cep": "Cephei", "Cet": "Ceti", "Cha": "Chamaeleontis",
	"Cir": "Circini", "Cnc": "Cancri", "Col": "Columbae", "Com": "Comae Berenices", "CrA": "Coronae Australis", "CrB": "Coronae Borealis",
	"Crt": "Crateris", "Cru": "Crucis", "Crv": "Corvi", "Cyg": "Cygni", "Del": "Delphini", "Dor": "Doradus", "Dra": "Draconis", "Equ": "Equulei",
	"Eri": "Eridani", "For": "Fornacis", "Gem": "Geminorum", "Gru": "Gruis", "Her": "Herculis", "Hor": "Horologii", "Hya": "Hydrae", "Hyi": "Hydri",
	"Ind": "Indi", "LMi": "Leonis Minoris", "Lac": "Lacertae", "Leo": "Leonis", "Lep": "Leporis", "Lib": "Librae", "Lup": "Lupi", "Lyn": "Lyncis",
	"Lyr": "Lyrae", "Men": "Mensae", "Mic": "Microscopii", "Mon": "Monocerotis", "Mus": "Muscae", "Nor": "Normae", "Oct": "Octantis",
	"Oph": "Ophiuchi", "Ori": "Orionis", "Pav": "Pavonis", "Peg": "Pegasi", "Per": "Persei", "Phe": "Phoenicis", "Pic": "Pictoris",
	"PsA": "Piscis Austrini", "Psc": "Piscium", "Pup": "Puppis", "Pyx": "Pyxidis", "Ret": "Reticuli", "Scl": "Sculptoris", "Sco": "Scorpii",
	"Sct": "Scuti", "Ser": "Serpentis", "Sex": "Sextantis", "Sge": "Sagittae", "Sgr": "Sagittarii", "Tau": "Tauri", "Tel": "Telescopii",
	"TrA": "Trianguli Australis", "Tri": "Trianguli", "Tuc": "Tucanae", "UMa": "Ursae Majoris", "UMi": "Ursae Minoris", "Vel": "Velorum",
	"Vir": "Virginis", "Vol": "Volantis", "Vul": "Vulpeculae",
}

// raised are the small figures that tell apart stars under one letter.
var raised = strings.NewReplacer("1", "¹", "2", "²", "3", "³", "4", "⁴", "5", "⁵", "6", "⁶", "7", "⁷", "8", "⁸", "9", "⁹")

// inConstellation is a star's name by its letter, else its number, in its
// constellation; empty for neither.
func inConstellation(letter, number, constellation string) string {
	of, ok := genitives[constellation]
	if !ok {
		return ""
	}
	code, which, _ := strings.Cut(letter, "-")
	if name := greek[code]; name != "" {
		return name + raised.Replace(which) + " " + of
	}
	if number != "" {
		return number + " " + of
	}
	return ""
}

// called is what a star is called by itself and in its constellation.
type called struct{ proper, there string }

// spelt is a name whose constellation is written out: EZ Aqr is EZ Aquarii.
func spelt(name string) string {
	if at := strings.LastIndex(name, " "); at > 0 {
		if of, ok := genitives[name[at+1:]]; ok {
			return name[:at+1] + of
		}
	}
	return name
}

func callings(r *row) called {
	return called{spelt(r.text("proper")), inConstellation(r.text("bayer"), r.text("flam"), r.text("con"))}
}

// starNames are the best name a star has and the next: its own, that in its
// constellation, its main star's with a letter, its number in Gliese's list and in
// that of Hipparcos.
func starNames(r *row, of map[string]called) (name, also string) {
	const main, first = 1, 'A'
	own, bright, letter := of[r.text("id")], of[r.text("comp_primary")], ""
	if place := int(r.number("comp")); place > main {
		letter = " " + string(rune(first+place-main))
		if own.there != "" && own.there == bright.there {
			own.there += letter
		}
	}
	names := []string{own.proper, own.there}
	if best := cmp.Or(bright.proper, bright.there); letter != "" && best != "" {
		names = append(names, strings.TrimSuffix(best, " "+string(first))+letter)
	}
	names = append(names, strings.Replace(r.text("gl"), "Gl ", "Gliese ", 1), "HIP "+r.text("hip"))
	names = slices.DeleteFunc(names, func(s string) bool { return s == "" || s == "HIP " })
	names = append(slices.Compact(names), "", "") // a star may have no other name
	return names[0], names[1]
}
