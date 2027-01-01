package main

import (
	"image/color"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// ---------------------------------------------------------------- particules

type particle struct {
	pos, vel  V
	life, max float64
	text      string
	col       uint32
	size      float64
	kind      int // 0 texte, 1 confetti, 2 feuille
	it        sim.Item
}

type toastMsg struct {
	text, sub string
	t         float64
}

func (g *game) toast(text, sub string) {
	if strings.TrimSpace(text) == "" && sub == "" {
		return // (un événement sans message : la commande prise à la crêperie n'a que ses étincelles)
	}
	g.toasts = append(g.toasts, toastMsg{text: text, sub: sub})
}

// toastSplit : un message, le cadeau d'une commande sur une seconde ligne.
func (g *game) toastSplit(text string) {
	if a, b, ok := strings.Cut(text, sim.GiftSep); ok {
		g.toast(a, b)
		return
	}
	g.toast(text, "")
}

func (g *game) handleEvents() {
	cur := g.sim.Cur
	for _, e := range g.sim.Events {
		// un événement d'un autre lieu : pas de son ni d'étincelles (les messages restent)
		here := e.Place == "" || (cur != nil && g.scene == scenePlace && e.Place == cur.ID)
		if !here {
			switch e.Kind {
			case sim.EvLevel:
				g.toastSplit(e.Text)
			case sim.EvUnlock:
				g.toast(tr.F("Nouveau : {nom} !", "nom", tr.T(e.Text)), "")
			case sim.EvBadge:
				g.toast(tr.F("Badge : {nom} !", "nom", tr.T(e.Text)), "")
			}
			continue
		}
		switch e.Kind {
		case sim.EvCoin:
			if cur != nil && g.scene == scenePlace && (e.Text == "" || e.Text == cur.ID) {
				g.parts = append(g.parts, particle{pos: e.Pos, vel: V{Y: -70}, life: 1.4, max: 1.4, text: "+" + money(e.Amount), col: 0xffe066, size: 30})
				if g.t-g.coinSnd > 0.12 {
					g.snd.play(sCoin)
					g.coinSnd = g.t
				}
			}
		case sim.EvHarvest, sim.EvTake:
			if g.scene == scenePlace {
				g.snd.play(sPop)
				for k := 0; k < 3; k++ {
					a := g.t*7 + float64(k)*2.1
					g.parts = append(g.parts, particle{pos: e.Pos.Add(V{Y: -20}), vel: V{X: math.Cos(a) * 80, Y: -60 - 40*math.Sin(a*1.3)}, life: 0.5, max: 0.5, kind: 2, col: 0x8fd16a, size: 5})
				}
			}
		case sim.EvLevel:
			g.snd.play(sUnlock)
			g.toastSplit(e.Text)
			for k := 0; k < 30; k++ {
				a := float64(k) * 2.4
				sp := 140 + 200*math.Mod(float64(k)*0.37, 1)
				g.parts = append(g.parts, particle{pos: e.Pos, vel: V{X: math.Cos(a) * sp, Y: math.Sin(a)*sp - 220}, life: 1.2, max: 1.2, kind: 1, col: 0xffd23f, size: 7})
			}
		case sim.EvTruck:
			if cur != nil && cur.ID == "super" {
				g.parts = append(g.parts, particle{pos: V{X: 560, Y: 100}, vel: V{Y: -40}, life: 2, max: 2, text: tr.F("+{n} produits livrés", "n", itoa(int(e.Amount))), col: 0x9fd3ff, size: 26})
			}
		case sim.EvOrder:
			g.snd.play(sPhone) // « drriing » : on la reconnaît partout
			g.toastSplit(e.Text)
		case sim.EvBadge:
			g.snd.play(sBadge)
			g.toast(tr.F("Badge : {nom} !", "nom", tr.T(e.Text)), "")
		case sim.EvPlant:
			switch e.Text {
			case "achat": // une nouvelle case achetée
				g.snd.play(sHire)
			case "": // le joueur replante : un tout petit « pof » (les ouvriers : rien)
				g.snd.play(sSeed)
			}
			for k := 0; k < 14; k++ {
				a := float64(k) * 0.45
				g.parts = append(g.parts, particle{pos: e.Pos.Add(V{Y: -10}), vel: V{X: math.Cos(a) * 120, Y: -150 - 60*math.Sin(a*2)}, life: 0.8, max: 0.8, kind: 2, col: 0x7ed957, size: 7})
			}
		case sim.EvDrop:
			if g.scene == scenePlace {
				g.snd.play(sDrop)
			}
		case sim.EvPay:
			if g.t-g.lastPay > 0.07 {
				g.snd.play(sTick)
				g.lastPay = g.t
			}
		case sim.EvUnlock:
			g.snd.play(sUnlock)
			g.toast(tr.F("Nouveau : {nom} !", "nom", tr.T(e.Text)), "")
			for k := 0; k < 60; k++ {
				a := float64(k) * 2.4
				sp := 180 + 260*math.Mod(float64(k)*0.37, 1)
				cols := []uint32{0xff6fa8, 0xffd23f, 0x4fc3ff, 0x7ed957, 0xff8a3d}
				g.parts = append(g.parts, particle{pos: e.Pos, vel: V{X: math.Cos(a) * sp, Y: math.Sin(a)*sp - 250}, life: 1.6, max: 1.6, kind: 1, col: cols[k%5], size: 7})
			}
		case sim.EvAngry:
			if g.scene == scenePlace {
				g.snd.play(sAngry)
			}
		case sim.EvHire:
			g.snd.play(sHire)
		case sim.EvBoost:
			if cur != nil && cur.ID == "ecole" && g.scene == scenePlace {
				g.snd.play(sUnlock)
				g.parts = append(g.parts, particle{pos: e.Pos.Add(V{Y: -40}), vel: V{Y: -50}, life: 2.2, max: 2.2, text: "Merci ! Vitesse ×2 pendant 1 min", col: 0xffd23f, size: 26})
			}
		case sim.EvPoint:
			if cur != nil && cur.ID == "ecole" && g.scene == scenePlace {
				g.snd.play(sUnlock)
				g.parts = append(g.parts, particle{pos: e.Pos.Add(V{Y: -60}), vel: V{Y: -60}, life: 2, max: 2, text: tr.F("+1 point {type}", "type", tr.T(e.Text)), col: 0xffd23f, size: 26})
			}
		case sim.EvBijou:
			if g.scene == scenePlace && cur != nil && cur.ID == e.Place {
				col, txt, size := uint32(0xf7d774), tr.T(sim.Items[e.It].Name), 20.0
				switch e.Text {
				case "vendu":
					col, txt, size = 0x7ed957, tr.T("Vendu ! +1 ★"), 26
					g.snd.play(sTick)
				case "rien":
					col, txt, size = 0xff6b5a, tr.T("Rien ne lui plaît… −1 ★"), 24
					g.snd.play(sAngry)
				case "attente":
					col, txt, size = 0xff6b5a, tr.T("Trop d'attente… −1 ★"), 24
					g.snd.play(sAngry)
				}
				g.parts = append(g.parts, particle{pos: e.Pos, vel: V{Y: -55}, life: 2.2, max: 2.2, text: txt, col: col, size: size})
			}
		case sim.EvSalon:
			if g.scene == scenePlace {
				col := uint32(0x7ed957)
				txt := tr.T("Réussi ! +1 ★")
				if e.Amount < 0 {
					col, txt = 0xff6b5a, tr.T("Raté… −1 ★")
					g.snd.play(sAngry)
				} else {
					g.snd.play(sTick)
				}
				g.parts = append(g.parts, particle{pos: e.Pos, vel: V{Y: -55}, life: 2.2, max: 2.2, text: txt, col: col, size: 26})
			}
		}
	}
	g.sim.Events = g.sim.Events[:0]
}

func (g *game) updateParticles(dt float64) {
	out := g.parts[:0]
	for _, p := range g.parts {
		p.life -= dt
		if p.life <= 0 {
			continue
		}
		p.pos = p.pos.Add(p.vel.Mul(dt))
		if p.kind > 0 {
			p.vel.Y += 600 * dt
		}
		out = append(out, p)
	}
	g.parts = out
	for i := range g.toasts {
		g.toasts[i].t += dt
	}
	for len(g.toasts) > 0 && g.toasts[0].t > 3.2 {
		g.toasts = g.toasts[1:]
	}
}

func (g *game) drawParticles(dst *ebiten.Image) {
	for _, p := range g.parts {
		a := math.Min(1, p.life/p.max*2)
		switch p.kind {
		case 0:
			sayOutlined(dst, p.text, p.pos.X, p.pos.Y, p.size, 0, rgba(p.col, a), rgba(0x3b2a10, a))
		default:
			rect(dst, p.pos.X-p.size/2, p.pos.Y-p.size/2, p.size, p.size*0.7, rgba(p.col, a))
		}
	}
}

func (g *game) drawToasts(dst *ebiten.Image) {
	y := 150.0
	for _, t := range g.toasts {
		a := math.Min(1, math.Min(t.t*4, (3.2-t.t)*3))
		dy := -20 * (1 - math.Min(1, t.t*4))
		sz := 38.0
		for sz > 22 && textWidth(t.text, sz, true)+80 > scr.VW-40 {
			sz -= 2
		}
		w := textWidth(t.text, sz, true) + 80
		h := 72.0
		if t.sub != "" {
			w = math.Max(w, textWidth(t.sub, 28, true)+110)
			h = 118
		}
		roundRect(dst, scr.VW/2-w/2, y+dy-36, w, h, 36, rgba(0x2b2140, 0.85*a))
		say(dst, t.text, scr.VW/2, y+dy, sz, true, 0, rgba(0xffe066, a))
		if t.sub != "" { // le cadeau d'une commande : il faut que ça donne envie
			tw := textWidth(t.sub, 28, true)
			drawGift(dst, scr.VW/2-tw/2-22, y+dy+44, 13)
			say(dst, t.sub, scr.VW/2+14, y+dy+46, 28, true, 0, rgba(0xffffff, a))
		}
		y += h + 18
	}
}

// ---------------------------------------------------------------- guide

// hint renvoie le conseil du moment et l'endroit vers lequel il pointe.
func (g *game) hint() (string, V, bool) {
	gs := g.sim
	p := gs.Cur
	if p == nil {
		return "", V{}, false
	}
	if g.tuto > 0 { // le tutoriel : ses étapes remplacent les conseils
		return g.tutoHint()
	}
	pl := gs.Player
	for _, reg := range p.Registers() {
		if reg.Cashier == nil && p.QueueAt(reg) > 0 {
			if reg.Zone.Has(pl.Pos) {
				return "Reste à la caisse tant que des clients attendent.", V{}, false
			}
			return "Un client attend à la caisse : va encaisser !", reg.Zone.C(), true
		}
	}
	if gs.Boosted("maire", "") { // le cadeau du maire : on le rappelle tant qu'il dure
		for _, q := range gs.Places {
			if !q.Owned && q.Price > 0 && gs.Money >= gs.PriceOf(q) {
				if gs.Boost.Mul() == 2 {
					return tr.F("Cadeau du maire : {lieu} à moitié prix ! Va sur la carte (Tab).", "lieu", tr.T(q.Name)), V{}, false
				}
				return tr.F("Cadeau du maire : {lieu} à un quart du prix ! Va sur la carte (Tab).", "lieu", tr.T(q.Name)), V{}, false
			}
		}
	}
	if p.ID == "parc" {
		return g.parcHint(p) // (les conseils des autres lieux n'ont pas de sens ici)
	}
	if p.ID == "salon" {
		return g.salonHint(p)
	}
	if p.Zoo != nil {
		return g.zooHint(p)
	}
	if p.Aq != nil {
		return g.aquaHint(p)
	}
	if p.Mine != nil {
		return g.mineHint(p)
	}
	if p.Bij != nil {
		return g.bijouHint(p)
	}
	if p.Jap != nil {
		return g.japonHint(p)
	}
	if p.Hot != nil {
		return g.hotelHint(p)
	}
	if p.Air != nil {
		return g.aeroportHint(p)
	}
	if p.Anim != nil {
		return g.animalerieHint(p)
	}
	if p.Vet != nil {
		return g.vetHint(p)
	}
	if p.Cirq != nil {
		return g.cirqHint(p)
	}
	if p.Pha != nil {
		return g.pharmaHint(p)
	}
	if p.ID == "pizzeria" {
		if txt, at, arrow := g.pizzaCarryHint(p); txt != "" {
			return txt, at, arrow
		}
	}
	if p.ID == "super" || p.ID == "palais" { // (parking plein, plus de caddies)
		if txt, at, arrow := g.superRefused(p); txt != "" {
			return txt, at, arrow
		}
	}
	// l'école : des élèves attendent à l'accueil et personne ne les inscrit
	// (après les tout premiers clients de la ferme, pour ne pas cacher les premiers conseils)
	if sc := gs.Place("ecole"); sc != nil && p.ID != "ecole" && gs.Place("ferme").Served >= 5 && sc.NeedsWelcome() {
		return "Va accueillir les élèves à l'école (touche E) !", V{}, false
	}
	// près d'une amélioration au sol : on explique à quoi elle sert
	for _, sp := range p.Spots {
		if !p.SpotVisible(sp) {
			continue
		}
		z := sp.Zone
		if !(sim.Rect{X: z.X - 70, Y: z.Y - 70, W: z.W + 140, H: z.H + 140}).Has(pl.Pos) {
			continue
		}
		u := p.SpotUpgrade(sp)
		if u == nil || u.Desc == nil {
			continue
		}
		l := gs.Levels[u.Key]
		switch {
		case l >= u.Max && u.Max == 1:
			return tr.F("{nom} : {desc}", "nom", tr.T(u.Name), "desc", tr.T(u.Desc(l))), V{}, false
		case l >= u.Max:
			return tr.F("{nom} (maximum) : {desc}", "nom", tr.T(u.Name), "desc", tr.T(u.Desc(l))), V{}, false
		case u.Now:
			return tr.F("{nom} : {desc}", "nom", tr.T(u.Name), "desc", tr.T(u.Desc(l))), V{}, false
		case u.Max == 1:
			return tr.F("{nom} : {desc}", "nom", tr.T(u.Name), "desc", tr.T(u.Desc(1))), V{}, false
		default:
			return tr.F("{nom}, niveau {n} : {desc}", "nom", tr.T(u.Name), "n", itoa(l+1), "desc", tr.T(u.Desc(l+1))), V{}, false
		}
	}
	if p.ID == "ecole" {
		if txt, at, arrow := g.schoolHint(p); txt != "" {
			return txt, at, arrow
		}
	}

	if o := gs.Order; o != nil && p.ID == o.Place() {
		box := p.Station("commande")
		for _, it := range pl.Carry {
			if o.Need(it) > 0 {
				if box.Zone.Has(pl.Pos) {
					return tr.F("Reste là : tu remplis la commande ({qui}).", "qui", tr.T(o.Who)), V{}, false
				}
				return tr.F("Tu as de quoi remplir la commande ({qui}) : va à la caisse des commandes.", "qui", tr.T(o.Who)), box.Zone.C(), true
			}
		}
	}
	// près d'un achat (bâtiment, champ, salle…) : à quoi il sert
	for _, u := range p.Unlocks {
		if u.Done || u.Hint == "" || !p.Visible(u) {
			continue
		}
		z := u.Zone
		if (sim.Rect{X: z.X - 60, Y: z.Y - 60, W: z.W + 120, H: z.H + 120}).Has(pl.Pos) {
			return tr.F("{nom} : {desc}", "nom", tr.T(u.Name), "desc", tr.T(u.Hint)), V{}, false
		}
	}
	if p.ID == "super" { // les rayons presque vides passent avant les achats possibles
		if txt, at, arrow := g.superHint(p); txt != "" {
			return txt, at, arrow
		}
		if txt := gs.RayonSummary(); txt != "" {
			return txt, V{}, false
		}
	}
	// achat abordable le moins cher : déblocage ou nouvelle pousse
	best, bestTxt := 1e18, ""
	var bestZone sim.Rect
	for _, u := range p.Unlocks {
		if !u.Done && p.Visible(u) && gs.Money >= u.Cost-u.Paid && u.Cost < 1e6 && u.Cost < best {
			best, bestZone = u.Cost, u.Zone
			bestTxt = tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name))
		}
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Field && !s.Dredged && s.Built && len(s.Plants) < len(s.Slots) && gs.Money >= s.PlantCost()-s.PlantPaid && s.PlantCost() < best {
			best, bestZone = s.PlantCost(), s.PlantZone()
			bestTxt = "Achète une pousse de plus : arrête-toi sur la case « +1 »."
		}
	}
	if bestTxt != "" {
		if bestZone.Has(pl.Pos) {
			return "Reste immobile sur la zone : l'argent s'y verse…", V{}, false
		}
		return bestTxt, bestZone.C(), true
	}
	if p.ID == "ecole" {
		return "", V{}, false
	}
	for _, q := range p.Stations {
		if q.Kind == sim.Dock && gs.DockActive(q) && gs.Levels[p.ID+".drones"] == 0 {
			for _, sp := range p.Spots {
				if sp.Shelf != nil && p.SpotVisible(sp) {
					u := p.SpotUpgrade(sp)
					if gs.Money >= u.Cost(0) {
						if sp.Zone.Has(pl.Pos) {
							return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
						}
						return "Achète un drone : il portera les produits de son étal jusqu'au quai du camion.", sp.Zone.C(), true
					}
				}
			}
		}
	}
	if p.Hop != nil {
		return g.hopitalHint(p)
	}
	if p.Pol != nil || p.Pris != nil || p.Cas != nil || p.Bib != nil || p.Mus != nil {
		return "", V{}, false // (au commissariat : le tutoriel, et l'aide « ? »)
	}
	if p.ID != "ferme" {
		return g.superHint(p)
	}
	bleShelf := p.Station("etal_1") // l'étal du maïs
	if gs.Levels["ferme.caissiere"] == 0 && gs.Money >= 150 {
		z := p.Spots[0].Zone
		if z.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return "Embauche une caissière : arrête-toi sur sa case, à gauche de la caisse.", z.C(), true
	}
	if gs.Levels["ferme.ouvriers"] == 0 && gs.Money >= 250 && gs.Levels["ferme.caissiere"] > 0 {
		for _, sp := range p.Spots {
			if sp.Team != "" && p.SpotVisible(sp) {
				z := sp.Zone
				if z.Has(pl.Pos) {
					return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
				}
				return "Embauche un ouvrier du maïs : sa case est sous le champ de maïs.", z.C(), true
			}
		}
	}
	if p.Served < 3 {
		if len(pl.Carry) == 0 {
			if bleShelf.Stock < 6 {
				return "Marche dans le champ de maïs pour récolter.", p.Station("mais").Body.C(), true
			}
		} else if bleShelf.Stock < bleShelf.StockMax {
			return "Dépose le maïs sur l'étal (la zone au-dessus du comptoir).", bleShelf.Zone.C(), true
		}
	}
	for _, q := range p.Stations {
		if q.Kind == sim.Dock && gs.DockActive(q) && gs.Stats.Delivered == 0 {
			return "Dépose des produits sur le quai du camion (au bord de la route) : il les emmène.", q.Zone.C(), true
		}
	}
	return "", V{}, false
}

func (g *game) drawGuide(dst *ebiten.Image, p *sim.Place) {
	_, tgt, ok := g.hint()
	if !ok {
		return
	}
	pl := g.sim.Player.Pos
	d := tgt.Sub(pl)
	if d.Len() < 90 {
		return
	}
	n := d.Norm()
	// flèche autour du joueur
	c := pl.Add(n.Mul(70 + 8*math.Sin(g.t*6)))
	side := V{X: -n.Y, Y: n.X}
	polygon(dst, []V{c.Add(n.Mul(22)), c.Add(side.Mul(16)).Sub(n.Mul(8)), c.Sub(side.Mul(16)).Sub(n.Mul(8))}, rgba(0xffe066, 0.95))
	// flèche qui rebondit au-dessus de la cible
	by := tgt.Y - 90 - 14*math.Abs(math.Sin(g.t*4))
	polygon(dst, []V{{X: tgt.X - 24, Y: by - 30}, {X: tgt.X + 24, Y: by - 30}, {X: tgt.X, Y: by}}, rgb(0xffe066))
	polygon(dst, []V{{X: tgt.X - 12, Y: by - 60}, {X: tgt.X + 12, Y: by - 60}, {X: tgt.X + 12, Y: by - 30}, {X: tgt.X - 12, Y: by - 30}}, rgb(0xffe066))
}

// ---------------------------------------------------------------- HUD

func (g *game) moneyBox(dst *ebiten.Image, showRate bool) {
	roundRect(dst, 20, 18, 380, 92, 22, rgba(0x2b2140, 0.82))
	coin(dst, 66, 56, 24)
	sayFit(dst, money(g.sim.Money), 104, 52, 42, true, -1, 280, rgb(0xffe066))
	if showRate {
		say(dst, rateText(g.sim.Rate()), 106, 90, 20, false, -1, rgb(0xd8d0f0))
	}
	if g.panel == panelNone {
		g.addButton(20, 18, 380, 92, func() { g.openGains() }) // (clic sur l'argent : les gains par lieu)
	}
}

// ---------------------------------------------------------------- gains par lieu

type gainRow struct {
	id         string
	perMin, pc float64
}

type gainsView struct {
	rows []gainRow
	span float64 // secondes vraiment couvertes (au plus 10 min)
}

// gainNames : le nom d'un lieu dans le tableau des gains.
var gainNames = map[string]string{"aeroport": "Aéroport", "animalerie": "Animalerie", "veto": "Clinique vétérinaire", "cirque": "Cirque", "italien": "Restaurant italien", "mer": "Restaurant de la mer", "grand": "Grand Restaurant", "sylvi": "Sylviculteur", "papeterie": "Papeterie", "bricolage": "Bricolage", "hotel": "Hôtel", "meubles": "Meubles", "creperie": "Crêperie", "ferme": "Ma ferme", "super": "Supermarché", "cremerie": "Crèmerie", "exotique": "Ferme exotique",
	"boulangerie": "Boulangerie", "glacier": "Glacier", "port": "Port", "elevage": "Ferme d'élevage", "boucherie": "Boucherie",
	"domaine": "Le domaine", "patisserie": "Pâtisserie", "pates": "Fabrique de pâtes", "sauciere": "La Saucière", "parc": "Parc d'attractions", "pizzeria": "Pizzeria", "salon": "Salon de coiffure", "zoo": "Zoo", "aqua": "Centre aquatique", "palais": "Palais des Douceurs", "mine": "La mine", "bijouterie": "Bijouterie", "japon": "Restaurant japonais", "fleuriste": "Fleuriste", "teinturerie": "Teinturerie", "parfumerie": "Parfumerie", "filature": "Filature", "mode": "Maison de la Mode", "herbo": "Herboristerie", "pharma": "Pharmacie"}

