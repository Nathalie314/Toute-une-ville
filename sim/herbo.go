package sim

import (
	"math/rand"

	"ville/tr"
)

// L'herboristerie (14/12, après la pâtisserie) : une boutique, ses herbes qui poussent derrière,
// une caisse et sa caissière, des clients, des commandes de particuliers, des drones et des camions
// (supermarché, pizzeria, glacier). Quatre espaces, chacun avec ses ouvriers :
//
//   aromates : basilic, menthe, ciboulette, estragon, thym, laurier (vendus frais)
//   tisanes  : verveine, citronnelle, passiflore, camomille → quatre tisanes (dont une au miel de ma ferme)
//   huiles   : lavande, eucalyptus, romarin → les alambics (huiles essentielles) ; l'ensacheuse (sachets de lavande)
//   soins    : champ d'argan → presse (huile d'argan) ; souci, arnica → crème, baume ; crème de nuit, savon, coffret
//
// Le basilic part aussi à la pizzeria (chaque pizza en demande), la menthe au glacier (la glace à la menthe).

// Les produits de l'herboristerie (après les bijoux du topaze et de l'obsidienne : les numéros
// des anciens produits ne bougent pas).
const (
	Menthe = HerbFirst + iota
	Basilic
	Ciboulette
	Estragon
	Thym
	Laurier
	Verveine
	Citronnelle
	Passiflore
	Camomille
	Lavande
	Eucalyptus
	Romarin
	Argan
	Souci
	Arnica
	TisVerveine
	TisVervCitron
	TisNuitCalme
	TisCamoMiel
	HELavande
	HEEucalyptus
	HERomarin
	SachetLavande
	HuileArgan
	CremeSouci
	BaumeArnica
	CremeNuit
	SavonArgan
	Coffret
	GlaceMenthe // (le glacier)
	herbEnd
)

func init() {
	if herbEnd != TheVert {
		panic("herbo.go : NItems à mettre à jour (items.go)")
	}
	for it, v := range map[Item]ItemInfo{
		Menthe: {"Menthe", 500}, Basilic: {"Basilic", 450}, Ciboulette: {"Ciboulette", 600}, Estragon: {"Estragon", 700},
		Thym: {"Thym", 800}, Laurier: {"Laurier", 900},
		Verveine: {"Verveine", 60}, Citronnelle: {"Citronnelle", 60}, Passiflore: {"Passiflore", 80}, Camomille: {"Camomille", 70},
		Lavande: {"Lavande", 90}, Eucalyptus: {"Eucalyptus", 100}, Romarin: {"Romarin", 100},
		Argan: {"Noix d'argan", 120}, Souci: {"Fleurs de souci", 90}, Arnica: {"Fleurs d'arnica", 110},
		TisVerveine: {"Tisane de verveine", 2200}, TisVervCitron: {"Tisane verveine-citronnelle", 2600},
		TisNuitCalme: {"Tisane « Nuit calme »", 3000}, TisCamoMiel: {"Tisane camomille au miel", 3400},
		HELavande: {"Huile essentielle de lavande", 3800}, SachetLavande: {"Sachet de lavande", 4000},
		HEEucalyptus: {"Huile essentielle d'eucalyptus", 4300}, HERomarin: {"Huile essentielle de romarin", 4700},
		// (31/12, demande « adapte les prix en conséquence » : la savonnerie s'achète juste après la presse ; les prix
		// montent dans l'ordre d'achat : savon, crème au souci, baume, crème de nuit)
		HuileArgan: {"Huile d'argan", 5000}, SavonArgan: {"Savon à l'argan", 5600}, CremeNuit: {"Crème de nuit argan-lavande", 6200},
		CremeSouci: {"Crème au souci", 7000}, BaumeArnica: {"Baume à l'arnica", 7500}, Coffret: {"Coffret bien-être", 18000},
		GlaceMenthe: {"Glace à la menthe", 260},
	} {
		Items[it] = v
	}
}

// HerboSold : ce que vendent les étals de l'herboristerie (et l'espace « Herboristerie » du
// supermarché), dans l'ordre d'achat.
var HerboSold = []Item{Basilic, Menthe, Ciboulette, Estragon, Thym, Laurier, TisVerveine, TisVervCitron, TisNuitCalme, TisCamoMiel,
	HELavande, SachetLavande, HEEucalyptus, HERomarin, HuileArgan, CremeSouci, BaumeArnica, CremeNuit, SavonArgan, Coffret}

