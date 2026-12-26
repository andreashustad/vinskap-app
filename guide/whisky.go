package guide

// The types of spirits, added on 2026-12-25. One group of agents gathered the facts with a source for each, another checked them
// against the pages. Both reports are in docs/spirit-facts.txt, with the addresses. The texts are our own. A line that did not
// pass the check is left out: do not fill it in from memory. Most kinds have no line about how long an open bottle keeps, because
// no good source says it.
//
// Within one kind of drink the narrow type stands first. Words and brands are written as package match prepares them:
// "Maker's Mark" is "maker mark". A name that is also a common word is left out, or stands together with another word.

var spirits = joined(whiskies, brandies, aquavits, gins, vodkas, canes, liqueurs)

func joined(groups ...[]Spirit) (all []Spirit) {
	for _, g := range groups {
		all = append(all, g...)
	}
	return all
}

const (
	scotchServe = "Som du vil. I Storbritannia er det vanlig med litt vann"
	scotchKeeps = "Blir ikke dårlig, heller ikke etter åpning, når flasken står unna direkte sollys. Den modnes ikke videre på flasken"
)

var (
	whisky     = []string{"whisky"}
	singleMalt = Term{"Single malt", "Bare maltet bygg, fra ett destilleri."}
	youngest   = Term{"Alder", "Alderen på den yngste whiskyen i flasken."}
	cask       = Term{"Cask strength", "Tappet fra fatet uten vann, eller nesten uten."}
	finish     = Term{"Cask finish", "Den siste tiden lå whiskyen på et fat som har hatt en annen vin eller et annet brennevin."}
	straight   = Term{"Straight", "Minst to år på nye, forkullede eikefat."}
	bonded     = Term{"Bottled in bond", "Fra én produsent, ett destilleri og én sesong. Minst fire år gammel og tappet på 50 %."}
	single     = Term{"Single barrel", "Fra ett enkelt fat."}
	sourMash   = Term{"Sour mash", "Litt av forrige mesk er brukt om igjen."}
)