// openGains : la photo des gains des 10 dernières minutes, prise à l'ouverture
// (elle ne bouge plus tant que la page reste ouverte).
func (g *game) openGains() {
	by, span := g.sim.EarningsByPlace(600)
	total := 0.0
	for _, v := range by {
		total += v
	}
	var rows []gainRow
	for _, p := range g.sim.Places {
		if !p.Owned || !p.EarnsMoney() {
			continue // (l'école, la ferme d'élevage : elles ne rapportent pas d'argent)
		}
		r := gainRow{id: p.ID, perMin: by[p.ID] / span * 60}
		if total > 0 {
			r.pc = 100 * by[p.ID] / total
		}
		rows = append(rows, r)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].perMin > rows[j].perMin })
	g.gains = gainsView{rows: rows, span: span}
	g.openPanel(panelGains)
}

func (g *game) drawGains(dst *ebiten.Image) {
	rows := g.gains.rows
	const rh = 46.0
	w, h := math.Min(1200, scr.VW-80), 330+float64(len(rows)+1)*(rh+6)
	h = math.Min(h, scr.VH-40) // (10/12, demande : trop de lieux pour la hauteur → un ascenseur)
	x, y := g.panelFrame(dst, "Gains par lieu", w, h)
	// les lignes des lieux qui tiennent entre l'en-tête et le total (le total reste en bas, toujours visible)
	// (14/12 : l'ancien calcul gardait 68 points de trop → l'ascenseur dès deux lieux ; le total, sous la
	// dernière ligne, doit finir au-dessus de « Fermer » (y+h-190), l'en-tête commençant à y+70)
	vis := max(1, int((h-190-70-rh-10)/(rh+6))-1)
	scroll := len(rows) > vis
	all := rows
	mins := int(math.Round(g.gains.span / 60))
	sub := tr.F("Calculé sur les {n} dernières minutes de jeu (sans le temps où le jeu était fermé).", "n", itoa(mins))
	if mins <= 1 {
		sub = tr.T("Calculé sur la dernière minute de jeu (sans le temps où le jeu était fermé).")
	}
	say(dst, sub, x+w/2, y+34, 20, false, 0, rgb(0x5a4a3a))
	tx, tw := x+40, w-80
	if scroll {
		tw -= 140 // (la colonne de l'ascenseur, à droite)
	}
	cols := []float64{0.34, 0.22, 0.24, 0.20} // largeur des colonnes
	head := []string{"Lieu", "Gain par minute", "Gain estimé en 10 minutes", "% des gains totaux"}
	cell := func(i int) (float64, float64) {
		cx := tx
		for k := 0; k < i; k++ {
			cx += cols[k] * tw
		}
		return cx, cols[i] * tw
	}
	ty := y + 70
	for i, t := range head {
		cx, cw := cell(i)
		roundRect(dst, cx, ty, cw-6, rh, 10, rgba(0x8a5a33, 0.25))
		if i == 0 {
			sayFit(dst, t, cx+16, ty+rh/2, 20, true, -1, cw-30, rgb(0x3b2a10))
		} else {
			sayFit(dst, t, cx+cw/2-3, ty+rh/2, 20, true, 0, cw-20, rgb(0x3b2a10))
		}
	}
	total := 0.0
	line := func(ry float64, name string, perMin, pc float64, c uint32, bold bool, bg color.Color) {
		roundRect(dst, tx, ry, tw-6, rh, 10, bg)
		col := rgb(c)
		cx, cw := cell(0)
		sayFit(dst, name, cx+16, ry+rh/2, 21, true, -1, cw-30, col)
		cx, cw = cell(1)
		say(dst, money(perMin), cx+cw/2-3, ry+rh/2, 21, bold, 0, col)
		cx, cw = cell(2)
		say(dst, money(perMin*10), cx+cw/2-3, ry+rh/2, 21, bold, 0, col)
		cx, cw = cell(3)
		say(dst, ftoa(pc, 1)+pcSuffix(), cx+cw/2-3, ry+rh/2, 21, bold, 0, col)
	}
	if scroll { // (molette, boutons « Haut » / « Bas » et une glissière, comme la prévention de la caserne)
		maxS := len(rows) - vis
		top, bot := ty+rh+6, ty+float64(vis+1)*(rh+6)-6
		if g.hover(tx, top, w-80, bot-top) {
			if wy := g.wheelAcc; wy > 0 {
				g.gainScroll--
			} else if wy < 0 {
				g.gainScroll++
			}
			g.wheelAcc = 0
		}
		g.gainScroll = max(0, min(maxS, g.gainScroll))
		cw := 120.0
		cx := x + w - 40 - cw
		g.btn(dst, "Haut", cx, top, cw, 50, 0x8a6a3a, g.gainScroll > 0, func() { g.gainScroll-- })
		g.btn(dst, "Bas", cx, bot-50, cw, 50, 0x8a6a3a, g.gainScroll < maxS, func() { g.gainScroll++ })
		gy, gh := top+60, bot-50-10-(top+60)
		if gh > 20 {
			roundRect(dst, cx+cw/2-10, gy, 20, gh, 10, rgb(0xd8c8aa))
			kh := math.Max(30, gh*float64(vis)/float64(len(rows)))
			roundRect(dst, cx+cw/2-10, gy+(gh-kh)*float64(g.gainScroll)/float64(maxS), 20, kh, 10, rgb(0x8a6a3a))
		}
		rows = rows[g.gainScroll : g.gainScroll+vis]
	} else {
		g.gainScroll = 0
	}
	for _, r := range all { // (le total : tous les lieux, même ceux qu'on ne voit pas)
		total += r.perMin
	}
	for i, r := range rows {
		ry := ty + float64(i+1)*(rh+6)
		name := gainNames[r.id]
		if name == "" { // (un nouveau lieu : son nom)
			name = g.sim.Place(r.id).Name
		}
		line(ry, name, r.perMin, r.pc, 0x3b2a10, false, rgba(0xf3e6cc, 1))
		roundRect(dst, tx, ry+6, 6, rh-12, 3, rgb(busCols[r.id])) // (la couleur du lieu)
	}
	ry := ty + float64(len(rows)+1)*(rh+6)
	line(ry, tr.T("Total"), total, 100, 0x1e5e3a, true, rgba(0x2fa86b, 0.25))
	if total == 0 {
		say(dst, "Rien n'a encore été vendu depuis l'ouverture du jeu.", x+w/2, ry+rh+30, 20, false, 0, rgb(0x7a3a2a))
	}
	g.btn(dst, "Fermer", x+w/2-150, y+h-190, 300, 76, 0x2fa86b, true, func() { g.closePanel() })
}

// pcSuffix : « % » (avec une espace en français).
func pcSuffix() string {
	if tr.English() {
		return "%"
	}
	return "\u202f%"
}

// btn dessine un bouton et l'enregistre pour les clics.
func (g *game) btn(dst *ebiten.Image, label string, x, y, w, h float64, col uint32, enabled bool, fn func()) {
	c := col
	if !enabled {
		c = 0x8a8a8a
	}
	hv := g.hover(x, y, w, h) && enabled
	roundRect(dst, x, y+5, w, h, h*0.3, shade(c, 0.6))
	yy := y
	if hv {
		yy -= 2
	}
	roundRect(dst, x, yy, w, h, h*0.3, rgb(c))
	if hv {
		roundRect(dst, x, yy, w, h, h*0.3, rgba(0xffffff, 0.15))
	}
	sayFit(dst, label, x+w/2, yy+h/2, math.Min(30, h*0.45), true, 0, w-20, rgb(0xffffff))
	if enabled {
		g.addButton(x, y, w, h, fn)
		if label == "Quitter" || label == "Oui, tout effacer" {
			g.btns[len(g.btns)-1].danger = true
		}
	}
}

func (g *game) drawHUD(dst *ebiten.Image) {
	g.drawItemNames(dst)
	g.moneyBox(dst, true)
	// (les boutons de droite restent serrés : l'objectif, à gauche, ne doit pas passer dessous)
	x := scr.VW - 20
	if !isWeb { // quitter (Échap) : une porte
		x -= 72
		g.btn(dst, "", x, 24, 64, 70, 0xd9534f, true, func() { g.openPanel(panelQuit) })
		rect(dst, x+20, 24+17, 24, 36, rgb(0xffffff))
		rect(dst, x+24, 24+21, 16, 32, rgb(0x8a3a2a))
		circle(dst, x+36, 24+37, 2.5, rgb(0xffd23f))
	}
	x -= 204
	g.soundButtons(dst, x, 24)
	x -= 196
	g.btn(dst, "Ville  [Tab]", x, 24, 186, 70, 0x5b7fd6, true, func() { g.goMap() })
	x -= 82 // (28/12 : plus de bouton « Badges » ; ils sont au musée, et B ouvre leur page)
	g.btn(dst, "?", x, 24, 72, 70, 0x9b6bd6, true, func() { g.openPanel(panelPlaceHelp) })
	// raccourci : la mairie (il s'illumine quand on peut acheter)
	x -= 90
	g.roundShortcut(dst, x, 24, g.canBuyMairie() || g.hasPoints(), func(cx, cy float64) {
		// petite mairie
		rect(dst, cx-18, cy-4, 36, 22, rgb(0x5b7fd6))
		polygon(dst, []V{{X: cx - 24, Y: cy - 2}, {X: cx, Y: cy - 20}, {X: cx + 24, Y: cy - 2}}, rgb(0x2b4a8a))
		rect(dst, cx-5, cy+6, 10, 12, rgb(0x6e4322))
		rect(dst, cx-1, cy-34, 2, 16, rgb(0x555555))
		polygon(dst, []V{{X: cx + 1, Y: cy - 34}, {X: cx + 14, Y: cy - 30}, {X: cx + 1, Y: cy - 26}}, rgb(0x2045a8))
	}, func() { g.openPanel(panelMairie) })
	g.tutoMairie = [4]float64{x + 3, 24, 70, 70}
	// (le personnage s'ouvre au vestiaire, dans la zone du joueur, ou avec P)
	if !g.sim.Cur.NoRep() { // (pas de réputation à la ferme d'élevage ni au restaurant)
		g.repBox(dst, g.sim.Cur, 416, 18) // à droite de l'argent, pour ne pas cacher les champs
	}
	g.drawGoal(dst, 672, 18)
	g.drawOrderHUD(dst, 20, 124)
	g.policeHUD(dst)
	g.fretHUD(dst)
	g.prisonHUD(dst)
	g.caserneHUD(dst)
	g.biblioHUD(dst)
	g.museeHUD(dst)
	g.zooHUD()

	// alerte : clients en attente sans caissière
	p := g.sim.Cur
	// conseil du moment
	if txt, _, _ := g.hint(); txt != "" && g.tuto == 0 {
		w := textWidth(txt, 30, true) + 70
		y := scr.VH - 110
		roundRect(dst, scr.VW/2-w/2, y, w, 70, 35, rgba(0x2b2140, 0.85))
		say(dst, txt, scr.VW/2, y+35, 30, true, 0, rgb(0xffffff))
	}
	// petit rappel des contrôles
	if g.sim.Stats.Played < 240 {
		hint := "Se déplacer : flèches, ZQSD ou clic maintenu · Zoom : + et - (ou molette) · F11 : plein écran"
		if isWeb {
			hint = "Se déplacer : doigt (ou clic) maintenu, flèches, ZQSD · Zoom : pincer, + et - (ou molette)"
		}
		hs := 20.0
		if scr.Small {
			hs = 30
		}
		say(dst, hint, scr.VW/2, scr.VH-24, hs, false, 0, rgba(0x1e2a12, 0.8))
	}
	_ = p
}

// drawQuitPanel : « Quitter le jeu ? » (Échap, ou la porte en haut à droite).
func (g *game) drawQuitPanel(dst *ebiten.Image) {
	w, h := 820.0, 400.0
	x, y := g.panelFrame(dst, "Quitter le jeu ?", w, h)
	say(dst, "Ta partie est enregistrée : tu la retrouveras en relançant le jeu.", x+w/2, y+70, 24, false, 0, rgb(0x5a4a3a))
	g.btn(dst, "Quitter", x+w/2-320, y+140, 280, 80, 0xd9534f, true, func() {
		g.save()
		g.quit = true
	})
	g.btn(dst, "Continuer", x+w/2+40, y+140, 280, 80, 0x2fa86b, true, func() { g.closePanel() })
}

// drawTempWarn : le jeu a été lancé sans extraire le zip.
func (g *game) drawTempWarn(dst *ebiten.Image) {
	w, h := 1100.0, 520.0
	x, y := g.panelFrame(dst, "Attention : extrais le jeu !", w, h)
	lines := wrap("Le jeu a été lancé directement depuis le fichier .zip. Windows l'a mis dans un dossier temporaire, qu'il efface ensuite. Pour cette fois, ta partie est enregistrée dans un dossier sûr de Windows. Pour la suite : ferme le jeu, fais un clic droit sur le .zip, « Extraire tout », puis lance ToutUneVille.exe depuis le dossier extrait.", 25, w-120, false)
	for i, l := range lines {
		say(dst, l, x+60, y+50+float64(i)*38, 25, false, -1, rgb(0x5a4a3a))
	}
	g.btn(dst, "Compris !", x+w/2-150, y+h-190, 300, 76, 0x2fa86b, true, func() { g.closePanel() })
}

// soundButtons : trois boutons : couper tous les sons sauf le téléphone,
// la sonnerie du téléphone (commandes), la musique (pour plus tard).
func (g *game) soundButtons(dst *ebiten.Image, x, y float64) {
	if g.snd == nil {
		return
	}
	sb := g.snd
	one := func(bx float64, off *bool, icon func(cx, cy float64, c colorRGBA)) {
		c := uint32(0x6a6a8a)
		if *off || sb.muted {
			c = 0x8a5a5a
		}
		g.btn(dst, "", bx, y, 64, 70, c, true, func() {
			*off = !*off
			if !*off {
				sb.muted = false // (rallumer un son rallume le son)
			}
		})
		icon(bx+32, y+35, rgb(0xffffff))
		if *off || sb.muted {
			line(dst, bx+12, y+14, bx+52, y+56, 5, rgb(0xff6b6b))
		}
	}
	// tous les sons (sauf le téléphone) : une pièce
	one(x, &sb.noSmall, func(cx, cy float64, c colorRGBA) {
		circle(dst, cx, cy, 15, rgb(0xffd23f))
		circle(dst, cx, cy, 10, rgb(0xf0b020))
		say(dst, "€", cx, cy+1, 16, true, 0, rgb(0x8a5a00))
	})
	// téléphone : un combiné
	one(x+68, &sb.noPhone, func(cx, cy float64, c colorRGBA) {
		roundRect(dst, cx-16, cy-14, 32, 9, 4, c)
		rect(dst, cx-5, cy-6, 10, 8, c)
		roundRect(dst, cx-18, cy+2, 36, 14, 5, c)
		circle(dst, cx, cy+9, 4, rgb(0x6a6a8a))
	})
	// musique : une note
	one(x+136, &sb.noMusic, func(cx, cy float64, c colorRGBA) {
		ellipse(dst, cx-6, cy+10, 9, 7, c)
		rect(dst, cx+1, cy-16, 4, 26, c)
		polygon(dst, []V{{X: cx + 1, Y: cy - 16}, {X: cx + 14, Y: cy - 10}, {X: cx + 14, Y: cy - 4}, {X: cx + 5, Y: cy - 8}}, c)
	})
}

// ---------------------------------------------------------------- panneaux

// panelFrame dessine le cadre d'une fenêtre et renvoie la zone intérieure.
func (g *game) panelFrame(dst *ebiten.Image, title string, w, h float64) (x, y float64) {
	g.panelBtn0 = len(g.btns) // la main ne vise que les boutons de la fenêtre
	g.panelRect = [4]float64{scr.VW/2 - w/2, scr.VH/2 - h/2, w, h}
	rect(dst, 0, 0, scr.VW, scr.VH, rgba(0x000000, 0.55))
	x = scr.VW/2 - w/2
	y = scr.VH/2 - h/2
	roundRect(dst, x, y+8, w, h, 30, rgb(0x5a4a3a))
	roundRect(dst, x, y, w, h, 30, rgb(0xfff8ea))
	roundRect(dst, x, y, w, 90, 30, rgb(0x8a5a33))
	rect(dst, x, y+60, w, 30, rgb(0x8a5a33))
	say(dst, title, x+w/2, y+46, 44, true, 0, rgb(0xffeab0))
	g.btn(dst, "X", x+w-80, y+15, 60, 60, 0xd9534f, true, func() { g.closePanel() })
	// clic hors de la fenêtre : rien (on bloque)
	return x, y + 90
}

type row struct {
	title, desc string
	lvl, max    int
	cost        float64
	label       string // texte du bouton (sinon le prix)
	ok          bool   // achetable
	icon        func(d *ebiten.Image, x, y float64)
	fn          func()
	header      bool
}

// drawRows dessine une liste défilante de lignes.
func (g *game) drawRows(dst *ebiten.Image, x, y, w, h float64, rows []row) {
	const rh = 118.0
	total := 0.0
	for _, r := range rows {
		if r.header {
			total += 60
		} else {
			total += rh
		}
	}
	maxS := math.Max(0, total-h+20)
	g.scroll = math.Max(0, math.Min(maxS, g.scroll))
	sub := dst.SubImage(rectI(x, y, w, h)).(*ebiten.Image)
	yy := y + 10 - g.scroll
	for _, r := range rows {
		if r.header {
			say(sub, r.title, x+40, yy+32, 28, true, -1, rgb(0x8a5a33))
			yy += 60
			continue
		}
		if yy > y+h || yy+rh < y {
			yy += rh
			continue
		}
		roundRect(sub, x+24, yy, w-48, rh-12, 18, rgb(0xf3e6cc))
		if r.icon != nil {
			roundRect(sub, x+38, yy+12, 82, 82, 16, rgb(0xe6d3ae))
			r.icon(sub, x+79, yy+53)
		}
		tx := x + 140
		say(sub, r.title, tx, yy+30, 28, true, -1, rgb(0x3b2a10))
		lines := wrap(r.desc, 21, w-560, false)
		for i, l := range lines {
			if i < 2 {
				say(sub, l, tx, yy+62+float64(i)*24, 21, false, -1, rgb(0x5a4a3a))
			}
		}
		// niveaux
		if r.max > 1 {
			for k := 0; k < r.max; k++ {
				c := rgb(0xd6c6a6)
				if k < r.lvl {
					c = rgb(0xffb400)
				}
				roundRect(sub, x+w-400+float64(k)*(min(26, 200/float64(r.max))), yy+20, min(20, 200/float64(r.max)-4), 14, 5, c)
			}
		}
		label := r.label
		if label == "" {
			label = money(r.cost)
		}
		bx, by, bw, bh := x+w-250, yy+26, 200.0, 64.0
		visible := by >= y && by+bh <= y+h
		col := uint32(0x2fa86b)
		if !r.ok {
			col = 0xb0a890
		}
		if r.lvl >= r.max && r.max > 0 {
			label = "MAX"
			col = 0xb0a890
		}
		c := col
		roundRect(sub, bx, by+5, bw, bh, 18, shade(c, 0.6))
		hv := g.hover(bx, by, bw, bh) && r.ok && visible
		roundRect(sub, bx, by, bw, bh, 18, rgb(c))
		if hv {
			roundRect(sub, bx, by, bw, bh, 18, rgba(0xffffff, 0.18))
		}
		if r.label == "" && label != "MAX" {
			coin(sub, bx+30, by+bh/2, 13)
			sayFit(sub, label, bx+bw/2+14, by+bh/2, 26, true, 0, bw-60, rgb(0xffffff))
		} else {
			sayFit(sub, label, bx+bw/2, by+bh/2, 26, true, 0, bw-20, rgb(0xffffff))
		}
		if r.ok && visible && r.fn != nil {
			fn := r.fn
			g.addButton(bx, by, bw, bh, fn)
		}
		yy += rh
	}
	// barre de défilement
	if maxS > 0 {
		bh := h * h / total
		by := y + (h-bh)*g.scroll/maxS
		roundRect(dst, x+w-16, by, 8, bh, 4, rgba(0x8a5a33, 0.5))
	}
}

func rectI(x, y, w, h float64) imageRect {
	return imageRect{Min: imagePt{int(cam.X(x)), int(cam.Y(y))}, Max: imagePt{int(cam.X(x + w)), int(cam.Y(y + h))}}
}

// drawMairiePanel : la mairie, c'est la page des points de l'école (avec le
// veilleur de nuit en bandeau, tout en haut).
func (g *game) drawMairiePanel(dst *ebiten.Image) { g.drawPointsPanel(dst) }

// veilleurBand : le veilleur de nuit, sur une ligne.
func (g *game) veilleurBand(dst *ebiten.Image, x, y, w float64) {
	u := sim.MairieUpgrades()[0]
	l := g.sim.Levels[u.Key]
	g.tutoVeil = [4]float64{x, y, w, 84}
	roundRect(dst, x, y, w, 84, 16, rgb(0xe8eef8))
	cx, cy := x+50, y+42
	circle(dst, cx, cy, 26, rgb(0x2b2b5a))
	circle(dst, cx+9, cy-7, 19, rgb(0xe8eef8))
	star(dst, cx-12, cy+10, 6, rgb(0xffe066))
	say(dst, "Veilleur de nuit", x+95, y+26, 24, true, -1, rgb(0x2b3a5a))
	cur := tr.F("Tes employés travaillent pendant ton absence : {n} h maximum (il faut une caissière).", "n", itoa(int(sim.NightHours[min(l, len(sim.NightHours)-1)])))
	if l < u.Max {
		cur += "  " + tr.F("Niveau suivant : {n} h.", "n", itoa(int(sim.NightHours[l+1])))
	}
	tr.Seen(cur)
	sayFit(dst, cur, x+95, y+58, 17, false, -1, w-400, rgb(0x4a5a7a))
	for k := 0; k < u.Max; k++ {
		c := rgba(0x2b3a5a, 0.2)
		if k < l {
			c = rgb(0x5b7fd6)
		}
		roundRect(dst, x+w-330+float64(k)*20, y+34, 14, 14, 4, c)
	}
	if l >= u.Max {
		say(dst, "Maximum", x+w-110, y+42, 22, true, 0, rgb(0x2fa86b))
		return
	}
	cost := u.Cost(l)
	g.btn(dst, money(cost), x+w-210, y+14, 190, 56, 0x2fa86b, g.sim.Money >= cost, func() {
		if g.sim.Buy(u) {
			g.snd.play(sBuy)
		}
	})
}

func (g *game) drawWardrobePanel(dst *ebiten.Image) { g.drawPersoPanel(dst) }

func (g *game) drawWelcome(dst *ebiten.Image) {
	w, h := 900.0, 470.0
	x, y := g.panelFrame(dst, "Bon retour à Clairbourg !", w, h)
	secs := g.welcome.secs
	hh := int(secs) / 3600
	mm := int(secs) / 60 % 60
	dur := tr.F("{m} min", "m", itoa(mm))
	if hh > 0 {
		m := itoa(mm)
		if mm < 10 {
			m = "0" + m // (« 1 h 05 », pas « 1 h 5 »)
		}
		dur = tr.F("{h} h {m}", "h", itoa(hh), "m", m)
	}
	say(dst, tr.F("Pendant ton absence ({duree}) :", "duree", dur), x+w/2, y+60, 30, false, 0, rgb(0x5a4a3a))
	if g.welcome.amount > 0 {
		coin(dst, x+w/2-textWidth("+"+money(g.welcome.amount), 56, true)/2-36, y+140, 26)
		say(dst, "+"+money(g.welcome.amount), x+w/2+14, y+140, 56, true, 0, rgb(0x2fa86b))
		say(dst, "Tes employés ont bien travaillé.", x+w/2, y+210, 26, false, 0, rgb(0x5a4a3a))
	} else {
		for i, l := range wrap("Personne n'a encaissé les clients. Embauche une caissière pour gagner de l'argent même quand le jeu est fermé.", 28, w-120, false) {
			say(dst, l, x+w/2, y+130+float64(i)*38, 28, false, 0, rgb(0x5a4a3a))
		}
	}
	g.btn(dst, "Super !", x+w/2-130, y+h-180, 260, 76, 0x2fa86b, true, func() { g.closePanel() })
}