// Géométrie de l'herboristerie : chaque culture a sa colonne (champ en haut, machine au milieu,
// étal en bas) ; quelques colonnes n'ont qu'une machine (et un décor en haut).
const (
	HerbW      = 13040.0 // (31/12 : +520, les crèmes de nuit sous la lavande)
	HerbX0     = 620.0   // bord gauche du premier espace
	HerbColW   = 520.0   // d'une colonne à la suivante (après la case « Stock + » de chaque machine, une allée pour passer)
	herbZoneDX = 280.0   // l'allée entre deux espaces (l'embauche de leurs ouvriers, en haut, hors du chemin)
	HerbTop    = -420.0  // (31/12 : -260 → -420, la route du nord où arrive le camion du miel)
)

// herbCol : une colonne d'un espace (son champ, sa machine).
type herbCol struct {
	field         string // "" : pas de champ (décor)
	fieldName     string
	raw           Item
	t             float64 // pousse
	mach, machNam string  // "" : pas de machine (vendu frais)
	out           Item
	in            []Item
	mt            float64
}

// herbZoneDef : un espace et ses colonnes.
type herbZoneDef struct {
	id, name string
	cols     []herbCol
	costs    []float64
}

var herbZoneDefs = []herbZoneDef{
	{"aromates", "Aromates", []herbCol{
		{field: "basilic", fieldName: "Basilic", raw: Basilic, t: 7},
		{field: "menthe", fieldName: "Menthe", raw: Menthe, t: 7},
		{field: "ciboulette", fieldName: "Ciboulette", raw: Ciboulette, t: 8},
		{field: "estragon", fieldName: "Estragon", raw: Estragon, t: 8},
		{field: "thym", fieldName: "Thym", raw: Thym, t: 9},
		{field: "laurier", fieldName: "Laurier", raw: Laurier, t: 10},
	}, []float64{3000, 10000, 25000, 50000, 90000, 140000}},
	{"tisanes", "Tisanes", []herbCol{
		{field: "verveine", fieldName: "Verveine", raw: Verveine, t: 6, mach: "tisane_verveine", machNam: "Séchoir à verveine", out: TisVerveine, in: []Item{Verveine}, mt: 3},
		{field: "citronnelle", fieldName: "Citronnelle", raw: Citronnelle, t: 6, mach: "tisane_citron", machNam: "Mélangeur verveine-citronnelle", out: TisVervCitron, in: []Item{Verveine, Citronnelle}, mt: 3.5},
		{field: "passiflore", fieldName: "Passiflore", raw: Passiflore, t: 8, mach: "tisane_nuit", machNam: "Mélangeur « Nuit calme »", out: TisNuitCalme, in: []Item{Passiflore, Verveine}, mt: 4},
		{field: "camomille", fieldName: "Camomille", raw: Camomille, t: 7, mach: "tisane_miel", machNam: "Mélangeur camomille-miel", out: TisCamoMiel, in: []Item{Camomille, Miel}, mt: 4},
		{}, // (la palette du miel : il arrive en camion de ma ferme, il n'est pas fait ici)
	}, []float64{8000, 20000, 40000, 70000, 110000, 160000, 220000, 290000}},
	{"huiles", "Huiles essentielles", []herbCol{
		{field: "lavande", fieldName: "Lavande", raw: Lavande, t: 8, mach: "alambic_lavande", machNam: "Alambic à lavande", out: HELavande, in: []Item{Lavande}, mt: 4},
		{mach: "ensacheuse", machNam: "Ensacheuse", out: SachetLavande, in: []Item{Lavande}, mt: 3},
		// (31/12, demande : « Pour la crème de nuit, mettre la machine sous le champ de lavande (mais grisée au départ :
		// indiqué : nécessite huile d'argan). Cela libère de la place au bout » : le champ de lavande s'étend au-dessus de
		// ses trois machines — alambic, ensacheuse, crèmes de nuit)
		{mach: "creme_nuit", machNam: "Crèmes de nuit", out: CremeNuit, in: []Item{HuileArgan, Lavande}, mt: 5.5},
		{field: "eucalyptus", fieldName: "Eucalyptus", raw: Eucalyptus, t: 9, mach: "alambic_euca", machNam: "Alambic à eucalyptus", out: HEEucalyptus, in: []Item{Eucalyptus}, mt: 4.5},
		{field: "romarin", fieldName: "Romarin", raw: Romarin, t: 9, mach: "alambic_romarin", machNam: "Alambic à romarin", out: HERomarin, in: []Item{Romarin}, mt: 4.5},
	}, []float64{15000, 35000, 65000, 100000, 150000, 210000, 280000, 360000}},
	{"soins", "Soins", []herbCol{
		// (31/12, demande : « la machine créant la crème aux soucis […] Il serait plus logique qu'elle se trouve sous
		// le champ de soucis. De même pour celle créant le baume à l'arnica », puis « il faut centrer la machine à
		// faire de l'huile d'argan au centre du champ d'argan » : la machine de chaque champ au milieu de son champ,
		// l'atelier qui la suit 530 plus à droite — savonnerie, coffrets ; les crèmes de nuit sont parties sous la lavande)
		{field: "argan", fieldName: "Champ d'argan", raw: Argan, t: 10, mach: "presse_argan", machNam: "Presse à argan", out: HuileArgan, in: []Item{Argan}, mt: 4},
		{mach: "savonnerie", machNam: "Savonnerie", out: SavonArgan, in: []Item{HuileArgan}, mt: 5.5},
		{field: "souci", fieldName: "Soucis", raw: Souci, t: 8, mach: "creme_souci", machNam: "Crèmes au souci", out: CremeSouci, in: []Item{Souci, HuileArgan}, mt: 5},
		{mach: "coffret", machNam: "Atelier des coffrets", out: Coffret, in: []Item{CremeNuit, SavonArgan, HELavande}, mt: 7},
		{field: "arnica", fieldName: "Arnica", raw: Arnica, t: 9, mach: "baume_arnica", machNam: "Baumes à l'arnica", out: BaumeArnica, in: []Item{Arnica, HuileArgan}, mt: 5},
	}, []float64{25000, 50000, 90000, 140000, 200000, 270000, 350000, 440000}},
}

