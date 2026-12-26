package match

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"vinskap/label"
)

func rd(producer, wine, cuvee, region string, vintage int) label.Reading {
	return label.Reading{Producer: producer, Wine: wine, Cuvee: cuvee, Region: region, Vintage: vintage}
}

// bottle was confirmed exactly as the model read it at intake.
func bottle(id int64, shelf int, c label.Reading) Bottle {
	return Bottle{ID: id, Shelf: shelf, Confirmed: c, Read: &c}
}

// manual was typed in without a photo.
func manual(id int64, shelf int, c label.Reading) Bottle {
	return Bottle{ID: id, Shelf: shelf, Confirmed: c}
}

// readAs was confirmed as c after the model had read r at intake.
func readAs(id int64, shelf int, c, r label.Reading) Bottle {
	return Bottle{ID: id, Shelf: shelf, Confirmed: c, Read: &r}
}

// show prints a result as "certain [1 2]@3:1.00": bottle IDs, shelf and score of each candidate, best first.
func show(res Result) string {
	var parts []string
	if res.Certain {
		parts = append(parts, "certain")
	}
	for _, c := range res.Candidates {
		parts = append(parts, fmt.Sprintf("%v@%d:%.2f", c.BottleIDs, c.Shelf, c.Score))
	}
	return strings.Join(parts, " ")
}

func kiefer(vintage int) label.Reading { return rd("Kiefer", "Chardonnay", "Kalkstein", "", vintage) }

func alta(number string) label.Reading {
	return rd("La Rioja Alta", "Gran Reserva "+number, "", "Rioja", 2015)
}

var (
	cynanque  = rd("Mas de Cynanque", "Saint-Chinian", "Carissimo", "", 0)
	cymarque  = rd("Mas de Cymarque", "Saint-Chinian", "Carissimo", "", 0)
	bussia    = rd("Vinory", "Barolo", "Bussia", "", 2021)
	barolo    = rd("Vinory", "Barolo", "", "", 2021)
	arneis    = rd("Vinory", "Roero Arneis", "", "", 2024)
	muga      = rd("Muga", "Reserva", "", "Rioja", 2021)
	especial  = rd("Muga", "Reserva", "Selección Especial", "Rioja", 2021)
	mugaPlain = rd("Muga", "Reserva", "", "", 2021)
	lagunilla = rd("Lagunilla", "Gran Reserva", "", "Rioja", 2018)
	crimes    = rd("19 Crimes", "The Uprising", "", "", 0)
)

