package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"ville/sim"
	"ville/tr"
)

// L'hélicoptère : dans la zone du joueur de chaque lieu, à côté de l'hélisurface,
// une case (téléporteur) par destination (la carte et les autres lieux achetés).
// On reste une seconde dessus pour partir. Raccourcis : 1 à 9 (lieux), 0 (carte),
// V (mairie), P (personnage). Le vestiaire ouvre aussi la page « Personnage ».

var busOrder = []string{"ferme", "musee", "ecole", "biblio", "super", "cremerie", "exotique", "boulangerie", "glacier", "elevage", "boucherie", "port", "domaine", "creperie", "patisserie", "pates", "huilerie", "herbo", "sauciere", "parc", "pharma", "pizzeria", "salon", "zoo", "aqua", "italien", "palais", "mine", "bijouterie", "japon", "fleuriste", "teinturerie", "parfumerie", "filature", "mode", "mer", "sylvi", "papeterie", "bricolage", "meubles", "hotel", "grand", "aeroport", "animalerie", "veto", "cirque", "commissariat", "prison", "caserne", "hopital"} // (le port : touche 0 ; le domaine : sans touche au départ)

var busNames = map[string]string{"aeroport": "Aéroport", "animalerie": "Animalerie", "veto": "Clinique", "cirque": "Cirque", "italien": "Trattoria", "pates": "Pâtes", "sauciere": "Sauces", "musee": "Musée", "biblio": "Bibliothèque", "mer": "Mer", "sylvi": "Forêt", "papeterie": "Papeterie", "bricolage": "Bricolage", "hotel": "Hôtel", "grand": "Grand Restaurant", "meubles": "Meubles", "ferme": "Ma ferme", "ecole": "École", "super": "Supermarché", "boulangerie": "Boulangerie", "cremerie": "Crèmerie", "glacier": "Glacier", "elevage": "Élevage", "boucherie": "Boucherie", "exotique": "Exotique", "port": "Port", "domaine": "Domaine", "creperie": "Crêperie", "patisserie": "Pâtisserie", "herbo": "Herbes", "parc": "Parc", "pharma": "Pharmacie", "huilerie": "Huilerie", "pizzeria": "Pizzeria", "salon": "Coiffure", "zoo": "Zoo", "aqua": "Piscine", "palais": "Douceurs", "mine": "Mine", "bijouterie": "Bijoux", "japon": "Japonais", "fleuriste": "Fleuriste", "teinturerie": "Teinturerie", "parfumerie": "Parfums", "filature": "Filature", "mode": "Mode", "commissariat": "Police", "prison": "Prison", "caserne": "Pompiers", "hopital": "Hôpital"}
var busCols = map[string]uint32{"aeroport": 0x2f6fd0, "animalerie": 0xe0803a, "veto": 0x2f8ab0, "cirque": 0xc8302a, "italien": 0x2a8a3a, "pates": 0x2a7a3a, "sauciere": 0xd4a017, "musee": 0x6a4a8a, "biblio": 0x8a5a34, "mer": 0x1f6fb0, "sylvi": 0x4a7a2a, "papeterie": 0x2a4a6a, "bricolage": 0xe07a1f, "hotel": 0x7a1f35, "grand": 0x6a1420, "meubles": 0x7a4a2a, "ferme": 0xc0623a, "ecole": 0xd4a017, "super": 0x2fa86b, "boulangerie": 0xa0522d, "cremerie": 0x7fb3d5, "glacier": 0x5aa0e0, "elevage": 0x8a5a2b, "boucherie": 0xb03a3a, "exotique": 0x1f8a5a, "port": 0x2b6cd6, "domaine": 0x7a2a4a, "creperie": 0xd9a55a, "patisserie": 0xe0567f, "herbo": 0x5a8a4a, "parc": 0xff8a3d, "pharma": 0x2f9a6a, "huilerie": 0x8a8a2a, "pizzeria": 0xc0392b, "salon": 0xd2557f, "zoo": 0x7a9a2a, "aqua": 0x1f9fd8, "palais": 0xf49ac1, "mine": 0x7d6a55, "bijouterie": 0x9b59b6, "japon": 0xb8322a, "fleuriste": 0xff6fa8, "teinturerie": 0x2a5a8a, "parfumerie": 0x7a4a8a, "filature": 0x8a5a3a, "mode": 0x2a2a3a, "commissariat": 0x2b4f8a, "prison": 0x5d6d7e, "caserne": 0xd62d20, "hopital": 0xe74c3c, "": 0x5b7fd6}

type busDest struct {
	id   string // "" : la carte
	zone sim.Rect
	here bool // le lieu où l'on est (grisé : la liste reste complète et à la même place)
}

func (g *game) busDests(p *sim.Place) []busDest {
	ids := []string{""}
	for _, id := range busOrder {
		if q := g.sim.Place(id); q != nil && q.Owned {
			ids = append(ids, id)
		}
	}
	var out []busDest
	for i, id := range ids {
		out = append(out, busDest{id: id, zone: p.YardTele(i), here: id == p.ID})
	}
	return out
}

