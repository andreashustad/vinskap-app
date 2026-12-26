package guide

import (
	"slices"
	"strings"

	"vinskap/label"
	"vinskap/match"
)

// The facts are in docs/area-facts.txt with their sources, checked by independent agents on 2026-12-23 and 2026-12-24. The
// texts are our own. Do not add facts from memory. What the check called unsure is not here: who made Barolo dry, the lead sheet from
// Vittoria, the French judges in Vienna in 1873.
//
// The pictures in web/static/areas come from commons.wikimedia.org, made smaller. The one of Mendoza is also cropped. The credit
// must stay on the page.

// Area is a wine area in the lexicon. Texts are in Norwegian and written for this app.
type Area struct {
	Slug    string // in the address, and the name of the picture
	Name    string
	Home    string // where it is
	Lead    string // the area in one sentence
	Land    string // land, weather and grapes
	Grapes  []string
	Terms   []Term // the words on its labels
	Stories []Story
	Alt     string // what the picture shows
	Credit  string
	regions []string // the Region of the entries that belong here
	label   []string // words on a label that say so, in the words of package match
}

// Term is a word on a label and what it promises.
type Term struct{ Name, Text string }

// TermGroup is one part of the page about the words on the label.
type TermGroup struct {
	Name, Lead string
	Terms      []Term
}

const cc = ", fra Wikimedia Commons. Lisens "