func TestFind(t *testing.T) {
	cases := []struct {
		name    string
		reading label.Reading
		cabinet []Bottle
		want    string
	}{
		// The vintage table of the spec, row by row.
		{"vintage read and confirmed are equal", kiefer(2021), []Bottle{bottle(1, 3, kiefer(2021))}, "certain [1]@3:1.00"},
		{"no vintage read, none at intake, owner typed one", kiefer(0), []Bottle{readAs(1, 3, kiefer(2019), kiefer(0))}, "certain [1]@3:1.00"},
		{"no vintage read, intake had one", kiefer(0), []Bottle{bottle(1, 3, kiefer(2019))}, "[1]@3:1.00"},
		{"no vintage read, manual entry without vintage", kiefer(0), []Bottle{manual(1, 3, kiefer(0))}, "certain [1]@3:1.00"},
		{"no vintage read, manual entry with vintage", kiefer(0), []Bottle{manual(1, 3, kiefer(2019))}, "[1]@3:1.00"},
		{"vintage read, confirmed vintage empty", kiefer(2021), []Bottle{bottle(1, 3, kiefer(0))}, "[1]@3:1.00"},
		{"vintage read, another year confirmed", kiefer(2021), []Bottle{bottle(1, 3, kiefer(2019))}, "[1]@3:1.00"},
		{"another letter is another wine", rd("Weingut", "Riesling", "L", "", 2020), []Bottle{bottle(1, 3, rd("Weingut", "Riesling", "M", "", 2020))}, "[1]@3:1.00"},
		{"the same letter", rd("Weingut", "Riesling", "L", "", 2020), []Bottle{bottle(1, 3, rd("Weingut", "Riesling", "L", "", 2020))}, "certain [1]@3:1.00"},
		{"conflicting year comes last despite the best score", kiefer(2021),
			[]Bottle{bottle(1, 3, kiefer(2019)), manual(2, 4, rd("Kiefer", "Chardonnay", "", "", 0))}, "[2]@4:0.80 [1]@3:1.00"},
		{"one bottle of the group had a year at intake", kiefer(0),
			[]Bottle{readAs(1, 3, kiefer(2019), kiefer(0)), bottle(2, 3, kiefer(2019))}, "[1 2]@3:1.00"},

		{"two vintages, the one read on top", kiefer(2019),
			[]Bottle{bottle(1, 3, kiefer(2020)), bottle(2, 3, kiefer(2019))}, "[2]@3:1.00 [1]@3:1.00"},
		{"the vintage read comes before a bottle without vintage", kiefer(2021),
			[]Bottle{manual(1, 3, kiefer(0)), bottle(2, 3, kiefer(2021))}, "[2]@3:1.00 [1]@3:1.00"},
		{"two vintages, none read", kiefer(0),
			[]Bottle{readAs(1, 3, kiefer(2020), kiefer(0)), readAs(2, 3, kiefer(2019), kiefer(0))}, "[2]@3:1.00 [1]@3:1.00"},

		{"duplicates on one shelf", kiefer(2021),
			[]Bottle{bottle(2, 3, kiefer(2021)), bottle(1, 3, kiefer(2021))}, "certain [1 2]@3:1.00"},
		{"duplicates on two shelves", kiefer(2021),
			[]Bottle{bottle(3, 5, kiefer(2021)), bottle(2, 3, kiefer(2021)), bottle(1, 5, kiefer(2021))}, "[2]@3:1.00 [1 3]@5:1.00"},

		{"Cymarque read, Cynanque confirmed", cymarque, []Bottle{bottle(1, 3, cynanque)}, "[1]@3:1.00"},
		{"Cymarque read again after a Cymarque intake", cymarque, []Bottle{readAs(1, 3, cynanque, cymarque)}, "[1]@3:1.00"},
		{"earlier misreading alone lists the bottle", rd("Uprising", "Red Wine", "", "", 0),
			[]Bottle{readAs(1, 3, crimes, rd("Uprising", "Red Wine", "", "", 0))}, "[1]@3:1.00"},
		{"same misreading without the intake reading is only a guess", rd("Uprising", "Red Wine", "", "", 0), []Bottle{manual(1, 3, crimes)}, "[1]@3:0.33"},

		{"904 read, only 890 in the cabinet", alta("904"), []Bottle{bottle(1, 3, alta("890"))}, "[1]@3:0.75"},
		{"904 read, 890 and 904 in the cabinet", alta("904"),
			[]Bottle{bottle(1, 3, alta("890")), bottle(2, 3, alta("904"))}, "[2]@3:1.00 [1]@3:0.75"},

		{"Barolo Bussia read, Roero Arneis also there", bussia,
			[]Bottle{bottle(1, 3, bussia), bottle(2, 4, arneis)}, "certain [1]@3:1.00"},
		{"Roero Arneis read, Barolo Bussia also there", arneis,
			[]Bottle{bottle(1, 3, bussia), bottle(2, 4, arneis)}, "certain [2]@4:1.00"},
		{"appellation repeated as region on both Vinory wines", rd("Vinory", "Barolo", "Bussia", "Barolo", 2021),
			[]Bottle{bottle(1, 3, rd("Vinory", "Barolo", "Bussia", "Barolo", 2021)), bottle(2, 4, rd("Vinory", "Roero Arneis", "", "Roero", 2024))},
			"certain [1]@3:1.00"},
		{"Barolo Bussia read, only Roero Arneis in the cabinet: a guess", bussia, []Bottle{bottle(2, 4, arneis)}, "[2]@4:0.33"},
		{"Barolo read, Barolo Bussia in the cabinet", barolo, []Bottle{bottle(1, 3, bussia)}, "[1]@3:0.80"},
		{"Barolo Bussia read, plain Barolo in the cabinet", bussia, []Bottle{bottle(2, 3, barolo)}, "[2]@3:0.80"},
		{"Barolo read, both Barolos in the cabinet", barolo,
			[]Bottle{bottle(1, 3, bussia), bottle(2, 3, barolo)}, "[2]@3:1.00 [1]@3:0.80"},
		{"Barolo Bussia read, both Barolos in the cabinet", bussia,
			[]Bottle{bottle(1, 3, bussia), bottle(2, 3, barolo)}, "[1]@3:1.00 [2]@3:0.80"},

		{"Selección Especial lost, both Muga wines there", muga,
			[]Bottle{bottle(1, 3, muga), bottle(2, 3, especial)}, "[1]@3:1.00 [2]@3:0.67"},
		{"a wine that contains the reading is listed below the threshold", mugaPlain,
			[]Bottle{bottle(1, 3, mugaPlain), bottle(2, 3, rd("Bodegas Muga", "Reserva", "Selección Especial", "", 2021))},
			"[1]@3:1.00 [2]@3:0.57"},

		{"a wine that the reading contains is listed below the threshold", rd("Bodegas Muga", "Reserva", "Selección Especial", "", 2021),
			[]Bottle{bottle(1, 3, mugaPlain), bottle(2, 3, rd("Bodegas Muga", "Reserva", "Selección Especial", "", 2021))},
			"[2]@3:1.00 [1]@3:0.57"},

		{"Rioja read as wine, confirmed as region", rd("Muga", "Rioja Reserva", "", "", 2021), []Bottle{bottle(1, 3, muga)}, "certain [1]@3:1.00"},
		{"Rioja read as producer, confirmed as region", rd("Muga Rioja", "Reserva", "", "", 2021), []Bottle{bottle(1, 3, muga)}, "certain [1]@3:1.00"},
		{"Rioja read as region, confirmed as wine", muga, []Bottle{bottle(1, 3, rd("Muga", "Rioja Reserva", "", "", 2021))}, "certain [1]@3:1.00"},

		{"invented region in the reading", rd("Mas de Cynanque", "Saint-Chinian", "Carissimo", "Languedoc", 0),
			[]Bottle{bottle(1, 3, cynanque)}, "certain [1]@3:1.00"},
		{"invented region against a printed one", rd("Mas de Cynanque", "Saint-Chinian", "Carissimo", "Languedoc", 0),
			[]Bottle{bottle(1, 3, rd("Mas de Cynanque", "", "Carissimo", "Saint-Chinian", 0))}, "certain [1]@3:1.00"},
		// Beyond the spec: two wines of one producer that differ only in the appellation, which the model also gave as region.
		{"different appellations hidden as regions", rd("Domaine Dupont", "Chablis", "", "Chablis", 2022),
			[]Bottle{bottle(1, 3, rd("Domaine Dupont", "Meursault", "", "Meursault", 2022))}, "[1]@3:1.00"},

		{"different regions and nothing else", rd("Domaine Dupont", "", "", "Chablis", 2022),
			[]Bottle{bottle(1, 3, rd("Domaine Dupont", "", "", "Meursault", 2022))}, "[1]@3:1.00"},
		{"another appellation, the cabinet's one is in the producer name", rd("Marchesi di Barolo", "Barbaresco Riserva", "", "Barbaresco", 2016),
			[]Bottle{bottle(1, 3, rd("Marchesi di Barolo", "Barolo Riserva", "", "Barolo", 2016))}, "[1]@3:1.00"},
		{"Pommard of Château de Meursault against its Meursault", rd("Château de Meursault", "Pommard Premier Cru", "", "Pommard", 2019),
			[]Bottle{bottle(1, 3, rd("Château de Meursault", "Meursault Premier Cru", "", "Meursault", 2019))}, "[1]@3:1.00"},
		{"another appellation, given as region only", rd("Marchesi di Barolo", "Riserva", "", "Barbaresco", 2016),
			[]Bottle{bottle(1, 3, rd("Marchesi di Barolo", "Riserva", "", "Barolo", 2016))}, "[1]@3:1.00"},
		{"appellation lost, confirmed as wine and region", rd("Domaine Dupont", "", "", "", 2022),
			[]Bottle{bottle(1, 3, rd("Domaine Dupont", "Meursault", "", "Meursault", 2022))}, "[1]@3:1.00"},
		{"appellation read as wine and region, confirmed without it", rd("Domaine Dupont", "Chablis", "", "Chablis", 2022),
			[]Bottle{bottle(1, 3, rd("Domaine Dupont", "", "", "", 2022))}, "[1]@3:1.00"},
		{"region added to a name that holds the same word", alta("904"),
			[]Bottle{bottle(1, 3, rd("La Rioja Alta", "Gran Reserva 904", "", "", 2015))}, "certain [1]@3:1.00"},
		{"appellation as region only, confirmed as wine and region", rd("Vinory", "Bussia", "", "Barolo", 2021),
			[]Bottle{bottle(1, 3, rd("Vinory", "Barolo", "Bussia", "Barolo", 2021))}, "certain [1]@3:1.00"},

		// Guesses: with nothing on the list, the wines that share a word are shown. Never certain.
		{"no word in common", kiefer(2021), []Bottle{bottle(1, 3, bussia)}, ""},
		{"at most five guesses, best first", rd("Vinory", "Gavi", "", "", 0),
			[]Bottle{manual(1, 1, rd("Vinory", "Barolo", "Bussia", "", 0)), manual(2, 2, rd("Vinory", "Roero Arneis", "", "", 0)),
				manual(3, 3, rd("Vinory", "Barolo", "", "", 0)), manual(4, 4, rd("Vinory", "Barbera d'Alba Superiore Riserva", "", "", 0)),
				manual(5, 5, rd("Vinory", "Langhe Nebbiolo", "", "", 0)), manual(6, 6, rd("Vinory", "Dolcetto", "", "", 0))},
			"[3]@3:0.50 [6]@6:0.50 [2]@2:0.40 [1]@1:0.40 [5]@5:0.40"},
		{"a guess takes the better of confirmed text and intake reading", rd("Uprising", "Red Wine", "", "", 0),
			[]Bottle{readAs(1, 3, crimes, rd("19 Crimes", "The Uprising", "Red Blend Rum Barrel", "", 0))}, "[1]@3:0.40"},
		{"only a region word read: guessed with the region words kept", rd("", "Barolo", "", "", 0),
			[]Bottle{bottle(1, 3, rd("Vinory", "Barolo", "", "Barolo", 2021))}, "[1]@3:0.67"},
		{"a listed wine hides the guesses", rd("", "Barolo", "", "", 0),
			[]Bottle{bottle(1, 3, rd("Vinory", "Barolo", "", "Barolo", 2021)), bottle(2, 4, rd("Borgogno", "Barolo Riserva", "", "", 2018))}, "[2]@4:0.50"},

		{"a word shared only through the region field is a guess", rd("", "Barolo Riserva", "", "", 0),
			[]Bottle{bottle(1, 3, rd("Borgogno", "Barolo", "", "Barolo", 0))}, "[1]@3:0.50"},
		{"empty cabinet", kiefer(2021), nil, ""},
		{"empty reading", label.Reading{}, []Bottle{manual(1, 3, label.Reading{}), bottle(2, 3, bussia)}, ""},
		{"one word is never certain", rd("Muga", "", "", "", 0), []Bottle{manual(1, 3, rd("Muga", "", "", "", 0))}, "[1]@3:1.00"},
		{"a four-letter word must match exactly", rd("Mura", "Reserva", "", "", 2021), []Bottle{bottle(1, 3, mugaPlain)}, "[1]@3:0.50"},
		{"a five-letter word may match approximately", rd("Vinory", "Roera Arneis", "", "", 2024),
			[]Bottle{bottle(1, 3, bussia), bottle(2, 4, arneis)}, "[2]@4:1.00"},
		{"a quarter of the longer word, in both directions", rd("Mas de Cymaque", "Saint-Chinian", "Carissimo", "", 0),
			[]Bottle{bottle(1, 3, rd("Mas de Cynanque", "Saint-Chinian", "Carisso", "", 0))}, "[1]@3:1.00"},
		{"each word is used once, in the best combination", rd("Barolo", "Parola", "", "", 0),
			[]Bottle{manual(1, 3, rd("Barola", "Barolo", "", "", 0))}, "[1]@3:1.00"},
		{"a word repeated in two fields counts once", rd("Muga", "Muga Reserva", "", "", 2021), []Bottle{bottle(1, 3, mugaPlain)}, "certain [1]@3:1.00"},
		{"Bin 8 read, Bin 2 in the cabinet", rd("Penfolds", "Bin 8", "", "", 2020), []Bottle{bottle(1, 3, rd("Penfolds", "Bin 2", "", "", 2020))}, "[1]@3:0.67"},
		{"a long word with digits must match exactly", rd("Penfolds", "Bin389", "Cabernet Shiraz", "", 2020),
			[]Bottle{bottle(1, 3, rd("Penfolds", "Bin309", "Cabernet Shiraz", "", 2020))}, "[1]@3:0.75"},

		// The threshold of 0.6.
		{"two of three words", rd("Vinory", "Barolo", "Bossio", "", 2021), []Bottle{bottle(1, 3, bussia)}, "[1]@3:0.67"},
		{"three of five words", rd("Mas de Cynanque", "Carissimo", "Rouge Bio", "", 0),
			[]Bottle{bottle(1, 3, cynanque), manual(2, 4, rd("Rouge Bio", "", "", "", 0))}, "[1]@3:0.60 [2]@4:0.57"},
		{"Gran Reserva alone does not list another Rioja", alta("904"),
			[]Bottle{bottle(1, 3, lagunilla), bottle(2, 4, alta("904"))}, "certain [2]@4:1.00"},
		// Known limit: with Rioja in the name on both sides and in no region field, three shared words give 0.67.
		{"Gran Reserva Rioja without any region blocks", rd("La Rioja Alta", "Gran Reserva 904", "", "", 2015),
			[]Bottle{bottle(1, 3, rd("La Rioja Alta", "Gran Reserva 904", "", "", 2015)), bottle(2, 3, rd("Lagunilla", "Gran Reserva Rioja", "", "", 2018))},
			"[1]@3:1.00 [2]@3:0.67"},

		{"case, accents and punctuation", rd("MUGA,", "RESERVA \u2014 Seleccio\u0301n-Especial", "", "", 2021),
			[]Bottle{bottle(1, 3, rd("Muga", "Reserva", "Selección Especial", "", 2021))}, "certain [1]@3:1.00"},
		{"year in the text equals the vintage", rd("Muga", "Reserva 2021", "", "", 2021), []Bottle{bottle(1, 3, mugaPlain)}, "certain [1]@3:1.00"},
		{"legal phrase", rd("Vinory", "Barolo DOCG Denominazione di Origine Controllata e Garantita", "Bussia", "", 2021),
			[]Bottle{bottle(1, 3, bussia)}, "certain [1]@3:1.00"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := Find(c.reading, c.cabinet)
			if got := show(res); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			for _, cand := range res.Candidates {
				for _, b := range c.cabinet {
					if b.ID == cand.BottleIDs[0] && cand.Wine != b.Confirmed {
						t.Errorf("candidate %v shows %+v, want the confirmed text %+v", cand.BottleIDs, cand.Wine, b.Confirmed)
					}
				}
			}
		})
	}
}

