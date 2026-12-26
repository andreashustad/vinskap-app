package guide

// See whisky.go for where the facts come from and how the words are written.

var (
	cane    = []string{"rum", "other spirit"}
	agave   = []string{"tequila", "other spirit"}
	liqueur = []string{"liqueur", "other spirit"}
	cream   = []string{"cream", "creme liqueur", "flote", "flotelikor"}
	sweet   = Term{"Likør", "Minst 15 % alkohol og som regel minst 100 gram sukker per liter."}
	creme   = Term{"Crème de …", "Ekstra søt, med minst 250 gram sukker per liter. Den har ikke fløte i seg."}
)

var canes = []Spirit{
	{
		Slug: "krydret-rom", Name: "krydret rom og rom med smak", Group: "Rom og agave", kinds: cane,
		Lead:  "Rom med krydder eller annen smak. I EU kan den ikke selges som bare «rum».",
		Made:  "Som regel lett rom som har trukket med krydder, ofte søtet og farget med karamell.",
		Rules: "I EU står det gjerne «spirit drink» på flasken, og den er ofte svakere enn 37,5 %.",
		Taste: "Vanilje, kanel, ingefær, nellik, muskat og karamell", Serve: "Mest med cola eller ginger beer",
		Terms: []Term{{"Spirit drink", "Følger ikke kravene til rom."}, {"Spiced", "Med krydder som ingefær, kanel eller nellik."}},
		words: []string{"spiced", "spirit drink", "razz", "limon", "coconut", "bacardi mojito", "krydret"}, not: []string{"cola", "dark", "xo"}, brands: []string{"bumbu", "captain morgan", "kraken", "sailor jerry"}},
	{
		Slug: "rhum-agricole", Name: "rhum agricole", Group: "Rom og agave", kinds: cane,
		Lead:  "Rom av fersk sukkerrørsaft, ikke av melasse.",
		Made:  "På Martinique presses sukkerrøret, og saften gjærer i åpne kar i høyst fem døgn. Den destilleres i kolonne og kan modnes på eik.",
		Rules: "Martinique: minst 40 %. I EU er «agricole» bare for de franske oversjøiske områdene og Madeira.",
		Taste: "Hvit: gress, urter, jord og svart pepper. Lagret: tørket frukt, vanilje og kaffe",
		Terms: []Term{{"Blanc", "Klar, har hvilt i minst seks uker."}, {"Élevé sous bois", "Minst tolv måneder på eik."}, {"Vieux, VO", "Minst tre år på eik."}, {"VSOP", "Minst fire år."}, {"XO, Hors d'âge", "Minst seks år."}},
		Stories: []Story{
			{Title: "Hjulpet av en krise", Source: "De offisielle reglene for Martinique", Text: "Fra 1884 til 1896 var det for mye sukker i verden, og de svakeste gårdene på Martinique måtte stenge. Flere sluttet med sukker og laget rom rett av saften. Det var da den tok av."},
			{Title: "Falsk alder", Source: "De offisielle reglene for Martinique", Text: "Tidlig på 1900-tallet fikk Jacques Bally fart på lagret rom. Snart solgte noen på fastlandet farget rom med oppdiktet alder. Derfor ble det en garanti at rommen var tappet på øya."}},
		words: []string{"agricole", "martinique"}, brands: []string{"bally", "clement", "bologne", "damoiseau", "dillon", "mauny", "neisson", "saint james", "trois rivieres"}},
	{
		Slug: "cachaca", Name: "cachaça", Group: "Rom og agave", kinds: cane,
		Lead:  "Brasils eget brennevin, av fersk sukkerrørsaft.",
		Made:  "Saften gjærer og destilleres. Den er som regel ikke lagret, men noe ligger på trefat.",
		Rules: "38 til 48 %. Bare Brasil kan bruke navnet.",
		Taste: "Frukt og gress. Smaken er kraftigere enn i rom", Serve: "Mest i caipirinha: lime most med sukker, cachaça og is",
		Terms: []Term{{"Adoçada", "Søtet."}, {"Envelhecida", "Minst halvparten har ligget minst ett år på trefat."}, {"De alambique", "Destillert i kobberkjele."}},
		Stories: []Story{
			{Title: "Forbudet som ikke virket", Source: "Store norske leksikon", Text: "I 1649 prøvde portugiserne å forby cachaça, fordi den utkonkurrerte varene fra Portugal. Den var allerede en del av hverdagen, og det ble ikke noe av forbudet."},
			{Title: "Dårlig rom?", Source: "Store norske leksikon", Text: "I 1828 avskrev den irske presten Robert Walsh den som en dårligere rom. Siden 2001 er navnet beskyttet."}},
		words: []string{"cachaca"}, brands: []string{"leblon", "pitu", "sagatiba", "velho barreiro", "ypioca"}},
	{
		Slug: "rom", Name: "rom", Group: "Rom og agave", kinds: []string{"rum"}, last: []string{""},
		Lead:  "Brennevin av sukkerrør: melasse, sirup eller saft.",
		Made:  "Melassen eller saften gjærer og destilleres. Rommen kan tappes med en gang eller modnes på trefat.",
		Rules: "I EU minst 37,5 %, uten smakstilsetning og med høyst 20 gram sukker per liter.",
		Taste: "Fra fat: toffee, vanilje, banan, honning, eik og krydder",
		Terms: []Term{{"Tradicional, traditionnel", "Fra et beskyttet område, med mye aroma og uten sukker."}, {"Overproof", "Over 50 %."}, {"Navy", "En mørk og kraftig stil. Ordet står ikke i loven."}},
		Stories: []Story{
			{Title: "Den siste rasjonen", Source: "Royal Museums Greenwich", Text: "Britiske sjøfolk fikk rom hver dag fram til 31. juli 1970. Dagen heter Black Tot Day. Noen gikk med svarte armbind og holdt liksombegravelser."},
			{Title: "Nelsons blod", Source: "Royal Museums Greenwich", Text: "Et sagn sier at liket av admiral Nelson ble fraktet hjem fra Trafalgar i et fat med brennevin, og at sjøfolkene drakk av det. Derfor kalles rom også «Nelson's Blood»."}}},
	{
		Slug: "mezcal", Name: "mezcal", Group: "Rom og agave", kinds: agave,
		Lead:  "Meksikansk brennevin av mange slags agave, ville eller dyrkede.",
		Made:  "Agaven bakes, knuses, gjærer og destilleres. Til «artesanal» bakes den i groper eller murte ovner og destilleres over åpen ild.",
		Rules: "35 til 55 %. Det er tre klasser: mezcal, artesanal og ancestral.",
		Taste: "Røyk, jord, bakt agave og svart pepper", Serve: "Ren. I Mexico gjerne med appelsin og salt med chili",
		Terms: []Term{{"Joven", "Rett fra destilleringen."}, {"Artesanal", "Laget med gammelt utstyr, over åpen ild."}, {"Ancestral", "Den strengeste måten, i leirkar."}, {"Reposado, Añejo", "To til tolv måneder på tre, og over tolv."}, {"Madurado en vidrio", "Hvilt over et år på glass."}},
		Stories: []Story{
			{Title: "Kalkunbryst i kjelen", Source: "Den meksikanske standarden", Text: "Noe mezcal destilleres med et bryst av kalkun eller kylling, med kanin eller med plommer. Det står i den offisielle standarden, og på etiketten heter det «destilado con»."},
			{Title: "Larven i flasken", Source: "Lex, det danske leksikonet", Text: "Den hører til i noen typer mezcal, ikke i tequila."}},
		words: []string{"mezcal"}, brands: []string{"400 conejos", "alipus", "amantes", "creyente", "maguey", "montelobos"}},
	{
		Slug: "tequila", Name: "tequila", Group: "Rom og agave", kinds: []string{"tequila"}, last: []string{""},
		Lead:  "Meksikansk brennevin av én plante, den blå agaven, fra et beskyttet område.",
		Made:  "Hjertet av agaven kokes, så karbohydratene i det blir til sukker. Så knuses det, gjæres og destilleres. Noe hviler på eik.",
		Rules: "35 til 55 %. Minst 51 % av sukkeret er fra blå agave. Resten kan være annet sukker, hvis det ikke står «100 % agave».",
		Taste: "Agave og søt agurk. Fra fat: tre, kaffe og eukalyptus", Serve: "Ren med salt og sitron, eller i margarita og tequila sunrise",
		Terms: []Term{{"100 % agave", "Alt sukkeret er fra blå agave."}, {"Blanco, Plata, Silver", "Høyst to måneder på eik, ofte ingen."}, {"Joven, Gold", "Blanco med farge og smak, eller blandet med lagret tequila. Lover ingen alder."}, {"Reposado", "Minst to måneder på eik."}, {"Añejo", "Minst ett år på eik."}, {"Extra añejo", "Minst tre år på eik."}},
		Stories: []Story{
			{Title: "To verdener i ett glass", Source: "Kontrollrådet for tequila", Text: "Meksikanerne laget allerede pulque, en gjæret drikk av agave. På 1500-tallet kom spanjolene med destilleringen, og det ble noe som lignet dagens tequila."},
			{Title: "Åtte år på jordet", Source: "Kontrollrådet for tequila", Text: "En flaske kan ta fem til åtte år å lage, når du regner med tiden planten vokser."}}},
}

