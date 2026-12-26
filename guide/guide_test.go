package guide

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"vinskap/label"
	"vinskap/match"
)

func TestFor(t *testing.T) {
	red, white := label.Origin{Kind: "red"}, label.Origin{Kind: "white"}
	for _, c := range []struct {
		wine label.Reading
		o    label.Origin
		want string
	}{
		{label.Reading{Producer: "VINORY", Wine: "BAROLO", Cuvee: "BUSSIA", Region: "Piedmont", Vintage: 2021}, red, "Barolo"},
		{label.Reading{Producer: "Marchesi di Barolo", Wine: "Barbaresco"}, red, "Barbaresco"},
		{label.Reading{Producer: "Vinory", Wine: "Barbera d'Asti", Region: "Asti"}, label.Origin{Kind: "sparkling"}, "Barbera d'Asti"},
		{label.Reading{Wine: "Asti Spumante"}, label.Origin{Kind: "sparkling"}, "Moscato d'Asti og Asti"},
		{label.Reading{Producer: "LAGUNILLA", Wine: "GRAN RESERVA", Region: "RIOJA", Vintage: 2018}, label.Origin{}, "Rioja Gran Reserva"},
		{label.Reading{Producer: "Muga", Wine: "Reserva", Region: "Rioja"}, label.Origin{}, "Rioja Reserva"},
		{label.Reading{Producer: "Muga", Wine: "Rioja", Cuvee: "Selección Especial", Region: "Rioja"}, red, "rød Rioja"},
		{label.Reading{Producer: "Muga", Wine: "Rioja"}, white, "hvit Rioja"},
		{label.Reading{Wine: "Rioja Reserva Blanco"}, label.Origin{}, ""},
		{label.Reading{Wine: "Muscadet Sèvre & Maine", Cuvee: "Sur Lie"}, white, "Muscadet Sèvre et Maine sur lie"},
		{label.Reading{Wine: "Crémant de Bourgogne", Cuvee: "Blanc de Noirs"}, label.Origin{}, "Crémant de Bourgogne"},
		{label.Reading{Wine: "Chardonnay vom Kalkstein"}, label.Origin{Kind: "white", Country: "Germany"}, "tysk Chardonnay"},
		{label.Reading{Wine: "Chardonnay"}, white, "Chardonnay"},
		{label.Reading{Producer: "Domaine du Vieux Lazaret", Wine: "Châteauneuf-du-Pape", Region: "Châteauneuf-du-Pape"}, red, "rød Châteauneuf-du-Pape"},
		{label.Reading{Wine: "Châteauneuf-du-Pape"}, white, ""},
		{label.Reading{Producer: "Arianna Occhipinti", Wine: "Il Frappato", Cuvee: "Terre Siciliane", Region: "Sicily"}, red, "Frappato"},
		{label.Reading{Wine: "Nero d'Avola Frappato"}, red, ""},
		{label.Reading{Producer: "Completo"}, label.Origin{Kind: "red", Country: "Italy"}, "Completo fra Carussin"},
		{label.Reading{Producer: "Carussin", Wine: "Completo"}, label.Origin{Kind: "red", Country: "Italy"}, "Completo fra Carussin"},
		{label.Reading{Producer: "Completo"}, label.Origin{Kind: "red", Country: "Spain"}, ""},
		{label.Reading{Producer: "Marchesi di Barolo"}, red, ""},
		{label.Reading{Producer: "LOUIS BELLEVUE", Wine: "CÔTES-DU-RHÔNE", Cuvee: "Sélection Spéciale", Region: "RHÔNE VALLEY"}, red, "rød Côtes-du-Rhône"},
		{label.Reading{Wine: "Côtes du Rhône Villages"}, red, "rød Côtes-du-Rhône Villages"},
		{label.Reading{Producer: "Wongraven", Wine: "Riesling", Cuvee: "Morgenstern"}, label.Origin{Kind: "white", Country: "Germany"}, "tysk Riesling"},
		{label.Reading{Producer: "Trimbach", Wine: "Riesling"}, label.Origin{Kind: "white", Country: "France"}, "Riesling"},
		{label.Reading{Producer: "HALVOR BAKKE", Wine: "BLANC DE BLANCS", Cuvee: "Brut"}, label.Origin{Kind: "sparkling"}, "Hverdagsbobler fra Halvor Bakke"},
		{label.Reading{Producer: "Ruinart", Wine: "Blanc de Blancs"}, label.Origin{Kind: "sparkling"}, ""},
		{label.Reading{Producer: "WAIZLI", Wine: "AROMA APPLES"}, white, "Aroma Apples fra Waizli"},
		{label.Reading{}, label.Origin{}, ""},
		// The types of 2026-12-25: the color comes from the model, the narrow type wins, and a word that means more than one thing does not decide.
		{label.Reading{Wine: "Sancerre"}, red, ""},
		{label.Reading{Wine: "Sancerre"}, white, "hvit Sancerre og Pouilly-Fumé"},
		{label.Reading{Wine: "Les Sétilles", Region: "Bourgogne"}, white, "hvit Bourgogne"},
		{label.Reading{Wine: "Les Ursulines", Region: "Bourgogne"}, red, "rød Bourgogne"},
		{label.Reading{Wine: "Pommard", Region: "Bourgogne"}, red, "rødvin fra landsbyene i Côte de Beaune"},
		{label.Reading{Wine: "Chorey-lès-Beaune", Region: "Bourgogne"}, red, "rød Bourgogne"},
		{label.Reading{Wine: "Meursault"}, red, ""},
		{label.Reading{Wine: "Chablis Premier Cru", Cuvee: "Montmains"}, white, "Chablis Premier Cru og Grand Cru"},
		{label.Reading{Wine: "Petit Chablis"}, white, "Petit Chablis"},
		{label.Reading{Wine: "Champagne", Cuvee: "Blanc de Blancs"}, label.Origin{Kind: "sparkling"}, "Champagne blanc de blancs"},
		{label.Reading{Wine: "Crozes-Hermitage"}, red, "rød Crozes-Hermitage og Saint-Joseph"},
		{label.Reading{Wine: "Hermitage"}, red, "rød Hermitage"},
		{label.Reading{Wine: "Montagne Saint-Émilion"}, red, ""},
		{label.Reading{Wine: "Dolcetto d'Asti"}, red, "Dolcetto"},
		{label.Reading{Wine: "Moscato d'Asti"}, label.Origin{Kind: "sweet"}, "Moscato d'Asti og Asti"},
		{label.Reading{Wine: "Barbera", Region: "Piemonte"}, red, "Barbera fra Piemonte"},
		{label.Reading{Wine: "Vino Nobile di Montepulciano"}, red, "Vino Nobile di Montepulciano"},
		{label.Reading{Wine: "Montepulciano d'Abruzzo"}, red, "Montepulciano d'Abruzzo"},
		{label.Reading{Wine: "Pinot Grigio", Region: "Veneto"}, white, "Pinot Grigio og Pinot Gris"},
		{label.Reading{Wine: "Pinot Grigio Ramato"}, white, ""},
		{label.Reading{Wine: "Rosso di Toscana"}, red, "rødvin fra Toscana"},
		{label.Reading{Wine: "Vermentino", Region: "Toscana"}, white, ""},
		{label.Reading{Wine: "Ripasso della Valpolicella"}, red, "Valpolicella Ripasso"},
		{label.Reading{Wine: "Garnacha Cariñena", Region: "Priorat"}, red, "Priorat"},
		{label.Reading{Producer: "Torres", Wine: "Sangre de Toro"}, label.Origin{Kind: "red", Country: "Spain"}, ""},
		{label.Reading{Wine: "Vintage Port", Cuvee: "Bottled in 2018"}, label.Origin{Kind: "fortified"}, "vintage port"},
		{label.Reading{Wine: "Late Bottled Vintage Port"}, label.Origin{Kind: "fortified"}, "ruby port og LBV"},
		{label.Reading{Wine: "Tinto Fino", Region: "Ribera del Duero"}, red, "rød Ribera del Duero"},
		{label.Reading{Wine: "Tinto", Cuvee: "Estágio em madeira", Region: "Alentejo"}, label.Origin{Kind: "red", Country: "Portugal"}, "rød Alentejo"},
		{label.Reading{Wine: "Riesling Spätlese trocken"}, label.Origin{Kind: "white", Country: "Germany"}, "Riesling trocken"},
		{label.Reading{Wine: "Riesling Kabinett"}, label.Origin{Kind: "white", Country: "Germany"}, "Riesling Kabinett og Spätlese"},
		{label.Reading{Wine: "Riesling trocken", Region: "Wachau"}, label.Origin{Kind: "white", Country: "Austria"}, "østerriksk Riesling"},
		{label.Reading{Wine: "Cabernet Franc"}, label.Origin{Kind: "red", Country: "USA"}, ""},
		{label.Reading{Wine: "Shiraz Cabernet Sauvignon"}, label.Origin{Kind: "red", Country: "South Africa"}, ""},
		{label.Reading{Wine: "Malbec Merlot"}, label.Origin{Kind: "red", Country: "Argentina"}, ""},
		{label.Reading{Wine: "Tokaji Aszú 5 Puttonyos"}, label.Origin{Kind: "sweet"}, "Tokaji Aszú"},
		{label.Reading{Wine: "Tokaji Furmint"}, label.Origin{Kind: "white", Country: "Hungary"}, "hvitvin fra Ungarn"},
		{label.Reading{Wine: "Zinfandel"}, label.Origin{Kind: "red", Country: "Italy"}, "Zinfandel"},
		{label.Reading{Wine: "White Zinfandel"}, label.Origin{Kind: "rosé", Country: "USA"}, ""},
		{label.Reading{Wine: "Whispering Angel"}, label.Origin{Kind: "rosé"}, "tørr rosé"},
		// The second round: a grape with an area, the same grape without one, and the wrong country.
		{label.Reading{Wine: "Garnacha", Region: "Campo de Borja"}, label.Origin{Kind: "red", Country: "Spain"}, "Garnacha fra Aragón"},
		{label.Reading{Wine: "Garnacha", Cuvee: "Old Vines"}, label.Origin{Kind: "red", Country: "Spain"}, "spansk Garnacha"},
		{label.Reading{Wine: "Rioja Garnacha"}, label.Origin{Kind: "red", Country: "Spain"}, "rød Rioja"},
		{label.Reading{Wine: "Garnacha Blanca"}, label.Origin{Kind: "white", Country: "Spain"}, ""},
		{label.Reading{Wine: "Verdejo", Region: "Rueda"}, label.Origin{Kind: "white", Country: "Spain"}, "Verdejo fra Rueda"},
		{label.Reading{Wine: "Verdejo", Region: "Castilla"}, label.Origin{Kind: "white", Country: "Spain"}, "Verdejo"},
		{label.Reading{Wine: "Godello", Region: "Bierzo"}, label.Origin{Kind: "white", Country: "Spain"}, "Godello"},
		{label.Reading{Wine: "Mencía", Region: "Bierzo"}, red, "rød Bierzo"},
		{label.Reading{Wine: "Pale Cream", Region: "Jerez"}, label.Origin{Kind: "fortified"}, ""},
		{label.Reading{Wine: "Cream", Region: "Jerez-Xérès-Sherry"}, label.Origin{Kind: "fortified"}, "søtet sherry: medium og cream"},
		{label.Reading{Wine: "Crémant de Bordeaux", Cuvee: "Rosé"}, label.Origin{Kind: "sparkling"}, ""},
		{label.Reading{Wine: "Côtes du Rhône"}, white, "hvit Côtes-du-Rhône"},
		{label.Reading{Wine: "Vermentino", Region: "Toscana"}, label.Origin{Kind: "white", Country: "Italy"}, "Vermentino"},
		{label.Reading{Wine: "Vermentino Nero", Region: "Toscana"}, label.Origin{Kind: "red", Country: "Italy"}, ""},
		{label.Reading{Wine: "Taurasi Riserva"}, label.Origin{Kind: "red", Country: "Italy"}, "Taurasi"},
		{label.Reading{Wine: "Aglianico del Vulture"}, label.Origin{Kind: "red", Country: "Italy"}, "Aglianico del Vulture"},
		{label.Reading{Wine: "Aglianico", Region: "Campania"}, label.Origin{Kind: "red", Country: "Italy"}, "Aglianico"}, // without the ageing of Taurasi
		{label.Reading{Wine: "Verdicchio Brut", Cuvee: "Metodo Classico"}, label.Origin{Kind: "sparkling", Country: "Italy"}, ""},
		{label.Reading{Wine: "Moscato d'Asti"}, label.Origin{Kind: "sparkling"}, "Moscato d'Asti og Asti"},
		{label.Reading{Wine: "Moscato Spumante Dolce"}, label.Origin{Kind: "sparkling"}, "søt musserende Moscato"},
		{label.Reading{Wine: "Muscat Brut"}, label.Origin{Kind: "sparkling"}, ""},
		{label.Reading{Wine: "Assyrtiko"}, label.Origin{Kind: "white", Country: "Australia"}, ""},
		{label.Reading{Wine: "Assyrtiko", Region: "Santorini"}, label.Origin{Kind: "white", Country: "Greece"}, "Assyrtiko fra Santorini"},
		{label.Reading{Wine: "Shiraz Cabernet", Region: "South Eastern Australia"}, label.Origin{Kind: "red", Country: "Australia"}, "Shiraz-Cabernet fra Australia"},
		{label.Reading{Wine: "Gewürztraminer", Region: "Alsace"}, white, "Gewürztraminer fra Alsace"},
	} {
		got := ""
		if e := For(c.wine, c.o); e != nil {
			got = e.Name
		}
		if got != c.want {
			t.Errorf("%+v %+v: %q, want %q", c.wine, c.o, got, c.want)
		}
	}
}