// The ten labels of labeltest2.py (KEY). KEY holds words and vintages only: the split into fields is an assumption.
var tenLabels = []struct {
	file    string
	reading label.Reading
	region  string // a region that the model could add
}{
	{"212321", bussia, "Piemonte"},
	{"212334", cynanque, "Languedoc"},
	{"212346", rd("La Rioja Alta", "Gran Reserva 904", "", "", 2015), "Rioja"},
	{"212401", lagunilla, "Rioja"},
	{"212413", crimes, "South Eastern Australia"},
	{"212421", rd("Muga", "Selección Especial", "", "Rioja", 2021), "Rioja"},
	{"212436", rd("Bretonnière", "Muscadet", "", "", 0), "Loire"},
	{"212446", arneis, "Piemonte"},
	{"212453", kiefer(2019), "Baden"},
	{"212457", rd("Delorme", "Crémant", "Terroirs des Fruits", "", 0), "Bourgogne"},
}

// Each label, read again exactly as at intake, must be certain with all ten in the cabinet.
func TestFindTenLabels(t *testing.T) {
	for _, withRegion := range []bool{false, true} {
		var cabinet []Bottle
		for i, l := range tenLabels {
			if withRegion {
				l.reading.Region = l.region
			}
			cabinet = append(cabinet, bottle(int64(i+1), i+1, l.reading))
		}
		for i, l := range tenLabels {
			want := fmt.Sprintf("certain [%d]@%d:1.00", i+1, i+1)
			if got := show(Find(*cabinet[i].Read, cabinet)); got != want {
				t.Errorf("%s, regions added %v: got %q, want %q", l.file, withRegion, got, want)
			}
		}
	}
}

