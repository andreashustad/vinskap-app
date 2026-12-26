package guide

// The facts were read on the pages named at each entry on 2026-12-23 and 2026-12-24. The texts are our own. Aromas, fylde, friskhet,
// garvestoffer and serving come from winefolly.com/grapes unless noted, with its words turned into numbers (low 1, high 5).
// A story shows its source on the page. Where sources disagree, the text says so. Do not add facts from memory.
//
// The pictures in web/static/plates come from commons.wikimedia.org. In the public domain or CC0: "Ampélographie" by Viala
// and Vermorel (1901 to 1910), and Barbera from Gallesio's "Pomona italiana" (1817 to 1839). Licensed CC BY-SA 4.0
// (creativecommons.org/licenses/by-sa/4.0): the watercolors by Claire Felloni, made smaller and with more paper around them.
// The credit must stay on the page. No free picture was found of the grapes without a Plate.
//
// label holds the names that make a wine count as the grape when its type is not in the guide. Areas are there only when
// their rules or their producers say that the grape dominates: Chianti, Brunello, Valpolicella, Amarone, Chablis, Barbaresco,
// Beaujolais, Soave, Gambellara, Prosecco and Sauternes.
// shortcut: a rare white Beaujolais or Grenache blanc counts as the dark grape, add its type to entries.go if one turns up.

const troncy = "Malt av Jules Troncy til verket Ampélographie, 1901 til 1910."
const kreyder = "Malt av Alexis Kreÿder til verket Ampélographie, 1901 til 1910."
const felloni = "Akvarell av Claire Felloni, fra Wikimedia Commons. Lisens CC BY-SA 4.0. Formatet er tilpasset."

var (
	siblings = Story{Title: "De er søsken", Source: "VIVC, det tyske druearkivet",
		Text: "Muscadet lages av Melon de Bourgogne. DNA viser at Melon og Chardonnay har samme foreldre: Pinot og den gamle druen Gouais blanc."}
	fromPinot = Story{Title: "Pinot er forelderen", Source: "VIVC, det tyske druearkivet", With: "chardonnay",
		Text: "DNA viser at Pinot er forelder til både Chardonnay og Melon de Bourgogne, druen i Muscadet."}
	crossing = Story{Title: "To druer ble til Pinotage", Source: "VIVC og Wines of South Africa",
		Text: "Midt på 1920-tallet krysset professor Abraham Perold Cinsaut med Pinot Noir i Sør-Afrika. Resultatet ble Pinotage, landets egen drue."}
)