// The pages link from wine types to grapes and from stories to pictures by slug.
func TestGrapesAreComplete(t *testing.T) {
	for _, e := range entries {
		for _, slug := range slices.Concat(e.Main, e.Also) {
			if GrapeBySlug(slug) == nil {
				t.Errorf("%s: no grape %q", e.Name, slug)
			}
		}
	}
	seen := map[string]bool{}
	for _, g := range Grapes() {
		if seen[g.Slug] {
			t.Errorf("%s is there twice", g.Slug)
		}
		seen[g.Slug] = true
		for _, name := range g.label {
			if words := strings.Fields(name); !slices.Equal(match.Words(label.Reading{Wine: name}), slices.Sorted(slices.Values(words))) {
				t.Errorf("%s: %q is not written as package match prepares it", g.Slug, name)
			}
		}
		if slices.Contains([]string{g.Name, g.Say, g.Home, g.Lead, g.Notes, g.See, g.Smell, g.Taste}, "") || len(g.Stories) == 0 {
			t.Errorf("%s lacks a text", g.Slug)
		}
		for _, s := range g.Stories {
			if s.Title == "" || s.Text == "" || s.Source == "" || s.With != "" && GrapeBySlug(s.With) == nil {
				t.Errorf("%s: story %q is not complete", g.Slug, s.Title)
			}
		}
	}
}