func (g *game) drawHelp(dst *ebiten.Image) {
	w, h := math.Min(1500, scr.VW-80), 960.0
	if scr.Small {
		w = math.Min(2300, scr.VW-80)
	}
	x, y := g.panelFrame(dst, "Comment jouer", w, h)
	g.langButton(dst, x+20, y-75)
	// deux onglets : l'aide, les touches du clavier
	for i, lbl := range []string{"Aide", "Touches"} {
		i := i
		col := uint32(0x8a9ab8)
		if g.helpTab == i {
			col = 0x5b8bd9
		}
		g.btn(dst, lbl, x+w/2-310+float64(i)*320, y+10, 300, 56, col, true, func() { g.helpTab = i })
	}
	y += 70
	h -= 70
	if g.helpTab == 1 {
		g.drawKeysTab(dst, x, y, w, h)
		return
	}
	if screenTipUseful() { // téléphone ou tablette, dans le navigateur : jouer en plein écran
		g.btn(dst, "Plein écran", x+w-330, y-75, 230, 56, 0x2fa86b, true, func() {
			g.closePanel()
			showScreenTip()
		})
	}
	lines := []string{
		"• Déplace-toi avec les flèches (ou ZQSD, ou la souris). Carte et menus : une main suit les flèches ; reste sur un bouton (ou Entrée).",
		"• Marche dans un champ mûr pour récolter. Ce que tu portes s'empile dans tes bras.",
		"• Chaque champ commence avec une seule pousse : achète les suivantes sur la case « +1 ».",
		"• Dépose la marchandise sur la zone claire au-dessus d'un étal : les clients se servent.",
		"• Les clients paient à la caisse… s'il y a quelqu'un pour encaisser !",
		"• Bâtiments (moulins, poulailler, étable…) : dépose les ingrédients à gauche (bleu), ramasse à droite.",
		"• Arrête-toi sur une zone à vendre (pointillés jaunes) : ton argent s'y verse petit à petit.",
		"• À côté des bâtiments : « Niveau » (plus rapide) et « Stock + » (stocks plus grands).",
		"• Chaque zone a ses ouvriers (case sous le champ). Les quais des camions : un drone par étal, ou toi.",
		"• L'école (offerte) forme des élèves : chacun qui part te donne un point, à répartir dans tes lieux depuis la mairie.",
		"• Zone grise réservée au joueur : hélicoptère vers les autres lieux, vestiaire (personnage), kiosque à journaux (historique). Sur ordinateur, tous les raccourcis du clavier sont dans l'onglet « Touches ».",
		"• Tu n'arrives pas à te débarrasser de quelque chose ? Arrête-toi au compost, tout à droite.",
		"• Supermarché, boulangerie, crèmerie, glacier (sur la carte) : chacun a son quai à la ferme, un camion y emmène les produits.",
		"• La réputation (étoiles) monte avec les clients contents et attire du monde. B : tes badges.",
		"• Fêtes du mois (sur la carte, sous le personnage) : chaque jour de la fête, tire un trésor à la roue ; il se cache dans un de tes lieux ou une de tes pages : trouve-le et clique dessus.",
		"• Le jeu se sauvegarde tout seul. F11 : plein écran ou fenêtre. M : couper le son. « , ? » : cette aide. Échap : quitter.",
	}
	if isWeb {
		lines[len(lines)-1] = "• Le jeu se sauvegarde tout seul. F11 : plein écran ou fenêtre. M : couper le son. « , ? » : cette aide." // (pas d'Échap pour quitter dans un navigateur)
		lines[0] = "• Déplace-toi en gardant le doigt posé (ou la souris, les flèches, ZQSD). Pince à deux doigts pour zoomer. Menus : touche le bouton."
		// (30/12, demande : le dire dans l'aide)
		lines = append(lines[:len(lines)-1], "• Le navigateur met le jeu en pause quand sa page est cachée (autre onglet, navigateur réduit, écran éteint, autre application) : à ton retour, ce temps compte comme une absence (veilleur de nuit).", lines[len(lines)-1])
	}
	// Chaque point est coupé à la largeur de la fenêtre ; s'il n'y a pas la place, l'aide
	// continue sur une autre page (petits écrans, où le texte est plus gros).
	size, lh, gap := 22.0, 34.0, 11.0
	if scr.Small {
		size, lh, gap = 36, 50, 14
	}
	room := h - 190 - 34 - 10
	var pages [][][]string
	var page [][]string
	used := 0.0
	for _, l := range lines {
		rows := wrap(l, size, w-100, false)
		need := float64(len(rows))*lh + gap
		if used+need > room && len(page) > 0 {
			pages = append(pages, page)
			page, used = nil, 0
		}
		page = append(page, rows)
		used += need
	}
	pages = append(pages, page)
	if g.helpPage >= len(pages) {
		g.helpPage = len(pages) - 1
	}
	yy := y + 34
	for _, rows := range pages[g.helpPage] {
		for i, r := range rows {
			if i > 0 {
				r = "   " + r
			}
			say(dst, r, x+50, yy, size, false, -1, rgb(0x3b2a10))
			yy += lh
		}
		yy += gap
	}
	if g.helpPage > 0 {
		g.btn(dst, "← Retour", x+50, y+h-190, 260, 76, 0x8a7a6a, true, func() { g.helpPage-- })
	}
	if g.helpPage == len(pages)-1 { // (dernière page : revoir le tutoriel, sans rien effacer)
		bx := x + 50
		if g.helpPage > 0 {
			bx = x + w - 410
		}
		g.btn(dst, "Revoir le tutoriel", bx, y+h-190, 360, 76, 0xd4a017, true, func() {
			g.closePanel()
			g.goMap()
			g.setTuto(tutoMap)
		})
	} else if len(pages) > 1 {
		say(dst, strconv.Itoa(g.helpPage+1)+" / "+strconv.Itoa(len(pages)), x+w-150, y+h-152, 30, true, 0, rgb(0x8a5a33))
	}
	if g.helpPage < len(pages)-1 {
		g.btn(dst, "Suite →", x+w/2-150, y+h-190, 300, 76, 0x5b8bd9, true, func() { g.helpPage++ })
		return
	}
	g.btn(dst, "C'est parti !", x+w/2-150, y+h-190, 300, 76, 0x2fa86b, true, func() { g.closePanel() })
}

// keyRows : les raccourcis du clavier (onglet « Touches » de l'aide), touche → action.
var keyRows = [][2]string{
	{"Flèches, ZQSD, WASD", "Se déplacer (ou clic maintenu)"},
	{"Molette, + et −", "Zoomer"},
	{"Tab", "Carte de la ville"},
	{"1 à 9, 0", "Lieux du haut de la carte (modifiables sur la carte)"},
	{"U", "Aller au musée"},
	{"E ou K", "Aller à l'école"},
	{"R ou G", "Prison : les améliorations"},
	{"C", "Commissariat : vidéosurveillance"},
	{"O", "Commissariat : patrouilles"},
	{"I ou F", "Caserne de pompiers"},
	{"H", "Hôpital (bientôt)"},
	{"J", "Historique (les 10 derniers événements)"},
	{"V ou T", "Mairie : les points de l'école"},
	{"P", "Personnage"},
	{"B", "Badges (exposés au musée)"},
	{"$", "Le comptable : le tableau des gains"},
	{"? ou F1", "L'aide"},
	{"M", "Couper le son"},
	{"F11", "Plein écran ou fenêtre"},
	{"Entrée", "Appuyer sur le bouton sous la main"},
	{"Échap", "Fermer une fenêtre (ou quitter le jeu)"},
}

// drawKeysTab : les touches du clavier, sur deux colonnes.
func (g *game) drawKeysTab(dst *ebiten.Image, x, y, w, h float64) {
	half := (len(keyRows) + 1) / 2
	cw := (w - 100) / 2
	rowH := math.Min(64, (h-230)/float64(half))
	for i, r := range keyRows {
		cx := x + 40 + float64(i/half)*(cw+20)
		ry := y + 20 + float64(i%half)*rowH
		roundRect(dst, cx, ry, cw, rowH-8, 12, rgb(0xf1e6d2))
		roundRect(dst, cx+8, ry+6, 190, rowH-20, 10, rgb(0x2b2140))
		sayFit(dst, r[0], cx+103, ry+(rowH-8)/2, 19, true, 0, 176, rgb(0xffe066))
		sayFit(dst, r[1], cx+215, ry+(rowH-8)/2, 19, false, -1, cw-230, rgb(0x3b2a10))
	}
	g.btn(dst, "C'est parti !", x+w/2-150, y+h-190, 300, 76, 0x2fa86b, true, func() { g.closePanel() })
}

// lowerTr : « Lieux à moitié prix » → « lieux à moitié prix » (après traduction).
func lowerTr(s string) string {
	s = tr.T(s)
	r := []rune(s)
	if strings.HasPrefix(s, "The ") {
		return "the " + s[4:]
	}
	if len(r) == 0 || tr.English() {
		return s
	}
	return strings.ToLower(string(r[:1])) + string(r[1:])
}

// langButton : le bouton du choix de la langue (écrit dans les deux langues,
// pour qu'on le trouve même dans une langue qu'on ne lit pas).
func (g *game) langButton(dst *ebiten.Image, x, y float64) {
	g.btn(dst, "Langue / Language", x, y, 300, 60, 0x5b8bd9, true, func() { g.openPanel(panelLang) })
}

// flagButtons : un petit bouton rond par langue (son drapeau), de droite à
// gauche à partir de (x, cy) ; la langue choisie est entourée de jaune.
func (g *game) flagButtons(dst *ebiten.Image, x, cy float64) {
	const r = 30.0
	ls := tr.Languages()
	for i := len(ls) - 1; i >= 0; i-- {
		l := ls[i]
		cx := x - float64(len(ls)-1-i)*(2*r+20)
		hv := g.hover(cx-r, cy-r, 2*r, 2*r)
		circle(dst, cx, cy+4, r+3, rgba(0x000000, 0.25))
		if l.Code == tr.Lang() {
			circle(dst, cx, cy, r+6, rgb(0xffd23f))
		} else if hv {
			circle(dst, cx, cy, r+4, rgba(0xffffff, 0.8))
		}
		circle(dst, cx, cy, r+2, rgb(0xffffff))
		drawFlag(dst, l.Code, cx, cy, r)
		code := l.Code
		g.addButton(cx-r, cy-r, 2*r, 2*r, func() {
			tr.Set(code)
			g.save()
		})
	}
}

// drawFlag : le drapeau d'une langue dans un rond (une langue sans drapeau : son code).
func drawFlag(dst *ebiten.Image, code string, cx, cy, r float64) {
	band := func(x0, y0, x1, y1 float64, c uint32) { circleRect(dst, cx, cy, r, x0, y0, x1, y1, rgb(c)) }
	switch code {
	case "fr": // bleu, blanc, rouge
		band(cx-r, cy-r, cx-r/3, cy+r, 0x0055a4)
		band(cx-r/3, cy-r, cx+r/3, cy+r, 0xffffff)
		band(cx+r/3, cy-r, cx+r, cy+r, 0xef4135)
	case "en": // les États-Unis : 13 bandes, le coin bleu et ses étoiles
		h := 2 * r / 13
		for k := 0; k < 13; k++ {
			c := uint32(0xb22234)
			if k%2 == 1 {
				c = 0xffffff
			}
			band(cx-r, cy-r+float64(k)*h, cx+r, cy-r+float64(k+1)*h, c)
		}
		band(cx-r, cy-r, cx, cy-r+7*h, 0x3c3b6e)
		for j := 0; j < 3; j++ {
			for i := 0; i < 3; i++ {
				circle(dst, cx-r*0.78+float64(i)*r*0.27+float64(j%2)*r*0.13, cy-r*0.62+float64(j)*r*0.25, r*0.045+0.6, rgb(0xffffff))
			}
		}
	default:
		circle(dst, cx, cy, r, rgb(0x5b8bd9))
		say(dst, strings.ToUpper(code), cx, cy, r*0.8, true, 0, rgb(0xffffff))
	}
}

// circleRect : la partie d'un rectangle qui est dans un cercle (tranches fines).
func circleRect(dst *ebiten.Image, cx, cy, r, x0, y0, x1, y1 float64, c color.Color) {
	const step = 1.0
	for x := math.Max(x0, cx-r); x < math.Min(x1, cx+r); x += step {
		mid := x + step/2 - cx
		hh := math.Sqrt(math.Max(0, r*r-mid*mid))
		ya, yb := math.Max(y0, cy-hh), math.Min(y1, cy+hh)
		if yb > ya {
			rect(dst, x, ya, math.Min(step, x1-x)+0.3, yb-ya, c)
		}
	}
}

// drawLangPanel : choisir la langue du jeu (une ligne par fichier de langues/).
func (g *game) drawLangPanel(dst *ebiten.Image) {
	ls := tr.Languages()
	w, h := math.Min(900, scr.VW-80), 140+float64(len(ls))*100
	x, y := g.panelFrame(dst, "Langue / Language", w, h)
	for i, l := range ls {
		code := l.Code
		col := uint32(0x2fa86b)
		if code != tr.Lang() {
			col = 0x5b8bd9
		}
		by := y + 50 + float64(i)*100
		g.btn(dst, l.Name, x+w/2-250, by, 500, 80, col, true, func() {
			tr.Set(code)
			g.closePanel()
		})
		circle(dst, x+w/2-200, by+40, 27, rgb(0xffffff))
		drawFlag(dst, code, x+w/2-200, by+40, 25)
	}
}

// formationTable : la durée d'une formation par niveau, selon l'équipement de la
// classe (étagères de fournitures, vidéoprojecteur), puis la durée réelle du moment.
func (g *game) formationTable(dst *ebiten.Image, x, y, w float64) {
	lw := 430.0
	cw := (w - lw) / 4
	rows := []struct {
		label string
		f     func(l int) float64
	}{
		{"De base", func(l int) float64 { return sim.BaseFormation(l) }},
		{"Avec une étagère", func(l int) float64 { return sim.BaseFormation(l) / 1.15 }},
		{"Avec deux étagères", func(l int) float64 { return sim.BaseFormation(l) / 1.3 }},
		{"Avec deux étagères et un vidéoprojecteur", func(l int) float64 { return sim.BaseFormation(l) / 1.3 / 1.5 }},
		{"Temps réel actuel (tes étagères, vidéoprojecteurs et points université)", func(l int) float64 { return g.sim.FormationTime(l) }},
	}
	const rh = 40.0
	// en-tête : les quatre niveaux
	roundRect(dst, x, y, lw-6, rh, 10, rgba(0x8a5a33, 0.25))
	say(dst, "Temps de formation", x+16, y+rh/2, 20, true, -1, rgb(0x3b2a10))
	for l := 0; l < 4; l++ {
		cx := x + lw + float64(l)*cw
		roundRect(dst, cx, y, cw-6, rh, 10, rgba(levelColUI(l), 0.45))
		say(dst, pointTabs[l].name, cx+cw/2-3, y+rh/2, 20, true, 0, rgb(0x3b2a10))
	}
	for i, r := range rows {
		ry := y + float64(i+1)*(rh+6)
		last := i == len(rows)-1
		bg, col := rgba(0xf3e6cc, 1), rgb(0x3b2a10)
		if last {
			bg, col = rgba(0x2fa86b, 0.25), rgb(0x1e5e3a)
		}
		h := rh
		if last {
			h = rh + 22 // (l'intitulé tient sur deux lignes)
		}
		roundRect(dst, x, ry, w-6, h, 10, bg)
		if ls := wrap(r.label, 18, lw-30, last); last && len(ls) > 1 {
			for k, l := range ls[:2] {
				say(dst, l, x+16, ry+h/2-11+float64(k)*22, 18, true, -1, col)
			}
		} else {
			sayFit(dst, r.label, x+16, ry+rh/2, 19, last, -1, lw-30, col)
		}
		for l := 0; l < 4; l++ {
			txt := duration(r.f(l))
			if last { // le vidéoprojecteur, classe par classe : la moyenne des classes ouvertes du niveau
				if with, open := g.sim.VideoShare(l); with > 0 {
					t := r.f(l)
					txt = duration((float64(with)*t/1.5 + float64(open-with)*t) / float64(open))
				}
			}
			sayFit(dst, txt, x+lw+float64(l)*cw+cw/2-3, ry+h/2, 20, true, 0, cw-16, col)
		}
	}
}

// duration : une durée lisible (8:42 ; 1:20:00 au-delà d'une heure).
func duration(sec float64) string {
	sec = math.Round(sec)
	if sec >= 3600 {
		h := int(sec) / 3600
		rest := clock(sec - float64(h*3600))
		if len(rest) < 5 {
			rest = "0" + rest
		}
		return itoa(h) + ":" + rest
	}
	return clock(sec)
}

// drawSchoolHelp : l'aide de l'école (temps de formation, échecs).
func (g *game) drawSchoolHelp(dst *ebiten.Image) {
	w, h := math.Min(1300, scr.VW-80), math.Min(1060, scr.VH-16)
	x, y := g.panelFrame(dst, "L'école", w, h)
	// (21/12) un onglet pour l'école, puis un par niveau : à quoi servent ses points
	for i, lbl := range []string{"L'école", "Primaire", "Collège", "Lycée", "Université"} {
		i := i
		col := uint32(0x8a9ab8)
		if g.schoolTab == i {
			col = 0x5b8bd9
		}
		bw := (w - 120) / 5
		g.btn(dst, lbl, x+60+float64(i)*bw, y+10, bw-16, 56, col, true, func() { g.schoolTab = i })
	}
	y += 70
	h -= 70
	if g.schoolTab > 0 {
		// (21/12 : une ligne par lieu) la taille du texte s'adapte pour que tout tienne
		uses := schoolPointUses(g.schoolTab - 1)
		size, lh, gap := 23.0, 34.0, 14.0
		for size > 15 {
			n := 0.0
			for k, t := range uses {
				n += float64(len(wrap(t, size, w-140, k == 0)))
			}
			if 40+n*lh+float64(len(uses))*gap+60 <= h-180 {
				break
			}
			size--
			lh, gap = size*1.45, size*0.5
		}
		yy := y + 40
		for k, t := range uses {
			for _, l := range wrap(t, size, w-140, k == 0) {
				say(dst, l, x+70, yy, size, k == 0, -1, rgb(0x3b2a10))
				yy += lh
			}
			yy += gap
		}
		sayFit(dst, "Certains de ces lieux ne sont peut-être pas encore à toi : leurs usages t'attendront.", x+w/2, yy+30, 21, false, 0, w-120, rgb(0x8a7a6a))
		g.btn(dst, "Compris !", x+w/2-150, y+h-170, 300, 70, 0x2fa86b, true, func() { g.closePanel() })
		return
	}
	roundRect(dst, x+40, y+10, w-80, 96, 18, rgb(0xd9534f))
	say(dst, "L'école ne fonctionne que quand le jeu est ouvert.", x+w/2, y+44, 34, true, 0, rgb(0xffffff))
	say(dst, "Hors ligne, tes lieux ne te rapportent que de l'argent : pas d'élèves, pas de points.", x+w/2, y+84, 22, false, 0, rgb(0xffffff))
	lines := []string{
		"• Les élèves arrivent à l'accueil : accompagne-les jusqu'à une table libre d'une classe qui a un prof.",
		"• Chaque élève qui finit sa formation te donne un point du niveau de sa classe.",
		"• Primaire → points Ouvrier, Collège → Marketing, Lycée → Comptable, Université → Formation.",
		"• Les points se répartissent à la mairie (V), lieu par lieu, onglet par onglet.",
		"• Les fournitures (étagères) font travailler les classes plus vite.",
	}
	for i, l := range lines {
		say(dst, l, x+50, y+135+float64(i)*33, 22, false, -1, rgb(0x3b2a10))
	}
	g.formationTable(dst, x+40, y+300, w-80)
	ty := y + 460
	f := g.sim.FailChance()
	say(dst, tr.F("Échec : 1 élève sur {n} rate sa formation (il repart avec un point du niveau d'en dessous, rien au primaire).", "n", itoa(int(math.Round(1/f)))), x+w/2, ty+150, 21, false, 0, rgb(0x7a3a2a))
	say(dst, "La Pédagogie (points Université) réduit les échecs ; la Formation accélère toutes les classes.", x+w/2, ty+188, 21, false, 0, rgb(0x5a4a3a))
	// le conseil (comme dans les pages « ? » des autres lieux)
	tip := wrap("Conseil : acheter une ou deux tables au plus vite, puis économiser pour acheter la secrétaire, afin de ne plus avoir à faire des allers et retours constants et de pouvoir s'occuper de la ferme. Par la suite, acheter toutes les classes de primaire avant celles du collège. Penser à acheter au moins un surveillant.", 21, w-140, true)
	tyy := ty + 232
	roundRect(dst, x+50, tyy-20, w-100, float64(len(tip))*30+12, 12, rgb(0xfff0c2))
	for i, l := range tip {
		say(dst, l, x+70, tyy+float64(i)*30, 21, true, -1, rgb(0x6a4a10))
	}
	g.btn(dst, "Compris !", x+w/2-150, y+h-170, 300, 70, 0x2fa86b, true, func() { g.closePanel() })
}

// ---------------------------------------------------------------- carte

type tile struct {
	id, name, status string
	place            string
	open             bool
	col              uint32
	fn               func()
}

