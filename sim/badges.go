package sim

import "strings"

// Badges : de petits trophées, exposés au musée (28/12) : chacun fait monter les gains de son lieu (sim/musee.go).

type Badge struct {
	ID, Place, Name, Desc string
	Icon                  int // indice d'icône (voir l'affichage)
	Check                 func(g *Game) bool
}

// icônes possibles
const (
	IconStar = iota
	IconWheat
	IconCorn
	IconVeg
	IconFlower
	IconCane
	IconMill
	IconBread
	IconEgg
	IconMilk
	IconHoney
	IconCake
	IconWorker
	IconCashier
	IconCoin
	IconHeart
	IconClock
	IconShirt
	IconMoon
	IconBag
	IconSign
	IconBio
	IconFarm
	IconCart
	IconCheese
	IconSausage
	IconFruit
	IconChoco
	IconIce
	IconTruck
)

func (g *Game) made(it Item) {
	if g.Stats.Made == nil {
		g.Stats.Made = map[string]int{}
	}
	g.Stats.Made[Items[it].Name]++
}

func (g *Game) farm() *Place { return g.Place("ferme") }
func (g *Game) sup() *Place  { return g.Place("super") }

// rayons : nombre de rayons ouverts.
func (p *Place) rayons() int {
	n := 0
	for _, s := range p.Stations {
		if s.Kind == Shelf && s.Built {
			n++
		}
	}
	return n
}

func fieldFull(id string) func(g *Game) bool {
	return func(g *Game) bool {
		s := g.farm().Station(id)
		return s.Built && len(s.Plants) >= len(s.Slots)
	}
}

func columnsBuilt(ids []string) func(g *Game) bool {
	return func(g *Game) bool {
		for _, id := range ids {
			if !g.farm().Station(id).Built {
				return false
			}
		}
		return true
	}
}

func allFull(ids []string) func(g *Game) bool {
	return func(g *Game) bool {
		for _, id := range ids {
			if !fieldFull(id)(g) {
				return false
			}
		}
		return true
	}
}

func stationMax(id string) func(g *Game) bool {
	return func(g *Game) bool {
		p := g.farm()
		s := p.Station(id)
		return s.Built && g.Levels[p.key(id+"_stock")] >= p.StockUpgrade(s).Max // (plus de niveaux : le stock)
	}
}

func lvl(key string, n int) func(g *Game) bool {
	return func(g *Game) bool { return g.Levels[key] >= n }
}

func built(id string) func(g *Game) bool {
	return func(g *Game) bool { return g.farm().Station(id).Built }
}