func TestGroupKey(t *testing.T) {
	cases := []struct {
		name string
		a, b label.Reading
		same bool
	}{
		{"case, accents, punctuation and stop words", especial, rd("MUGA", "reserva", "de la Seleccion-Especial", "rioja", 2021), true},
		{"words moved between producer, wine and cuvee", bussia, rd("Vinory Barolo", "", "Bussia", "", 2021), true},
		{"region repeated in the wine", muga, rd("Muga", "Rioja Reserva", "", "Rioja", 2021), true},
		{"another vintage", kiefer(2019), kiefer(2020), false},
		{"another region", muga, mugaPlain, false},
		{"another word", bussia, barolo, false},
		{"a word is not a region", rd("Muga Rioja", "", "", "", 0), rd("Muga", "", "", "Rioja", 0), false},
		{"a year in the text is not a vintage", rd("Muga 2021", "", "", "", 0), rd("Muga", "", "", "", 2021), false},
		{"an elision is dropped", rd("Château d'Yquem", "", "", "", 0), rd("Chateau Yquem", "", "", "", 0), true},
		{"an abbreviation is dropped", rd("La Rioja Alta S.A.", "Rioja D.O.C.", "", "", 0), rd("La Rioja Alta", "Rioja", "", "", 0), true},
		{"a small word is dropped", rd("Pinot e Merlot", "", "", "", 0), rd("Pinot Merlot", "", "", "", 0), true},
		{"a letter is a name", rd("Weingut", "Riesling", "Cuvée A", "", 2020), rd("Weingut", "Riesling", "Cuvée B", "", 2020), false},
		{"a letter that one side lacks", rd("G de Château Guiraud", "Sauternes", "", "", 2020), rd("Château Guiraud", "Sauternes", "", "", 2020), false},
		{"a one-digit word is kept", rd("Penfolds", "Bin 8", "", "", 2020), rd("Penfolds", "Bin 2", "", "", 2020), false},
		{"a Roman numeral is kept", rd("Faustino I", "Gran Reserva", "", "", 2010), rd("Faustino V", "Gran Reserva", "", "", 2010), false},
		{"the Roman numerals v and x are both kept", rd("Faustino V", "Gran Reserva", "", "", 2010), rd("Faustino X", "Gran Reserva", "", "", 2010), false},
		{"the Roman numeral v is not dropped", rd("Faustino V", "Gran Reserva", "", "", 2010), rd("Faustino", "Gran Reserva", "", "", 2010), false},
		{"the Roman numeral x is not dropped", rd("Faustino X", "Gran Reserva", "", "", 2010), rd("Faustino", "Gran Reserva", "", "", 2010), false},
		{"a zero is a word, not a missing vintage", rd("Dosage 0", "", "", "", 0), rd("Dosage", "", "", "", 0), false},
		{"a separator in the text does not move a word", rd("Muga|Rioja", "", "", "", 0), rd("Muga", "", "", "Rioja", 0), false},
	}
	for _, c := range cases {
		if got := GroupKey(c.a) == GroupKey(c.b); got != c.same {
			t.Errorf("%s: keys %q and %q, same = %v, want %v", c.name, GroupKey(c.a), GroupKey(c.b), got, c.same)
		}
	}
}

