package guide

// See whisky.go for where the facts come from and how the words are written.

var (
	brandy  = []string{"cognac or brandy", "other spirit"}
	aquavit = []string{"aquavit"}
	gin     = []string{"gin"}
	vodka   = []string{"vodka"}
)

var brandies = []Spirit{
	{
		Slug: "cognac", Name: "cognac", Group: "Druer og frukt", kinds: brandy,
		Lead:  "Fransk druebrennevin fra området Cognac, destillert to ganger og modnet på eik.",
		Made:  "Hvitvin, mest av druen Ugni Blanc, destilleres to ganger i kobberkjeler. Så ligger brennevinet på eikefat, ofte av eik fra Limousin eller Tronçais.",
		Rules: "Minst to år på eik og minst 40 %. Kjelene må være av kobber, og destilleringen må være ferdig innen 31. mars året etter høstingen.",
		Taste: "Blomster, frukt, mandel, eik og krydder", Serve: "Som aperitiff, etter maten, til maten eller i en drink. Skikken varierer fra land til land",
		Terms: []Term{{"VS, tre stjerner", "Det yngste brennevinet er minst to år."}, {"VSOP, Réserve", "Minst fire år."}, {"Napoléon", "Minst seks år."}, {"XO, Hors d'âge, Extra", "Minst ti år. XXO er minst 14."},
			{"Grande Champagne", "Bare druer fra dette området i Cognac."}, {"Fine Champagne", "Fra Grande og Petite Champagne, minst halvparten fra Grande."}},
		Stories: []Story{
			{Title: "Vinen som måtte brennes", Source: "Bransjeorganisasjonen for cognac", Text: "Den tynne vinen herfra tålte ikke sjøreisen. Nederlenderne destillerte den og kalte resultatet «brandwijn», brent vin."},
			{Title: "To ganger i kjelen", Source: "Bransjeorganisasjonen for cognac", Text: "Et sagn forteller at ridderen av la Croix Maron drømte at Djevelen måtte koke ridderens sjel to ganger for å få den ut. Ridderen våknet med ideen om å destillere vinen to ganger."}},
		words: []string{"cognac", "fine champagne", "grande champagne", "petite champagne"}, not: []string{"pineau"},
		brands: []string{"aukrust solan", "bache gabrielsen", "braastad", "brillet", "camus", "courvoisier", "delamain", "frapin", "hennessy", "hine", "larsen", "leyrat", "luze", "martell", "meukow", "montifaud", "otard", "remy martin", "soerlie", "sorlie", "thor heyerdahl"}},
	{
		Slug: "armagnac", Name: "armagnac", Group: "Druer og frukt", kinds: brandy,
		Lead:  "Druebrennevin fra Gascogne, som regel destillert bare én gang.",
		Made:  "Vin av blant annet Ugni Blanc, Folle Blanche, Colombard og Baco destilleres i ett strekk og modnes på eik. Blanche Armagnac er klar og ligger ikke på fat.",
		Rules: "Minst ett år på eik og minst 40 %. Den må være laget i Armagnac.",
		Taste: "Kokt frukt, svisker, aprikos, appelsinskall, vanilje og krydder", Serve: "Ung: ren, med én isbit eller i en drink. Eldre: etter maten. Også til foie gras og blåmuggost",
		Terms: []Term{{"VS", "Minst ett år."}, {"VSOP", "Minst fire år."}, {"XO, Hors d'âge", "Minst ti år."}, {"Millésime", "Fra den ene årgangen som står på flasken."}, {"Blanche", "Klar, uten fat."}},
		Stories: []Story{
			{Title: "40 gode grunner", Source: "Bransjeorganisasjonen for armagnac", Text: "I 1310 skrev prioren Vital Dufour i Eauze ned 40 gode virkninger av det brennende vannet, i en latinsk bok om å holde seg frisk."},
			{Title: "Omveien rundt Bordeaux", Source: "Bransjeorganisasjonen for armagnac", Text: "Bordeaux stanset vinen fra Gascogne på vei ned elva. Forbudet gjaldt ikke brennevin, så bøndene destillerte vinen, og nederlenderne kjøpte den."}},
		words: []string{"armagnac"}, brands: []string{"darroze", "delord", "janneau", "larressingle", "laubade"}},
	{
		Slug: "calvados", Name: "calvados og annet eplebrennevin", Group: "Druer og frukt", kinds: brandy,
		Lead:  "Calvados er sider fra Normandie, destillert og modnet på eik.",
		Made:  "Epler, og noen ganger pærer, presses og gjærer til sider, som så destilleres. I Pays d'Auge skjer det to ganger i kjele. Domfrontais har minst 30 % pærer. Norsk eplebrennevin lages også av sider.",
		Rules: "Calvados: minst to år på eik, tre for Domfrontais, og minst 40 %.",
		Taste: "Eple, pære, urter og sitrus. Med alderen bakt eple, tørket frukt, nøtter og karamell", Serve: "Med tonic eller ginger ale, eller i stedet for whisky i en old fashioned",
		Terms: []Term{{"VS, tre epler", "Minst to år."}, {"Vieux, Réserve", "Minst tre år."}, {"VSOP, VO", "Minst fire år."}, {"XO, Hors d'âge, Napoléon", "Minst seks år."}, {"Fermier", "Laget på gården, av gårdens egen sider."}, {"Pays d'Auge", "Destillert to ganger, og et eget opprinnelsesnavn."}},
		Stories: []Story{
			{Title: "Godseierens dagbok", Source: "Store norske leksikon", Text: "Gilles de Gouberville, godseier i Normandie, skrev om eplebrennevin i dagboken i 1553. Det er den første kjente omtalen."},
			{Title: "Ble holdt hjemme", Source: "Det franske landbruksdepartementet", Text: "I 1690 tok kongens skatteoppkrevere kontroll over destilleringen. Eplebrennevinet ble stort sett værende i provinsene der eplene vokste."}},
		words: []string{"calvados", "eplebrennevin", "apple brandy"}, brands: []string{"busnel", "chateau breuil", "christian drouin", "coquerel", "pere magloire"}},
	{
		Slug: "grappa", Name: "grappa og marc", Group: "Druer og frukt", kinds: brandy,
		Lead:  "Laget av det som er igjen når vinen er presset: skall, steiner og stilker. Grappa er italiensk, marc er fransk.",
		Made:  "Restene gjærer og destilleres, ofte med damp. Det meste av grappaen er klar og har aldri ligget på fat.",
		Rules: "Grappa: av druer som er dyrket og laget til vin i Italia, og minst 37,5 %.",
		Taste: "Eple, pære, sitrus, druer og urter. Fra fat også kokos og vanilje", Serve: "Ren, eller en skvett i espressoen: caffè corretto",
		Terms: []Term{{"Vecchia, Invecchiata", "Minst tolv måneder på fat."}, {"Riserva, Stravecchia", "Minst 18 måneder på fat."}, {"Monovitigno", "Minst 85 % fra den ene druen."}, {"Giovane", "Ung, uten fat."}, {"Aromatizzata", "Med smak av planter."}},
		Stories: []Story{
			{Title: "Én drue om gangen", Source: "Difford's Guide", Text: "1. desember 1973 laget Benito og Giannola Nonino den første grappaen for salg fra bare én drue, Picolit."}},
		words: []string{"grappa", "marc"}, brands: []string{"jacopo poli", "marzadro", "nardini", "nonino"}},
	{
		Slug: "fruktbrennevin", Name: "fruktbrennevin", Group: "Druer og frukt", kinds: brandy,
		Lead:  "Frisk frukt som er gjæret og destillert. Kirsch, Williams og slivovitz er slike.",
		Made:  "Frukten gjærer, med eller uten steinene, og destilleres. Den er som regel klar, og all smak kommer fra frukten.",
		Rules: "Minst 37,5 %, uten tilsatt alkohol eller smak.",
		Taste: "Frukten den er laget av. Kirsch smaker kirsebær, og bitter mandel fra steinene",
		Terms: []Term{{"Kirsch", "Kirsebær."}, {"Williams", "Bare pærer av sorten Williams."}, {"Slivovitz, Quetsch", "Plommer."}, {"Mirabelle", "Mirabelleplommer."}, {"Obstler", "Epler, pærer eller begge deler."}, {"Wasser", "Bak navnet på en frukt: brennevin av den."}},
		Stories: []Story{
			{Title: "Biskopen sa ja", Source: "Tysklands dokumentasjon til EU", Text: "I 1726 ga biskopen av Strasbourg folk i Oberkirch lov til å brenne kirsebær. Det er den første skriftlige kilden om det i Schwarzwald."},
			{Title: "Verdensarv i frukthagen", Source: "UNESCO", Text: "I Serbia brenner familier plommer fra sin egen hage. Skikkene rundt det har stått på UNESCOs liste over immateriell kulturarv siden 2022."}},
		words: []string{"kirsch", "kirschwasser", "williams", "williamsbirne", "poire", "slivovitz", "sljivovica", "slivovica", "quetsch", "mirabelle", "obstler", "obstbrand", "himbeergeist", "palinka", "rakija"}, not: []string{"evan"}},
	{
		Slug: "brandy", Name: "brandy", Group: "Druer og frukt", kinds: brandy,
		Lead:  "Vin som er destillert og modnet på eik, fra mange land. Noen, som Brandy de Jerez, har egne regler.",
		Made:  "Brandy de Jerez ligger på fat som har hatt sherry. Der tappes litt av hvert fat og fylles opp fra et yngre, så alderen blir et gjennomsnitt.",
		Rules: "I EU: minst 36 %, og minst ett år på eik, eller seks måneder når fatene er små.",
		Taste: "Myk og mild, med vanilje, vin og tre",
		Terms: []Term{{"Solera", "Fra Jerez: over seks måneder i gjennomsnitt."}, {"Solera Reserva", "Over ett år i gjennomsnitt."}, {"Solera Gran Reserva", "Over tre år i gjennomsnitt."}, {"Weinbrand", "Det tyske navnet på brandy."}, {"Deutscher Weinbrand", "Minst 85 % er destillert i Tyskland."}},
		Stories: []Story{
			{Title: "Ordet de mistet", Source: "Tysklands dokumentasjon til EU", Text: "Etter Versaillestraktaten i 1919 kunne tyskerne ikke lenger skrive Cognac på flaskene. I vinloven av 1923 ble ordet «Weinbrand» innført i stedet."},
			{Title: "Fatene som sto der", Source: "Regionstyret i Andalucía", Text: "Jerez sendte ut brennevin på de eikefatene som var for hånden. Av den handelen kom den lagrede brandyen, på slutten av 1800-tallet."}},
		words: []string{"brandy", "solera", "weinbrand"}, not: []string{"apricot", "cherry", "peach"},
		brands: []string{"asbach", "bardinet", "cardenal mendoza", "carlos i", "chantre", "fundador", "lepanto", "metaxa", "st remy", "stock 84", "torres", "tronnes", "vecchia romagna"}},
}

