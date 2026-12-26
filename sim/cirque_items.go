package sim

// (31/12) LE CIRQUE : ce que ses artistes usent, fabriqué ailleurs en ville et apporté par son camion.
const (
	// les costumes (la haute couture de la Maison de la Mode)
	CostClown = CirqFirst + iota
	CostArlequin
	Justaucorps
	JustauPaillettes
	HabitMagicien
	TenueFeu
	// le maquillage (la parfumerie)
	FardBlanc
	FardRouge
	FardPaillete
	FondTeint
	// les accessoires (l'atelier du bricolage : cinq seulement, il était au bout de sa norme de prix)
	Massues
	Monocycle
	BarreTrapeze
	BoiteMagique
	Torches
	cirqEnd
)

// CirqCostumes, CirqFards, CirqAccs : dans l'ordre de leurs machines.
var (
	CirqCostumes = []Item{CostClown, CostArlequin, Justaucorps, JustauPaillettes, HabitMagicien, TenueFeu}
	CirqFards    = []Item{FardBlanc, FardRouge, FardPaillete, FondTeint}
	CirqAccs     = []Item{Massues, Monocycle, BarreTrapeze, BoiteMagique, Torches}
)

func init() {
	if cirqEnd != SauceFirst {
		panic("cirque_items.go : NItems à mettre à jour (items.go)")
	}
}
