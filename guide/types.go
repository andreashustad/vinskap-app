package guide

import "vinskap/label"

// The types added on 2026-12-25, so that the guide knows more than the cabinet it was made for. The facts were gathered with a
// source for each by one group of agents and checked against the pages by another. Both reports are in docs/type-facts.txt, with
// the addresses. Grapes and ageing come from the rules of the appellation. Taste, food, serving and levels come from the trade
// body, from hachette-vins.com or from winefolly.com, and are often those of the main grape. The texts are our own.
//
// The years of all types were checked again on 2026-12-31 against published drinking windows. What was found is at the end of that file.
//
// Years are left out when the source only speaks of the best wines, or when a wide type holds both kinds. Levels are left out
// when they had to be borrowed from another wine. A line that did not pass the check is left out: do not fill it in from memory.
//
// Many labels do not print the color, so the model must agree on it where an area makes more than one.

var (
	red    = label.Origin{Kind: "red"}
	white  = label.Origin{Kind: "white"}
	bubbly = []string{"brut", "cremant", "mousseux", "petillant", "spumante", "sparkling", "sekt", "mcc", "classique"}
	light  = append([]string{"white", "chardonnay", "vermentino", "fiano"}, pale...) // for reds from an area without other hints
)

func from(kind, country string) label.Origin { return label.Origin{Kind: kind, Country: country} }

const (
	warm = "15 til 20 °C"
	mild = "12 til 15 °C"
	cool = "7 til 12 °C"
	cold = "3 til 7 °C"

	cabernetTaste  = "Mørke kirsebær, solbær, sedertre, krydder og grafitt"
	cabernetFood   = "Grillet kjøtt, pepperbiff og andre retter med mye smak"
	merlotTaste    = "Rød og mørk frukt, plomme, sjokolade og laurbær"
	pinotTaste     = "Bringebær, kirsebær, sopp, vanilje og nellik"
	pinotFood      = "And, laks og kjøttretter med litt fett"
	syrahTaste     = "Blåbær, mørke plommer, melkesjokolade, tobakk og grønn pepper"
	syrahFood      = "Lam, svinekjøtt med femkrydder og tandoori"
	chardonnayTast = "Sitron, gult eple, ananas, smør og vanilje"
	chardonnayFood = "Skalldyr, fløtesaus, kylling og svin"
	rieslingTaste  = "Lime, grønt eple, bivoks og sjasmin. Eldre flasker kan lukte bensin"
	sangioveseFood = "Biff, tomatretter og grillmat"
	corvinaFood    = "Pizza, antipasti, bruschetta og pasta med tomatsaus"
	primitivoTaste = "Bjørnebær, jordbær, ferskensyltetøy, kanel og søt tobakk"
	primitivoFood  = "Grillribbe, lammestek, svinekoteletter og burger"
	portFood       = "Blåmuggost og dessert med sjokolade"
	threeGrapes    = "Chardonnay, Pinot Noir og Meunier. Noen få sjeldne druer er også tillatt"
	champagneAge   = "Minst 15 måneder i flasken før salg, og minst 36 med årgang"
	burgundyRed    = "Pinot Noir"
	medocGrapes    = "Blanding av Cabernet Sauvignon, Merlot, Cabernet Franc, Petit Verdot, Malbec og Carmenère"
	medocTaste     = "Solbær, kirsebær, fiol, vanilje, krydder, lakris, kaffe og lær"
	medocFood      = "Rødt kjøtt, lammelår, vilt og sopp"
	spanishRed     = "Crianza minst 24 måneder, 6 av dem på eikefat. Reserva 36, 12 på fat. Gran Reserva 60, 18 på fat"
	valpolicella   = "Mest Corvina og Corvinone, med 5 til 30 % Rondinella"
	alsace         = "Uten krav til vanlig vin. Vendanges tardives og sélection de grains nobles kommer først etter halvannet år"
)