func TestAreas(t *testing.T) {
	for _, a := range Areas() {
		if slices.Contains([]string{a.Slug, a.Name, a.Home, a.Lead, a.Land, a.Alt, a.Credit}, "") || len(a.Terms) == 0 || len(a.Stories) < 2 || AreaBySlug(a.Slug) == nil {
			t.Errorf("%s is not complete", a.Slug)
		}
		for _, g := range a.Grapes {
			if GrapeBySlug(g) == nil {
				t.Errorf("%s: unknown grape %q", a.Slug, g)
			}
		}
		for _, s := range a.Stories {
			if s.Title == "" || s.Text == "" || s.Source == "" {
				t.Errorf("%s: story %q is not complete", a.Slug, s.Title)
			}
		}
		for _, name := range a.label {
			if got := strings.Join(match.Words(label.Reading{Wine: name}), " "); len(strings.Fields(got)) != len(strings.Fields(name)) {
				t.Errorf("%s: %q is not written as package match prepares it: %q", a.Slug, name, got)
			}
		}
	}
	// An article about one place is not for a neighbour, nor for the same grape from another country.
	for want, c := range map[string]struct {
		wine label.Reading
		o    label.Origin
	}{
		"Godello":         {label.Reading{Wine: "Godello", Region: "Valdeorras"}, from("white", "Spain")},
		"rød Languedoc":   {label.Reading{Wine: "Languedoc"}, from("red", "France")},
		"spansk Albariño": {label.Reading{Wine: "Albariño"}, from("white", "Spain")},
		"":                {label.Reading{Wine: "Albariño", Region: "California"}, from("white", "USA")},
	} {
		got := ""
		if e := For(c.wine, c.o); e != nil {
			got = e.Name
		}
		if a := AreaOf(c.wine, c.o); a != nil || got != want {
			t.Errorf("%v: type %q, want %q, and the article %v", c.wine, got, want, a)
		}
	}
	for _, c := range []struct {
		wine label.Reading
		want string
	}{
		{label.Reading{Wine: "Saint-Chinian", Region: "Languedoc"}, "saint-chinian"},
		{label.Reading{Producer: "Vinory", Wine: "Barolo"}, "piemonte"},
		{label.Reading{Producer: "Carussin", Wine: "Barbera d'Asti"}, "piemonte"},
		{label.Reading{Producer: "Muga", Wine: "Reserva", Region: "Rioja"}, "rioja"},
		{label.Reading{Wine: "Riesling", Region: "Pfalz"}, "pfalz"},
		{label.Reading{Wine: "Il Frappato", Region: "Sicily"}, "sicilia"},
		{label.Reading{Wine: "Red Wine", Region: "South Eastern Australia"}, "sorost-australia"},
		{label.Reading{Wine: "Châteauneuf-du-Pape"}, "rhone"},
		{label.Reading{Producer: "Marchesi di Barolo", Wine: "Moscato"}, ""},          // the producer does not count
		{label.Reading{Wine: "Muscadet Sèvre et Maine", Region: "Loire"}, "muscadet"}, // it has an article of its own
		{label.Reading{Wine: "Muscadet", Region: "Vin de Loire"}, "muscadet"},
		{label.Reading{Wine: "Pouilly-Fumé"}, "loire"},
		{label.Reading{Wine: "Chianti Classico", Region: "Toscana"}, "toscana"},
		{label.Reading{Wine: "Montepulciano d'Abruzzo"}, ""}, // a grape, and not the town in Toscana
		{label.Reading{Wine: "Vino Nobile di Montepulciano"}, "toscana"},
		{label.Reading{Wine: "Saint-Émilion Grand Cru"}, "bordeaux"},
		{label.Reading{Wine: "Albariño", Region: "Rías Baixas"}, "rias-baixas"},
		{label.Reading{Wine: "Shiraz", Region: "Barossa, Australia"}, ""},
	} {
		got := ""
		if a := AreaOf(c.wine, label.Origin{}); a != nil {
			got = a.Slug
		}
		if got != c.want {
			t.Errorf("%v: area %q, want %q", c.wine, got, c.want)
		}
	}
}