var aquavits = []Spirit{
	{
		Slug: "klar-akevitt", Name: "klar akevitt", Group: "Akevitt", kinds: aquavit,
		Lead:  "Akevitt med lite eller ingen tid på fat, så karve, dill og fennikel kommer tydelig fram. Kalles ofte taffel.",
		Made:  "Nøytralt brennevin får smak av urter og krydder som er destillert for seg. I Danmark og Sverige er brennevinet som regel av korn.",
		Rules: "I EU: minst 37,5 %, og smaken skal mest komme fra destillert karve eller dill. Svensk akevitt har alltid fennikel også.",
		Taste: "Karve, dill, fennikel og urter", Serve: "Lett avkjølt, 12 til 14 °C, til sild, skalldyr og smørbrød",
		Terms: []Term{{"Taffel", "Klar akevitt til matbordet."}, {"Svensk Aquavit", "Beskyttet navn. Laget i Sverige, med fennikel."}, {"Dansk Akvavit", "Beskyttet navn."}},
		Stories: []Story{
			{Title: "Til erkebiskopen, fra Bergen", Source: "Store norske leksikon", Text: "I 1531 sendte Eske Bille i Bergen litt «aqua vitae» til erkebiskopen i Trondheim. Det hjalp mot all innvortes sykdom, skrev Bille, og beklaget at det ikke var mer: urtene var brukt opp."},
			{Title: "Fra apoteket til kjøkkenet", Source: "Livsmedelsverket i Sverige", Text: "Kajsa Wargs kokebok fra 1755 har rundt 20 oppskrifter på akevitt. Da var den ikke lenger bare medisin."}},
		words: []string{"taffel", "helt klar", "sommer", "sommerakevitt"}, brands: []string{"brondum"}},
	{
		Slug: "fatlagret-akevitt", Name: "fatlagret akevitt", Group: "Akevitt", kinds: aquavit,
		Lead:  "Norsk akevitt: potetbrennevin med karve eller dill, modnet på trefat.",
		Made:  "Poteter gjærer og destilleres til nesten ren sprit. Urter og krydder destilleres for seg. Blandingen modnes på fat som gjerne har hatt sherry, madeira eller portvin.",
		Rules: "Norsk Akevitt: minst 95 % norske poteter, laget og modnet i Norge, minst seks måneder på små fat eller tolv på store, og fra 37,5 til 60 %.",
		Taste: "Karve, dill, anis, sitrusskall, vanilje, karamell, tørket frukt og nøtter", Serve: "Ren og romtemperert i et lite tulipanglass, gjerne til fet mat og øl",
		Terms: []Term{{"Norsk Akevitt", "Beskyttet navn. Oppfyller alle kravene over."}, {"Linie", "Har krysset ekvator to ganger med skip."}, {"Juleakevitt", "Laget for julen. Det er ingen egen type i loven."}, {"Fatlagret", "Modnet på fat. Noen brune akevitter er bare farget."}},
		Stories: []Story{
			{Title: "Reisen over linjen", Source: "Store norske leksikon", Text: "Det var nok Jørgen B. Lysholm som fikk ideen. Lysholm prøvde i flere år, blant annet med fat på skip som fraktet klippfisk til Brasil. Den første lasten vi har papirer på, seilte i 1842. Den kjente historien om fatene som kom usolgte hjem i 1807, stemmer ikke. I dag står fatene i containere på dekk i rundt fire måneder."},
			{Title: "En ung tradisjon", Source: "Vinmonopolet", Text: "Den første juleakevitten kom så sent som i 1988. Den hadde karve, stjerneanis, anis, fennikel, fiolrot og kvannefrø, og lå på fat som hadde hatt oloroso-sherry."}},
		words: []string{"linie", "juleakevitt", "juleaquavit", "jul", "jule", "fatlagret", "fatmodnet", "sherry", "madeira", "oloroso", "norsk akevitt", "non plus ultra"}, not: []string{"aalborg"},
		brands: []string{"amundsen", "arvesolvet", "atlungstad", "bareksten", "bivrost", "drammens", "egge", "fisker snaps", "gardsbrenneriet", "gammel opland", "gammel reserve", "gilde", "hadeland", "havaldsen", "inderoy", "jeger snaps", "kjellermesterens", "loiten", "lysholm", "nissedram", "opland", "simers"}},
}