// classics stand before the other entries: they are narrow.
var classics = []Entry{
	// France
	{
		Name: "Champagne blanc de blancs", Kind: "Musserende vin", Country: "Frankrike", Region: "Champagne",
		Grapes: "Bare grønne druer, i praksis mest Chardonnay", Ageing: champagneAge,
		Taste: "Sitrus, hvite blomster og ristet brød", Food: "Aperitiff, røkelaks og lyst kjøtt", Serve: "8 °C",
		From: 4, To: 13, Body: 1, Acid: 5, Main: []string{"chardonnay"}, words: []string{"champagne", "blancs"}},
	{
		Name: "Champagne", Kind: "Musserende vin", Country: "Frankrike", Region: "Champagne", Grapes: threeGrapes, Ageing: champagneAge,
		Taste: "Sitrus, hvite blomster, eple, pære, brioche og ristet brød", Food: "Aperitiff, røkelaks, foie gras og lyst kjøtt", Serve: "8 °C",
		To: 15, Body: 1, Acid: 5, Also: []string{"chardonnay", "pinot-noir", "meunier"}, words: []string{"champagne"}, not: []string{"coteaux", "ratafia"}},
	{
		Name: "Chablis Premier Cru og Grand Cru", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Bare Chardonnay",
		Ageing: "Grand Cru kommer i salg tidligst 31. mars året etter høstingen",
		Taste:  "Flint, sitron, tørket frukt, mandel, honning og sopp. Et salt preg", Food: "Skalldyr, fisk i saus, fugl i fløtesaus og snegler", Serve: "10 til 14 °C",
		From: 3, To: 10, Body: 3, Acid: 3, Main: []string{"chardonnay"}, any: []string{"chablis premier", "chablis 1er", "chablis grand cru"}},
	{
		Name: "Petit Chablis", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Bare Chardonnay",
		Taste: "Flint, grønt eple, sitron og grapefrukt", Food: "Østers, andre skalldyr og geitost", Serve: "10 °C",
		To: 4, Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"petit", "chablis"}},
	{
		Name: "Chablis", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Bare Chardonnay",
		Taste: "Flint, grønt eple, sitron, grapefrukt og sopp", Food: "Skalldyr, snegler og geitost", Serve: "10 °C",
		To: 5, Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"chablis"}},
	{ // the rules were read for Gevrey-Chambertin only
		Name: "rødvin fra landsbyene i Côte de Nuits", Kind: "Rødvin", Country: "Frankrike", Region: "Bourgogne", Grapes: burgundyRed,
		Taste: "Jordbær, solbær, fiol, rose, lakris og lær. Med årene også vilt", Food: "Coq au vin, braisert okse, vilt og époisses", Serve: "14 til 16 °C",
		From: 3, To: 12, Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"},
		any: []string{"gevrey chambertin", "vosne romanee", "nuits saint georges"}, not: pale, origin: red},
	{ // the rules were read for Volnay only
		Name: "rødvin fra landsbyene i Côte de Beaune", Kind: "Rødvin", Country: "Frankrike", Region: "Bourgogne", Grapes: burgundyRed,
		Taste: "Kirsebær, bjørnebær, rips, fiol, plomme, lær og krydder", Food: "Stekt fugl, oksekoteletter, hare og annet vilt", Serve: "14 til 16 °C",
		From: 3, To: 10, Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"},
		any: []string{"pommard", "volnay", "beaune"}, not: append([]string{"villages", "hautes", "savigny", "chorey", "cote"}, pale...), origin: red},
	{ // Chassagne-Montrachet was not read
		Name: "hvitvin fra landsbyene i Côte de Beaune", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Chardonnay",
		Ageing: "Meursault kommer i salg tidligst 31. mars året etter høstingen, Puligny-Montrachet tidligst 30. juni",
		Taste:  "Hasselnøtt, mandel, smør, lindeblomst, sitron, honning og flint", Food: "Hummer, kalv eller fugl i hvit saus og fisk", Serve: "12 til 15 °C",
		From: 3, To: 11, Body: 3, Acid: 3, Main: []string{"chardonnay"},
		any: []string{"meursault", "puligny montrachet", "chassagne montrachet"}, origin: white},
	{
		Name: "Pouilly-Fuissé", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Bare Chardonnay",
		Ageing: "I salg tidligst 15. februar året etter høstingen, premier cru tidligst 15. juli",
		Taste:  "Akasie, sitrus, fersken, mandel og hasselnøtt", Food: "Fugl eller kalv i fløtesaus, grillet fisk og geitost", Serve: "12 til 14 °C",
		From: 3, To: 7, Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"pouilly", "fuisse"}},
	{
		Name: "hvit Mâcon", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Chardonnay",
		Taste: "Akasie, kaprifol, sitrus, fersken og mandel", Food: "Fugl eller kalv i fløtesaus, grillet fisk og geitost", Serve: "11 til 13 °C",
		Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"macon"}, origin: white},
	{
		Name: "rød Bourgogne", Kind: "Rødvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Pinot Noir. Står det gamay på etiketten, er det minst 85 % Gamay",
		Taste: "Jordbær, bringebær, kirsebær, solbær, krydder, lakris og skogbunn", Food: "Okse, and, vilt og époisses", Serve: "12 til 14 °C",
		Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"}, any: []string{"bourgogne", "burgundy"},
		not: append([]string{"gamay", "grains", "coteaux", "macon", "cremant", "mousseux"}, pale...), origin: red},
	{
		Name: "hvit Bourgogne", Kind: "Hvitvin", Country: "Frankrike", Region: "Bourgogne", Grapes: "Chardonnay, og noen ganger Pinot Blanc",
		Taste: "Hvite blomster, mandel, hasselnøtt, smør, honning og ristet brød", Food: "Fisk, skalldyr, løkpai og Comté", Serve: "11 til 13 °C",
		Body: 3, Acid: 3, Main: []string{"chardonnay"}, any: []string{"bourgogne", "burgundy"}, not: []string{"aligote", "cremant", "mousseux"}, origin: white},
	{
		Name: "Beaujolais cru", Kind: "Rødvin", Country: "Frankrike", Region: "Beaujolais", Grapes: "Gamay",
		Ageing: "I salg fra februar eller mars året etter høstingen",
		Taste:  "Kirsebær, bringebær, fiol, iris, steinfrukt og krydder", Food: "Lyst kjøtt, fugl, lammelår og ost", Serve: "13 til 15 °C",
		From: 2, To: 5, Body: 2, Acid: 4, Tannin: 1, Main: []string{"gamay"},
		any: []string{"morgon", "fleurie", "moulin vent", "brouilly", "chenas", "chiroubles", "julienas", "regnie", "saint amour"}, not: pale},
	{
		Name: "rød Beaujolais", Kind: "Rødvin", Country: "Frankrike", Region: "Beaujolais", Grapes: "Gamay",
		Ageing: "I salg fra midten av januar året etter høstingen. Nouveau kommer allerede i november",
		Taste:  "Bringebær, solbær, jordbær, rips og fiol. Nouveau kan smake banan", Food: "Spekemat, gratenger og lyst kjøtt", Serve: "13 °C",
		To: 4, Body: 2, Acid: 4, Tannin: 1, Main: []string{"gamay"}, words: []string{"beaujolais"}, not: pale, origin: red},
	{
		Name: "Saint-Estèphe", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: medocGrapes,
		Ageing: "I salg tidligst 1. september året etter høstingen", Taste: medocTaste, Food: medocFood, Serve: "17 til 18 °C",
		From: 5, To: 15, Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, Also: []string{"merlot", "cabernet-franc", "malbec"}, words: []string{"saint", "estephe"}},
	{
		Name: "Margaux, Pauillac og Saint-Julien", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: medocGrapes,
		Ageing: "I salg tidligst 1. september året etter høstingen", Taste: medocTaste, Food: medocFood, Serve: "17 til 18 °C",
		From: 5, To: 20, Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, Also: []string{"merlot", "cabernet-franc", "malbec"},
		any: []string{"margaux", "pauillac", "saint julien"}, not: append([]string{"beaujolais"}, pale...)},
	{
		Name: "Médoc og Haut-Médoc", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: medocGrapes,
		Ageing: "I salg tidligst 15. april året etter høstingen",
		Taste:  "Rød frukt, solbær, kaffe, krydder, lakris og sjokolade", Food: "Rødt kjøtt, vilt, fugl og ost", Serve: "17 til 18 °C",
		From: 3, To: 12, Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, Also: []string{"merlot", "cabernet-franc", "malbec"}, words: []string{"medoc"}, not: pale},
	{
		Name: "Saint-Émilion Grand Cru", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Blanding der Merlot vanligvis leder, med Cabernet Franc og Cabernet Sauvignon",
		Ageing: "I salg tidligst 15. mai to år etter høstingen",
		Taste:  "Rips, markjordbær, fiol, vanilje, krydder og lær", Food: "Rødt kjøtt, lam, vilt og faste oster", Serve: "16 til 18 °C",
		From: 5, To: 15, Body: 4, Acid: 3, Tannin: 4, Main: []string{"merlot"}, Also: []string{"cabernet-franc", "cabernet-sauvignon"}, words: []string{"saint", "emilion", "grand", "cru"},
		not: []string{"lussac", "montagne", "puisseguin", "georges"}},
	{
		Name: "Saint-Émilion", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Blanding der Merlot vanligvis leder, med Cabernet Franc og Cabernet Sauvignon",
		Taste: "Rips, markjordbær, fiol, vanilje, krydder og lær", Food: "Rødt kjøtt, lam, vilt og faste oster", Serve: "16 til 18 °C",
		From: 2, To: 6, Body: 4, Acid: 3, Tannin: 4, Main: []string{"merlot"}, Also: []string{"cabernet-franc", "cabernet-sauvignon"}, words: []string{"saint", "emilion"},
		not: []string{"lussac", "montagne", "puisseguin", "georges"}},
	{
		Name: "Pomerol", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Blanding der Merlot vanligvis leder, med Cabernet Franc og Cabernet Sauvignon",
		Ageing: "I salg tidligst 15. november året etter høstingen",
		Taste:  "Rød frukt, fiol, trøffel, vanilje, kakao og lær", Food: "Rødt kjøtt, lam, vilt og faste oster", Serve: "16 til 18 °C",
		From: 5, To: 15, Body: 4, Acid: 3, Tannin: 4, Main: []string{"merlot"}, Also: []string{"cabernet-franc", "cabernet-sauvignon"}, words: []string{"pomerol"}, not: []string{"lalande"}},
	{
		Name: "Sauternes", Kind: "Søtvin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Sémillon, Sauvignon Blanc, Sauvignon Gris og Muscadelle",
		Taste: "Søt, med aprikos, fersken, kvede, sitrus, mandel og honning", Food: "Foie gras, stekt kylling, roquefort og fruktdessert", Serve: "8 til 9 °C",
		From: 3, To: 20, Body: 3, Acid: 3, Main: []string{"semillon"}, Also: []string{"sauvignon-blanc"}, any: []string{"sauternes", "barsac"}, not: []string{"sec"}},
	{
		Name: "tørr hvit Bordeaux", Kind: "Hvitvin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Sauvignon Blanc, Sémillon, Sauvignon Gris og Muscadelle",
		Taste: "Sitron, grapefrukt, mandarin, eksotisk frukt og blomster", Food: "Sjømat, grillet fisk, fugl og pai", Serve: cool,
		From: 2, To: 5, Body: 2, Acid: 5, Also: []string{"sauvignon-blanc", "semillon"}, any: []string{"bordeaux", "entre deux mers"}, not: append([]string{"moelleux", "liquoreux"}, bubbly...), origin: white},
	{
		Name: "rød Bordeaux", Kind: "Rødvin", Country: "Frankrike", Region: "Bordeaux", Grapes: "Blanding av Merlot, Cabernet Sauvignon, Cabernet Franc, Petit Verdot, Malbec og Carmenère",
		Ageing: "I salg tidligst 15. januar året etter høstingen, Bordeaux Supérieur tidligst 1. juli",
		Taste:  "Solbær, bringebær, fiol, vanilje, krydder og lær", Food: "Okse, svinestek, kanin og sopp", Serve: "16 °C",
		To: 7, Body: 4, Acid: 3, Tannin: 4, Main: []string{"merlot"}, Also: []string{"cabernet-sauvignon", "cabernet-franc", "malbec"}, words: []string{"bordeaux"},
		not: append([]string{"clairet", "claret", "cotes"}, pale...), origin: red},
	{
		Name: "hvit Sancerre og Pouilly-Fumé", Kind: "Hvitvin", Country: "Frankrike", Region: "Loiredalen", Grapes: "Bare Sauvignon Blanc",
		Taste: "Sitrus, grapefrukt, mynte, solbær, buksbom, akasie og flint", Food: "Geitost, sjømat, fisk i saus og fugl", Serve: "12 °C",
		To: 5, Body: 2, Acid: 5, Main: []string{"sauvignon-blanc"}, any: []string{"sancerre", "pouilly fume"}, not: []string{"rouge", "rose"}, origin: white},
	{
		Name: "Vouvray", Kind: "Hvitvin", Country: "Frankrike", Region: "Loiredalen", Grapes: "Chenin Blanc, med høyst 5 % Orbois",
		Ageing: "I salg tidligst 1. februar året etter høstingen",
		Taste:  "Sitrus, eple, fersken, mandel, akasie, honning og kvede. Finnes fra tørr til søt", Food: "Stekt kylling, svineside med eple og salte nøtter", Serve: "10 til 11 °C",
		To: 5, Body: 2, Acid: 5, Main: []string{"chenin-blanc"}, words: []string{"vouvray"}, not: append([]string{"traditionnelle", "moelleux", "doux"}, bubbly...)},
	{
		Name: "Chinon, Bourgueil og Saumur-Champigny", Kind: "Rødvin", Country: "Frankrike", Region: "Loiredalen", Grapes: "Cabernet Franc, med litt Cabernet Sauvignon",
		Taste: "Bringebær, kirsebær, solbær, grønn paprika, lakris og krydder", Food: "Spekemat, lyst kjøtt, lam og geitost", Serve: "14 til 16 °C",
		From: 3, To: 10, Body: 3, Acid: 5, Tannin: 4, Main: []string{"cabernet-franc"}, Also: []string{"cabernet-sauvignon"},
		any: []string{"chinon", "bourgueil", "saumur champigny"}, not: pale, origin: red},
	{
		Name: "Riesling fra Alsace", Kind: "Hvitvin", Country: "Frankrike", Region: "Alsace", Grapes: "Bare Riesling", Ageing: alsace,
		Taste: "Ferskenblomst, lindeblomst og blomster. Med årene mineralsk", Food: "Sjømat, fisketerrin, ørret og coq au riesling", Serve: "8 til 10 °C",
		From: 2, To: 10, Body: 1, Acid: 5, Main: []string{"riesling"}, words: []string{"alsace", "riesling"}, not: []string{"vendanges", "grains", "cremant"}},
	{
		Name: "Gewürztraminer fra Alsace", Kind: "Hvitvin", Country: "Frankrike", Region: "Alsace", Grapes: "Bare Gewürztraminer", Ageing: alsace,
		Taste: "Rose, litchi, tropisk frukt, ingefær og krydder", Food: "Foie gras, munster og fruktterte", Serve: "10 til 12 °C",
		From: 2, To: 5, Body: 3, Acid: 1, Main: []string{"gewurztraminer"}, words: []string{"alsace", "gewurztraminer"}, not: []string{"vendanges", "grains"}},
	{
		Name: "Pinot Gris fra Alsace", Kind: "Hvitvin", Country: "Frankrike", Region: "Alsace", Grapes: "Bare Pinot Gris", Ageing: alsace,
		Taste: "Pære, eple og fersken. Med årene røyk, skogbunn, sopp og honning", Food: "Asparges, choucroute, gås og munster", Serve: "10 til 14 °C",
		From: 3, To: 10, Body: 2, Acid: 4, Main: []string{"pinot-gris"}, words: []string{"alsace", "pinot", "gris"}, not: []string{"vendanges", "grains"}},
	{
		Name: "Crémant fra Loire, Alsace og Limoux", Kind: "Musserende vin", Country: "Frankrike",
		Grapes: "Loire: mest Chenin Blanc og Chardonnay. Alsace: blant annet Pinot Blanc og Auxerrois. Limoux: mest Chardonnay",
		Ageing: "Minst 9 måneder på bunnfallet i flasken, og i salg tidligst 12 måneder etter tapping",
		Taste:  "Hvite blomster, hvit og gul frukt, sitrus, brioche og ristet brød", Food: "Aperitiff, fisk, lyst kjøtt og fruktterte", Serve: "6 til 8 °C",
		Also: []string{"chardonnay", "chenin-blanc"}, any: []string{"cremant loire", "cremant alsace", "cremant limoux"}},
	{
		Name: "rød Côtes-du-Rhône Villages", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône", Grapes: "Minst 66 % Grenache, Syrah og Mourvèdre, og alltid Grenache",
		Taste: "Fyldig og raus, med mørk farge. Mer garvestoffer fra steinete jord", Food: "Grillet rødt kjøtt og lam", Serve: "14 til 16 °C",
		From: 2, To: 8, Body: 4, Acid: 3, Tannin: 4, Main: []string{"grenache"}, Also: []string{"syrah", "mourvedre"}, words: []string{"cotes", "rhone", "villages"}, not: pale, origin: red},
	{
		Name: "Gigondas og Vacqueyras", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône", Grapes: "Mest Grenache, med Syrah og Mourvèdre",
		Ageing: "I salg tidligst 31. januar året etter høstingen",
		Taste:  "Bjørnebær, solbær, kirsebær, pepper, ville urter, lakris og lær", Food: "Vilt, oksegryte, grillet lam og spekemat", Serve: "14 til 16 °C",
		From: 3, To: 10, Body: 4, Acid: 3, Tannin: 4, Main: []string{"grenache"}, Also: []string{"syrah", "mourvedre", "cinsaut"}, any: []string{"gigondas", "vacqueyras"}, not: pale},
	{
		Name: "rød Crozes-Hermitage og Saint-Joseph", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône", Grapes: "Syrah. Litt Marsanne og Roussanne er tillatt",
		Taste: "Rød og mørk frukt, solbær, pepper, peon, røyk og lakris", Food: "Spekemat, grillet kjøtt, krydret mat og hare", Serve: "16 til 18 °C",
		From: 2, To: 10, Body: 5, Acid: 3, Tannin: 4, Main: []string{"syrah"}, any: []string{"crozes hermitage", "saint joseph"}, not: pale, origin: red},
	{
		Name: "Côte-Rôtie", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône", Grapes: "Minst 80 % Syrah, resten Viognier",
		Taste: "Fiol, rød og mørk frukt, søte krydder, svisker, skogbunn og lær", Food: "Oksefilet, småvilt og lammegryte", Serve: "16 til 18 °C",
		From: 5, To: 15, Body: 5, Acid: 3, Tannin: 4, Main: []string{"syrah"}, words: []string{"cote", "rotie"}},
	{
		Name: "rød Hermitage", Kind: "Rødvin", Country: "Frankrike", Region: "Rhône", Grapes: "Minst 85 % Syrah, resten Marsanne og Roussanne",
		Taste: "Fiol, rød og mørk frukt, søte krydder, svisker, skogbunn og lær", Food: "Oksefilet, småvilt og lammegryte", Serve: "16 til 18 °C",
		From: 5, To: 20, Body: 5, Acid: 3, Tannin: 4, Main: []string{"syrah"}, words: []string{"hermitage"}, not: append([]string{"crozes", "tain"}, pale...), origin: red},
	{ // only the rules of Côtes de Provence were read
		Name: "rosé fra Provence", Kind: "Rosévin", Country: "Frankrike", Region: "Provence", Grapes: "Blanding av minst to druer, først og fremst Grenache, Cinsaut, Syrah, Mourvèdre og Tibouren",
		Taste: "Tørr, rund og frisk, med rød frukt, fennikel, timian og lindeblomst", Food: "Spekemat, tomat og mozzarella, bouillabaisse og geitost", Serve: "10 til 12 °C",
		To: 2, Also: []string{"grenache", "cinsaut", "syrah", "mourvedre"}, words: []string{"provence"}, origin: label.Origin{Kind: "rosé"}},
	{
		Name: "rød Languedoc", Kind: "Rødvin", Country: "Frankrike", Region: "Languedoc", Grapes: "Blanding av minst to druer, først og fremst Grenache, Syrah og Mourvèdre",
		Taste: "Bringebær, solbær, pepper, krydder og laurbær. Med årene lær og tørket frukt", Food: "Rødt kjøtt, spekemat, fylte tomater og nordafrikansk mat", Serve: "15 til 17 °C",
		From: 2, To: 7, Body: 4, Acid: 3, Tannin: 4, Also: []string{"grenache", "syrah", "mourvedre"}, words: []string{"languedoc"}, not: append([]string{"chinian", "faugeres", "loup"}, pale...), origin: red},
	{
		Name: "Cahors", Kind: "Rødvin", Country: "Frankrike", Region: "Sørvest-Frankrike", Grapes: "Minst 70 % Malbec, med Merlot og Tannat",
		Ageing: "I salg tidligst 15. mars året etter høstingen",
		Taste:  "Svisker, bjørnebær, solbær, fiol, kanel, pepper, kakao og trøffel", Food: "Andeconfit, cassoulet, vilt og roquefort", Serve: "17 til 18 °C",
		From: 4, To: 8, Main: []string{"malbec"}, Also: []string{"merlot"}, words: []string{"cahors"}},

	// Italy
	{
		Name: "Barbaresco", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Bare Nebbiolo",
		Ageing: "Minst 26 måneder, 9 av dem på fat. Riserva minst 50 måneder",
		Taste:  "Kirsebær, rose, lær og anis. Tørr, med faste garvestoffer", Food: "Trøffelrisotto, ravioli med gresskar og retter med fløte eller ost", Serve: mild,
		To: 10, Body: 4, Acid: 4, Tannin: 5, Main: []string{"nebbiolo"}, words: []string{"barbaresco"}},
	{ // the rules are those of Dolcetto d'Alba
		Name: "Dolcetto", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Dolcetto",
		Taste: "Plomme, bjørnebær, kakao, svart pepper og fiol, med litt bitter mandel", Food: "Mørkt kjøtt, bakte tomater, aubergine og grønnsaker med hvitløk", Serve: warm,
		To: 5, Body: 4, Acid: 2, Tannin: 1, words: []string{"dolcetto"}, not: []string{"barbera", "nebbiolo"}},
	{
		Name: "Barbera d'Alba", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Minst 85 % Barbera, resten Nebbiolo",
		Ageing: "Ingen krav til den vanlige. Superiore minst 12 måneder, 4 av dem på fat",
		Taste:  "Syrlige kirsebær, lakris, bjørnebær, tørkede urter og svart pepper", Food: "Retter med salvie, kanel eller hvit pepper", Serve: warm,
		To: 5, Body: 4, Acid: 5, Tannin: 1, Main: []string{"barbera"}, Also: []string{"nebbiolo"}, words: []string{"barbera", "alba"}},
	{
		Name: "Gavi", Kind: "Hvitvin", Country: "Italia", Region: "Piemonte", Grapes: "Bare Cortese",
		Ageing: "Ingen krav til den vanlige. Riserva minst 1 år, 6 måneder av det på flaske",
		Taste:  "Sitron, eple, honningmelon, skjell og mandel", Food: "Pasta med pesto, og sjømat med basilikum og sitron", Serve: cool,
		To: 3, Body: 1, Acid: 4, words: []string{"gavi"}},
	{
		Name: "Moscato d'Asti og Asti", Kind: "Musserende vin", Country: "Italia", Region: "Piemonte", Grapes: "Minst 97 % Moscato bianco",
		Taste: "Søt og lett perlende, med appelsinblomst, fersken, sitron, pære og kaprifol", Food: "Mandelkake", Serve: "3 til 10 °C",
		To: 1, Body: 1, Acid: 4, any: []string{"moscato asti", "asti spumante", "asti dolce"}, not: []string{"barbera", "dolcetto", "secco"}},
	{
		Name: "Chianti Classico", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Minst 80 % Sangiovese",
		Ageing: "I salg tidligst 1. oktober året etter høstingen. Riserva minst 24 måneder, Gran Selezione minst 30",
		Taste:  "Kirsebær, blomster og tomat. Frisk", Food: "Pepperbiff, tomatretter og retter med urter", Serve: warm,
		To: 7, Body: 4, Acid: 4, Tannin: 4, Main: []string{"sangiovese"}, words: []string{"chianti", "classico"}},
	{
		Name: "Chianti", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Minst 70 % Sangiovese",
		Ageing: "I salg tidligst 1. mars året etter høstingen. Riserva minst 2 år",
		Taste:  "Kirsebær, plomme, tomatblad og lær, med faste garvestoffer", Food: "Spagetti med kjøttboller, grønnsakslasagne og tomatsaus", Serve: warm,
		To: 5, Body: 4, Acid: 4, Tannin: 5, Main: []string{"sangiovese"}, words: []string{"chianti"}},
	{
		Name: "Brunello di Montalcino", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Bare Sangiovese",
		Ageing: "Minst 24 måneder på eik og 4 på flaske, og i salg tidligst i januar fem år etter høstingen. Riserva et år senere",
		Taste:  "Kirsebær, plomme, lær, tørkede urter, skogbunn og vanilje", Food: "Rødt kjøtt, vilt, sopp, trøffel og lagret ost", Serve: "18 til 20 °C",
		To: 15, Body: 4, Acid: 4, Tannin: 5, Main: []string{"sangiovese"}, words: []string{"brunello"}},
	{
		Name: "Rosso di Montalcino", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Sangiovese",
		Ageing: "I salg tidligst 1. september året etter høstingen",
		Taste:  "Kirsebær. Tørr og varm, med behagelige garvestoffer", Food: "Pasta med kraftig saus, spekemat, ost og lettere kjøttretter", Serve: "16 til 18 °C",
		Body: 4, Acid: 4, Tannin: 4, Main: []string{"sangiovese"}, words: []string{"rosso", "montalcino"}, not: []string{"toscana"}},
	{
		Name: "Vino Nobile di Montepulciano", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Minst 70 % Sangiovese, som her heter Prugnolo gentile",
		Ageing: "Minst 2 år, det meste på fat. Riserva minst 3 år",
		Taste:  "Syrlige kirsebær, fiol og krydder", Food: sangioveseFood, Serve: warm,
		Body: 4, Acid: 4, Tannin: 4, Main: []string{"sangiovese"}, words: []string{"nobile", "montepulciano"}},
	{ // the aromas on bolgheridoc.com are of single grapes, so the taste is that of Cabernet Sauvignon. No levels: they depend on the blend
		Name: "rød Bolgheri", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Blanding av Cabernet Sauvignon, Merlot og Cabernet Franc, noen ganger med Syrah og Sangiovese",
		Ageing: "I salg tidligst 1. september året etter høstingen. Superiore minst 2 år, 1 av dem på eik",
		Taste:  cabernetTaste + ", når Cabernet Sauvignon leder", Food: cabernetFood, Serve: warm,
		Also: []string{"cabernet-sauvignon", "merlot", "cabernet-franc", "syrah", "sangiovese"}, words: []string{"bolgheri"}, not: append([]string{"vermentino"}, pale...)},
	{
		Name: "Valpolicella Ripasso", Kind: "Rødvin", Country: "Italia", Region: "Veneto", Grapes: valpolicella,
		Ageing: "Gjæret en gang til på skallene fra Amarone. I salg tidligst i januar to år etter høstingen",
		Taste:  "Frukt og vanilje. Tørr, myk og rund, med lavere syre enn en vanlig Valpolicella", Food: "Pasta om vinteren, braisert kjøtt, spekemat og middels lagret ost",
		Main: []string{"corvina"}, words: []string{"ripasso"}},
	{
		Name: "Amarone", Kind: "Rødvin", Country: "Italia", Region: "Veneto", Grapes: valpolicella + ". Druene er tørket før pressing",
		Ageing: "Minst 2 år. Riserva minst 4 år",
		Taste:  "Tørket frukt, tobakk og krydder. Fyldig, varm og myk, men tørr", Food: "Kjøttretter, vilt og lagret ost", Serve: "Litt under romtemperatur",
		To: 12, Body: 5, Tannin: 5, Main: []string{"corvina"}, words: []string{"amarone"}},
	{
		Name: "Valpolicella", Kind: "Rødvin", Country: "Italia", Region: "Veneto", Grapes: valpolicella,
		Ageing: "Ingen krav til den vanlige. Superiore minst 1 år",
		Taste:  "Syrlige kirsebær, kanel, sjokolade, grønn pepper og mandel", Food: "Burger, stekt kylling, pizza og pasta med tomatsaus", Serve: mild,
		To: 5, Body: 3, Acid: 5, Tannin: 1, Main: []string{"corvina"}, words: []string{"valpolicella"}, not: []string{"recioto"}},
	{
		Name: "Soave", Kind: "Hvitvin", Country: "Italia", Region: "Veneto", Grapes: "Minst 70 % Garganega, med Trebbiano di Soave og Chardonnay",
		Taste: "Fersken, honningmelon, sitrus, merian og mandel, med et salt preg", Food: "Kamskjell, risotto, gnocchi med skjell og fisk med urter", Serve: cool,
		To: 5, Body: 2, Acid: 4, Main: []string{"garganega"}, Also: []string{"chardonnay"}, words: []string{"soave"}, not: []string{"recioto"}},
	{
		Name: "Prosecco", Kind: "Musserende vin", Country: "Italia", Region: "Veneto", Grapes: "Minst 85 % Glera",
		Taste: "Grønt eple, honningmelon og pære. Kremet og frisk", Food: "Antipasti, spekemat, mandler og sushi", Serve: cold,
		To: 1, Body: 1, Acid: 4, Main: []string{"glera"}, any: []string{"prosecco", "valdobbiadene"}, not: []string{"rose", "rosato"}},
	{
		Name: "Franciacorta", Kind: "Musserende vin", Country: "Italia", Region: "Lombardia", Grapes: "Chardonnay og Pinot Noir, noen ganger med Pinot Bianco",
		Ageing: "Minst 18 måneder på bunnfallet i flasken. Rosé og Satèn 24, med årgang 30, Riserva 60",
		Taste:  "Sitron, fersken, lyse kirsebær, mandel og ristet brød", Food: "Brie, tørket frukt og salte nøtter", Serve: cold,
		To: 5, Body: 1, Acid: 5, Main: []string{"chardonnay"}, Also: []string{"pinot-noir"}, words: []string{"franciacorta"}},
	{
		Name: "Montepulciano d'Abruzzo", Kind: "Rødvin", Country: "Italia", Region: "Abruzzo", Grapes: "Minst 85 % Montepulciano",
		Ageing: "Den vanlige kommer i salg fra februar året etter høstingen. Riserva minst 24 måneder",
		Taste:  "Røde plommer, bjørnebær, timian og krydder", Food: "Pølser, oksebryst, lagret ost og bakte rotgrønnsaker", Serve: warm,
		To: 5, Body: 4, Acid: 4, Tannin: 4, words: []string{"montepulciano", "abruzzo"}, not: []string{"cerasuolo", "riserva"}},
	{ // the rules are those of Primitivo di Manduria, the levels those of the same grape under the name Zinfandel
		Name: "Primitivo", Kind: "Rødvin", Country: "Italia", Region: "Puglia", Grapes: "Primitivo, samme drue som Zinfandel. En Primitivo di Manduria har minst 85 %",
		Taste: primitivoTaste, Food: primitivoFood, Serve: warm,
		To: 5, Body: 4, Acid: 2, Tannin: 4, Main: []string{"zinfandel"}, words: []string{"primitivo"}, not: pale},
	{
		Name: "Etna Rosso", Kind: "Rødvin", Country: "Italia", Region: "Sicilia", Grapes: "Minst 80 % Nerello Mascalese, med Nerello Cappuccio",
		Ageing: "Ingen krav til den vanlige. Riserva minst 4 år, 12 måneder av det på fat",
		Taste:  "Tørkede kirsebær, appelsinskall, timian og allehånde. Mineralsk og frisk", Food: "Fugl, svin med bakte tomater eller paprika og retter med urter", Serve: mild,
		To: 8, Body: 2, Acid: 4, Tannin: 3, words: []string{"etna"}, not: pale, origin: red},
	{
		Name: "Nero d'Avola", Kind: "Rødvin", Country: "Italia", Region: "Sicilia", Grapes: "Minst 85 % Nero d'Avola",
		Taste: "Mørke kirsebær, mørke plommer, lakris, tobakk og chili", Food: "Braisert kjøtt, oksehalesuppe og oksegryte", Serve: warm,
		Body: 4, Acid: 3, Tannin: 4, Main: []string{"nero-davola"}, words: []string{"nero", "avola"}, not: append([]string{"frappato"}, pale...)},

	// Spain
	{
		Name: "hvit Rioja", Kind: "Hvitvin", Country: "Spania", Region: "Rioja", Grapes: "Blant annet Viura, Garnacha Blanca, Malvasía, Tempranillo Blanco og Maturana Blanca",
		Ageing: "Crianza minst 18 måneder, Reserva 24 og Gran Reserva 48. Alle minst 6 måneder på eikefat",
		Taste:  "Ung: lime, sitronverbena, honningmelon og estragon. Lagret: stekt ananas, honning og hasselnøtt",
		words:  []string{"rioja"}, origin: white},
	{
		Name: "rød Ribera del Duero", Kind: "Rødvin", Country: "Spania", Region: "Castilla y León", Grapes: "Minst 75 % Tempranillo, som her heter Tinto Fino",
		Ageing: "Crianza minst 24 måneder, 12 av dem på eikefat. Reserva 36, 12 på fat. Gran Reserva 60, 24 på fat",
		Taste:  "Rød og mørk frukt og eik. Frisk, og fyldigere når den er lagret", Food: "Biff, burger, lammecarré og ovnsbakt pasta med tomat", Serve: warm,
		To: 10, Body: 4, Acid: 4, Tannin: 4, Main: []string{"tempranillo"}, words: []string{"ribera", "duero"}, not: pale},
	{
		Name: "Priorat", Kind: "Rødvin", Country: "Spania", Region: "Catalonia", Grapes: "Mest Garnacha og Cariñena, ofte med Cabernet Sauvignon, Merlot eller Syrah", Ageing: spanishRed,
		Taste: "Mørke kirsebær, plomme, knust stein, lakris og sjokolade", Food: "Grillet kjøtt og grillede grønnsaker", Serve: warm,
		To: 10, Body: 4, Acid: 4, Tannin: 5, Main: []string{"grenache", "carignan"}, Also: []string{"cabernet-sauvignon", "merlot", "syrah"}, any: []string{"priorat", "priorato"}, not: pale},
	{
		Name: "Albariño fra Rías Baixas", Kind: "Hvitvin", Country: "Spania", Region: "Galicia", Grapes: "Bare Albariño",
		Taste: "Sitronskall, grapefrukt, melon og nektarin, med et salt preg", Food: "Hvit fisk, ceviche, sjømatrisotto, blåskjell og østers", Serve: cold,
		To: 5, Body: 1, Acid: 5, Main: []string{"albarino"}, words: []string{"rias", "baixas"}, not: append([]string{"tinto"}, bubbly...)},
	{ // the same grape without the area on the label. One from another country is not this
		Name: "spansk Albariño", Kind: "Hvitvin", Country: "Spania", Grapes: "Albariño",
		Taste: "Sitronskall, grapefrukt, melon og nektarin, med et salt preg", Food: "Hvit fisk, ceviche, sjømatrisotto, blåskjell og østers", Serve: cold,
		To: 5, Body: 1, Acid: 5, Main: []string{"albarino"}, words: []string{"albarino"}, not: append([]string{"tinto"}, bubbly...), origin: from("white", "Spain")},
	{
		Name: "Verdejo fra Rueda", Kind: "Hvitvin", Country: "Spania", Region: "Castilla y León", Grapes: "Mest Verdejo",
		Taste: "Lime, melon, grapefrukt, fennikel og hvit fersken", Food: "Fisketaco, limekylling og carnitas", Serve: cold,
		To: 5, Body: 1, Acid: 4, any: []string{"rueda verdejo"}, not: []string{"dorado", "palido"}},
	{
		Name: "Cava", Kind: "Musserende vin", Country: "Spania", Grapes: "Mest Macabeo, Xarel-lo og Parellada. Chardonnay er også vanlig",
		Ageing: "Minst 9 måneder på bunnfallet i flasken. Reserva 18, Gran Reserva 30, Paraje Calificado 36",
		Taste:  "Kvede, lime, gult eple, kamille og mandel", Food: "Tapas, paella og meksikansk mat", Serve: cold,
		To: 5, Body: 1, Acid: 5, Also: []string{"chardonnay"}, words: []string{"cava"}},
	{
		Name: "Garnacha fra Aragón", Kind: "Rødvin", Country: "Spania", Region: "Aragón", Grapes: "Garnacha, alene eller i blanding", Ageing: spanishRed,
		Taste: "Kokte jordbær, grillede plommer, lær, tørkede urter og blodappelsin", Food: "Stekt kjøtt og bakte grønnsaker", Serve: warm,
		Body: 4, Acid: 3, Tannin: 3, Main: []string{"grenache"}, any: []string{"campo borja", "calatayud", "garnacha carinena"}, not: append([]string{"blanca", "priorat", "montsant", "rioja"}, pale...)},
	{
		Name: "Monastrell fra Jumilla", Kind: "Rødvin", Country: "Spania", Region: "Murcia", Grapes: "Mest Monastrell, som er samme drue som Mourvèdre", Ageing: spanishRed,
		Taste: "Bjørnebær, svart pepper, kakao, tobakk og stekt kjøtt", Food: "Røkt kjøtt og grillmat", Serve: warm,
		Body: 5, Acid: 3, Tannin: 5, Main: []string{"mourvedre"}, words: []string{"jumilla"}, not: append([]string{"dulce"}, pale...)},
	{
		Name: "manzanilla", Kind: "Sterkvin", Country: "Spania", Region: "Jerez", Grapes: "Mest Palomino",
		Ageing: "Lagret under et lag av gjær i Sanlúcar, i snitt minst 2 år",
		Taste:  "Knusktørr og salt, med mandel, brøddeig og kamille. Uåpnet bør den drikkes innen et år etter kjøpet, og åpnet innen en uke", Food: "Oliven, mandler, spekeskinke, sjømat og fritert fisk", Serve: "6 til 8 °C",
		Body: 1, Acid: 4, words: []string{"manzanilla"}},
	{
		Name: "fino sherry", Kind: "Sterkvin", Country: "Spania", Region: "Jerez", Grapes: "Mest Palomino",
		Ageing: "Lagret under et lag av gjær, i snitt minst 2 år",
		Taste:  "Knusktørr, med grønt eple, mandel og brøddeig. Uåpnet bør den drikkes innen et år etter kjøpet, og åpnet innen en uke", Food: "Oliven, mandler, spekeskinke, sjømat og fritert fisk", Serve: "6 til 8 °C",
		Body: 1, Acid: 4, any: []string{"fino sherry", "fino jerez", "fino xerez"}, not: []string{"tinto", "amontillado", "cream"}},
	{
		Name: "amontillado", Kind: "Sterkvin", Country: "Spania", Region: "Jerez", Grapes: "Mest Palomino",
		Ageing: "Først under et lag av gjær, så i kontakt med luft. I snitt minst 2 år",
		Taste:  "Tørr, med nøtter, edelt tre og karamell. Uåpnet holder den seg opptil 3 år, og åpnet i 2 måneder", Food: "Lyst kjøtt, fet fisk, lagret ost og artisjokk", Serve: "12 til 14 °C",
		any: []string{"amontillado sherry", "amontillado jerez", "amontillado xerez"}, not: []string{"cream", "medium", "dulce"}},
	{
		Name: "oloroso", Kind: "Sterkvin", Country: "Spania", Region: "Jerez", Grapes: "Mest Palomino",
		Ageing: "Alltid i kontakt med luft, aldri under gjær. I snitt minst 2 år",
		Taste:  "Tørr og fyldig, med nøtter, edelt tre og karamell. Uåpnet holder den seg opptil 3 år, og åpnet i 2 måneder", Food: "Rødt kjøtt, vilt, oksehalegryte og sopp", Serve: "12 til 14 °C",
		Body: 5, any: []string{"oloroso sherry", "oloroso jerez", "oloroso xerez"}, not: []string{"cream", "medium", "dulce"}},

	// Portugal
	{ // the dates for the year of sale are left out: the rules of 2010 were replaced in 2022, and the new ones could not be read
		Name: "vintage port", Kind: "Sterkvin", Country: "Portugal", Region: "Douro", Grapes: "Portugisiske druer fra Douro, blant annet Touriga Nacional og Touriga Franca",
		Ageing: "Fra ett eneste år, og tappet etter kort tid på fat. Den modnes på flasken",
		Taste:  "Mørk frukt, plomme og sjokolade. Søt og svært fyldig. Kan ligge i flere tiår", Food: portFood, Serve: "12 til 16 °C",
		Body: 5, Acid: 4, Tannin: 5, Also: []string{"touriga-franca"}, any: []string{"vintage port", "vintage porto"}, not: []string{"late", "lbv", "tawny"}},
	{
		Name: "tawny port", Kind: "Sterkvin", Country: "Portugal", Region: "Douro", Grapes: "Portugisiske druer fra Douro",
		Ageing: "Lagret på trefat. Alderen på etiketten er 10, 20, 30, 40 år eller mer. Colheita er fra ett år, med minst 7 på fat",
		Taste:  "Søt, med tørket frukt, nøtter, karamell, krydder og vanilje. Klar til å drikkes når den kjøpes", Food: "Karamelldessert, salte nøtter og ost", Serve: "10 til 14 °C",
		Also: []string{"touriga-franca"}, any: []string{"tawny", "colheita port", "colheita porto"}, not: []string{"ruby"}},
	{
		Name: "ruby port og LBV", Kind: "Sterkvin", Country: "Portugal", Region: "Douro", Grapes: "Portugisiske druer fra Douro",
		Ageing: "Late Bottled Vintage er fra ett år, og tappet etter 4 til 6 år",
		Taste:  "Søt, med friske bær, mørk frukt, sjokolade og kanel. Klar til å drikkes når den kjøpes", Food: portFood + ", eller med frukt", Serve: "12 til 16 °C",
		Body: 5, Acid: 4, Tannin: 5, Also: []string{"touriga-franca"}, any: []string{"ruby port", "ruby porto", "late bottled vintage", "lbv"}, not: []string{"tawny"}},
	{
		Name: "Madeira", Kind: "Sterkvin", Country: "Portugal", Region: "Madeira", Grapes: "Tinta Negra, Sercial, Verdelho, Boal og Malvasia",
		Ageing: "Alderen på etiketten er fra 5 til over 50 år. Colheita minst 5 år, Frasqueira minst 20 på fat",
		Taste:  "Brent karamell, valnøtt, hasselnøtt, fersken og appelsinskall. Sercial er tørr, Verdelho halvtørr, Boal halvsøt og Malvasia søt. Holder seg svært lenge", Food: "Artisjokk, asparges og ertesuppe", Serve: mild,
		Body: 5, Acid: 4, words: []string{"madeira"}, not: []string{"madeirense"}, origin: label.Origin{Kind: "fortified"}},
	{
		Name: "rød Douro", Kind: "Rødvin", Country: "Portugal", Region: "Douro", Grapes: "Oftest en blanding av mange druer, blant annet Touriga Nacional og Touriga Franca",
		Ageing: "I salg tidligst 15. mai året etter høstingen. Reserva minst 12 måneder",
		Taste:  "Blåbær, fiol, plomme, mynte og skifer, med mye garvestoffer", Food: "Tykk biff, gjerne med blåmuggost", Serve: warm,
		To: 10, Body: 5, Acid: 4, Tannin: 5, Also: []string{"touriga-franca", "tempranillo"}, words: []string{"douro"}, not: append([]string{"branco"}, pale...), origin: red},
	{
		Name: "hvit Vinho Verde", Kind: "Hvitvin", Country: "Portugal", Region: "Minho", Grapes: "Mest Loureiro, Alvarinho, Arinto, Avesso, Azal og Trajadura",
		Taste: "Sitronbrus, rosa grapefrukt, lime, gult eple og hvite blomster, ofte med litt perler", Food: "Fisketaco, ceviche, sushi og salat", Serve: cold,
		To: 3, Body: 1, Acid: 5, Also: []string{"albarino"}, words: []string{"vinho", "verde"}, not: append([]string{"tinto"}, "rose", "rosado")},
	{
		Name: "rød Alentejo", Kind: "Rødvin", Country: "Portugal", Region: "Alentejo", Grapes: "Oftest en blanding av Aragonez, Trincadeira, Castelão, Alfrocheiro og Alicante Bouschet",
		Taste: "Raus frukt og mokka, med myke garvestoffer",
		Body:  5, Also: []string{"tempranillo"}, any: []string{"alentejo", "alentejano"}, not: append([]string{"branco"}, pale...), origin: red},
	{
		Name: "rød Dão", Kind: "Rødvin", Country: "Portugal", Region: "Dão", Grapes: "Blant annet Touriga Nacional, Alfrocheiro, Aragonez og Jaen",
		Ageing: "Minst 8 måneder. Reserva minst 24, Garrafeira minst 36",
		Taste:  "Intens moden frukt og fin syre. Blir fløyelsmyk med årene",
		Body:   4, Acid: 4, Also: []string{"tempranillo"}, words: []string{"dao"}, not: append([]string{"branco"}, pale...), origin: red},

	// Germany and Austria
	{ // before Kabinett: a dry one says trocken
		Name: "Riesling trocken", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Minst 85 % Riesling",
		Ageing: "Trocken er tørr, med høyst 9 gram sukker per liter. GG er de beste tørre vinene fra toppmarkene til VDP, og kommer i salg tidligst i september året etter høstingen",
		Taste:  "Fersken, eple, lime og flint. Med årene bensin", Serve: cold,
		Body: 1, Acid: 5, Main: []string{"riesling"}, any: []string{"riesling trocken", "riesling gg", "riesling grosses gewachs", "riesling grosses gewaechs"}, not: []string{"sekt"}, origin: from("white", "Germany")},
	{
		Name: "Riesling Kabinett og Spätlese", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Minst 85 % Riesling",
		Ageing: "Navnene sier hvor modne druene var, ikke hvor søt vinen er. Spätlese er høstet senere enn Kabinett",
		Taste:  "Lime, grønt eple, fersken, sjasmin og bivoks. Kabinett er lett, Spätlese mer moden og intens", Food: "Krydret indisk og asiatisk mat, and, svin, reker og krabbe", Serve: cold,
		Body: 1, Acid: 5, Main: []string{"riesling"}, any: []string{"riesling kabinett", "riesling spatlese", "riesling spaetlese"}, not: []string{"sekt"}},
	{
		Name: "Spätburgunder", Kind: "Rødvin", Country: "Tyskland", Grapes: "Minst 85 % Pinot Noir, som heter Spätburgunder på tysk",
		Taste: "Bringebær, kirsebær, sopp og vanilje", Food: "Stek, vilt og ost til de kraftige", Serve: "16 til 18 °C",
		To: 7, Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"}, words: []string{"spatburgunder"}, not: append([]string{"weissherbst", "noirs"}, append(bubbly, pale...)...)},
	{
		Name: "Grauburgunder", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Minst 85 % Pinot Gris, som heter Grauburgunder på tysk",
		Taste: "Hvit fersken, sitron, melon og grønn mandel", Food: "Sjømat, pasta, lam, fugl og modne myke oster", Serve: cool,
		To: 3, Body: 2, Acid: 4, Main: []string{"pinot-gris"}, any: []string{"grauburgunder", "grauer burgunder", "rulander"}},
	{
		Name: "Weissburgunder", Kind: "Hvitvin", Country: "Tyskland", Grapes: "Minst 85 % Pinot Blanc, som heter Weissburgunder på tysk",
		Taste: "Mild, med pære, fersken, mandel og sitron", Food: "Sjømat, fisk, kalv, svin og fugl", Serve: cool,
		To: 3, Body: 1, Acid: 3, any: []string{"weissburgunder", "weisser burgunder"}},
	{
		Name: "sekt", Kind: "Musserende vin", Country: "Tyskland", Grapes: "Mange druer er tillatt. Står en drue på etiketten, er det mest av den",
		Ageing: "Minst 6 måneder på tank eller 9 på flaske. Winzersekt minst 9 måneder på bunnfallet",
		Taste:  "Frisk. Smaken følger druen på etiketten", Serve: "8 til 10 °C",
		To: 3, any: []string{"sekt", "winzersekt"}},
	{
		Name: "Grüner Veltliner", Kind: "Hvitvin", Country: "Østerrike", Grapes: "Minst 85 % Grüner Veltliner",
		Taste: "Lime, grapefrukt, stikkelsbær, grønne bønner, hvit pepper og urter", Food: "Wienerschnitzel, tonkatsu og ramen", Serve: cool,
		To: 5, Body: 2, Acid: 5, Main: []string{"gruner-veltliner"}, any: []string{"veltliner", "weinviertel"}},
	{
		Name: "østerriksk Riesling", Kind: "Hvitvin", Country: "Østerrike", Grapes: "Minst 85 % Riesling",
		Taste: rieslingTaste, Serve: cold,
		To: 7, Body: 1, Acid: 5, Main: []string{"riesling"}, words: []string{"riesling"}, not: []string{"sekt"}, origin: from("white", "Austria")},
	{
		Name: "Blaufränkisch", Kind: "Rødvin", Country: "Østerrike", Grapes: "Minst 85 % Blaufränkisch",
		Taste: "Bjørnebær, mørke kirsebær, mørk sjokolade, allehånde og pepper", Food: "Røkt pølse, potetgulasj og grillet kylling", Serve: warm,
		To: 10, Body: 3, Acid: 4, Tannin: 4, words: []string{"blaufrankisch"}, not: pale},
	{
		Name: "Zweigelt", Kind: "Rødvin", Country: "Østerrike", Grapes: "Minst 85 % Zweigelt",
		Taste: "Røde kirsebær, bringebær, svart pepper og lakris", Food: "Grillet kylling og grillpølser", Serve: mild,
		To: 5, Body: 2, Acid: 4, Tannin: 1, words: []string{"zweigelt"}, not: pale},

	// The rest of the world
	{
		Name: "Sauvignon Blanc fra Marlborough", Kind: "Hvitvin", Country: "New Zealand", Region: "Marlborough", Grapes: "Minst 85 % Sauvignon Blanc",
		Taste: "Pasjonsfrukt, stikkelsbær, grapefrukt, lime, rød paprika og nyklipt gress", Food: "Kylling eller fisk med urtesaus, geitost, feta og thaimat", Serve: cool,
		To: 3, Body: 2, Acid: 5, Main: []string{"sauvignon-blanc"}, words: []string{"sauvignon", "marlborough"}, not: append([]string{"cabernet"}, bubbly...)},
	{
		Name: "Pinot Noir fra New Zealand", Kind: "Rødvin", Country: "New Zealand", Grapes: "Minst 85 % Pinot Noir",
		Taste: "Bringebær, kirsebær, plomme, urter og krydder", Food: pinotFood, Serve: mild,
		To: 8, Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"}, words: []string{"pinot", "noir"}, not: append([]string{"noirs"}, append(bubbly, pale...)...), origin: from("red", "New Zealand")},
	{
		Name: "Shiraz fra Barossa og McLaren Vale", Kind: "Rødvin", Country: "Australia", Region: "South Australia", Grapes: "Minst 85 % Shiraz, som er samme drue som Syrah",
		Taste: syrahTaste, Food: syrahFood, Serve: warm,
		To: 10, Body: 5, Acid: 3, Tannin: 4, Main: []string{"syrah"}, any: []string{"shiraz barossa", "shiraz mclaren vale"}, not: append([]string{"grenache", "sparkling"}, pale...)},
	{
		Name: "australsk Cabernet Sauvignon", Kind: "Rødvin", Country: "Australia", Grapes: "Minst 85 % Cabernet Sauvignon. Cabernets i flertall er en blanding",
		Taste: cabernetTaste, Food: cabernetFood, Serve: warm,
		Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, words: []string{"cabernet"}, not: append([]string{"franc", "shiraz", "merlot"}, pale...), origin: from("red", "Australia")},
	{
		Name: "Cabernet Sauvignon fra California", Kind: "Rødvin", Country: "USA", Grapes: "Minst 75 % Cabernet Sauvignon. Med Napa Valley på etiketten er minst 85 % av druene derfra",
		Taste: cabernetTaste, Food: cabernetFood, Serve: warm,
		Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, words: []string{"cabernet"}, not: append([]string{"franc", "ruby", "merlot", "zinfandel"}, pale...), origin: from("red", "USA")},
	{
		Name: "Zinfandel", Kind: "Rødvin", Country: "USA", Grapes: "Minst 75 % Zinfandel, samme drue som Primitivo",
		Taste: primitivoTaste, Food: "Marokkansk og tyrkisk mat, grillribbe, pulled pork og lammestek", Serve: warm,
		To: 5, Body: 4, Acid: 2, Tannin: 4, Main: []string{"zinfandel"}, words: []string{"zinfandel"}, not: append([]string{"white"}, pale...), origin: from("red", "USA")},
	{
		Name: "Chardonnay fra California", Kind: "Hvitvin", Country: "USA", Grapes: "Minst 75 % Chardonnay",
		Taste: chardonnayTast, Food: chardonnayFood, Serve: cool,
		To: 5, Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"chardonnay"}, not: append([]string{"blancs"}, bubbly...), origin: from("white", "USA")},
	{
		Name: "Pinot Noir fra Oregon og California", Kind: "Rødvin", Country: "USA", Grapes: "Minst 90 % Pinot Noir i Oregon og 75 % i California",
		Taste: pinotTaste, Food: pinotFood, Serve: mild,
		To: 7, Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"}, words: []string{"pinot", "noir"}, not: append([]string{"noirs"}, append(bubbly, pale...)...), origin: from("red", "USA")},
	{
		Name: "argentinsk Malbec", Kind: "Rødvin", Country: "Argentina", Grapes: "Minst 85 % Malbec",
		Taste: "Røde plommer, bjørnebær, vanilje, søt tobakk og kakao", Food: "Magert rødt kjøtt, burger og blåmuggost", Serve: warm,
		To: 5, Body: 5, Acid: 2, Tannin: 3, Main: []string{"malbec"}, words: []string{"malbec"}, not: append([]string{"merlot", "cabernet", "syrah"}, pale...), origin: from("red", "Argentina")},
	{
		Name: "chilensk Cabernet Sauvignon", Kind: "Rødvin", Country: "Chile", Grapes: "Minst 75 % Cabernet Sauvignon",
		Taste: cabernetTaste, Food: cabernetFood, Serve: warm,
		Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, words: []string{"cabernet"}, not: append([]string{"franc", "merlot", "carmenere"}, pale...), origin: from("red", "Chile")},
	{
		Name: "Carmenère", Kind: "Rødvin", Country: "Chile", Grapes: "Minst 75 % Carmenère",
		Taste: "Bringebær, mørke plommer, paprika, vanilje, grønn pepper og urter", Food: "Grillet kjøtt med chimichurri, svinestek, kalkun og and", Serve: warm,
		To: 5, Body: 3, Acid: 4, Tannin: 3, words: []string{"carmenere"}, not: pale},
	{
		Name: "sørafrikansk Chenin Blanc", Kind: "Hvitvin", Country: "Sør-Afrika", Grapes: "Minst 85 % Chenin Blanc. Druen heter også Steen",
		Taste: "Kvede, gult eple, pære, kamille og honning", Food: "Stekt kylling og kalkun. De rike og litt søte til asiatisk mat", Serve: cool,
		To: 3, Body: 2, Acid: 5, Main: []string{"chenin-blanc"}, any: []string{"chenin", "steen"}, not: bubbly, origin: from("white", "South Africa")},
	{
		Name: "Pinotage", Kind: "Rødvin", Country: "Sør-Afrika", Grapes: "Minst 85 % Pinotage, en krysning av Pinot Noir og Cinsaut",
		Taste: "Mørke kirsebær, bjørnebær, fiken, mynte, vilt og røyk", Food: "Grillmat, oksegryte, braisert ribbe og pepperbiff", Serve: warm,
		Body: 5, Acid: 4, Tannin: 4, Main: []string{"pinotage"}, words: []string{"pinotage"}, not: pale},
	{
		Name: "Cape Blend", Kind: "Rødvin", Country: "Sør-Afrika", Grapes: "En rød blanding, oftest med 30 til 70 % Pinotage. Det er en vane og ingen regel",
		Taste: "Mørke kirsebær, bjørnebær, mynte og røyk, når Pinotage leder", Food: "Grillmat, oksegryte og pepperbiff", Serve: warm,
		Main: []string{"pinotage"}, words: []string{"cape", "blend"}},
	{
		Name: "sørafrikansk Cabernet Sauvignon", Kind: "Rødvin", Country: "Sør-Afrika", Grapes: "Minst 85 % Cabernet Sauvignon",
		Taste: cabernetTaste, Food: cabernetFood, Serve: warm,
		Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, words: []string{"cabernet"}, not: append([]string{"franc", "merlot", "shiraz", "syrah"}, pale...), origin: from("red", "South Africa")},
	{
		Name: "Cap Classique", Kind: "Musserende vin", Country: "Sør-Afrika",
		Ageing: "Gjæret på flasken, med minst 12 måneder på bunnfallet fra 2023-årgangen. Før det 9",
		Taste:  "Sitron, lyse kirsebær, ingefær, fløte og brioche", Food: "Kylling og svin med sursøt saus", Serve: cold,
		To: 8, Body: 1, Acid: 5, any: []string{"cap classique", "mcc"}},
	{ // the rules of 2024. Szamorodni can be dry
		Name: "Tokaji Aszú", Kind: "Søtvin", Country: "Ungarn", Region: "Tokaj", Grapes: "Mest Furmint og Hárslevelű",
		Ageing: "Minst 18 måneder på fat, og i salg tidligst i januar tre år etter høstingen. Minst 120 gram sukker per liter, og 150 for 6 puttonyos",
		Taste:  "Svært søt og frisk, med mandarin, aprikos, honning, ingefær og marsipan", Food: "Foie gras, blåmuggost, crème caramel og pocherte pærer", Serve: cool,
		Body: 3, Acid: 5, any: []string{"aszu", "puttonyos", "tokaji eszencia", "tokaji essencia"}},
	{
		Name: "Assyrtiko fra Santorini", Kind: "Hvitvin", Country: "Hellas", Region: "Santorini", Grapes: "Minst 85 % Assyrtiko, resten Aidani og Athiri",
		Taste: "Lime, pasjonsfrukt, bivoks, flint og salt", Food: "Skalldyr og gresk salat med feta", Serve: cold,
		To: 10, Body: 1, Acid: 5, words: []string{"santorini", "assyrtiko"}, not: []string{"vinsanto"}},
	{
		Name: "engelsk musserende vin", Kind: "Musserende vin", Country: "England", Grapes: "Mest Chardonnay, Pinot Noir og Meunier",
		Ageing: "Gjæret på flasken, med minst 9 måneder på bunnfallet",
		Taste:  "Sitrus, grønn frukt, eple, kjeks og brioche, med høy syre", Food: "Aperitiff, kanapeer og sjømat", Serve: "8 til 10 °C",
		Also: []string{"chardonnay", "pinot-noir", "meunier"}, origin: from("sparkling", "England")},
}

// broad stand after the other entries: they take what is left, by grape, or by color and country.
var broad = []Entry{
	{ // decanter.com, Barbera of Piedmont: simple ones 2 to 3 years
		Name: "Barbera fra Piemonte", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "Minst 85 % Barbera",
		Taste: "Syrlige kirsebær, lakris, bjørnebær, tørkede urter og svart pepper", Food: "Retter med salvie, kanel eller hvit pepper", Serve: warm,
		To: 3, Body: 4, Acid: 5, Tannin: 1, Main: []string{"barbera"}, words: []string{"barbera"}, not: pale},
	{ // langhevini.it. The rules name no fruit, and the levels depend on the grapes
		Name: "Langhe Rosso", Kind: "Rødvin", Country: "Italia", Region: "Piemonte", Grapes: "En eller flere blå druer fra Piemonte. Reglene krever ingen bestemt",
		Taste: "Intens og tørr, med god fylde. Smaken følger druene",
		words: []string{"langhe", "rosso"}},
	{
		Name: "rødvin av tørkede druer", Kind: "Rødvin", Country: "Italia", Grapes: "Druene er tørket før pressing. I Veneto er det ofte Corvina",
		Taste: "Konsentrert, med kirsebær, plomme, krydder og sjokolade",
		any:   []string{"appassimento", "passimento", "appassite", "appassionato"}, origin: red},
	{ // the rules are those of Salice Salentino
		Name: "Negroamaro og Salice Salentino", Kind: "Rødvin", Country: "Italia", Region: "Puglia", Grapes: "Mest Negroamaro. En Salice Salentino har minst 75 %",
		Ageing: "Ingen krav til den vanlige. Riserva minst 24 måneder, 6 av dem på fat",
		Taste:  "Mørke kirsebær, mørke plommer, bjørnebær, svisker og tørket timian", Food: "Pizza med grillet kylling, pulled pork og kjøttboller", Serve: warm,
		To: 5, Body: 4, Acid: 3, Tannin: 4, any: []string{"negroamaro", "salice salentino"}, not: append([]string{"primitivo"}, light...)},
	{
		Name: "rødvin fra Toscana", Kind: "Rødvin", Country: "Italia", Region: "Toscana", Grapes: "Ofte Sangiovese, men også Cabernet Sauvignon, Merlot og Syrah",
		Taste: "Kirsebær, plomme og urter. Smaken varierer mye med druene", Food: sangioveseFood, Serve: warm,
		Also: []string{"sangiovese", "cabernet-sauvignon", "merlot", "syrah"}, any: []string{"toscana", "toscano", "tuscany"}, not: light, origin: red},
	{
		Name: "rødvin fra Veneto", Kind: "Rødvin", Country: "Italia", Region: "Veneto", Grapes: "Ofte Corvina",
		Taste: "Syrlige kirsebær, plomme, urter, pepper og mandel", Food: corvinaFood, Serve: mild,
		To: 5, Body: 3, Acid: 4, Tannin: 1, Also: []string{"corvina"}, any: []string{"veneto", "corvina", "veronese", "verona"}, not: append([]string{"merlot", "cabernet", "pinot"}, light...), origin: red},
	{ // lcrcm.es, winefolly.com tempranillo. The law of 2015 for the words
		Name: "Tempranillo", Kind: "Rødvin", Country: "Spania", Grapes: "Tempranillo, som også heter Tinta de Toro og Cencibel", Ageing: spanishRed,
		Taste: riojaTaste, Food: riojaFood, Serve: warm,
		Body: 4, Acid: 4, Tannin: 4, Main: []string{"tempranillo"}, any: []string{"tempranillo", "tinta toro", "cencibel"}, not: pale, origin: from("red", "Spain")},
	{ // winesofportugal.com regions, winefolly.com touriga-nacional
		Name: "rødvin fra Portugal", Kind: "Rødvin", Country: "Portugal", Grapes: "Oftest en blanding, blant annet av Aragonez, Castelão, Touriga Nacional og Trincadeira",
		Taste: "Blåbær, fiol, plomme og mynte, når Touriga Nacional leder",
		Also:  []string{"tempranillo", "touriga-franca"}, origin: from("red", "Portugal")},
	{ // winesofportugal.com arinto, fernao-pires
		Name: "hvitvin fra Portugal", Kind: "Hvitvin", Country: "Portugal", Grapes: "Ofte Arinto og Fernão Pires",
		Taste:  "Grønt eple, lime og sitron fra Arinto, blomster og mandarin fra Fernão Pires",
		origin: from("white", "Portugal")},
	{ // decanter.com red-wines-lebanon-bekaa, olivemagazine.com lebanese-wine
		Name: "rødvin fra Libanon", Kind: "Rødvin", Country: "Libanon", Region: "Bekaa", Grapes: "Oftest en blanding av Cabernet Sauvignon, Cinsaut, Carignan, Syrah og Merlot",
		Taste: "Moden søt frukt, røde plommer, kirsebær og krydder som røkelse, med mye garvestoffer", Food: "Krydrede kjøttspyd, lammekoteletter, aubergine og tomat",
		Acid: 2, Tannin: 5, Also: []string{"cabernet-sauvignon", "cinsaut", "carignan", "syrah", "merlot"}, origin: from("red", "Lebanon")},
	{ // winefolly.com hungary, furmint
		Name: "hvitvin fra Ungarn", Kind: "Hvitvin", Country: "Ungarn", Grapes: "Ofte Furmint og Hárslevelű",
		Taste: "Sitron, grønt eple, ingefær, røyk og grønn pepper, når Furmint leder", Food: "Fugl eller fisk med urter, sushi og dumplings", Serve: cool,
		not: []string{"riesling", "sauvignon", "chardonnay", "pinot", "szamorodni"}, origin: from("white", "Hungary")},
	{
		Name: "Chardonnay", Kind: "Hvitvin", Grapes: "Chardonnay",
		Taste: chardonnayTast, Food: chardonnayFood, Serve: cool,
		To: 3, Body: 3, Acid: 3, Main: []string{"chardonnay"}, words: []string{"chardonnay"}, not: append([]string{"blancs"}, bubbly...), origin: white},
	{
		Name: "Sauvignon Blanc", Kind: "Hvitvin", Grapes: "Sauvignon Blanc",
		Taste: "Stikkelsbær, grapefrukt, pasjonsfrukt, lime og urter", Food: "Kylling eller fisk med urtesaus, geitost, feta og thaimat", Serve: cool,
		To: 3, Body: 2, Acid: 5, Main: []string{"sauvignon-blanc"}, words: []string{"sauvignon"}, not: append([]string{"cabernet"}, bubbly...), origin: white},
	{
		Name: "Riesling", Kind: "Hvitvin", Grapes: "Riesling",
		Taste: rieslingTaste + ". Finnes både tørr og søt", Food: "Krydret asiatisk mat, and, svin, reker og krabbe", Serve: cold,
		Body: 1, Acid: 5, Main: []string{"riesling"}, words: []string{"riesling"}, not: append([]string{"italico"}, bubbly...)},
	{
		Name: "Pinot Grigio og Pinot Gris", Kind: "Hvitvin", Grapes: "Pinot Gris, som heter Pinot Grigio på italiensk",
		Taste: "Hvit fersken, sitronskall, melon og grønn mandel", Food: "Sjømat, salat, milde oster og fet fisk", Serve: cool,
		To: 3, Body: 2, Acid: 4, Main: []string{"pinot-gris"}, any: []string{"pinot grigio", "pinot gris"}, not: append([]string{"ramato", "blush"}, append(bubbly, "rose", "rosato", "rosado")...)},
	{
		Name: "Cabernet Sauvignon", Kind: "Rødvin", Grapes: "Cabernet Sauvignon",
		Taste: cabernetTaste, Food: cabernetFood, Serve: warm,
		Body: 5, Acid: 4, Tannin: 4, Main: []string{"cabernet-sauvignon"}, words: []string{"cabernet", "sauvignon"}, not: append([]string{"merlot", "shiraz", "syrah"}, pale...)},
	{
		Name: "Merlot", Kind: "Rødvin", Grapes: "Merlot",
		Taste: merlotTaste, Food: "Kalkunstek, braisert okseribbe og pizza", Serve: warm,
		Body: 4, Acid: 3, Tannin: 4, Main: []string{"merlot"}, words: []string{"merlot"}, not: append([]string{"cabernet", "syrah", "shiraz", "malbec"}, pale...)},
	{
		Name: "Syrah og Shiraz", Kind: "Rødvin", Grapes: "Syrah, som heter Shiraz i Australia",
		Taste: syrahTaste, Food: syrahFood, Serve: warm,
		Body: 5, Acid: 3, Tannin: 4, Main: []string{"syrah"}, any: []string{"syrah", "shiraz"}, not: append([]string{"grenache", "cabernet", "sparkling"}, pale...)},
	{
		Name: "Pinot Noir", Kind: "Rødvin", Grapes: "Pinot Noir",
		Taste: pinotTaste, Food: pinotFood, Serve: mild,
		To: 5, Body: 3, Acid: 4, Tannin: 1, Main: []string{"pinot-noir"}, any: []string{"pinot noir", "pinot nero"}, not: append([]string{"noirs"}, append(bubbly, pale...)...), origin: red},
	{ // outside the USA, such as from Puglia
		Name: "Zinfandel", Kind: "Rødvin", Grapes: "Zinfandel, samme drue som Primitivo",
		Taste: primitivoTaste, Food: primitivoFood, Serve: warm,
		To: 5, Body: 4, Acid: 2, Tannin: 4, Main: []string{"zinfandel"}, words: []string{"zinfandel"}, not: append([]string{"white"}, pale...), origin: red},
	{ // winefolly.com provence-rose, deutscheweine.de wine-storage. Taste and food are those of the dry style of Provence
		Name: "tørr rosé", Kind: "Rosévin", Grapes: "Mange druer, alene eller i blanding",
		Taste: "Jordbær, honningmelon, vannmelon og roseblad", Food: "Spekemat, salat, lett pasta og frisk frukt", Serve: cold,
		To: 2, Body: 1, Acid: 3, not: append([]string{"champagne", "zinfandel"}, bubbly...), origin: label.Origin{Kind: "rosé"}},
}
