package main

import (
	"math"

	"ville/sim"
	"ville/tr"

	"github.com/hajimehoshi/ebiten/v2"
)

// LE PUPITRE D'UN ENCLOS (9/12, demande) : le joueur qui s'arrête devant ouvre une fenêtre à deux
// onglets : les dernières nouvelles (naissances, arrivées, morts) et ses animaux, espèce par
// espèce (sexe, âge en barre peu précise, faim, bonheur, petits).

// zooHUD : s'arrêter devant le pupitre d'un enclos ouvre sa fenêtre (une fois : il faut s'en
// éloigner pour la rouvrir).
func (g *game) zooHUD() {
	p := g.sim.Cur
	if p == nil || p.Zoo == nil {
		g.zooLecIn = 0
		return
	}
	pl := g.sim.Player
	near := -1
	for i, e := range p.Zoo.Encs {
		if p.ZooEncOpen(e) && pl.Pos.Dist(zooLecternAt(e.K)) < 120 {
			near = i
		}
	}
	if near < 0 {
		g.zooLecIn = 0
		return
	}
	if !pl.Moving && g.zooLecIn != near+1 && g.panel == panelNone {
		g.zooLecIn = near + 1
		g.zooEnc, g.zooTab, g.zooSp = near, 0, 0
		g.openPanel(panelZooInfo)
	}
}

// zooSexe : « mâle », « femelle ».
func zooSexe(m bool) string {
	if m {
		return "mâle"
	}
	return "femelle"
}

// zooNewsLine : le texte d'une nouvelle, et sa couleur.
func zooNewsLine(n sim.ZooNews) (string, uint32) {
	esp := tr.T(sim.ZooSpecs[sim.ZooSpecByID(n.Sp)].Name)
	sx := tr.T(zooSexe(n.M))
	switch n.K {
	case sim.ZooNewsBorn:
		return tr.F("Naissance : {espece} ({sexe}) !", "espece", esp, "sexe", sx), 0x2fa86b
	case sim.ZooNewsBought:
		return tr.F("Arrivée par achat : {espece} ({sexe}).", "espece", esp, "sexe", sx), 0x3b78c4
	case sim.ZooNewsGift:
		return tr.F("Arrivée avec l'enclos : {espece} ({sexe}).", "espece", esp, "sexe", sx), 0x3b78c4
	case sim.ZooNewsHunger:
		if n.Kids == 0 {
			return tr.F("Mort de faim : {espece} ({sexe}), sans petit.", "espece", esp, "sexe", sx), 0xd9534f
		}
		return tr.F("Mort de faim : {espece} ({sexe}), {n} petit(s).", "espece", esp, "sexe", sx, "n", itoa(n.Kids)), 0xd9534f
	}
	if n.Kids == 0 {
		return tr.F("Mort de vieillesse : {espece} ({sexe}), sans petit.", "espece", esp, "sexe", sx), 0x8a7a6a
	}
	return tr.F("Mort de vieillesse : {espece} ({sexe}), {n} petit(s).", "espece", esp, "sexe", sx, "n", itoa(n.Kids)), 0x8a7a6a
}

// zooAgeWord : l'âge, en mots (sans précision).
func zooAgeWord(a *sim.ZooAnimal) string {
	if !a.Adult() {
		return "Bébé"
	}
	switch age := a.ZooAge(); {
	case age < 0.35:
		return "Jeune adulte"
	case age < 0.7:
		return "Force de l'âge"
	case age < 0.9:
		return "Vieux jours"
	}
	return "Fin de vie"
}

// zooBar : une jauge en cases (n cases, f rempli de 0 à 1 ; arrondi à la case supérieure).
func zooBar(dst *ebiten.Image, x, y, w, h float64, n int, f float64, col uint32) {
	full := int(math.Ceil(f*float64(n) - 1e-9))
	cw := (w - float64(n-1)*4) / float64(n)
	for i := 0; i < n; i++ {
		c := rgb(0xddd2bd)
		if i < full {
			c = rgb(col)
		}
		roundRect(dst, x+float64(i)*(cw+4), y, cw, h, h*0.4, c)
	}
}

