package guide

import "vinskap/label"

const (
	aglianicoTaste = "Mørke kirsebær, plomme, hvit pepper, røyk og vilt"
	aglianicoFood  = "Mørkt kjøtt, gryter, stek, vilt og grillmat"
)

// more is the second round of types from 2026-12-25: what was missing in the list of wines that sell most in Norway, and what
// friends with other cabinets may have. See types.go for how the facts were gathered and checked.
var more = []Entry{
	// Spain and Portugal
	{ // the pliego counts Mencía, Garnacha Tintorera, Estaladiña and Merenzao together
		Name: "rød Bierzo", Kind: "Rødvin", Country: "Spania", Region: "Bierzo", Grapes: "Mest Mencía, noen ganger med Garnacha Tintorera, Estaladiña eller Merenzao",
		Taste: "Syrlige kirsebær, rips, fiol, lakris og pepper", Food: "Lagret ost, spekemat, kjøttgryte og pepperbiff", Serve: mild,
		To: 5, Body: 3, Acid: 4, Tannin: 3, words: []string{"bierzo"}, not: append([]string{"godello", "clarete"}, pale...), origin: red},
	{ // foodswinesfromspain.com, winefolly.com verdejo
		Name: "Verdejo", Kind: "Hvitvin", Country: "Spania", Grapes: "Verdejo",
		Taste: "Lime, honningmelon, hvit fersken, fennikel og litt bitter grapefrukt", Food: "Fisketaco, kylling med lime og svinekjøtt", Serve: cold,
		To: 3, Body: 1, Acid: 4, words: []string{"verdejo"}, not: []string{"rueda", "sauvignon", "viura"}, origin: from("white", "Spain")},
	{
		Name: "Godello", Kind: "Hvitvin", Country: "Spania", Region: "Galicia", Grapes: "Godello",
		Taste: "Grapefrukt, sitron, kvede, grønt eple, pære og hvite blomster, med et salt preg", Food: "Grillede reker, sjømat og stekt kalkun", Serve: cool,
		To: 3, Body: 3, Acid: 4, words: []string{"godello"}, not: []string{"mencia", "tinto"}, origin: white},
	{ // the pliegos of Getaria, Bizkaia and Araba
		Name: "Txakoli", Kind: "Hvitvin", Country: "Spania", Region: "Baskerland", Grapes: "Mest Hondarrabi Zuri",
		Taste: "Grønt eple, sitrus og urter. Høy syre, litt salt og ofte med litt bobler", Food: "Østers, ceviche, grillede reker og sushi", Serve: cold,
		To: 3, Body: 1, Acid: 5, any: []string{"txakoli", "txakolina", "chacoli"}, not: []string{"tinto", "beltza", "rosado", "rose", "espumoso"}, origin: white},
	{ // sherry.wine: pliego, medium and cream
		Name: "søtet sherry: medium og cream", Kind: "Sterkvin", Country: "Spania", Region: "Jerez", Grapes: "Mest Palomino, med Pedro Ximénez eller Moscatel",
		Ageing: "Minst to år på eik i gjennomsnitt", Taste: "Nøtter, karamell og rosiner. Medium er litt søt til søt, cream er alltid søt",
		Food: "Medium til paté, quiche og sterk karri. Cream til blåmuggost, bakverk og is", Serve: "Medium 12 til 14 °C, cream 10 til 12 °C",
		any: []string{"cream sherry", "cream jerez", "cream xerez", "medium sherry", "medium jerez", "medium xerez", "bristol cream"}, not: []string{"pale", "brandy"}},
	{ // ivdp.pt, winefolly.com port-white
		Name: "hvit portvin", Kind: "Sterkvin", Country: "Portugal", Region: "Douro", Grapes: "Grønne druer fra Douro, som Malvasia Fina, Gouveio, Rabigato og Viosinho",
		Taste: "Honning, tørket frukt, kvede, pære og mandel. Unge flasker er friskere", Food: "Ristede mandler, røkelaks, salat og kremet suppe", Serve: "6 til 10 °C",
		Body: 4, Acid: 4, any: []string{"white port", "white porto", "porto branco", "port branco", "porto blanc"}, not: []string{"tawny", "ruby"}, origin: label.Origin{Kind: "fortified"}},
	// France
	{ // cahier des charges 2021
		Name: "Crémant de Bordeaux", Kind: "Musserende vin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Blant annet Sémillon, Sauvignon Blanc, Merlot og Cabernet Franc",
		Ageing: "Minst ni måneder på bunnfallet, og tidligst i salg tolv måneder etter tapping", Taste: "Frisk og fruktig, med fine bobler. Smør og ristet brød etter tid på flasken",
		Food: "Østers og andre skalldyr, fisk, fersk ost og fruktdessert", Serve: cold,
		To: 3, Body: 1, Acid: 5, Also: []string{"semillon", "sauvignon-blanc", "merlot", "cabernet-franc"}, words: []string{"cremant", "bordeaux"}, not: []string{"rose"}},
	{ // cahier des charges 2019
		Name: "Crémant du Jura", Kind: "Musserende vin", Country: "Frankrike", Region: "Jura", Grapes: "Mest Chardonnay, Pinot Noir og Trousseau",
		Ageing: "Minst ni måneder på bunnfallet, og tidligst i salg tolv måneder etter tapping", Taste: "Eple, brioche, hasselnøtt og hvite blomster",
		Food: "Fritert mat, myk ost og salt snacks", Serve: cold,
		To: 3, Body: 1, Acid: 5, Also: []string{"chardonnay", "pinot-noir"}, words: []string{"cremant", "jura"}, not: []string{"rose"}},
	{ // vins-cotes-gascogne.fr
		Name: "hvit Côtes de Gascogne", Kind: "Hvitvin", Country: "Frankrike", Region: "Gascogne", Grapes: "Ofte Colombard, Ugni Blanc, Gros Manseng og Sauvignon Blanc",
		Taste: "Sitrus, eksotisk frukt, fersken, pære og aprikos", Food: "Reker, grillet fisk, sushi og spekemat", Serve: "8 til 10 °C",
		To: 1, Also: []string{"sauvignon-blanc"}, words: []string{"cotes", "gascogne"}, not: []string{"rouge", "rose", "moelleux", "doux", "mousseux", "armagnac", "floc"}, origin: white},
	{ // cotesdurhone.com
		Name: "hvit Côtes-du-Rhône", Kind: "Hvitvin", Country: "Frankrike", Region: "Rhône", Grapes: "Mest Grenache Blanc, Clairette, Marsanne, Roussanne, Bourboulenc og Viognier",
		Taste: "Blomster og noen ganger eksotisk frukt. Rund og tørr", Serve: "10 til 13 °C",
		To: 2, words: []string{"cotes", "rhone"}, not: []string{"rouge", "rose"}, origin: white},
	{ // cahiers des charges, vins-rhone.com, vins-luberon.fr
		Name: "rød Ventoux og Luberon", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône", Grapes: "Mest Grenache og Syrah",
		Taste: "Rød frukt, solbær og krydder. Rund og frisk", Food: "Kjøtt og spekemat", Serve: warm,
		To: 5, Also: []string{"grenache", "syrah", "cinsaut", "mourvedre", "carignan"}, any: []string{"ventoux", "luberon"}, not: append([]string{"muscat"}, pale...), origin: red},
	// Germany
	{ // deutscheweine.de
		Name: "tysk Silvaner", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Silvaner",
		Taste: "Urter, stikkelsbær, ferskt høy og jord, med mild syre", Food: "Asparges, fisk, salat med frukt og lyst kjøtt med urter", Serve: "10 til 12 °C",
		To: 3, Body: 2, any: []string{"silvaner", "sylvaner"}, not: append([]string{"muller", "rivaner", "auslese", "eiswein"}, bubbly...), origin: from("white", "Germany")},
	{ // deutscheweine.de
		Name: "Müller-Thurgau", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Müller-Thurgau. Står det Rivaner, er den som regel tørr, ung og lett",
		Taste: "Blomster, litt muskat, eple, pære og urter, med mild syre", Food: "Soppterte, svinestek og fugl", Serve: cold,
		To: 3, Body: 1, not: bubbly, any: []string{"rivaner", "muller thurgau", "mueller thurgau"}, origin: from("white", "Germany")},
	// Italy
	{ // the disciplinari of Jesi and Matelica, winefolly.com verdicchio
		Name: "Verdicchio", Kind: "Hvitvin", Country: "Italia", Region: "Marche", Grapes: "Minst 85 % Verdicchio",
		Ageing: "Ingen krav til den vanlige. Riserva minst 18 måneder", Taste: "Hvite blomster, fersken, eple, litt sitrus og bitter mandel, med et salt preg",
		Food: "Spekeskinke, quiche, salte paier og sufflé", Serve: cold,
		To: 3, Body: 1, Acid: 4, words: []string{"verdicchio"}, not: append([]string{"passito"}, bubbly...)},
	{ // the disciplinare of Offida
		Name: "Pecorino", Kind: "Hvitvin", Country: "Italia", Grapes: "Minst 85 % Pecorino, en drue med samme navn som osten",
		Taste: "Hvite blomster, ananas, anis og salvie. Frisk, med et salt preg", Food: "Fisk, kylling, salat og pasta med tomatsaus", Serve: "8 til 10 °C",
		Acid: 4, words: []string{"pecorino"}, not: append([]string{"rosso", "passerina", "passito"}, bubbly...)},
	{ // winefolly.com fiano, the disciplinare of Fiano di Avellino
		Name: "Fiano", Kind: "Hvitvin", Country: "Italia", Grapes: "Fiano. Fiano di Avellino har minst 85 %",
		Ageing: "Ingen krav til den vanlige. Fiano di Avellino Riserva minst tolv måneder", Taste: "Honningmelon, pære, hasselnøtt, appelsinskall og furu, med litt voks",
		Food: "Kylling med appelsin og rosmarin, laks med soya og lyst kjøtt", Serve: cool,
		To: 5, Body: 2, Acid: 3, words: []string{"fiano"}, not: append([]string{"passito", "greco"}, bubbly...), origin: white},
	{
		Name: "Greco di Tufo", Kind: "Hvitvin", Country: "Italia", Region: "Campania", Grapes: "Minst 85 % Greco",
		Ageing: "Ingen krav til den vanlige. Riserva minst tolv måneder", Taste: "Pære, eple, lime, urter og mineraler", Food: "Fisk, skalldyr og salat", Serve: "8 til 10 °C",
		Acid: 4, words: []string{"greco", "tufo"}, not: bubbly},
	{ // the disciplinare, consorziolugana.it
		Name: "Lugana", Kind: "Hvitvin", Country: "Italia", Grapes: "Minst 90 % Turbiana, som også heter Trebbiano di Lugana",
		Ageing: "I salg tidligst 15. januar året etter høstingen. Superiore minst tolv måneder, Riserva minst 24", Taste: "Blomster, mandel og sitrus. Superiore har mer moden frukt og hasselnøtt",
		Food: "Fiskeforretter, stekt småfisk, havabbor og sushi", Serve: "12 °C",
		To: 2, words: []string{"lugana"}, not: append([]string{"vendemmia"}, bubbly...)},
	{ // five disciplinari, winefolly.com vermentino
		Name: "Vermentino", Kind: "Hvitvin", Country: "Italia", Grapes: "Minst 85 % Vermentino, i Gallura minst 95 %",
		Taste: "Lime, grapefrukt, grønt eple og mandel, med et salt preg", Food: "Grillet fisk, lyst kjøtt, retter med grønne urter og pesto", Serve: cool,
		To: 3, Body: 2, Acid: 4, words: []string{"vermentino"}, not: append([]string{"nero", "rosato", "rose", "frizzante", "passito"}, bubbly...), origin: from("white", "Italy")},
	{ // winefolly.com grillo, catarratto
		Name: "hvitvin fra Sicilia", Kind: "Hvitvin", Country: "Italia", Region: "Sicilia", Grapes: "Ofte Grillo, Catarratto og Inzolia",
		Taste: "Grapefrukt, sitron, eple, fersken og sitrusblomst, med et salt preg", Food: "Fisk, skalldyr, fugl og pasta vongole", Serve: "8 til 10 °C",
		To: 2, any: []string{"grillo", "catarratto", "inzolia", "insolia"}, not: append([]string{"marsala", "passito", "chardonnay"}, bubbly...), origin: from("white", "Italy")},
	{ // the disciplinare of Taurasi, winefolly.com aglianico
		Name: "Taurasi", Kind: "Rødvin", Country: "Italia", Region: "Campania", Grapes: "Minst 85 % Aglianico",
		Ageing: "Minst 36 måneder, 12 av dem på fat. Riserva 48, 18 på fat", Taste: aglianicoTaste, Food: aglianicoFood, Serve: "18 °C",
		To: 10, Body: 5, Acid: 4, Tannin: 5, words: []string{"taurasi"}, not: pale},
	{ // the disciplinari of Aglianico del Vulture
		Name: "Aglianico del Vulture", Kind: "Rødvin", Country: "Italia", Region: "Basilicata", Grapes: "Bare Aglianico",
		Ageing: "Superiore minst tolv måneder på fat og tolv på flaske. Superiore Riserva 24 på fat", Taste: aglianicoTaste, Food: aglianicoFood, Serve: "18 °C",
		To: 10, Body: 5, Acid: 4, Tannin: 5, words: []string{"aglianico", "vulture"}, not: append([]string{"spumante"}, pale...)},
	{
		Name: "Aglianico", Kind: "Rødvin", Grapes: "Aglianico", Taste: aglianicoTaste, Food: aglianicoFood, Serve: warm,
		Body: 5, Acid: 4, Tannin: 5, words: []string{"aglianico"}, not: append([]string{"spumante"}, pale...), origin: red},
	{ // the disciplinare
		Name: "Cannonau di Sardegna", Kind: "Rødvin", Country: "Italia", Region: "Sardegna", Grapes: "Minst 85 % Cannonau, som er samme drue som Grenache",
		Ageing: "Riserva og Classico minst 24 måneder. Riserva 6 av dem på fat, Classico 12", Taste: "Kirsebær, plomme, bjørnebær, myrt, pepper og urter",
		Food: "Mørkt kjøtt, gryter og stek", Serve: "18 °C",
		Body: 4, Acid: 3, Main: []string{"grenache"}, words: []string{"cannonau"}, not: append([]string{"passito", "liquoroso"}, pale...)},
	{ // the disciplinari, winefolly.com lambrusco
		Name: "Lambrusco", Kind: "Musserende vin", Country: "Italia", Region: "Emilia-Romagna", Grapes: "Druene i Lambrusco-familien, som Sorbara, Grasparossa og Salamino",
		Taste: "Jordbær, bjørnebær, kirsebær og rabarbra, med litt bobler", Food: "Pizza, spekemat, parmesan og grillet kylling", Serve: cool,
		To: 3, Body: 2, Acid: 4, Tannin: 3, words: []string{"lambrusco"}, not: append([]string{"analcolico"}, pale...)},
	{ // the disciplinare, trentodoc.com
		Name: "Trento", Kind: "Musserende vin", Country: "Italia", Region: "Trentino", Grapes: "Bare Chardonnay, Pinot Nero, Meunier og Pinot Bianco",
		Ageing: "Minst 15 måneder på bunnfallet, 24 med årgang og 36 for Riserva", Taste: "Sitrus, gult eple, kirsebær, mandel og ristet brød",
		Food: "Østers, sjømat, stekt kylling, risotto og kremet pasta", Serve: cold,
		To: 3, Body: 1, Acid: 5, Also: []string{"chardonnay", "pinot-noir", "meunier"}, any: []string{"trentodoc", "trento"}, origin: label.Origin{Kind: "sparkling"}},
	// Others
	{
		Name: "søt musserende Moscato", Kind: "Musserende vin", Grapes: "Moscato, som også heter Muscat",
		Taste: "Pære, roser, honning, fersken, sitrus og hylleblomst. Søt", Food: "Dessert med frukt eller bær, eller alene", Serve: "8 til 10 °C",
		To: 2, Body: 1, Acid: 4, any: []string{"moscato", "muscat"}, not: []string{"asti", "canelli", "brut", "sec", "secco", "dry", "trocken", "rose", "rosato", "pink"}, origin: label.Origin{Kind: "sparkling"}},
	{ // georgia.travel saperavi
		Name: "Saperavi", Kind: "Rødvin", Country: "Georgia", Grapes: "Saperavi",
		Taste: "Mørke kirsebær, plomme, bjørnebær, pepper og lakris, med mye garvestoffer", Food: "Grillspyd, biff, lam og lagret ost", Serve: "16 til 18 °C",
		words: []string{"saperavi"}, not: append([]string{"sweet", "semi", "semisweet", "kindzmarauli", "akhasheni"}, pale...), origin: from("red", "Georgia")},
	{ // winesofgreece.org, the EU files of Naoussa and Amyndeon
		Name: "Xinomavro", Kind: "Rødvin", Country: "Hellas", Grapes: "Xinomavro. Naoussa og Amyndeon har bare den",
		Ageing: "Reserve minst 24 måneder, 12 av dem på fat. Grande Reserve 48, 18 på fat", Taste: "Jordbær, syrlige kirsebær, tomat, oliven, krydder og tobakk",
		Food: "Pasta med ost, risotto med sopp, svinestek og biff", Serve: mild,
		To: 10, Body: 4, Acid: 5, Tannin: 5, any: []string{"xinomavro", "naoussa", "naousa", "amyndeon", "amynteo"}, not: append([]string{"rapsani", "goumenissa"}, pale...), origin: red},
	{ // winesofgreece.org assyrtiko
		Name: "Assyrtiko", Kind: "Hvitvin", Country: "Hellas", Grapes: "Assyrtiko",
		Taste: "Lime og pasjonsfrukt, med et salt preg. Lettere enn på Santorini", Food: "Grillet fisk, skalldyr og salat med tomat og feta", Serve: cold,
		To: 2, Body: 1, Acid: 5, any: []string{"assyrtiko", "asyrtiko"}, not: append([]string{"santorini", "vinsanto"}, bubbly...), origin: from("white", "Greece")},
	{
		Name: "Shiraz-Cabernet fra Australia", Kind: "Rødvin", Country: "Australia", Grapes: "Shiraz og Cabernet Sauvignon",
		Taste: "Solbær, plomme, vanilje, eik, krydder og mørk sjokolade", Food: "Grillet lam, biff, svinekjøtt og pizza", Serve: "16 til 18 °C",
		To: 5, Main: []string{"syrah", "cabernet-sauvignon"}, words: []string{"shiraz", "cabernet"}, not: append([]string{"merlot"}, pale...), origin: from("red", "Australia")},
	// A grape without an area, after the areas
	{ // winefolly.com grenache
		Name: "spansk Garnacha", Kind: "Rødvin", Country: "Spania", Grapes: "Garnacha, som er samme drue som Grenache",
		Taste: "Kokt jordbær, grillet plomme, blodappelsin, tørkede urter og lær", Food: "Stekt kjøtt med femkrydder og grønnsaker med spisskummen", Serve: warm,
		To: 5, Body: 4, Acid: 3, Tannin: 3, Main: []string{"grenache"}, words: []string{"garnacha"}, not: append([]string{"blanca", "tintorera", "tempranillo", "syrah", "cabernet", "merlot", "carinena", "rioja", "priorat", "montsant", "navarra"}, pale...), origin: from("red", "Spain")},
	{ // winefolly.com viognier
		Name: "Viognier", Kind: "Hvitvin", Grapes: "Viognier",
		Taste: "Fersken, mandarin, mango, kaprifol og rose. Fyldig, og som regel tørr", Food: "Kyllinggryte med aprikos og mandel, kamskjell og lyst kjøtt med sitrus", Serve: cool,
		To: 3, Body: 5, Acid: 2, words: []string{"viognier"}, not: []string{"condrieu", "syrah", "shiraz", "chardonnay", "roussanne", "marsanne", "sauvignon", "vendanges", "late"}, origin: white},
	{ // winefolly.com gewurztraminer
		Name: "Gewürztraminer", Kind: "Hvitvin", Grapes: "Gewürztraminer",
		Taste: "Litchi, rose, grapefrukt, ingefær og krydder. Finnes både tørr og søt", Food: "Munster, gorgonzola og kjøtt med nøtter og tørket frukt", Serve: cold,
		To: 3, Body: 3, Acid: 1, Main: []string{"gewurztraminer"}, words: []string{"gewurztraminer"}, not: append([]string{"vendanges", "nobles", "late", "harvest", "passito", "spatlese", "auslese", "beerenauslese", "trockenbeerenauslese", "riesling"}, bubbly...), origin: white},
}
