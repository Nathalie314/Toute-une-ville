package sim

import "ville/tr"

// LES ÉPIDÉMIES (16/12, demande). Dès que le parc d'attractions est acheté, la ville est grande : un
// nouvel événement peut arriver dans chaque lieu du haut, sauf la mine (personne n'y travaille) et le
// centre aquatique (17/12 : « le lieu où tout va bien, un petit miracle sympa au milieu de la
// tourmente »). Son poids dans le tirage (17/12, sa formule) : le nombre de personnes présentes dans le
// lieu au moment du tirage (employés et clients) × le facteur épidémiologique ÷ 10. Une épidémie ferme
// le lieu 5 minutes : tout le monde s'en va (comme pendant un vol, sans voleurs).
//
// Le facteur : au départ, le nombre de lieux ouverts dans la rangée du haut ; +1 par lieu ouvert
// ensuite ; −0,1 par patient qui sort guéri de l'hôpital ; jamais sous 0,1. Rien d'autre ne le fait
// monter. Il est gardé en dixièmes dans Levels["epid.f10"].

const (
	EpidTime = 300.0 // une épidémie ferme le lieu 5 minutes
	EpidDiv  = 10.0  // (poids = personnes × facteur ÷ EpidDiv)
	EpidMin  = 1     // 0,1 au moins (en dixièmes)
)

// EpidActive : les épidémies existent (le parc d'attractions est acheté).
func (g *Game) EpidActive() bool {
	return g.reached("parc") // (19/12 : ou un lieu après lui, s'il n'est jamais acheté)
}

// EpidFactor : le facteur de risque épidémiologique.
func (g *Game) EpidFactor() float64 {
	return float64(max(EpidMin, g.Levels["epid.f10"])) / 10
}

// syncEpid : le facteur naît avec le parc (le nombre de lieux ouverts en haut), puis monte de 1 à
// chaque lieu ouvert. (Une partie d'avant, où le parc est déjà acheté : il naît au chargement.)
func (g *Game) syncEpid() {
	if !g.EpidActive() {
		return
	}
	n := g.TopOwned()
	if g.Levels["epid.init"] == 0 {
		g.Levels["epid.init"] = 1
		g.Levels["epid.lieux"] = n
		g.Levels["epid.f10"] = 10 * n
		return
	}
	if d := n - g.Levels["epid.lieux"]; d > 0 {
		g.Levels["epid.f10"] += 10 * d
		g.Levels["epid.lieux"] = n
	}
}

// epidCured : un patient sort guéri : −0,1.
func (g *Game) epidCured() {
	g.Levels["epid.f10"] = max(EpidMin, g.Levels["epid.f10"]-1)
	g.Levels["epid.gueris"]++
}

// PlaceStaff : les employés présents dans ce lieu (caissières, ouvriers, chefs, serveurs, vendeurs,
// soigneurs, maîtres nageurs…).
func PlaceStaff(p *Place) int {
	if p == nil || !p.Owned {
		return 0
	}
	n := len(p.Workers)
	for _, r := range p.Registers() {
		if r.Cashier != nil {
			n++
		}
	}
	if j := p.Jap; j != nil {
		for k := range j.Chefs {
			if p.JapHas(k) {
				n++
			}
		}
		if p.JapCashierHired() {
			n++
		}
	}
	if h := p.Hot; h != nil {
		n += p.g.Levels[p.key("accueil")] + p.g.Levels[p.key("bricoleurs")] + p.g.Levels[p.key("menage")]
		_ = h
	}
	if p.Air != nil {
		for _, k := range []string{"agents_enreg", "agents_surete", "agents_embarq", "vendeuse", "reparateurs"} {
			n += p.g.Levels[p.key(k)]
		}
	}
	if p.Vet != nil {
		for _, k := range []string{"veterinaires", "radiologues", "echographistes", "chirurgiens", "soigneurs", "toiletteuses", "secretaire", "caissiere_toil"} {
			n += p.g.Levels[p.key(k)]
		}
	}
	if p.Cirq != nil {
		for _, k := range []string{"caissiere", "caissiere_2", "vendeurs"} {
			n += p.g.Levels[p.key(k)]
		}
	}
	if ph := p.Pha; ph != nil {
		for _, s := range ph.Servers {
			if s != nil {
				n++
			}
		}
	}
	if c := p.Crep; c != nil {
		n += len(c.Waiters)
	}
	if s := p.Salon; s != nil {
		for _, z := range s.Zones {
			if z != nil {
				n += len(z.Staff)
			}
		}
	}
	if b := p.Bij; b != nil {
		for _, z := range b.Zones {
			if z == nil {
				continue
			}
			n += len(z.Staff) + len(z.Workers)
			for _, s := range z.Smiths {
				if s != nil && s.A != nil {
					n++
				}
			}
		}
	}
	if pc := p.Parc; pc != nil {
		for _, r := range pc.Rides {
			if r.Operator != nil {
				n++
			}
		}
		for _, r := range pc.Regs {
			if r.Cashier != nil {
				n++
			}
		}
	}
	if z := p.Zoo; z != nil {
		for _, e := range z.Encs {
			n += len(e.Keepers)
		}
		for _, r := range z.Regs {
			if r.Cashier != nil {
				n++
			}
		}
		for _, c := range z.Courts {
			if c == nil {
				continue
			}
			for _, s := range c.Stands {
				if s.Staff != nil {
					n++
				}
			}
		}
	}
	if a := p.Aq; a != nil {
		if a.Hostess != nil {
			n++
		}
		n += len(a.Fixers)
	}
	return n
}