// From the palest wine to the darkest.
var grapes = []Grape{
	{ // look and smell: vinsdeloire.fr muscadet and melon-b, divineloire.fr melon-de-bourgogne; taste: winefolly.com tasting-and-pairing-muscadet-wine
		Slug: "melon", Name: "Melon de Bourgogne", Say: "me-LÅNG dø bur-GÅNJ", Home: "grønn drue fra Bourgogne, nå hjemme ved Nantes",
		Lead:  "Druen i Muscadet. Tørr, slank og salt som sjøluft.",
		Notes: "Sitron, grønt eple, hvite blomster",
		See:   "Blek gul med et grønt skjær.",
		Smell: "Sitron, grønt eple, pære og hvite blomster. Let etter noe salt.",
		Taste: "Knusktørr, lett og svært frisk. Har vinen ligget på bunnfallet, kjennes den rundere.",
		Body:  1, Acid: 5, Serve: "9 til 11 °C", Food: "Østers med sitron",
		Plate: troncy,
		label: []string{"muscadet"},
		Stories: []Story{with(siblings, "chardonnay"),
			{Title: "Vinteren som ga oss Muscadet", Source: "Vins de Loire", Text: "Frosten i 1709 drepte mange av vinstokkene ved Nantes. Etterpå ble Melon plantet i stor stil, fordi den tåler kulde."}}},
	{ // look: winesofgermany.com riesling; petrol: ourglass.wine; red Riesling: julius-kuehn.de PI2022-07
		Slug: "riesling", Name: "Riesling", Say: "RIS-ling", Home: "grønn drue fra Tyskland",
		Lead:  "Høy syre og mye duft. Finnes fra knusktørr til svært søt.",
		Notes: "Lime, grønt eple, bivoks, sjasmin",
		See:   "Blek gul, gjerne med et grønt skjær.",
		Smell: "Lime, grønt eple, bivoks og sjasmin. Eldre flasker kan lukte bensin, og det er helt normalt.",
		Taste: "Lett i kroppen, med syre som skjærer gjennom.",
		Body:  1, Acid: 5, Serve: "3 til 7 °C", Food: "Skalldyr, and, svin og krydret asiatisk mat",
		Plate: troncy,
		label: []string{"riesling"},
		Stories: []Story{
			{Title: "22 skilling i 1435", Source: "graf-von-katzenelnbogen.de og Wines of Germany", Text: "Så mye betalte slottsforvalteren Klaus Kleinfisch i Rüsselsheim for Riesling-stiklinger. Regnskapet er datert 13. mars 1435 og er den første kjente omtalen av druen."},
			{Title: "Den røde tvillingen", Source: "Julius Kühn-instituttet", Text: "Det finnes en rød Riesling. Lenge trodde mange at den var den opprinnelige, men DNA viser det motsatte: den røde kom fra den hvite."}}},
	{ // look, smell: rules of Prosecco DOC (aisitalia.it); the rest: winefolly.com prosecco, about the wine; name: EU regulation 1166/2009, winescholarguild.com, prosecco.wine; say: no source, only the rules of Italian
		Slug: "glera", Name: "Glera", Say: "GLE-ra", Home: "grønn drue fra Italia, druen i Prosecco",
		Lead:  "Ingen kjenner navnet. Alle kjenner vinen.",
		Notes: "Grønt eple, honningmelon, pære",
		See:   "Strågul og blank, med bobler som varer.",
		Smell: "Grønt eple, honningmelon, pære og hvite blomster.",
		Taste: "Lett og frisk. Prosecco finnes fra knusktørr til halvsøt.",
		Body:  1, Acid: 4, Serve: "3 til 7 °C", Food: "Spekemat, mandler og sushi",
		label: []string{"glera", "prosecco"},
		Stories: []Story{
			{Title: "Druen som måtte bytte navn", Source: "EU-forordning 1166/2009 og Wine Scholar Guild", Text: "Fram til 2009 het druen Prosecco. Da kunne produsenter andre steder plante den og selge Prosecco, de også. Så fikk druen navnet Glera, og Prosecco ble navnet på et område."},
			{Title: "Keiserinnens vin", Source: "Konsortiet for Prosecco", Text: "Sagnet sier at keiserinne Livia, gift med Augustus, ble gammel takket være en vin som het Pucino. Noen mener at den kom fra traktene ved landsbyen Prosecco, men sikkert er det ikke."}}},
	{ // look: vinsdeloire.fr sauvignon-blanc; parent: vivc.de 1929, ucdavis.edu
		Slug: "sauvignon-blanc", Name: "Sauvignon Blanc", Say: "so-vin-JÅNG BLANG", Home: "grønn drue fra Frankrike",
		Lead:  "Grønn og sprø, med duft som slår ut av glasset.",
		Notes: "Stikkelsbær, grapefrukt, pasjonsfrukt",
		See:   "Blek gul med grønt skjær. Blir mer gyllen med alderen.",
		Smell: "Stikkelsbær, grapefrukt, hvit fersken og pasjonsfrukt, med noe grønt og urteaktig.",
		Taste: "Tørr og slank, med høy syre.",
		Body:  2, Acid: 5, Serve: "7 til 12 °C", Food: "Geitost, fisk og retter med urter",
		Plate: troncy, label: []string{"sauvignon blanc"},
		Stories: []Story{
			{Title: "Den uventede forelderen", Source: "UC Davis og VIVC", With: "cabernet-sauvignon", Text: "DNA viste i 1990-årene at Cabernet Sauvignon er et barn av Cabernet Franc og Sauvignon Blanc. «Ingen hadde noen anelse om at Sauvignon Blanc var i slekt», sa forskeren Carole Meredith."},
			{Title: "Feil drue i Chile", Source: "Wine Folly", Text: "Fram til 1980-årene var mye av det Chile kalte Sauvignon Blanc, en annen drue: Sauvignon Vert."}}},
	{ // look: riasbaixaswines.com; origin: vivc.de 15689 says Portugal, riasbaixaswines.com says Galicia
		Slug: "albarino", Name: "Albariño", Say: "al-ba-RI-njo", Home: "grønn drue fra Galicia og Nord-Portugal",
		Lead:  "Lett, frisk og salt. Laget for skalldyr.",
		Notes: "Sitronskall, grapefrukt, nektarin",
		See:   "Blek sitrongul med et gyllent skjær.",
		Smell: "Sitronskall, grapefrukt, honningmelon og nektarin. Let etter noe salt.",
		Taste: "Tørr og lett, med høy syre og salt avslutning.",
		Body:  1, Acid: 5, Serve: "3 til 7 °C", Food: "Skalldyr og hvit fisk",
		label: []string{"albarino", "alvarinho"},
		Stories: []Story{
			{Title: "Australias tabbe", Source: "Decanter", Text: "Bønder i Australia plantet rundt 1500 dekar Albariño. Så viste DNA at det meste var en annen drue, Savagnin."},
			{Title: "Pilegrimenes drue?", Source: "Decanter", Text: "Noen tror at druen er i slekt med Riesling og kom med pilegrimer på vei til Santiago de Compostela. Produsentene i Galicia avviser det: den var der lenge før pilegrimene."}}},
	{ // look: weinvierteldac.at weinviertel-dac; parent: vivc.de 12930 lists only Savagnin
		Slug: "gruner-veltliner", Name: "Grüner Veltliner", Say: "gryner velt-LI-ner", Home: "grønn drue fra Østerrike",
		Lead:  "Østerrikes egen, med et dryss hvit pepper.",
		Notes: "Stikkelsbær, grønne bønner, hvit pepper",
		See:   "Blek til grønngul.",
		Smell: "Stikkelsbær, stjernefrukt, grønne bønner og hvit pepper.",
		Taste: "Tørr og slank, med høy syre og et pepret bitt.",
		Body:  2, Acid: 5, Serve: "7 til 12 °C", Food: "Wienerschnitzel",
		label: []string{"gruner veltliner"},
		Stories: []Story{
			{Title: "Den siste stokken", Source: "Wine Anorak og Weinviertel DAC", Text: "Én eldgammel vinstokk i Sankt Georgen i Østerrike viste seg trolig å være den ukjente forelderen til Grüner Veltliner. Den kan ha vært den siste i verden."},
			{Title: "Hærverk mot en vinstokk", Source: "Wine Anorak", Text: "I 2011 ble den berømte stokken i Sankt Georgen hugget i stykker. Den overlevde, ble formert, og nå er det laget vin av den."}}},
	{ // look: vinsalsace.com pinot-gris-dalsace; origin: vivc.de 9275
		Slug: "pinot-gris", Name: "Pinot Gris", Say: "pi-no GRI", Home: "grårosa drue fra Bourgogne. Heter Pinot Grigio i Italia",
		Lead:  "Én drue, to verdener: lett Pinot Grigio og fyldig Pinot Gris.",
		Notes: "Hvit fersken, sitronskall, melon",
		See:   "Gulgyllen i Alsace. Vin som får ligge med skallene, kan bli kobberfarget.",
		Smell: "Hvit fersken, sitronskall, melon og grønn mandel. Fra Alsace også honning og røyk.",
		Taste: "Slank og frisk i italiensk stil, rundere og tyngre fra Alsace.",
		Body:  2, Acid: 4, Serve: "7 til 12 °C", Food: "Fet fisk, svin og and",
		Plate: troncy, label: []string{"pinot gris", "pinot grigio", "grauburgunder"},
		Stories: []Story{
			{Title: "Pinot Noir som skiftet farge", Source: "VIVC og Wine Folly", With: "pinot-noir", Text: "Pinot Gris er en mutasjon av Pinot Noir. Druene er alt fra gråblå til kobberrosa, og av dem lages det hvitvin."},
			{Title: "Baronen og Tokay", Source: "Vins d'Alsace", Text: "Sagnet sier at baron Lazare de Schwendi tok med seg stokkene fra Tokaj i Ungarn rundt 1565. I Alsace het vinen Tokay helt til 2007, men druen har trolig ikke noe med Ungarn å gjøre."}}},
	{ // look: vinsdeloire.fr savennieres and vouvray; Steen: wosa.co.za Chenin doc 2021
		Slug: "chenin-blanc", Name: "Chenin Blanc", Say: "sjø-næng BLANG", Home: "grønn drue fra Loire",
		Lead:  "Høy syre og eplehage. Fra knusktørr til honningsøt.",
		Notes: "Kvede, gult eple, kamille",
		See:   "Blek gul til gyllen. De søte kan gå mot rav.",
		Smell: "Kvede, gult eple, pære, kamille og honning.",
		Taste: "Slank, med høy syre som bærer både tørre og søte viner.",
		Body:  2, Acid: 5, Serve: "7 til 12 °C", Food: "Svin med eple og sørøstasiatisk mat",
		Plate: troncy, label: []string{"chenin"},
		Stories: []Story{
			{Title: "Druen uten navn", Source: "Wines of South Africa", Text: "I Sør-Afrika dyrket de druen i 300 år og kalte den Steen, uten å vite hva den var. Først på 1960-tallet kjente professor Orffer igjen bladet: Det var Chenin Blanc."}}},
	{ // look, smell, share: rules of Soave DOC (aisitalia.it); family, Grecanico: Crespan et al., Vitis 2008; say: treccani.it garganega
		Slug: "garganega", Name: "Garganega", Say: "gar-GA-ne-ga", Home: "grønn drue fra Italia, hjemme i Soave",
		Lead:  "Druen i Soave. Slank og tørr, med mandel når den blir eldre.",
		Notes: "Fersken, honningmelon, mandarin",
		See:   "Strågul, noen ganger med et grønt skjær.",
		Smell: "Fersken, honningmelon, mandarin og merian, med mandel og hvite blomster.",
		Taste: "Tørr og slank, med frisk syre og noe salt. Med årene kommer moden mandarin og ristet mandel.",
		Body:  2, Acid: 4, Serve: "7 til 12 °C", Food: "Lyst kjøtt, tofu og fisk",
		label: []string{"garganega", "soave", "gambellara", "grecanico"},
		Stories: []Story{
			{Title: "Slekt i hele Italia", Source: "Vitis, 2008", Text: "DNA viser at Garganega er nær slekt med minst sju andre druer, blant dem Trebbiano Toscano, som også heter Ugni blanc. Hvem som er forelder og hvem som er barn, vet ingen."},
			{Title: "Samme drue på Sicilia", Source: "Vitis, 2008, og VIVC", Text: "På Sicilia dyrkes en drue som heter Grecanico Dorato. DNA viser at den og Garganega er den samme."}}},
	{ // look: consorziodelroero.it DISCIPLINARE-DOCG_Roero 2018
		Slug: "arneis", Name: "Arneis", Say: "ar-NEIS", Home: "grønn drue fra Roero i Piemonte",
		Lead:  "Rund og myk hvitvin som nesten forsvant.",
		Notes: "Fersken, gult eple, honning",
		See:   "Strågul, noen ganger mot gyllen.",
		Smell: "Fersken, gult eple, honning og rå mandel.",
		Taste: "Rund, nesten voksaktig, med mild syre.",
		Body:  3, Acid: 2, Serve: "7 til 12 °C", Food: "Stekte kamskjell",
		label: []string{"arneis"},
		Stories: []Story{
			{Title: "Reddet i siste liten", Source: "Wine Folly", Text: "På 1970-tallet var Arneis nesten borte. Noen få produsenter i Piemonte tok vare på den, og nå er den tilbake."},
			{Title: "Liten rakker?", Source: "Wine Folly og konsortiet i Roero", Text: "Navnet skal bety «liten rakker» på dialekt, fordi druen er vrien å dyrke. Produsentene i Roero har en annen forklaring: det kommer av stedsnavnet Renesio."}}},
	{ // look: australianwine.com Hunter Valley guide, bordeaux.com semillon, decanter.com Hunter Valley; body: winefolly.com says medium in the figures and full in the text; Sauternes: docs/area-facts.txt
		Slug: "semillon", Name: "Sémillon", Say: "se-mi-JÅNG", Home: "grønn drue fra Bordeaux",
		Lead:  "Druen bak Sauternes. Tørr når den er ung, gyllen når den er søt eller gammel.",
		Notes: "Sitron, bivoks, fersken, kamille",
		See:   "Fra Hunter Valley i Australia er den nesten fargeløs som ung. Søt vin fra Bordeaux er gyllen, og med alderen blir den tørre det også.",
		Smell: "Sitron, bivoks, fersken og kamille. Let etter noe salt.",
		Taste: "Silkemyk, nesten oljete. Syren er mild i Bordeaux og høy i Hunter Valley.",
		Body:  3, Acid: 3, Serve: "7 til 12 °C, kaldere når den er søt", Food: "Sushi og salat med geitost",
		Plate: troncy, label: []string{"semillon", "sauternes"},
		Stories: []Story{
			{Title: "Den grønne druen i Kapp", Source: "Winemag", Text: "På 1820-tallet var det meste av vinmarkene i Sør-Afrika Sémillon. Embetsmannen William Bird anslo 93 %. Den ble kalt «den vanlige grønne druen»."},
			{Title: "Klasen som ombestemmer seg", Source: "Decanter", Text: "I gamle vinmarker i Sør-Afrika finnes det Sémillon med røde druer. En klase kan være grønn ett år, rød det neste, og så grønn igjen."},
			{Title: "Riesling som ikke var det", Source: "Decanter", Text: "I Hunter Valley i Australia het druen Shepherd's Riesling, og senere Hunter River Riesling. Riesling var den aldri."}}},
	{ // look: bourgogne-wines.com chardonnay, mastersommeliers.org grape profiles
		Slug: "chardonnay", Name: "Chardonnay", Say: "sjar-då-NÆ", Home: "grønn drue fra Bourgogne",
		Lead:  "Blir det vinmakeren vil: slank og frisk, eller fyldig med smør og vanilje.",
		Notes: "Sitron, gult eple, smør",
		See:   "Fra blek gull til dypere gull. Alder og fat gir mer farge.",
		Smell: "Sitron, gult eple og ananas. Smør og vanilje kommer mest fra kjelleren, ikke fra druen.",
		Taste: "Middels fylde og middels syre. Fat gjør den rund og kremet.",
		Body:  3, Acid: 3, Serve: "7 °C for de slanke, 12 °C for de fatlagrede", Food: "Østers og skalldyr",
		Plate: troncy,
		label: []string{"chardonnay", "chablis"},
		Stories: []Story{with(siblings, "melon"),
			{Title: "Druen fra landsbyen", Source: "Bourgogne-Wines", Text: "Chardonnay er også en landsby i Bourgogne, og den ga druen navn. Der lager de fortsatt vin."}}},
	{ // look: vinsalsace.com gewurztraminer-dalsace; origin: vivc.de 12609 (Germany), winefolly.com
		Slug: "gewurztraminer", Name: "Gewürztraminer", Say: "ge-VYRTS-tra-mi-ner", Home: "rosa drue med omstridt opphav",
		Lead:  "Litchi og roser. Kjennes igjen med bind for øynene.",
		Notes: "Litchi, rose, ingefær",
		See:   "Dyp gul med gyllent skjær. Fargen kommer av de rosa skallene.",
		Smell: "Litchi, rose, grapefrukt, mandarin og ingefær.",
		Taste: "Rund og ofte litt søt, med lav syre.",
		Body:  3, Acid: 1, Serve: "6 til 8 °C", Food: "Munster-ost og krydret mat fra India og Marokko",
		Plate: felloni, label: []string{"gewurztraminer"},
		Stories: []Story{
			{Title: "Duften er en mutasjon", Source: "VIVC, det tyske druearkivet", Text: "Gewürztraminer er en mutasjon av den gamle druen Savagnin Rose, og den er aromatisk."},
			{Title: "Fra landsbyen Tramin?", Source: "Wine Folly og VIVC", Text: "Mange mener at druen kommer fra Tramin i Sør-Tirol, og navnet peker dit. Druearkivet VIVC sier Tyskland. Ingen vet sikkert."}}},
	{ // look: decanter.com cinsault-south-africas-new-star, "pale"
		Slug: "cinsaut", Name: "Cinsaut", Say: "sæng-SÅ", Home: "blå drue fra Sør-Frankrike",
		Lead:  "Lys, myk og full av røde bær.",
		Notes: "Bringebær, rips, syrlige kirsebær",
		See:   "Lys rød.",
		Smell: "Bringebær, rips, syrlige kirsebær, fiol og svart te.",
		Taste: "Lett og saftig, nesten uten garvestoffer.",
		Body:  2, Acid: 3, Tannin: 1, Serve: "15 til 20 °C", Food: "Gryteretter",
		Plate: troncy,
		label: []string{"cinsaut", "cinsault"},
		Stories: []Story{
			with(crossing, "pinotage"),
			{Title: "Feil navn i over hundre år", Source: "Lodi Winegrape Commission", Text: "En vingård i Lodi i California ble plantet i 1886 med en drue eierne kalte Black Malvoisie. Først på 2000-tallet ble det klart at den var Cinsaut."}}},
	{ // look: beaujolais.com beaujolais, vinsdeloire.fr gamay; parents: vivc.de 4377
		Slug: "gamay", Name: "Gamay", Say: "ga-MÆ", Home: "blå drue fra Frankrike, mest kjent fra Beaujolais",
		Lead:  "Saftig, lett og blomstrende. Gjerne litt kald.",
		Notes: "Granateple, bjørnebær, fiol",
		See:   "Lys, klar rød, noen ganger mot lilla.",
		Smell: "Granateple, bjørnebær, fiol, peon og litt jord.",
		Taste: "Lett og frisk, med svært milde garvestoffer.",
		Body:  2, Acid: 4, Tannin: 1, Serve: "12 til 14 °C", Food: "Biff stroganoff og laks",
		Plate: troncy, label: []string{"gamay", "beaujolais"},
		Stories: []Story{
			{Title: "Forbudt av hertugen", Source: "The World of Fine Wine", Text: "I 1395 ga hertug Filip den dristige av Burgund ordre om å rive opp all Gamay. Hertugen kalte den svært dårlig og svært troløs."},
			{Title: "Chardonnays bror", Source: "VIVC og Decanter", With: "chardonnay", Text: "Gamay har samme foreldre som Chardonnay: Pinot og Gouais blanc. Gouais blanc var selv forbudt flere steder, fordi den ble regnet som så dårlig."}}},
	{ // look, name: bourgogne-wines.com pinot-noir
		Slug: "pinot-noir", Name: "Pinot Noir", Say: "pi-no NOAR", Home: "blå drue fra Bourgogne",
		Lead:  "Lys og silkemyk, med rød frukt og skogbunn.",
		Notes: "Bringebær, kirsebær, sopp",
		See:   "Lys, klar rubinrød. Blir blekere med alderen og kan gå mot murstein.",
		Smell: "Bringebær, kirsebær, sopp og vanilje.",
		Taste: "Silkemyk, med frisk syre og lite garvestoffer.",
		Body:  3, Acid: 4, Tannin: 1, Serve: "12 til 15 °C", Food: "And",
		Plate: felloni,
		label: []string{"pinot noir", "spatburgunder"},
		Stories: []Story{fromPinot,
			{Title: "Kongledruen", Source: "Bourgogne-Wines og VIVC", Text: "Navnet kommer av de små, tette klasene, som ligner kongler. Druen har samlet seg 449 navn rundt i verden."}}},
	{ // look: winesofgermany.com black-riesling; miller, frost: champagne.fr; mutation: vivc.de 9278, doi of the chimera study: pmc.ncbi.nlm.nih.gov PMC3504490; say: en.wiktionary.org meunier
		Slug: "meunier", Name: "Meunier", Say: "mø-NJE", Home: "blå drue fra Frankrike, mest kjent fra Champagne",
		Lead:  "Den tredje store druen i Champagne. Fruktig og lett.",
		Notes: "Syrlige kirsebær, granateple, rose",
		See:   "Som rødvin er den rubinrød mot murstein.",
		Smell: "Syrlige kirsebær, granateple, rose, sopp og jord.",
		Taste: "Knusktørr og lett, med frisk syre og milde garvestoffer.",
		Body:  2, Acid: 4, Tannin: 1, Serve: "12 til 15 °C", Food: "Svin, and, sopp og grillede grønnsaker",
		Plate: kreyder, label: []string{"meunier", "schwarzriesling", "mullerrebe"},
		Stories: []Story{
			{Title: "Mølleren", Source: "Comité Champagne", Text: "Meunier betyr møller. Om våren ser blader og knopper ut som om noen har drysset mel på dem."},
			{Title: "Pinot Noir i ny drakt", Source: "VIVC og Journal of Experimental Botany", With: "pinot-noir", Text: "Meunier er en mutasjon av Pinot Noir. Forandringen sitter bare i det ytterste laget av celler."},
			{Title: "Svart Riesling?", Source: "Wines of Germany", Text: "I Tyskland heter druen Schwarzriesling, altså svart Riesling. Den er ikke i slekt med Riesling. Et annet tysk navn er Müllerrebe, møllerranke."}}},
	{ // look: winefolly.com barolo-barbaresco, wine-searcher.com nebbiolo; name: langhevini.it nebbiolo; Freisa: doi 10.1038/s41598-020-72799-6
		Slug: "nebbiolo", Name: "Nebbiolo", Say: "nebbi-Å-lo", Home: "blå drue fra Piemonte",
		Lead:  "Ser lett ut. Er det ikke.",
		Notes: "Kirsebær, rose, lær, anis",
		See:   "Blek granatrød. Etter noen år går kanten mot murstein og oransje.",
		Smell: "Kirsebær, rose, lær og anis. Let etter det klassiske paret: tjære og roser.",
		Taste: "Garvestoffene griper tak og tørker munnen, mye mer enn fargen skulle tilsi.",
		Body:  4, Acid: 4, Tannin: 5, Serve: "12 til 15 °C", Food: "Trøffelrisotto og kremete retter med ost",
		label: []string{"nebbiolo", "barbaresco"},
		Stories: []Story{
			{Title: "Tåkedruen", Source: "Konsortiet for Barolo og Langhe", Text: "Navnet kommer trolig av nebbia, tåke. Enten fordi druene ser dugget ut, eller fordi de høstes når høsttåken kommer. Ingen vet hvilken."},
			{Title: "Kjent barn, ukjente foreldre", Source: "Scientific Reports, 2020", Text: "DNA viser at druen Freisa, også fra Piemonte, er et barn av Nebbiolo. Hvem foreldrene til Nebbiolo er, vet ingen."}}},
	{ // look: en.wikipedia.org Cabernet Franc, the only source found; legend: thewinedoctor.com
		Slug: "cabernet-franc", Name: "Cabernet Franc", Say: "ka-ber-ne FRANG", Home: "blå drue fra Sørvest-Frankrike",
		Lead:  "Den lettere Cabernet, med røde bær og grønn paprika.",
		Notes: "Jordbær, bringebær, paprika",
		See:   "Klar og nokså lys rød, lysere enn Cabernet Sauvignon.",
		Smell: "Jordbær, bringebær, paprika og chili.",
		Taste: "Middels fylde og høy syre, med tydelige garvestoffer.",
		Body:  3, Acid: 5, Tannin: 4, Serve: "15 til 20 °C", Food: "Lam med rosmarin og tomatretter",
		Plate: troncy, label: []string{"cabernet franc"},
		Stories: []Story{
			{Title: "Forelderen til de store", Source: "VIVC, det tyske druearkivet", With: "merlot", Text: "Cabernet Franc er forelder til både Merlot og Cabernet Sauvignon, to av verdens mest kjente druer."},
			{Title: "Kardinalen og abbeden", Source: "The Wine Doctor", Text: "I Loire heter druen Breton. Sagnet sier at kardinal Richelieu sendte den til abbed Breton i 1631. Men forfatteren Rabelais skrev om Breton-vin nesten hundre år før."}}},
	{ // look: planeta.it frappato
		Slug: "frappato", Name: "Frappato", Say: "frap-PA-to", Home: "blå drue fra Sicilia",
		Lead:  "Lett og duftende rødvin som tåler å bli kald.",
		Notes: "Tørket jordbær, granateple, hvit pepper",
		See:   "Rubinrød med et fiolett skjær.",
		Smell: "Tørket jordbær, granateple, hvit pepper, tobakk og nellik.",
		Taste: "Lett og myk, med mye bær og lite garvestoffer.",
		Body:  2, Acid: 3, Tannin: 1, Serve: "12 til 15 °C", Food: "Kalkun og grillet paprika. På Sicilia også fisk",
		label: []string{"frappato"},
		Stories: []Story{
			{Title: "Barn av Sangiovese", Source: "VIVC og Decanter", Text: "Frappato er et barn av Sangiovese, druen i Chianti. Den andre forelderen er ukjent."},
			{Title: "Sicilias eneste DOCG", Source: "Decanter", Text: "Bare én vin på Sicilia har Italias øverste klasse, DOCG: Cerasuolo di Vittoria. Den er en blanding av Nero d'Avola og Frappato."}}},
	{ // look: aisitalia.it Valpolicella and Amarone rules (blends); legend: winenews.it
		Slug: "corvina", Name: "Corvina", Say: "kor-VI-na", Home: "blå drue fra Veneto",
		Lead:  "Lett som Valpolicella, mektig som Amarone. Forskjellen er tørking.",
		Notes: "Syrlige kirsebær, kanel, grønn mandel",
		See:   "Rød, og granatrød med alderen. Amarone er mye dypere.",
		Smell: "Syrlige kirsebær, kanel, sjokolade, hvit pepper og grønn mandel.",
		Taste: "Av ferske druer: lett og frisk. Av tørkede druer: kraftig, med mye alkohol og et hint av sødme.",
		Body:  3, Acid: 4, Tannin: 1, Serve: "12 til 15 °C", Food: "Pizza til Valpolicella, lammegryte til Amarone",
		label: []string{"corvina", "valpolicella", "amarone", "ripasso"},
		Stories: []Story{
			{Title: "Den glemte tønnen", Source: "WineNews", Text: "Det fortelles at Amarone ble til i 1936, da Adelino Lucchese glemte en tønne søt Recioto som gjæret seg tørr. God historie, men dokumenter viser at Amarone ble laget med vilje før det."}}},
	{ // look: mastersommeliers.org grape profiles, winefolly.com grenache-wine; origin: vivc.de 4461, wine-searcher.com grenache
		Slug: "grenache", Name: "Grenache", Say: "grø-NASJ", Home: "blå drue fra Spania, der den heter Garnacha",
		Lead:  "Moden og varm, og lysere enn styrken tilsier.",
		Notes: "Jordbær, plomme, lær",
		See:   "Middels rubinrød, og ofte litt gjennomsiktig.",
		Smell: "Kokte jordbær, grillet plomme, lær, tørkede urter og blodappelsin.",
		Taste: "Fyldig og varm, ofte over 15 prosent alkohol. Den modne frukten kan smake søtt selv om vinen er tørr.",
		Body:  4, Acid: 3, Tannin: 3, Serve: "15 til 20 °C", Food: "Stekt kjøtt og grønnsaker med krydder",
		Plate: felloni,
		label: []string{"grenache", "garnacha", "cannonau"},
		Stories: []Story{
			{Title: "Spansk eller sardisk?", Source: "Wine-Searcher og VIVC", Text: "På Sardinia heter druen Cannonau, og mange der mener den kom derfra til Spania. Druearkivet VIVC sier Spania. Striden er ikke avgjort ved middagsbordet."}}},
	{ // look: aisitalia.it Brunello di Montalcino rules, winefolly.com red-wine-color; names: vivc.de 10680; parents: VITIS 2007
		Slug: "sangiovese", Name: "Sangiovese", Say: "san-djo-VE-se", Home: "blå drue fra Toscana",
		Lead:  "Kirsebær, tomat og urter. Italia i et glass.",
		Notes: "Kirsebær, tomat, oregano",
		See:   "Rubinrød, mot granat med alderen. Kanten er mursteinsrød.",
		Smell: "Kirsebær, bakt tomat, oregano, balsamico og espresso.",
		Taste: "Knusktørr, med frisk syre og tydelige garvestoffer.",
		Body:  4, Acid: 4, Tannin: 4, Serve: "15 til 20 °C", Food: "Tomatretter og grillmat",
		Plate: troncy + " Der heter den Nieluccio, navnet fra Korsika.", label: []string{"sangiovese", "chianti", "brunello", "morellino"},
		Stories: []Story{
			{Title: "Én drue, mange navn", Source: "VIVC, det tyske druearkivet", Text: "Brunello, Morellino og Nielluccio på Korsika er alle Sangiovese. Navnet følger stedet."},
			{Title: "Et barn av sør", Source: "Vitis, 2007", Text: "En DNA-studie fant at den ene forelderen til Toscanas stolthet er en nesten ukjent drue fra Campania i sør. Andre forskere er ikke enige om hvem foreldrene er."}}},
	{ // look: aisitalia.it Primitivo di Manduria rules; history: zinfandel.org, ucdavis.edu
		Slug: "zinfandel", Name: "Zinfandel", Say: "SIN-fan-dell", Home: "blå drue fra Kroatia. Heter Primitivo i Italia",
		Lead:  "Syltetøy, krydder og mye sol.",
		Notes: "Bjørnebær, jordbær, kanel",
		See:   "Kraftig rød, mot granat med alderen.",
		Smell: "Bjørnebær, jordbær, ferskensyltetøy, kanel og søt tobakk.",
		Taste: "Fyldig og moden, ofte over 15 prosent alkohol, med lav syre.",
		Body:  4, Acid: 2, Tannin: 4, Serve: "15 til 20 °C", Food: "Grillmat og ribbe med krydder",
		label: []string{"zinfandel", "primitivo"},
		Stories: []Story{
			{Title: "Jakten på Zinfandel", Source: "UC Davis", Text: "I 1998 hentet forskeren Carole Meredith 150 prøver i Kroatia. Ingen passet. Kollegene lette videre, og til slutt fant de den: Zinfandel og Primitivo er den kroatiske druen Crljenak Kaštelanski."},
			{Title: "Stiklinger uten navn", Source: "Zinfandel Advocates & Producers", Text: "Californias egen drue kom fra keiserens samling i Wien. George Gibbs, som drev planteskole ved New York, fikk stiklingene i 1820-årene. De hadde ikke navn."}}},
	{ // look: winefolly.com tempranillo; share and white Tempranillo: riojawine.com
		Slug: "tempranillo", Name: "Tempranillo", Say: "tem-pra-NI-ljo", Home: "blå drue fra Spania",
		Lead:  "Selve kjernen i rød Rioja.",
		Notes: "Kirsebær, tørket fiken, sedertre",
		See:   "Rubinrød, og mer granatrød med alderen.",
		Smell: "Kirsebær, tørket fiken, sedertre, tobakk og dill.",
		Taste: "Fyldig, med tydelige garvestoffer og frisk syre.",
		Body:  4, Acid: 4, Tannin: 4, Serve: "15 til 20 °C", Food: "Biff, lam og ovnsbakt pasta",
		Plate: troncy,
		label: []string{"tempranillo"},
		Stories: []Story{
			{Title: "Én hvit gren", Source: "Rioja Wine", Text: "I 1988 ble det funnet et skudd med grønne druer på en blå Tempranillo-stokk i Rioja. Nå lages det hvitvin av den: Tempranillo blanco."},
			{Title: "Nesten hele Rioja", Source: "Rioja Wine", Text: "Av alle de blå druene som dyrkes i Rioja, er 88 prosent av arealet Tempranillo."}}},
	{ // look: aisitalia.it Sicilia DOC rules; name: en.wikipedia.org Nero d'Avola, the only source found
		Slug: "nero-davola", Name: "Nero d'Avola", Say: "NÆ-ro DA-vo-la", Home: "blå drue fra Sicilia",
		Lead:  "Sicilias store røde: mørke bær og lakris.",
		Notes: "Mørke kirsebær, plomme, lakris",
		See:   "Rubinrød, ofte dyp.",
		Smell: "Mørke kirsebær, plomme, lakris, tobakk og chili.",
		Taste: "Fyldig, med tydelige garvestoffer og middels syre.",
		Body:  4, Acid: 3, Tannin: 4, Serve: "15 til 20 °C", Food: "Oksegryte og oksehale",
		label: []string{"nero avola"},
		Stories: []Story{
			{Title: "Ikke fra Calabria", Source: "Wikipedia", Text: "Druen heter også Calabrese, men kommer trolig ikke fra Calabria. Navnet skal være en forvanskning av calavrisi, som er dialekt for «drue fra Avola»."},
			{Title: "Makkeren til Frappato", Source: "Decanter", With: "frappato", Text: "Nero d'Avola og Frappato blandes til Cerasuolo di Vittoria, den eneste vinen på Sicilia med Italias øverste klasse, DOCG."}}},
	{ // look, taste: riojawine.com graciano; smell: wine-searcher.com graciano. No source gives levels or serving temperature
		Slug: "graciano", Name: "Graciano", Say: "gra-si-A-no", Home: "blå drue fra Spania",
		Lead:  "Krydderet i Rioja. Litt er nok til å merke det.",
		Notes: "Morbær, fiol, sjokolade",
		See:   "Dyp rød med et fiolett skjær.",
		Smell: "Morbær, fiol, sjokolade og lakris.",
		Taste: "Friskere enn de andre Rioja-druene, og silkemyk.",
		Food:  "Linsegryte med chorizo",
		label: []string{"graciano"},
		Stories: []Story{
			{Title: "Gracias, no", Source: "Decanter", Text: "Druen er vanskelig å dyrke. Spøken sier at navnet kommer fra bøndene som ble spurt om å plante den, og svarte «Gracias, no». Den andre forklaringen er gracia, ynden den gir vinen."},
			{Title: "Samme drue på Sardinia", Source: "VIVC, det tyske druearkivet", Text: "Den sardiske druen Cagnulari regnes som den samme som Graciano, ifølge druearkivet VIVC."}}},
	{ // look: winefolly.com red-wine-color; mother: bcd.bzh becedia, vivc.de 7657; Chile: decanter.com carmenere-marks-30-years
		Slug: "merlot", Name: "Merlot", Say: "mær-LO", Home: "blå drue fra Bordeaux",
		Lead:  "Myk, rund og full av plomme.",
		Notes: "Kirsebær, sjokolade, plomme",
		See:   "Dyp rød, litt lysere enn Cabernet Sauvignon, med en kant som går mot murstein.",
		Smell: "Kirsebær, plomme, sjokolade, laurbær og vanilje.",
		Taste: "Fyldig, men mykere enn Cabernet Sauvignon.",
		Body:  4, Acid: 3, Tannin: 4, Serve: "15 til 20 °C", Food: "Stekt kjøtt, pizza og pasta med sopp",
		Plate: felloni, label: []string{"merlot"},
		Stories: []Story{
			{Title: "Moren i krattet", Source: "Bécédia og VIVC", Text: "I 1996 fant en bonde en gammel vinstokk gjemt i et kratt i Bretagne. Den viste seg å være moren til Merlot. Faren er Cabernet Franc."},
			{Title: "Chiles store forveksling", Source: "Decanter", Text: "24. november 1994 fikk en vinmaker i Chile vite at Merloten hans slett ikke var Merlot. Det var Carmenère, som nesten var borte fra Frankrike."}}},
	{ // look: decanter.com the-brilliance-of-piedmont-barbera-wines, en.wikipedia.org Barbera (pink rim)
		Slug: "barbera", Name: "Barbera", Say: "bar-BÆ-ra", Home: "blå drue fra Piemonte",
		Lead:  "Mørk i glasset og frisk i munnen, nesten uten garvestoffer.",
		Notes: "Syrlige kirsebær, lakris, bjørnebær",
		See:   "Dyp rubinrød med rosa kant.",
		Smell: "Syrlige kirsebær, bjørnebær, lakris, tørkede urter og svart pepper.",
		Taste: "Munnen løper i vann, men tannkjøttet tørker ikke.",
		Body:  4, Acid: 5, Tannin: 1, Serve: "15 til 20 °C", Food: "Tomatretter og pizza",
		Plate: "Malt av Domenico del Pino i Genova, gravert av Giuseppe Pera i Firenze i 1833. Humlen er med på originalen.",
		label: []string{"barbera"},
		Stories: []Story{
			{Title: "Lånte bort fargen", Source: "Decanter", With: "nebbiolo", Text: "Barbera ble gjerne blandet med Nebbiolo. Den ga farge til den bleke vinen og gjorde garvestoffene mildere."},
			{Title: "Humlen fra 1833", Source: "Pomona italiana av Giorgio Gallesio", Text: "Maleriet er fra et italiensk verk om frukt. Domenico del Pino malte det i Genova, og han lot en humle sitte på bladet."}}},
	{ // parents: vivc.de 9286; label of 1961: lanzerac.co.za; 1976: pinotage.co.za heritage; say: Random House, by way of en.wikipedia.org Pinotage. The cross is dated November 1924 or 1925
		Slug: "pinotage", Name: "Pinotage", Say: "PI-no-tasj", Home: "blå drue, laget i Sør-Afrika",
		Lead:  "Sør-Afrikas egen: mørk, kraftig og klar for grillen.",
		Notes: "Mørke kirsebær, bjørnebær, fiken",
		See:   "Dyp og mørk.",
		Smell: "Mørke kirsebær, bjørnebær, fiken, mynte og vilt.",
		Taste: "Tørr og fyldig, med godt grep av garvestoffer.",
		Body:  5, Acid: 4, Tannin: 4, Serve: "15 til 20 °C", Food: "Biffgryte og grillmat",
		label: []string{"pinotage"},
		Stories: []Story{with(crossing, "cinsaut"),
			{Title: "«Ingen framtid»", Source: "Pinotage Association", Text: "I 1976 besøkte en gruppe Masters of Wine Sør-Afrika og avfeide druen. Den hadde ingen framtid, mente de."},
			{Title: "Tre tiår til første etikett", Source: "Lanzerac", Text: "Pinotage ble laget på 1920-tallet, men navnet sto ikke på en flaske før i 1961. Den første het Lanzerac."}}},
	{ // look: winefolly.com red-wine-color; parents: vivc.de 1929
		Slug: "cabernet-sauvignon", Name: "Cabernet Sauvignon", Say: "ka-ber-NE so-vin-JÅNG", Home: "blå drue fra Bordeaux",
		Lead:  "Kraftig og alvorlig, med solbær og sedertre.",
		Notes: "Solbær, mørke kirsebær, sedertre",
		See:   "Nesten ugjennomsiktig. Mørk rubinrød med rødlilla kant som ung.",
		Smell: "Solbær, mørke kirsebær, sedertre, krydder og blyant.",
		Taste: "Fyldig og konsentrert, med mye garvestoffer.",
		Body:  5, Acid: 4, Tannin: 4, Serve: "15 til 20 °C", Food: "Grillet kjøtt og peppersaus",
		Plate: felloni, label: []string{"cabernet sauvignon"},
		Stories: []Story{
			{Title: "Den uventede forelderen", Source: "UC Davis og VIVC", With: "sauvignon-blanc", Text: "DNA viste i 1990-årene at Cabernet Sauvignon er et barn av Cabernet Franc og Sauvignon Blanc. «Ingen hadde noen anelse om at Sauvignon Blanc var i slekt», sa forskeren Carole Meredith."},
			{Title: "Paris, 1976", Source: "Wine Folly", Text: "I en smaking i Paris i 1976 vant viner fra California over de franske. Etter det kunne ingen si at stor vin bare kom fra Frankrike."}}},
	{ // look: thegrapegrind.com carignan ("inky"); parent: vivc.de 2098
		Slug: "carignan", Name: "Carignan", Say: "ka-ri-NJANG", Home: "blå drue. Heter Mazuelo i Rioja",
		Lead:  "Mørk arbeidshest som har fått ny respekt.",
		Notes: "Tranebær, bringebær, tobakk",
		See:   "Svært mørk rød.",
		Smell: "Tørket tranebær, bringebær, tobakk, krydder og spekemat.",
		Taste: "Middels fylde og frisk syre.",
		Body:  3, Acid: 4, Tannin: 3, Serve: "15 til 20 °C", Food: "Kalkun, and og retter med kanel eller røyk",
		Plate: troncy,
		label: []string{"carignan", "mazuelo"},
		Stories: []Story{
			{Title: "Frankrikes største", Source: "The Grape Grind", Text: "I flere tiår var Carignan den mest plantede druen i Frankrike, til Merlot gikk forbi mot slutten av 1900-tallet."},
			{Title: "Fransk eller spansk?", Source: "VIVC og The Grape Grind", Text: "Druearkivet VIVC fører Carignan som fransk, andre mener den er spansk. DNA har funnet den ene forelderen, Castellana Blanca. Den andre er ukjent."}}},
	{ // look, Bandol: tablascreek.com mourvedre; names: vivc.de 7915, en.wikipedia.org Mourvèdre
		Slug: "mourvedre", Name: "Mourvèdre", Say: "mor-VÆDR", Home: "blå drue fra Spania, der den heter Monastrell",
		Lead:  "Kraftig og kjøttfull, med garvestoffer som biter.",
		Notes: "Bjørnebær, svart pepper, kakao",
		See:   "Svært mørk rød.",
		Smell: "Bjørnebær, svart pepper, kakao, tobakk og stekt kjøtt.",
		Taste: "Fyldig, med mye garvestoffer.",
		Body:  5, Acid: 3, Tannin: 5, Serve: "15 til 20 °C", Food: "Røkt og grillet kjøtt",
		Plate: troncy,
		label: []string{"mourvedre", "monastrell"},
		Stories: []Story{
			{Title: "Hundekveleren", Source: "Wine-Searcher og VIVC", Text: "Et gammelt fransk navn på druen er Étrangle-Chien, «hundekveler». Det skal komme av de strenge garvestoffene."},
			{Title: "Reddet av sand", Source: "Tablas Creek", Text: "I flere tiår fantes Mourvèdre i Frankrike nesten bare i Bandol ved Middelhavet. Der er jorden sandete, og vinlusen som ødela andre vingårder, slapp ikke til."}}},
	{ // look: winefolly.com red-wine-color; parents: vivc.de 2889 and 7657; frost: decanter.com
		Slug: "malbec", Name: "Malbec", Say: "mal-BEK", Home: "blå drue fra Sørvest-Frankrike, nå Argentinas stolthet",
		Lead:  "Mørk som blekk, med plomme og kakao.",
		Notes: "Plomme, bjørnebær, kakao",
		See:   "Ugjennomsiktig lillasvart med rødlilla kant.",
		Smell: "Plomme, bjørnebær, vanilje, søt tobakk og kakao.",
		Taste: "Fyldig og rund, med mild syre og en avslutning av sjokolade.",
		Body:  5, Acid: 2, Tannin: 3, Serve: "15 til 20 °C", Food: "Burger, blåmuggost og magert rødt kjøtt",
		Plate: troncy + " Der heter den Côt.", label: []string{"malbec"},
		Stories: []Story{
			{Title: "Frosten i 1956", Source: "Decanter", Text: "Én vinter tok tre av fire Malbec-vingårder i Frankrike. I Argentina var druen allerede trygt plantet, og der ble den en stjerne."},
			{Title: "Halvsøster av Merlot", Source: "VIVC, det tyske druearkivet", With: "merlot", Text: "Malbec og Merlot har samme mor, den nesten glemte druen Magdeleine Noire des Charentes."}}},
	{ // parents: vivc.de 12593; look: winesofportugal.com touriga-franca; share: ivdp.pt castas, 2023; say: en.wiktionary.org touriga
		Slug: "touriga-franca", Name: "Touriga Franca", Say: "to-RI-ga FRANG-ka", Home: "blå drue fra Portugal, mest plantet av alle i Douro",
		Lead:  "Ryggraden i Douro, både i portvin og rødvin.",
		Notes: "Bjørnebær, granateple, rose",
		See:   "Dyp og mettet rød.",
		Smell: "Bjørnebær, granateple, roser, ville blomster, grafitt og rosépepper.",
		Taste: "Tett, men elegant, med faste og fløyelsmyke garvestoffer.",
		Body:  3, Acid: 4, Tannin: 4, Serve: "15 til 20 °C", Food: "Rødt kjøtt og vilt",
		label: []string{"touriga franca", "touriga francesa"},
		Stories: []Story{
			{Title: "En fjerdedel av Douro", Source: "Portvininstituttet IVDP og Wine Folly", Text: "I 2023 sto Touriga Franca på en fjerdedel av vinmarkene i Douro, mer enn noen annen drue. Det meste blandes med andre druer, i portvin og i rødvin."},
			{Title: "Fransk bare av navn", Source: "The Drinks Business", Text: "Druen kommer ikke fra Frankrike. Den kalles også Touriga Francesa, og portvinsmakeren David Guimaraens mener at det er det eneste riktige navnet."},
			{Title: "Laget for tørke", Source: "The Drinks Business og VIVC", Text: "Foreldrene er Touriga Nacional og Marufo. Marufo kan trives der det nesten ikke regner."}}},
	{ // look: winefolly.com syrah, mastersommeliers.org grape profiles; parents: vivc.de 11748; legend: en.wikipedia.org Syrah
		Slug: "syrah", Name: "Syrah", Say: "si-RA", Home: "blå drue fra Rhône",
		Lead:  "Blant de mørkeste vinene som finnes, med pepper til slutt.",
		Notes: "Blåbær, plomme, melkesjokolade",
		See:   "Dyp rubinrød mot lilla.",
		Smell: "Blåbær, mørk plomme, melkesjokolade, tobakk og grønn pepper.",
		Taste: "Fyldig og mørk, med en pepret avslutning.",
		Body:  5, Acid: 3, Tannin: 4, Serve: "15 til 20 °C", Food: "Lam, svin med krydder og tandoori",
		Plate: troncy,
		label: []string{"syrah", "shiraz"},
		Stories: []Story{
			{Title: "Eremitten og Persia", Source: "Wikipedia og VIVC", Text: "Sagnet sier at eremitten Gaspard de Stérimberg tok med seg druen fra Shiraz i Persia. DNA sier noe annet: foreldrene er Dureza og Mondeuse blanche, to lite kjente franske druer."}}},
}

func with(s Story, slug string) Story {
	s.With = slug
	return s
}