var gins = []Spirit{
	{
		Slug: "genever", Name: "genever", Group: "Gin og genever", kinds: []string{"gin", "other spirit"},
		Lead:  "Drikken fra Nederland og Belgia som ginen kommer fra. Den har maltvin i seg, og smaker av korn.",
		Made:  "Rug, mais, hvete eller bygg destilleres i kjele tre eller fire ganger til maltvin. Den blandes med nøytralt brennevin som har fått smak av einebær og andre planter.",
		Rules: "Beskyttet navn for Nederland, Belgia og deler av Frankrike og Tyskland. Jonge og oude er på minst 35 %.",
		Taste: "Malt, korn, brød og tre", Serve: "Ren i et lite tulipanglass, fylt til kanten, gjerne kald. En «kopstoot» er genever med en øl ved siden av",
		Terms: []Term{{"Jonge", "Den lette, moderne stilen med høyst 15 % maltvin. Det betyr ikke at den er ung."}, {"Oude", "Den gamle stilen med minst 15 % maltvin. Den trenger ikke å være lagret."}, {"Korenwijn", "Minst 51 % maltvin. Den trenger ikke å ha einebær i seg."}, {"Graanjenever", "All alkoholen er fra korn."}},
		Stories: []Story{
			{Title: "Byen med fire hundre destillerier", Source: "Det nederlandske registeret for immateriell kulturarv", Text: "Mellom 1850 og 1900 hadde Schiedam på det meste nesten fire hundre destillerier. Det bodde rundt tolv tusen mennesker i byen."},
			{Title: "Ringen på gården", Source: "Belgias dokumentasjon til EU", Text: "I Øst-Flandern ble det korn til overs, og det ble destillert. Restene ga fôr til kuene, og kuene ga gjødsel til den dårlige jorda, så det ble mer korn."}},
		words: []string{"genever", "jenever", "korenwijn", "graanjenever"}, brands: []string{"bokma", "filliers", "zuidam"}},
	{
		Slug: "london-dry-gin", Name: "London dry gin", Group: "Gin og genever", kinds: gin,
		Lead:  "Gin der all smaken kommer fra destilleringen. Etterpå kan ingen smak tilsettes.",
		Made:  "Nøytralt brennevin destilleres på nytt sammen med einebær og andre planter, og blandes så med vann.",
		Rules: "Minst 37,5 %, uten farge og nesten uten sukker, og einebær skal være tydeligst. Den trenger ikke å være laget i London.",
		Taste: "Einebær, sitrusskall, koriander og krydder. Tørr", Serve: "Med tonic, eller i dry martini og negroni",
		Terms: []Term{{"London Dry", "Følger reglene over."}, {"Dry", "Høyst 0,1 gram sukker per liter."}, {"Navy strength", "Rundt 57 %."}, {"Botanicals", "Plantene som gir smaken."}},
		Stories: []Story{
			{Title: "Hvem fant på gin og tonic?", Source: "Country Life, om en bok fra Kew", Text: "Ingen vet det. Den eldste kjente omtalen på trykk er fra 1868, i et sportsblad i India, fra et hesteløp. Historien om offiserer som ville få i seg kininen, finnes det ingen papirer på."},
			{Title: "Ginpalassene", Source: "Difford's Guide", Text: "I 1830-årene betalte destilleriene i London for «gin palaces»: barer med gasslys, utskåret mahogni, messing og speil. Sist i 1840-årene hadde byen over 5000."}},
		words: []string{"london dry", "london gin"}, brands: []string{"beefeater", "bombay sapphire", "gordon", "tanqueray"}, not: []string{"pink", "sevilla", "rosa", "premium pink", "coffey"}},
	{
		Slug: "gin", Name: "gin", Group: "Gin og genever", kinds: gin, last: []string{""},
		Lead:  "Einebær skal være tydeligst. Smak, sukker og farge kan komme til etter destilleringen.",
		Made:  "Enkel gin er nøytralt brennevin med smak av einebær. «Distilled gin» er destillert på nytt med einebær og andre planter. Noen ligger på fat etterpå.",
		Rules: "Minst 37,5 %, og einebær skal være tydeligst.",
		Taste: "Einebær, sitrus, blomster, bær og krydder", Serve: "Med tonic. Old Tom i en tom collins, og sloe gin med musserende vin",
		Terms: []Term{{"Distilled", "Destillert på nytt sammen med plantene."}, {"Old Tom", "Litt søtere, og en eldre stil."}, {"Pink", "Som regel med smak av røde bær."}, {"Sloe gin", "En likør av gin og slåpebær, ikke en gin."}},
		Stories: []Story{
			{Title: "Katten med gin i labben", Source: "Difford's Guide", Text: "I 1730-årene skal kaptein Dudley Bradstreet ha solgt gin gjennom et rør under labben på et katteskilt, for å slippe unna loven. Navnet Old Tom kommer neppe derfra. Noen sier at en katt falt i karet. Mer sannsynlig er det etter destillatøren Thomas Chamberlain."},
			{Title: "Gin og krutt", Source: "Vinmonopolet", Text: "Marinen skal ha villet ha gin så sterk at krutt som var vått av den, fortsatt tok fyr. Vinmonopolet forteller historien og tror ikke på den."}}},
}