// herbZoneX0 : le bord gauche de l'espace n° i.
func herbZoneX0(i int) float64 {
	x := HerbX0
	for k := 0; k < i; k++ {
		x += float64(len(herbZoneDefs[k].cols))*HerbColW - 60 + herbZoneDX
	}
	return x
}

// HerbColX : le milieu de la colonne n° k de l'espace n° i.
func HerbColX(i, k int) float64 { return herbZoneX0(i) + 20 + float64(k)*HerbColW + 140 }

var herbZones = func() []*ShopZone {
	var zs []*ShopZone
	for i, z := range herbZoneDefs {
		x0 := herbZoneX0(i)
		x1 := x0 + float64(len(z.cols))*HerbColW - 60
		if z.id == "soins" {
			x1 += HerbColW // (31/12 : ses champs gardent la largeur qu'ils avaient avec les crèmes de nuit)
		}
		zs = append(zs, &ShopZone{ID: z.id, Name: z.name, X0: x0, X1: x1, RestY: 970, Costs: z.costs})
	}
	return zs
}()

// herbUnlocks : les déblocages, dans l'ordre (prix de base, avant le coefficient du lieu).
var herbUnlocks = []struct {
	id   string
	cost float64
}{
	{"menthe", 3000}, {"ciboulette", 6000}, {"verveine", 9000}, {"tisane_verveine", 12000}, {"estragon", 15000},
	{"citronnelle", 18000}, {"tisane_citron", 22000}, {"lavande", 26000}, {"alambic_lavande", 30000}, {"ensacheuse", 34000},
	{"thym", 38000}, {"passiflore", 42000}, {"tisane_nuit", 47000}, {"camomille", 52000}, {"tisane_miel", 58000},
	{"laurier", 64000}, {"eucalyptus", 70000}, {"alambic_euca", 78000}, {"romarin", 86000}, {"alambic_romarin", 95000},
	// (31/12, demande : « Si la savonnerie ne demande que de l'huile d'argan, pourquoi ne pas […] permettre son achat
	// juste après ? » : elle suit la presse à argan ; chaque place de la liste garde son prix)
	{"argan", 105000}, {"presse_argan", 115000}, {"savonnerie", 125000}, {"creme_nuit", 135000}, {"souci", 145000},
	{"creme_souci", 155000}, {"arnica", 165000}, {"baume_arnica", 175000}, {"coffret", 190000},
}