// The years are counted from the vintage. A type without a source has none.
func TestYears(t *testing.T) {
	for _, e := range entries {
		if e.Name == "" || e.Kind == "" || e.Taste == "" || strings.HasSuffix(e.Taste, ".") || !slices.Contains(slices.Collect(maps.Values(kinds)), e.Kind) {
			t.Errorf("%s is not complete", e.Name)
		}
		for _, name := range append(append(e.any, e.words...), e.not...) { // or it never matches
			if got := match.Words(label.Reading{Wine: name}); !slices.Equal(got, slices.Sorted(slices.Values(strings.Fields(name)))) {
				t.Errorf("%s: %q is not written as package match prepares it: %q", e.Name, name, got)
			}
		}
		if e.From < 0 || e.To < e.From || e.To > 40 || e.From > 0 && e.To == 0 {
			t.Errorf("%s: %d to %d", e.Name, e.From, e.To)
		}
	}
}

func TestFind(t *testing.T) {
	for _, c := range []struct {
		wine  label.Reading
		o     label.Origin
		words []string
	}{
		{label.Reading{Producer: "Muga", Wine: "Rioja Reserva"}, label.Origin{}, []string{"Spania", "Rioja", "Tempranillo", "Grenache", "lammecarré"}},
		{label.Reading{Producer: "Vinory", Wine: "Barolo"}, label.Origin{}, []string{"Italia", "Piemonte", "Nebbiolo", "oksefilet"}},
		{label.Reading{Producer: "X", Wine: "Shiraz", Region: "Barossa"}, label.Origin{Country: "Australia"}, []string{"Australia", "Syrah"}}, // not in the guide
	} {
		got := Find(c.wine, c.o)
		for _, w := range c.words {
			if !strings.Contains(got, w) {
				t.Errorf("%v lacks %q: %q", c.wine, w, got)
			}
		}
	}
	if got := strings.TrimSpace(Find(label.Reading{Producer: "Merlot & Sons", Wine: "Table Wine"}, label.Origin{})); got != "" {
		t.Errorf("nothing is known about this wine: %q", got)
	}
}