var Badges = []Badge{
	// --- la ferme
	{ID: "f_recolte", Place: "ferme", Name: "Première récolte", Desc: "Récolter quelque chose.", Icon: IconWheat,
		Check: func(g *Game) bool { return g.Stats.Harvested >= 1 }},
	{ID: "f_client", Place: "ferme", Name: "Premier client", Desc: "Encaisser un client.", Icon: IconCoin,
		Check: func(g *Game) bool { return g.farm().Served >= 1 }},
	{ID: "f_ble", Place: "ferme", Name: "Champ de blé complet", Desc: "Planter les 66 pousses de blé.", Icon: IconWheat, Check: fieldFull("ble")},
	{ID: "f_mais", Place: "ferme", Name: "Champ de maïs complet", Desc: "Planter les 30 pousses de maïs.", Icon: IconCorn, Check: fieldFull("mais")},
	{ID: "f_serre", Place: "ferme", Name: "Main verte", Desc: "Ouvrir les 7 colonnes de la serre.", Icon: IconVeg, Check: columnsBuilt(SerreIDs)},
	{ID: "f_serre_pleine", Place: "ferme", Name: "Serre pleine", Desc: "Acheter les 8 cases de chaque légume de la serre.", Icon: IconVeg, Check: allFull(SerreIDs)},
	{ID: "f_replante", Place: "ferme", Name: "Jardinier", Desc: "Ouvrir les six colonnes de la serre.", Icon: IconVeg,
		Check: func(g *Game) bool { return g.Stats.Replanted >= 100 || g.farm().columnsBuiltOf("serre") >= 6 }},
	{ID: "f_verger_plein", Place: "ferme", Name: "Verger plein", Desc: "Acheter les 8 cases de chaque arbre du verger.", Icon: IconFruit, Check: allFull(VergerIDs)},
	{ID: "f_fleurs", Place: "ferme", Name: "Mer de fleurs", Desc: "Planter les 9 pousses de fleurs.", Icon: IconFlower, Check: fieldFull("fleurs")},
	{ID: "f_caissiere", Place: "ferme", Name: "Patron", Desc: "Embaucher une caissière.", Icon: IconCashier, Check: lvl("ferme.caissiere", 1)},
	{ID: "f_ouvrier", Place: "ferme", Name: "Premier ouvrier", Desc: "Embaucher un ouvrier agricole.", Icon: IconWorker, Check: lvl("ferme.ouvriers", 1)},
	{ID: "f_equipe", Place: "ferme", Name: "Équipe au complet", Desc: "Embaucher tous les ouvriers de la ferme.", Icon: IconWorker, Check: lvl("ferme.ouvriers", len(HireOrder))},
	{ID: "f_moulin", Place: "ferme", Name: "Moulin à fond", Desc: "Agrandir au maximum le stock du moulin.", Icon: IconMill, Check: stationMax("moulin")},
	{ID: "f_moulin_mais", Place: "ferme", Name: "Farine dorée", Desc: "Agrandir au maximum le stock du moulin à maïs.", Icon: IconCorn, Check: stationMax("moulin_mais")},
	{ID: "f_chevre", Place: "ferme", Name: "Chevrier", Desc: "Agrandir au maximum le stock de la chèvrerie.", Icon: IconMilk, Check: stationMax("chevrerie")},
	{ID: "f_verger", Place: "ferme", Name: "Verger en fleurs", Desc: "Planter les 7 arbres du verger.", Icon: IconFruit, Check: columnsBuilt(VergerIDs)},
	{ID: "f_poules", Place: "ferme", Name: "Poules en forme", Desc: "Agrandir au maximum le stock du poulailler.", Icon: IconEgg, Check: stationMax("poulailler")},
	{ID: "f_etable", Place: "ferme", Name: "Vaches heureuses", Desc: "Agrandir au maximum le stock de l'étable.", Icon: IconMilk, Check: stationMax("etable")},
	{ID: "f_ruche", Place: "ferme", Name: "Reine des abeilles", Desc: "Agrandir au maximum le stock des ruches.", Icon: IconHoney, Check: stationMax("ruche")},
	{ID: "f_brebis", Place: "ferme", Name: "Berger", Desc: "Agrandir au maximum le stock de la bergerie.", Icon: IconMilk, Check: stationMax("bergerie")},
	{ID: "f_pancarte", Place: "ferme", Name: "Bien en vue", Desc: "50 points de collégiens placés à la ferme.", Icon: IconSign, Check: func(g *Game) bool {
		return g.Levels["ferme.pts_marketing"]+g.Levels["ferme.pts_panier"]+g.Levels["ferme.pts_fidele"]+g.Levels["ferme.pts_reclame"] >= 50
	}},
	{ID: "f_bio", Place: "ferme", Name: "Bons comptes", Desc: "Placer 70 points de comptable à la ferme.", Icon: IconBio, Check: lvl("ferme.pts_comptable", 70)},
	{ID: "f_tout", Place: "ferme", Name: "La ferme idéale", Desc: "Construire tous les bâtiments et champs de la ferme.", Icon: IconFarm,
		Check: func(g *Game) bool {
			for _, u := range g.farm().Unlocks {
				if !u.Done {
					return false
				}
			}
			return true
		}},
	{ID: "f_rep", Place: "ferme", Name: "Cinq étoiles", Desc: "Atteindre 5 étoiles de réputation à la ferme.", Icon: IconStar,
		Check: func(g *Game) bool { return g.farm().Rep >= 4.95 }},
	{ID: "f_100", Place: "ferme", Name: "Habitués", Desc: "Servir 100 clients.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.farm().Served >= 100 }},
	{ID: "f_1000", Place: "ferme", Name: "Toute la région", Desc: "Servir 1 000 clients.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.farm().Served >= 1000 }},
	{ID: "f_10000", Place: "ferme", Name: "Célèbre", Desc: "Servir 10 000 clients.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.farm().Served >= 10000 }},

	// --- la boulangerie
	{ID: "b_ouvert", Place: "boulangerie", Name: "Bonjour, boulanger !", Desc: "Acheter la boulangerie.", Icon: IconBread,
		Check: func(g *Game) bool { return g.Place("boulangerie").Owned }},
	{ID: "b_baguettes", Place: "boulangerie", Name: "Cent baguettes", Desc: "Cuire 100 baguettes.", Icon: IconBread,
		Check: func(g *Game) bool { return g.Stats.Made["Baguette"] >= 100 }},
	{ID: "b_croissant", Place: "boulangerie", Name: "Pur beurre", Desc: "Faire un croissant.", Icon: IconBread,
		Check: func(g *Game) bool { return g.Stats.Made["Croissant"] >= 1 }},
	{ID: "b_recettes", Place: "boulangerie", Name: "Toutes les recettes", Desc: "Construire tous les fours.", Icon: IconStar,
		Check: func(g *Game) bool { return allBuilt(g.Place("boulangerie")) }},
	{ID: "b_equipe", Place: "boulangerie", Name: "Brigade complète", Desc: "Embaucher tous les boulangers.", Icon: IconWorker,
		Check: func(g *Game) bool { return staffFull(g.Place("boulangerie")) }},
	{ID: "b_1000", Place: "boulangerie", Name: "Le pain du quartier", Desc: "Servir 1 000 clients à la boulangerie.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Place("boulangerie").Served >= 1000 }},
	{ID: "b_rep", Place: "boulangerie", Name: "Meilleur ouvrier", Desc: "Atteindre 5 étoiles à la boulangerie.", Icon: IconStar,
		Check: func(g *Game) bool { p := g.Place("boulangerie"); return p.Owned && p.Rep >= 4.95 }},

	// --- la crèmerie
	{ID: "c_ouvert", Place: "cremerie", Name: "Crème fraîche", Desc: "Acheter la crèmerie.", Icon: IconMilk,
		Check: func(g *Game) bool { return g.Place("cremerie").Owned }},
	{ID: "c_beurre", Place: "cremerie", Name: "Comme du beurre", Desc: "Faire 100 plaquettes de beurre.", Icon: IconMilk,
		Check: func(g *Game) bool { return g.Stats.Made["Beurre"] >= 100 }},
	{ID: "c_fromages", Place: "cremerie", Name: "Plateau de fromages", Desc: "Faire un fromage de vache, de chèvre et de brebis.", Icon: IconCheese,
		Check: func(g *Game) bool {
			return g.Stats.Made["Fromage de vache"] >= 1 && g.Stats.Made["Fromage de chèvre"] >= 1 && g.Stats.Made["Fromage de brebis"] >= 1
		}},
	{ID: "c_recettes", Place: "cremerie", Name: "Toute la crèmerie", Desc: "Construire toutes les machines de la crèmerie.", Icon: IconStar,
		Check: func(g *Game) bool { return allBuilt(g.Place("cremerie")) }},
	{ID: "c_milkshakes", Place: "cremerie", Name: "Paille rayée", Desc: "Faire au moins une fois chacun des 13 milk-shakes.", Icon: IconMilk, // (17/12)
		Check: func(g *Game) bool { return allMade(g, MilkShakes) }},
	{ID: "c_1000", Place: "cremerie", Name: "Bon appétit", Desc: "Servir 1 000 clients à la crèmerie.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Place("cremerie").Served >= 1000 }},
	{ID: "c_rep", Place: "cremerie", Name: "Crème de la crème", Desc: "Atteindre 5 étoiles à la crèmerie.", Icon: IconStar,
		Check: func(g *Game) bool { p := g.Place("cremerie"); return p.Owned && p.Rep >= 4.95 }},

	// --- le glacier
	{ID: "i_ouvert", Place: "glacier", Name: "Il fait chaud !", Desc: "Acheter le glacier.", Icon: IconIce,
		Check: func(g *Game) bool { return g.Place("glacier").Owned }},
	{ID: "i_vanille", Place: "glacier", Name: "Cent boules", Desc: "Faire 100 glaces à la vanille.", Icon: IconIce,
		Check: func(g *Game) bool {
			return g.Stats.Made["Glace à la vanille"]+g.Stats.Made["Glace nature"]+g.Stats.Made["Glace vanille"] >= 100
		}},
	{ID: "i_choco", Place: "glacier", Name: "Gourmandise", Desc: "Faire une glace au chocolat.", Icon: IconChoco,
		Check: func(g *Game) bool { return g.Stats.Made["Glace au chocolat"] >= 1 }},
	{ID: "i_recettes", Place: "glacier", Name: "Tous les parfums", Desc: "Construire toutes les fabriques du glacier.", Icon: IconStar,
		Check: func(g *Game) bool { return allBuilt(g.Place("glacier")) }},
	{ID: "i_1000", Place: "glacier", Name: "File d'attente", Desc: "Servir 1 000 clients au glacier.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Place("glacier").Served >= 1000 }},
	{ID: "i_rep", Place: "glacier", Name: "Glacier étoilé", Desc: "Atteindre 5 étoiles au glacier.", Icon: IconStar,
		Check: func(g *Game) bool { p := g.Place("glacier"); return p.Owned && p.Rep >= 4.95 }},

	// --- le supermarché
	{ID: "s_ouvert", Place: "super", Name: "Grande ouverture", Desc: "Acheter le supermarché.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().Owned }},
	{ID: "s_camion", Place: "super", Name: "Première livraison", Desc: "Le camion apporte des produits de la ferme.", Icon: IconTruck,
		Check: func(g *Game) bool { return g.Stats.Delivered >= 1 }},
	{ID: "s_client", Place: "super", Name: "Premier caddie", Desc: "Encaisser un client au supermarché.", Icon: IconCoin,
		Check: func(g *Game) bool { return g.sup().Served >= 1 }},
	{ID: "s_5rayons", Place: "super", Name: "Bien achalandé", Desc: "Ouvrir 5 rayons.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().rayons() >= 5 }},
	{ID: "s_rayons", Place: "super", Name: "Tout le catalogue", Desc: "Ouvrir tous les rayons.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().rayons() >= len(superOrder) }},
	{ID: "s_caisses", Place: "super", Name: "Douze caisses", Desc: "Ouvrir les 12 caisses.", Icon: IconCashier,
		Check: func(g *Game) bool { return len(g.sup().Registers()) >= SuperRegs }},
	{ID: "s_caissieres", Place: "super", Name: "Pas d'attente", Desc: "Une caissière à chaque caisse.", Icon: IconCashier,
		Check: func(g *Game) bool {
			for i := 1; i <= SuperRegs; i++ {
				k := "super.caissiere"
				if i > 1 {
					k += itoa(i)
				}
				if g.Levels[k] == 0 {
					return false
				}
			}
			return true
		}},
	{ID: "s_equipe", Place: "super", Name: "Équipe de choc", Desc: "Embaucher 4 magasiniers dans un espace.", Icon: IconWorker,
		Check: func(g *Game) bool {
			for _, z := range SuperZones {
				if g.Levels["super."+teamKey(z.ID)] >= superStaff {
					return true
				}
			}
			return false
		}},
	{ID: "s_parking", Place: "super", Name: "Parking géant", Desc: "300 places de parking.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().ParkTotal() >= 300 }},
	{ID: "s_caddies", Place: "super", Name: "Armée de caddies", Desc: "300 caddies.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().CartsTotal() >= 300 }},
	// (27/12, elle : « Le badge "Parking géant" au supermarché demande 300 places de parking. Or le maximum est de 500 et
	// aucun badge ne récompense ça » ; « pareil pour armée de caddies » ; « Ajouter deux badges ») : le maximum, 500.
	{ID: "s_parking500", Place: "super", Name: "Parking sans fin", Desc: "500 places de parking.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().ParkTotal() >= SuperMaxPark }},
	{ID: "s_caddies500", Place: "super", Name: "Marée de caddies", Desc: "500 caddies.", Icon: IconCart,
		Check: func(g *Game) bool { return g.sup().CartsTotal() >= SuperMaxPark }},
	{ID: "s_1000", Place: "super", Name: "Hypermarché", Desc: "Servir 1 000 clients au supermarché.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.sup().Served >= 1000 }},
	{ID: "s_10000", Place: "super", Name: "Le rendez-vous de la ville", Desc: "Servir 10 000 clients au supermarché.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.sup().Served >= 10000 }},
	{ID: "s_rep", Place: "super", Name: "Cinq étoiles en rayon", Desc: "Atteindre 5 étoiles au supermarché.", Icon: IconStar,
		Check: func(g *Game) bool { return g.sup().Owned && g.sup().Rep >= 4.95 }},
	{ID: "s_fidelite", Place: "super", Name: "Clients fidèles", Desc: "Placer 100 points « Clients fidèles » au supermarché.", Icon: IconBio, Check: lvl("super.pts_fidele", 100)},

	// --- Clairbourg (général)
	{ID: "g_camion", Place: "ville", Name: "Poids lourd", Desc: "100 points de mécaniciens dans un même lieu.", Icon: IconTruck, Check: func(g *Game) bool {
		for _, p := range g.Places {
			if g.Levels[p.key("pts_cam_vit")]+g.Levels[p.key("pts_cam_cap")] >= 100 {
				return true
			}
		}
		return false
	}},
	{ID: "g_100", Place: "ville", Name: "Tirelire", Desc: "Gagner 100 € au total.", Icon: IconCoin,
		Check: func(g *Game) bool { return g.Stats.Earned >= 100 }},
	{ID: "g_10k", Place: "ville", Name: "Bas de laine", Desc: "Gagner 10 000 € au total.", Icon: IconCoin,
		Check: func(g *Game) bool { return g.Stats.Earned >= 10000 }},
	{ID: "g_1m", Place: "ville", Name: "Millionnaire", Desc: "Gagner 1 000 000 € au total.", Icon: IconCoin,
		Check: func(g *Game) bool { return g.Stats.Earned >= 1e6 }},
	{ID: "g_tenue", Place: "ville", Name: "Nouveau look", Desc: "Acheter un équipement pour ton personnage.", Icon: IconShirt,
		Check: func(g *Game) bool {
			for _, gr := range Gears {
				if g.GearLevel(gr.ID) > 0 {
					return true
				}
			}
			return false
		}},
	{ID: "g_tenues", Place: "ville", Name: "Diplômé", Desc: "Porter l'ensemble du diplômé : chapeau, toge, livre et mocassins.", Icon: IconShirt,
		Check: func(g *Game) bool {
			for _, id := range Diplome {
				if !g.Worn(id) {
					return false
				}
			}
			return true
		}},
	{ID: "g_veilleur", Place: "mairie", Name: "Nuits tranquilles", Desc: "Veilleur de nuit au niveau maximum.", Icon: IconMoon, Check: lvl("mairie.veilleur", 5)},
	{ID: "g_sac", Place: "ville", Name: "Gros bras", Desc: "Le sac sans fond.", Icon: IconBag, Check: lvl("perso.sac", 8)},
	// l'école
	{ID: "e_ecole", Place: "ecole", Name: "Rentrée des classes", Desc: "Ouvrir l'école (elle est offerte !).", Icon: IconStar, Check: func(g *Game) bool { return g.Place("ecole").Owned }},
	{ID: "e_premier", Place: "ecole", Name: "Premier diplômé", Desc: "Un élève quitte l'école.", Icon: IconStar, Check: lvl("ecole.diplomes", 1)},
	{ID: "e_cent", Place: "ecole", Name: "Cent élèves", Desc: "100 élèves formés.", Icon: IconWorker, Check: lvl("ecole.diplomes", 100)},
	{ID: "e_mille", Place: "ecole", Name: "Mille élèves", Desc: "1 000 élèves formés.", Icon: IconWorker, Check: lvl("ecole.diplomes", 1000)},
	{ID: "e_college", Place: "ecole", Name: "Au collège !", Desc: "Ouvrir une classe de collège.", Icon: IconSign, Check: roomBuilt(College)},
	{ID: "e_lycee", Place: "ecole", Name: "Au lycée !", Desc: "Ouvrir une classe de lycée.", Icon: IconSign, Check: roomBuilt(Lycee)},
	{ID: "e_univ", Place: "ecole", Name: "Université", Desc: "Ouvrir l'université.", Icon: IconStar, Check: roomBuilt(Universite)},
	{ID: "e_complet", Place: "ecole", Name: "Établissement complet", Desc: "Ouvrir les 13 classes.", Icon: IconStar, Check: func(g *Game) bool {
		for _, r := range g.Place("ecole").Rooms {
			if !r.built {
				return false
			}
		}
		return true
	}},
	{ID: "g_pub", Place: "ville", Name: "Star de la pub", Desc: "100 points de collégiens placés en tout.", Icon: IconSign, Check: func(g *Game) bool {
		n := 0
		for _, p := range g.Places {
			for _, k := range []string{"pts_marketing", "pts_patience", "pts_panier", "pts_fidele", "pts_reclame", "pts_bonheur"} {
				n += g.Levels[p.key(k)]
			}
		}
		return n >= 100
	}},
	{ID: "g_1h", Place: "ville", Name: "Une heure à Clairbourg", Desc: "Jouer une heure.", Icon: IconClock,
		Check: func(g *Game) bool { return g.Stats.Played >= 3600 }},
	{ID: "g_10h", Place: "ville", Name: "Citoyen d'honneur", Desc: "Jouer dix heures.", Icon: IconClock,
		Check: func(g *Game) bool { return g.Stats.Played >= 36000 }},
	{ID: "g_heureux", Place: "ville", Name: "Sourires", Desc: "Rendre 500 clients contents.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Stats.Happy >= 500 }},
}

// checkBadges attribue les badges mérités (avec annonce si loud).
func (g *Game) checkBadges(loud bool) {
	if g.Badges == nil {
		g.Badges = map[string]bool{}
	}
	for _, b := range Badges {
		if !g.Badges[b.ID] && b.Check(g) {
			g.Badges[b.ID] = true
			if loud {
				g.emit(Event{Kind: EvBadge, Text: b.Name})
			}
		}
	}
}

// allBuilt : toutes les machines du lieu sont construites (et le lieu acheté).
func allBuilt(p *Place) bool {
	if !p.Owned {
		return false
	}
	for _, s := range p.Stations {
		if s.Kind == Machine && !s.Built {
			return false
		}
	}
	return true
}

func roomBuilt(level int) func(g *Game) bool {
	return func(g *Game) bool {
		for _, r := range g.Place("ecole").Rooms {
			if r.Level == level && r.built {
				return true
			}
		}
		return false
	}
}

// ---------------------------------------------------------------- lieux récents
// ⚠️ Règle : chaque nouveau lieu reçoit ses badges (placeBadges + quelques badges
// propres à ce qu'il fabrique). La conceptrice n'y tient pas, mais des joueurs adorent.

// placeBadges : les badges de base d'un lieu (ouvert, premier client, tout
// débloqué, clients servis, 5 étoiles, équipe au complet).
func placeBadges(id, short, open, all, full, star string, clients int, icon int) []Badge {
	p := func(g *Game) *Place { return g.Place(id) }
	bs := []Badge{
		{ID: id + "_ouvert", Place: id, Name: open, Desc: "Acheter " + placeName(id) + ".", Icon: icon,
			Check: func(g *Game) bool { return p(g).Owned }},
		{ID: id + "_tout", Place: id, Name: all, Desc: "Tout débloquer : " + short + ".", Icon: IconStar,
			Check: func(g *Game) bool { return allUnlocked(p(g)) }},
		{ID: id + "_equipe", Place: id, Name: full, Desc: "Embaucher tous les employés : " + short + ".", Icon: IconWorker,
			Check: func(g *Game) bool { return staffFull(p(g)) }},
	}
	if clients > 0 {
		bs = append(bs,
			Badge{ID: id + "_client", Place: id, Name: "Premier client", Desc: "Encaisser un client : " + short + ".", Icon: IconCoin,
				Check: func(g *Game) bool { return p(g).Served >= 1 }},
			Badge{ID: id + "_clients", Place: id, Name: "Bonne adresse", Desc: "Servir " + groupThousands(clients) + " clients : " + short + ".", Icon: IconHeart,
				Check: func(g *Game) bool { return p(g).Served >= clients }})
		if star != "" { // (sans nom : pas de réputation dans ce lieu, pas de badge d'étoiles)
			bs = append(bs, Badge{ID: id + "_rep", Place: id, Name: star, Desc: "Atteindre 5 étoiles : " + short + ".", Icon: IconStar,
				Check: func(g *Game) bool { q := p(g); return q.Owned && q.Rep >= 4.95 }})
		}
	}
	return bs
}

// madeBadge : fabriquer n fois un produit.
// allMade : chacun de ces produits a été fait au moins une fois.
func allMade(g *Game, its []Item) bool {
	for _, it := range its {
		if g.Stats.Made[Items[it].Name] < 1 {
			return false
		}
	}
	return true
}

func madeBadge(id, place, name, desc string, it Item, n, icon int) Badge {
	return Badge{ID: id, Place: place, Name: name, Desc: desc, Icon: icon,
		Check: func(g *Game) bool { return g.Stats.Made[Items[it].Name] >= n }}
}

// allUnlocked : le lieu est acheté et tous ses déblocages sont faits.
func allUnlocked(p *Place) bool {
	if p == nil || !p.Owned {
		return false
	}
	for _, u := range p.Unlocks {
		if !u.Done {
			return false
		}
	}
	return true
}

// staffFull : tous les employés du lieu sont embauchés (par espace s'il en a).
func staffFull(p *Place) bool {
	if p == nil || !p.Owned {
		return false
	}
	g := p.g
	if p.Jap != nil { // (au restaurant japonais : les quinze chefs et la caissière)
		for k := range JapDishes {
			if !p.JapHas(k) {
				return false
			}
		}
		return p.JapCashierHired()
	}
	if p.Air != nil { // (à l'aéroport : les agents de chaque comptoir, portique, porte, et la vendeuse)
		for _, k := range []string{"agents_enreg", "agents_surete", "agents_embarq", "vendeuse", "reparateurs"} {
			for _, u := range p.PlaceUpgrades() {
				if u.Key == p.key(k) && g.Levels[u.Key] < u.Max {
					return false
				}
			}
		}
		return true
	}
	if p.Hot != nil { // (à l'hôtel : les agents d'accueil, les hommes et femmes à tout faire, le ménage)
		for _, k := range []string{"accueil", "bricoleurs", "menage"} {
			if g.Levels[p.key(k)] < HotFloors {
				return false
			}
		}
		return true
	}
	if p.Cirq != nil { // (au cirque : les deux caissières et un vendeur par stand)
		for _, k := range []string{"caissiere", "caissiere_2", "vendeurs"} {
			for _, u := range p.PlaceUpgrades() {
				if u.Key == p.key(k) && g.Levels[u.Key] < u.Max {
					return false
				}
			}
		}
		return true
	}
	if p.Pha != nil && (!p.PharServerHired(0) || !p.PharServerHired(1)) {
		return false // (à la pharmacie : les laborantins, le pharmacien et la pharmacienne)
	}
	for _, u := range p.PlaceUpgrades() {
		if p.Parc != nil && (strings.HasPrefix(u.Key, p.key("caissiere")) || strings.HasPrefix(u.Key, p.key("operateur_"))) && g.Levels[u.Key] < u.Max {
			return false // (au parc : toutes les caissières et tous les employés des attractions)
		}
		if p.Zoo != nil && (strings.HasPrefix(u.Key, p.key("soigneurs_")) || strings.HasPrefix(u.Key, p.key("caissiere")) || strings.HasPrefix(u.Key, p.key("employe_"))) && g.Levels[u.Key] < u.Max {
			return false // (au zoo : tous les soigneurs, toutes les caissières, tous les employés des stands)
		}
		if p.Aq != nil && g.Levels[u.Key] < u.Max {
			for _, k := range []string{"hotesse", "mn_", "masseurs", "moniteurs", "reparateurs"} {
				if strings.HasPrefix(u.Key, p.key(k)) {
					return false // (au centre aquatique : l'hôtesse, les maîtres nageurs, masseurs, moniteurs, réparateurs)
				}
			}
		}
		if p.Salon != nil && strings.HasPrefix(u.Key, p.key("ouvriers_")) && g.Levels[u.Key] < u.Max {
			return false // (au salon : tous les coiffeurs de chaque zone)
		}
		if u.Key == p.key("ouvriers") || (teamZonesOf(p.ID) != nil && strings.HasPrefix(u.Key, p.key("ouvriers_"))) {
			if g.Levels[u.Key] < u.Max {
				return false
			}
		}
	}
	return true
}

func groupThousands(n int) string {
	s := itoa(n)
	if len(s) > 3 {
		return s[:len(s)-3] + " " + s[len(s)-3:]
	}
	return s
}

func init() {
	B := func(bs ...Badge) { Badges = append(Badges, bs...) }
	// la ferme exotique
	B(placeBadges("exotique", "ferme exotique", "Sous les tropiques", "Paradis tropical", "Toute la jungle", "Perle des tropiques", 1000, IconFruit)...)
	B(madeBadge("exotique_sucre", "exotique", "Doux comme le sucre", "Faire 100 sachets de sucre en poudre.", SucrePoudre, 100, IconCane),
		madeBadge("exotique_choco", "exotique", "Chocolatier", "Faire une tablette de chocolat.", Chocolat, 1, IconChoco),
		madeBadge("exotique_cafe", "exotique", "Petit noir", "Faire 100 paquets de café moulu.", CafeMoulu, 100, IconStar),
		madeBadge("exotique_poivre", "exotique", "Poivre et piment", "Faire 200 sachets de poivre.", Poivre, 200, IconStar),
		madeBadge("exotique_seve", "exotique", "Larmes d'arbre", "Récolter 200 seaux de sève de sapotillier.", SeveSapo, 200, IconFruit)) // (17/12)
	// la ferme d'élevage (pas de clients)
	B(placeBadges("elevage", "ferme d'élevage", "Les pieds dans le foin", "Tout le troupeau", "Éleveurs au complet", "", 0, IconFarm)...)
	B(madeBadge("elevage_poulets", "elevage", "Basse-cour", "Élever 100 poulets.", Poulet, 100, IconEgg),
		madeBadge("elevage_vaches", "elevage", "Vaches à lait", "Élever 100 vaches.", Vache, 100, IconMilk))
	// la boucherie-charcuterie (peu de clients, mais chers)
	B(placeBadges("boucherie", "boucherie", "Chez le boucher", "Toute la charcuterie", "Bouchers au complet", "Boucherie étoilée", 300, IconSausage)...)
	B(madeBadge("boucherie_steaks", "boucherie", "Bien saignant", "Faire 100 steaks.", Steak, 100, IconSausage),
		madeBadge("boucherie_foie", "boucherie", "Repas de fête", "Faire un foie gras.", FoieGras, 1, IconStar))
	// le port
	B(placeBadges("port", "port", "Moussaillon", "Toute la criée", "Équipage au complet", "Port étoilé", 1000, IconTruck)...)
	B(madeBadge("port_sardines", "port", "Serrés comme des sardines", "Pêcher 100 sardines.", Sardine, 100, IconStar),
		madeBadge("port_huitres", "port", "Perle rare", "Récolter 100 huîtres.", Huitre, 100, IconStar),
		madeBadge("port_sel", "port", "Fleur de sel", "Récolter 500 sel au marais salant.", Sel, 500, IconStar),
		madeBadge("port_nori", "port", "Que de Nori !", "Produire 200 feuilles de nori.", Nori, 200, IconStar),
		madeBadge("port_homards", "port", "Homard bleu", "Récolter 100 homards.", Homard, 100, IconStar))
	// le domaine
	B(placeBadges("domaine", "domaine", "Bienvenue au domaine", "Grand cru", "Domaine au complet", "Domaine étoilé", 1000, IconFruit)...)
	B(madeBadge("domaine_vin", "domaine", "Vendanges", "Faire 100 bouteilles de vin rouge.", VinRouge, 100, IconFruit),
		madeBadge("domaine_cidre", "domaine", "Cidre bouché", "Faire 100 bouteilles de cidre.", Cidre, 100, IconFruit),
		madeBadge("domaine_rhum", "domaine", "Rhum des îles", "Faire 100 bouteilles de rhum.", Rhum, 100, IconFruit))
	// la crêperie (pas d'étoiles : pas de badge de réputation)
	crep := func(g *Game) *Place { return g.Place("creperie") }
	B(placeBadges("creperie", "crêperie", "À table !", "Toute la carte", "Brigade au complet", "", 0, IconCake)...)
	B(Badge{ID: "creperie_client", Place: "creperie", Name: "Premier couvert", Desc: "Servir une première table : crêperie.", Icon: IconCoin,
		Check: func(g *Game) bool { return crep(g).Served >= 1 }},
		Badge{ID: "creperie_clients", Place: "creperie", Name: "Bonne table", Desc: "Servir 1 000 clients : crêperie.", Icon: IconHeart,
			Check: func(g *Game) bool { return crep(g).Served >= 1000 }},
		Badge{ID: "creperie_pourboire", Place: "creperie", Name: "Merci pour le service", Desc: "Ramasser 100 000 € de pourboires.", Icon: IconCoin,
			Check: func(g *Game) bool { return g.Stats.Tips >= 100000 }},
		madeBadge("creperie_sourire", "creperie", "Crêpe qui sourit", "Faire 100 crêpes saucisse-œufs.", CrepeSaucisseOeuf, 100, IconEgg),
		madeBadge("creperie_flambee", "creperie", "Flambée !", "Faire une crêpe au canard flambé au whisky.", CrepeCanard, 1, IconStar))
	// la pizzeria (comme la crêperie : pas d'étoiles)
	pizz := func(g *Game) *Place { return g.Place("pizzeria") }
	B(placeBadges("pizzeria", "pizzeria", "Mamma mia !", "Toutes les pizzas", "Brigade italienne", "", 0, IconCake)...)
	B(Badge{ID: "pizzeria_client", Place: "pizzeria", Name: "Première part", Desc: "Servir une première table : pizzeria.", Icon: IconCoin,
		Check: func(g *Game) bool { return pizz(g).Served >= 1 }},
		Badge{ID: "pizzeria_clients", Place: "pizzeria", Name: "Bella tavola", Desc: "Servir 1 000 clients : pizzeria.", Icon: IconHeart,
			Check: func(g *Game) bool { return pizz(g).Served >= 1000 }},
		madeBadge("pizzeria_fromages", "pizzeria", "Tre formaggi", "Faire 100 pizzas 3 fromages.", Pizza3Fromages, 100, IconCheese),
		madeBadge("pizzeria_magret", "pizzeria", "Dolce vita", "Faire une pizza magret-figues-noix.", PizzaMagretFigue, 1, IconStar),
		Badge{ID: "pizzeria_pronto", Place: "pizzeria", Name: "Pronto !", Desc: "Livrer 100 commandes en scooter.", Icon: IconTruck,
			Check: func(g *Game) bool { return g.Levels["pizzeria.livrees"] >= 100 }})
	// le salon de coiffure (des étoiles dans chaque zone : « 5 étoiles » quand toutes les zones ouvertes les ont)
	sal := func(g *Game) *Place { return g.Place("salon") }
	B(placeBadges("salon", "salon de coiffure", "Coup de peigne", "Tout le salon", "Coiffeurs au complet", "Salon étoilé", 1000, IconHeart)...)
	B(Badge{ID: "salon_coupes", Place: "salon", Name: "Toutes les coupes", Desc: "Apprendre les 40 coupes du salon de coiffure.", Icon: IconStar,
		Check: func(g *Game) bool {
			p := sal(g)
			for z := range SalZones {
				for c := range SalZones[z].Cuts {
					if !p.SalKnows(z, c) {
						return false
					}
				}
			}
			return true
		}},
		Badge{ID: "salon_photo", Place: "salon", Name: "Souriez !", Desc: "Coiffer toute une photo de classe : salon de coiffure.", Icon: IconSign,
			Check: func(g *Game) bool { return g.Levels["salon.photos"] >= 1 }},
		Badge{ID: "salon_mariage", Place: "salon", Name: "Vive les mariés !", Desc: "Coiffer tout un mariage : salon de coiffure.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["salon.mariages"] >= 1 }})
	// le zoo
	zoo := func(g *Game) *Place { return g.Place("zoo") }
	B(placeBadges("zoo", "zoo", "Bienvenue au zoo", "Tout le zoo", "Soigneurs au complet", "", 1000, IconHeart)...) // (pas de réputation au zoo depuis le 8/12 : pas de badge d'étoiles)
	B(Badge{ID: "zoo_bebe", Place: "zoo", Name: "Heureux événement", Desc: "Voir naître un bébé au zoo.", Icon: IconHeart,
		Check: func(g *Game) bool { return zoo(g).Zoo.Born >= 1 }},
		Badge{ID: "zoo_arche", Place: "zoo", Name: "L'arche de Noé", Desc: "Avoir 100 animaux au zoo.", Icon: IconStar,
			Check: func(g *Game) bool { return zoo(g).Owned && zoo(g).ZooAnimals() >= 100 }},
		Badge{ID: "zoo_mammouth", Place: "zoo", Name: "L'âge de glace", Desc: "Avoir un mammouth au zoo.", Icon: IconMoon,
			Check: func(g *Game) bool { return zoo(g).Owned && zoo(g).ZooCount(ZooSpecByID("mammouth")) >= 1 }},
		Badge{ID: "zoo_uniques", Place: "zoo", Name: "Les douze merveilles", Desc: "Acheter les 12 bâtiments uniques du zoo.", Icon: IconSign,
			Check: func(g *Game) bool { return zoo(g).Owned && zoo(g).ZooBuildsN() >= len(ZooBuilds) }},
		Badge{ID: "zoo_coins", Place: "zoo", Name: "Sur le pouce", Desc: "Vendre 1 000 articles aux stands des coins du zoo.", Icon: IconIce,
			Check: func(g *Game) bool { return g.Levels["zoo.ventes_coins"] >= 1000 }},
		Badge{ID: "zoo_commandes", Place: "zoo", Name: "Garde-manger", Desc: "Livrer 10 commandes du zoo.", Icon: IconTruck,
			Check: func(g *Game) bool { return g.Levels["zoo.commandes"] >= 10 }})
	// le centre aquatique (pas de réputation : pas de badge d'étoiles)
	B(placeBadges("aqua", "centre aquatique", "Plouf !", "Tout le centre aquatique", "Personnel au complet", "", 0, IconHeart)...)
	B(Badge{ID: "aqua_baigneurs", Place: "aqua", Name: "Bonne adresse", Desc: "Accueillir 1 000 baigneurs au centre aquatique.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Place("aqua").Served >= 1000 }},
		Badge{ID: "aqua_plongee", Place: "aqua", Name: "Le grand bleu", Desc: "Faire 100 plongées dans la fosse du centre aquatique.", Icon: IconMoon,
			Check: func(g *Game) bool { return g.Levels["aqua.plongees"] >= 100 }},
		Badge{ID: "aqua_ecole", Place: "aqua", Name: "Sortie scolaire", Desc: "Accueillir un car de l'école au centre aquatique.", Icon: IconTruck,
			Check: func(g *Game) bool { return g.Levels["aqua.car_1"] >= 1 }},
		Badge{ID: "aqua_cars", Place: "aqua", Name: "Tous à l'eau", Desc: "Accueillir au centre aquatique un car de l'école, des pompiers, des policiers et des surveillants.", Icon: IconStar,
			Check: func(g *Game) bool {
				return g.Levels["aqua.car_1"] >= 1 && g.Levels["aqua.car_2"] >= 1 && g.Levels["aqua.car_3"] >= 1 && g.Levels["aqua.car_4"] >= 1
			}})
	// le Palais des Douceurs
	pb := placeBadges("palais", "Palais des Douceurs", "Douceurs royales", "Tout le palais", "Confiseurs au complet", "Palais étoilé", 1000, IconCake)
	for i := range pb {
		if pb[i].ID == "palais_clients" {
			pb[i].Name = "Palais plein" // (demande)
		}
	}
	B(pb...)
	B(madeBadge("palais_barbe", "palais", "Nuage rose", "Faire 1 000 barbes à papa.", BarbePapa, 1000, IconCake),
		madeBadge("palais_noel", "palais", "Chocolatier", "Faire 500 Pères Noël en chocolat.", PereNoel, 500, IconCake),
		Badge{ID: "palais_confitures", Place: "palais", Name: "Confiturier", Desc: "Faire au moins une fois chacune des 13 confitures du palais.", Icon: IconFruit,
			Check: func(g *Game) bool {
				for it := MarmCitron; it <= ConfLait; it++ { // (les 13 confitures se suivent)
					if g.Stats.Made[Items[it].Name] < 1 {
						return false
					}
				}
				return true
			}})
	// (17/12) les chewing-gums
	B(madeBadge("palais_bulle", "palais", "Grosse bulle", "Faire 500 chewing-gums tutti frutti.", CGTutti, 500, IconCake),
		Badge{ID: "palais_chewing", Place: "palais", Name: "Mâchouilleur", Desc: "Faire au moins une fois chacun des 14 chewing-gums du palais.", Icon: IconCake,
			Check: func(g *Game) bool { return allMade(g, ChewingGums) }})
	// la mine (personne n'y travaille : « au complet », ce sont toutes ses foreuses et tous ses wagonnets)
	mb := placeBadges("mine", "mine", "Coup de pioche", "Toute la mine", "Tout roule", "", 0, IconStar)
	for i := range mb {
		if mb[i].ID == "mine_equipe" {
			mb[i].Desc = "Acheter toutes les foreuses et tous les wagonnets de la mine."
			mb[i].Icon = IconTruck
			mb[i].Check = func(g *Game) bool {
				p := g.Place("mine")
				if p == nil || !p.Owned {
					return false
				}
				for i := range MineOres {
					for k := 0; k < 3; k++ {
						if !p.MineDrillOn(i, k) || !p.MineWagonOn(i, k) {
							return false
						}
					}
				}
				return true
			}
		}
	}
	B(mb...)
	B(madeBadge("mine_fer", "mine", "Âge du fer", "Fondre 1 000 lingots de fer.", LingotFer, 1000, IconCoin),
		madeBadge("mine_diamant", "mine", "Éclat", "Laver un diamant.", Diamant, 1, IconStar),
		madeBadge("mine_argent", "mine", "Vif-argent", "Fondre 500 lingots d'argent.", LingotArgent, 500, IconCoin),
		madeBadge("mine_platine", "mine", "Disque de platine", "Fondre 300 lingots de platine.", LingotPlatine, 300, IconCoin), // (28/12/2026)
		Badge{ID: "mine_ville", Place: "mine", Name: "Au service de la ville", Desc: "Vendre 1 000 lingots au train de la ville.", Icon: IconTruck,
			Check: func(g *Game) bool { return g.Levels["mine.vendus"] >= 1000 || g.Levels["mine.commandes"] >= 10 }}) // (30/12 : plus de commandes de la ville)
	// la bijouterie
	B(placeBadges("bijouterie", "bijouterie", "Premier éclat", "Toutes les vitrines", "Vendeurs au complet", "Bijouterie étoilée", 1000, IconStar)...)
	B(madeBadge("bijouterie_bagues", "bijouterie", "Bague au doigt", "Fabriquer 500 bagues en or.", BijItem(BijZoneOf("or"), 0), 500, IconHeart),
		madeBadge("bijouterie_parure", "bijouterie", "Parure de diamants", "Fabriquer une parure de diamants.", BijItem(BijZoneOf("diamant"), 9), 1, IconStar),
		madeBadge("bijouterie_perles", "bijouterie", "Rang de perles", "Fabriquer 100 colliers de perles.", BijItem(BijZoneOf("perle"), 6), 100, IconStar), // (19/12)
		madeBadge("bijouterie_argenterie", "bijouterie", "Argenterie", "Fabriquer 200 bagues en argent.", BijItem(BijZoneOf("argent"), 0), 200, IconHeart),
		madeBadge("bijouterie_platine", "bijouterie", "Alliance de platine", "Fabriquer 100 bagues en platine.", BijItem(BijZoneOf("platine"), 0), 100, IconHeart), // (28/12/2026)
		madeBadge("bijouterie_diademe", "bijouterie", "Digne d'une reine", "Fabriquer un diadème en platine et diamant.", BijItem(BijZoneOf("platine"), 8), 1, IconStar),
		Badge{ID: "bijouterie_zones", Place: "bijouterie", Name: "Tous les écrins", Desc: "Avoir toutes les zones de la bijouterie à 5 étoiles en même temps.", Icon: IconStar,
			Check: func(g *Game) bool {
				p := g.Place("bijouterie")
				if p == nil || !p.Owned {
					return false
				}
				for z := range BijZones {
					if !p.BijZoneOpen(z) || p.BijStars(z) < 5 {
						return false
					}
				}
				return true
			}})
	// le restaurant japonais
	B(placeBadges("japon", "restaurant japonais", "Irasshaimase !", "Tous les plats", "Cuisine au complet", "Restaurant étoilé", 1000, IconStar)...)
	B(madeBadge("japon_sushis", "japon", "Maître sushi", "Préparer 500 sushis de saumon.", JapDish(3), 500, IconHeart),
		madeBadge("japon_nems", "japon", "Croustillant", "Préparer 300 nems au poulet.", JapDish(14), 300, IconHeart),
		madeBadge("japon_sake", "japon", "Kanpai !", "Distiller 1 000 sakés.", Sake, 1000, IconStar),
		madeBadge("japon_the", "japon", "Cérémonie du thé", "Servir 1 000 tasses de thé vert.", TheVert, 1000, IconHeart))
	// le fleuriste (18/12)
	B(placeBadges("fleuriste", "fleuriste", "Jardin secret", "Tout le jardin", "Fleuristes au complet", "Fleuriste réputé", 1000, IconFlower)...)
	B(madeBadge("fleuriste_roses", "fleuriste", "La vie en rose", "Composer 500 bouquets de roses.", BqRoses, 500, IconFlower),
		madeBadge("fleuriste_mariee", "fleuriste", "Vive les mariés !", "Composer 50 bouquets de mariée.", BqMariee, 50, IconHeart),
		Badge{ID: "fleuriste_tous", Place: "fleuriste", Name: "Langage des fleurs", Desc: "Composer au moins une fois chacun des 18 bouquets et compositions.", Icon: IconFlower,
			Check: func(g *Game) bool { return allMade(g, FleurSold) }})
	// la papeterie (23/12)
	B(placeBadges("papeterie", "papeterie", "Première ramette", "Toute la papeterie", "Papetiers au complet", "Papeterie réputée", 1000, IconStar)...)
	B(madeBadge("papeterie_cahiers", "papeterie", "Cartables pleins", "Relier 300 cahiers d'écriture.", CahierEcriture, 300, IconStar),
		madeBadge("papeterie_livres", "papeterie", "Relieur", "Relier 100 livres en cuir.", LivreRelie, 100, IconHeart),
		madeBadge("papeterie_magazines", "papeterie", "Sous presse", "Imprimer 200 magazines.", Magazine, 200, IconStar))
	// le magasin de meubles (25/12)
	B(placeBadges("meubles", "magasin de meubles", "Premier meuble", "Tous les meubles", "Ébénistes au complet", "Magasin de meubles réputé", 1000, IconStar)...)
	B(madeBadge("meubles_chaises", "meubles", "Prenez place", "Fabriquer 500 chaises.", Chaise, 500, IconStar),
		madeBadge("meubles_horloges", "meubles", "Tic-tac", "Fabriquer 100 horloges comtoises.", Horloge, 100, IconHeart),
		madeBadge("meubles_ebene", "meubles", "Bois précieux", "Fabriquer 50 cabinets en ébène.", CabinetEbene, 50, IconStar))
	// l'hôtel (26/12)
	B(placeBadges("hotel", "hôtel", "Bienvenue à l'hôtel", "Toutes les chambres", "Personnel au complet", "Palace", 1000, IconStar)...)
	B(Badge{ID: "hotel_meubles", Place: "hotel", Name: "Tout confort", Desc: "Monter 500 meubles dans les chambres de l'hôtel.", Icon: IconWorker,
		Check: func(g *Game) bool { return g.Levels["hotel.meubles_montes"] >= 500 }},
		Badge{ID: "hotel_menage", Place: "hotel", Name: "Draps tout propres", Desc: "Faire 1 000 chambres.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["hotel.chambres_faites"] >= 1000 }},
		Badge{ID: "hotel_pourboires", Place: "hotel", Name: "Petites attentions", Desc: "Recevoir 100 pourboires (un client qui a tout trouvé).", Icon: IconCoin,
			Check: func(g *Game) bool { return g.Levels["hotel.pourboires"] >= 100 }},
		Badge{ID: "hotel_suite", Place: "hotel", Name: "Suite royale", Desc: "Meubler une chambre tout en niveau 5.", Icon: IconStar,
			Check: func(g *Game) bool { return hotSuite(g) }})
	// le magasin de bricolage (24/12)
	B(placeBadges("bricolage", "bricolage", "Premier clou", "Tout le bricolage", "Bricoleurs au complet", "Bricolage réputé", 1000, IconStar)...)
	B(madeBadge("bricolage_terrasse", "bricolage", "Belle terrasse", "Scier 500 lames de terrasse.", LameTerrasse, 500, IconStar),
		madeBadge("bricolage_marteaux", "bricolage", "Coup de marteau", "Forger 200 marteaux.", Marteau, 200, IconHeart),
		madeBadge("bricolage_lasure", "bricolage", "Bois protégé", "Préparer 200 pots de lasure.", Lasure, 200, IconStar))
	// le sylviculteur (22/12)
	B(placeBadges("sylvi", "sylviculteur", "Premier arbre", "Toute la forêt", "Bûcherons au complet", "Sylviculteur réputé", 1000, IconFarm)...)
	B(madeBadge("sylvi_chene", "sylvi", "Cœur de chêne", "Fendre 500 bûches de chêne.", BuchesChene, 500, IconStar),
		madeBadge("sylvi_charbon", "sylvi", "Charbonnier", "Cuire 200 sacs de charbon de bois.", CharbonBois, 200, IconHeart),
		Badge{ID: "sylvi_tous", Place: "sylvi", Name: "Au coin du feu", Desc: "Fabriquer au moins une fois chacun des 9 bois de chauffage.", Icon: IconStar,
			Check: func(g *Game) bool { return allMade(g, SylSold) }})
	// la teinturerie (19/12)
	B(placeBadges("teinturerie", "teinturerie", "Première couleur", "Toute la palette", "Teinturiers au complet", "Teinturerie réputée", 1000, IconFlower)...)
	B(madeBadge("teinture_coffret", "teinturerie", "L'artiste est servi", "Assembler 50 coffrets de l'artiste.", CoffretArtiste, 50, IconStar),
		madeBadge("teinture_encre", "teinturerie", "Plume d'or", "Fabriquer 500 encres noires.", EncreNoire, 500, IconHeart),
		Badge{ID: "teinture_toutes", Place: "teinturerie", Name: "Arc-en-ciel", Desc: "Obtenir au moins une fois chacun des 11 pigments.", Icon: IconFlower,
			Check: func(g *Game) bool { return allMade(g, TeintPigments) }})
	// la parfumerie (19/12)
	B(placeBadges("parfumerie", "parfumerie", "Premier flacon", "Tous les alambics", "Parfumeurs au complet", "Parfumerie réputée", 1000, IconFlower)...)
	B(madeBadge("parfum_coffret", "parfumerie", "Cadeau parfait", "Assembler 50 coffrets parfumés.", CoffretParfum, 50, IconHeart),
		madeBadge("parfum_clairbourg", "parfumerie", "L'esprit de Clairbourg", "Fabriquer 500 flacons de parfum « Clairbourg ».", ParfClairbourg, 500, IconStar),
		Badge{ID: "parfum_essences", Place: "parfumerie", Name: "Nez d'or", Desc: "Obtenir au moins une fois chacune des 12 essences.", Icon: IconFlower,
			Check: func(g *Game) bool { return allMade(g, ParfEssences) }})
	// la filature (19/12)
	B(placeBadges("filature", "filature", "Première bobine", "Tout le filage", "Tisserands au complet", "Mercerie réputée", 1000, IconHeart)...)
	B(madeBadge("filature_orient", "filature", "Tapis volant", "Tisser 50 tapis d'Orient.", TapisOrient, 50, IconStar),
		madeBadge("filature_tricot", "filature", "Mamie tricote", "Assembler 100 kits de tricot.", KitTricot, 100, IconHeart),
		Badge{ID: "filature_fibres", Place: "filature", Name: "Toutes les fibres", Desc: "Obtenir au moins une fois chacune des 7 fibres.", Icon: IconFlower,
			Check: func(g *Game) bool { return allMade(g, FilFibres) }})
	// la Maison de la Mode (19/12)
	B(placeBadges("mode", "Maison de la Mode", "Premier tee-shirt", "Toutes les collections", "Ateliers au complet", "Maison de renom", 1000, IconStar)...)
	B(madeBadge("mode_mariee", "mode", "Oui, je le veux", "Coudre 20 robes de mariée.", modeIt("robe_mariee"), 20, IconHeart),
		madeBadge("mode_selle", "mode", "En selle !", "Faire 50 selles de cheval.", modeIt("selle"), 50, IconStar),
		Badge{ID: "mode_defiles", Place: "mode", Name: "Sous les projecteurs", Desc: "Voir 10 défilés de mode.", Icon: IconFlower,
			Check: func(g *Game) bool { return g.Levels["mode.defiles"] >= 10 }})
	// le restaurant de la mer (21/12 ; comme la crêperie : pas d'étoiles)
	mer := func(g *Game) *Place { return g.Place("mer") }
	B(placeBadges("mer", "restaurant de la mer", "Bienvenue à bord", "Toute la marée", "Brigade marine", "", 0, IconStar)...)
	B(Badge{ID: "mer_client", Place: "mer", Name: "Vue sur la mer", Desc: "Servir une première table : restaurant de la mer.", Icon: IconCoin,
		Check: func(g *Game) bool { return mer(g).Served >= 1 }},
		Badge{ID: "mer_clients", Place: "mer", Name: "Pêche miraculeuse", Desc: "Servir 1 000 clients : restaurant de la mer.", Icon: IconHeart,
			Check: func(g *Game) bool { return mer(g).Served >= 1000 }},
		madeBadge("mer_huitres", "mer", "Écailler", "Préparer 200 plateaux d'huîtres.", MerDish(0), 200, IconHeart),
		madeBadge("mer_moules", "mer", "Moules-frites !", "Servir 300 moules frites.", MerDish(3), 300, IconStar),
		madeBadge("mer_pave", "mer", "Douceur marine", "Préparer un pavé de saumon rôti au miel.", MerDish(7), 1, IconStar))
	// le Grand Restaurant (29/12 ; comme la mer : pas d'étoiles)
	// le restaurant italien (30/12 ; comme les autres restaurants : pas d'étoiles)
	ital := func(g *Game) *Place { return g.Place("italien") }
	B(placeBadges("italien", "restaurant italien", "Buon appetito", "Toute la carte", "Brigade au complet", "", 0, IconStar)...)
	B(Badge{ID: "italien_client", Place: "italien", Name: "La première assiette", Desc: "Servir une première table : restaurant italien.", Icon: IconCoin,
		Check: func(g *Game) bool { return ital(g).Served >= 1 }},
		Badge{ID: "italien_clients", Place: "italien", Name: "La trattoria du quartier", Desc: "Servir 1 000 clients : restaurant italien.", Icon: IconHeart,
			Check: func(g *Game) bool { return ital(g).Served >= 1000 }},
		madeBadge("italien_bolo", "italien", "Comme à Bologne", "Servir 500 spaghetti bolognaise.", ItalDish(0), 500, IconStar),
		madeBadge("italien_pesto", "italien", "Le vert du basilic", "Préparer 200 fusilli au pesto.", ItalDish(6), 200, IconHeart),
		madeBadge("italien_lasagnes", "italien", "Couche après couche", "Préparer des lasagnes bolognaises.", ItalDish(11), 1, IconStar))
	grand := func(g *Game) *Place { return g.Place("grand") }
	B(placeBadges("grand", "Grand Restaurant", "Table réservée", "La carte complète", "Toute la brigade", "", 0, IconStar)...)
	B(Badge{ID: "grand_client", Place: "grand", Name: "Le premier couvert", Desc: "Servir une première table : Grand Restaurant.", Icon: IconCoin,
		Check: func(g *Game) bool { return grand(g).Served >= 1 }},
		Badge{ID: "grand_clients", Place: "grand", Name: "Salle comble", Desc: "Servir 1 000 clients : Grand Restaurant.", Icon: IconHeart,
			Check: func(g *Game) bool { return grand(g).Served >= 1000 }},
		madeBadge("grand_frites", "grand", "Frites maison", "Servir 300 steaks frites.", GrandDish(1), 300, IconStar),
		madeBadge("grand_homard", "grand", "Roi du homard", "Préparer 200 homards et pommes vapeur.", GrandDish(7), 200, IconHeart),
		madeBadge("grand_millefeuille", "grand", "Mille feuilles, mille couches", "Préparer un mille-feuille.", GrandDish(11), 1, IconStar))
	// l'aéroport (30/12)
	air := func(g *Game) *Place { return g.Place("aeroport") }
	B(placeBadges("aeroport", "aéroport", "Bienvenue à bord", "Tout l'aéroport", "Équipage au complet", "", 0, IconStar)...)
	B(Badge{ID: "aeroport_vol", Place: "aeroport", Name: "Premier décollage", Desc: "Faire décoller un premier avion.", Icon: IconTruck,
		Check: func(g *Game) bool { return g.Levels["aeroport.vols"] >= 1 }},
		Badge{ID: "aeroport_vols", Place: "aeroport", Name: "Plaque tournante", Desc: "Faire décoller 500 avions.", Icon: IconStar,
			Check: func(g *Game) bool { return g.Levels["aeroport.vols"] >= 500 }},
		Badge{ID: "aeroport_saisies", Place: "aeroport", Name: "Rien à déclarer ?", Desc: "Saisir 100 objets aux portiques de sûreté.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["aeroport.saisies"] >= 100 }},
		Badge{ID: "aeroport_touristes", Place: "aeroport", Name: "Bienvenue à Clairbourg", Desc: "Envoyer 100 touristes de l'aéroport à l'hôtel.", Icon: IconCoin,
			Check: func(g *Game) bool { return g.Levels["aeroport.touristes"] >= 100 }},
		Badge{ID: "aeroport_gros", Place: "aeroport", Name: "Gros porteur", Desc: "Avoir un avion de 100 places.", Icon: IconWorker,
			Check: func(g *Game) bool {
				for k := 0; k < AirGates; k++ {
					if air(g).AirCap(k) >= 100 {
						return true
					}
				}
				return false
			}},
		Badge{ID: "aeroport_repar", Place: "aeroport", Name: "Clé à molette", Desc: "Réparer 100 pannes à l'aéroport.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.Levels["aeroport.reparations"] >= 100 }},
		Badge{ID: "aeroport_fret", Place: "aeroport", Name: "Fret aérien", Desc: "Faire décoller 100 avions de fret.", Icon: IconTruck, // (30/12, le fret)
			Check: func(g *Game) bool { return g.Levels["aeroport.vols_fret"] >= 100 }},
		Badge{ID: "aeroport_clients", Place: "aeroport", Name: "Tour du monde", Desc: "Négocier avec 20 clients du fret.", Icon: IconStar,
			Check: func(g *Game) bool { return g.Levels["aeroport.clients"] >= 20 }})
	// l'animalerie (31/12)
	B(placeBadges("animalerie", "animalerie", "Bonjour les bêtes", "Toute l'animalerie", "Vendeurs au complet", "Animalerie de confiance", 1000, IconHeart)...)
	B(Badge{ID: "animalerie_amis", Place: "animalerie", Name: "Ami des bêtes", Desc: "Vendre 500 animaux à l'animalerie.", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Levels["animalerie.vendus"] >= 500 }},
		Badge{ID: "animalerie_croquettes", Place: "animalerie", Name: "Croquette d'or", Desc: "Faire 1 000 sacs de croquettes (pour chien et pour chat).", Icon: IconStar,
			Check: func(g *Game) bool {
				return g.Stats.Made[Items[CroqChien].Name]+g.Stats.Made[Items[CroqChat].Name] >= 1000
			}},
		madeBadge("animalerie_arbre", "animalerie", "Le roi du perchoir", "Faire 100 arbres à chat.", ArbreChat, 100, IconStar))
	// la clinique vétérinaire (31/12)
	B(placeBadges("veto", "clinique vétérinaire", "Docteur des bêtes", "Toute la clinique", "Clinique au complet", "Clinique de confiance", 1000, IconHeart)...)
	B(Badge{ID: "veto_soins", Place: "veto", Name: "Bien soignés", Desc: "Soigner 500 animaux à la clinique vétérinaire (tout leur parcours, et leur remède).", Icon: IconHeart,
		Check: func(g *Game) bool { return g.Levels["veto.soignes"] >= 500 }},
		Badge{ID: "veto_bloc", Place: "veto", Name: "Mains de chirurgien", Desc: "Faire 200 opérations au bloc de la clinique vétérinaire.", Icon: IconStar,
			Check: func(g *Game) bool { return g.Levels["veto.operations"] >= 200 }},
		Badge{ID: "veto_toilettage", Place: "veto", Name: "Poils soyeux", Desc: "Toiletter 500 animaux à la clinique vétérinaire.", Icon: IconFlower,
			Check: func(g *Game) bool { return g.Levels["veto.toilettes"] >= 500 }})
	// le cirque (31/12)
	B(placeBadges("cirque", "cirque", "Sous le chapiteau", "Le plus grand chapiteau", "Toute la troupe", "Cirque de renom", 1000, IconStar)...)
	B(Badge{ID: "cirque_figures", Place: "cirque", Name: "Grands artistes", Desc: "Apprendre toutes les figures aux familles du cirque.", Icon: IconStar,
		Check: func(g *Game) bool {
			p := g.Place("cirque")
			for f := range CirqFams {
				if p.CirqFigs(f) < len(CirqFams[f].Figs) {
					return false
				}
			}
			return p.Owned
		}},
		Badge{ID: "cirque_seances", Place: "cirque", Name: "Le spectacle continue", Desc: "Donner 200 séances au cirque.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["cirque.seances"] >= 200 }},
		Badge{ID: "cirque_complet", Place: "cirque", Name: "À guichets fermés", Desc: "Donner 20 séances au cirque avec tous les sièges occupés.", Icon: IconCoin,
			Check: func(g *Game) bool { return g.Levels["cirque.complet"] >= 20 }})
	// la pharmacie (15/12)
	B(placeBadges("pharma", "pharmacie", "Docteur ès plantes", "Toutes les paillasses", "Officine au complet", "Pharmacie de confiance", 1000, IconHeart)...)
	B(madeBadge("pharma_serenix", "pharma", "Sommeil paisible", "Fabriquer 500 boîtes de Sérénix.", Serenix, 500, IconMoon),
		madeBadge("pharma_nacrelle", "pharma", "Remède rare", "Fabriquer 100 boîtes de Nacrelle.", Nacrelle, 100, IconFlower),
		Badge{ID: "pharma_explorateurs", Place: "pharma", Name: "Grande expédition", Desc: "Avoir 10 explorateurs à la pharmacie.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.Levels["pharma.explorateurs"] >= 10 }})
	// la pâtisserie
	B(placeBadges("patisserie", "pâtisserie", "Bec sucré", "Toute la vitrine", "Pâtissiers au complet", "Pâtisserie étoilée", 1000, IconCake)...)
	B(madeBadge("patisserie_tartes", "patisserie", "Tarte aux pommes", "Faire 100 tartes aux pommes.", TartePommes, 100, IconCake),
		madeBadge("patisserie_fraisier", "patisserie", "Cerise sur le gâteau", "Faire un fraisier.", Fraisier, 1, IconCake),
		madeBadge("patisserie_donuts", "patisserie", "La pause des policiers", "Faire 100 donuts.", Donut, 100, IconCake),
		madeBadge("patisserie_sapotille", "patisserie", "Fruit inconnu", "Faire 50 tartes à la sapotille.", TarteSapotille, 50, IconCake), // (17/12)
		madeBadge("glacier_sapotille", "glacier", "Goût de caramel", "Faire 100 glaces à la sapotille.", GlaceSapotille, 100, IconIce),
		// (18/12) le mûrier et ses mûres
		madeBadge("cremerie_mure", "cremerie", "Moustache violette", "Faire 100 milk-shakes à la mûre.", MSMure, 100, IconMilk),
		madeBadge("patisserie_mures", "patisserie", "Tarte des haies", "Faire 50 tartes aux mûres.", TarteMures, 50, IconCake),
		madeBadge("glacier_mure", "glacier", "Langue violette", "Faire 100 glaces à la mûre.", GlaceMure, 100, IconIce),
		madeBadge("palais_mure", "palais", "Confiture de grand-mère", "Faire 200 pots de confiture de mûres.", ConfMure, 200, IconFruit))
	// la fabrique de pâtes (30/12)
	B(placeBadges("pates", "fabrique de pâtes", "Al dente", "Toutes les formes", "Pastiers au complet", "Fabrique réputée", 1000, IconWheat)...)
	B(madeBadge("pates_spaghetti", "pates", "Un kilomètre de spaghetti", "Faire 1 000 paquets de spaghetti.", Spaghetti, 1000, IconWheat),
		madeBadge("pates_coquillettes", "pates", "Le plat des enfants", "Faire 500 paquets de coquillettes.", Coquillettes, 500, IconBag),
		madeBadge("pates_raviolis", "pates", "Petits coussins farcis", "Faire 200 boîtes de raviolis.", Raviolis, 200, IconHeart))
	// la Saucière (25/12)
	B(placeBadges("sauciere", "Saucière", "Mettre son grain de sel", "Toutes les sauces", "Sauciers au complet", "Saucière réputée", 1000, IconVeg)...)
	B(madeBadge("sauce_moutarde", "sauciere", "Monter au nez", "Faire 1 000 pots de moutarde.", Moutarde, 1000, IconFlower),
		madeBadge("sauce_mayo", "sauciere", "Ça prend !", "Faire 500 pots de mayonnaise.", Mayonnaise, 500, IconEgg),
		madeBadge("sauce_cocktail", "sauciere", "L'apéritif est servi", "Faire 200 sauces cocktail.", SauceCocktail, 200, IconHeart))
	// l'herboristerie (14/12)
	B(placeBadges("herbo", "herboristerie", "Herboriste en herbe", "Toutes les herbes", "Herboristes au complet", "Herboristerie réputée", 1000, IconFlower)...)
	B(madeBadge("herbo_tisanes", "herbo", "L'heure de la tisane", "Préparer 500 tisanes « Nuit calme ».", TisNuitCalme, 500, IconMoon),
		madeBadge("herbo_lavande", "herbo", "Parfum de Provence", "Distiller 300 flacons d'huile essentielle de lavande.", HELavande, 300, IconFlower),
		madeBadge("herbo_coffret", "herbo", "Bien-être", "Préparer un coffret bien-être.", Coffret, 1, IconHeart))
	// l'huilerie
	B(placeBadges("huilerie", "huilerie", "Tout baigne", "Toutes les huiles", "Huiliers au complet", "", 0, IconFruit)...)
	B(madeBadge("huilerie_olive", "huilerie", "Huile vierge", "Faire 100 bouteilles d'huile d'olive.", HuileOlive, 100, IconFruit),
		madeBadge("huilerie_tournesol", "huilerie", "Plein soleil", "Faire 500 bouteilles d'huile de tournesol.", HuileTournesol, 500, IconFlower),
		Badge{ID: "huilerie_vergers", Place: "huilerie", Name: "Bosquet", Desc: "Planter les neuf colonnes d'arbres de l'huilerie.", Icon: IconFruit,
			Check: func(g *Game) bool {
				q := g.Place("huilerie")
				for _, c := range HuilCultures {
					for _, id := range []string{c.ID, c.ID + "_2", c.ID + "_3"} {
						if s := q.Station(id); c.Tree && (s == nil || !s.Built) {
							return false
						}
					}
				}
				return q.Owned
			}})
	// le commissariat (comme placeBadges : ouvert, tout acheté, équipe au complet ; puis les patrouilles)
	polAll := func(g *Game) bool {
		for k := 1; k <= PolCars(); k++ {
			if !g.PolCarOwned(k) {
				return false
			}
		}
		return g.HasChief()
	}
	B(Badge{ID: "commissariat_ouvert", Place: "commissariat", Name: "Sous bonne garde", Desc: "Ouvrir le commissariat (il est offert avec le supermarché).", Icon: IconStar,
		Check: func(g *Game) bool { return g.Place("commissariat").Owned }},
		Badge{ID: "commissariat_chef", Place: "commissariat", Name: "Monsieur le commissaire", Desc: "Faire venir le commissaire.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.HasChief() }},
		Badge{ID: "commissariat_tout", Place: "commissariat", Name: "Toute la flotte", Desc: "Acheter toutes les voitures de police.", Icon: IconTruck, Check: polAll},
		Badge{ID: "commissariat_equipe", Place: "commissariat", Name: "Toute la brigade", Desc: "Former tous les lieutenants.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.PolLieutenants() >= PolCars() }},
		Badge{ID: "commissariat_patrouille", Place: "commissariat", Name: "En patrouille", Desc: "Envoyer une voiture de police en patrouille.", Icon: IconTruck,
			Check: func(g *Game) bool {
				for k := 1; k <= PolCars(); k++ {
					if g.PolOnPatrol(k) {
						return true
					}
				}
				return false
			}},
		Badge{ID: "commissariat_capitaine", Place: "commissariat", Name: "Œil de lynx", Desc: "Former un capitaine.", Icon: IconWorker,
			Check: func(g *Game) bool {
				for n := 1; n <= PolOffices(); n++ {
					if g.PolCaptain(n) {
						return true
					}
				}
				return false
			}},
		Badge{ID: "commissariat_arrest", Place: "commissariat", Name: "Pris la main dans le sac", Desc: "Arrêter des voleurs grâce à la vidéosurveillance.", Icon: IconStar,
			Check: func(g *Game) bool { return g.Levels["commissariat.arrestations"] > 0 }},
		Badge{ID: "commissariat_double", Place: "commissariat", Name: "Deux lieux à la fois", Desc: "Une voiture protège deux lieux (mécaniciens).", Icon: IconStar,
			Check: func(g *Game) bool {
				for k := 1; k <= PolCars(); k++ {
					if g.PolDriven(k) && g.PolPatrol(k, 0) != "" && g.PolPatrol(k, 1) != "" {
						return true
					}
				}
				return false
			}})
	// la prison
	B(Badge{ID: "prison_ouvert", Place: "prison", Name: "Derrière les barreaux", Desc: "Ouvrir la prison (elle s'ouvre avec la première garde à vue).", Icon: IconStar,
		Check: func(g *Game) bool { return g.Place("prison").Owned }},
		Badge{ID: "prison_directeur", Place: "prison", Name: "Bienvenue, docteur", Desc: "Faire venir le directeur de la prison.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.HasWarden() }},
		Badge{ID: "prison_cellules", Place: "prison", Name: "Quartier de haute sécurité", Desc: "Acheter les 20 cellules.", Icon: IconStar,
			Check: func(g *Game) bool { return g.prisLv("cellule_"+itoa(PrisCellN)) > 0 }},
		Badge{ID: "prison_reinsere", Place: "prison", Name: "Une seconde chance", Desc: "Un prisonnier sort réinséré.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["prison.reinseres"] > 0 }},
		Badge{ID: "prison_cent", Place: "prison", Name: "Ville plus sûre", Desc: "100 prisonniers réinsérés.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["prison.reinseres"] >= 100 }})
	// la bibliothèque (27/12)
	// (28/12, sa demande) la vitrine de la mairie : le veilleur de nuit, et les objets du personnage au maximum
	gmax := func(ids ...string) func(g *Game) bool {
		return func(g *Game) bool {
			for _, id := range ids {
				if gr := GearByID(id); gr == nil || g.GearLevel(id) < gr.Max() {
					return false
				}
			}
			return true
		}
	}
	allGears := func(g *Game) bool {
		for _, gr := range Gears {
			if g.GearLevel(gr.ID) < gr.Max() {
				return false
			}
		}
		return true
	}
	B(Badge{ID: "perso_chaussures", Place: "mairie", Name: "Sandales de l'éclair", Desc: "Les chaussures du personnage au niveau maximum.", Icon: IconClock,
		Check: gmax("chaussures")},
		Badge{ID: "perso_sac", Place: "mairie", Name: "Sac magique", Desc: "Le sac du personnage au niveau maximum.", Icon: IconBag,
			Check: gmax("sac")},
		Badge{ID: "perso_toque", Place: "mairie", Name: "Toque d'or", Desc: "La toque du personnage au niveau maximum.", Icon: IconCake,
			Check: gmax("toque")},
		Badge{ID: "perso_mains", Place: "mairie", Name: "Des mains en or", Desc: "L'arrosoir, le sifflet et le mégaphone au niveau maximum.", Icon: IconWorker,
			Check: gmax("arrosoir", "sifflet", "megaphone")},
		Badge{ID: "perso_diplome", Place: "mairie", Name: "Diplômé légendaire", Desc: "Les quatre pièces de l'ensemble du diplômé au niveau maximum.", Icon: IconShirt,
			Check: gmax(Diplome...)},
		Badge{ID: "perso_tout", Place: "mairie", Name: "Garde-robe de légende", Desc: "Tous les objets du personnage au niveau maximum.", Icon: IconStar,
			Check: allGears})
	// (28/12) le musée : ses vitrines
	B(Badge{ID: "musee_visite", Place: "musee", Name: "Visite guidée", Desc: "Entrer au musée.", Icon: IconStar,
		Check: func(g *Game) bool { return g.Cur != nil && g.Cur.ID == "musee" }},
		Badge{ID: "musee_vitrine", Place: "musee", Name: "Pièce de collection", Desc: "Compléter une vitrine du musée.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.MusFullCount() >= 1 }},
		Badge{ID: "musee_dix", Place: "musee", Name: "Commissaire d'exposition", Desc: "Compléter 10 vitrines du musée.", Icon: IconStar,
			Check: func(g *Game) bool { return g.MusFullCount() >= 10 }},
		Badge{ID: "musee_cent", Place: "musee", Name: "Conservateur", Desc: "Exposer 200 badges au musée.", Icon: IconWorker,
			Check: func(g *Game) bool { return len(g.Badges) >= 200 }})
	B(Badge{ID: "biblio_ouvert", Place: "biblio", Name: "Rat de bibliothèque", Desc: "Ouvrir la bibliothèque (elle s'ouvre avec le premier point d'université).", Icon: IconStar,
		Check: func(g *Game) bool { return g.Place("biblio").Owned }},
		Badge{ID: "biblio_directeur", Place: "biblio", Name: "Chut !", Desc: "Faire venir le directeur de la bibliothèque.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.HasLibrarian() }},
		Badge{ID: "biblio_premier", Place: "biblio", Name: "Il était une fois", Desc: "Écrire un premier livre.", Icon: IconStar,
			Check: func(g *Game) bool { return g.BibWritten() > 0 }},
		Badge{ID: "biblio_cent", Place: "biblio", Name: "Grande bibliothèque", Desc: "Écrire 100 livres.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.BibWritten() >= 100 }},
		Badge{ID: "biblio_auteurs", Place: "biblio", Name: "Cercle des écrivains", Desc: "Réunir les 20 auteurs et autrices.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.BibAuthors() >= BibAuthorN }})
	// la caserne de pompiers
	B(Badge{ID: "caserne_ouvert", Place: "caserne", Name: "Sirène", Desc: "Ouvrir la caserne de pompiers (elle s'ouvre avec la boulangerie).", Icon: IconStar,
		Check: func(g *Game) bool { return g.Place("caserne").Owned }},
		Badge{ID: "caserne_commandant", Place: "caserne", Name: "Mon commandant", Desc: "Faire venir le commandant des pompiers.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.HasCommander() }},
		Badge{ID: "caserne_camions", Place: "caserne", Name: "Grande échelle", Desc: "Avoir 5 camions de pompiers, chacun avec son pompier.", Icon: IconTruck,
			Check: func(g *Game) bool { return g.TrucksReady() >= CasTruckN }},
		Badge{ID: "caserne_sauve", Place: "caserne", Name: "Sauvé des flammes", Desc: "Les pompiers sauvent quelque chose d'un incendie.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["caserne.sauves"] > 0 }},
		Badge{ID: "caserne_evite", Place: "caserne", Name: "Mieux vaut prévenir", Desc: "La prévention évite un incendie.", Icon: IconStar,
			Check: func(g *Game) bool { return g.Levels["caserne.evites"] > 0 }})
	// l'hôpital (16/12)
	B(Badge{ID: "hopital_ouvert", Place: "hopital", Name: "Premiers secours", Desc: "Ouvrir l'hôpital (il s'ouvre avec le parc d'attractions).", Icon: IconStar,
		Check: func(g *Game) bool { return g.Place("hopital").Owned }},
		Badge{ID: "hopital_directeur", Place: "hopital", Name: "Monsieur le directeur", Desc: "Faire venir le directeur de l'hôpital.", Icon: IconWorker,
			Check: func(g *Game) bool { return g.HasDirector() }},
		Badge{ID: "hopital_gueri", Place: "hopital", Name: "Sur pied !", Desc: "Guérir un premier patient.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.HopCured() > 0 }},
		Badge{ID: "hopital_cent", Place: "hopital", Name: "Ville en bonne santé", Desc: "Guérir 100 patients.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.HopCured() >= 100 }},
		Badge{ID: "hopital_facteur", Place: "hopital", Name: "Fin de l'épidémie", Desc: "Faire descendre le facteur épidémiologique à 1 ou moins.", Icon: IconStar,
			Check: func(g *Game) bool { return g.Levels["epid.init"] > 0 && g.Levels["epid.f10"] <= 10 }},
		Badge{ID: "hopital_specialites", Place: "hopital", Name: "Toutes les spécialités", Desc: "Guérir un patient dans chacune des quatorze spécialités.", Icon: IconStar,
			Check: func(g *Game) bool {
				for _, s := range HopSpecs {
					if g.Levels["hopital.gueris_"+s.ID] == 0 {
						return false
					}
				}
				return true
			}},
		Badge{ID: "hopital_chambres", Place: "hopital", Name: "Bon repos", Desc: "Avoir les 50 chambres de l'hôpital.", Icon: IconStar, // (18/12)
			Check: func(g *Game) bool { return g.hopLv("chambre_"+itoa(HopChambreN)) > 0 }},
		Badge{ID: "hopital_chimio", Place: "hopital", Name: "Courage !", Desc: "Faire une première chimiothérapie.", Icon: IconHeart,
			Check: func(g *Game) bool { return g.Levels["hopital.chimios"] > 0 }},
		Badge{ID: "hopital_complet", Place: "hopital", Name: "Centre hospitalier", Desc: "Tout acheter à l'hôpital, personnel compris.", Icon: IconWorker,
			Check: func(g *Game) bool {
				p := g.Place("hopital")
				for _, u := range p.ups {
					if g.Levels[u.Key] < u.Max {
						return false
					}
				}
				return true
			}})
	// le parc d'attractions
	parc := func(g *Game) *Place { return g.Place("parc") }
	B(placeBadges("parc", "parc d'attractions", "Ticket d'entrée", "Tout le parc", "Équipe au complet", "Parc étoilé", 1000, IconHeart)...)
	B(Badge{ID: "parc_frisson", Place: "parc", Name: "Grand frisson", Desc: "Ouvrir le grand huit.", Icon: IconStar,
		Check: func(g *Game) bool { st := parc(g).Station("attr_grandhuit"); return st != nil && st.Built }},
		Badge{ID: "parc_stands", Place: "parc", Name: "Barbe à papa et pop-corn", Desc: "Vendre 1 000 fois aux stands du parc.", Icon: IconCoin,
			Check: func(g *Game) bool { return parc(g).Parc.StandSales >= 1000 }},
		Badge{ID: "parc_geant", Place: "parc", Name: "Toujours plus grand", Desc: "Mettre une attraction à la taille 10.", Icon: IconStar,
			Check: func(g *Game) bool {
				q := parc(g)
				for _, r := range q.Parc.Rides {
					if q.RideBuilt(r) && q.RideLevel(r) >= 10 {
						return true
					}
				}
				return false
			}})
}