// herbHint : l'explication d'un déblocage.
var herbHint = map[string]string{
	"menthe":          "De la menthe fraîche (le glacier en fait une glace).",
	"ciboulette":      "De la ciboulette fraîche.",
	"estragon":        "De l'estragon frais.",
	"thym":            "Du thym frais.",
	"laurier":         "Des feuilles de laurier.",
	"verveine":        "La verveine ne se vend pas : elle part aux tisanes.",
	"citronnelle":     "La citronnelle ne se vend pas : elle part au mélangeur.",
	"passiflore":      "La passiflore ne se vend pas : elle part au mélangeur « Nuit calme ».",
	"camomille":       "La camomille ne se vend pas : elle part au mélangeur, avec le miel de ma ferme.",
	"lavande":         "La lavande ne se vend pas : elle part à l'alambic, à l'ensacheuse et aux crèmes de nuit.",
	"eucalyptus":      "L'eucalyptus ne se vend pas : il part à l'alambic.",
	"romarin":         "Le romarin ne se vend pas : il part à l'alambic.",
	"argan":           "Les noix d'argan ne se vendent pas : elles partent à la presse.",
	"souci":           "Les soucis ne se vendent pas : ils partent aux crèmes.",
	"arnica":          "L'arnica ne se vend pas : elle part aux baumes.",
	"tisane_verveine": "La verveine séchée devient une tisane.",
	"tisane_citron":   "Verveine + citronnelle = une tisane.",
	"tisane_nuit":     "Passiflore + verveine = la tisane « Nuit calme ».",
	"tisane_miel":     "Camomille + miel (de ma ferme, en camion) = une tisane.",
	"alambic_lavande": "La lavande distillée devient une huile essentielle.",
	"ensacheuse":      "La lavande séchée, mise en sachets.",
	"alambic_euca":    "L'eucalyptus distillé devient une huile essentielle.",
	"alambic_romarin": "Le romarin distillé devient une huile essentielle.",
	"presse_argan":    "Les noix d'argan deviennent de l'huile d'argan.",
	"creme_souci":     "Soucis + huile d'argan = une crème.",
	"baume_arnica":    "Arnica + huile d'argan = un baume.",
	"creme_nuit":      "Huile d'argan + lavande = une crème de nuit.",
	"savonnerie":      "L'huile d'argan devient du savon.",
	"coffret":         "Une crème de nuit, un savon et une huile essentielle de lavande, dans un joli coffret.",
}