var whiskies = []Spirit{
	{
		Slug: "islay", Name: "whisky fra Islay", Group: "Whisky", kinds: whisky,
		Lead:  "Fra øya som er kjent for kraftig røyk.",
		Made:  "Bygget tørkes ofte over torvild, og det er den som gir røyken. Resten er som for annen skotsk single malt: kobberkjeler og minst tre år på eikefat.",
		Rules: "Whiskyen må være destillert på Islay. Ellers gjelder de vanlige skotske kravene.",
		Taste: "Torv, røyk, tang og jod", Serve: scotchServe, Keeps: scotchKeeps,
		Terms: []Term{{"Islay", "Destillert på øya."}, singleMalt, cask, finish},
		Stories: []Story{
			{Title: "Ti fat på slep", Source: "Museum of Islay Life", Text: "Destilleriet i Port Charlotte surret fatene sammen, ti om gangen. En båtmann tauet dem ut til skipene som lå i bukta. Destilleriet stengte i 1929."},
			{Title: "Landsbyen som måtte flytte", Source: "Museum of Islay Life", Text: "Godseieren ville ha et vakkert landskap rundt huset sitt og fjernet den gamle landsbyen Kilarrow. Bowmore ble bygd i stedet. Destilleriet der er fra 1779 og er det eldste på øya."}},
		words: []string{"islay"}, not: []string{"blended", "islay mist"},
		brands: []string{"ardbeg", "lagavulin", "laphroaig", "ardnahoe", "bowmore", "bruichladdich", "bunnahabhain", "caol ila", "kilchoman", "port ellen", "port charlotte", "octomore"}},
	{
		Slug: "speyside", Name: "whisky fra Speyside", Group: "Whisky", kinds: whisky,
		Lead:  "Området rundt elva Spey, der destilleriene ligger tettest i verden.",
		Made:  "Som regel lite torv og mye frukt, ofte modnet på sherryfat. Destillert i kobberkjeler og minst tre år på eik.",
		Rules: "Whiskyen må være destillert innenfor en grense som står i loven. Speyside ligger inne i Highlands, så produsenten kan velge hvilket av navnene som skal stå på etiketten.",
		Taste: "Eple, pære, honning, vanilje og krydder", Serve: scotchServe, Keeps: scotchKeeps,
		Terms: []Term{{"Speyside", "Destillert innenfor grensen i loven."}, {"Sherry cask", "Modnet på sherryfat. Det er vanlig her."}, singleMalt, youngest},
		Stories: []Story{
			{Title: "Kongen ville ha smuglersprit", Source: "National Trust for Scotland", Text: "Da kong George IV besøkte Skottland i 1822, ba kongen om whisky fra Glenlivet. Og det skulle være den ulovlige."},
			{Title: "Hertugen som gjorde den lovlig", Source: "Scotch Whisky Association", Text: "Noe av den beste ulovlige whiskyen ble laget på jordene til hertugen av Gordon. I Overhuset foreslo hertugen at det måtte lønne seg å brenne lovlig. Loven kom i 1823."}},
		words: []string{"speyside"}, not: []string{"blended"},
		brands: []string{"aberlour", "allt bhainne", "auchroisk", "aultmore", "ballindalloch", "balmenach", "balvenie", "benriach", "benrinnes", "benromach", "braeval", "caperdonich", "cardhu",
			"cragganmore", "craigellachie", "dailuaine", "dallas dhu", "dalmunach", "dufftown", "glenallachie", "glen allachie", "glenburgie", "glendullan", "glen elgin", "glenfarclas", "glenfiddich", "glen grant",
			"glen keith", "glenlivet", "glenlossie", "glen moray", "glenrothes", "glen spey", "glentauchers", "inchgower", "kininvie", "knockando", "linkwood", "longmorn", "macallan",
			"mannochmore", "miltonduff", "mortlach", "roseisle", "speyburn", "strathisla", "strathmill", "tamdhu", "tamnavulin", "tomintoul", "tormore"}},
	{
		Slug: "highlands", Name: "whisky fra Highlands og øyene", Group: "Whisky", kinds: whisky,
		Lead:  "Den største regionen: fastlandet i nord, og øyer som Skye, Orkney og Mull.",
		Made:  "Stilen varierer mye. Whisky fra kysten kan være salt, og mange andre er lette eller fruktige. Destillert i kobberkjeler og minst tre år på eik.",
		Rules: "Highlands er alt nord for en linje som står i loven. «Islands» er ingen egen region: øyene regnes med til Highlands. Av øyene er det bare Islay som er en egen region.",
		Taste: "Lyng, krydder, frukt, salt og torv", Serve: scotchServe, Keeps: scotchKeeps,
		Terms: []Term{{"Highland", "Destillert nord for linjen."}, {"Orkney", "Et stedsnavn betyr at alt er destillert der."}, singleMalt, cask},
		Stories: []Story{
			{Title: "Hundre år nesten uten avgift", Source: "National Trust for Scotland og Wikipedia", Text: "I rundt hundre år betalte destilleriet Ferintosh på Black Isle nesten ingen avgift. Da det tok slutt i 1784, klaget Robert Burns i et dikt. Noen år senere krevde dikteren selv inn avgifter for staten."},
			{Title: "Avgiftsmannen som forsvant", Source: "National Records of Scotland", Text: "Dugald Cameron jaktet så hardt på ulovlige brennerier at rundt hundre væpnede folk en gang sto klare i skogen ved Mugdock. I mai 1822, flere måneder etter at Cameron ble meldt savnet, ble liket funnet på en gård i Kippen."}},
		words: []string{"highland", "highlands", "orkney"}, not: []string{"blended", "highland queen", "islay", "speyside"},
		brands: []string{"aberfeldy", "abhainn dearg", "ancnoc", "ardmore", "ardnamurchan", "arran", "balblair", "ben nevis", "blair athol", "brora", "clynelish", "dalmore", "dalwhinnie", "deanston", "edradour",
			"fettercairn", "glencadam", "glendronach", "glen garioch", "glenglassaugh", "glengoyne", "glenmorangie", "glen ord", "glenturret", "glenwyvis", "highland park", "isle harris", "jura", "knockdhu",
			"raasay", "lagg", "ledaig", "loch lomond", "lochnagar", "nc nean", "oban", "pulteney", "royal brackla", "scapa", "talisker", "teaninich", "tobermory", "tomatin", "torabhaig", "tullibardine", "wolfburn"}},
	{
		Slug: "lowlands", Name: "whisky fra Lowlands og Campbeltown", Group: "Whisky", kinds: whisky,
		Lead:  "Myk whisky fra sør i Skottland, og fyldig whisky fra den lille havnebyen Campbeltown, som en gang hadde over tretti destillerier.",
		Made:  "I Lowlands er det lite torv og salt, så det er malten som smaker. I Campbeltown er whiskyen fyldig, med litt røyk og salt.",
		Rules: "Lowlands er alt sør for linjen mot Highlands. Campbeltown er den sørlige delen av halvøya Kintyre. Ellers gjelder de vanlige skotske kravene.",
		Taste: "Lowlands: myk og maltet. Campbeltown: salt, røyk, frukt, vanilje og toffee", Serve: "Whisky fra Lowlands passer før maten", Keeps: scotchKeeps,
		Terms: []Term{{"Lowland", "Destillert sør for linjen."}, {"Campbeltown", "Destillert sør på Kintyre."}, singleMalt},
		Stories: []Story{
			{Title: "Mye, men ikke godt", Source: "National Trust for Scotland", Text: "I Lowlands brukte de en gang svært store kjeler, som ga mer whisky, men ikke bedre. Folk ville heller ha whisky fra Highlands, gjerne den ulovlige."},
			{Title: "Lærlingen fra Japan", Source: "Universitetet i Glasgow", Text: "I 1918 kom Masataka Taketsuru fra Japan for å studere kjemi i Glasgow. Taketsuru lærte faget på Hazelburn i Campbeltown, og regnes som den japanske whiskyens far."}},
		words: []string{"lowland", "lowlands", "campbeltown"}, not: []string{"blended"},
		brands: []string{"ailsa bay", "annandale", "auchentoshan", "bladnoch", "clydeside", "daftmill", "eden mill", "glengyle", "glenkinchie", "glen scotia", "hazelburn", "inchdairnie", "kilkerran", "kingsbarns",
			"lindores", "littlemill", "lochlea", "longrow", "rosebank", "springbank"}},
	{
		Slug: "blended-whisky", Name: "blended whisky fra Skottland", Group: "Whisky", kinds: whisky,
		Lead:  "Maltwhisky blandet med lettere kornwhisky. Nesten ni av ti flasker skotsk whisky er slike.",
		Made:  "Whisky fra flere destillerier blandes, noen ganger så mange som 60. Kornwhiskyen destilleres i ett strekk. Målet er at den skal smake likt hver gang.",
		Rules: "Minst én single malt og minst én single grain. Minst tre år på eik og minst 40 %.",
		Taste: "Lett, og lik fra flaske til flaske",
		Serve: "Gjerne med litt vann. I Spania med cola, i Japan med mye vann og is, og i Kina med kald grønn te", Keeps: scotchKeeps,
		Terms: []Term{{"Blended Scotch", "Malt og korn sammen."}, {"Blended malt", "Bare single malt, men fra flere destillerier."}, {"Single grain", "Fra ett destilleri, og kan ha annet korn enn maltet bygg."}, youngest},
		Stories: []Story{
			{Title: "Blandingen som erobret verden", Source: "Scotch Whisky Experience", Text: "Andrew Usher i Edinburgh var blant de første som blandet whisky, tidlig i 1860-årene. Først da blandingene ble vanlige, fikk England smaken på whisky, og så resten av verden."},
			{Title: "Lusa som hjalp whiskyen", Source: "Scotch Whisky Association", Text: "I 1880-årene ødela vinlusa vinmarkene i Frankrike, og det ble lite vin og brandy. Da Frankrike var på beina igjen, hadde skotsk whisky tatt plassen til brandyen."}},
		words: []string{"blended scotch", "blended malt", "islay mist", "highland queen"}, not: []string{"irish", "japanese", "majesty"},
		brands: []string{"100 pipers", "ballantine", "bell", "black bottle", "black white", "chivas", "clan campbell", "clan macgregor", "compass box", "cutty sark", "dewar", "famous grouse", "fat trout", "glen scanlan", "grant", "haig", "johnnie walker",
			"label 5", "lauder", "monkey shoulder", "old parr", "passport", "royal salute", "teacher", "69 vat", "white horse", "whyte mackay", "william lawson"}},
	{
		Slug: "skotsk-single-malt", Name: "skotsk single malt", Group: "Whisky", kinds: whisky,
		Lead:  "Laget av bare maltet bygg, i kobberkjeler, på ett eneste destilleri i Skottland.",
		Made:  "Maltet bygg og vann blir til mesk, som gjærer. Den destilleres i omganger i kobberkjeler og modnes på eikefat i Skottland.",
		Rules: "Minst tre år på eikefat på høyst 700 liter, og minst 40 %. Bare vann og karamellfarge kan tilsettes. Den må tappes på flaske i Skottland.",
		Taste: "Eple, pære, honning, vanilje, krydder, røyk og salt. Det meste kommer an på destilleriet", Serve: scotchServe, Keeps: scotchKeeps,
		Terms: []Term{singleMalt, youngest, cask, finish, {"Non-chill filtered", "Ikke filtrert kald. Den kan bli blakk med is eller vann."}, {"Single cask", "Fra ett enkelt fat."}},
		Stories: []Story{
			{Title: "Åtte mål malt til broder John", Source: "Scotch Whisky Association", Text: "Den eldste kjente omtalen av brenning i Skottland står i et regnskap fra 1494. Munken John Cor fikk åtte mål malt til å lage «aqua vitae» av."},
			{Title: "Under prekestolen", Source: "Scotch Whisky Association", Text: "I smuglertiden gjemte selv prester whisky under prekestolen. Den ble også fraktet i likkister, forbi avgiftsmennene."}},
		last: []string{"scotch", "scotland"}, not: []string{"grain"}},
	{
		Slug: "irsk-whiskey", Name: "irsk whiskey", Group: "Whisky", kinds: whisky,
		Lead:  "Fra øya Irland, der «pot still» av både maltet og umaltet bygg er spesialiteten.",
		Made:  "Korn meskes, gjærer og destilleres i kjeler eller kolonner. Tre destilleringer er tradisjon, men ikke et krav. Fatene har ofte hatt bourbon, sherry eller portvin.",
		Rules: "Destillert og modnet på øya Irland, også i Nord-Irland. Minst tre år på trefat på høyst 700 liter, og minst 40 %.",
		Taste: "Myk og rund, med frukt, honning og blomster. Pot still har mer krydder", Serve: "I irish coffee: whiskey, varm kaffe og sukker, med fløte på toppen. Kaffen drikkes gjennom fløten",
		Terms: []Term{{"Single pot still", "Minst 30 % maltet og 30 % umaltet bygg, destillert i kjeler på ett destilleri."}, singleMalt, {"Single grain", "Kornwhiskey fra ett destilleri."}, {"Blended", "To eller flere av typene sammen."}, youngest},
		Stories: []Story{
			{Title: "Hvorfor det står en e", Source: "Irlands landbruksdepartement", Text: "Det var destilleriene i Dublin som begynte å skrive «whiskey» med e. De ville skille seg fra skottene, og fra de andre irene."},
			{Title: "Skottene tok oppfinnelsen", Source: "Irlands landbruksdepartement", Text: "Aeneas Coffey hadde vært sjef for avgiftskontrollen i Irland, og tok patent på kolonneapparatet i 1830. Skottland tok det i bruk. De stolte destilleriene i Dublin holdt på kjelene sine."}},
		words: []string{"irish"}, not: []string{"cream"},
		brands: []string{"bushmills", "clontarf", "connemara", "dingle", "green spot", "jameson", "kilbeggan", "midleton", "paddy", "powers", "redbreast", "roe co", "slane", "teeling", "tullamore", "tyrconnell", "west cork"}},
	{
		Slug: "tennessee-whiskey", Name: "Tennessee whiskey", Group: "Whisky", kinds: whisky,
		Lead:  "Som bourbon, men filtrert gjennom trekull av lønn før den kommer på fatet.",
		Made:  "Minst 51 % mais. Det klare brennevinet renner gjennom lønnekull og modnes så på nye, forkullede eikefat.",
		Rules: "Laget og lagret i Tennessee, filtrert gjennom lønnekull, og tappet på minst 40 %.",
		Taste: "Søt og myk, med karamell, vanilje og krydder",
		Terms: []Term{{"Tennessee Whiskey", "Oppfyller loven i delstaten."}, sourMash, {"Charcoal mellowed", "Filtrert gjennom trekull."}},
		Stories: []Story{
			{Title: "Ett kullstykke holder", Source: "University of Tennessee", Text: "Loven krever filtrering gjennom kull, men sier ikke hvordan. I teorien kan ett eneste kullstykke være nok, sier forskere ved universitetet. Den eneste tidligere studien de fant av hva kullet gjør, var fra 1908."},
			{Title: "Unntaket for én", Source: "Loven i Tennessee og Wikipedia", Text: "Loven har et unntak fra kullkravet. Det er skrevet så smalt at det passer for ett eneste destilleri: Prichard's."}},
		words: []string{"tennessee"}, not: []string{"rye", "honey", "fire", "apple", "bourbon"},
		brands: []string{"jack daniel", "gentleman jack", "george dickel", "uncle nearest", "prichard"}},
	{
		Slug: "rye", Name: "rye og kanadisk whisky", Group: "Whisky", kinds: whisky,
		Lead:  "Amerikansk whiskey av mest rug, med mer krydder enn bourbon. Kanadisk whisky kan hete rye uten å ha rug i seg.",
		Made:  "I USA er minst 51 % av kornet rug, og whiskeyen modnes på nye, forkullede eikefat. Kanadisk «rye» er som regel en blanding med mye mais, og trenger ikke å ha rug i det hele tatt.",
		Rules: "Amerikansk rye: minst 51 % rug og minst 40 %. Kanadisk whisky: minst tre år på trefat på høyst 700 liter.",
		Taste: "Krydder og frukt. Tørrere og lettere enn bourbon", Serve: "Rye var den opprinnelige whiskeyen i manhattan, old fashioned og whiskey sour",
		Terms: []Term{straight, bonded, {"Canadian rye", "En kanadisk whisky. Ordet lover ikke rug."}, single},
		Stories: []Story{
			{Title: "Presidentens brenneri", Source: "Smithsonian Magazine", Text: "I 1797 ble George Washington overtalt av sin skotske bestyrer til å begynne å brenne. To år senere laget de rundt 40 000 liter i året, det meste av en mesk med 60 % rug."},
			{Title: "Whiskeyopprøret", Source: "Det amerikanske alkoholtilsynet TTB", Text: "I 1791 la den nye staten skatt på brennevin. Bøndene i vest gjorde kornet om til whiskey for å få det over fjellene, og nektet å betale. Skatteinnkrevere ble dyppet i tjære og fjær, og i 1794 måtte president Washington gripe inn."}},
		words: []string{"rye", "canadian"}, not: []string{"scotch", "irish", "malt"},
		brands: []string{"canadian club", "crown royal", "lord calvert", "old overholt", "pikesville", "rittenhouse", "templeton", "whistlepig"}},
	{
		Slug: "bourbon", Name: "bourbon", Group: "Whisky", kinds: whisky,
		Lead:  "Amerikansk whiskey av mest mais, modnet på nye, forkullede eikefat.",
		Made:  "Minst 51 % mais. Resten er ofte rug eller hvete, og maltet bygg. Den destilleres som regel i kolonne og deretter en gang til.",
		Rules: "Laget i USA og tappet på minst 40 %. Ingen farge eller smak kan tilsettes. Vanlig bourbon har ikke noe krav til alder.",
		Taste: "Vanilje, karamell, eik, nøtter, krydder, eple og banan", Serve: "Ren, med vann eller på is. Også i old fashioned, mint julep og whiskey sour",
		Terms: []Term{straight, bonded, {"Barrel proof", "Høyst én prosent svakere enn den var da fatet ble tømt."}, single, sourMash, {"Kentucky", "Destillert og lagret i Kentucky."}},
		Stories: []Story{
			{Title: "Vedtatt i Kongressen", Source: "USAs offisielle lovsamling", Text: "4. mai 1964 slo Kongressen fast at bourbon er et særpreget amerikansk produkt. Den ba også om at importvarer med navnet ble stanset."},
			{Title: "Et fylke eller en gate?", Source: "Smithsonian Magazine", Text: "Mange tror at navnet kommer fra Bourbon County i Kentucky. Historikeren Michael Veach tviler, og tror at folk i New Orleans ba om den whiskeyen de solgte i Bourbon Street. Det er en teori."}},
		words: []string{"bourbon"}, not: []string{"scotch", "irish", "malt", "glen", "rye"},
		brands: []string{"angel envy", "blanton", "booker", "buffalo trace", "bulleit", "eagle rare", "elijah craig", "evan williams", "four roses", "heaven hill", "jim beam", "kentucky", "knob creek",
			"maker mark", "michter", "old crow", "old forester", "old grand dad", "van winkle", "weller", "wild turkey", "woodford"}},
	{
		Slug: "japansk-whisky", Name: "japansk whisky", Group: "Whisky", kinds: whisky,
		Lead:  "Begynte som et forsøk på å lage skotsk whisky, og ble kjent for fin balanse.",
		Made:  "Maltet korn må være med, og annet korn kan brukes. Noen bruker fat av den japanske eika mizunara.",
		Rules: "En bransjestandard fra 2021, ikke en lov: laget i Japan med japansk vann, minst tre år på trefat i Japan og minst 40 %. Eldre flasker, og noen fra kjente japanske merker, følger den ikke.",
		Taste: "Fin og balansert. Mizunara gir sandeltre, kokos, kanel og seder", Serve: "Som highball med soda, med kaldt vann om sommeren og varmt vann om vinteren. Ofte til maten",
		Terms: []Term{{"Japanese whisky", "Følger standarden fra bransjen."}, {"Mizunara", "Fat av japansk eik."}},
		Stories: []Story{
			{Title: "Whisky og Rita", Source: "Universitetet i Glasgow", Text: "Masataka Taketsuru kom hjem fra Glasgow med kunnskapen, og med skotske Rita. De hadde giftet seg i hemmelighet, mot viljen til begge familiene."},
			{Title: "Lyng på Hokkaido", Source: "Universitetet i Glasgow", Text: "Da Taketsuru bygde sitt eget destilleri, ble det i Yoichi på Hokkaido, fordi stedet minnet om Skottland. Taketsuru plantet til og med lyng der."}},
		words: []string{"japanese", "japan"}, not: []string{"scotch"},
		brands: []string{"chichibu", "chita", "hakushu", "hibiki", "miyagikyo", "nikka", "suntory", "taketsuru", "yamazaki", "yoichi"}},
	{
		Slug: "nordisk-whisky", Name: "whisky fra Norden og resten av verden", Group: "Whisky", kinds: whisky,
		Lead:  "Unge whiskyland som gjerne prøver sitt eget korn, sin egen gjær, røyk og fat.",
		Made:  "Mest av maltet bygg. Noen norske bruker kveik eller fat av norsk eik. Svenske destillerier bruker svensk eik, og røyker også med einer eller bjørk.",
		Rules: "I EU: minst tre år på trefat på høyst 700 liter, minst 40 %, uten sukker og smakstilsetning.",
		Taste: "Malt, frukt, krydder og røyk",
		Terms: []Term{singleMalt, {"Peated", "Malten er tørket over torvrøyk."}, {"Svensk eik", "Fat som kan gi mer krydder og en fast smak."}, {"Kveik", "Norsk gårdsgjær."}},
		Stories: []Story{
			{Title: "Whiskyen til Vasa-skipet", Source: "Systembolaget", Text: "I 1961 fikk Sverige sin egen whisky, Skeppets, til ære for krigsskipet Vasa, som ble hevet samme år. Den hadde mer røyk enn svenskene var vant til, og slo aldri an."},
			{Title: "Fra monopol til sytten destillerier", Source: "Vinmonopolet", Text: "Fram til begynnelsen av 2000-tallet var det bare staten som fikk lage brennevin i Norge. Nå lager sytten destillerier whisky, ifølge en artikkel hos Vinmonopolet."}},
		words: []string{"norwegian", "norsk", "swedish", "svensk", "danish", "dansk", "finnish"}, not: []string{"scotch"},
		brands: []string{"amrut", "bivrost", "cotswolds", "feddie", "high coast", "kavalan", "kyro", "mackmyra", "myken", "paul john", "penderyn", "smogen", "stauning", "sullivans cove", "teerenpeli"}},
}
