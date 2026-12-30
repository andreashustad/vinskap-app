package guide

import (
	"slices"

	"vinskap/label"
)

// entries is everything, the narrow types before the wide ones.
var entries = slices.Concat(classics, more, first, broad)

// The facts were checked against the pages named at each entry on 2026-12-23. Grapes and ageing come from the rules of the
// appellation. Fylde, friskhet and garvestoffer are typical for the grape, from winefolly.com/grapes unless noted.
// A line that no source supported is left out: do not fill it in from memory.

// Other colors than the usual one of an area.
var pale = []string{"blanco", "blanc", "bianco", "rosado", "rose", "rosato"}

const (
	riojaGrapes = "Tempranillo, Garnacha tinta, Graciano, Mazuelo og Maturana tinta er tillatt"
	riojaTaste  = "Kirsebær, tørket fiken, sedertre, tobakk og dill"
	riojaFood   = "Biff, lammecarré, burger og ovnsbakt pasta med tomat"
	muscadet    = "Slank, mineralsk og salt, med lime, grønt eple og pære"
)

// From and To are years after the vintage, read on 2026-12-25. Few sources say from which year a wine is ready, so most types
// only have the last one. Where sources differ, the earlier year is used: a cheap wine that is drunk early loses nothing.
//
//	Wine Folly, How long to cellar wine (2013): Barolo 10 to 20, Barbera, Arneis, Crianza and oaked Chardonnay 5, Reserva 10, Melon 3
//	systembolaget.se, Vilka viner kan man lagra: Barolo and red Rioja 10 to 20
//	decanter.com, Barbera of Piedmont: simple ones 2 to 3, those with more structure 5 to 8 (Nizza)
//	thewinesociety.com, Rhône guide: Châteauneuf-du-Pape 3 to 15. decanter.com, mature Rhône: simple ones within 4
//	hachette-vins.com, Saint-Chinian: 4 to 5, ready from the second year. vinapp.fr, Muscadet: 1 to 3, 5 at most on the lees
//	winefolly.com, Is a wine age-worthy: everyday red wine 5
//
// No years, because no source was good enough: Langhe Nebbiolo, Frappato, Crémant. Or because the type is too wide: red Rioja
// without a class holds both a wine for two years and Muga Selección Especial, and German Riesling is 3 years or 30.
var first = []Entry{
	{ // aisitalia.it Barolo.pdf, langhevini.it barolo-docg
		Name: "Barolo", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Nebbiolo",
		Ageing: "Minst 38 måneder, 18 av dem på fat. Riserva minst 62 måneder",
		Taste:  "Rød frukt, kirsebær, rose, fiol, krydder, lakris, tobakk og lær. Faste garvestoffer",
		Food:   "Trøffelrisotto, braisert and, oksefilet og parmesan",
		From:   10, To: 20, Body: 4, Acid: 4, Tannin: 5, Main: []string{"nebbiolo"}, words: []string{"barolo"}},
	{ // cdn.vinchio.com Nizza DOCG; food: viniastimonferrato.it barbera-asti-docg
		Name: "Nizza", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Barbera",
		Ageing: "Minst 18 måneder, 6 av dem på fat. Riserva minst 30 måneder",
		Taste:  "Tørr, fyldig og rund, med skogsbær, kirsebær, plomme, krydder, kakao og lakris",
		Food:   "Kjøttretter, vilt og lagret ost eller blåmuggost", Serve: "15 til 20 °C",
		To: 8, Body: 5, Acid: 5, Tannin: 1, Main: []string{"barbera"}, words: []string{"nizza"}},
	{ // viniastimonferrato.it Barbera-dAsti and barbera-asti-docg, decanter.com food-with-barbera
		Name: "Barbera d'Asti", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Minst 90 % Barbera",
		Ageing: "Minst 4 måneder, uten krav om fat. Superiore minst 14 måneder, 6 av dem på fat",
		Taste:  "Tørr og intens, med livlig syre, frukt og blomster",
		Food:   "Spekemat, fylt pasta, risotto med steinsopp og toma-ost", Serve: "15 til 20 °C",
		To: 5, Body: 4, Acid: 5, Tannin: 1, Main: []string{"barbera"}, words: []string{"barbera", "asti"}},
	{ // langhevini.it DOC-Langhe.pdf; food: winefolly.com guide-to-nebbiolo-wine
		Name: "Langhe Nebbiolo", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Minst 85 % Nebbiolo",
		Ageing: "Ingen krav til lagring",
		Taste:  "Kirsebær, rose, lær og anis",
		Food:   "Pasta med kjøttragu, svinepølse, stekt fugl og retter med sopp eller trøffel",
		Body:   4, Acid: 4, Tannin: 5, Main: []string{"nebbiolo"}, words: []string{"langhe", "nebbiolo"}},
	{ // consorziodelroero.it DISCIPLINARE-DOCG_Roero 2018
		Name: "Roero Arneis", Kind: "Hvitvin", Country: "Italia", Region: "Piemonte", Grapes: "Minst 95 % Arneis",
		Taste: "Tørr og avrundet, med pære, aprikos, hvite blomster, kamille og mandel",
		Food:  "Stekte kamskjell med sitrus, ovnsstekt kylling og retter med nøtter eller salvie", Serve: "7 til 12 °C",
		To: 5, Body: 3, Acid: 2, Main: []string{"arneis"}, words: []string{"roero", "arneis"}},
	{ // riojawine.com grape-varieties and classification, for all four; years: the middle of 33 windows of Gran Reserva and 43 of Reserva at dn.no/smak, 2026-12-30
		Name: "Rioja Gran Reserva", Kind: "Rødvin", Country: "Spania", Region: "Rioja", Grapes: riojaGrapes,
		Ageing: "Minst 5 år, 2 av dem på eikefat og 2 på flaske",
		Taste:  riojaTaste, Food: riojaFood, Serve: "15 til 20 °C",
		To: 14, Body: 4, Acid: 4, Tannin: 4, Main: []string{"tempranillo"}, Also: []string{"grenache", "graciano", "carignan"}, words: []string{"rioja", "gran", "reserva"}, not: pale},
	{
		Name: "Rioja Reserva", Kind: "Rødvin", Country: "Spania", Region: "Rioja", Grapes: riojaGrapes,
		Ageing: "Minst 3 år, 1 av dem på eikefat og 6 måneder på flaske",
		Taste:  riojaTaste, Food: riojaFood, Serve: "15 til 20 °C",
		To: 10, Body: 4, Acid: 4, Tannin: 4, Main: []string{"tempranillo"}, Also: []string{"grenache", "graciano", "carignan"}, words: []string{"rioja", "reserva"}, not: pale},
	{
		Name: "Rioja Crianza", Kind: "Rødvin", Country: "Spania", Region: "Rioja", Grapes: riojaGrapes,
		Ageing: "Minst 2 år, 1 av dem på eikefat",
		Taste:  riojaTaste, Food: riojaFood, Serve: "15 til 20 °C",
		To: 5, Body: 4, Acid: 4, Tannin: 4, Main: []string{"tempranillo"}, Also: []string{"grenache", "graciano", "carignan"}, words: []string{"rioja", "crianza"}, not: pale},
	{ // white Rioja does not always say so in words, so the model must agree on the color
		Name: "rød Rioja", Kind: "Rødvin", Country: "Spania", Region: "Rioja", Grapes: riojaGrapes,
		Taste: riojaTaste, Food: riojaFood, Serve: "15 til 20 °C",
		Body: 4, Acid: 4, Tannin: 4, Main: []string{"tempranillo"}, Also: []string{"grenache", "graciano", "carignan"}, words: []string{"rioja"}, not: pale, origin: label.Origin{Kind: "red"}},
	{ // info.agriculture.gouv.fr cahier des charges Saint-Chinian; levels are those of a Rhône blend. No source for food; years: the middle of only 6 windows at dn.no/smak, 2026-12-30. hachette-vins.com says 4 to 5
		Name: "rød Saint-Chinian", Kind: "Rødvin", Country: "Frankrike", Region: "Languedoc",
		Grapes: "Blanding av minst to druer, først og fremst Carignan, Cinsaut, Grenache, Mourvèdre og Syrah",
		Taste:  "Mørk og røykpreget fra skiferjord, mer rød frukt fra kalkjord",
		From:   3, To: 9, Body: 4, Acid: 3, Tannin: 4, Also: []string{"carignan", "cinsaut", "grenache", "mourvedre", "syrah"}, words: []string{"chinian"}, not: pale, origin: label.Origin{Kind: "red"}},
	{ // info.agriculture.gouv.fr cahier des charges Muscadet Sèvre et Maine 2025, vinsvaldeloire.fr; last year, for both: hachette-vins.com and the middle of 36 windows at dn.no/smak, 2026-12-30
		Name: "Muscadet Sèvre et Maine sur lie", Kind: "Hvitvin", Country: "Frankrike", Region: "Loire", Grapes: "Melon de Bourgogne, også kalt Muscadet",
		Ageing: "Sur lie betyr at vinen har ligget på bunnfallet fra gjæringen helt til den ble tappet, tidligst 1. mars året etter høstingen",
		Taste:  muscadet + ". Et brødaktig preg fra bunnfallet",
		Food:   "Østers, skalldyr, grillet fisk og fersk geitost", Serve: "8 til 10 °C",
		From: 1, To: 5, Body: 1, Acid: 5, Main: []string{"melon"}, words: []string{"muscadet", "sevre", "maine", "lie"}},
	{
		Name: "Muscadet Sèvre et Maine", Kind: "Hvitvin", Country: "Frankrike", Region: "Loire", Grapes: "Melon de Bourgogne, også kalt Muscadet",
		Taste: muscadet, Food: "Østers, skalldyr, grillet fisk og fersk geitost", Serve: "8 til 10 °C",
		To: 5, Body: 1, Acid: 5, Main: []string{"melon"}, words: []string{"muscadet", "sevre", "maine"}},
	{ // info.agriculture.gouv.fr cahier des charges Crémant de Bourgogne, bourgogne-wines.com cremant-de-bourgogne
		Name: "Crémant de Bourgogne", Kind: "Musserende vin", Country: "Frankrike", Region: "Bourgogne",
		Grapes: "Blant annet Chardonnay, Pinot Noir, Pinot Blanc, Pinot Gris, Aligoté og Gamay. Blanc de noirs er hvit vin av blå druer",
		Ageing: "Minst 9 måneder på bunnfallet i flasken, og i salg tidligst 12 måneder etter tapping",
		Taste:  "Frisk og mineralsk, med blomster og sitrus. Blanc de noirs har mer kirsebær, solbær og bringebær",
		Food:   "Aperitiff, kamskjell og fugl. Blanc de noirs også til braisert oksehale og snegler", Serve: "4 til 9 °C",
		Body: 1, Acid: 5, Also: []string{"chardonnay", "pinot-noir"}, words: []string{"cremant", "bourgogne"}, not: []string{"rose"}},
	{ // chateauneuf.com cahier des charges (2011), inao.gouv.fr; taste, food and serving: hachette-vins.com. No ageing rule was found; last year: the middle of 35 windows at dn.no/smak, 2026-12-30. hachette-vins.com says 5 to 20
		Name: "rød Châteauneuf-du-Pape", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône",
		Grapes: "Grenache dominerer. Blant annet Syrah, Mourvèdre, Cinsaut og Counoise er også tillatt",
		Taste:  "Kraftig, med moden frukt, solbær, lakris, pepper, kanel, trøffel, sopp og tørre urter",
		Food:   "Oksegryte, pepperbiff, vilt og sopprisotto", Serve: "16 til 18 °C",
		From: 3, To: 10, Body: 4, Acid: 3, Tannin: 3, Main: []string{"grenache"}, Also: []string{"syrah", "mourvedre", "cinsaut"}, words: []string{"chateauneuf", "pape"}, not: pale, origin: label.Origin{Kind: "red"}},
	{ // irvos.it Terre Siciliane IGT (2025), winefolly.com frappato; food also from dn.no occhipinti-il-frappato
		Name: "Frappato", Kind: "Rødvin", Country: "Italia", Region: "Sicilia",
		Grapes: "Frappato. En Terre Siciliane med druenavnet på etiketten må ha minst 85 %",
		Taste:  "Lett, med tørket jordbær, granateple, hvit pepper, tobakk og nellik",
		Food:   "And, svin, kalkun og retter med sopp eller grillet paprika", Serve: "12 til 15 °C",
		Body: 2, Acid: 3, Tannin: 1, Main: []string{"frappato"}, words: []string{"frappato"}, not: []string{"nero", "avola", "rosato"}},
	{ // One wine, not a type: carussin.it non-dos (the label is shown there), vinmonopolet.no 15463806 and 10045006, piedmontwineimports.com
		Name: "Completo fra Carussin", Kind: "Rødvin", Country: "Italia", Region: "Piemonte",
		Grapes: "Mest Barbera, med litt Freisa, Grignolino og Dolcetto. Blandingen varierer fra år til år",
		Ageing: "Spontangjæret og lagret på ståltank",
		Taste:  "Saftig og frisk, med kirsebær, moreller, blåbær, lakris og urter",
		Food:   "Fisk, lyst kjøtt og svin",
		Body:   3, Acid: 4, Tannin: 1, Main: []string{"barbera"}, words: []string{"completo"}, origin: label.Origin{Kind: "red", Country: "Italy"}, Single: true},
	{ // agriculture.gouv.fr cahier des charges Côtes du Rhône (2024), levels: winefolly.com rhone-gsm-blend; food: hachette-vins.com, vinmonopolet.no 20853101; serving: cotesdurhone.com
		Name: "rød Côtes-du-Rhône", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône",
		Grapes: "Blanding med minst 60 % av hoveddruene Grenache, Syrah og Mourvèdre",
		Taste:  "Fruktig og raus, med mørke bær, lakris, krydder og blomster",
		Food:   "Storfe, lam, småvilt og ost", Serve: "14 til 17 °C",
		To: 4, Body: 4, Acid: 3, Tannin: 4, Also: []string{"grenache", "syrah", "mourvedre"}, words: []string{"cotes", "rhone"}, not: append([]string{"villages"}, pale...), origin: label.Origin{Kind: "red"}},
	{ // winesofgermany.com levels-of-sweetness, winefolly.com riesling; food: dn.no wongraven-morgenstern-riesling
		Name: "tysk Riesling", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Riesling",
		Taste: "Lime, grønt eple, pære, fersken, urter og mineraler. Finnes både tørr og søt. Tørr (trocken) har høyst 9 gram sukker per liter",
		Food:  "Skalldyr, fisk og sushi", Serve: "3 til 7 °C",
		Body: 1, Acid: 5, Main: []string{"riesling"}, words: []string{"riesling"}, not: []string{"sekt"}, origin: label.Origin{Kind: "white", Country: "Germany"}},
	{ // vinmonopolet.no 12150001 and 16944305; serving: winefolly.com chardonnay, levels: its champagne page
		Name: "Hverdagsbobler fra Halvor Bakke", Kind: "Musserende vin", Country: "Frankrike", Grapes: "Chardonnay. Blanc de blancs betyr hvit vin av bare grønne druer",
		Ageing: "Boblene er laget ved gjæring på tank",
		Taste:  "Frisk og livlig, med sitrus, grønt eple, fersken, urter og mineraler",
		Food:   "Aperitiff, skalldyr og fisk", Serve: "3 til 7 °C",
		Body: 1, Acid: 5, Main: []string{"chardonnay"}, words: []string{"halvor", "bakke", "blanc", "blancs"}, Single: true},
	{ // waizli.com aroma-apples-075. The producer states no food and no temperature
		Name: "Aroma Apples fra Waizli", Kind: "Alkoholfri", Country: "Norge", Region: "Ryfylke",
		Taste: "Frisk eplemost med kullsyre, laget av eplesorten Aroma. Tilsatt blant annet ashwagandha og rød ginseng",
		Serve: "Kald",
		words: []string{"aroma", "apples"}, Single: true},
	{ // winesofgermany.com chardonnay
		Name: "tysk Chardonnay", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Chardonnay",
		Taste: "Melon, eksotisk frukt, stikkelsbær og umodent eple. Fatlagring gir preg av tre",
		Food:  "Fisk og sjømat til de lette, stekt kjøtt og kraftig ost til de fatlagrede", Serve: "7 til 12 °C",
		To: 5, Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"chardonnay"}, origin: label.Origin{Kind: "white", Country: "Germany"}},
	{ // wineaustralia.com south-eastern-australia, australianwine.com shiraz
		Name: "rødvin fra South Eastern Australia", Kind: "Rødvin", Country: "Australia",
		Region: "Hele New South Wales, Victoria og Tasmania, og deler av Queensland og South Australia",
		Taste:  "Sjokolade, mørke kirsebær og plomme, når vinen er laget av Shiraz",
		Food:   "Spekemat, rødt kjøtt, gryteretter og lagret fast ost", Serve: "15 til 20 °C",
		To: 5, Body: 5, Acid: 3, Tannin: 4, words: []string{"south", "eastern", "australia"}, origin: label.Origin{Kind: "red"}},
}