// epidPlace : un lieu où une épidémie peut arriver : tous les lieux du haut, sauf la mine (personne n'y
// travaille) et le centre aquatique (17/12 : « le lieu où tout va bien, un petit miracle sympa au milieu de
// la tourmente »). La ferme d'élevage et l'huilerie, sans clients, en ont aussi (leurs employés).
func (g *Game) epidPlace(id string) bool {
	p := g.Place(id)
	return p != nil && p.Owned && id != "mine" && id != "aqua" && !BottomRow[id]
}

// PlaceCustomers : les clients (visiteurs, patients, convives…) présents dans le lieu.
func PlaceCustomers(p *Place) int {
	if p == nil || !p.Owned {
		return 0
	}
	n := len(p.Customers)
	if c := p.Crep; c != nil {
		for _, g := range c.Groups {
			n += len(g.Members)
		}
	}
	if s := p.Salon; s != nil {
		for _, z := range s.Zones {
			if z != nil {
				n += len(z.Clients)
			}
		}
	}
	if b := p.Bij; b != nil {
		for _, z := range b.Zones {
			if z != nil {
				n += len(z.Clients)
			}
		}
	}
	if p.Parc != nil {
		n += len(p.Parc.Visitors)
	}
	if p.Zoo != nil {
		n += len(p.Zoo.Visitors)
	}
	if p.Pha != nil {
		n += len(p.Pha.Patients)
	}
	if p.Vet != nil {
		n += len(p.Vet.Clients)
	}
	if p.Cirq != nil {
		n += len(p.Cirq.Specs)
	}
	if p.Jap != nil {
		n += len(p.Jap.Clients)
	}
	if p.Hot != nil {
		n += len(p.Hot.Clients)
	}
	if p.Air != nil {
		n += len(p.Air.Pax)
	}
	if p.Aq != nil {
		n += len(p.Aq.Bathers)
	}
	return n
}

// PlacePeople : tout le monde dans le lieu, employés et clients (le risque d'épidémie).
func PlacePeople(p *Place) int { return PlaceStaff(p) + PlaceCustomers(p) }

// EpidWeight : le poids d'une épidémie dans le tirage des événements de ce lieu (0 : aucune).
func (g *Game) EpidWeight(id string) float64 {
	if !g.EpidActive() || !g.epidPlace(id) {
		return 0
	}
	return float64(PlacePeople(g.Place(id))) * g.EpidFactor() / EpidDiv
}

// startEpid : l'épidémie se déclare : le lieu ferme 5 minutes, tout le monde s'en va.
func (g *Game) startEpid(id string) {
	p := g.Place(id)
	if p == nil {
		return
	}
	g.Theft = &Theft{Place: id, Left: EpidTime, Total: EpidTime, Epid: true, robbed: map[int]bool{}}
	p.theftFlee() // (les employés s'en vont au vestiaire, comme pendant un vol)
	txt := tr.F("Épidémie {alieu} ! Le lieu ferme pendant {duree} : tout le monde rentre chez soi (facteur épidémiologique : {f}).", "alieu", placeAt(id), "lieu", theName(id), "duree", durText(EpidTime), "f", g.EpidRiskText())
	g.emit(Event{Kind: EvLevel, Place: id, Pos: p.Gate, Text: txt})
	g.emit(Event{Kind: EvAngry, Place: id, Pos: p.Gate})
	g.hist(id, -1, txt)
	g.Levels["epid.nb"]++
}

// StartEpid : une épidémie tout de suite dans ce lieu (captures d'écran, essais).
func (g *Game) StartEpid(id string) {
	if g.Theft == nil {
		g.Order = nil
		g.startEpid(id)
	}
}

// EpidAt : une épidémie en cours dans ce lieu ?
func (g *Game) EpidAt(id string) bool { return g.Theft != nil && g.Theft.Epid && g.Theft.Place == id }

// EpidRiskText : le facteur, arrondi au dixième (« 12,3 »).
func (g *Game) EpidRiskText() string {
	n := max(EpidMin, g.Levels["epid.f10"])
	sep := ","
	if tr.English() {
		sep = "."
	}
	return itoa(n/10) + sep + itoa(n%10)
}