func TestSpiritOf(t *testing.T) {
	for _, c := range []struct{ kind, maker, name, want string }{
		// A label often says only who made it.
		{"whisky", "Lagavulin", "16 Years Old", "islay"},
		{"whisky", "Talisker", "10", "highlands"},
		{"whisky", "", "Glenfiddich 12 Single Malt Scotch Whisky", "speyside"},
		{"whisky", "Macallan", "Highland Single Malt Scotch Whisky", "highlands"}, // the label may choose
		{"whisky", "William Grant & Sons", "The Balvenie DoubleWood", "speyside"},
		{"whisky", "Glen Grant", "10", "speyside"},
		{"whisky", "Grant's", "Triple Wood Blended Scotch Whisky", "blended-whisky"},
		{"whisky", "", "Islay Mist Blended Scotch Whisky", "blended-whisky"},
		{"whisky", "Highland Queen", "Blended Scotch Whisky", "blended-whisky"},
		{"whisky", "Highland Park", "12", "highlands"},
		{"whisky", "The Famous Grouse", "Scotch Whisky", "blended-whisky"},
		{"whisky", "Highland Distillers", "The Famous Grouse", "blended-whisky"}, // the name of a company is not a region
		{"whisky", "Sazerac", "Eagle Rare", "bourbon"},
		{"whisky", "Talisker", "Single Malt Scotch Whisky", "highlands"},
		{"whisky", "Kilkerran", "12", "lowlands"},
		{"whisky", "Unknown", "Single Malt Scotch Whisky", "skotsk-single-malt"},
		{"whisky", "Glen Moray", "Speyside Single Malt Bourbon Cask", "speyside"},
		{"whisky", "Unknown Glen", "Bourbon Cask Single Malt", ""},
		{"whisky", "Redbreast", "12", "irsk-whiskey"},
		{"whisky", "Jameson", "Blended Irish Whiskey", "irsk-whiskey"},
		{"whisky", "Maker's Mark", "Kentucky Straight Bourbon Whisky", "bourbon"},
		{"whisky", "Bulleit", "Rye", "rye"},
		{"whisky", "Jack Daniel's", "Old No. 7 Tennessee Whiskey", "tennessee-whiskey"},
		{"whisky", "Jack Daniel's", "Tennessee Rye", "rye"},
		{"whisky", "Nikka", "Coffey Grain", "japansk-whisky"},
		{"whisky", "Unknown", "Whisky", ""},
		{"gin", "Nikka", "Coffey Gin", "gin"},
		{"gin", "Gordon's", "London Dry Gin", "london-dry-gin"},
		{"gin", "Gordon's", "Premium Pink", "gin"},
		{"gin", "Bols", "Genever", "genever"},
		{"cognac or brandy", "Bache-Gabrielsen", "XO Fine Champagne", "cognac"},
		{"cognac or brandy", "Torres", "10 Imperial Brandy", "brandy"},
		{"cognac or brandy", "Nonino", "Grappa Moscato", "grappa"},
		{"cognac or brandy", "Unknown", "XO", ""}, // cognac and armagnac count the years differently
		{"aquavit", "Løiten", "Linie Aquavit", "fatlagret-akevitt"},
		{"aquavit", "Gilde", "Taffel Akevitt", "klar-akevitt"},
		{"aquavit", "Gilde", "Juleaquavit", "fatlagret-akevitt"},
		{"aquavit", "Unknown", "Aquavit", ""},
		{"vodka", "Absolut", "Vodka", "vodka"},
		{"vodka", "Absolut", "Vanilia", "vodka-med-smak"},
		{"vodka", "", "Rent Brennevin", "noytralt-brennevin"},
		{"rum", "Bacardí", "Carta Blanca", "rom"},
		{"rum", "Bacardí", "Razz", "krydret-rom"},
		{"rum", "Captain Morgan", "Dark Rum", "rom"},
		{"liqueur", "Baileys", "Espresso Coffee", "flotelikor"},
		{"cognac or brandy", "Bache-Gabrielsen", "Pineau des Charentes", ""},
		{"aquavit", "Aalborg", "Jubilæums Akvavit", ""}, // Danish, and the entry is about the Norwegian kind
		{"rum", "Clément", "Rhum Vieux Agricole", "rhum-agricole"},
		{"rum", "", "Cachaça 51", "cachaca"},
		{"tequila", "Casamigos", "Blanco", "tequila"},
		{"tequila", "Del Maguey", "Vida", "mezcal"},
		{"liqueur", "Baileys", "Original", "flotelikor"},
		{"liqueur", "Bols", "Advocaat", "eggelikor"},
		{"liqueur", "Bols", "Blue Curaçao", "appelsinlikor"},
		{"liqueur", "Kahlúa", "", "kaffelikor"},
		{"liqueur", "Luxardo", "Sambuca dei Cesari", "anis"},
		{"liqueur", "Jägermeister", "Orange", "bitter"},
		{"liqueur", "Lapponia", "Lakka", "likor"},
		{"other spirit", "Martini", "Rosso", "vermut"},
		{"other spirit", "Jinro", "Plum Soju", ""},
		{"beer or cider", "Lagavulin", "Ale", ""},
		{"", "Lagavulin", "16", ""},
	} {
		got := ""
		if s := SpiritOf(label.Drink{Kind: c.kind, Maker: c.maker, Name: c.name}); s != nil {
			got = s.Slug
		}
		if got != c.want {
			t.Errorf("%s, %s, %s: %q, want %q", c.kind, c.maker, c.name, got, c.want)
		}
	}
}