func (g *game) drawMap(dst *ebiten.Image) {
	t := g.t
	// fond : prairie et rivière
	rect(dst, 0, 0, scr.VW, scr.VH, rgb(0x9fd27a))
	for i := 0; i < 60; i++ {
		x := math.Mod(float64(i)*397.3, scr.VW)
		y := math.Mod(float64(i)*211.7, scr.VH)
		circle(dst, x, y, 30+math.Mod(float64(i)*13.1, 40), rgba(0x8cc56a, 0.6))
	}
	// berges de sable de la rivière
	var bank []V
	for k := 0; k <= 40; k++ {
		y := float64(k) / 40 * scr.VH
		bank = append(bank, V{X: scr.VW - 156 + math.Sin(y/120+t*0.2)*30, Y: y})
	}
	for k := 40; k >= 0; k-- {
		y := float64(k) / 40 * scr.VH
		bank = append(bank, V{X: scr.VW - 24 + math.Sin(y/120+t*0.2)*30, Y: y})
	}
	polygon(dst, bank, rgb(0xe6d39c))
	var pts []V
	for k := 0; k <= 40; k++ {
		y := float64(k) / 40 * scr.VH
		pts = append(pts, V{X: scr.VW - 140 + math.Sin(y/120+t*0.2)*30, Y: y})
	}
	for k := 40; k >= 0; k-- {
		y := float64(k) / 40 * scr.VH
		pts = append(pts, V{X: scr.VW - 40 + math.Sin(y/120+t*0.2)*30, Y: y})
	}
	polygon(dst, pts, rgb(0x6fb7e6))

	sayOutlined(dst, "Clairbourg", scr.VW/2, 70, 72, 0, rgb(0xffffff), rgb(0x3b6a2a))
	g.moneyBox(dst, true)
	farm := g.sim.Places[0]

	// à gauche : la mairie et le personnage ; à droite : les lieux
	side := []tile{
		{id: "mairie", name: "Mairie", open: true, col: 0x5b7fd6, fn: func() { g.openPanel(panelMairie) }},
		{id: "vetements", name: "Personnage", open: true, col: 0x9b6bd6, fn: func() { g.openPanel(panelWardrobe) }},
		{id: "feves", name: "Fêtes du mois", open: true, col: 0xc8902a, fn: func() { g.openPanel(panelFeves) }}, // (26/12, sa demande : sous la mairie et le personnage)
	}
	// en haut : les lieux qui rapportent de l'argent ou produisent des marchandises ;
	// en bas, à part : ceux qui ne rapportent rien (l'école, la police, la justice, la santé)
	tiles := []tile{
		{id: "ferme", name: "Ma ferme", open: true, col: 0xc0623a, fn: func() { g.goPlace(farm) }},
		g.superTile(),
		g.placeTile("cremerie", "Crèmerie", 0x7fb3d5),
		g.placeTile("exotique", "Ferme exotique", 0x2e9e6a),
		g.placeTile("boulangerie", "Boulangerie", 0xc0623a),
		g.placeTile("glacier", "Glacier", 0x5aa0e0),
		g.placeTile("port", "Port", 0x2b6cd6),
		g.placeTile("elevage", "Ferme d'élevage", 0x8a5a2b),
		g.placeTile("boucherie", "Boucherie", 0xb03a3a),
		g.placeTile("domaine", "Le domaine", 0x7a2a4a),
		g.placeTile("creperie", "Crêperie", 0xd9a55a),
		g.placeTile("patisserie", "Pâtisserie", 0xe0567f),
		g.placeTile("pates", "Fabrique de pâtes", 0x2a7a3a),
		g.placeTile("huilerie", "L'huilerie", 0x8a8a2a),
		g.placeTile("herbo", "Herboristerie", 0x5a8a4a),
		g.placeTile("sauciere", "La Saucière", 0xd4a017),
		g.placeTile("parc", "Parc d'attractions", 0xff8a3d),
		g.placeTile("pharma", "Pharmacie", 0x2f9a6a),
		g.placeTile("pizzeria", "Pizzeria", 0xc0392b),
		g.placeTile("salon", "Salon de coiffure", 0xd2557f),
		g.placeTile("zoo", "Zoo", 0x7a9a2a),
		g.placeTile("aqua", "Centre aquatique", 0x1f9fd8),
		g.placeTile("italien", "Restaurant italien", 0x2a8a3a),
		g.placeTile("palais", "Palais des Douceurs", 0xf49ac1),
		g.placeTile("mine", "La mine", 0x7d6a55),
		g.placeTile("bijouterie", "Bijouterie", 0x9b59b6),
		g.placeTile("japon", "Restaurant japonais", 0xb8322a),
		g.placeTile("fleuriste", "Fleuriste", 0xff6fa8),
		g.placeTile("teinturerie", "Teinturerie", 0x2a5a8a),
		g.placeTile("parfumerie", "Parfumerie", 0x7a4a8a),
		g.placeTile("filature", "Filature", 0x8a5a3a),
		g.placeTile("mode", "Maison de la Mode", 0x2a2a3a),
		g.placeTile("mer", "Restaurant de la mer", 0x1f6fb0),
		g.placeTile("sylvi", "Sylviculteur", 0x4a7a2a),
		g.placeTile("papeterie", "Papeterie", 0x2a4a6a),
		g.placeTile("bricolage", "Bricolage", 0xe07a1f),
		g.placeTile("meubles", "Meubles", 0x7a4a2a),
		g.placeTile("hotel", "Hôtel", 0x7a1f35),
		g.placeTile("grand", "Grand Restaurant", 0x6a1420),
		g.placeTile("aeroport", "Aéroport", 0x2f6fd0),
		g.placeTile("animalerie", "Animalerie", 0xe0803a),
		g.placeTile("veto", "Clinique vétérinaire", 0x2f8ab0),
		g.placeTile("cirque", "Le cirque", 0xc8302a),
	}
	services := []tile{
		g.placeTile("musee", "Musée", 0x6a4a8a),
		g.placeTile("ecole", "École", 0xf1c40f),
		g.placeTile("biblio", "Bibliothèque", 0x8a5a34),
		g.placeTile("commissariat", "Commissariat", 0x2b4f8a),
		g.placeTile("prison", "Prison", 0x5d6d7e),
		g.placeTile("caserne", "Caserne de pompiers", 0xd62d20),
		g.placeTile("hopital", "Hôpital", 0xe74c3c),
	}
	gap := 26.0
	sep := 70.0
	split := 44.0 // l'espace entre les deux parties de la carte
	// (31/12, demande : « retire la forêt au sud de manière à pouvoir grossir les lieux » : autant de colonnes qu'il
	// faut pour les plus grandes tuiles possibles, dans la largeur comme dans la hauteur, jusqu'aux boutons du bas)
	cols, tw := 7, 0.0
	for c := 7; c <= len(tiles); c++ {
		r := float64((len(tiles)+c-1)/c + 1) // (+ la rangée à part)
		w := (scr.VW - 200 - sep - float64(c-1)*gap) / float64(c+1)
		h := (scr.VH - 150 - 190 - split - (r-1)*gap) / r * 300 / 236
		if s := math.Min(300, math.Min(w, h)); s > tw+0.5 {
			cols, tw = c, s
		}
	}
	th := tw * 236 / 300
	rows := (len(tiles) + cols - 1) / cols
	gw := tw + sep + float64(cols)*tw + float64(cols-1)*gap
	x0 := (scr.VW-160)/2 - gw/2
	y0 := 150.0
	g.mapHover = ""
	draw := func(tl tile, x, y float64) {
		id := tl.place
		if tl.id == "ferme" {
			id = "ferme"
		}
		if id != "" {
			if g.mapRects == nil {
				g.mapRects = map[string][4]float64{}
			}
			g.mapRects[id] = [4]float64{x, y, tw, th}
		}
		if id != "" && g.hover(x, y, tw, th) {
			g.mapHover = id // (un chiffre en fait un favori)
		}
		hot := (tl.id == "mairie" && (g.canBuyMairie() || g.hasPoints())) || (tl.id == "vetements" && g.canBuyGear()) || (tl.id == "feves" && g.feveHot()) || (tl.id == "ferme" && g.canBuyPlace(farm))
		if pl := g.sim.Place(tl.place); pl != nil && tl.place != "ferme" {
			hot = (!pl.Owned && g.sim.Money >= g.sim.PriceOf(pl)) || (pl.Owned && g.canBuyPlace(pl))
		}
		if !tl.open {
			hot = false // (un lieu fermé, qu'on ne peut pas encore acheter : le commissariat avant le supermarché)
		}
		if hot {
			glow(dst, x, y, tw, th, g.t)
		}
		roundRect(dst, x+8, y+10, tw, th, 18, rgba(0x1d3a12, 0.22)) // (ombre portée)
		g.drawTile(dst, tl, x, y, tw, th, farm)
		if tl.id == "biblio" && g.bibBooksReady() { // (30/12, demande : des livres à échanger au guichet : un macaron livre, pas le « ! »)
			bookBadge(dst, x+8, y+8, g.t) // (en haut à gauche ; le « ! » reste en haut à droite)
		}
		if hot {
			badge(dst, x+tw-8, y+8, g.t)
			// (21/12, demande d'une testeuse : « je ne vois pas quelle action ») un clic sur le
			// macaron d'un lieu à soi : une bulle avec les achats possibles les moins chers
			if pl := g.sim.Place(tl.place); pl != nil && pl.Owned && tl.place != "" {
				bid, bx, by := tl.place, x+tw-8, y+8
				g.addButton(bx-30, by-30, 60, 60, func() {
					if g.bubble == bid {
						g.bubble = ""
					} else {
						g.bubble, g.bubbleAt = bid, V{X: bx, Y: by}
					}
				})
			} else if tl.id == "ferme" && farm != nil && farm.Owned {
				bx, by := x+tw-8, y+8
				g.addButton(bx-30, by-30, 60, 60, func() {
					if g.bubble == "ferme" {
						g.bubble = ""
					} else {
						g.bubble, g.bubbleAt = "ferme", V{X: bx, Y: by}
					}
				})
			}
		}
		k := ""
		if id != "" {
			k = g.sim.FavKey(id) // sa touche de favori
		}
		if fk, ok := FixedKeys[tl.id]; ok { // (les lieux du bas, la mairie, le personnage : leurs lettres)
			k = fk
		}
		if k != "" {
			by := y + th*160/236 - 46 // (juste au-dessus du nom, sous les étoiles)
			kw := math.Max(40, textWidth(k, 24, true)+18)
			roundRect(dst, x+8, by, kw, 40, 10, rgba(0x2b2140, 0.85))
			say(dst, k, x+8+kw/2, by+21, 24, true, 0, rgb(0xffe066))
		}
		if vol := g.sim.Theft; vol != nil && (vol.Place == tl.place || vol.Place == tl.id) {
			k := 0.5 + 0.5*math.Sin(g.t*6)
			lbl, col := "Des voleurs !", uint32(0xd9342b)
			if vol.Fire {
				lbl, col = "Au feu !", 0xe8601a
			}
			if vol.Epid {
				lbl, col = "Épidémie !", 0x8e44ad
			}
			roundRect(dst, x+tw/2-tw*0.3, y+th-30-3*k, tw*0.6, 36, 12, rgb(col))
			sayFit(dst, lbl, x+tw/2, y+th-12-3*k, 16, true, 0, tw*0.58, rgb(0xffffff))
		}
		if o := g.sim.Order; o != nil && (o.Place() == tl.place || o.Place() == tl.id) {
			// la commande en cours est à livrer ici
			k := 0.5 + 0.5*math.Sin(g.t*4)
			roundRect(dst, x+tw/2-tw*0.3, y+th-30-3*k, tw*0.6, 36, 12, rgb(0xffd23f))
			sayFit(dst, "Commande à livrer !", x+tw/2, y+th-12-3*k, 16, true, 0, tw*0.58, rgb(0x5a3d00))
		}
	}
	sy := y0 + float64(rows)*(th+gap) - gap + split // la rangée à part
	mapTrees(dst, x0-30, y0-30, gw+60, sy+th-y0+60)
	for i, tl := range side {
		draw(tl, x0, y0+float64(i)*(th+gap))
	}
	// séparations : la colonne de gauche ; puis les deux parties de la carte
	lx := x0 + tw + sep/2
	rect(dst, lx-3, y0, 6, sy+th-y0, rgba(0x3b6a2a, 0.35))
	rect(dst, x0+tw+sep, sy-split/2-3, float64(cols)*tw+float64(cols-1)*gap, 6, rgba(0x3b6a2a, 0.35))
	for i, tl := range tiles {
		c := i % cols
		r := i / cols
		draw(tl, x0+tw+sep+float64(c)*(tw+gap), y0+float64(r)*(th+gap))
	}
	for i, tl := range services {
		draw(tl, x0+tw+sep+float64(i)*(tw+gap), sy)
	}
	g.drawBuyBubble(dst)
	if !isWeb { // (dans un navigateur, on ferme simplement l'onglet)
		g.btn(dst, "Quitter", scr.VW-260, scr.VH-100, 210, 70, 0xd9534f, true, func() {
			g.save()
			g.quit = true
		})
	}
	g.soundButtons(dst, scr.VW-520, scr.VH-100)
	if !isWeb { // plein écran ou fenêtre (F11)
		lbl := "Fenêtre"
		if !ebiten.IsFullscreen() {
			lbl = "Plein écran"
		}
		g.btn(dst, lbl, scr.VW-1000, scr.VH-100, 230, 70, 0x6a6a8a, true, func() { g.toggleWindow() })
	}
	// image fine (sur-échantillonnée) ou légère (quatre fois moins de points : plus fluide)
	lbl := "Image légère"
	if g.light {
		lbl = "Image fine"
	}
	g.btn(dst, lbl, scr.VW-1260, scr.VH-100, 240, 70, 0x6a6a8a, true, func() {
		g.light = !g.light
		if g.light {
			g.toast("Image légère : le jeu dessine quatre fois moins de points, il est plus fluide.", "")
		} else {
			g.toast("Image fine : plus nette, mais plus lourde pour l'ordinateur.", "")
		}
		g.save()
	})
	g.btn(dst, "Recommencer à zéro", 50, scr.VH-100, 330, 70, 0x8a7a6a, true, func() { g.openPanel(panelReset) })
	g.flagButtons(dst, scr.VW-200, 70)
	g.btn(dst, "?", scr.VW-400, 34, 76, 70, 0x9b6bd6, true, func() { g.openPanel(panelHelp) })
	say(dst, "Clique sur un lieu, ou vas-y avec les flèches et reste dessus.", 50, scr.VH-128, 22, true, -1, rgba(0x1e3a12, 0.85)) // (au-dessus des boutons)
	if b := g.sim.Boost; b != nil && b.Kind == "maire" {                                                                           // le cadeau du maire : bien visible
		txt := tr.F("Cadeau du maire : {quoi} ! Encore {temps}", "quoi", lowerTr(b.Text()), "temps", clock(b.Left))
		w := textWidth(txt, 22, true) + 70
		k := 0.5 + 0.5*math.Sin(g.t*4)
		roundRect(dst, scr.VW/2-w/2, 108-2*k, w, 38, 19, rgb(0xd9534f))
		drawGift(dst, scr.VW/2-w/2+26, 126-2*k, 10)
		say(dst, txt, scr.VW/2+14, 127-2*k, 22, true, 0, rgb(0xffffff))
	} else {
		say(dst, "Favoris : mets la main sur un lieu et appuie sur un chiffre (1 à 9, 0).", scr.VW/2, 126, 20, true, 0, rgba(0xffffff, 0.9))
	}
}

func (g *game) drawTile(dst *ebiten.Image, tl tile, x, y, w, h float64, farm *sim.Place) {
	// la tuile est dessinée en 300 × 236, puis réduite à la taille voulue
	hv := g.hover(x, y, w, h) && tl.open
	scaled(x, y, w/300, func() { g.drawTileBody(dst, tl, x, y, 300, 236, farm, hv) })
	if tl.open && tl.fn != nil {
		g.addButton(x, y, w, h, tl.fn)
	}
}