func (g *game) drawZooInfo(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Zoo == nil || g.zooEnc < 0 || g.zooEnc >= len(p.Zoo.Encs) {
		g.closePanel()
		return
	}
	e := p.Zoo.Encs[g.zooEnc]
	w, h := math.Min(1500, scr.VW-60), 990.0
	x, y := g.panelFrame(dst, e.K.Name, w, h)
	for i, lbl := range []string{"Nouvelles", "Animaux"} {
		i := i
		col := uint32(0x8a9ab8)
		if g.zooTab == i {
			col = 0x2fa86b
		}
		g.btn(dst, lbl, x+w/2-370+float64(i)*380, y+14, 360, 60, col, true, func() { g.zooTab = i })
	}
	y += 96
	if g.zooTab == 0 {
		if len(e.News) == 0 {
			sayFit(dst, "Pas encore de nouvelles : les naissances, les arrivées et les morts s'afficheront ici.", x+w/2, y+80, 20, false, 0, w-80, rgb(0x5a4a3a))
			return
		}
		for i, n := range e.News {
			ry := y + 10 + float64(i)*74
			txt, col := zooNewsLine(n)
			roundRect(dst, x+30, ry, w-60, 64, 14, rgb(0xf1e6d2))
			roundRect(dst, x+30, ry, 12, 64, 6, rgb(col))
			ago := agoText(n.Unix)
			tr.Seen(ago)
			say(dst, ago, x+60, ry+32, 18, true, -1, rgb(0x2b3a5a))
			tr.Seen(txt)
			sayFit(dst, txt, x+260, ry+32, 20, false, -1, w-320, rgb(shade32(col, 0.7)))
		}
		return
	}
	// les espèces de l'enclos (une seule : pas de boutons)
	sps := e.K.Species
	if g.zooSp >= len(sps) {
		g.zooSp = 0
	}
	if len(sps) > 1 {
		bw := math.Min(300, (w-60)/float64(len(sps)))
		x0 := x + w/2 - bw*float64(len(sps))/2
		for i, si := range sps {
			i := i
			col := uint32(0x8a9ab8)
			if g.zooSp == i {
				col = 0x3b78c4
			}
			lbl := tr.F("{nom} {n}/{max}", "nom", tr.T(sim.ZooSpecs[si].Name), "n", itoa(p.ZooCount(si)), "max", itoa(sim.ZooSpecMax))
			tr.Seen(lbl)
			g.btn(dst, lbl, x0+float64(i)*bw+6, y, bw-12, 54, col, true, func() { g.zooSp = i })
		}
		y += 70
	}
	si := sps[g.zooSp]
	var as []*sim.ZooAnimal
	for _, a := range e.Animals {
		if a.Sp == si {
			as = append(as, a)
		}
	}
	if len(as) == 0 {
		sayFit(dst, "Aucun animal de cette espèce pour l'instant.", x+w/2, y+80, 20, false, 0, w-80, rgb(0x5a4a3a))
		return
	}
	if len(sps) == 1 {
		lbl := tr.F("{nom} {n}/{max}", "nom", tr.T(sim.ZooSpecs[si].Name), "n", itoa(len(as)), "max", itoa(sim.ZooSpecMax))
		tr.Seen(lbl)
		say(dst, lbl, x+w/2, y+20, 24, true, 0, rgb(0x2b3a5a))
		y += 50
	}
	cw := (w - 90) / 2
	const chh = 128.0
	for i, a := range as {
		cx := x + 30 + float64(i%2)*(cw+30)
		cy := y + float64(i/2)*(chh+12)
		g.zooAnimalCard(dst, p, a, cx, cy, cw, chh)
	}
}

// zooAnimalCard : la fiche d'un animal.
func (g *game) zooAnimalCard(dst *ebiten.Image, p *sim.Place, a *sim.ZooAnimal, x, y, w, h float64) {
	roundRect(dst, x, y, w, h, 16, rgb(0xf1e6d2))
	// son portrait
	b := *a
	b.Pos, b.Face, b.Moving = V{X: x + 85, Y: y + h - 22}, V{X: 1}, false
	s := sim.ZooSpecs[a.Sp]
	k := 0.5 / math.Max(0.8, s.Size)
	if s.ID == "girafe" || s.ID == "mammouth" || s.ID == "elephant" {
		k *= 0.8
	}
	scaled(b.Pos.X, b.Pos.Y, k, func() { drawZooAnimal(dst, &b, g.t) })
	tx := x + 175
	// sexe, origine ; à droite, la faim
	var who string
	switch {
	case a.Male && a.Native:
		who = "Mâle, né au zoo"
	case a.Native:
		who = "Femelle, née au zoo"
	case a.Male:
		who = "Mâle, venu d'ailleurs"
	default:
		who = "Femelle, venue d'ailleurs"
	}
	sc := uint32(0x3b78c4)
	if !a.Male {
		sc = 0xc4487a
	}
	say(dst, who, tx, y+26, 19, true, -1, rgb(sc))
	hunger, hc := "Pas faim", uint32(0x2fa86b)
	switch {
	case a.ZooEating():
		hunger, hc = "Mange", 0xd4a017
	case a.ZooHungry():
		hunger, hc = "A faim", 0xd9534f
	}
	say(dst, hunger, x+w-20, y+26, 19, true, 1, rgb(hc))
	// l'âge (une barre peu précise)
	say(dst, "Âge", tx, y+62, 17, false, -1, rgb(0x5a4a3a))
	zooBar(dst, tx+100, y+53, 150, 18, 5, math.Max(0.01, a.ZooAge()), 0x9a7a5a) // (au moins une case)
	say(dst, zooAgeWord(a), tx+265, y+62, 17, true, -1, rgb(0x5a4a3a))
	// le bonheur (bébé : il grandit)
	if a.Adult() {
		say(dst, "Bonheur", tx, y+98, 17, false, -1, rgb(0x5a4a3a))
		need := sim.ZooJoyN
		if e := p.ZooEncOf(a); e != nil {
			need = p.ZooJoyNeed(e) // (le vétérinaire : la jauge se remplit en moins de repas)
		}
		f := math.Min(1, float64(a.Joy)/float64(need))
		zooBar(dst, tx+100, y+89, 150, 18, 10, f, 0xe0567a)
		if a.Joy >= need {
			note := "Envie d'un petit"
			if p.ZooCount(a.Sp) >= sim.ZooSpecMax {
				note = "Plus de place pour un petit"
			}
			sayFit(dst, note, tx+265, y+98, 16, true, -1, w-(tx-x)-280, rgb(0xc4487a))
		}
	} else {
		say(dst, "Croissance", tx, y+98, 17, false, -1, rgb(0x5a4a3a))
		zooBar(dst, tx+100, y+89, 150, 18, 10, float64(a.Grow)/float64(sim.ZooGrowN), 0x2fa86b)
	}
	if a.Adult() {
		kids := tr.F("Petits : {n}", "n", itoa(a.Kids))
		tr.Seen(kids)
		say(dst, kids, x+w-20, y+62, 17, true, 1, rgb(0x2b3a5a))
	}
}
