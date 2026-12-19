package sim

// LE MÛRIER (18/12, demande). Le 7e arbre du verger de ma ferme, après les fleurs : ses mûres se vendent
// telles quelles (son étal, le rayon Fruits du supermarché) et partent à la crèmerie (milk-shake), au glacier
// (glace), à la pâtisserie (tarte) et au Palais des Douceurs (confiture). Plus tard, quand La Filature
// existera, ses feuilles nourriront les vers à soie (une seconde sortie, comme la sève du sapotillier).

const (
	Mure = MureFirst + iota
	MSMure
	GlaceMure
	TarteMures
	ConfMure
	mureEnd
)

func init() {
	if mureEnd != FleurFirst {
		panic("mure.go : FleurFirst à mettre à jour (items.go)")
	}
	Items[Mure] = ItemInfo{"Mûres", 60}
	Items[GlaceMure] = ItemInfo{"Glace à la mûre", 300}
	Items[TarteMures] = ItemInfo{"Tarte aux mûres", 2900}
}