func (g *game) drawTileBody(dst *ebiten.Image, tl tile, x, y, w, h float64, farm *sim.Place, hv bool) {
	yy := y
	if hv {
		yy -= 4
	}
	roundRect(dst, x, y+8, w, h, 26, rgba(0x000000, 0.25))
	bg := uint32(0xfff8ea)
	if !tl.open {
		bg = 0xd8d4c8
	}
	roundRect(dst, x, yy, w, h, 26, rgb(bg))
	// illustration : un petit bâtiment
	bx, by := x+w/2, yy+125
	wall := tl.col
	if !tl.open {
		wall = 0xa8a8a0
	}
	switch tl.id {
	case "ferme":
		rect(dst, x+20, yy+130, w-40, 30, rgb(0xa47447))
		for k := 0; k < 6; k++ {
			drawPlant(dst, sim.Ble, x+50+float64(k)*26, yy+150, 1, g.t+float64(k), k)
		}
		building(dst, sim.Rect{X: bx + 10, Y: by - 70, W: 120, H: 90}, 0xb8352c, 0x5a4a44)
	case "feves": // une galette, sa couronne, une fève (en février : une crêpe, un masque, un cœur)
		if e := g.sim.FeveNow(); e != nil && e.ID == "fevrier" {
			feveIcon(dst, "fev_crepes_3", bx-40, by-30, 46)
			feveIcon(dst, "fev_carnaval_1", bx+40, by-70, 36)
			feveIcon(dst, "fev_or_1", bx+70, by-10, 26)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "dec" {
			feveIcon(dst, "dec_noel_1", bx-40, by-40, 44)
			feveIcon(dst, "dec_hanoukka_1", bx+30, by-70, 34)
			feveIcon(dst, "dec_or_3", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "nov" {
			feveIcon(dst, "nov_anniv_1", bx-40, by-40, 44)
			feveIcon(dst, "nov_diwali_1", bx+30, by-70, 34)
			feveIcon(dst, "nov_or_2", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "oct" {
			feveIcon(dst, "oct_citrouille_1", bx-40, by-40, 44)
			feveIcon(dst, "oct_monstres_1", bx+30, by-70, 34)
			feveIcon(dst, "oct_or_2", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "sept" {
			feveIcon(dst, "sept_rentree_1", bx-40, by-40, 44)
			feveIcon(dst, "sept_vendanges_1", bx+30, by-70, 34)
			feveIcon(dst, "sept_or_1", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "aout" {
			feveIcon(dst, "aout_camping_1", bx-40, by-40, 44)
			feveIcon(dst, "aout_mer_2", bx+30, by-70, 34)
			feveIcon(dst, "aout_or_2", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "juillet" {
			feveIcon(dst, "juil_france_1", bx-40, by-40, 44)
			feveIcon(dst, "juil_usa_1", bx+30, by-70, 34)
			feveIcon(dst, "juil_or_3", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "juin" {
			feveIcon(dst, "juin_musique_1", bx-40, by-40, 44)
			feveIcon(dst, "juin_mariages_1", bx+30, by-70, 34)
			feveIcon(dst, "juin_or_2", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "mai" {
			feveIcon(dst, "mai_muguet_1", bx-40, by-40, 44)
			feveIcon(dst, "mai_abeilles_1", bx+30, by-70, 34)
			feveIcon(dst, "mai_or_2", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "avril" {
			feveIcon(dst, "avr_oeufs_10", bx-40, by-40, 44)
			feveIcon(dst, "avr_chocolats_1", bx+30, by-70, 34)
			feveIcon(dst, "avr_poissons_1", bx+70, by-10, 30)
			break
		}
		if e := g.sim.FeveNow(); e != nil && e.ID == "mars" {
			feveIcon(dst, "mar_jardin_1", bx-40, by-40, 44)
			feveIcon(dst, "mar_patrick_1", bx+30, by-70, 34)
			feveIcon(dst, "mar_or_3", bx+70, by-10, 30)
			break
		}
		ellipse(dst, bx, by-4, 96, 44, rgb(0xb8802a))
		ellipse(dst, bx, by-14, 92, 40, rgb(0xe8b050))
		for k := -3; k <= 3; k++ {
			line(dst, bx+float64(k)*24-20, by-44, bx+float64(k)*24+20, by+16, 2, rgba(0xa8701a, 0.7))
		}
		polygon(dst, []V{{X: bx - 50, Y: by - 60}, {X: bx - 50, Y: by - 96}, {X: bx - 25, Y: by - 76}, {X: bx, Y: by - 106}, {X: bx + 25, Y: by - 76}, {X: bx + 50, Y: by - 96}, {X: bx + 50, Y: by - 60}}, rgb(0xf2c14e))
		feveIcon(dst, "rois_or_1", bx+70, by-60, 26)
	case "vetements":
		// le personnage lui-même
		scaled(bx, by, 1.4, func() { g.drawHero(dst, V{X: bx, Y: by + 10}, V{Y: 1}, 0, false, nil) })
	case "hopital": // un bâtiment blanc, sa croix rouge
		building(dst, sim.Rect{X: bx - 100, Y: by - 84, W: 200, H: 104}, 0xf4f4f4, 0x9aa4ae)
		drawHopCross(dst, bx, by-34, 22)
	case "musee": // un temple à colonnes, son fronton, une médaille
		building(dst, sim.Rect{X: bx - 100, Y: by - 84, W: 200, H: 104}, 0xe8e0d0, 0x9a8a7a)
		polygon(dst, []V{{X: bx - 112, Y: by - 80}, {X: bx, Y: by - 122}, {X: bx + 112, Y: by - 80}}, rgb(0xd8cfbf))
		for k := 0; k < 5; k++ {
			rect(dst, bx-86+float64(k)*40, by-70, 12, 88, rgb(0xf6f1e6))
		}
		medal(dst, sim.IconStar, bx, by-26, true)
	case "biblio": // un bâtiment à colonnes, des livres dans la vitrine
		building(dst, sim.Rect{X: bx - 100, Y: by - 84, W: 200, H: 104}, wall, shadeHex(wall, 0.6))
		for k := 0; k < 4; k++ {
			rect(dst, bx-84+float64(k)*52, by-54, 14, 74, rgb(0xf2e6cc))
		}
		for k := 0; k < 3; k++ {
			for j := 0; j < 4; j++ {
				rect(dst, bx-62+float64(k)*52+float64(j)*8, by-30-float64(j%2)*4, 6, 22+float64(j%2)*4, rgb(sim.BibGenres[(k+j)%4].Col))
			}
		}
	case "caserne": // un bâtiment rouge, ses portes de garage
		building(dst, sim.Rect{X: bx - 100, Y: by - 84, W: 200, H: 104}, wall, shadeHex(wall, 0.6))
		for k := 0; k < 3; k++ {
			roundRect(dst, bx-80+float64(k)*56, by-36, 46, 56, 4, rgb(0xe8e8e8))
		}
	case "prison": // un bâtiment gris, ses barreaux, son mur
		building(dst, sim.Rect{X: bx - 90, Y: by - 84, W: 180, H: 104}, wall, shadeHex(wall, 0.6))
		for k := 0; k < 5; k++ {
			rect(dst, bx-60+float64(k)*28, by-44, 5, 40, rgb(0x2b2b33))
		}
		rect(dst, bx-110, by+14, 220, 10, rgb(0x8a8478))
	case "commissariat": // un bâtiment bleu, son enseigne, une voiture de police
		building(dst, sim.Rect{X: bx - 100, Y: by - 84, W: 150, H: 104}, wall, shadeHex(wall, 0.6))
		roundRect(dst, bx-46, by-20, 36, 40, 6, rgb(0x1c2a44))
		roundRect(dst, bx-92, by-62, 134, 22, 6, rgb(0xffffff))
		say(dst, "POLICE", bx-25, by-51, 15, true, 0, rgb(wall))
		if tl.open {
			scaled(bx+90, by-10, 0.32, func() { drawPoliceCarTop(dst, bx+90, by-10, false, g.t) })
		}
	default:
		building(dst, sim.Rect{X: bx - 80, Y: by - 80, W: 160, H: 100}, wall, shadeHex(wall, 0.6))
		roundRect(dst, bx-18, by-20, 36, 40, 6, rgb(0x6e4322))
	}
	if tl.id == "mairie" {
		rect(dst, bx-3, by-150, 6, 40, rgb(0x555555))
		polygon(dst, []V{{X: bx + 3, Y: by - 150}, {X: bx + 40, Y: by - 140}, {X: bx + 3, Y: by - 128}}, rgb(0x2045a8))
	}
	if tl.id == "supermarche" {
		roundRect(dst, bx-60, by-56, 120, 24, 6, rgb(0xffffff))
		say(dst, "SUPER", bx, by-44, 17, true, 0, rgb(0x2fa86b))
	}
	// nom
	roundRect(dst, x, yy+h-76, w, 76, 26, rgb(wall))
	rect(dst, x, yy+h-76, w, 30, rgb(wall))
	sayFit(dst, tl.name, x+w/2, yy+h-48, 32, true, 0, w-30, rgb(0xffffff))
	sub := tl.status
	if tl.id == "ferme" {
		sub = rateText(g.sim.Rate())
		if !farm.HasCashier() && farm.QueueLen() > 0 {
			sub = tr.F("{n} client(s) attendent !", "n", itoa(farm.QueueLen()))
		}
	}
	if tl.id == "mairie" {
		sub = "Points de l'école, veilleur"
		if n := g.totalPoints(); n > 0 {
			sub = tr.F("{n} point(s) à répartir !", "n", itoa(n))
		}
	}
	if tl.id == "vetements" {
		sub = "Équipe ton personnage"
	}
	if tl.id == "feves" {
		sub = "Pas de fête ce mois-ci"
		if e := g.sim.FeveNow(); e != nil {
			sub = e.Name
			if s := g.sim.FeveState(); s.Tirages == 0 && len(g.sim.FeveMissing()) > 0 {
				sub = e.T("attend")
			} else if s.Tiree != "" && !s.Fini {
				sub = e.T("cherche")
			}
		}
	}
	say(dst, sub, x+w/2, yy+h-18, 20, false, 0, rgb(0xffffff))
	if tl.id == "ferme" {
		stars(dst, x+24, yy+28, 13, farm.Rep)
	}
	if pl := g.sim.Place(tl.place); pl != nil && tl.place != "ferme" && tl.place != "ecole" && pl.Owned && !pl.NoRep() { // (pas d'étoiles sans réputation)
		stars(dst, x+24, yy+28, 13, pl.Rep)
	}
	if !tl.open {
		// cadenas
		lx, ly := x+w-50, yy+44
		ring(dst, lx, ly-10, 14, 6, rgb(0x6a6a6a))
		roundRect(dst, lx-20, ly-6, 40, 32, 6, rgb(0x6a6a6a))
		circle(dst, lx, ly+8, 5, rgb(0xd8d4c8))
	}
}

func shadeHex(c uint32, k float64) uint32 {
	s := shade(c, k)
	return uint32(s.R)<<16 | uint32(s.G)<<8 | uint32(s.B)
}

// scaled dessine fn réduit (ou agrandi) d'un facteur k autour de (cx, cy).
func scaled(cx, cy, k float64, fn func()) {
	saved := cam
	if saved.iso {
		cx, cy = isoProj(cx, cy)
	}
	cam = view{s: saved.s * k, ox: saved.ox + cx*saved.s*(1-k), oy: saved.oy + cy*saved.s*(1-k), iso: saved.iso}
	fn()
	cam = saved
}

// ---------------------------------------------------------------- « achat possible »

func (g *game) affordable(u *sim.Upgrade) bool {
	l := g.sim.Levels[u.Key]
	if u.Pts != "" {
		return l < u.Max && float64(g.sim.Points(u.Pts)) >= u.Cost(l)
	}
	return l < u.Max && g.sim.Money >= u.Cost(l)
}

// canBuyPlace : une amélioration du lieu est-elle à portée de bourse ?
func (g *game) canBuyPlace(p *sim.Place) bool {
	if p == nil {
		return false
	}
	// seulement ce qu'on peut vraiment acheter dans ce lieu (cases visibles)
	for _, sp := range p.Spots {
		if p.SpotVisible(sp) {
			if u := p.SpotUpgrade(sp); u != nil && g.affordable(u) {
				return true
			}
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done && p.Visible(u) && u.Cost < 1e9 && g.sim.Money >= u.Cost-u.Paid {
			return true
		}
	}
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		if s.Upgradable() && g.affordable(p.StationUpgrade(s)) {
			return true
		}
		if s.Stockable() && g.affordable(p.StockUpgrade(s)) {
			return true
		}
	}
	return false
}

// buyOption : un achat possible dans un lieu (pour la bulle du macaron, sur la carte).
type buyOption struct {
	name, price string
	cost        float64 // (en points : compté après l'argent)
}

// buyOptions : ce qu'on peut acheter tout de suite dans ce lieu, du moins cher au plus cher
// (les achats en points de l'école à la fin). Les mêmes que canBuyPlace.
func (g *game) buyOptions(p *sim.Place) []buyOption {
	var out []buyOption
	lvl := func(name string, u *sim.Upgrade) string {
		if u.Max > 1 {
			return tr.F("{x} niv. {n}/{m}", "x", tr.T(name), "n", itoa(g.sim.Levels[u.Key]), "m", itoa(u.Max))
		}
		return tr.T(name)
	}
	add := func(name string, u *sim.Upgrade) {
		c := u.Cost(g.sim.Levels[u.Key])
		if u.Pts != "" {
			out = append(out, buyOption{name, ptsPrice(u.Pts, int(c)), 1e18 + c})
			return
		}
		out = append(out, buyOption{name, money(c), c})
	}
	for _, sp := range p.Spots {
		if p.SpotVisible(sp) {
			if u := p.SpotUpgrade(sp); u != nil && g.affordable(u) {
				n := sp.Label
				if n == "" {
					n = u.Name
				}
				add(lvl(n, u), u)
			}
		}
	}
	for _, u := range p.Unlocks {
		if !u.Done && p.Visible(u) && u.Cost < 1e9 && g.sim.Money >= u.Cost-u.Paid {
			out = append(out, buyOption{tr.T(u.Name), money(u.Cost - u.Paid), u.Cost - u.Paid})
		}
	}
	for _, s := range p.Stations {
		if !s.Built {
			continue
		}
		if s.Upgradable() {
			if u := p.StationUpgrade(s); g.affordable(u) {
				add(lvl(s.Name, u), u)
			}
		}
		if s.Stockable() {
			if u := p.StockUpgrade(s); g.affordable(u) {
				add(tr.F("Stock + : {x} niv. {n}/{m}", "x", tr.T(s.Name), "n", itoa(g.sim.Levels[u.Key]), "m", itoa(u.Max)), u)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].cost < out[j].cost })
	return out
}

// drawBuyBubble : la bulle ouverte d'un clic sur le macaron « ! » d'un lieu, sur la carte.
func (g *game) drawBuyBubble(dst *ebiten.Image) {
	if g.bubble == "" {
		return
	}
	p := g.sim.Place(g.bubble)
	if p == nil {
		g.bubble = ""
		return
	}
	opts := g.buyOptions(p)
	if len(opts) == 0 {
		g.bubble = ""
		return
	}
	n := min(3, len(opts))
	w, lh := 560.0, 46.0
	h := 70 + float64(n)*lh + 20
	if len(opts) > n {
		h += 36
	}
	x := math.Max(20, math.Min(scr.VW-w-20, g.bubbleAt.X-w/2))
	y := g.bubbleAt.Y + 34
	if y+h > scr.VH-20 {
		y = g.bubbleAt.Y - 34 - h
	}
	// la pointe vers le macaron
	tipY := y
	if y < g.bubbleAt.Y {
		tipY = y + h
	}
	polygon(dst, []V{{X: g.bubbleAt.X - 16, Y: tipY}, {X: g.bubbleAt.X + 16, Y: tipY}, {X: g.bubbleAt.X, Y: g.bubbleAt.Y}}, rgb(0x5a4a3a))
	roundRect(dst, x, y+5, w, h, 20, rgba(0x000000, 0.3))
	roundRect(dst, x, y, w, h, 20, rgb(0x5a4a3a))
	roundRect(dst, x+4, y+4, w-8, h-8, 17, rgb(0xfff8ea))
	sayFit(dst, tr.F("{lieu} : tu peux acheter", "lieu", tr.T(busNames[p.ID])), x+24, y+36, 22, true, -1, w-48, rgb(0x8a5a33))
	for i := 0; i < n; i++ {
		o := opts[i]
		yy := y + 76 + float64(i)*lh
		pw := math.Max(110, textWidth(o.price, 20, true)+30)
		sayFit(dst, "• "+o.name, x+24, yy, 20, false, -1, w-pw-60, rgb(0x3b2a10))
		roundRect(dst, x+w-pw-20, yy-17, pw, 34, 12, rgb(0x2fa86b))
		sayFit(dst, o.price, x+w-20-pw/2, yy, 20, true, 0, pw-12, rgb(0xffffff))
	}
	if len(opts) > n {
		say(dst, tr.F("… et {n} autre(s)", "n", itoa(len(opts)-n)), x+24, y+76+float64(n)*lh, 18, false, -1, rgb(0x8a7d66))
	}
	g.addButton(x, y, w, h, func() { g.bubble = "" }) // (un clic sur la bulle la ferme)
}

func (g *game) canBuyMairie() bool {
	for _, u := range sim.MairieUpgrades() {
		if g.affordable(u) {
			return true
		}
	}
	return false
}

// glow : halo doré qui pulse autour d'un bouton.
func glow(dst *ebiten.Image, x, y, w, h, t float64) {
	a := 0.7 + 0.3*math.Sin(t*5)
	for i, d := range []float64{20, 13, 7} {
		roundRect(dst, x-d, y-d, w+2*d, h+2*d+5, h*0.3+d, rgba(0xffd23f, a*float64(i+1)/3))
	}
}

// badge : pastille rouge avec un « ! ».
func badge(dst *ebiten.Image, x, y, t float64) {
	r := 17 + 2*math.Sin(t*5)
	circle(dst, x, y, r+3, rgb(0xffffff))
	circle(dst, x, y, r, rgb(0xe74c3c))
	say(dst, "!", x, y, 24, true, 0, rgb(0xffffff))
}

// bookBadge : pastille bleue avec un livre ouvert (des livres attendent l'échange à la bibliothèque).
func bookBadge(dst *ebiten.Image, x, y, t float64) {
	r := 17 + 2*math.Sin(t*5)
	circle(dst, x, y, r+3, rgb(0xffffff))
	circle(dst, x, y, r, rgb(0x2f6fd0))
	// le livre ouvert : deux pages et la reliure
	polygon(dst, []V{{X: x - 12, Y: y - 7}, {X: x - 1, Y: y - 4}, {X: x - 1, Y: y + 9}, {X: x - 12, Y: y + 6}}, rgb(0xffffff))
	polygon(dst, []V{{X: x + 12, Y: y - 7}, {X: x + 1, Y: y - 4}, {X: x + 1, Y: y + 9}, {X: x + 12, Y: y + 6}}, rgb(0xffffff))
	for k := 0; k < 3; k++ {
		yy := y - 2 + float64(k)*3.5
		line(dst, x-10, yy-2, x-3, yy, 1, rgb(0x9ab8e8))
		line(dst, x+10, yy-2, x+3, yy, 1, rgb(0x9ab8e8))
	}
}

// bibBooksReady : des livres rangés à la bibliothèque, à échanger au guichet contre des points d'école.
func (g *game) bibBooksReady() bool {
	if pl := g.sim.Place("biblio"); pl == nil || !pl.Owned {
		return false
	}
	for i := range sim.BibGenres {
		if g.sim.BibStock(i) > 0 {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- remise à zéro

func (g *game) drawReset(dst *ebiten.Image) {
	w, h := 940.0, 480.0
	x, y := g.panelFrame(dst, "Recommencer à zéro ?", w, h)
	for i, l := range wrap("Tout sera effacé : l'argent, les champs, les bâtiments, les employés, les améliorations de la mairie et les tenues. On repart avec une seule pousse de blé.", 28, w-120, false) {
		say(dst, l, x+w/2, y+60+float64(i)*40, 28, false, 0, rgb(0x5a4a3a))
	}
	say(dst, "Impossible de revenir en arrière !", x+w/2, y+220, 28, true, 0, rgb(0xc0392b))
	g.btn(dst, "Non, je garde tout", x+70, y+h-180, 360, 76, 0x2fa86b, true, func() { g.closePanel() })
	g.btn(dst, "Oui, tout effacer", x+w-430, y+h-180, 360, 76, 0xd9534f, true, func() { g.resetGame() })
}

// drawRebalance : (25/12, demande) une seule fois, aux joueurs déjà avancés : le jeu a été rééquilibré (la règle
// des gains) ; on conseille de recommencer, sans rien imposer (la sauvegarde n'est jamais remise à zéro d'office).
func (g *game) drawRebalance(dst *ebiten.Image) {
	w, h := 1000.0, 560.0
	x, y := g.panelFrame(dst, "Le jeu a beaucoup changé", w, h)
	for i, l := range wrap("De nombreuses modifications ont été effectuées, qui changent considérablement la manière de jouer, de gagner des points d'école, les coûts et les gains. Nous te conseillons de recommencer ta partie à zéro pour tester le jeu dans les meilleures conditions.", 28, w-120, false) {
		say(dst, l, x+w/2, y+60+float64(i)*40, 28, false, 0, rgb(0x5a4a3a))
	}
	say(dst, "Libre à toi : ta partie peut aussi continuer telle quelle.", x+w/2, y+290, 26, false, 0, rgb(0x7a6a5a))
	next := func() {
		if g.welcome.secs > 120 {
			g.openPanel(panelWelcome)
		} else {
			g.closePanel()
		}
	}
	g.btn(dst, "Continuer ma partie", x+70, y+h-180, 400, 76, 0x2fa86b, true, next)
	g.btn(dst, "Recommencer à zéro", x+w-470, y+h-180, 400, 76, 0xd9534f, true, func() { g.openPanel(panelReset) })
}

func (g *game) resetGame() {
	g.sim = sim.NewGame()
	g.parts = nil
	g.toasts = nil
	g.panel = panelNone
	g.scene = scenePlace
	g.camPos = g.sim.Player.Pos
	g.newStart()
	g.openPanel(panelStart)
	g.save()
}

// ---------------------------------------------------------------- réputation

// stars dessine 5 étoiles remplies selon la note (de gauche à droite).
func stars(dst *ebiten.Image, x, y, r, note float64) {
	for i := 0; i < 5; i++ {
		cx := x + float64(i)*r*2.2 + r
		star(dst, cx, y, r+2, rgb(0x5a4a2a))
		f := math.Max(0, math.Min(1, note-float64(i)))
		star(dst, cx, y, r, rgb(0xd8d0c0))
		if f > 0 {
			// étoile remplie en partie : on la découpe
			sub := dst.SubImage(rectI(cx-r, y-r-2, 2*r*f, 2*r+4)).(*ebiten.Image)
			star(sub, cx, y, r, rgb(0xffc21a))
			flush()
		}
	}
}

func (g *game) repBox(dst *ebiten.Image, p *sim.Place, x, y float64) {
	if p == nil {
		return
	}
	roundRect(dst, x, y, 240, 92, 22, rgba(0x2b2140, 0.82))
	if p.ID == "ecole" {
		say(dst, "Élèves formés", x+120, y+28, 20, false, 0, rgb(0xd8d0f0))
		say(dst, itoa(g.sim.Levels["ecole.diplomes"]), x+120, y+62, 30, true, 0, rgb(0xffe066))
		return
	}
	say(dst, "Réputation", x+120, y+28, 20, false, 0, rgb(0xd8d0f0))
	stars(dst, x+120-5*2.2*17/2, y+62, 17, p.Rep)
}

// ---------------------------------------------------------------- badges

func (g *game) drawBadges(dst *ebiten.Image) {
	w, h := math.Min(1500, scr.VW-80), 940.0
	x, y := g.panelFrame(dst, "Badges", w, h)
	vh := h - 190 // (en bas : les boutons des pages)
	sub := dst.SubImage(rectI(x, y, w, vh)).(*ebiten.Image)
	cols := 4
	cw := (w - 80) / float64(cols)
	ch := 150.0
	total := 0.0
	type sect struct{ id, title string }
	sects := []sect{{"ferme", "Ma ferme"}, {"super", "Le supermarché"}, {"boulangerie", "La boulangerie"}, {"cremerie", "La crèmerie"}, {"glacier", "Le glacier"}, {"exotique", "La ferme exotique"}, {"elevage", "La ferme d'élevage"}, {"boucherie", "La boucherie"}, {"port", "Le port"}, {"domaine", "Le domaine"}, {"creperie", "La crêperie"}, {"patisserie", "La pâtisserie"}, {"pates", "La fabrique de pâtes"}, {"huilerie", "L'huilerie"}, {"herbo", "L'herboristerie"}, {"sauciere", "La Saucière"}, {"parc", "Le parc d'attractions"}, {"pharma", "La pharmacie"}, {"pizzeria", "La pizzeria"}, {"salon", "Le salon de coiffure"}, {"zoo", "Le zoo"}, {"aqua", "Le centre aquatique"}, {"italien", "Le restaurant italien"}, {"palais", "Le Palais des Douceurs"}, {"mine", "La mine"}, {"bijouterie", "La bijouterie"}, {"japon", "Le restaurant japonais"}, {"fleuriste", "Le fleuriste"}, {"teinturerie", "La teinturerie"}, {"parfumerie", "La parfumerie"}, {"filature", "La filature"}, {"mode", "La Maison de la Mode"}, {"mer", "Le restaurant de la mer"}, {"sylvi", "Le sylviculteur"}, {"papeterie", "La papeterie"}, {"bricolage", "Le magasin de bricolage"}, {"meubles", "Le magasin de meubles"}, {"hotel", "L'hôtel"}, {"grand", "Le Grand Restaurant"}, {"aeroport", "L'aéroport"}, {"animalerie", "L'animalerie"}, {"veto", "La clinique vétérinaire"}, {"cirque", "Le cirque"}, {"ecole", "L'école"}, {"biblio", "La bibliothèque"}, {"commissariat", "Le commissariat"}, {"prison", "La prison"}, {"caserne", "La caserne de pompiers"}, {"hopital", "L'hôpital"}, {"musee", "Le musée"}, {"mairie", "La mairie"}, {"ville", "Clairbourg"}}
	{ // (28/12, elle : « la crèmerie vient après la boulangerie alors qu'on l'achète avant. Il faudrait vérifier tous
		// les lieux pour les mettre dans l'ordre ») les lieux à acheter dans l'ordre de la carte (TopRow), puis les autres
		rank := map[string]int{}
		for i, id := range sim.TopRow() {
			if id != "musee" && id != "ecole" && id != "biblio" { // (offerts, à part : en bas avec les services)
				rank[id] = i + 1
			}
		}
		sort.SliceStable(sects, func(i, j int) bool {
			ri, rj := rank[sects[i].id], rank[sects[j].id]
			if ri == 0 || rj == 0 {
				return ri != 0 && rj == 0
			}
			return ri < rj
		})
	}
	if g.badgeSect != "" { // (ouverte devant une vitrine du musée : ses badges seulement)
		for _, sc := range sects {
			if sc.id == g.badgeSect {
				sects = []sect{sc}
			}
		}
	}
	for _, sc := range sects {
		n := 0
		for _, b := range sim.Badges {
			if b.Place == sc.id {
				n++
			}
		}
		total += 110 + math.Ceil(float64(n)/float64(cols))*ch
	}
	maxS := math.Max(0, total-(vh-20))
	// (21/12, demande d'une testeuse : la molette va trop vite) un ascenseur à droite,
	// qu'on attrape et fait glisser, et deux boutons pour tourner les pages
	tx, ty, tw, th := x+w-40, y+14, 24.0, vh-28
	if maxS > 0 {
		if g.barDrag && pointerPressed() {
			bh := math.Max(60, th*(vh-20)/total)
			g.scroll = (g.mouse.Y - ty - bh/2) / (th - bh) * maxS
		} else {
			g.barDrag = false
		}
	}
	g.scroll = math.Max(0, math.Min(maxS, g.scroll))
	yy := y + 10 - g.scroll
	for _, sc := range sects {
		var list []sim.Badge
		got := 0
		for _, b := range sim.Badges {
			if b.Place == sc.id {
				list = append(list, b)
				if g.sim.Badges[b.ID] {
					got++
				}
			}
		}
		say(sub, tr.F("{titre}  ({a}/{b})", "titre", tr.T(sc.title), "a", itoa(got), "b", itoa(len(list))), x+44, yy+36, 30, true, -1, rgb(0x8a5a33))
		say(sub, g.musBonusText(sc.id), x+44, yy+78, 21, false, -1, rgb(0x2e7d4f))
		yy += 110
		for i, b := range list {
			cx := x + 40 + float64(i%cols)*cw
			cy := yy + float64(i/cols)*ch
			if cy > y+vh || cy+ch < y {
				continue
			}
			ok := g.sim.Badges[b.ID]
			bg := uint32(0xeee4cf)
			if ok {
				bg = 0xfff0c2
			}
			roundRect(sub, cx+6, cy+6, cw-12, ch-12, 18, rgb(bg))
			medal(sub, b.Icon, cx+66, cy+ch/2, ok)
			tc := uint32(0x3b2a10)
			if !ok {
				tc = 0x8a7d66
			}
			sayFit(sub, b.Name, cx+118, cy+44, 22, true, -1, cw-140, rgb(tc))
			for k, l := range wrap(b.Desc, 17, cw-140, false) {
				if k < 3 {
					say(sub, l, cx+118, cy+76+float64(k)*22, 17, false, -1, rgb(0x6a5a44))
				}
			}
		}
		yy += math.Ceil(float64(len(list))/float64(cols)) * ch
	}
	flush()
	if maxS > 0 {
		bh := math.Max(60, th*(vh-20)/total)
		by := ty + (th-bh)*g.scroll/maxS
		roundRect(dst, tx, ty, tw, th, 12, rgb(0xeee4cf))
		roundRect(dst, tx+2, by, tw-4, bh, 10, rgb(0xb07a48))
		g.addButton(tx-16, ty, tw+32, th, func() { g.barDrag = true })
		page := vh - 20 - 150
		by2 := y + vh + 8
		g.btn(dst, "Page précédente", x+w/2-420, by2, 400, 70, 0x8a5a33, g.scroll > 0, func() { g.scroll -= page })
		g.btn(dst, "Page suivante", x+w/2+20, by2, 400, 70, 0x8a5a33, g.scroll < maxS, func() { g.scroll += page })
	}
}

// medal dessine une médaille (dorée si gagnée, grise sinon).
func medal(dst *ebiten.Image, icon int, x, y float64, ok bool) {
	rib1, rib2, disc, rim := uint32(0x3b6ea8), uint32(0xc0392b), uint32(0xffd23f), uint32(0xc99a1a)
	if !ok {
		rib1, rib2, disc, rim = 0xb0a890, 0xa09880, 0xd8d0c0, 0xb8b0a0
	}
	polygon(dst, []V{{X: x - 22, Y: y - 50}, {X: x - 4, Y: y - 50}, {X: x + 6, Y: y - 10}, {X: x - 12, Y: y - 10}}, rgb(rib1))
	polygon(dst, []V{{X: x + 4, Y: y - 50}, {X: x + 22, Y: y - 50}, {X: x + 12, Y: y - 10}, {X: x - 6, Y: y - 10}}, rgb(rib2))
	circle(dst, x, y+8, 38, rgb(rim))
	circle(dst, x, y+8, 32, rgb(disc))
	if !ok {
		say(dst, "?", x, y+8, 34, true, 0, rgb(0xa09880))
		return
	}
	cy := y + 8
	switch icon {
	case sim.IconWheat:
		drawItem(dst, sim.Ble, x, cy, 20)
	case sim.IconCorn:
		drawItem(dst, sim.Mais, x, cy, 20)
	case sim.IconVeg:
		drawItem(dst, sim.Carotte, x, cy, 20)
	case sim.IconFlower:
		drawItem(dst, sim.Fleur, x, cy, 20)
	case sim.IconCane:
		drawItem(dst, sim.Canne, x, cy, 20)
	case sim.IconMill:
		drawItem(dst, sim.Farine, x, cy, 20)
	case sim.IconBread:
		drawItem(dst, sim.Pain, x, cy, 20)
	case sim.IconEgg:
		drawItem(dst, sim.Oeuf, x, cy, 20)
	case sim.IconMilk:
		drawItem(dst, sim.Lait, x, cy, 20)
	case sim.IconHoney:
		drawItem(dst, sim.Miel, x, cy, 20)
	case sim.IconSausage:
		drawItem(dst, sim.Saucisse, x, cy, 20)
	case sim.IconFruit:
		drawItem(dst, sim.Pomme, x, cy, 20)
	case sim.IconChoco:
		drawItem(dst, sim.Chocolat, x, cy, 20)
	case sim.IconIce:
		drawItem(dst, sim.GlaceFraise, x, cy, 20)
	case sim.IconCheese:
		drawItem(dst, sim.Fromage, x, cy, 20)
	case sim.IconCake:
		drawItem(dst, sim.Croissant, x, cy, 20)
	case sim.IconCoin:
		coin(dst, x, cy, 18)
	case sim.IconCart:
		roundRect(dst, x-16, cy-12, 30, 18, 4, rgb(0x7f93a8))
		line(dst, x-16, cy-12, x-22, cy-18, 3, rgb(0x555555))
		circle(dst, x-10, cy+12, 4, rgb(0x333333))
		circle(dst, x+8, cy+12, 4, rgb(0x333333))
	case sim.IconTruck:
		scaled(x, cy, 0.16, func() { drawTruck(dst, x, cy, false) })
	case sim.IconHeart:
		circle(dst, x-8, cy-5, 10, rgb(0xe74c3c))
		circle(dst, x+8, cy-5, 10, rgb(0xe74c3c))
		polygon(dst, []V{{X: x - 17, Y: cy}, {X: x + 17, Y: cy}, {X: x, Y: cy + 18}}, rgb(0xe74c3c))
	case sim.IconClock:
		circle(dst, x, cy, 18, rgb(0xffffff))
		line(dst, x, cy, x, cy-13, 3, rgb(0x333333))
		line(dst, x, cy, x+9, cy+4, 3, rgb(0x333333))
	case sim.IconShirt:
		polygon(dst, []V{{X: x - 18, Y: cy - 12}, {X: x - 6, Y: cy - 16}, {X: x + 6, Y: cy - 16}, {X: x + 18, Y: cy - 12}, {X: x + 14, Y: cy - 2}, {X: x + 10, Y: cy - 4}, {X: x + 10, Y: cy + 16}, {X: x - 10, Y: cy + 16}, {X: x - 10, Y: cy - 4}, {X: x - 14, Y: cy - 2}}, rgb(0x9b6bd6))
	case sim.IconMoon:
		circle(dst, x, cy, 17, rgb(0x2b2b5a))
		circle(dst, x+8, cy-6, 13, rgb(disc))
	case sim.IconWorker, sim.IconCashier:
		lk := staffLook(staffPlace, sim.WorkerAgent, 0)
		if icon == sim.IconCashier {
			lk = staffLook(staffPlace, sim.CashierAgent, 0)
		}
		scaled(x, cy, 0.38, func() { drawPerson(dst, V{X: x, Y: cy + 50}, V{Y: 1}, 0, false, lk, nil) })
	default:
		spotIconOrStar(dst, icon, x, cy)
	}
}

func spotIconOrStar(dst *ebiten.Image, icon int, x, y float64) {
	switch icon {
	case sim.IconBag:
		roundRect(dst, x-14, y-14, 28, 32, 8, rgb(0xc0623a))
	case sim.IconSign:
		spotIcon(dst, "pancarte", x, y)
	case sim.IconBio:
		spotIcon(dst, "bio", x, y)
	case sim.IconFarm:
		building(dst, sim.Rect{X: x - 18, Y: y - 6, W: 36, H: 24}, 0xb8352c, 0x5a4a44)
	default:
		star(dst, x, y, 20, rgb(0xff9f1a))
	}
}

// superRefused : des clients repartent faute de place ou de caddie. Ce conseil
// passe avant les autres (sinon « Tu peux acheter… » le cachait toujours) ; en
// arrivant au supermarché, on voit aussi les refus survenus pendant qu'on était ailleurs.
func (g *game) superRefused(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	if g.seenPark == nil {
		g.seenPark, g.seenCart = map[string]int{}, map[string]int{}
	}
	if p.RefusedPark > g.seenPark[p.ID] {
		g.seenPark[p.ID], g.refusedAt = p.RefusedPark, g.t
		g.refusedWhat = "parking"
	}
	if p.RefusedCart > g.seenCart[p.ID] {
		g.seenCart[p.ID], g.refusedAt = p.RefusedCart, g.t
		g.refusedWhat = "caddies"
	}
	if g.t-g.refusedAt < 20 && g.refusedAt > 0 {
		for _, sp := range p.Spots {
			if sp.ID == g.refusedWhat && p.SpotVisible(sp) {
				if g.refusedWhat == "parking" {
					return "Parking plein : des clients repartent et ta réputation baisse ! Achète des places.", sp.Zone.C(), !sp.Zone.Has(pl.Pos)
				}
				return "Plus de caddies : des clients repartent et ta réputation baisse ! Achètes-en.", sp.Zone.C(), !sp.Zone.Has(pl.Pos)
			}
		}
		if g.refusedWhat == "parking" {
			return "Parking plein : des clients repartent et ta réputation baisse !", V{}, false
		}
		return "Plus de caddies : des clients repartent et ta réputation baisse !", V{}, false
	}
	return "", V{}, false
}

// superHint : conseils propres au supermarché.
func (g *game) superHint(p *sim.Place) (string, V, bool) {
	gs := g.sim
	pl := gs.Player
	if p.Station("caisse") != nil && gs.Levels[p.ID+".caissiere"] == 0 && gs.Money >= p.PlaceUpgrades()[0].Cost(0) { // (pas de caisse : pas de caissière)
		z := p.Spots[0].Zone
		return "Embauche une caissière : arrête-toi sur sa case.", z.C(), !z.Has(pl.Pos)
	}
	if p.ID == "super" {
		for _, z := range sim.SuperZones {
			if gs.Levels["super.ouvriers_"+z.ID] > 0 {
				return "", V{}, false
			}
		}
	} else if gs.Levels[p.ID+".ouvriers"] > 0 {
		return "", V{}, false
	}
	for _, z := range sim.TeamZones(p.ID) {
		if gs.Levels[p.ID+".ouvriers_"+z.ID] > 0 {
			return "", V{}, false
		}
	}
	if p.ID != "super" {
		return g.workshopHint(p)
	}
	// on remplit les rayons soi-même tant qu'il n'y a pas d'employé
	if len(pl.Carry) > 0 {
		for _, it := range pl.Carry {
			for _, s := range p.Stations {
				if s.Kind == sim.Shelf && s.Built && s.Item == it && s.Stock < s.StockMax {
					return "Mets les produits en rayon (zone au-dessus du rayon).", s.Zone.C(), true
				}
			}
		}
		return "", V{}, false
	}
	empty := true
	for _, s := range p.Stations {
		if s.Kind == sim.Shelf && s.Built && s.Stock < s.StockMax/2 {
			pal := p.Station("palette_" + itoa(int(s.Item)))
			if pal.Pile > 0 {
				return "Va chercher des produits à l'entrepôt, en haut.", pal.Zone.C(), true
			}
		}
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Pallet && s.Pile > 0 {
			empty = false
		}
	}
	if empty && gs.Stats.Delivered < 30 {
		return "Les produits arrivent de la ferme en camion : remplis le quai de la ferme.", V{}, false
	}
	return "", V{}, false
}

// ---------------------------------------------------------------- achat d'un lieu

// drawPlaceHelp : le « ? » d'un lieu : comment il fonctionne (l'aide générale est
// sur la carte de la ville).
func (g *game) drawPlaceHelp(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil {
		g.panel = panelNone
		return
	}
	if p.ID == "ecole" {
		g.drawSchoolHelp(dst)
		return
	}
	w := math.Min(1400, scr.VW-80)
	size, lh, gap := 25.0, 36.0, 12.0
	if scr.Small {
		size, lh, gap = 34, 46, 14
	}
	type para struct {
		lines []string
		tip   bool
	}
	var ps []para
	hh := 0.0
	help := placeHelp(p.ID)
	if p.ID == "caserne" { // (la vitesse des PPI, calculée avec ce que le joueur a)
		l := g.ppiSpeedLines()[0] + " " + tr.T("(Le calcul en détail : case « Prévention » du hall.)")
		tr.Seen(l)
		help = append(help, l)
	}
	for {
		ps, hh = nil, 0
		for _, t := range help {
			tip := strings.HasPrefix(t, "Conseil")
			ps = append(ps, para{wrap(t, size, w-140, tip), tip})
			hh += float64(len(ps[len(ps)-1].lines))*lh + gap
		}
		// (28/12, sa testeuse : « La page d'aide de l'hôpital (contenu très utile) nécessiterait un scroll : elle est
		// trop longue et sa fin n'est pas lisible ») une aide trop longue rapetisse un peu, puis défile
		minSize := 21.0
		if scr.Small {
			minSize = 28
		}
		if 90+40+hh+110 <= scr.VH-40 || size <= minSize {
			break
		}
		size, lh = size-1, lh*(size-1)/size
	}
	h := math.Min(scr.VH-40, 90+40+hh+110)
	x, y := g.panelFrame(dst, p.Name, w, h)
	vh := h - 170 // (la zone du texte ; en bas, la ligne « Comment jouer » et les boutons)
	maxS := math.Max(0, 40+hh-vh)
	tx, ty, tw, th := x+w-44, y+14, 24.0, vh-28
	if maxS > 0 {
		if g.barDrag && pointerPressed() {
			bh := math.Max(60, th*vh/(40+hh))
			g.scroll = (g.mouse.Y - ty - bh/2) / (th - bh) * maxS
		} else {
			g.barDrag = false
		}
	}
	g.scroll = math.Max(0, math.Min(maxS, g.scroll))
	sub := dst.SubImage(rectI(x, y, w-50, vh)).(*ebiten.Image)
	yy := y + 40 - g.scroll
	for _, pa := range ps {
		col := rgb(0x5a4a3a)
		if pa.tip {
			roundRect(sub, x+50, yy-lh/2-4, w-100, float64(len(pa.lines))*lh+8, 12, rgb(0xfff0c2))
			col = rgb(0x6a4a10)
		}
		for _, l := range pa.lines {
			say(sub, l, x+70, yy, size, pa.tip, -1, col)
			yy += lh
		}
		yy += gap
	}
	if maxS > 0 { // l'ascenseur (on l'attrape et le fait glisser ; la molette marche aussi)
		bh := math.Max(60, th*vh/(40+hh))
		by := ty + (th-bh)*g.scroll/maxS
		roundRect(dst, tx, ty, tw, th, 12, rgb(0xeee4cf))
		roundRect(dst, tx+2, by, tw-4, bh, 10, rgb(0xb07a48))
		g.addButton(tx-16, ty, tw+32, th, func() { g.barDrag = true })
		if g.scroll < maxS {
			say(dst, "▼", x+w/2, y+vh+4, 22, true, 0, rgb(0xb07a48))
		}
	}
	sayFit(dst, "Comment jouer : le « ? » de la carte de la ville.", x+w/2, y+h-140, 22, true, 0, w-80, rgb(0x8a7a6a))
}

// placeDesc : comment fonctionne un lieu (à l'achat, et dans le « ? » du lieu).
func placeDesc(id string) string {
	if id == "ferme" {
		return "Ta ferme fait pousser blé, maïs, légumes, fruits et fleurs, et élève poules, vaches, chèvres, brebis et abeilles. Marche dans un champ mûr pour récolter, dépose les produits sur les étals : les clients se servent et paient à la caisse. Les bâtiments (moulin, poulailler, étable…) transforment ce que tu y déposes. Le long de la route, les quais envoient les produits en camion vers tes autres lieux. Chaque zone a ses ouvriers, et un drone peut porter les produits d'un étal jusqu'à son quai."
	}
	txt := "L'immense supermarché vend les produits de tes lieux, espace par espace (ferme, légumes, fruits, puis crèmerie, boulangerie, glaces…). Ce qui part en camion arrive dans son entrepôt (1 objet livré = 3 en réserve). Les clients viennent en voiture et prennent un caddie : achète des places et des caddies ! Soigne ta réputation : sous 3 étoiles, moins de clients viennent à la fois (60 % à 1 étoile)."
	switch id {
	case "boulangerie":
		txt = "La boulangerie fait du pain et des viennoiseries : baguettes, pain blé-maïs, brioches, puis croissants et pains au chocolat (avec le beurre de la crèmerie). Les ingrédients arrivent en camion depuis le quai « → boulangerie » de la ferme."
	case "cremerie":
		txt = "La crèmerie transforme les trois laits de la ferme (vache, chèvre, brebis) en crème, beurre, fromages et yaourts. Son beurre part aussi en camion à la boulangerie, pour les croissants."
	case "ecole":
		txt = "À l'école, tu accueilles des élèves et tu leur fais cours (puis des profs le font pour toi). Chaque élève qui s'en va te donne un point (ouvrier, marketing, comptable ou formation) à placer depuis la mairie pour améliorer tes lieux."
	case "exotique":
		txt = "La ferme exotique fait pousser ananas, bananes, noix de coco, mangues, avocats, citrons, oranges, canne à sucre, cacao, café, riz, vanille, thé, cannelle et poivre. Elle a ses clients et ses commandes, et livre le sucre et le chocolat à la boulangerie et au glacier. Chaque espace a ses ouvriers."
	case "elevage":
		txt = "La ferme d'élevage ne reçoit pas de clients : elle élève volailles, bovins, ovins et porcs avec le maïs, le foin (grenier à foin de ta ferme) et les pommes de terre de ta ferme, puis les abat. Ses frigos partent en camion frigorifique à la boucherie. Chaque espace a ses éleveurs."
	case "boucherie":
		txt = "La boucherie-charcuterie découpe la viande de la ferme d'élevage : poulets, canards, bœuf, veau, mouton, agneau, porc. Ses clients sont rares mais achètent cher, et elle remplit l'espace boucherie du supermarché. Chaque espace a ses bouchers."
	case "zoo":
		txt = "Le zoo : 14 enclos de la savane au grand froid, des animaux qui mangent, grandissent et font des bébés. Les soigneurs remplissent les auges avec le foin de la ferme, la viande de l'élevage et les sardines du port, livrés à l'entrepôt. Les visiteurs paient l'entrée et viennent voir tous les animaux ; ils mangent et boivent aux deux zones de restauration et aux stands des coins. Le long des allées, 12 bâtiments uniques attirent encore plus de monde. Au zoo, tu roules en voiturette de golf. Les points d'université forment un vétérinaire pour chaque enclos : il faut moins de repas à ses animaux pour avoir envie d'un petit (jusqu'à 90 % de moins)."
	case "salon":
		txt = "Le salon de coiffure : quatre zones (hommes, femmes, garçons, filles), chacune avec ses bacs à shampoing, ses postes de coiffure, sa caisse et ses coiffeurs. Chaque client veut une coupe précise : réussie, la zone gagne une étoile ; ratée, elle en perd une. Plus d'étoiles, plus de clients. Il n'est ouvert que quand tu joues."
	case "pizzeria":
		txt = "La pizzeria est un restaurant : des pizzas (crème-saumon, poulet-ananas, 3 fromages, œuf-olives, jambon-fromage, magret-figues-noix) et les desserts de la pâtisserie. Comme à la crêperie, des serveurs s'occupent des tables et des commis aident les chefs en cuisine ; les pizzas cuisent dans un grand four à bois, et des scooters livrent les commandes passées par téléphone. Elle n'est ouverte que quand tu joues."
	case "patisserie":
		txt = "La pâtisserie : tartes aux pommes, riz au lait, clafoutis, gâteaux au chocolat, tartes au citron meringuées, donuts, éclairs au café, fraisiers et cannelés. Chaque recette demande au moins 3 ingrédients, qui viennent de ta ferme, de la crèmerie, de la ferme exotique et du domaine. Rien n'est offert : même la première machine s'achète."
	case "domaine":
		txt = "Le domaine : la vigne, le houblon et une distillerie. Le raisin et les jus partent en camion au supermarché ; on vend sur place les vins, la bière, le cidre et les alcools (avec les pommes, poires, pommes de terre et le blé de ta ferme). Chaque espace a ses ouvriers. L'alcool est dangereux pour la santé : à consommer avec modération."
	case "herbo":
		txt = "L'herboristerie vend des herbes fraîches, des tisanes, des huiles essentielles et des soins (crèmes, baumes, savon, coffrets). Ses herbes poussent derrière la boutique, dans quatre espaces qui ont chacun leurs ouvriers. Le miel des tisanes vient de ma ferme ; son basilic part à la pizzeria, sa menthe chez le glacier."
	case "sauciere":
		txt = "La Saucière : du vinaigre (avec le vin blanc du domaine), de la moutarde (son champ pousse derrière le bâtiment) et douze sauces, avec les produits de ma ferme, de l'huilerie, de la crèmerie, de la ferme exotique, de l'herboristerie et du domaine. Tout se vend à la boutique et au supermarché (espace « Sauces »)."
	case "huilerie":
		txt = "L'huilerie ne reçoit pas de clients et ne prend pas de commandes : tournesol, colza, lin, oliviers, noisetiers et noyers, chacun avec sa presse. Les huiles partent en camion au supermarché (espace « Huiles »), les olives au rayon Fruits, les noisettes et les noix à l'Épicerie. Chaque culture a ses ouvriers. Rien n'est offert : même le premier champ s'achète."
	case "parc":
		txt = "Le parc d'attractions ne consomme rien et ne livre rien : les visiteurs paient l'entrée (plus chère à chaque nouvelle attraction) et viennent pour les attractions, qui grandissent avec leur taille. Un employé (ou toi) fait monter et descendre les visiteurs ; l'attente fait baisser leur bonheur. Les stands (ballons, glaces, pop-corn…) n'ont besoin de personne : les visiteurs heureux qui passent devant y dépensent un peu. Au parc, tu roules en trottinette."
	case "glacier":
		txt = "Le glacier fait des sorbets (fraise, mangue, ananas) avec les fruits, puis des glaces : crème et œufs avec de la vanille, du café, de la noix de coco, du chocolat, des poires ou de la menthe. Les ingrédients arrivent en camion (ferme, crèmerie, ferme exotique)."
	case "palais":
		txt = "Le Palais des Douceurs fabrique tout ce qu'il vend, dans cinq espaces : confitures, bonbons, chocolats, pâtes de fruits et chewing-gums. Ses ingrédients arrivent en camion (ferme, ferme exotique, crèmerie, port, huilerie, domaine). Les clients viennent en voiture, prennent un caddie et passent devant les vitrines : achète des places et des caddies !"
	case "port":
		txt = "Le port pêche des poissons (sardines, cabillaud, thon, saumon) avec ses bateaux, et ramasse coquillages et crustacés avec ses dragues. Il ne reçoit pas de clients : ses camions livrent tout au supermarché, et une partie à la crêperie, à la pizzeria, au zoo, au Palais des Douceurs et au restaurant de la mer."
	case "grand":
		txt = "Le Grand Restaurant : chaque client prend une entrée, un plat puis un dessert, servis l'un après l'autre, et chaque table reçoit du sel, du poivre et du vin rouge. Tout se fait sur place : la cuisine reçoit les produits bruts de toute la ville. Les chefs s'achètent trois par trois (une entrée, un plat, un dessert). Il n'est ouvert que quand tu joues."
	case "animalerie":
		txt = "L'animalerie : à gauche, le hall des animaux (poissons rouges, hamsters, lapins, oiseaux, tortues, chatons, chiots). Ils ne sont ni nourris ni élevés : de nouveaux pensionnaires arrivent tout seuls dans chaque enclos, et il faut un vendeur par enclos pour les vendre. À droite, l'atelier fabrique croquettes, pâtée, graines, litière, cages, paniers et arbres à chat avec les produits de la ville, que le camion de l'animalerie va acheter. Au bout, les rayons des accessoires (laisses, colliers, selles, bols en bois…), achetés en ville par le même camion et revendus trois fois leur prix."
	case "veto":
		txt = "La clinique vétérinaire : deux zones, chacune avec sa porte, son parking et sa caisse. Dans la clinique, chaque animal a un mal et suit son parcours : consultation, parfois radio, échographie, bloc opératoire et chenil de réveil ; il repart avec un remède fait au laboratoire, avec des produits de la ville que le camion va acheter. Au toilettage : bain (au savon de l'herboristerie), séchage (avec une serviette de la filature), tonte et coupe des griffes. Il faut un employé par salle et par poste."
	case "cirque":
		txt = "Le cirque : sous le chapiteau, des séances à heure fixe. Le public prend son billet à la billetterie, passe parfois aux stands de friandises (du Palais des Douceurs), puis s'assoit ; le chapiteau ferme et chaque famille d'artistes recrutée passe à son tour en piste. Les familles se recrutent avec de l'argent et arrivent avec leur numéro de base ; on leur apprend de nouvelles figures avec des points d'école. Le camion du cirque achète les costumes (Maison de la Mode), le maquillage (parfumerie) et les accessoires (bricolage) : sans eux, le numéro rapporte moitié moins."
	case "aeroport":
		txt = "L'aéroport de Clairbourg : la navette amène les passagers, qui achètent leur billet au comptoir d'enregistrement, passent la sûreté (certains tentent de passer des choses amusantes : saisies, et une amende), font un tour au drugstore puis embarquent. Les avions atterrissent, débarquent des touristes (une partie va à l'hôtel), embarquent et redécollent. Des pannes, aussi : les réparateurs s'en chargent. Il ne demande rien aux autres lieux ; il n'est ouvert que quand tu joues."
	case "italien":
		txt = "Le restaurant italien : ni entrée, ni dessert, juste des pâtes. Chaque client prend une assiette de pâtes (douze plats, de la bolognaise aux lasagnes) et une bière. Les pâtes arrivent de la fabrique de pâtes, les sauces se font sur place avec les produits de la ville. Il n'est ouvert que quand tu joues."
	case "mer":
		txt = "Le restaurant de la mer : chaque client prend une entrée puis un plat (huîtres, Saint-Jacques, gambas, rillettes de sardines ; brandade, moules frites, tartare, pavé de saumon au miel), et chaque table reçoit du vin blanc, du pain et du beurre. Serveurs en salle, chefs et commis en cuisine, comme à la crêperie. Il n'est ouvert que quand tu joues."
	case "creperie":
		txt = "La crêperie est un restaurant : en haut la cuisine, en bas la salle (puis la terrasse, dehors). Les clients s'assoient à une table propre, des serveurs prennent les commandes et des commis aident les chefs. Ses ingrédients arrivent en camion de tes autres lieux. Elle n'est ouverte que quand tu joues."
	case "mine":
		txt = "La mine n'a personne : tout y est automatique. Ses foreuses creusent le charbon, le fer, le cuivre, l'argent, l'or et quatre pierres précieuses ; ses wagonnets les descendent aux fonderies (il leur faut du charbon) et à la laverie. Le train de la ville achète les lingots de fer et de cuivre ; l'argent, l'or et les pierres partent à la bijouterie par le train des bijoux."
	case "bijouterie":
		txt = "La bijouterie a dix zones : l'argent, l'or, le platine, le topaze, le saphir, l'émeraude, le rubis, l'obsidienne, le diamant et la perle. Dans l'arrière-boutique, chaque bijoutier fabrique son bijou avec l'argent, l'or et les pierres que le train des bijoux apporte de la mine (les perles viennent du port, en camion), et le pose dans sa vitrine. Les vendeurs montrent les bijoux aux clients et les encaissent ; une zone bien notée reçoit plus de clients."
	case "pharma":
		txt = "La pharmacie fabrique ses remèdes dans ses laboratoires, en arrière-boutique : le Sérénix avec la passiflore et la verveine de l'herboristerie, neuf autres avec des plantes rares que rapportent ses explorateurs (formés avec des points du collège). Les patients demandent 1 à 5 remèdes ; les pharmaciens (points d'université) les cherchent dans les armoires."
	case "parfumerie":
		txt = "La parfumerie fait des parfums avec des fleurs : violettes, mimosa, fleur d'oranger, tubéreuses, ylang-ylang, patchouli, vétiver, et les roses, le jasmin, les lys et les iris du fleuriste. Les alambics en tirent des essences ; l'atelier en fait des eaux de toilette et des parfums (à la vodka du domaine), des savons (à l'huile d'olive de l'huilerie), des bougies (à la cire d'abeille de ma ferme) et un coffret."
	case "filature":
		txt = "La filature fait du tissu, comme autrefois : du coton, du lin et du chanvre dans ses champs ; des moutons mérinos, des chèvres cachemire et des lapins angora (nourris au foin et aux carottes de ma ferme), des vers à soie (aux feuilles du mûrier). Le filage en fait des bobines et des pelotes ; l'atelier, sur son tapis roulant, des toiles, des cordes, des rideaux, des tapis (aux pigments de la teinturerie). La boutique est une mercerie."
	case "teinturerie":
		txt = "La teinturerie fait des couleurs avec des plantes, comme autrefois : garance, pastel, gaude, coquelicots, indigo, sureau, safran, et les dahlias et les iris du fleuriste. Les cuves en font des pigments, l'atelier des peintures (à l'huile de lin de l'huilerie), des encres et des aquarelles (à la gomme de ses acacias), des pastels (à la cire d'abeille de ma ferme), des boîtes et le coffret de l'artiste."
	case "sylvi":
		txt = "Le sylviculteur plante sa forêt : châtaigniers, hêtres, charmes, chênes et frênes. Les bûcherons abattent les arbres, rangent les troncs au parc à grumes et replantent ; à l'atelier, les fendeuses, la scie, le broyeur, la presse et la meule en font du bois de chauffage (bûches, petit bois, granulés, briquettes, charbon), vendu sur place. Avec la papeterie, une seconde forêt (peupliers, épicéas, tilleuls, cèdres) lui fournit sa pâte à papier, des bols, des jouets et des crayons."
	case "musee":
		txt = "Le musée expose tes badges, une vitrine par lieu. Chaque badge fait monter les gains de son lieu de 2 % ; une vitrine complète double ce bonus. Les badges des lieux qui ne gagnent rien font monter les gains de toute la ville."
	case "hotel":
		txt = "L'hôtel loue ses quarante chambres, sur quatre étages. Chacune a sa salle de bain. Les hommes et femmes à tout faire y montent les meubles du magasin de meubles et, une fois formés, les améliorent ; le personnel de ménage y met les draps, la serviette, le savon, une feuille, un crayon et une truffe. Les clients arrivent en taxi, dorment, prennent leur petit-déjeuner au buffet et paient selon les meubles de leur chambre. La camionnette achète tout aux commerces de la ville."
	case "meubles":
		txt = "Le magasin de meubles fabrique seize meubles en bois, de la chaise au cabinet en ébène, et les expose dans sa salle d'exposition, pièce par pièce. Les clients choisissent, paient à la caisse et repartent les mains vides : les camions de livraison leur portent leurs meubles, et l'argent arrive au retour du camion."
	case "bricolage":
		txt = "Le magasin de bricolage a deux parties : le magasin (outils, quincaillerie, lasure, peinture) et la cour des matériaux, où les clients viennent en voiture charger leurs planches, tasseaux, lames de terrasse, piquets et linteaux. Son atelier forge les clous, les vis, les boulons et les outils avec le fer de la mine, qui arrive par son propre train ; sa scierie scie le bois du sylviculteur."
	case "papeterie":
		txt = "La papeterie vend un peu de tout. Son atelier fait des feuilles (blanches, de couleur, bristol, papier à dessin), des cahiers, des trousses et des livres reliés de cuir, et imprime des magazines et des jeux à gratter. La pâte à papier arrive du sylviculteur, les pigments de la teinturerie, les peaux de la ferme d'élevage (sa tannerie en fait du cuir) ; son rayon en vrac revend les bols, les jouets et les crayons du sylviculteur."
	case "fleuriste":
		txt = "Le fleuriste fait pousser ses fleurs dans son jardin (tulipes, roses, lys… et des orchidées sous serre) ; les jardiniers les rangent dans la chambre froide, et les fleuristes en font des bouquets et des compositions sur leurs tables, puis les posent en vitrine. Il a ses clients, ses commandes, et les voleurs aiment sa caisse."
	case "japon":
		txt = "Le restaurant japonais n'a ni serveur ni commis : chaque chef va chercher ses ingrédients à la réserve et pose son plat sur le tapis roulant, qui passe devant les clients assis aux comptoirs. Chacun prend autant de plats que le restaurant a d'étoiles, ses préférés d'abord, et paie à la caisse en sortant."
	case "aqua":
		txt = "Le centre aquatique a 13 zones, toutes achetables dès le départ : bassins, toboggans, plongeoir, sauna, hammam, jacuzzi, massages, transats… Il ne consomme rien : les visiteurs paient l'entrée, se changent au vestiaire (il en faut au moins une cabine) et vont d'une zone à l'autre. Chaque zone s'agrandit."
	}
	return txt
}

func (g *game) drawBuyPlace(dst *ebiten.Image) {
	p := g.buying
	if p == nil {
		g.panel = panelNone
		return
	}
	w, h := 940.0, 520.0
	if p.ID == "bijouterie" { // (la place de l'avertissement des voleurs)
		h = 610
	}
	x, y := g.panelFrame(dst, tr.F("Acheter {lieu} ?", "lieu", lowerTr(p.Name)), w, h)
	txt := placeDesc(p.ID)
	sz := 26.0 // (un texte long s'écrit plus petit : il ne doit pas toucher le prix)
	ls := wrap(txt, sz, w-120, false)
	for sz > 18 && float64(len(ls))*sz*1.38 > 190 {
		sz -= 1
		ls = wrap(txt, sz, w-120, false)
	}
	for i, l := range ls {
		say(dst, l, x+w/2, y+56+float64(i)*sz*1.38, sz, false, 0, rgb(0x5a4a3a))
	}
	price := g.sim.PriceOf(p)
	coin(dst, x+w/2-textWidth(money(price), 44, true)/2-34, y+270, 22)
	say(dst, money(price), x+w/2+10, y+270, 44, true, 0, rgb(0x3b2a10))
	if price < p.Price { // cadeau du maire : l'ancien prix barré
		ow, nw := textWidth(money(p.Price), 28, true), textWidth(money(price), 44, true)
		ox := x + w/2 + 10 + nw/2 + 30 + ow/2
		say(dst, money(p.Price), ox, y+272, 28, true, 0, rgb(0x9a8a7a))
		line(dst, ox-ow/2-6, y+272, ox+ow/2+6, y+272, 3, rgb(0xd9534f))
		say(dst, map[bool]string{true: "Moitié prix : cadeau du maire !", false: "Quart du prix : cadeau du maire !"}[g.sim.Boost.Mul() == 2], x+w/2, y+320, 24, true, 0, rgb(0xd9534f))
	}
	if p.ID == "bijouterie" { // (demande : prévenir avant l'achat)
		wy := y + 330
		if price < p.Price {
			wy = y + 366
		}
		roundRect(dst, x+50, wy-30, w-100, 60, 14, rgba(0xd9534f, 0.12))
		sayFit(dst, tr.F("Attention : une bijouterie attire les voleurs ({n} de plus en ville) !", "n", itoa(sim.BijThieves)), x+w/2, wy, 24, true, 0, w-130, rgb(0xb03a3a))
	}
	ok := g.sim.Money >= price
	label := "Acheter"
	if !ok {
		label = "Pas assez d'argent"
	}
	g.btn(dst, label, x+w/2-180, y+h-180, 360, 76, 0x2fa86b, ok, func() {
		if g.sim.BuyPlace(p) {
			g.snd.play(sUnlock)
			g.closePanel()
			g.goPlace(p)
		}
	})
}

func (g *game) superTile() tile {
	t := g.placeTile("super", "Supermarché", 0x2fa86b)
	t.id = "supermarche"
	return t
}

// placeTile : tuile d'un lieu qui s'achète sur la carte.
func (g *game) placeTile(id, name string, col uint32) tile {
	sup := g.sim.Place(id)
	t := tile{id: id, name: name, col: col, open: true, place: id}
	if id == "musee" { // (offert dès le départ : les badges)
		got := 0
		for _, ok := range g.sim.Badges {
			if ok {
				got++
			}
		}
		t.status = tr.F("{a} badges sur {b}", "a", itoa(got), "b", itoa(len(sim.Badges)))
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if id == "biblio" { // (offerte : elle s'ouvre avec le premier point d'université)
		switch {
		case !sup.Owned:
			t.open, t.status = false, "S'ouvre avec le premier point d'université"
		case !g.sim.HasLibrarian():
			t.status = "Il lui faut un directeur"
		default:
			t.status = tr.F("Ouverte : {n} livre(s) écrit(s)", "n", itoa(g.sim.BibWritten()))
		}
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if id == "caserne" { // (offerte : elle s'ouvre avec la boulangerie)
		switch {
		case !sup.Owned:
			t.open, t.status = false, "S'ouvre avec la boulangerie"
		case !g.sim.HasCommander():
			t.status = "Il lui faut un commandant"
		default:
			t.status = tr.F("Ouverte : {n} PPI à répartir", "n", itoa(g.sim.PPI()))
		}
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if id == "hopital" { // (offert : il s'ouvre avec le parc d'attractions)
		switch {
		case !sup.Owned:
			t.open, t.status = false, "S'ouvre avec le parc d'attractions"
		case !g.sim.HasDirector():
			t.status = "Il lui faut un directeur d'hôpital"
		default:
			t.status = tr.F("Facteur épidémiologique : {f}", "f", g.sim.EpidRiskText())
		}
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if id == "prison" { // (offerte : elle s'ouvre avec la première garde à vue)
		held, _, _ := g.sim.PrisonStats()
		switch {
		case !sup.Owned:
			t.open, t.status = false, "S'ouvre avec la première garde à vue"
		case !g.sim.HasWarden():
			t.status = "Il lui faut un directeur"
		default:
			t.status = tr.F("Ouverte : {n} détenu(s)", "n", itoa(held))
		}
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if id == "commissariat" { // (offert : il s'ouvre avec le supermarché)
		switch {
		case !sup.Owned:
			t.open, t.status = false, "S'ouvre avec le supermarché"
		case !g.sim.HasChief():
			t.status = "Il lui faut un commissaire"
		default:
			n := 0
			for k := 1; k <= sim.PolCars(); k++ {
				if g.sim.PolOnPatrol(k) {
					n++
				}
			}
			t.status = tr.F("Ouvert : {n} patrouille(s)", "n", itoa(n))
		}
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if sup.Owned && id == "ecole" {
		t.status = "Ouvert"
		if n := g.totalPoints(); n > 0 {
			t.status = tr.F("{n} point(s) à répartir (mairie)", "n", itoa(n))
		}
		t.fn = func() { g.goPlace(sup) }
		return t
	}
	if sup.Owned {
		t.status = "Ouvert"
		if !sup.HasCashier() && sup.QueueLen() > 0 {
			t.status = tr.F("{n} client(s) attendent !", "n", itoa(sup.QueueLen()))
		}
		t.fn = func() { g.goPlace(sup) }
	} else {
		t.status = tr.F("À vendre : {prix}", "prix", money(g.sim.PriceOf(sup)))
		if g.sim.PriceOf(sup) < sup.Price {
			t.status += tr.F(" (−{n} %)", "n", itoa(int(math.Round(100-100*g.sim.PriceOf(sup)/sup.Price))))
		}
		t.fn = func() { g.buying = sup; g.openPanel(panelBuy) }
	}
	return t
}

// parcHint : au parc, les premières étapes dans l'ordre (caissière, petit train,
// son employé, des trottinettes, un petit train plus grand), puis ce qui manque.
func (g *game) parcHint(p *sim.Place) (string, V, bool) {
	gs := g.sim
	pl := gs.Player
	lv := func(k string) int { return gs.Levels["parc."+k] }
	spotAt := func(id string) (sim.Rect, bool) {
		for _, sp := range p.Spots {
			if sp.ID == id && p.SpotVisible(sp) {
				return sp.Zone, true
			}
		}
		return sim.Rect{}, false
	}
	// une case ou une zone : « reste dessus » quand on y est, sinon on y mène
	goTo := func(txt string, z sim.Rect) (string, V, bool) {
		if z.Has(pl.Pos) {
			return "Reste immobile sur la case : l'argent s'y verse…", V{}, false
		}
		return txt, z.C(), true
	}
	var train *sim.Ride
	for _, r := range p.Parc.Rides {
		if r.Kind.ID == "train" {
			train = r
		}
	}
	// 1. une caissière à la caisse 1
	if lv("caissiere1") == 0 {
		if z, ok := spotAt("caissiere1"); ok {
			return goTo("Embauche une caissière : sa case est derrière la caisse 1, sur la place de l'entrée.", z)
		}
	}
	// 2. le petit train
	if train != nil && !p.RideBuilt(train) {
		for _, u := range p.Unlocks {
			if u.ID == "attr_train" {
				return goTo("Achète le petit train : arrête-toi sur sa zone, à gauche de l'avenue.", u.Zone)
			}
		}
	}
	// 3. son employé
	if train != nil && lv("operateur_train") == 0 {
		if z, ok := spotAt("operateur_train"); ok {
			if p.RideManned(train) {
				return "Tu fais monter et descendre les visiteurs du petit train. Embauche un employé pour être libre !", V{}, false
			}
			return goTo("Embauche un employé pour le petit train : sa case est à côté de sa cabine rouge.", z)
		}
	}
	// 4. des trottinettes
	if lv("trott") == 0 {
		if z, ok := spotAt("trott"); ok {
			return goTo("Achète des trottinettes : leur case est à côté du râtelier, sur la place de l'entrée.", z)
		}
	}
	// 5. un petit train plus grand
	if train != nil && lv("taille_train") == 0 {
		if z, ok := spotAt("taille_train"); ok {
			return goTo("Agrandis le petit train (Taille +1) : un tour plus long rend les visiteurs plus heureux.", z)
		}
	}
	// ensuite : une attraction qui ne tourne pas, une caisse sans personne, le parking plein
	for _, r := range p.Parc.Rides {
		if p.RideBuilt(r) && !p.RideManned(r) && len(r.Queue) > 0 {
			if z, ok := spotAt("operateur_" + r.Kind.ID); ok {
				return goTo(tr.F("« {nom} » n'a pas d'employé : des visiteurs attendent ! Embauche-le, ou entre dans sa cabine rouge.", "nom", tr.T(r.Kind.Name)), z)
			}
		}
	}
	for _, r := range p.Parc.Regs {
		if p.ParcRegOpen(r) && !p.ParcRegManned(r) && len(r.Queue) > 0 {
			return tr.F("Des visiteurs attendent à la caisse {n} : embauche une caissière, ou mets-toi derrière la cabine.", "n", itoa(r.N)), r.Pos, true
		}
	}
	if p.Parc.Refused > 0 && p.ParcParkTotal() < sim.ParcParkMax && p.ParcParkTotal()-p.ParkUsedParc() <= 2 {
		if z, ok := spotAt("parking"); ok {
			return goTo("Le parking est plein : des visiteurs repartent ! Agrandis-le (case dans ta zone, à gauche).", z)
		}
	}
	// sinon : l'achat le moins cher à portée (une attraction, une caisse)
	best, bestTxt := 1e18, ""
	var bz sim.Rect
	for _, u := range p.Unlocks {
		if !u.Done && p.Visible(u) && gs.Money >= u.Cost-u.Paid && u.Cost < best {
			best, bz = u.Cost, u.Zone
			bestTxt = tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name))
		}
	}
	if bestTxt != "" {
		return goTo(bestTxt, bz)
	}
	return "", V{}, false
}

// pizzaCarryHint : le joueur porte une pizza : crue, au four ; cuite, au scooter qui l'attend ou au comptoir.
func (g *game) pizzaCarryHint(p *sim.Place) (string, V, bool) {
	for _, it := range g.sim.Player.Carry {
		if _, raw := sim.CookedPizza(it); raw {
			for _, s := range p.Stations {
				if s.Kind == sim.Oven && s.Built {
					return "Cette pizza est crue : enfourne-la, à gauche du four.", s.Zone.C(), true
				}
			}
		}
	}
	for _, it := range g.sim.Player.Carry {
		if _, ok := sim.RawPizza(it); !ok {
			continue
		}
		for _, sc := range p.Crep.Scooters {
			if sc.Built() && sc.State == sim.ScWaitFood {
				for _, w := range sc.Wants {
					if w == it {
						return "Un scooter attend cette pizza : arrête-toi à côté de lui.", sc.Zone().C(), true
					}
				}
			}
		}
		for _, s := range p.Stations {
			if s.Kind == sim.Shelf && s.Built && s.Item == it {
				return "Pose-la sur le comptoir (côté cuisine ou côté salle), ou apporte-la à une table qui l'attend.", s.Body.C(), true
			}
		}
	}
	return "", V{}, false
}

// salonHint : un poste ou un bac à acheter, puis un coiffeur.
func (g *game) salonHint(p *sim.Place) (string, V, bool) {
	gs := g.sim
	if p.SalBacs(0)+p.SalStands(0) == 0 {
		for _, u := range p.Unlocks {
			if (u.ID == "poste_hommes_1" || u.ID == "bac_hommes_1") && !u.Done {
				return tr.F("Tu peux acheter « {nom} » : arrête-toi sur sa zone.", "nom", tr.T(u.Name)), u.Zone.C(), true
			}
		}
	}
	if gs.Levels["salon.ouvriers_hommes"] == 0 {
		return "Embauche un coiffeur : il tient la caisse, fait les shampoings, les coupes et le ménage.", sim.SalHireZone(0).C(), true
	}
	return "", V{}, false
}

// workshopHint : boulangerie et glacier, tant qu'il n'y a pas d'employé.
func (g *game) workshopHint(p *sim.Place) (string, V, bool) {
	pl := g.sim.Player
	if len(pl.Carry) > 0 {
		for _, it := range pl.Carry {
			for _, s := range p.Stations {
				if !s.Built {
					continue
				}
				if s.Kind == sim.Shelf && s.Item == it && s.Stock < s.StockMax {
					return "Mets-le en vitrine (zone au-dessus de la vitrine).", s.Zone.C(), true
				}
				if s.Kind == sim.Machine {
					for _, in := range s.Inputs {
						if in == it && s.Buf[in] < s.BufMax {
							return "Dépose les ingrédients dans le dépôt (bleu) d'une machine.", s.Zone.C(), true
						}
					}
				}
			}
		}
		return "", V{}, false
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Machine && s.Built && s.Pile > 0 {
			return "Des produits sont prêts : ramasse-les à la sortie de la machine.", s.OutZone.C(), true
		}
	}
	for _, s := range p.Stations {
		if s.Kind == sim.Machine && s.Built {
			for _, in := range s.Inputs {
				if s.Buf[in] < 3 {
					if pal := p.Station("palette_" + itoa(int(in))); pal != nil && pal.Pile > 0 {
						return "Va chercher des ingrédients à la réserve, en haut.", pal.Zone.C(), true
					}
				}
			}
		}
	}
	for _, s := range p.Stations { // (l'herboristerie : ses champs)
		if s.Kind == sim.Field && s.Built {
			return "Marche dans un champ mûr pour récolter, puis remplis son étal.", s.Body.C(), true
		}
	}
	if p.ID == "mode" { // (20/12 : « la maison de la mode n'est pas approvisionnée » : dire d'où vient ce qui manque)
		if it, from, drone, ok := g.sim.ModeMissing(); ok {
			name := tr.T(sim.Items[it].Name)
			switch {
			case from == "mine":
				return tr.F("Il manque « {produit} » : il arrive de la mine par le train de la bijouterie.", "produit", name), V{}, false
			case drone && from == "filature":
				return tr.F("Il manque « {produit} » : à la filature, achète le drone de sa réserve ; il l'apportera au camion de la Mode.", "produit", name), V{}, false
			case drone && from == "elevage":
				return tr.F("Il manque « {produit} » : à la ferme d'élevage, achète le drone de sa réserve ; il l'apportera au camion de la Mode.", "produit", name), V{}, false
			case drone && from == "exotique":
				return tr.F("Il manque « {produit} » : à la ferme exotique, achète le drone de sa réserve ; il l'apportera au camion de la Mode.", "produit", name), V{}, false
			case drone && from == "port":
				return tr.F("Il manque « {produit} » : au port, achète le drone de sa réserve ; il l'apportera au camion de la Mode.", "produit", name), V{}, false
			default:
				return tr.F("« {produit} » est en route : le camion l'apporte dès que la réserve, là-bas, en a.", "produit", name), V{}, false
			}
		}
	}
	return tr.F("Les ingrédients arrivent de la ferme : remplis son quai « → {lieu} ».", "lieu", tr.T(strings.ToLower(p.Name[3:]))), V{}, false
}

// ---------------------------------------------------------------- points de l'école

func (g *game) totalPoints() int {
	n := 0
	for _, t := range sim.PointTypes {
		n += g.sim.Points(t)
	}
	return n
}

func (g *game) hasPoints() bool { return g.totalPoints() > 0 }

var pointNames = map[string]string{"ouvrier": "Ouvrier", "marketing": "Marketing", "comptable": "Comptable", "formation": "Formation"}

// tabs des points : un onglet par niveau de l'école.
var pointTabs = []struct{ name, sub string }{
	{"Primaire", "Ouvriers : agronomes, soigneurs, entraînement, mécaniciens, chefs"},
	{"Collège", "Clients : panier moyen, clients fidèles, réclame"},
	{"Lycée", "Argent : comptables, logistique"},
	{"Université", "École : formation et pédagogie"},
}

// drawPointsPanel : répartir les points de l'école dans les lieux (à la mairie).
func (g *game) drawPointsPanel(dst *ebiten.Image) {
	if g.pending == nil {
		g.pending = map[string]int{}
	}
	w, h := math.Min(1560, scr.VW-60), 1000.0
	x, y := g.panelFrame(dst, "Mairie de Clairbourg", w, h)
	g.veilleurBand(dst, x+30, y+16, w-60)
	y0 := y
	y += 104 // sous le veilleur
	// ce qui reste à répartir (moins ce qui est choisi)
	left := map[string]int{}
	for _, t := range sim.PointTypes {
		left[t] = g.sim.Points(t)
	}
	for key, n := range g.pending {
		left[pendingType(g.sim, key)] -= n
	}
	// onglets
	tw := (w - 60) / 4
	for i, t := range sim.PointTypes {
		i := i
		tx := x + 30 + float64(i)*tw
		sel := g.ptsTab == i
		a := 0.3
		if sel {
			a = 1
		}
		roundRect(dst, tx+4, y+8, tw-8, 74, 16, rgba(levelColUI(i), a))
		if g.hover(tx+4, y+8, tw-8, 74) && !sel {
			roundRect(dst, tx+4, y+8, tw-8, 74, 16, rgba(0xffffff, 0.2))
		}
		c := rgb(0x3b2a10)
		if sel {
			c = rgb(0xffffff)
		}
		say(dst, pointTabs[i].name, tx+tw/2, y+32, 24, true, 0, c)
		say(dst, tr.F("{type} : {n} point(s)", "type", tr.T(pointNames[t]), "n", itoa(left[t])), tx+tw/2, y+62, 19, false, 0, c)
		if left[t] > 0 && !sel {
			circle(dst, tx+tw-22, y+18, 11, rgb(0xd9534f))
		}
		g.addButton(tx+4, y+8, tw-8, 74, func() { g.ptsTab = i })
	}
	tab := g.ptsTab
	t := sim.PointTypes[tab]
	y += 92
	say(dst, tr.F("{a}{b}", "a", tr.T(pointTabs[tab].sub), "b", tr.T(". Une fois validés, les points ne peuvent plus être déplacés.")), x+w/2, y+16, 19, false, 0, rgb(0x5a4a3a))
	y += 40
	// lieux qui acceptent ce type de point
	var places []*sim.Place
	for _, p := range g.sim.Places {
		if !p.Owned {
			continue
		}
		for _, k := range p.PointKinds() {
			if k.Type == t {
				places = append(places, p)
				break
			}
		}
	}
	var cur *sim.Place
	for _, p := range places {
		if p.ID == g.ptsPlace {
			cur = p
		}
	}
	if cur == nil && len(places) > 0 {
		cur = places[0]
	}
	by := y0 + h - 182 // boutons en bas de la fenêtre
	listH := by - 20 - y
	lw := 300.0
	roundRect(dst, x+30, y, lw, listH, 16, rgb(0xeadcc2))
	// ascenseur : trop de lieux pour la hauteur → on fait défiler (molette ou flèches)
	vis := max(1, int((listH-10)/70))
	if len(places) > vis {
		vis = max(1, int((listH-70)/70)) // (la place des flèches en bas)
		maxS := len(places) - vis
		if g.hover(x, y-10, lw+60, listH+20) { // (toute la colonne des lieux)
			if wy := g.wheelAcc; wy > 0 {
				g.ptsScroll--
			} else if wy < 0 {
				g.ptsScroll++
			}
			g.wheelAcc = 0
		}
		g.ptsScroll = max(0, min(maxS, g.ptsScroll))
		ay := y + listH - 56
		g.btn(dst, "Haut", x+40, ay, (lw-30)/2, 46, 0x8a6a3a, g.ptsScroll > 0, func() { g.ptsScroll-- })
		g.btn(dst, "Bas", x+50+(lw-30)/2, ay, (lw-30)/2, 46, 0x8a6a3a, g.ptsScroll < maxS, func() { g.ptsScroll++ })
		places = places[g.ptsScroll : g.ptsScroll+vis]
	} else {
		g.ptsScroll = 0
	}
	for i, p := range places {
		p := p
		py := y + 10 + float64(i)*70
		sel := p == cur
		col := rgb(0xf3e9d6)
		if sel {
			col = rgba(levelColUI(tab), 0.85)
		} else if g.hover(x+40, py, lw-20, 60) {
			col = rgb(0xfbf4e6)
		}
		roundRect(dst, x+40, py, lw-20, 60, 12, col)
		sayFit(dst, p.Name, x+40+(lw-20)/2, py+30, 22, true, 0, lw-40, rgb(0x3b2a10))
		// des points en attente ici ?
		n := 0
		for key, v := range g.pending {
			if strings.HasPrefix(key, p.ID+".") && pendingType(g.sim, key) == t {
				n += v
			}
		}
		if n > 0 {
			roundRect(dst, x+lw-12-44, py+8, 44, 26, 10, rgb(0x2fa86b))
			say(dst, "+"+itoa(n), x+lw-12-22, py+21, 16, true, 0, rgb(0xffffff))
		}
		g.addButton(x+40, py, lw-20, 60, func() { g.ptsPlace = p.ID })
	}
	// cartes des usages
	if cur != nil {
		var kinds []sim.PointKind
		for _, k := range cur.PointKinds() {
			if k.Type == t {
				kinds = append(kinds, k)
			}
		}
		rx := x + 30 + lw + 20
		rw := x + w - 30 - rx
		cols := 3
		if len(kinds) <= 4 {
			cols = 2
		} else if len(kinds) > 12 { // (le zoo : une « faim apaisée » par enclos)
			cols = 4
		}
		// au salon, une colonne par zone (7/12) : son nom au-dessus, dans la couleur de son enseigne
		salZones := cur.Salon != nil && t == "ouvrier"
		if salZones {
			cols = len(sim.SalZones)
			for z, zd := range sim.SalZones {
				zx := rx + float64(z)*rw/float64(cols)
				roundRect(dst, zx+5, y, rw/float64(cols)-10, 34, 12, rgb(salThemes[z].accent))
				say(dst, strings.ToUpper(tr.T(zd.Name)), zx+rw/float64(cols)/2, y+17, 18, true, 0, rgb(0xffffff))
			}
			y += 42
		}
		// à la bijouterie (étape 3) : une colonne par zone, sur les trois onglets ; ce qui vaut pour toute la
		// bijouterie (marche, camions) vient dessous, sur une ligne à part
		var bijPos []V
		bijAll := -1.0
		if cur.Bij != nil {
			// (13/12 : huit zones ne tiennent plus : six à la fois, et un ascenseur horizontal — flèches, molette)
			nz := len(sim.BijZones)
			visN := min(nz, 6)
			maxS := nz - visN
			if maxS > 0 {
				if g.hover(rx, y, rw, by-y) {
					if wy := g.wheelAcc; wy > 0 {
						g.bijPtsScroll--
					} else if wy < 0 {
						g.bijPtsScroll++
					}
					g.wheelAcc = 0
				}
				g.bijPtsScroll = max(0, min(maxS, g.bijPtsScroll))
				for d, bx := range []float64{rx, rx + rw - 40} {
					d := d
					on := (d == 0 && g.bijPtsScroll > 0) || (d == 1 && g.bijPtsScroll < maxS)
					g.btn(dst, "", bx, y, 40, 34, 0x8a6a3a, on, func() { g.bijPtsScroll += 2*d - 1 })
					cx, f := bx+20, float64(2*d-1)
					polygon(dst, []V{{X: cx - 7*f, Y: y + 8}, {X: cx + 8*f, Y: y + 17}, {X: cx - 7*f, Y: y + 26}}, rgb(0xffffff))
				}
				rx, rw = rx+46, rw-92
				// la position : une barre sous les noms des zones
				roundRect(dst, rx+5, y+37, rw-10, 6, 3, rgb(0xe2d3b5))
				tw := (rw - 10) * float64(visN) / float64(nz)
				roundRect(dst, rx+5+(rw-10-tw)*float64(g.bijPtsScroll)/float64(maxS), y+37, tw, 6, 3, rgb(0x8a6a3a))
			} else {
				g.bijPtsScroll = 0
			}
			cols = visN
			for z := g.bijPtsScroll; z < g.bijPtsScroll+visN; z++ {
				zd := sim.BijZones[z]
				zx := rx + float64(z-g.bijPtsScroll)*rw/float64(cols)
				roundRect(dst, zx+5, y, rw/float64(cols)-10, 34, 12, rgb(bijThemes[z].accent))
				sayFit(dst, strings.ToUpper(tr.T(zd.Name)), zx+rw/float64(cols)/2, y+17, 18, true, 0, rw/float64(cols)-20, rgb(0xffffff))
			}
			y += 50
			var zoned, global []sim.PointKind
			var names []string
			for _, k := range kinds {
				if sim.BijPointZone(k.Key) >= 0 {
					zoned = append(zoned, k)
					if !slices.Contains(names, k.Name) {
						names = append(names, k.Name)
					}
				} else {
					global = append(global, k)
				}
			}
			kinds = kinds[:0]
			for r, n := range names {
				for _, k := range zoned {
					if z := sim.BijPointZone(k.Key); k.Name == n && z >= g.bijPtsScroll && z < g.bijPtsScroll+cols {
						kinds = append(kinds, k)
						bijPos = append(bijPos, V{X: float64(z - g.bijPtsScroll), Y: float64(r)})
					}
				}
			}
			if len(global) > 0 {
				r := float64(len(names)) + 0.3 // (un peu d'écart : ce n'est plus une zone ; son titre)
				bijAll = r
				for i, k := range global {
					kinds = append(kinds, k)
					bijPos = append(bijPos, V{X: float64(i), Y: r})
				}
			}
		}
		if cur.Mine != nil && t == "ouvrier" {
			av := left[t]
			g.drawMinePoints(dst, cur, kinds, rx, y, rw, by, &av, levelColUI(tab))
			kinds = nil
		}
		cw, ch := rw/float64(cols), 128.0
		if rows := (len(kinds) + cols - 1) / cols; rows > 0 {
			ch = math.Min(128, (by-20-y-float64(rows-1)*8)/float64(rows)) // (tout doit tenir au-dessus des boutons)
		}
		if len(bijPos) > 0 {
			rows := bijPos[len(bijPos)-1].Y + 1
			ch = math.Min(200, (by-20-y-(rows-1)*8)/rows) // (12/12 : 200 et non 150, pour la place des phrases)
			if bijAll > 0 {
				say(dst, "TOUTE LA BIJOUTERIE", rx+8, y+bijAll*(ch+8)-0.15*(ch+8), 16, true, -1, rgb(0x8a6a3a))
			}
		}
		sc := ch / 128                               // cartes plus petites quand il y en a beaucoup
		fs := math.Max(0.8, math.Min(sc, 150.0/128)) // (le texte ne grossit pas au-delà, même si la carte grandit)
		for i, k := range kinds {
			k := k
			kx := rx + float64(i%cols)*cw
			ky := y + float64(i/cols)*(ch+8)
			if len(bijPos) > 0 {
				kx, ky = rx+bijPos[i].X*cw, y+bijPos[i].Y*(ch+8)
			}
			key := cur.ID + "." + k.Key
			have := g.sim.Levels[key]
			pend := g.pending[key]
			// sa sorte : une bande de couleur à gauche et un petit dessin (les gens, les drones, les camions…)
			ic := pointIconColor(k.Icon)
			bz := -1 // (13/12 : à la bijouterie, la carte d'une zone prend la couleur de sa pierre — sinon, quand on
			// fait défiler les zones, toutes les cartes se ressemblent et on croit que rien ne bouge)
			if cur.Bij != nil {
				bz = sim.BijPointZone(k.Key)
			}
			if bz >= 0 {
				roundRect(dst, kx+5, ky, cw-10, ch, 14, rgba(bijThemes[bz].gem, 0.28))
				ic = bijThemes[bz].accent
			} else {
				roundRect(dst, kx+5, ky, cw-10, ch, 14, rgba(levelColUI(tab), 0.22))
			}
			roundRect(dst, kx+5, ky, 12, ch, 6, rgb(ic))
			drawPointIcon(dst, k.Icon, kx+38, ky+22*math.Min(sc, 150.0/128), 15*fs)
			// cartes serrées (le zoo : 20 cartes) : les boutons montent en haut à droite, petits,
			// pour laisser deux lignes lisibles à la phrase du bas (9/12, demande)
			long := k.Desc
			if strings.HasSuffix(k.Key, "_rent") {
				long = tr.F("5 points = 1 % de fabrications gratuites (90 % au plus, à {max} points).", "max", itoa(k.Max))
			}
			compact := sc < 0.85 || len(wrap(long, 14*fs, cw-50, false)) > 1 // (une phrase sur deux lignes : la place pour elle)
			nameY, valY, valW := ky+46*sc, ky+76*sc, cw-110
			// (26/12, demande d'une testeuse : des boutons plus grands, et un « +100 ». Le mot du groupe —
			// entraînement, mécaniciens, soigneurs… — n'est plus écrit : l'icône et la couleur suffisent, et les
			// trois boutons prennent sa place, en haut à droite de la carte)
			gx0 := kx + 38 + 15*fs + 8
			const bgap = 6.0
			bh := math.Max(30, math.Min(36, 32*sc))
			bw := math.Min(70, (kx+cw-15-gx0-2*bgap)/3)
			bx0, by0 := kx+cw-15-3*bw-2*bgap, ky+5

			// la phrase du bas (12/12) : sur deux lignes ; plus longue (cartes étroites de la bijouterie), sur trois ou
			// quatre, le nom et la valeur remontent pour lui faire de la place, au lieu de tasser la fin, illisible
			desc := k.Desc
			if strings.HasSuffix(k.Key, "_rent") { // (rentabilité : la règle, clairement)
				desc = tr.F("5 points = 1 % de fabrications gratuites (90 % au plus, à {max} points).", "max", itoa(k.Max))
			}
			dsz := 14 * fs
			lines := wrap(desc, dsz, cw-50, false)
			for len(lines) > 2 && dsz > 11 {
				dsz -= 0.5
				lines = wrap(desc, dsz, cw-50, false)
			}
			maxL := 2
			if compact && len(lines) > 2 {
				dsz = 14 * fs
				lines = wrap(desc, dsz, cw-50, false)
				fit := func() int { return max(2, min(5, int((ch-7-(50+26*fs)-12-dsz*0.6)/(dsz*1.15))+1)) }
				maxL = fit()
				for len(lines) > maxL && dsz > 11 {
					dsz -= 0.5
					lines = wrap(desc, dsz, cw-50, false)
					maxL = fit()
				}
			}
			if compact {
				mid := ch - 30 - 36 // (entre les boutons et les deux lignes du bas)
				nameY = ky + math.Max(41, 30+mid*0.3)
				valY = ky + math.Max(59, 30+mid*0.8)
				if maxL > 2 {
					nameY, valY = ky+50, ky+50+26*fs
				}
			}
			if top := by0 + bh + 4 + 11*fs; nameY < top { // (le nom sous les boutons, jamais dessous)
				valY += top - nameY
				nameY = top
			}
			say(dst, tr.F("{n} pt", "n", itoa(have)), kx+cw-22, valY, 15*fs, true, 1, rgb(0x8a6a3a))
			sayFit(dst, k.Name, kx+26, nameY, 22*fs, true, -1, cw-50, rgb(0x3b2a10))
			if pend > 0 {
				vs := tr.T(k.Val(have)) + "  →  " + tr.T(k.Val(have+pend))
				if textWidthRaw(vs, 19*fs, true) > valW*1.25 { // (carte étroite : la phrase deviendrait illisible ; seulement la nouvelle valeur)
					vs = "→  " + tr.T(k.Val(have+pend))
				}
				sayFit(dst, vs, kx+26, valY, 19*fs, true, -1, valW, rgb(0x2fa86b))
			} else {
				sayFit(dst, k.Val(have), kx+26, valY, 19*fs, true, -1, valW, rgb(0x5a3a1a))
			}
			// (9/12 : une phrase trop longue passe sur deux lignes au lieu de rétrécir jusqu'à
			// devenir illisible ; elle ne rapetisse un peu que s'il le faut pour tenir sur deux)
			if len(lines) <= 1 && !compact {
				sayFit(dst, desc, kx+26, ky+ch-20*sc, 14*fs, false, -1, cw-50, rgb(0x7a6a5a))
			} else if len(lines) <= 1 {
				sayFit(dst, desc, kx+26, ky+ch-12, dsz, false, -1, cw-50, rgb(0x7a6a5a))
			} else {
				if len(lines) > maxL {
					lines = append(lines[:maxL-1:maxL-1], strings.Join(lines[maxL-1:], " "))
				}
				for j, l := range lines {
					sayFit(dst, l, kx+26, ky+ch-7-dsz*1.15*float64(len(lines)-1-j), dsz, false, -1, cw-50, rgb(0x7a6a5a))
				}
			}
			if k.Max > 0 && have+pend >= k.Max {
				// le maximum est atteint : la case est grisée, « MAX »
				roundRect(dst, kx+5, ky, cw-10, ch, 14, rgba(0x8a8a8a, 0.35))
				roundRect(dst, bx0, by0, 3*bw+2*bgap, bh, 10, rgb(0x9a9a9a))
				say(dst, "MAX", bx0+1.5*bw+bgap, by0+bh/2, 20*fs, true, 0, rgb(0xffffff))
				continue
			}
			for j, n := range []int{1, 10, 100} {
				// « +10 », « +100 » placent jusqu'à 10, 100 points (ce qui reste s'il y en a moins, et pas au-delà du maximum)
				add := min(n, left[t])
				if k.Max > 0 {
					add = min(add, k.Max-have-pend)
				}
				g.btn(dst, "+"+itoa(n), bx0+float64(j)*(bw+bgap), by0, bw, bh, 0x2fa86b, add > 0, func() {
					g.pending[key] += add
				})
			}
		}
	}
	any := len(g.pending) > 0
	g.btn(dst, "Valider", x+w/2-260, by, 240, 70, 0x2fa86b, any, func() {
		for key, n := range g.pending {
			id, k, _ := strings.Cut(key, ".")
			if p := g.sim.Place(id); p != nil {
				for _, kk := range p.PointKinds() {
					if kk.Key == k {
						g.sim.SpendPoints(p, kk, n)
					}
				}
			}
		}
		g.pending = nil
		g.snd.play(sBuy)
		g.toast("Points placés !", "")
	})
	g.btn(dst, "Annuler", x+w/2+20, by, 240, 70, 0x8a7a6a, any, func() { g.pending = nil })
}

// pendingType : type de point d'une clé « lieu.pts_xxx ».
func pendingType(gs *sim.Game, key string) string {
	id, k, _ := strings.Cut(key, ".")
	if p := gs.Place(id); p != nil {
		for _, kk := range p.PointKinds() {
			if kk.Key == k {
				return kk.Type
			}
		}
	}
	return "formation"
}

func levelColUI(i int) uint32 { return levelCol[i] }

// schoolHint : conseils à l'école.
func (g *game) schoolHint(p *sim.Place) (string, V, bool) {
	gs := g.sim
	pl := gs.Player
	reg := p.Station("accueil")
	waiting, seated := 0, 0
	for _, s := range p.Students {
		switch s.State {
		case 0:
			waiting++
		case 1, 2:
			seated++
		}
	}
	// du matériel demandé
	for _, r := range p.Rooms {
		if !r.Built() || r.Want < 0 {
			continue
		}
		if pl.Count(r.Want) > 0 {
			return tr.F("« {classe} » attend ce matériel : apporte-le dans la classe.", "classe", tr.T(r.Name)), r.Body.C(), true
		}
		if sh := p.Station("fourn_" + itoa(int(r.Want))); sh != nil && sh.Pile > 0 && len(p.Workers) == 0 {
			return tr.F("« {classe} » demande : {objet}. Va le chercher au local des fournitures.", "classe", tr.T(r.Name), "objet", tr.T(sim.Items[r.Want].Name)), sh.Zone.C(), true
		}
	}
	// une salle avec des élèves mais sans prof ni toi
	for _, r := range p.Rooms {
		if !r.Built() || p.HasProf(r) {
			continue
		}
		busy := false
		for n := 0; n < p.Tables(r); n++ {
			if s := r.SeatStudent(n); s != nil && s.State == 2 {
				busy = true
			}
		}
		if busy && !p.Teaching(r) && (waiting == 0 || reg.Cashier != nil || seated >= 1) {
			return tr.F("Des élèves t'attendent en « {classe} » : reste dans la classe pour faire cours.", "classe", tr.T(r.Name)), r.Body.C(), true
		}
		if busy && p.Teaching(r) {
			return "Tu fais cours ! Reste dans la classe jusqu'à la fin de la formation (ou embauche un prof).", V{}, false
		}
	}
	if waiting > 0 && reg.Cashier == nil {
		if reg.Zone.Has(pl.Pos) {
			return "Reste à l'accueil : tu inscris les élèves qui attendent.", V{}, false
		}
		return "Des élèves attendent : va à l'accueil pour les inscrire.", reg.Zone.C(), true
	}
	if g.hasPoints() {
		return "Tu as des points à répartir : va à la mairie (Tab, puis Mairie).", V{}, false
	}
	return "", V{}, false
}

// roundShortcut : bouton rond (raccourci), qui brille quand un achat est possible.
func (g *game) roundShortcut(dst *ebiten.Image, x, y float64, hot bool, icon func(cx, cy float64), fn func()) {
	d := 70.0
	cx, cy := x+d/2+3, y+d/2
	if hot {
		k := 0.5 + 0.5*math.Sin(g.t*4)
		circle(dst, cx, cy, d/2+8+3*k, rgba(0xffd23f, 0.35+0.3*k))
	}
	circle(dst, cx, cy+4, d/2, rgba(0x000000, 0.25))
	circle(dst, cx, cy, d/2, rgb(0xfff8ea))
	if g.hover(cx-d/2, cy-d/2, d, d) {
		circle(dst, cx, cy, d/2, rgba(0xffffff, 0.4))
	}
	icon(cx, cy)
	if hot {
		badge(dst, cx+d/2-6, cy-d/2+6, g.t)
	}
	g.addButton(cx-d/2, cy-d/2, d, d, fn)
}

// musBonusText : ce que rapporte la vitrine (le musée).
func (g *game) musBonusText(id string) string {
	p := pctStr(g.sim.MusBonus(id))
	town, full := g.sim.MusTown(id), g.sim.MusFull(id)
	switch {
	case town && full:
		return tr.F("Bonus : +{p} % aux gains de toute la ville (vitrine complète : bonus doublé !)", "p", p)
	case town:
		return tr.F("Bonus : +{p} % aux gains de toute la ville", "p", p)
	case full:
		return tr.F("Bonus : +{p} % aux gains de ce lieu (vitrine complète : bonus doublé !)", "p", p)
	}
	return tr.F("Bonus : +{p} % aux gains de ce lieu", "p", p)
}

// pctStr : 0,185 → « 18,5 » (une décimale, seulement si elle sert).
func pctStr(f float64) string {
	v := math.Round(f * 1000)
	s := itoa(int(v) / 10)
	if int(v)%10 != 0 {
		s += tr.T(",") + itoa(int(v)%10)
	}
	return s
}