// Hostile text must not panic, and the result must not depend on the order of the cabinet.
func TestFindHostileAndOrder(t *testing.T) {
	long := strings.Repeat("Château d'Yquem-", 13)[:200]
	texts := []string{
		"", " ", "null", "|", "a", long, long[:199] + "x",
		strings.Repeat("é", 200), strings.Repeat("e\u0301", 100), strings.Repeat("ab cd ", 33),
		"\xff\xfe\x00", "\u200d\u202e\u00ad", "Mu\u200dga Reserva", "ＭＵＧＡ ９０４", "ßtraße Ærø Łódź", "葡萄酒 赤", "🍷🍷 🍾", "İstanbul ǅ",
	}
	var readings []label.Reading
	for i, s := range texts {
		u := texts[(i+1)%len(texts)]
		readings = append(readings, rd(s, s, s, s, 0), rd(s, u, "", "", 2021), rd("", "", u, s, -1), rd("Muga", s, "", u, 1<<62))
	}
	readings = append(readings, bussia, barolo, arneis, muga, especial, cymarque, cynanque, alta("904"), alta("890"))

	var cabinet []Bottle
	for i, r := range readings {
		other := readings[(i+7)%len(readings)]
		cabinet = append(cabinet, bottle(int64(3*i+1), i%12, r), manual(int64(3*i+2), (i+1)%12, r), readAs(int64(3*i+3), i%12, r, other))
	}
	rng := rand.New(rand.NewSource(1))
	for _, r := range readings {
		want := Find(r, cabinet)
		if want.Certain && len(want.Candidates) != 1 {
			t.Errorf("%+v: certain with %d candidates", r, len(want.Candidates))
		}
		seen := map[int64]bool{}
		for _, c := range want.Candidates {
			for _, id := range c.BottleIDs {
				if seen[id] {
					t.Errorf("%+v: bottle %d listed twice", r, id)
				}
				seen[id] = true
			}
		}
		shuffled := append([]Bottle(nil), cabinet...)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		if got := Find(r, shuffled); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v: the result depends on the order of the cabinet:\n got %s\nwant %s", r, show(got), show(want))
		}
	}
}

