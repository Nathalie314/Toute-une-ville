package sim

// LE SAPOTILLIER (17/12, demande). Un arbre de la ferme exotique (la 8e colonne, après l'oranger) :
// il donne des sapotilles (un fruit brun au goût de caramel et de poire, qu'on vend sur un étal) et,
// dès que le Palais des Douceurs est acheté, de la sève : les ouvriers des fruits la rangent dans la
// réserve de sève, un drone la porte au bateau du palais. Au palais, le four à chiclé la cuit : le
// chiclé est la base des chewing-gums (une nouvelle zone, 14 parfums). La sapotille part aussi à la
// crèmerie (milk-shake), à la pâtisserie (tarte) et au glacier (glace).

const (
	Sapotille = SapoFirst + iota
	SeveSapo
	Chicle
	// les chewing-gums du palais
	CGNature
	CGMenthe
	CGFraise
	CGCitron
	CGCerise
	CGPomme
	CGEucalyptus
	CGCannelle
	CGOrange
	CGMielCitron
	CGMangue
	CGAnanas
	CGCafe
	CGTutti
	// les milk-shakes de la crèmerie
	MSFraise
	MSCerise
	MSMiel
	MSVanille
	MSChocolat
	MSBanane
	MSCafe
	MSMangue
	MSCoco
	MSSapotille
	MSCaramel
	MSNoisette
	// la pâtisserie, le glacier
	TarteSapotille
	GlaceSapotille
	sapoEnd
)

// SeveTime : un sapotillier adulte donne une sève toutes les SeveTime secondes (8 arbres : 8 fois plus vite).
const SeveTime = 30.0

// seveTime : le temps d'une sève, selon les sapotilliers adultes.
func (p *Place) seveTime() float64 {
	n := 0
	if s := p.Station("sapotillier"); s != nil && s.Built {
		for _, pl := range s.Plants {
			if pl.Young <= 0 {
				n++
			}
		}
	}
	if n == 0 {
		return 1e9 // (pas encore d'arbre adulte : pas de sève)
	}
	return SeveTime / float64(n)
}

// ChewingGums, MilkShakes : dans l'ordre des déblocages.
var (
	ChewingGums = []Item{CGNature, CGMenthe, CGFraise, CGCitron, CGCerise, CGPomme, CGEucalyptus, CGCannelle, CGOrange, CGMielCitron, CGMangue, CGAnanas, CGCafe, CGTutti}
	MilkShakes  = []Item{MSFraise, MSCerise, MSMure, MSMiel, MSVanille, MSChocolat, MSBanane, MSCafe, MSMangue, MSCoco, MSSapotille, MSCaramel, MSNoisette} // (19/12, demande : la mûre avant le miel, comme à ma ferme)
)

func init() {
	if sapoEnd != MureFirst {
		panic("sapotille.go : MureFirst à mettre à jour (items.go)")
	}
	Items[Sapotille] = ItemInfo{"Sapotilles", 90}
	Items[SeveSapo] = ItemInfo{"Sève de sapotillier", 60}
	Items[Chicle] = ItemInfo{"Chiclé", 400000}
	for i, n := range []string{"Chewing-gum nature", "Chewing-gum à la menthe", "Chewing-gum à la fraise", "Chewing-gum au citron",
		"Chewing-gum à la cerise", "Chewing-gum à la pomme verte", "Chewing-gum à l'eucalyptus", "Chewing-gum à la cannelle",
		"Chewing-gum à l'orange", "Chewing-gum miel-citron", "Chewing-gum à la mangue", "Chewing-gum à l'ananas",
		"Chewing-gum au café", "Chewing-gum tutti frutti"} {
		pr := 3100000 + 100000*float64(i)
		if i == len(ChewingGums)-1 {
			pr = 4500000
		}
		Items[ChewingGums[i]] = ItemInfo{n, pr}
	}
	for i, n := range []string{"Milk-shake à la fraise", "Milk-shake à la cerise", "Milk-shake à la mûre", "Milk-shake au miel", "Milk-shake à la vanille",
		"Milk-shake au chocolat", "Milk-shake à la banane", "Milk-shake au café", "Milk-shake à la mangue",
		"Milk-shake à la noix de coco", "Milk-shake à la sapotille", "Milk-shake caramel au beurre salé", "Milk-shake à la noisette"} {
		Items[MilkShakes[i]] = ItemInfo{n, 95 + 5*float64(i)}
	}
	Items[TarteSapotille] = ItemInfo{"Tarte à la sapotille", 2800}
	Items[GlaceSapotille] = ItemInfo{"Glace à la sapotille", 290}
}