func newHerbo(g *Game) *Place {
	W := HerbW
	p := &Place{ID: "herbo", Name: "L'herboristerie", W: W, H: 1800, Top: HerbTop,
		g: g, rng: rand.New(rand.NewSource(71)),
		Rep: 3, Price: 1, SellMult: 1, SpawnBase: 5, WantMax: 3, MaxCust: 14, LeaveOff: V{170, 60}, RepGain: 0.012}
	p.SpawnL = V{350, roadY + 40}
	p.SpawnR = V{W - 550, roadY + 40}
	p.Gate = V{1250, roadY + 40}
	p.Inside = V{1250, 1390}
	p.RestSpot = V{W - 400, 1440}

	shelf := func(team string, it Item, cx float64, unl string) {
		s := &Station{ID: "etal_" + itoa(int(it)), Name: "Étal : " + Items[it].Name, Kind: Shelf, Item: it, StockMax: 12, Unlock: unl, Team: team}
		s.Body = Rect{cx - 110, shelfY, 220, shelfH}
		s.Zone = Rect{cx - 118, shelfY - 95, 236, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	for i, z := range herbZoneDefs {
		nf := 0      // (les champs de l'espace, dans l'ordre)
		lastX := 0.0 // (soins : le milieu de la dernière machine)
		for k, c := range z.cols {
			cx := HerbColX(i, k)
			if z.id == "soins" && c.field == "" {
				cx = lastX + 530
			}
			if c.field != "" {
				// un champ de trois colonnes et cinq rangées (les herbes poussent serrées)
				cols := 3
				fw := 40 + 80*float64(cols)
				fx := cx - fw/2
				if z.id == "soins" { // (ses trois champs se partagent tout le haut de l'espace : ils sont plus grands)
					x0, x1 := herbZoneX0(i), herbZoneX0(i)+float64(len(z.cols)+1)*HerbColW-60
					fw = (x1 - x0 - 40 - 2*160) / 3
					fx = x0 + 20 + float64(nf)*(fw+160)
					cols = int((fw - 40) / 80)
					fx += (fw - 40 - 80*float64(cols)) / 2 // (les rangées, centrées)
					fw = 40 + 80*float64(cols)
				}
				if z.id == "soins" {
					cx = fx + fw/2 // (sa machine, au milieu du champ)
					if c.field == "argan" {
						cx -= 265 // (31/12, demande : la presse et la savonnerie, ensemble bien centrées sous le champ d'argan)
					}
				}
				sp := 80.0                // (d'une colonne de plantes à la suivante)
				if c.field == "lavande" { // (au-dessus de ses trois machines : dix colonnes plus espacées, centrées)
					a, b := HerbColX(i, 0)-130, HerbColX(i, 2)+130
					cols, sp = 10, 124
					fw = 40 + sp*float64(cols)
					fx = (a+b)/2 - fw/2
				}
				s := &Station{ID: c.field, Name: c.fieldName, Kind: Field, Item: c.raw, Time: c.t, Unlock: c.field, Team: z.id}
				s.Body = Rect{fx, fieldY - 180, fw, fieldH + 180}
				s.Zone = s.Body
				for kk, r := range []int{2, 1, 0, -1, -2} {
					for j := 0; j < cols; j++ {
						cc := j
						if kk%2 == 1 {
							cc = cols - 1 - j
						}
						s.Slots = append(s.Slots, V{fx + 20 + sp/2 + float64(cc)*sp, fieldY + 60 + float64(r)*90})
					}
				}
				s.Plants = []Plant{{P: s.Slots[0], G: 1}}
				if c.field == "lavande" {
					s.Shared = true // (les crèmes de nuit, dans l'espace des soins, en prennent aussi)
				}
				p.Stations = append(p.Stations, s)
				nf++
				if c.mach == "" {
					shelf(z.id, c.raw, cx, c.field) // (vendu frais)
				}
			}
			lastX = cx
			if c.mach != "" {
				m := &Station{ID: c.mach, Name: c.machNam, Kind: Machine, Item: c.out, Inputs: c.in, Time: c.mt, PileMax: 12, BufMax: 10, Unlock: c.mach, Team: z.id}
				m.Body = Rect{cx - 130, bldY, 260, bldH}
				m.Zone = Rect{cx - 140, bldY + bldH + 18, 130, 90}
				m.OutZone = Rect{cx + 10, bldY + bldH + 18, 130, 90}
				if c.mach == "presse_argan" || c.mach == "creme_nuit" {
					m.Shared = true // (l'huile part aux crèmes de nuit, sous la lavande ; les crèmes, aux coffrets des soins)
				}
				if c.mach == "presse_argan" {
					m.Yield = 3 // (une presse pour cinq : la boutique, les crèmes, les baumes, le savon)
				}
				if c.mach == "alambic_lavande" {
					m.Shared = true // (l'atelier des coffrets, dans l'espace des soins, s'y sert)
				}
				p.Stations = append(p.Stations, m)
				shelf(z.id, c.out, cx, c.mach)
			}
		}
	}
	// le miel de ma ferme : sa palette (les ouvriers des tisanes s'y servent)
	{
		hx := HerbColX(1, 4)
		s := &Station{ID: "palette_" + itoa(int(Miel)), Name: "Palette : " + Items[Miel].Name, Kind: Pallet, Item: Miel, PileMax: 40, Unlock: "tisane_miel", Team: "tisanes"}
		s.Body = Rect{hx - 80, bldY + 40, 160, 90}
		s.Zone = Rect{hx - 85, bldY + 148, 170, 90}
		p.Stations = append(p.Stations, s)
	}

	// (15/12) les réserves de passiflore et de verveine pour la pharmacie : ses drones les portent au quai
	// « → pharmacie » (aucun client ne s'y sert ; elles ne servent qu'une fois la pharmacie achetée)
	// (31/12, demande : le « frigo » de passiflore apparaissait avant l'achat de la passiflore : chaque réserve
	// n'apparaît qu'avec son champ)
	// (31/12, demande : « C'est dommage que les produits ne soient pas amenés à la clinique par la voie classique
	// (drone et camion) » : une troisième réserve, la camomille de la clinique vétérinaire)
	for j, it := range []Item{Passiflore, Verveine, Camomille} {
		cx := HerbColX(1, 4) - 200 + 200*float64(j)
		id, name := "reserve_pharma_"+itoa(int(it)), tr.F("Réserve : {plante} (pharmacie)", "plante", Items[it].Name)
		if it == Camomille {
			id, name = "reserve_veto_"+itoa(int(it)), tr.F("Réserve : {plante} (clinique vétérinaire)", "plante", Items[it].Name)
		}
		s := &Station{ID: id, Name: name, Kind: Shelf, Item: it,
			StockMax: 30, NoSale: true, Team: "tisanes", Unlock: []string{"passiflore", "verveine", "camomille"}[j]}
		s.Body = Rect{cx - 88, shelfY, 176, shelfH}
		s.Zone = Rect{cx - 94, shelfY - 95, 188, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
	}
	reg := &Station{ID: "caisse", Name: "Caisse", Kind: Register, HireKey: "caissiere", QueueDown: 5}
	reg.Body = Rect{180, shelfY, 210, shelfH}
	reg.Spot = V{285, shelfY - 40}
	reg.Zone = Rect{200, shelfY - 100, 170, 96}
	reg.QueueHead = V{285, shelfY + shelfH + 40}
	p.Stations = append(p.Stations, reg)
	trash := &Station{ID: "poubelle", Name: "Compost", Kind: Trash}
	trash.Body = Rect{W - 150, 925, 84, 76}
	trash.Zone = Rect{W - 170, 880, 124, 150}
	p.Stations = append(p.Stations, trash)
	// les quais, au bord de la route : le supermarché, la pizzeria (le basilic), le glacier (la menthe)
	// (25/12 : plus de quai du supermarché : ses plantes ne s'y vendent plus ; la place reste vide)
	// (31/12, demande : « pourquoi le quai du camion vers le glacier est-il aussi loin de l'étal de menthe ? » : chaque
	// quai sous l'étal (ou la réserve) de ce qu'il emporte ; l'entrée des clients, vers x = 1250, reste libre)
	p.dock("quai_pizzeria", "pizzeria", 540)  // (le basilic)
	p.dock("quai_sauciere", "sauciere", 1060) // (25/12 : le basilic, la ciboulette et l'estragon de la Saucière)
	p.dock("quai_italien", "italien", 800)    // (30/12 : le basilic du restaurant italien)
	p.dock("quai_glace", "glacier", 1400)     // (la menthe)
	p.dock("quai_palais", "palais", 1660)     // (17/12 : la menthe des chewing-gums)
	p.Station("quai_palais").Only = []Item{Menthe}
	// (29/12, une testeuse : « pour ceux à l'eucalyptus il n'y a pas de drone de prévu » : l'eucalyptus part tout entier
	// à l'alambic, il n'avait ni étal ni réserve. Sa réserve, juste après l'étal de son huile, et son quai du Palais
	// dessous : le quai de la menthe est à l'autre bout, un drone y mettait plus de quatre minutes aller-retour.)
	if hs := p.Station("etal_" + itoa(int(HEEucalyptus))); hs != nil {
		cx := hs.Body.X + hs.Body.W + 150
		s := &Station{ID: "reserve_palais_" + itoa(int(Eucalyptus)), Name: tr.F("Réserve : {plante} (Palais des Douceurs)", "plante", Items[Eucalyptus].Name),
			Kind: Shelf, Item: Eucalyptus, StockMax: 30, NoSale: true, Team: hs.Team, Unlock: "eucalyptus"}
		s.Body = Rect{cx - 88, shelfY, 176, shelfH}
		s.Zone = Rect{cx - 94, shelfY - 95, 188, 92}
		s.Spot = V{cx, shelfY + shelfH + 38}
		p.Stations = append(p.Stations, s)
		p.dock("quai_palais_euca", "palais", cx-115)
		p.Station("quai_palais_euca").Only = []Item{Eucalyptus}
	}
	p.dock("quai_pharma", "pharma", HerbColX(1, 4)-215)     // (15/12 : la passiflore et la verveine de la pharmacie, sous leurs réserves)
	p.dock("quai_parfum", "parfumerie", HerbColX(2, 0)-115) // (19/12 : l'huile essentielle de lavande de la parfumerie)
	// (31/12 : la clinique vétérinaire — thym, camomille, huiles de lavande et d'eucalyptus, savon, crème au souci,
	// baume à l'arnica — entre les huiles et les soins, au milieu de ce qu'il emporte)
	p.dock("quai_veto", "veto", herbZoneX0(3)-herbZoneDX/2-115)
	cmd := &Station{ID: "commande", Name: "Commandes", Kind: OrderBox, Built: true}
	p.Stations = append(p.Stations, cmd)

	// --- déblocages, dans l'ordre (le basilic est offert avec la boutique)
	for _, u := range herbUnlocks {
		var at Rect
		name := ""
		for _, s := range p.Stations {
			if s.Unlock == u.id && (s.Kind == Field || s.Kind == Machine) {
				c := s.Body.C()
				name = s.Name
				at = Rect{c.X - 90, c.Y - 65, 180, 130}
				if s.Kind == Field {
					at = Rect{c.X - 90, s.Body.Y + s.Body.H - 140, 180, 130}
				}
				break
			}
		}
		ul := &Unlock{ID: u.id, Name: name, Cost: u.cost, Zone: at, Hint: herbHint[u.id]}
		if u.id == "creme_nuit" { // (grisée sous la lavande tant qu'il n'y a pas d'huile d'argan)
			ul.Requires = func() bool { return p.builtOrUnlocked("presse_argan") }
			ul.Locked = "Nécessite l'huile d'argan"
		}
		p.Unlocks = append(p.Unlocks, ul)
	}
	for _, s := range p.Stations {
		if s.Unlock == "basilic" {
			s.Unlock = ""
		}
		if s.Unlock == "" {
			s.Built = true
		}
	}

	// --- améliorations
	k := p.key
	p.ups = []*Upgrade{
		{Key: k("caissiere"), Name: "Caissière", Max: 1, Costs: []float64{2500}, Desc: func(int) string { return "Elle encaisse les clients à ta place." }},
		{Key: k("etals"), Name: "Étals plus grands", Max: 6, Base: 3000, Mult: 2.3, Desc: func(l int) string { return "Chaque étal contient " + itoa(shelfN(12, l)) + " produits." }},
	}
	shelvesTo100(p.ups[1])
	p.ups = append(p.ups, p.teamUpgrades("Ouvrier", "Il ne travaille que dans son espace : champs, machines et étals.")...)
	p.ups = append(p.ups, p.droneUpgrades(2)...)
	p.Spots = append(p.Spots,
		&Spot{ID: "caissiere", Label: "Caissière", Zone: Rect{40, 960, 145, 130}, Done: func(int) string { return "Caissière embauchée !" }},
		&Spot{ID: "etals", Label: "Étals +", Zone: Rect{40, 1105, 130, 120}, Done: func(l int) string { return "Étals agrandis : niveau " + itoa(l) + " !" }})
	for _, st := range p.Stations {
		if st.Kind == Shelf {
			it := st.Item
			p.Spots = append(p.Spots, &Spot{ID: droneKey(it), Label: "Drone", Shelf: st, Zone: st.DronePad(),
				Done: func(int) string { return "Drone acheté pour l'étal « " + Items[it].Name + " » !" }})
		}
	}
	// les ouvriers s'embauchent dans l'allée à gauche de leur espace, à hauteur des champs (hors des chemins)
	for _, z := range herbZones {
		z := z
		ax := z.X0 - herbZoneDX/2
		p.Spots = append(p.Spots, &Spot{ID: teamKey(z.ID), Label: "Ouvrier " + z.Name, Team: z.ID, Zone: Rect{ax - 110, 200, 220, 110},
			Done: func(l int) string { return "Ouvrier (" + z.Name + ") +1 !" }})
	}
	p.setupYard(-620)
	p.setupParking()
	p.spawnT = 0.5
	return p
}

// HerboShowcase : une herboristerie toute équipée (captures d'écran) ; n = 2 : tout juste achetée.
func (g *Game) HerboShowcase(n int) {
	p := g.Place("herbo")
	p.Owned = true
	if n == 2 {
		return
	}
	for _, u := range p.Unlocks {
		p.complete(u)
	}
	for _, z := range herbZones {
		g.Levels[p.key(teamKey(z.ID))] = z.Max()
	}
	g.Levels[p.key("caissiere")] = 1
	for _, it := range HerboSold {
		g.Levels[p.key(droneKey(it))] = 1
	}
	for _, s := range p.Stations {
		if s.Kind == Field {
			s.Plants = nil
			for k, sl := range s.Slots {
				s.Plants = append(s.Plants, Plant{P: sl, G: float64(k%4) / 3})
			}
		}
	}
	p.pallet(Miel).Pile = 30
	p.syncStaff()
}