// The first cases are real readings of 2026-12-23: the whole photo, then the middle of it.
func TestDoubt(t *testing.T) {
	riesling := rd("Morgenstern", "Riesling", "Wongraver", "Kalkstein", 2024)
	halvor := rd("HALVOR BAKKE", "BLANC DE BLANCS", "HVERDAGSBOBLER", "FRANCE", 0)
	for name, c := range map[string]struct {
		first, second label.Reading
		want          string
	}{
		"a region from the bottle beside it": {riesling, rd("Morgenstern", "Riesling", "Wangravel", "Dry", 2024), "Kalkstein"},
		"each reading has its own half":      {halvor, rd("HALVOR BAKKE", "BLANC DE BLANCS", "Brut", "FRANCE", 0), "HVERDAGSBOBLER"},
		"small print the second time":        {rd("Arianna Occhipinti", "Il Frappato", "", "Sicily", 2021), rd("Az. Agr. Arianna Occhipinti", "Il Frappato", "", "Sicily", 2021), ""},
		"the year as a name":                 {rd("LAGUNILLA", "GRAN RESERVA", "", "RIOJA", 2018), rd("LAGUNILLA", "GRAN RESERVA", "2018", "RIOJA", 2018), ""},
		"names in other fields":              {rd("Campo Viejo", "Rioja", "Reserva", "ESPAÑA", 2020), rd("CAMPO VIEJO", "RIOJA RESERVA", "", "Fuenmayor", 2020), ""},
		"one letter apart":                   {rd("Alois Kiefer", "Chardonnay vom Kalkstein", "", "", 2019), rd("Alois Kiefer", "Chardonnay vom Kallkstein", "", "", 2019), ""},
		"nothing in the middle":              {rd("Completo", "", "", "", 0), rd("", "", "", "", 0), ""},
		"another year":                       {kiefer(2019), kiefer(2016), "2019"},
		"a year on one reading only":         {kiefer(2019), kiefer(0), ""},
	} {
		if got := strings.Join(Doubt(c.first, c.second), " "); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