var areas = []Area{
	{
		Slug: "piemonte", Name: "Piemonte", Home: "Nord-Italia. Vinåsene ligger mellom elva Po og Appenninene",
		Lead: "Åser av gammel havbunn. Herfra kommer Barolo, Nizza og Roero Arneis.",
		Land: "Jorda i Langhe er mest kalk, etterlatt av et hav som trakk seg tilbake for rundt sju millioner år siden. " +
			"Åsene rundt Asti er lave, og i den hvite jorda der er det lett å finne fossile skjell. Roero ligger nord for Alba, på den andre siden av elva Tanaro. " +
			"Der holder tynne lag av sand og mergel nesten ikke på vannet.",
		Grapes: []string{"nebbiolo", "barbera", "arneis"},
		Terms: []Term{
			{"Barolo", "Bare Nebbiolo, og bare fra åssider. Lagret i minst 38 måneder, 18 av dem på fat. Riserva har ligget i minst 62."},
			{"Langhe Nebbiolo", "Minst 85 % Nebbiolo. Kan komme fra samme vinmark som en Barolo: de beste druene går dit, og resten hit."},
			{"Nizza", "Bare Barbera, lagret i minst 18 måneder. Et eget navn fra 2014-årgangen. Før det var Nizza en del av Barbera d'Asti."},
			{"Barbera d'Asti", "Minst 90 % Barbera, lagret i minst 4 måneder. Superiore har ligget i minst 14."},
			{"Roero Arneis", "Hvitvin med minst 95 % Arneis."},
			{"Vigna", "Navnet etter er én bestemt vinmark."},
		},
		Stories: []Story{
			{Title: "Hvit vin for fuglene", Source: "Consorzio Tutela Roero", Text: "På 1900-tallet ble Arneis plantet ved siden av Nebbiolo for å lokke fuglene bort fra de røde druene. Derfor ble den kalt «hvit Nebbiolo»."},
			{Title: "Vinen som dro til Rio", Source: "Luca Lavarino i Mediterranea, 2021", Text: "I 1819 sendte utenriksministeren i kongeriket Sardinia fat med Barbera og Nebbiolo til sjøs, for å se om vin fra Asti tålte en lang reise. Året etter seilte noen av dem fra Lisboa til Rio de Janeiro og kom hjem i utmerket stand."},
			{Title: "Katedraler under gata", Source: "Foreningen for verdensarvområdet Langhe-Roero og Monferrato", Text: "Under byen Canelli går det kilometer med tunneler med murt hvelv. De kalles de underjordiske katedralene. Der er det laget musserende vin siden siste halvdel av 1800-tallet."},
			{Title: "Hval i vinmarka", Source: "Associazione Produttori del Nizza", Text: "For flere millioner år siden lå det et varmt hav over åsene ved Nizza, med både hval og hai. Fossilene ligger fortsatt i jorda."},
		},
		Alt: "Utsikt fra La Morra over åsene i Barolo", Credit: "Foto: Christoph Strässler" + cc + "CC BY-SA 2.0.",
		regions: []string{"Piemonte"}, label: []string{"piemonte", "piedmont", "langhe", "barolo", "asti", "nizza", "roero"},
	},
	{
		Slug: "rioja", Name: "Rioja", Home: "Nord-Spania, på begge sider av elva Ebro",
		Lead: "Hundre kilometer langs elva, der været fra Atlanterhavet møter været fra Middelhavet.",
		Land: "Rioja har tre deler. Rioja Alavesa ligger i le av fjellet Sierra de Cantabria, med kalk og leire på små terrasser. " +
			"Rioja Alta har vær fra Atlanterhavet, som Rioja Alavesa. Rioja Oriental er tørrere og varmere, og het før Rioja Baja.",
		Grapes: []string{"tempranillo", "grenache", "graciano", "carignan"},
		Terms: []Term{
			{"Crianza", "Rødvin lagret i minst 2 år, 1 av dem på eikefat."},
			{"Reserva", "Rødvin lagret i minst 3 år: 1 på eikefat og 6 måneder på flaske."},
			{"Gran Reserva", "Rødvin lagret i minst 5 år: 2 på eikefat og 2 på flaske."},
			{"Ingen av dem", "Vinen har ingen lagringsklasse. Da får etiketten nevne verken fat eller treverk."},
			{"Viñedo singular", "Druene kommer fra ett navngitt sted, mindre enn en kommune."},
		},
		Stories: []Story{
			{Title: "Munken i margen", Source: "UNESCO", Text: "I klostrene i San Millán, i regionen La Rioja, skrev en munk de første kjente ordene på spansk. De står i margen på en latinsk bok."},
			{Title: "Den første i klassen", Source: "Reglene for DOCa Rioja", Text: "3. april 1991 ble Rioja det første området i Spania med klassen DOCa."},
			{Title: "Mannen fra Reims", Source: "Reglene for DOCa Rioja", Text: "I 1890 hentet et fransk firma i byen Haro en kjellermester fra Reims, i Champagne. Oppdraget var å lage musserende vin i Rioja."},
		},
		Alt: "Veien mot landsbyen Laguardia, med fjellene bak", Credit: "Foto: Art Anderson" + cc + "CC BY-SA 3.0.",
		regions: []string{"Rioja"}, label: []string{"rioja"},
	},
	{
		Slug: "rhone", Name: "Rhône", Home: "Frankrike, langs elva fra Vienne til Avignon",
		Lead: "Én elv og to landskap: bratte terrasser i nord, lavendel og oliven i sør.",
		Land: "I nord er somrene varme og vintrene kalde, og vinrankene klorer seg fast på smale terrasser. Der er Syrah den røde druen. " +
			"I sør er det middelhavsland med lavendel, trøffeleik og oliven. Der leder Grenache og Mourvèdre. Den kalde, tørre vinden mistral beskytter rankene mot sopp.",
		Grapes: []string{"grenache", "syrah", "mourvedre"},
		Terms: []Term{
			{"Côtes du Rhône", "Druer fra 172 kommuner. De viktigste røde er Grenache, Mourvèdre og Syrah."},
			{"Côtes du Rhône Villages", "Strengere: lavere avling, og Grenache må være med i rødvinen."},
			{"Châteauneuf-du-Pape", "Tretten druer er tillatt, i den blandingen produsenten vil. De må plukkes for hånd, for høstemaskiner er forbudt."},
		},
		Stories: []Story{
			{Title: "Flygende tallerkener forbudt", Source: "Le Méridional, 29. oktober 1954, og The Local, 2016", Text: "I oktober 1954 forbød borgermesteren i Châteauneuf-du-Pape flygende tallerkener å fly over, lande i eller ta av fra kommunen. Det var en spøk for å reklamere for vinen. I 2016 nektet den daværende borgermesteren å oppheve forbudet."},
			{Title: "Pavens andre hus", Source: "Reglene for Châteauneuf-du-Pape", Text: "Pave Johannes 22. bygde slottet her på 1300-tallet, som sin andre bolig. Navnet betyr Pavens nye slott."},
			{Title: "Steiner som varmer om natta", Source: "Reglene for Châteauneuf-du-Pape", Text: "De runde steinene i vinmarkene samler varme hele dagen. Om natta gir de den tilbake."},
			{Title: "CDR på fatene", Source: "Reglene for Côtes du Rhône", Text: "I 1737 kom det et kongelig påbud om å brenne bokstavene CDR og årgangen inn i fatene fra rundt ti landsbyer. Ingen skulle få selge dårlig vin som god."},
		},
		Alt: "Vinranker som vokser i store, runde steiner", Credit: "Foto: Megan Mallen" + cc + "CC BY 2.0.",
		regions: []string{"Rhône"}, label: []string{"rhone", "chateauneuf"},
	},
	{
		Slug: "muscadet", Name: "Muscadet", Home: "Loire i Frankrike, sør og øst for Nantes",
		Lead:   "Tørr hvitvin fra vinmarker like ved Atlanterhavet.",
		Land:   "Jorda er for det meste brun, sandete og full av stein. Her handler det om én drue, Melon de Bourgogne.",
		Grapes: []string{"melon"},
		Terms: []Term{
			{"Sèvre et Maine", "Bare Melon. Vinen ligger på bunnfallet av gjær til minst 1. mars året etter høsten."},
			{"Sur lie", "Vinen har hatt bare én vinter på tank eller fat, og ligger på bunnfallet helt til den tappes. Den blir rundere, og kan prikke litt på tunga."},
			{"Clisson, Gorges, Le Pallet", "Egne steder med eget navn, sju i alt. Vinen derfra ligger lenger, til våren eller høsten i det andre året."},
		},
		Stories: []Story{
			{Title: "Fatet til familiefesten", Source: "Reglene for Muscadet", Text: "Vinbøndene lot ett fat av den beste vinen ligge på bunnfallet til familiefestene om våren. Det ble til metoden sur lie."},
			{Title: "En leiekontrakt fra 1635", Source: "Reglene for Muscadet Sèvre et Maine", Text: "Navnet Muscadet dukker først opp i en leiekontrakt fra 1635. Den er tatt vare på i Gorges."},
		},
		Alt: "Vinmark ved Clisson", Credit: "Foto: Ville de Clisson, A Ch." + cc + "CC BY-SA 4.0.",
		regions: []string{"Loire"}, label: []string{"muscadet"},
	},
	{
		Slug: "bourgogne", Name: "Bourgogne", Home: "Frankrike, rundt 25 mil fra nord til sør",
		Lead:   "Kjølig vær, to store druer og vinmarker delt i små biter med nøyaktige grenser.",
		Land:   "Gjennomsnittet for hele året er bare 11 grader. Pinot Noir og Chardonnay er de store druene, men Gamay og Aligoté vokser her også.",
		Grapes: []string{"pinot-noir", "chardonnay", "gamay"},
		Terms: []Term{
			{"De fire trinnene", "Bourgogne nederst, så navnet på en landsby, så premier cru, og grand cru øverst."},
			{"Crémant de Bourgogne", "Musserende vin som gjærer for andre gang i flasken. Den ligger på bunnfallet i minst 9 måneder, og selges tidligst et år etter tapping."},
			{"Blanc de blancs", "Hvit vin av bare grønne druer."},
			{"Blanc de noirs", "Hvit vin av mørke druer."},
		},
		Stories: []Story{
			{Title: "1247 biter av jord", Source: "UNESCO", Text: "Vinmarkene er delt i biter som kalles climats. 1247 av dem, hver med sin nøyaktige grense, står på verdensarvlista."},
			{Title: "Lånt fra Champagne", Source: "Reglene for Crémant de Bourgogne", Text: "Tidlig på 1800-tallet tok Bourgogne i bruk metoden fra Champagne. I landsbyen Rully begynte de i 1820."},
		},
		Alt: "Vinmarker i Côte d'Or", Credit: "Foto: Megan Mallen" + cc + "CC BY 2.0.",
		regions: []string{"Bourgogne"}, label: []string{"bourgogne", "burgundy"},
	},
	{
		Slug: "saint-chinian", Name: "Saint-Chinian", Home: "Languedoc i Frankrike, mellom Montagne Noire og sletta ved Béziers",
		Lead: "To slags stein gir to slags vin.",
		Land: "Her er det middelhavsvær, i le for nordavinden. To tredeler av området er skifer, resten er leire og kalk. " +
			"Rødvin fra skifer er mørk, med lite syre og ofte noe røykaktig. Rødvin fra kalk er livligere, med små røde bær når den er ung.",
		Grapes: []string{"carignan", "cinsaut", "grenache", "mourvedre", "syrah"},
		Terms: []Term{
			{"Saint-Chinian", "Rød, rosé eller hvit. Et eget navn siden 1982."},
			{"Berlou og Roquebrun", "To landsbyer med eget navn på etiketten. Bare rødvin, lagret i minst tolv måneder."},
		},
		Stories: []Story{
			{Title: "Appelsiner ute", Source: "Reglene for Saint-Chinian", Text: "Ved Berlou vokser mimosaen vilt, og i Roquebrun vokser appelsintrærne ute i det fri."},
			{Title: "Oppkalt etter et kloster", Source: "Reglene for Saint-Chinian", Text: "I 826 ble klosteret Saint-Anian grunnlagt her. Med tida ble navnet til Saint-Chinian."},
			{Title: "Professoren som ville opp igjen", Source: "Reglene for Saint-Chinian", Text: "Jules Milhau var født her og ble professor i økonomi. Fra 1946 ledet han vinbøndene tilbake opp i de steinete bakkene."},
		},
		Alt: "Vinmarker under kalkrygger ved Saint-Chinian", Credit: "Foto: Rjsuthren" + cc + "CC BY-SA 3.0.",
		label: []string{"chinian"}, // one village in Languedoc, and not all of it
	},
	{
		Slug: "sicilia", Name: "Sicilia", Home: "Italia. Vittoria ligger sørøst på øya, mellom Iblei-fjellene og havet",
		Lead:   "Varmt og tørt, og likevel hjemmet til en lett rødvin.",
		Land:   "Rundt Vittoria regner det lite om sommeren. Halvparten av jorda er rød og ligger over kalksandstein. Her vokser Frappato og Nero d'Avola, og den hvite Inzolia.",
		Grapes: []string{"frappato", "nero-davola"},
		Terms: []Term{
			{"Terre Siciliane", "Druene kan komme fra hele øya. Står det en drue på etiketten, er det minst 85 % av den."},
			{"Vittoria Frappato", "Minst 85 % Frappato."},
			{"Cerasuolo di Vittoria", "En rød blanding: 50 til 70 % Nero d'Avola og 30 til 50 % Frappato."},
		},
		Stories: []Story{
			{Title: "En hektar til deg, en til vinen", Source: "Reglene for Vittoria", Text: "Grevinne Vittoria Colonna Henriquez grunnla byen Vittoria. De 75 første som flyttet dit, fikk hver sin hektar jord. Kravet var at de plantet vinranker på én hektar til."},
			{Title: "Abbedens dom", Source: "Reglene for Vittoria", Text: "I reisenotater fra 1808 kalte abbed Paolo Balsamo vinen fra Vittoria den beste bordvinen på hele Sicilia."},
		},
		Alt: "Gammelt kart over Sicilia", Credit: "Ukjent kunstner, fra Wikimedia Commons. Falt i det fri.",
		regions: []string{"Sicilia"}, label: []string{"sicilia", "sicily", "siciliane", "vittoria"},
	},
	{
		Slug: "pfalz", Name: "Pfalz", Home: "Tyskland, mellom Haardt-åsene og Rhinen, sør til Alsace",
		Lead:   "Så mildt at fikenene modnes ute.",
		Land:   "Mye av vinen vokser i løss, men her er det også kalk, mergel og sandstein. Riesling leder i Mittelhaardt. Sør for Neustadt er Pinot-druene også sterke.",
		Grapes: []string{"riesling", "pinot-noir", "pinot-gris"},
		Terms: []Term{
			{"Trocken", "Tørr. Høyst 4 gram sukker per liter, eller opptil 9 når syren er høy nok."},
			{"Kabinett", "Det er ikke lov å tilsette sukker i druesaften."},
			{"Spätlese", "Bare fullmodne druer, høstet sent."},
			{"Søt eller ikke?", "Kabinett og Spätlese forteller hvor modne druene var, ikke hvor søt vinen er."},
		},
		Stories: []Story{
			{Title: "Vinbøndene må sørge", Source: "Museum-digital Rheinland-Pfalz og bpb", Text: "I 1832 gikk innbyggerne i Dürkheim til slottet i Hambach bak et svart flagg. På flagget sto det at vinbøndene må sørge. Det var en protest mot den høye tollen på vin. Mellom 20 000 og 30 000 mennesker møtte opp ved slottet."},
			{Title: "Rytteren som kom for sent", Source: "Wines of Germany", Text: "Sagnet er fra Rheingau, lenger nord. I 1775 kom rytteren med høstetillatelsen flere uker for sent fram til Schloss Johannisberg. Druene hadde begynt å råtne, men vinen ble overraskende god."},
		},
		Alt: "Vinmarker og en landsby, med slottet i Hambach oppe i åsen", Credit: "Foto: BlueBreezeWiki" + cc + "CC BY-SA 3.0.",
		label: []string{"pfalz"},
	},
	{
		Slug: "sorost-australia", Name: "Sørøst-Australia", Home: "New South Wales, Victoria, Tasmania og hovedstadsområdet, og deler av Queensland og South Australia",
		Lead:   "Ett navn på etiketten som dekker tre hele delstater og deler av to til.",
		Land:   "Navnet dekker et svært stort område. Mest vin i Australia kommer fra de varme områdene ved elvene Murray og Darling.",
		Grapes: []string{"syrah", "cabernet-sauvignon", "chardonnay", "merlot"},
		Terms: []Term{
			{"South Eastern Australia", "Druene kan komme fra hele dette området. Navnet ble registrert i 1996."},
			{"Navnet på en drue", "Minst 85 % av vinen er laget av den."},
		},
		Stories: []Story{
			{Title: "Neste års vin", Source: "Wine Australia", Text: "Druer som plukkes i Australia mellom 1. september og 31. desember, regnes som neste års årgang."},
			{Title: "Ordet du ikke får skrive", Source: "Wine Australia", Text: "I Australia får en etikett ikke engang si «Champagne-metoden», med mindre vinen er champagne."},
		},
		Alt: "Vinranker ved Coonawarra", Credit: "Foto: ScottDavis" + cc + "CC BY-SA 4.0.",
		label: []string{"south eastern australia"},
	},
	{
		Slug: "bordeaux", Name: "Bordeaux", Home: "Frankrike, rundt elvene Garonne og Dordogne og munningen Gironde",
		Lead: "Cabernet Sauvignon i varm grus, Merlot i leire og kalk.",
		Land: "Havet og elvene jevner ut temperaturen, men været er uforutsigbart, og derfor blir årgangene svært ulike. Terrassene av grus er varme og slipper vannet gjennom, og passer godt for Cabernet Sauvignon. " +
			"Skråningene er ofte av leire og kalk, og der trives Merlot. Rødvinen er for det meste Merlot, men i Médoc er det som regel Cabernet Sauvignon som leder. I Sauternes gir fuktige netter og tørre dager edelråte, og søt vin.",
		Grapes: []string{"merlot", "cabernet-sauvignon", "cabernet-franc", "sauvignon-blanc", "semillon"},
		Terms: []Term{
			{"Mis en bouteille au château", "Vinen er tappet på den eiendommen der den ble laget."},
			{"Grand Cru Classé en 1855", "Eiendommen står på listen fra 1855. Rødvinene har fem trinn, og de søte hvite fra Sauternes og Barsac har tre."},
			{"Bordeaux Supérieur", "Rødvinen er lagret minst til 15. juni året etter høsten."},
			{"Saint-Émilion Grand Cru", "Mest Merlot. Lagret minst til 1. februar det andre året etter høsten."},
			{"Grand Cru Classé fra Saint-Émilion", "En annen liste enn den fra 1855. Den første kom i 1955, og den skal lages på nytt hvert tiende år."},
			{"Sauternes", "Søt hvitvin, mest av Sémillon, med minst 45 gram sukker per liter. Druene plukkes for hånd i flere omganger."},
		},
		Stories: []Story{
			{Title: "Listen som er endret to ganger", Source: "Conseil des Grands Crus Classés en 1855 og Château Mouton Rothschild", Text: "Vinmeglerne i Bordeaux laget listen til verdensutstillingen i Paris i 1855. I september samme år kom Cantemerle med. I 1973 rykket Mouton Rothschild opp, med et vedtak signert av landbruksministeren, Jacques Chirac. Flere endringer er det ikke."},
			{Title: "Kobber mot druetyver", Source: "Forskningsinstituttet INRAE", Text: "I 1882 var rankene langs veiene i Médoc sprøytet med kobber, for å holde druetyver unna. Millardet la merke til at det også hjalp mot sopp. Det ble til bordeauxvæske."},
			{Title: "Vinmarker under vann", Source: "Reglene for Bordeaux", Text: "Vinlus drepte rankene på 1800-tallet. Noen vinbønder satte de laveste vinmarkene under vann i noen uker om høsten, for å drukne larvene."},
			{Title: "Muggen skal være der", Source: "Reglene for Sauternes", Text: "Nesten alle vinbønder kjemper mot gråskimmel. I Sauternes er det forbudt å sprøyte mot den, for den lager edelråten som gjør vinen søt."},
		},
		Alt: "Tårnet og sedertreet ved Château La Tour de By i Médoc", Credit: "Foto: Slywire" + cc + "CC BY-SA 4.0.",
		regions: []string{"Bordeaux"}, label: []string{"bordeaux", "medoc", "emilion", "pomerol", "sauternes", "pauillac", "margaux"},
	},
	{
		Slug: "champagne", Name: "Champagne", Home: "Nordøst i Frankrike. Byene Reims og Épernay ligger her",
		Lead: "Kjølig vær, kritt i bakken og bobler som blir til i flasken.",
		Land: "Gjennomsnittet for hele året er 11 grader, og noen ganger ødelegger frosten avlingen. Krittet i bakken er et vannlager, med 300 til 400 liter i hver kubikkmeter. " +
			"Pinot Noir leder i Montagne de Reims og Côte des Bar, og Chardonnay i Côte des Blancs. Den tredje store druen, Meunier, skyter sent om våren og klarer seg derfor bedre når det fryser.",
		Grapes: []string{"pinot-noir", "chardonnay", "meunier"},
		Terms: []Term{
			{"Uten årgang", "Selges tidligst 15 måneder etter tapping. Vinen har ligget minst 12 måneder med gjæren."},
			{"Millésimé, med årgang", "Selges tidligst 36 måneder etter tapping."},
			{"Blanc de blancs", "Bare grønne druer. Blanc de noirs er bare av mørke druer."},
			{"Grand cru", "Druene kommer fra 17 bestemte landsbyer, blant dem Aÿ, Avize og Bouzy."},
			{"Brut", "Under 12 gram sukker per liter. Brut nature har under 3, og ikke noe tilsatt til slutt."},
			{"RM, NM og CM", "Små bokstaver på etiketten. RM er en vinbonde som lager champagnen selv, NM er et champagnehus og CM et samvirke."},
		},
		Stories: []Story{
			{Title: "Munken og boblene", Source: "Union des Maisons de Champagne", Text: "At Dom Pérignon fant opp champagnen, går tilbake til et brev fra 1821. Ingen eldre papirer sier det. Det var vin uten bobler Dom Pérignon gjorde forretning på."},
			{Title: "En av tre sprakk", Source: "Union des Maisons de Champagne, etter tall fra Moët & Chandon", Text: "I 1833 sprakk 35 % av flaskene i Épernay. Året etter var det en av fire."},
			{Title: "Skole i krittet", Source: "Union des Maisons de Champagne", Text: "Under første verdenskrig var det skoler, sovesaler og kapeller i krittkjellerne til champagnehusene."},
			{Title: "Hull i kjøkkenbordet", Source: "Union des Maisons de Champagne", Text: "Det fortelles at enkefru Clicquot og den ansatte Antoine Muller fikk laget skrå hull i et kjøkkenbord, så flaskene kunne stå på hodet. Det ble til stativene der bunnfallet samler seg ved korken."},
		},
		Alt: "Vinmarker ved landsbyen Hautvillers", Credit: "Foto: Fab5669" + cc + "CC BY-SA 4.0.",
		label: []string{"champagne"},
	},
	{
		Slug: "loire", Name: "Loire", Home: "Frankrike, langs elva. Fra øst: Sancerre, Vouvray, Chinon og Savennières",
		Lead: "Sauvignon Blanc i øst, Chenin Blanc og Cabernet Franc lenger ned langs elva.",
		Land: "I Sancerre er noen av bakkene over 50 % bratte. Jorda er av tre slag: hvit mergel full av små østersskjell formet som komma, kalkstein, og leire med flint. " +
			"I Vouvray er kjellere og hus gravd rett inn i den gule, myke kalksteinen. Chinon er varmere og tørrere enn resten av Touraine, med fiken og palmer. Savennières står på skifer. Muscadet, nær havet, har sin egen side.",
		Grapes: []string{"sauvignon-blanc", "chenin-blanc", "cabernet-franc", "pinot-noir"},
		Terms: []Term{
			{"Sancerre", "Hvitvinen er bare Sauvignon Blanc. Rødvin og rosé er bare Pinot Noir."},
			{"Pouilly-Fumé", "Sauvignon Blanc fra naboen til Sancerre. Heter også Blanc Fumé, etter det grå belegget på modne druer."},
			{"Vouvray", "Chenin Blanc, med eller uten bobler. Sec har høyst 8 gram sukker per liter."},
			{"Chinon", "Ni av ti flasker er rødvin, av Cabernet Franc med litt Cabernet Sauvignon. Hvitvinen er Chenin Blanc."},
			{"Savennières", "Bare Chenin Blanc. Når vinen ikke er tørr, må det stå på etiketten."},
			{"Demi-sec og moelleux", "Halvtørr og halvsøt. Demi-sec har opptil 12 gram sukker per liter, eller 18 når syren er høy nok. Moelleux har opptil 45."},
		},
		Stories: []Story{
			{Title: "Da Sancerre var rød", Source: "Vins du Centre-Loire", Text: "Sancerre var mest kjent for Pinot Noir til vinlusa ødela vinmarkene på slutten av 1800-tallet. Etterpå plantet de Sauvignon Blanc i stedet."},
			{Title: "Bretoneren fra Chinon", Source: "Reglene for Chinon", Text: "I Chinon heter Cabernet Franc «breton». Forfatteren Rabelais skrev om den gode breton-vinen som slett ikke vokser i Bretagne."},
			{Title: "Eselet til Sankt Martin", Source: "Reglene for Vouvray", Text: "Sagnet sier at eselet til Sankt Martin spiste av rankene ved Vouvray. Slik lærte vinbøndene at det er bra å beskjære dem hardt."},
			{Title: "Vinteren 1709", Source: "Vins de Loire", Text: "Vinteren 1709 ble det 20 kuldegrader. Vintønnene sprakk, og havet frøs til langs kysten."},
		},
		Alt: "Byen Sancerre på åsen, sett fra vinmarkene ved Chavignol", Credit: "Foto: Cjp24" + cc + "CC BY-SA 4.0.",
		label: []string{"loire", "sancerre", "pouilly fume", "vouvray", "chinon", "savennieres", "bourgueil", "saumur"},
	},
	{
		Slug: "alsace", Name: "Alsace", Home: "Øst i Frankrike, ved foten av Vogesene. 12 mil lang, og ofte under en kilometer bred",
		Lead: "Fjellene tar regnet, og vinmarkene får sola.",
		Land: "På toppen av Vogesene kommer det rundt 2000 millimeter regn i året. I vinmarkene i le bak fjellene kommer det bare 500 til 650, og Colmar har rundt 1800 timer med sol. " +
			"Vintrene er kalde, somrene er varme og tørre, og nettene er kjølige når druene modnes. Jorda skifter hele tida, fra granitt til kalk. Lengst sør ligger Rangen, en vinmark på vulkansk berg med 90 % stigning.",
		Grapes: []string{"riesling", "gewurztraminer", "pinot-gris", "pinot-noir"},
		Terms: []Term{
			{"Navnet på en drue", "Vinen er bare av de druene som hører til navnet. Pinot Blanc kan også ha Auxerrois i seg."},
			{"Alsace Grand Cru", "51 bestemte vinmarker, hver med sitt navn på etiketten."},
			{"Vendanges Tardives", "Svært modne druer, plukket for hånd. Det er ikke lov å tilsette sukker."},
			{"Sélection de Grains Nobles", "Druene må ha enda mer sukker i seg enn til Vendanges Tardives."},
			{"Crémant d'Alsace", "Musserende vin av druer plukket for hånd. Ligger minst 9 måneder på bunnfallet."},
			{"Edelzwicker", "En hvit blanding. «Zwicker» er et gammelt ord for blanding i Alsace."},
		},
		Stories: []Story{
			{Title: "Tappes i Alsace, punktum", Source: "Reglene for Alsace", Text: "4000 vinbønder demonstrerte i Colmar. Etterpå kom loven av 1972: vin fra Alsace skal tappes i Alsace."},
			{Title: "Vinen som mistet navnet sitt", Source: "Vins d'Alsace", Text: "Pinot Gris fra Alsace ble lenge solgt som Tokay. Sagnet sier at baron Schwendi tok med seg ranken fra Tokaj i Ungarn rundt 1565, men flere eksperter tror at det var en annen drue. Fra 1. april 2007 er navnet bare Pinot Gris."},
			{Title: "Et eget ord for prikking", Source: "Reglene for Alsace", Text: "Når vinen prikker litt på tunga, sier folk i Alsace at den er «spretsig»."},
			{Title: "Styrke til naboen", Source: "Reglene for Alsace", Text: "Vin fra Alsace ble før fraktet til Mainz i Tyskland. Der ble den blandet i vin fra Rhinen for å gi den mer kraft og duft."},
		},
		Alt: "Landsbyen Riquewihr mellom vinmarkene", Credit: "Foto: Yzen2023" + cc + "CC BY 4.0.",
		label: []string{"alsace"},
	},
	{
		Slug: "beaujolais", Name: "Beaujolais", Home: "Frankrike, mellom Mâcon og Lyon, i åsene over elva Saône",
		Lead: "Gamay fra granitt i nord og kalk i sør.",
		Land: "I nord er det gammelt berg, som granitt og skifer, og vinene blir gjerne kraftigere og mørkere. I sør er det yngre kalkstein, og vinene blir lettere og mer fruktige. " +
			"Åsene i vest tørker lufta som kommer inn fra havet. De når opp i 1000 meter, men vinrankene stopper på 550.",
		Grapes: []string{"gamay", "chardonnay"},
		Terms: []Term{
			{"Beaujolais Nouveau", "Årets vin. Selges fra den tredje torsdagen i november, og finnes bare som rød og rosé."},
			{"Beaujolais", "Rødvinen er Gamay, og selges fra 15. januar etter høsten. Hvitvinen er bare Chardonnay."},
			{"Beaujolais-Villages", "Bare fra den sure jorda i nord."},
			{"De ti cruene", "Saint-Amour, Juliénas, Chénas, Moulin-à-Vent, Fleurie, Chiroubles, Morgon, Régnié, Brouilly og Côte de Brouilly."},
		},
		Stories: []Story{
			{Title: "Den svært dårlige druen", Source: "The World of Fine Wine", Text: "I 1395 ga hertug Filip den dristige av Burgund ordre om å rive opp Gamay. Hertugen kalte den svært dårlig og svært troløs. Beaujolais lå utenfor hertugdømmet, så der ble druen stående."},
			{Title: "Lyons tredje elv", Source: "Reglene for Beaujolais", Text: "Gjennom Lyon renner Saône og Rhône. Beaujolais kalles av og til den tredje elva i byen."},
			{Title: "Ferdig på veien", Source: "Reglene for Beaujolais", Text: "På 1800-tallet ble vinen sendt så ung til kafeene i Paris og Lyon at den ofte gjæret ferdig underveis. Salg av årets vin ble lov med et notat fra skattevesenet 13. november 1951."},
			{Title: "Landsbyen som ikke finnes", Source: "Reglene for Brouilly", Text: "Ingen landsby heter Brouilly. Det er navnet på en ås."},
		},
		Alt: "Vinmarker og en gård ved Lantignié", Credit: "Foto: Patafisik" + cc + "CC BY-SA 4.0.",
		label: []string{"beaujolais", "morgon", "fleurie", "brouilly", "chiroubles", "julienas", "chenas", "regnie"},
	},
	{
		Slug: "toscana", Name: "Toscana", Home: "Italia. Chianti Classico ligger i provinsene Firenze og Siena, og Montalcino fire mil sør for byen Siena",
		Lead: "Sangiovese i åsene, og Cabernet og Merlot ute ved kysten.",
		Land: "Åsene i Chianti Classico er mest leirholdig mergel, med kalkstein og fin sand. Vintrene er kalde, og somrene er tørre og ofte over 35 grader. " +
			"Montalcino ligger mellom tre elver, og fjellet Monte Amiata hjelper til å holde uvær og hagl unna. I Bolgheri er det havet og elvene som demper sommervarmen.",
		Grapes: []string{"sangiovese", "cabernet-sauvignon", "merlot", "cabernet-franc"},
		Terms: []Term{
			{"Chianti Classico", "Minst 80 % Sangiovese. Alle flaskene har den svarte hanen. Riserva er lagret i minst 24 måneder, 3 av dem på flaske."},
			{"Gran Selezione", "Chianti Classico lagret i minst 30 måneder. Bare druer fra vinmarker som produsenten selv driver."},
			{"Brunello di Montalcino", "Bare Sangiovese, og minst 2 år på eik. Selges tidligst 1. januar det femte året etter høsten."},
			{"Rosso di Montalcino", "Samme drue og samme kommune som Brunello, men selges alt fra 1. september året etter høsten."},
			{"Vino Nobile di Montepulciano", "Minst 70 % Sangiovese, som heter Prugnolo Gentile her. Lagret i minst 2 år, Riserva i minst 3."},
			{"Bolgheri", "Rødvinen kan være bare Cabernet Sauvignon, bare Merlot eller bare Cabernet Franc. Superiore er lagret i minst 2 år, minst ett av dem på eik."},
		},
		Stories: []Story{
			{Title: "Hanen som var sulten", Source: "Consorzio Vino Chianti Classico og Visit Tuscany", Text: "Sagnet sier at Firenze og Siena lot to ryttere avgjøre hvor grensa skulle gå. De skulle ri når hanen gol. Hanen i Firenze var sulten og gol lenge før sola sto opp, så rytteren fra Siena rakk bare 12 kilometer før de møttes. Det er bare et sagn, men en svart hane var virkelig merket til forbundet i Chianti."},
			{Title: "Redd for havet", Source: "Reglene for Bolgheri Sassicaia", Text: "De første rankene til Sassicaia ble plantet høyt oppe i 1944, fordi folk mente at havlufta skadet vinen. Den ideen ble snart forlatt. Navnet kommer av alle steinene i jorda."},
			{Title: "Vinen i Monte Cristo", Source: "Alexandre Dumas: Greven av Monte Cristo", Text: "I romanen hører en flaske Montepulciano med til et måltid av ferskt kje og tørket frukt."},
			{Title: "Grenser fra 1716", Source: "Reglene for Chianti Classico", Text: "I 1716 kunngjorde storhertug Cosimo III grensene for Chianti. Vinbøndene sier at det var det første vinområdet i verden med grenser satt ved lov. I Portugal sier de det samme om Douro."},
		},
		Alt: "Vinmarker i Chianti Classico om høsten, nær Radda", Credit: "Foto: Repuli" + cc + "CC BY-SA 4.0.",
		regions: []string{"Toscana"}, label: []string{"toscana", "tuscany", "chianti", "brunello", "montalcino", "vino nobile", "bolgheri"},
	},
	{
		Slug: "veneto", Name: "Veneto", Home: "Nordøst i Italia. Valpolicella ligger i åsene fra Gardasjøen og nesten til Vicenza",
		Lead: "Tørkede druer i Amarone, vulkansk jord under Soave og bobler i Prosecco.",
		Land: "Dalene i Valpolicella brer seg ut mot sletta som en hånd. Fjellene i nord og Gardasjøen gjør været mildt. Jorda i Soave er mest vulkansk, av basalt som har smuldret opp. " +
			"Området for vanlig Prosecco er for det meste flatt, men i åsene ved Conegliano og Valdobbiadene står rankene på smale terrasser med gress.",
		Grapes: []string{"corvina", "garganega", "glera"},
		Terms: []Term{
			{"Valpolicella", "Rødvin med 45 til 95 % Corvina eller Corvinone. Superiore har minst 12 % alkohol."},
			{"Ripasso", "Valpolicella som har gjæret en gang til, på skallene som er igjen etter Amarone eller Recioto."},
			{"Amarone", "Druene tørkes før de gjærer. Minst 14 % alkohol. Lagret i minst 2 år, Riserva i minst 4."},
			{"Recioto della Valpolicella", "Den søte vinen av tørkede druer."},
			{"Soave", "Hvitvin med minst 70 % av druen Garganega. Superiore har minst 12 % alkohol."},
			{"Prosecco", "Minst 85 % av druen Glera. Finnes fra helt tørr til halvsøt."},
			{"Rive", "Prosecco fra én kommune eller grend i åsene ved Conegliano og Valdobbiadene. Druene er plukket for hånd."},
		},
		Stories: []Story{
			{Title: "Bestilling til kongens bord", Source: "Cassiodorus: Variae, bok 12", Text: "På 530-tallet var Cassiodorus prefekt hos kongen i Italia. Et brev fra Cassiodorus ber om vin av tørkede druer fra Verona til kongens bord, og forteller at druene hang under pergolaer til desember."},
			{Title: "Øret på klasen", Source: "Reglene for Recioto della Valpolicella", Text: "Navnet Recioto kommer av «recia», som betyr øre på dialekten. Bare den øverste delen av klasen, den som fikk mest sol, ble tørket."},
			{Title: "Fatet som ikke ble glemt", Source: "WineNews, om et forskningsprosjekt", Text: "Det fortelles at Amarone ble til ved et uhell i 1936, i et glemt fat. Men en liste over vinene i en kjeller, fra juni samme år, har alt med Amarone fra 1933, 1934 og 1935."},
			{Title: "Landsbyen som heter Prosecco", Source: "Reglene for Prosecco og konsortiet", Text: "Papirer fra 1600-tallet forteller om en vin med navnet Prosecco. Den kom fra Karst-høydene ved Trieste, der landsbyen Prosecco ligger."},
		},
		Alt: "De bratte Prosecco-åsene, sett fra Santo Stefano ved Valdobbiadene", Credit: "Foto: Civvì" + cc + "CC BY-SA 4.0.",
		regions: []string{"Veneto"}, label: []string{"veneto", "valpolicella", "amarone", "ripasso", "soave", "prosecco", "valdobbiadene"},
	},
	{
		Slug: "mosel", Name: "Mosel", Home: "Tyskland, langs Mosel og sideelvene Saar og Ruwer, fra Perl til Koblenz",
		Lead: "Riesling i skifer, langs en elv som hjelper til å holde frosten unna.",
		Land: "Berget er for det meste fra tida devon, og mye av det er skifer. Den mørke skiferen tar vare på varmen gjennom kjølige høstnetter. Vinmarkene ligger på 50 grader nord, men druene har lang tid på seg, fra april til oktober. " +
			"Rundt 62 % av vinmarkene er Riesling. I Øvre Mosel er jorda rik på kalk, og der vokser Elbling, som regnes som en av de eldste druene i Tyskland.",
		Grapes: []string{"riesling", "pinot-noir"},
		Terms: []Term{
			{"Kabinett", "Lett vin av modne druer, med lite alkohol."},
			{"Spätlese", "Bare fullmodne druer, høstet sent."},
			{"Auslese", "Fullmodne druer, eller druer med edelråte."},
			{"Trockenbeeren\u00adauslese", "Bær som har skrumpet inn av edelråte, plukket for hånd."},
			{"Eiswein", "Druene var frosne både da de ble plukket og da de ble presset."},
			{"Grosses Gewächs, GG", "Tørr vin fra de beste vinmarkene til medlemmene i foreningen VDP."},
		},
		Stories: []Story{
			{Title: "Vinskipet på graven", Source: "Museum-digital Rheinland-Pfalz", Text: "En rik vinhandler på 200-tallet fikk et skip av stein på toppen av graven sin i Neumagen. Om bord ligger fire store fat."},
			{Title: "Dyrere enn Montrachet", Source: "Landbruksetaten i Rheinland-Pfalz, DLR", Text: "I 1901 tok en vinkjeller i Berlin 5 mark for en hvit Montrachet fra Bourgogne. En Auslese fra Zeltingen ved Mosel kostet 20."},
			{Title: "Opprøret mot vinskatten", Source: "Landbruksetaten i Rheinland-Pfalz, DLR", Text: "25. februar 1926 gjorde flere tusen vinbønder opprør i Bernkastel-Kues. Fire uker senere kom det en plan for å fjerne skatten på vin."},
			{Title: "Da blå druer var forbudt", Source: "Landbruksetaten i Rheinland-Pfalz, DLR", Text: "Fra 1933 til 1986 var det ikke lov å dyrke druer til rødvin ved Mosel. Nå er Spätburgunder, altså Pinot Noir, den største blå druen her."},
		},
		Alt: "Elva svinger rundt vinmarkene ved Bremm", Credit: "Foto: Kiefer. fra Frankfurt" + cc + "CC BY 2.0.",
		label: []string{"mosel"},
	},
	{
		Slug: "wachau", Name: "Wachau", Home: "Østerrike, der Donau går mellom Melk og Krems",
		Lead: "Vinmarker i terrasser over Donau, og vin oppkalt etter gress, falker og en grønn firfisle.",
		Land: "Elva har skåret seg gjennom gneis. På de steinete terrassene trives Riesling, og der det ligger løss, blir Grüner Veltliner kraftig. " +
			"Her møter vær fra Atlanterhavet vær fra slettene i øst, og før høsten gjør kjølige vinder fra Waldviertel at dag og natt er svært ulike.",
		Grapes: []string{"gruner-veltliner", "riesling"},
		Terms: []Term{
			{"Steinfeder", "Den letteste, med høyst 11,5 % alkohol. Oppkalt etter et fjærlett gress på terrassene."},
			{"Federspiel", "11,5 til 12,5 % alkohol."},
			{"Smaragd", "Minst 12,5 % alkohol, fra druer som har modnet i de beste vinmarkene."},
			{"Alle tre", "Tørr hvitvin fra medlemmene i Vinea Wachau, uten tilsatt sukker og uten tydelig smak av fat."},
			{"Wachau DAC", "Alle druene er plukket for hånd."},
			{"Ried", "Navnet etter er én bestemt vinmark. I Wachau DAC er det bare Grüner Veltliner eller Riesling."},
		},
		Stories: []Story{
			{Title: "Firfisla i muren", Source: "Vinea Wachau", Text: "Smaragd er navnet på en grønn firfisle som bor mellom steinene i murene rundt vinmarkene."},
			{Title: "Kom hjem, falk", Source: "Vinea Wachau", Text: "Et Federspiel var lokkemiddelet som falkejegere brukte for å få falken til å komme tilbake."},
			{Title: "Kongen i fangenskap", Source: "Austria-Forum", Text: "Den engelske kongen Richard Løvehjerte satt fanget i Dürnstein i 1192 og 1193, på vei hjem fra korstog. At sangeren Blondel fant kongen ved å synge, er bare et sagn."},
			{Title: "Keiseren åpnet stua", Source: "Landsarkivet i Niederösterreich", Text: "I 1784 lot keiser Josef II alle selge og skjenke egen vin, når som helst og til hvilken pris som helst. Det regnes som begynnelsen på vinstuene som kalles Heuriger. Det gjaldt ikke bare i Wachau."},
		},
		Alt: "Terrassene i vinmarka Singerriedel ved Spitz", Credit: "Foto: Isiwal/Wikimedia Commons/CC BY-SA 4.0.",
		label: []string{"wachau"},
	},
	{
		Slug: "douro", Name: "Douro", Home: "Nord i Portugal, langs elva inn til grensa mot Spania",
		Lead: "Terrasser av skifer. Herfra kommer portvinen, og rødvin uten tilsatt sprit.",
		Land: "Jorda er skifer, full av stein. Fjellene Marão og Montemuro stenger for vinden fra Atlanterhavet. Ved Régua i vest regner det rundt 950 millimeter i året, og ved Foz Côa i øst under halvparten. " +
			"Et ordtak her sier at det er ni måneder vinter og tre måneder helvete. Touriga Franca er druen det er plantet mest av. Tinta Roriz er den samme som Tempranillo i Spania.",
		Grapes: []string{"touriga-franca", "tempranillo"},
		Terms: []Term{
			{"Portvin", "Gjæringen stoppes med druesprit. Vinen har som regel 19 til 22 % alkohol."},
			{"Vintage", "Portvin fra ett år, tappet etter to til tre år. Den modnes videre på flaska."},
			{"LBV", "Portvin fra ett år, som har ligget fire til seks år på fat før den tappes."},
			{"Tawny 10 år", "En blanding med preg av ti år gammel portvin. Det er ikke alderen på hver dråpe."},
			{"Colheita", "Portvin fra ett år, lagret i minst 7 år på fat."},
			{"Crusted", "En blanding som får bunnfall i flaska. Den ligger minst 3 år på flaske før den selges."},
		},
		Stories: []Story{
			{Title: "Kartet og elva", Source: "Dictionary of National Biography", Text: "Joseph James Forrester fra Hull ga ut et kart over Douro i 1848. I 1861 gikk båten til Forrester ned i strykene i den samme elva. Kroppen ble aldri funnet."},
			{Title: "331 steiner", Source: "Kommunen Peso da Régua", Text: "Den første grensa rundt vinområdet ble merket med 331 stolper av granitt. På dem står ordet «Feitoria» og årstallet 1758 eller 1761."},
			{Title: "Bær i portvinen", Source: "Instituto dos Vinhos do Douro e do Porto", Text: "Før reformene i 1756 var det vanlig å farge portvinen med hyllebær."},
			{Title: "Båtene som måtte gi seg", Source: "Instituto dos Vinhos do Douro e do Porto", Text: "I flere hundre år ble fatene fraktet ned elva til Vila Nova de Gaia i båter som heter rabelo. Så kom togene, demningene og tankbilene."},
		},
		Alt: "Terrasser i Douro-dalen", Credit: "Foto: François Philipp fra Darmstadt" + cc + "CC BY 2.0.",
		label: []string{"douro", "porto", "port"},
	},
	{
		Slug: "rias-baixas", Name: "Rías Baixas", Home: "Galicia, nordvest i Spania, ved havet og de nederste delene av elver som Ulla, Umia og Miño",
		Lead: "Mye regn, granitt og nesten bare Albariño.",
		Land: "Her kommer det rundt 1300 millimeter regn i året, men mye mindre om sommeren. Jorda er for det meste granitt: sandete, sur og fattig. " +
			"Rankene vokser tradisjonelt på høye pergolaer, så bladene kommer bort fra bakken og får mindre sopp. Mer enn 96 % av druene er Albariño.",
		Grapes: []string{"albarino"},
		Terms: []Term{
			{"Rías Baixas Albariño", "Bare Albariño."},
			{"Val do Salnés, O Rosal, Condado do Tea", "Tre av de fem delene av området. Står navnet på etiketten, kommer alle druene derfra, og vinen er laget der."},
			{"Barrica", "Hvitvinen har ligget på fat, og etiketten sier hvor lenge."},
			{"Espumoso", "Musserende vin som har gjæret for andre gang i flasken."},
		},
		Stories: []Story{
			{Title: "Albariño som var noe annet", Source: "Decanter, 2009", Text: "En fransk ekspert fattet mistanke til rankene som vokste som Albariño i Australia. I 2009 viste DNA-prøver at de fleste av dem var en helt annen drue, Savagnin Blanc."},
			{Title: "Konkurransen blant venner", Source: "Turisme i Galicia", Text: "I 1953 møttes noen venner i Cambados og startet en konkurranse mellom vinbønder. Det ble til festivalen for Albariño, som byen fortsatt holder."},
			{Title: "Munkene er frikjent", Source: "Consejo Regulador Rías Baixas", Text: "Lenge ble det sagt at munker tok med seg Albariño fra Frankrike eller Tyskland. Forskere har vist at det ikke stemmer."},
		},
		Alt: "Ranker på stolper av granitt i Rías Baixas", Credit: "Foto: jacilluch" + cc + "CC BY-SA 2.0.",
		label: []string{"rias baixas"}, // Galicia has other areas too, such as Valdeorras
	},
	{
		Slug: "napa", Name: "Napa Valley", Home: "California. En dal som er fem mil lang og høyst åtte kilometer bred",
		Lead: "En smal dal med fjell på begge sider, og Cabernet Sauvignon på over halvparten av jorda.",
		Land: "Vaca-fjellene i øst holder den verste varmen ute, og Mayacamas i vest skiller dalen fra den kjøligere kysten. Lengst sør ligger Carneros, som får sjøluft fra bukta. Der trives Pinot Noir og Chardonnay. " +
			"Nede i dalen er jorda dypere og mer fruktbar. Oppe i skråningene er den tynn og full av stein, og druene blir små.",
		Grapes: []string{"cabernet-sauvignon", "chardonnay", "pinot-noir", "sauvignon-blanc"},
		Terms: []Term{
			{"Napa Valley", "Minst 85 % av druene er dyrket i dalen."},
			{"Rutherford, Stags Leap District", "To av de mindre områdene inne i dalen. Da må det også stå Napa Valley på etiketten."},
			{"Navnet på en drue", "Minst 75 % av vinen er av den druen."},
			{"Årgang", "Minst 95 % av vinen er fra det året."},
			{"Estate bottled", "Vingården har dyrket alle druene på egen eller leid jord i området, og har laget og tappet vinen selv."},
			{"Reserve og Old Vine", "Ordene har ingen regel i USA. Hver produsent bestemmer hva de betyr."},
		},
		Stories: []Story{
			{Title: "Missouri var først", Source: "Forskriftene for amerikanske vinområder", Text: "Napa var ikke det første godkjente vinområdet i USA. Det var Augusta i Missouri, i juni 1980. Napa kom i januar året etter."},
			{Title: "Vant uten å vite det", Source: "Smithsonian Magazine", Text: "I 1976 slo to viner fra Napa de franske i en blindsmaking i Paris. Mike Grgich og Warren Winiarski, som hadde laget dem, visste ikke at vinene var med."},
			{Title: "Poesi på flaske", Source: "Robert Louis Stevenson: The Silverado Squatters", Text: "På skiltet inn til dalen står det at vinen er poesi på flaske. Ordene er fra forfatteren av Skatten på Sjørøverøya. De handlet om de beste vinmarkene, som ennå ikke var funnet."},
			{Title: "Skål for fred", Source: "Schramsberg Vineyards", Text: "Da president Nixon var i Beijing i 1972, ble det skålt for fred med statsminister Zhou Enlai. I glassene var det musserende vin fra Napa, sier produsenten Schramsberg."},
		},
		Alt: "Vinmarker og fjell i Napa Valley om høsten", Credit: "Foto: John Morgan" + cc + "CC BY 2.0.",
		label: []string{"napa"},
	},
	{
		Slug: "mendoza", Name: "Mendoza", Home: "Argentina, vest i landet, ved foten av Andesfjellene",
		Lead: "Vinmarker i ørkenen, vannet med smeltet snø.",
		Land: "Bare 4 % av provinsen er grønn. Resten er tørt land med under 200 millimeter regn i året. Elvene kommer fra fjellet og får vann når snøen smelter om våren og sommeren. " +
			"Uco-dalen ligger fra 900 til 1250 meter over havet, og der er det rundt 15 grader forskjell på dag og natt. Den varme vinden Zonda kan komme opp i 110 kilometer i timen. Malbec er druen det er mest av, på 28 % av vinmarkene.",
		Grapes: []string{"malbec", "cabernet-sauvignon", "cabernet-franc"},
		Terms: []Term{
			{"Reserva", "Rødvin lagret i minst 12 måneder. Hvitvin og rosé i minst 6."},
			{"Gran Reserva", "Rødvin lagret i minst 18 måneder. Hvitvin og rosé i minst 12."},
			{"Roble", "Betyr eik, men kan bety at vinen bare har ligget med biter av eik. Ordet barrica krever ekte fat."},
			{"Viñedo Único", "Druene kommer fra én vinmark."},
			{"Navnet på en drue", "Minst 85 % av vinen er av den druen."},
		},
		Stories: []Story{
			{Title: "Druen som nesten forsvant", Source: "Instituto Nacional de Vitivinicultura", Text: "Mellom 1962 og 1995 ble 83 % av all Malbec i Argentina rykket opp. Nå er Malbec den største druen i Mendoza."},
			{Title: "Raketter mot hagl", Source: "Provinsen Mendoza", Text: "I 1984 inngikk Mendoza en avtale med Sovjetunionen om hjelp mot haglet. Det ble radarer og russiske raketter."},
			{Title: "Vin i grøfta", Source: "Mundo Agrario", Text: "På 1930-tallet hadde Argentina for mye vin. Et statlig vinstyre rykket opp vinranker, helte ut vin og forbød folk å plante nytt."},
			{Title: "Hvorfor 17. april?", Source: "Instituto Nacional de Vitivinicultura", Text: "Malbec har sin egen dag, 17. april. Den dagen i 1853 kom forslaget om en landbruksskole i Mendoza."},
		},
		Alt: "Andesfjellene bak vinmarkene ved Agrelo i Luján de Cuyo", Credit: "Foto: Juan Pelizzatti" + cc + "CC BY 3.0. Beskåret.",
		label: []string{"mendoza", "uco"},
	},
	{
		Slug: "marlborough", Name: "Marlborough", Home: "New Zealand, øverst på Sørøya, med hav i nord og øst",
		Lead: "Lange dager med sol, kjølige netter og Sauvignon Blanc overalt.",
		Land: "I et vanlig år skinner sola i 2513 timer, og om sommeren er det rundt 11 grader forskjell på dag og natt. Det holder på syren i druene. " +
			"I Wairau-dalen er det grus som slipper vannet gjennom. Dalene i sør har eldre jord med mer leire, og der trives Pinot Noir i bakkene. Awatere er kjøligere, tørrere og har mer vind. 83 % av vinmarkene er Sauvignon Blanc.",
		Grapes: []string{"sauvignon-blanc", "pinot-noir", "pinot-gris", "chardonnay"},
		Terms: []Term{
			{"Drue, år og sted", "Det som står på etiketten, gjelder minst 85 % av vinen, sier vinbøndenes forening."},
			{"Wairau, Southern Valleys, Awatere", "De tre delene av området."},
			{"Appellation Marlborough Wine", "Et merke fra vinbøndene selv: bare druer herfra, tappet i New Zealand og godkjent av et smakspanel."},
		},
		Stories: []Story{
			{Title: "Ikke noe for vin", Source: "Wine Marlborough", Text: "I juli 1972 skrev en ansatt i fylket at det neppe kom til å bli vinmarker i Marlborough med det første. Det var altfor mange druer fra før. Nå vokser 89 % av all Sauvignon Blanc i New Zealand her."},
			{Title: "Falker på jobb", Source: "New Zealand Herald, 2008", Text: "Fra 2005 prøvde de ut ville falker som vakter i vinmarkene, for å holde fugler unna druene. Reirene var gamle flytebøyer fra blåskjelldyrking, hengt opp i trærne."},
			{Title: "Fem millioner liter på gulvet", Source: "Rural News Group", Text: "Jordskjelvet i 2016 skadet rundt tusen vintanker. Litt over fem millioner liter vin gikk tapt."},
			{Title: "Hundre år for tidlig", Source: "Wine Marlborough", Text: "I 1873 plantet David Herd Brown Muscat i Marlborough. Rankene ble tatt vare på til 1931. Dagens vinmarker begynte hundre år etter Herd, i 1973."},
		},
		Alt: "Høst i Awatere-dalen, med snø på fjellene", Credit: "Foto: Phillip Capper fra Wellington" + cc + "CC BY 2.0.",
		label: []string{"marlborough"},
	},
	{
		Slug: "stellenbosch", Name: "Stellenbosch", Home: "Sør-Afrika, sør for vinområdet Paarl",
		Lead: "Granitt ved foten av fjellene, og en vind som heter Doktoren.",
		Land: "Her er det fjell, godt med regn og dyp jord som slipper vannet gjennom. Ved foten av fjellene ligger det rød og gulbrun jord på granitt, som holder godt på vannet. Sandsteinen er skrinnere. " +
			"Om våren og sommeren blåser en sterk vind fra sørøst. Den kjøler rankene og holder sykdommer unna, og kalles Cape Doctor. Cabernet Sauvignon er druen det er mest av, og Sauvignon Blanc leder blant de hvite.",
		Grapes: []string{"cabernet-sauvignon", "sauvignon-blanc", "merlot", "syrah", "chenin-blanc", "pinotage"},
		Terms: []Term{
			{"Wine of Origin Stellenbosch", "Alle druene kommer herfra."},
			{"Drue og årgang", "Det som står på etiketten, gjelder minst 85 % av vinen."},
			{"Méthode Cap Classique", "Musserende vin som gjærer for andre gang i flasken. Fra 2023-årgangen ligger den minst 12 måneder på bunnfallet."},
			{"Steen", "Et annet navn på Chenin Blanc."},
			{"Cape Blend", "En blanding der Pinotage er med. Det finnes ingen lov om det, bare en skikk: 30 til 70 %."},
			{"Seglet på flaska", "Noen har kontrollert sted, drue og år, og smakt på vinen."},
		},
		Stories: []Story{
			{Title: "Ender på jobb", Source: "AFP, 2026", Text: "På vingården Vergenoegd Löw går flere hundre ender rundt i vinmarkene og spiser snegler og insekter. I 2026 var det nesten tusen av dem."},
			{Title: "Fire planter i en hage", Source: "Wines of South Africa", Text: "Pinotage ble laget midt på 1920-tallet, av Pinot Noir og Cinsaut. Sagnet sier at professor Perold glemte de fire små plantene i hagen ved flytting til en ny jobb, og at noen reddet dem."},
			{Title: "Ideen fra Bourgogne", Source: "Winemag", Text: "I 1969 var to vinbønder på tur i Bourgogne og så hvordan vinrutene der virket. To år senere åpnet vinruta i Stellenbosch."},
			{Title: "Kreps mot navn", Source: "Wines of South Africa", Text: "I 1935 lovet Sør-Afrika å slutte med franske stedsnavn på vinen. Til gjengjeld skulle Frankrike kjøpe sørafrikansk kreps. Slik forteller Wines of South Africa det."},
		},
		Alt: "Vinranker i rød jord, med fjellene ved Stellenbosch bak", Credit: "Foto: Matthias Bethke" + cc + "CC BY-SA 4.0.",
		label: []string{"stellenbosch"},
	},
}