func TestSpiritsAreComplete(t *testing.T) {
	seen, groups := map[string]bool{}, map[string]bool{}
	last := ""
	for _, s := range Spirits() {
		if seen[s.Slug] || SpiritBySlug(s.Slug) == nil || slices.Contains([]string{s.Name, s.Group, s.Lead, s.Made, s.Rules}, "") {
			t.Errorf("%s is there twice or is not complete", s.Slug)
		}
		seen[s.Slug] = true
		if s.Group != last && groups[s.Group] {
			t.Errorf("%s: the group %q is split", s.Slug, s.Group)
		}
		last, groups[s.Group] = s.Group, true
		for _, line := range []string{s.Taste, s.Serve, s.Keeps} { // they stand in a table, without a stop
			if strings.HasSuffix(line, ".") {
				t.Errorf("%s: %q ends with a stop", s.Slug, line)
			}
		}
		for _, k := range s.kinds {
			if !slices.Contains(label.DrinkKinds, k) {
				t.Errorf("%s: unknown kind %q", s.Slug, k)
			}
		}
		if len(s.kinds) == 0 || len(s.words)+len(s.brands)+len(s.last) == 0 {
			t.Errorf("%s never matches", s.Slug)
		}
		for _, name := range slices.Concat(s.words, s.brands, s.not, s.last) {
			if got := match.Words(label.Reading{Wine: name}); len(got) == 0 && !slices.Contains(s.last, "") || !slices.Equal(got, slices.Sorted(slices.Values(strings.Fields(name)))) {
				t.Errorf("%s: %q is not written as package match prepares it: %q", s.Slug, name, got)
			}
		}
		for _, x := range s.Terms {
			if x.Name == "" || !strings.HasSuffix(x.Text, ".") {
				t.Errorf("%s: term %q is not complete", s.Slug, x.Name)
			}
		}
		for _, x := range s.Stories {
			if x.Title == "" || x.Text == "" || x.Source == "" {
				t.Errorf("%s: story %q is not complete", s.Slug, x.Title)
			}
		}
	}
}

// The words must be those that the model uses, or nothing is ever shown.
func TestPlanted(t *testing.T) {
	for o := range planted {
		if Kind(o) == "" || Country(o) == "" || Serve(o) == "" {
			t.Errorf("%v is not written as the model writes it", o)
		}
	}
	if got := Planted(label.Origin{Kind: "red", Country: "Spain"}); got != "Tempranillo, Garnacha og Bobal er mye dyrket i Spania" {
		t.Error(got)
	}
	if got := Planted(label.Origin{Kind: "red"}); got != "" {
		t.Error("nothing is known without a country:", got)
	}
}