var vodkas = []Spirit{
	{
		Slug: "vodka-med-smak", Name: "vodka med smak", Group: "Vodka", kinds: vodka,
		Lead: "Vodka som har fått en tydelig smak av noe annet enn råvaren.",
		Made: "Vanlig vodka får smak av aroma eller av planter som ligger i den. Den kan også være søtet eller farget.", Rules: "Minst 37,5 %, og under 100 gram sukker per liter.",
		Taste: "Det som står på flasken. Bisongress smaker urter, vanilje og sitrus",
		Terms: []Term{{"Flavoured vodka", "Navnet i loven."}, {"Bison Grass", "Med smak av et duftende gress."}},
		Stories: []Story{
			{Title: "Gresset bisonen ikke spiser", Source: "Difford's Guide", Text: "Vodkaen med bisongress har navn etter bisonene i Białowieża-skogen. De skal ikke spise akkurat det gresset. Det skjæres for hånd i juni."}},
		words: []string{"apeach", "apple", "bison", "bringebaer", "caramel", "cherry", "citron", "flavored", "flavoured", "grapefruit", "kurant", "lemon", "lime", "mandrin", "mango", "orange", "passion", "peach", "pear", "pears", "raspberri", "raspberry", "sitron", "strawberry", "vanilia", "vanilla", "watermelon"}},
	{
		Slug: "vodka", Name: "vodka", Group: "Vodka", kinds: vodka, last: []string{""},
		Lead:  "Brennevin som skal smake minst mulig av det den er laget av.",
		Made:  "Poteter, korn eller andre råvarer gjærer og destilleres til svært høy styrke. Noen ganger filtreres det gjennom trekull. Så tilsettes vann.",
		Rules: "Minst 37,5 %, uten farge og med høyst 8 gram sukker per liter. Er den laget av noe annet enn poteter eller korn, må det stå på flasken.",
		Taste: "Nøytral og mild, så vidt med korn eller potet", Serve: "Svært kald, ren etter maten, eller i en drink",
		Terms: []Term{{"Produced from", "Laget av noe annet enn korn eller poteter."}, {"Svensk Vodka", "Råvarer og vann fra Sverige."}},
		Stories: []Story{
			{Title: "Mendelejev og 40 prosent", Source: "Physics Today", Text: "Mange forteller at kjemikeren bak periodesystemet bestemte at vodka skal være på 40 %. Doktoravhandlingen fra 1865 handler om alkohol og vann, men sier ikke noe slikt."},
			{Title: "Eva Ekeblad og potetene", Source: "Svenskt kvinnobiografiskt lexikon", Text: "I 1748 skrev Eva Ekeblad om å lage brød, stivelse og brennevin av poteter. Ekeblad får ofte æren for metoden, men den var allerede kjent i Sverige."}}},
	{
		Slug: "noytralt-brennevin", Name: "nøytralt brennevin", Group: "Vodka", kinds: []string{"vodka", "other spirit"},
		Lead:  "Brennevin uten egen smak. Det brukes gjerne til å lage noe hjemme.",
		Made:  "Sprit på minst 96 % blandes med vann. Hjemme kan det trekke med bær, sukker eller urter.",
		Rules: "I Norge er alt på 22 % eller mer brennevin, og alt som er blandet med destillert alkohol. Du kan sette smak på brennevin du har kjøpt, til eget bruk. Å lage brennevin selv er forbudt.",
		Taste: "Nøytral",
		Stories: []Story{
			{Title: "Ti tusen brennerier", Source: "Store norske leksikon", Text: "Fra 1816 kunne alle som brukte eller eide matrikulert jord i Norge, brenne selv. I 1833 var det nesten 10 000 brennerier. Så kom loven av 1848 og høyere avgifter, og i 1850 var det 40 igjen."},
			{Title: "Boka om bær og brennevin", Source: "Norges dokumentasjon av akevitt", Text: "I 1776 ga Christopher Blix Hammer ut en bok om norske akevitter, bærbrennevin og bærsaft."}},
		words: []string{"rent brennevin", "brennevin seksti", "dworek 20", "ice shot", "kodiak", "koskenkorva 21", "tiktak", "hjemmelaget"}},
}