// Terms are the words that mean the same in every area.
var terms = []TermGroup{
	{"Tørr eller søt i boblene", "Gram sukker per liter i musserende vin. Legg merke til at «extra dry» er søtere enn «brut».", []Term{
		{"Brut nature", "Under 3, og det er ikke tilsatt sukker til slutt"},
		{"Extra brut", "0 til 6"}, {"Brut", "Under 12"}, {"Extra dry", "12 til 17"},
		{"Sec, trocken", "17 til 32"}, {"Demi-sec", "32 til 50"}, {"Doux", "Over 50"}}},
	{"Samme ord, to betydninger", "", []Term{
		{"Trocken", "På vanlig tysk vin betyr det tørr, med høyst 9 gram sukker per liter. På musserende vin betyr det 17 til 32 gram."}}},
	{"Italia", "Fra strengest til friest.", []Term{
		{"DOCG", "Trinnet over DOC. Området må ha vært DOC i minst sju år først. Hver flaske har et nummerert segl."},
		{"DOC", "Alle druene kommer fra området på etiketten."},
		{"IGT", "Minst 85 % av druene kommer fra området."}}},
	{"Spania", "", []Term{
		{"DOCa", "Trinnet over DO. Området må ha vært DO i minst ti år først, og vinen selges på flaske fra godkjente kjellere i området."},
		{"DOQ", "Det samme på katalansk. Priorat bruker det."}}},
	{"Frankrike", "", []Term{
		{"AOC", "Et beskyttet navn på et sted, med regler for druer og metode."},
		{"AOP", "Det samme i hele EU. Bare vin får fortsatt bruke AOC på etiketten."}}},
}

// Areas lists the lexicon of areas, and Terms the words that are not tied to one of them.
func Areas() []Area      { return areas }
func Terms() []TermGroup { return terms }

// AreaBySlug returns an area, or nil.
func AreaBySlug(slug string) *Area {
	for i := range areas {
		if areas[i].Slug == slug {
			return &areas[i]
		}
	}
	return nil
}

// AreaOf returns the area of a wine, or nil: that of its type, otherwise the one that the label names. The producer does not count.
func AreaOf(w label.Reading, o label.Origin) *Area {
	if e := For(w, o); e != nil {
		if i := slices.IndexFunc(areas, func(a Area) bool { return slices.Contains(a.regions, e.Region) }); i >= 0 {
			return &areas[i]
		}
	}
	w.Producer = ""
	words := match.Words(w)
	for i, a := range areas {
		if slices.ContainsFunc(a.label, func(name string) bool {
			return !slices.ContainsFunc(strings.Fields(name), func(word string) bool { return !slices.Contains(words, word) })
		}) {
			return &areas[i]
		}
	}
	return nil
}