func (g *game) busGo(id string) {
	g.busT = 0
	if id == "" {
		g.goMap()
		return
	}
	if q := g.sim.Place(id); q != nil && q.Owned {
		g.snd.play(sClick)
		g.goPlace(q)
	}
}

// anyKey : une de ces touches vient d'être enfoncée.
func anyKey(ks ...ebiten.Key) bool {
	for _, k := range ks {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// FixedKeys : les lettres des lieux du bas de la carte (écrites sur la carte et l'hélicoptère).
// L'école et la prison : on y va ; le commissariat, la caserne : leur menu s'ouvre de partout.
var FixedKeys = map[string]string{"musee": "U", "ecole": "E·K", "commissariat": "C·O", "prison": "R·G", "caserne": "I·F", "hopital": "H", "biblio": "L", "mairie": "V·T", "vetements": "P"}

// updateBus : attente sur une case de l'arrêt, et raccourcis clavier.
func (g *game) updateBus(dt float64) {
	if g.panel != panelNone {
		return
	}
	if g.tutoLock() { // tutoriel, sur la carte : seule la ferme (touche 1 ou clic)
		if g.sim.Fav["1"] == "ferme" && (inpututil.IsKeyJustPressed(ebiten.Key1) || inpututil.IsKeyJustPressed(ebiten.KeyNumpad1)) {
			g.busGo("ferme")
		}
		return
	}
	keys := []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9, ebiten.Key0}
	pad := []ebiten.Key{ebiten.KeyNumpad1, ebiten.KeyNumpad2, ebiten.KeyNumpad3, ebiten.KeyNumpad4, ebiten.KeyNumpad5, ebiten.KeyNumpad6, ebiten.KeyNumpad7, ebiten.KeyNumpad8, ebiten.KeyNumpad9, ebiten.KeyNumpad0}
	for i := range keys {
		if inpututil.IsKeyJustPressed(keys[i]) || inpututil.IsKeyJustPressed(pad[i]) {
			k := itoa((i + 1) % 10)
			if g.scene == sceneMap && sim.BottomRow[g.mapHover] {
				g.toast(tr.F("{lieu} a ses propres touches : {k}.", "lieu", tr.T(busNames[g.mapHover]), "k", FixedKeys[g.mapHover]), "")
				return
			}
			if g.scene == sceneMap && g.mapHover != "" {
				// sur la carte, un chiffre sur un lieu : il devient un favori
				g.sim.SetFav(k, g.mapHover)
				g.snd.play(sClick)
				g.toast("Favori : "+busNames[g.mapHover]+" sur la touche "+k, "")
				return
			}
			id := g.sim.Fav[k]
			if id == "" {
				g.toast("Touche "+k+" : aucun lieu (sur la carte, mets la main sur un lieu et appuie sur "+k+")", "")
			} else if q := g.sim.Place(id); q != nil && q.Owned {
				g.busGo(id)
			} else {
				g.toast(busNames[id]+" : pas encore acheté", "")
			}
			return
		}
	}
	// les lettres (30/11) : les lieux du bas de la carte ont les leurs (FixedKeys) ; chiffres :
	// les lieux du haut (favoris). V, T : la mairie (points de l'école).
	if anyKey(ebiten.KeyV, ebiten.KeyT) {
		g.openPanel(panelMairie)
		return
	}
	// R, G : les améliorations de la prison, de partout (6/12 : avant, on y allait)
	if anyKey(ebiten.KeyR, ebiten.KeyG) {
		if pr := g.sim.Place("prison"); pr == nil || !pr.Owned || !g.sim.HasWarden() {
			g.toast("Il faut d'abord un directeur à la prison.", "")
			return
		}
		g.openPanel(panelPrison)
		return
	}
	// U : au musée ; E, K : aller à l'école ; H : à l'hôpital
	for _, d := range []struct {
		id   string
		keys []ebiten.Key
	}{{"musee", []ebiten.Key{ebiten.KeyU}}, {"ecole", []ebiten.Key{ebiten.KeyE, ebiten.KeyK}}, {"hopital", []ebiten.Key{ebiten.KeyH}}} { // (H : l'hôpital, 16/12)
		if anyKey(d.keys...) {
			if q := g.sim.Place(d.id); q != nil && q.Owned {
				g.busGo(d.id)
			} else {
				g.toast(tr.F("{lieu} : pas encore ouvert", "lieu", tr.T(busNames[d.id])), "")
			}
			return
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.openPanel(panelWardrobe)
		return
	}
	// O : les patrouilles, C : la vidéosurveillance (le menu du commissariat, de partout)
	if o, c := inpututil.IsKeyJustPressed(ebiten.KeyO), inpututil.IsKeyJustPressed(ebiten.KeyC); o || c {
		if pol := g.sim.Place("commissariat"); pol == nil || !pol.Owned || !g.sim.HasChief() {
			g.toast("Il faut d'abord un commissaire au commissariat.", "")
			return
		}
		g.polTab = 0
		if c {
			g.polTab = 1
		}
		g.openPanel(panelPolice)
		return
	}
	// J : l'historique (les 10 derniers événements), de partout
	if inpututil.IsKeyJustPressed(ebiten.KeyJ) {
		g.openPanel(panelHistory)
		return
	}
	// L : le guichet de la bibliothèque (comme Livres, Library), de partout, dès que le directeur est là
	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		if bib := g.sim.Place("biblio"); bib == nil || !bib.Owned || !g.sim.HasLibrarian() {
			g.toast("Il faut d'abord un directeur à la bibliothèque.", "")
			return
		}
		g.openPanel(panelBiblio)
		return
	}
	// I, F : la caserne (comme Incendie, Fire), de partout, dès que le commandant est là
	if anyKey(ebiten.KeyI, ebiten.KeyF) {
		if cas := g.sim.Place("caserne"); cas == nil || !cas.Owned || !g.sim.HasCommander() {
			g.toast("Il faut d'abord un commandant à la caserne.", "")
			return
		}
		g.casTab = 0
		g.openPanel(panelCaserne)
		return
	}
	p := g.sim.Cur
	if g.scene != scenePlace || p == nil {
		g.busT = 0
		return
	}
	pl := g.sim.Player
	// vestiaire : on s'arrête sur son paillasson (une fois par passage)
	if p.Vestiaire.Has(pl.Pos) {
		if !pl.Moving && !g.vestDone {
			g.vestDone = true
			g.openPanel(panelWardrobe)
		}
	} else {
		g.vestDone = false
	}
	// kiosque à journaux : l'historique (une fois par passage)
	if p.Kiosque.W > 0 && p.Kiosque.Has(pl.Pos) {
		if !pl.Moving && !g.kioskDone {
			g.kioskDone = true
			g.openPanel(panelHistory)
		}
	} else {
		g.kioskDone = false
	}
	for _, d := range g.busDests(p) {
		if d.zone.Has(pl.Pos) && !pl.Moving && !d.here {
			g.busT += dt
			if g.busT >= 1 {
				g.busGo(d.id)
			}
			return
		}
	}
	g.busT = 0
}

// drawBus : l'arrêt et ses cases.
func (g *game) drawBus(dst *ebiten.Image, p *sim.Place) {
	ds := g.busDests(p)
	if len(ds) == 0 {
		return
	}
	pl := g.sim.Player
	for _, d := range ds {
		r := d.zone
		c := busCols[d.id]
		if d.here { // le lieu où l'on est
			roundRect(dst, r.X, r.Y, r.W, r.H, 14, rgba(0x000000, 0.15))
			roundRect(dst, r.X+10, r.Y+12, r.W-20, 34, 8, rgba(0x8a8a8a, 0.8))
			sayFit(dst, busNames[d.id], r.C().X, r.Y+29, 16, true, 0, r.W-24, rgb(0xffffff))
			say(dst, "Tu es ici", r.C().X, r.Y+r.H-26, 14, true, 0, rgb(0xffffff))
			continue
		}
		roundRect(dst, r.X, r.Y, r.W, r.H, 14, rgba(0x000000, 0.3))
		dashedRect(dst, r.X+3, r.Y+3, r.W-6, r.H-6, 4, 10, g.t*25, rgb(c))
		name := "Carte"
		if d.id != "" {
			name = busNames[d.id]
		}
		roundRect(dst, r.X+10, r.Y+12, r.W-20, 34, 8, rgb(c))
		sayFit(dst, "→ "+name, r.C().X, r.Y+29, 16, true, 0, r.W-24, rgb(0xffffff))
		key := "Tab"
		if d.id != "" {
			key = g.sim.FavKey(d.id)
		}
		if d.id == "ecole" || d.id == "musee" { // (ses lettres)
			key = FixedKeys[d.id]
		}
		if d.id == "prison" || d.id == "biblio" { // (21/12 : R·G ouvre le menu de la prison, sans y aller : pas de touche ici ; L, le guichet de la bibliothèque)
			key = ""
		}
		if key != "" {
			say(dst, "touche "+key, r.C().X, r.Y+r.H-26, 14, false, 0, rgb(0xffffff))
		}
		if o := g.sim.Order; o != nil && d.id != "" && o.Place() == d.id {
			badge(dst, r.X+r.W-6, r.Y+6, g.t) // la commande est à livrer là-bas
		}
		if r.Has(pl.Pos) && g.busT > 0 {
			f := math.Min(1, g.busT)
			roundRect(dst, r.X, r.Y+r.H*(1-f), r.W, r.H*f, 14, rgba(c, 0.45))
		}
	}
}