var liqueurs = []Spirit{
	{
		Slug: "eggelikor", Name: "eggelikør", Group: "Likør, bitter og vermut", kinds: liqueur,
		Lead:  "En tykk likør av eggeplomme og sukker. Kalles også advocaat.",
		Made:  "Alkohol, tradisjonelt brandy, blandes med eggeplomme, sukker og som regel vanilje.",
		Rules: "Minst 14 %, 140 gram eggeplomme og 150 gram sukker eller honning per liter.",
		Taste: "Vaniljekrem, vanilje og brandy", Serve: "Før eller etter maten, gjerne med krem, eller på vafler og is. Drinken heter Snowball",
		Terms: []Term{{"Advocaat", "Det samme som eggelikør."}, {"Eierlikör", "Eggelikør på tysk."}, {"Likør med egg", "Har bare krav om halvparten så mye eggeplomme."}},
		Stories: []Story{
			{Title: "Avokado eller advokat?", Source: "Difford's Guide", Text: "Noen sier at nederlandske kolonister drakk en blanding med avokado, og brukte egg da de kom hjem. Andre sier at navnet betyr advokat, fordi det var advokatenes drikk. Ingen vet sikkert."}},
		words: []string{"advocaat", "eggelikor", "eierlikor", "egg"}, brands: []string{"verpoorten", "warninks"}},
	{
		Slug: "flotelikor", Name: "fløtelikør", Group: "Likør, bitter og vermut", kinds: append([]string{"whisky"}, liqueur...),
		Lead:  "Likør med fløte. Irish cream er den mest kjente.",
		Made:  "Fersk fløte blandes med irsk whiskey, annen alkohol, sukker og smak av for eksempel kakao og vanilje.",
		Rules: "Irish Cream: laget på øya Irland, minst 15 %, 10 % melkefett og 1 % irsk whiskey.",
		Taste: "Sjokolade, vanilje, karamell, whiskey og kaffe", Serve: "Ren, på is eller i kaffe. Den skiller seg lett med sitrus",
		Keeps: "Følg datoen på flasken. Åpnet flaske står best i kjøleskapet. Uåpnet holder den som regel to år fra tapping",
		Terms: []Term{{"Irish Cream", "Beskyttet navn, fra øya Irland."}, creme},
		Stories: []Story{
			{Title: "Yngre enn du tror", Source: "Irlands dokumentasjon til EU", Text: "Irish cream ble vist fram for første gang i Dublin i 1974."}},
		words: cream, brands: []string{"amarula", "baileys", "carolans", "coole swan", "dooley", "fjording", "kremgull", "mozart", "rumchata", "shannon", "sheridan"}, not: []string{"tartar"}},
	{
		Slug: "kaffelikor", Name: "kaffe- og kakaolikør", Group: "Likør, bitter og vermut", kinds: liqueur,
		Lead:  "Søt likør med smak av brente kaffe- eller kakaobønner.",
		Made:  "Brun kakaolikør er bønner som har trukket i alkohol. Den hvite er destillert etterpå. Kahlúa er kaffe, brennevin av sukkerrør, vanilje og karamell.",
		Rules: "Minst 15 % og 100 gram sukker per liter.",
		Taste: "Kaffe, mørk sjokolade og vanilje", Serve: "På is, eller med melk eller cola",
		Terms: []Term{creme, sweet},
		words: []string{"cacao", "cafe", "caffe", "coffee", "espresso", "kaffe", "kakao"}, not: []string{"baileys"}, brands: []string{"borghetti", "kahlua", "tia maria"}},
	{
		Slug: "appelsinlikor", Name: "appelsinlikør", Group: "Likør, bitter og vermut", kinds: append([]string{"cognac or brandy"}, liqueur...),
		Lead:  "Likør med smak av appelsinskall. Triple sec og curaçao er slike.",
		Made:  "Tørket skall trekker i nøytral alkohol, som destilleres på nytt og blandes med vann og sukker.",
		Rules: "Minst 15 % og 100 gram sukker per liter. Smaken må være naturlig.",
		Taste: "Appelsin, sitron, krydder og bittert skall", Serve: "På is, men mest i drinker",
		Terms: []Term{{"Triple sec", "Klar appelsinlikør, som regel på 20 til 40 %."}, {"Curaçao", "Appelsinlikør, ofte farget og med mer krydder."}},
		Stories: []Story{
			{Title: "Appelsinen på Curaçao", Source: "Produsenten Senior & Co.", Text: "På øya Curaçao er det skallet av den lokale appelsinen laraha som gir smaken. Senior & Co. begynte å lage likøren i et apotek i 1896."},
			{Title: "Tre ganger hva?", Source: "Difford's Guide", Text: "Cointreau sier at de fant på «triple sec», etter tre slags skall. Andre mener det betyr destillert tre ganger. Senere tok Cointreau ordene bort fra sin egen flaske."}},
		words: []string{"triple sec", "curacao"}, brands: []string{"cointreau", "combier", "grand marnier"}},
	{
		Slug: "anis", Name: "anisbrennevin og absint", Group: "Likør, bitter og vermut", kinds: liqueur,
		Lead:  "Smaker anis, og blir ofte melkehvit med vann. Pastis, ouzo, raki og sambuca er slike.",
		Made:  "Alkohol får smak av anis, stjerneanis eller fennikel. Pastis har også lakrisrot.",
		Rules: "Pastis er på minst 40 %, ouzo på minst 37,5 %. Sambuca er minst 38 %, fargeløs og svært søt.",
		Taste: "Anis, lakris og fennikel", Serve: "Pastis og ouzo med kaldt vann og is før maten. Sambuca ren, på is eller med kaffe",
		Terms: []Term{{"Pastis de Marseille", "Sterkere, 45 %."}, {"Sambuca", "Fargeløs og svært søt."}, {"Ouzo", "Fra Hellas. Minst 20 % må være destillat."}, {"Arak", "I Libanon et anisbrennevin av druer. Andre steder kan det være noe helt annet."}},
		Stories: []Story{
			{Title: "«En grønn, takk»", Source: "Science History Institute", Text: "Fra 1830-årene fikk franske soldater i Algerie malurt mot feber, og de blandet den i vinen. De tok smaken med seg hjem, og snart ba også sivile om «en grønn»."},
			{Title: "Arak i norsk punsj", Source: "Store norske leksikon", Text: "Arak ble en gang brukt mye i Norge, til å lage punsj. I Sverige gjør de det fortsatt."}},
		words: []string{"absinth", "absinthe", "anis", "anisette", "arak", "ouzo", "pastis", "raki", "sambuca"}, brands: []string{"pernod", "ricard"}},
	{
		Slug: "bitter", Name: "bitter og amaro", Group: "Likør, bitter og vermut", kinds: liqueur,
		Lead:  "Bitter av urter, røtter og bark. Amaro er den italienske og bittersøte.",
		Made:  "Alkohol trekker med planter som søterot, malurt eller kinabark. Amaro er søtet og ofte lagret.",
		Rules: "«Bitter» skal smake mest bittert og være på minst 15 %. «Amaro» er ikke definert i EU.",
		Taste: "Urter, lakris, sitrusskall, krydder og anis", Serve: "Amaro kald og ren etter maten. Campari før maten, med soda eller i negroni. Gammel Dansk til kaffe eller øl",
		Terms: []Term{{"Amaro", "Italiensk, bittersøt."}, {"Fernet", "En særlig bitter amaro."}, {"Aromatic bitters", "Brukes i dråper, i drinker og mat."}},
		Stories: []Story{
			{Title: "Fra kloster og apotek", Source: "Difford's Guide", Text: "Mange amaroer begynte i klostre eller apotek, og ble solgt som styrkende midler på 1800-tallet."}},
		words: []string{"bitter", "bitters", "amaro", "fernet"}, not: []string{"spritz"}, brands: []string{"aperol", "averna", "becherovka", "braulio", "campari", "cynar", "fisherstorm red", "gammel dansk", "jagermeister", "montenegro", "peychaud", "ramazzotti", "suze", "underberg", "unicum"}},
	{
		Slug: "vermut", Name: "vermut", Group: "Likør, bitter og vermut", kinds: liqueur,
		Lead:  "Ikke brennevin, men vin med urter, og alltid malurt. Ofte tilsatt alkohol.",
		Made:  "Vinen får smak av urter og krydder. Den kan også være søtet og tilsatt alkohol.",
		Rules: "Minst 75 % vin, og som regel 14,5 til 22 % alkohol.",
		Serve: "Før maten med is, eller i dry martini og manhattan",
		Keeps: "I kjøleskapet, og høyst seks uker",
		Terms: []Term{{"Extra dry", "Under 30 gram sukker per liter."}, {"Dry", "Under 50 gram."}, {"Rosso", "Rødbrun, søt og krydret."}, {"Bianco", "Hvit og svært søt."}},
		Stories: []Story{
			{Title: "Torino, 1786", Source: "Det italienske leksikonet Treccani", Text: "Carpano i Torino var først ute med å lage vermut i stor skala, i 1786."},
			{Title: "Navnet er en plante", Source: "Det italienske leksikonet Treccani", Text: "Vermut kommer av det tyske ordet «Wermut», malurt."}},
		words: []string{"vermouth", "vermut", "wermut"}, brands: []string{"antica formula", "carpano", "cinzano", "cocchi", "dolin", "martini", "noilly prat", "punt mes"}},
	{
		Slug: "likor", Name: "likør av frukt, bær, nøtter og urter", Group: "Likør, bitter og vermut", kinds: []string{"liqueur"}, last: []string{""},
		Lead:  "Søt, med smak av det som er lagt i den.",
		Made:  "Frukt, bær, nøtter eller urter trekker i alkohol eller destilleres med den. Så kommer sukkeret.",
		Rules: "I EU minst 15 % og som regel minst 100 gram sukker per liter. Likør av molte, tyttebær og blåbær kan bare ha naturlig smak.",
		Taste: "Det som står på flasken, og søtt", Serve: "Limoncello kald etter maten. Amaretto ren, i drinker eller i kaffe",
		Terms: []Term{sweet, creme, {"Crème de cassis", "Av solbær, med over 400 gram sukker per liter."}, {"Sloe gin", "Slåpebær som har trukket i gin."}, {"Maraschino", "Fargeløs, av marascakirsebær."}, {"Cherry brandy", "En likør, selv om det står brandy."}},
		Stories: []Story{
			{Title: "Moltene du må spise på stedet", Source: "Lokalhistoriewiki", Text: "I Nordland, Troms og Finnmark kan den som eier jorda, nekte deg å ta med molter hjem. Men du har lov til å spise dem der de vokser, i rimelige mengder."},
			{Title: "Munkenes medisin", Source: "Lex, det danske leksikonet", Text: "De første urtelikørene laget munkene i middelalderen, som medisin. Bénédictine og Chartreuse fører tradisjonen videre."}}},
}
