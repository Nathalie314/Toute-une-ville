package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// Le menu des patrouilles (le parking du commissariat) et le petit tutoriel du commissariat.

// mapNames : le nom des lieux comme sur la carte.
var mapNames = map[string]string{"musee": "Le musée", "biblio": "La bibliothèque", "hotel": "L'hôtel", "grand": "Le Grand Restaurant", "mer": "Restaurant de la mer", "sylvi": "Le sylviculteur", "papeterie": "La papeterie", "bricolage": "Le magasin de bricolage", "meubles": "Le magasin de meubles", "ferme": "Ma ferme", "super": "Supermarché", "cremerie": "Crèmerie", "exotique": "Ferme exotique",
	"boulangerie": "Boulangerie", "glacier": "Glacier", "port": "Port", "elevage": "Ferme d'élevage", "boucherie": "Boucherie",
	"domaine": "Le domaine", "creperie": "Crêperie", "patisserie": "Pâtisserie", "pates": "Fabrique de pâtes", "herbo": "L'herboristerie", "sauciere": "La Saucière", "parc": "Parc d'attractions", "pharma": "La pharmacie", "huilerie": "L'huilerie", "pizzeria": "La pizzeria", "salon": "Le salon de coiffure", "zoo": "Le zoo", "aqua": "Le centre aquatique", "italien": "Le restaurant italien", "aeroport": "L'aéroport", "animalerie": "L'animalerie", "veto": "La clinique vétérinaire", "cirque": "Le cirque", "palais": "Le Palais des Douceurs", "mine": "La mine", "bijouterie": "La bijouterie", "japon": "Le restaurant japonais", "fleuriste": "Le fleuriste", "teinturerie": "La teinturerie", "parfumerie": "La parfumerie", "filature": "La filature", "mode": "La Maison de la Mode"}

// policeHUD : au commissariat, le tutoriel la première fois ; la case et le parking ouvrent le menu.
func (g *game) policeHUD(dst *ebiten.Image) {
	p := g.sim.Cur
	if p == nil || p.Pol == nil {
		return
	}
	if !g.sim.PolTutoSeen() && g.panel == panelNone {
		g.sim.SetPolTutoSeen()
		g.polTuto = 0
		g.openPanel(panelPoliceTuto)
		return
	}
	if !g.sim.HasChief() {
		return
	}
	pl := g.sim.Player
	in := sim.PolPatrolZone().Has(pl.Pos)
	vin := sim.PolVideoZone().Has(pl.Pos)
	if (in || vin) && !pl.Moving && !g.polZoneIn && g.panel == panelNone {
		g.polZoneIn = true
		g.polTab = 0
		if vin {
			g.polTab = 1
		}
		g.openPanel(panelPolice)
	}
	if !in && !vin {
		g.polZoneIn = false
	}
	// un clic sur le parking ouvre aussi le menu
	b1, bn := sim.PolBay(1), sim.PolBay(sim.PolCars())
	x0, y0 := g.worldCam.P(b1.X-sim.PolParkM, sim.PolParkY)
	x1, y1 := g.worldCam.P(bn.X+bn.W+sim.PolParkM, sim.PolParkY+sim.PolParkH)
	s := cam.s
	if g.panel == panelNone {
		g.addButton(float64(x0)/s, float64(y0)/s, float64(x1-x0)/s, float64(y1-y0)/s, func() { g.polTab = 0; g.openPanel(panelPolice) })
		g.btns[len(g.btns)-1].danger = true // (pas en restant dessus : seulement d'un clic)
	}
}

// drawPolicePanel : à gauche les voitures, à droite les lieux de la rangée du haut.
func (g *game) drawPolicePanel(dst *ebiten.Image) {
	gs := g.sim
	n := sim.PolCars()
	w, h := math.Min(1500, scr.VW-60), 960.0
	x, y := g.panelFrame(dst, "Commissariat", w, h)
	// deux onglets : les voitures (lieutenants), la vidéosurveillance (capitaines)
	for i, lbl := range []string{"Patrouilles", "Vidéosurveillance"} {
		i := i
		col := uint32(0x8a9ab8)
		if g.polTab == i {
			col = 0x2b6cd6
		}
		g.btn(dst, lbl, x+w/2-370+float64(i)*380, y+14, 360, 60, col, true, func() { g.polTab = i })
	}
	y += 70
	h -= 70
	if g.polTab == 1 {
		g.drawVideoTab(dst, x, y, w, h)
		return
	}
	say(dst, "Choisis une voiture à gauche, puis le lieu où elle patrouille : les voleurs n'y viendront plus.", x+w/2, y+34, 20, false, 0, rgb(0x5a4a3a))
	if g.polSel < 1 || g.polSel > n {
		g.polSel, g.polSlot = 1, 0
	}
	bottom := y + h - 90 // (le bas de la fenêtre : h compte encore l'en-tête)
	// à gauche : une carte par voiture, assez grande pour être lisible ; un ascenseur quand elles ne tiennent plus
	// (13/12, demande : « améliorer la lisibilité des patrouilles », en prévoyant les voitures à venir)
	const ch, gap, sw = 172.0, 12.0, 80.0
	lw := 560.0
	lx, ly := x+30, y+80
	lbot := bottom - 56 // (dessous : l'avertissement du lieutenant)
	vis := max(1, int((lbot-ly+gap)/(ch+gap)))
	maxS := max(0, n-vis)
	scrollCol(g, dst, lx, ly, lw+sw+10, lbot, x+30+lw+10, sw, &g.polScroll, maxS, vis, n)
	for k := 1 + g.polScroll; k <= n && k <= g.polScroll+vis; k++ {
		k := k
		cy := ly + float64(k-1-g.polScroll)*(ch+gap)
		sel := g.polSel == k
		bg := uint32(0xf1e6d2)
		if sel {
			bg = 0xd9e6f7
			roundRect(dst, lx-4, cy-4, lw+8, ch+8, 22, rgb(0x2b6cd6))
		}
		roundRect(dst, lx, cy, lw, ch, 18, rgb(bg))
		scaled(lx+60, cy+60, 0.42, func() { drawPoliceCarTop(dst, lx+60, cy+60, false, g.t) })
		say(dst, tr.F("Voiture n° {n}", "n", itoa(k)), lx+120, cy+28, 26, true, -1, rgb(0x2b3a5a))
		status, scol := "", uint32(0x5a4a3a)
		switch {
		case !gs.PolCarOwned(k):
			status, scol = "Pas encore achetée (au parking)", 0x8a7a6a
		case !gs.PolLieutenant(k):
			status, scol = tr.F("Il lui faut son lieutenant (case sous la voiture n° {n})", "n", itoa(k)), 0xb03a3a
		case gs.PolOnPatrol(k):
			status, scol = "En patrouille", 0x2a8a4a
		default:
			status = "Au parking : choisis un lieu"
		}
		tr.Seen(status)
		sayFit(dst, status, lx+120, cy+60, 19, false, -1, lw-140, rgb(scol))
		if !gs.PolCarOwned(k) {
			continue
		}
		// ses cases : un lieu (deux avec les mécaniciens)
		for s := 0; s < 2; s++ {
			s := s
			bx, by, bw := lx+120+float64(s)*215, cy+86, 205.0
			if s >= gs.PolSlots(k) {
				if s == 1 { // les mécaniciens : un deuxième lieu
					c := sim.DoubleCost(k)
					ok := gs.Points("ouvrier") >= c
					g.btn(dst, ptsPrice("ouvrier", c), bx, by, bw, 52, 0x2fa86b, ok, func() {
						if gs.BuyDouble(k) {
							g.snd.play(sBuy)
							g.polSel, g.polSlot = k, 1
						}
					})
					sayFit(dst, "Mécaniciens : un 2e lieu", bx+bw/2, by+68, 15, false, 0, bw, rgb(0x5a4a3a))
				}
				continue
			}
			lbl := "Aucun lieu"
			if id := gs.PolPatrol(k, s); id != "" {
				lbl = mapNames[id]
			}
			col := uint32(0x8a9ab8)
			if sel && g.polSlot == s {
				col = 0x2b6cd6
			}
			g.btn(dst, lbl, bx, by, bw, 52, col, true, func() { g.polSel, g.polSlot = k, s })
			sayFit(dst, tr.F("Lieu {n}", "n", itoa(s+1)), bx+bw/2, by+68, 15, false, 0, bw, rgb(0x5a4a3a))
		}
	}
	// à droite : les lieux de la rangée du haut (débloqués), sur 4 colonnes
	rx := lx + lw + sw + 50
	rw := x + w - 30 - rx
	say(dst, tr.F("Voiture n° {n} : où patrouille-t-elle ?", "n", itoa(g.polSel)), rx+rw/2, ly+20, 24, true, 0, rgb(0x2b3a5a))
	can := gs.PolCarOwned(g.polSel) && g.polSlot < gs.PolSlots(g.polSel)
	if can && gs.PolPatrol(g.polSel, g.polSlot) != "" {
		g.btn(dst, "Rentrer au parking", rx+rw/2-170, bottom-130, 340, 60, 0x8a7a6a, true, func() { gs.SetPatrol(g.polSel, g.polSlot, "") })
	}
	var ids []string
	for _, id := range sim.TopRow() {
		if q := gs.Place(id); q != nil && q.Owned && !sim.NoThieves(id) { // (le centre aquatique, la mine : jamais de voleurs)
			ids = append(ids, id)
		}
	}
	const cols, rh = 2, 92.0 // (30/12, demande : deux colonnes)
	bw := (rw - float64(cols-1)*12) / float64(cols)
	gtop, gbot := ly+56, bottom-150
	nrows := (len(ids) + cols - 1) / cols
	rvis := max(1, int((gbot-gtop)/rh))
	if nrows > rvis { // (encore plus de lieux : l'ascenseur, à droite de la grille)
		bw = (rw - sw - 10 - float64(cols-1)*12) / float64(cols)
		scrollCol(g, dst, rx, gtop, rw, gtop+float64(rvis)*rh-12, x+w-30-sw, sw, &g.polScrollR, nrows-rvis, rvis, nrows)
	} else {
		g.polScrollR = 0
	}
	for i, id := range ids {
		id := id
		r := i/cols - g.polScrollR
		if r < 0 || r >= rvis {
			continue
		}
		bx := rx + float64(i%cols)*(bw+12)
		by := gtop + float64(r)*rh
		col := uint32(0x5b7fd6)
		k := gs.PatrolOf(id)
		mine := gs.PolPatrol(g.polSel, g.polSlot) == id
		switch {
		case mine:
			col = 0x2fa86b
		case k > 0 || g.patrolledBy(id) > 0:
			col = 0x9a8ab8
		}
		g.placeBtn(dst, id, bx, by, bw, 60, col, can, func() {
			if mine {
				gs.SetPatrol(g.polSel, g.polSlot, "") // (re-cliquer : la voiture rentre)
			} else {
				gs.SetPatrol(g.polSel, g.polSlot, id)
			}
		})
		// (30/12, demande : plus de « voiture n° x » sous le bouton, les logos le disent)
	}
	if !gs.PolDriven(g.polSel) && gs.PolCarOwned(g.polSel) {
		say(dst, "Sans son lieutenant, la voiture ne patrouille pas (le lieu choisi reste sans protection).", x+w/2, bottom-28, 18, false, 0, rgb(0xb03a3a))
	}
}

// scrollCol : la molette (sur la zone x0…x0+w, top…bot), les boutons « Haut » / « Bas » et une glissière dans la colonne
// cx (largeur cw), comme le tableau des gains. p : la position (bornée ici).
func scrollCol(g *game, dst *ebiten.Image, x0, top, w, bot, cx, cw float64, p *int, maxS, vis, n int) {
	if maxS <= 0 {
		*p = 0
		return
	}
	pos := *p
	if g.hover(x0, top, w, bot-top) {
		if wy := g.wheelAcc; wy > 0 {
			pos--
		} else if wy < 0 {
			pos++
		}
		g.wheelAcc = 0
	}
	pos = max(0, min(maxS, pos))
	*p = pos
	g.btn(dst, "Haut", cx, top, cw, 50, 0x8a6a3a, pos > 0, func() { *p = max(0, *p-1) })
	g.btn(dst, "Bas", cx, bot-50, cw, 50, 0x8a6a3a, pos < maxS, func() { *p = min(maxS, *p+1) })
	gy, gh := top+60, bot-50-10-(top+60)
	if gh > 20 {
		roundRect(dst, cx+cw/2-10, gy, 20, gh, 10, rgb(0xd8c8aa))
		kh := math.Max(30, gh*float64(vis)/float64(n))
		roundRect(dst, cx+cw/2-10, gy+(gh-kh)*float64(pos)/float64(maxS), 20, kh, 10, rgb(0x8a6a3a))
	}
}

// patrolledBy : la voiture à qui ce lieu est confié (même sans lieutenant ; 0 : aucune).
func (g *game) patrolledBy(id string) int { return g.sim.PatrolAssigned(id) }

// polTutoPages : le petit tutoriel du commissariat (facultatif, proposé à la première visite).
var polTutoPages = []string{
	"Le commissariat protège la ville des voleurs. Il est offert, mais il ne fonctionne qu'avec un commissaire : il ne s'achète pas avec de l'argent, il coûte 10 points d'université (l'école). Sa case est dans son bureau.",
	"Avec le commissaire, la première voiture de police est offerte. Les suivantes s'achètent au parking. Une voiture ne roule qu'avec son lieutenant : il se forme avec des points du collège, sur la case sous sa voiture (10 points pour la première voiture, puis 50, puis 250…).",
	"Sur le parking, la case « Patrouilles » (ou un clic sur le parking) ouvre le menu des voitures : choisis le lieu où chacune patrouille. Ce lieu ne peut plus être attaqué. Avec des mécaniciens (points du primaire), une voiture protège un deuxième lieu.",
	"Dans les bureaux, à gauche, les capitaines (points du lycée) surveillent chacun un lieu par vidéosurveillance (case du hall). S'ils repèrent les voleurs, ceux-ci sont arrêtés en partant et passent 30 minutes en garde à vue, à droite, s'il y a une cellule libre.",
}

func (g *game) drawPoliceTuto(dst *ebiten.Image) {
	w, h := math.Min(1100, scr.VW-60), 520.0
	x, y := g.panelFrame(dst, "Le commissariat", w, h)
	if g.polTuto == 0 {
		say(dst, "Bienvenue au commissariat ! Veux-tu une petite explication ?", x+w/2, y+120, 26, true, 0, rgb(0x2b3a5a))
		g.btn(dst, "Oui, explique-moi", x+w/2-330, y+260, 300, 76, 0x2fa86b, true, func() { g.polTuto = 1 })
		g.btn(dst, "Non merci", x+w/2+30, y+260, 300, 76, 0x8a7a6a, true, func() { g.closePanel() })
		return
	}
	i := g.polTuto - 1
	for j, l := range wrap(polTutoPages[i], 26, w-120, false) {
		say(dst, l, x+60, y+50+float64(j)*40, 26, false, -1, rgb(0x3b2a10))
	}
	say(dst, tr.F("{n} / {m}", "n", itoa(i+1), "m", itoa(len(polTutoPages))), x+w/2, y+h-150, 20, false, 0, rgb(0x8a7a6a))
	if i+1 < len(polTutoPages) {
		g.btn(dst, "Suivant", x+w/2-150, y+h-130, 300, 70, 0x2fa86b, true, func() { g.polTuto++ })
	} else {
		g.btn(dst, "C'est compris !", x+w/2-150, y+h-130, 300, 70, 0x2fa86b, true, func() { g.closePanel() })
	}
}

// drawVideoTab : à gauche les bureaux des capitaines, à droite les lieux ; en bas, la garde à vue.
func (g *game) drawVideoTab(dst *ebiten.Image, x, y, w, h float64) {
	gs := g.sim
	n := sim.PolOffices()
	say(dst, "Choisis un capitaine à gauche, puis le lieu qu'il surveille : il peut faire arrêter les voleurs.", x+w/2, y+34, 20, false, 0, rgb(0x5a4a3a))
	if g.vidSel < 1 || g.vidSel > n {
		g.vidSel = 1
	}
	lw := 640.0
	lx, ly := x+30, y+70
	// à gauche : un menu déroulant (le bureau choisi), puis la fiche de ce bureau, en grand
	officeLabel := func(k int) (string, string) {
		state := ""
		switch {
		case !gs.PolOfficeOwned(k):
			state = tr.T("Pas encore construit (bureaux des capitaines)")
		case !gs.PolCaptain(k):
			state = tr.T("Il lui faut son capitaine (case dans son bureau)")
		case gs.PolCamera(k) != "":
			state = mapNames[gs.PolCamera(k)]
		default:
			state = tr.T("Aucun lieu")
		}
		return tr.F("Bureau n° {n}", "n", itoa(k)), state
	}
	head, state := officeLabel(g.vidSel)
	hy := ly + 10
	roundRect(dst, lx, hy+5, lw, 80, 18, rgb(0x9fb2d6))
	roundRect(dst, lx, hy, lw, 80, 18, rgb(0xd9e6f7))
	if g.hover(lx, hy, lw, 80) && !g.vidOpen {
		roundRect(dst, lx, hy, lw, 80, 18, rgba(0xffffff, 0.3))
	}
	say(dst, head, lx+24, hy+26, 24, true, -1, rgb(0x2b3a5a))
	sayFit(dst, state, lx+24, hy+58, 19, false, -1, lw-110, rgb(0x5a4a3a))
	ax, ay := lx+lw-48, hy+40 // la flèche du menu
	if g.vidOpen {
		polygon(dst, []V{{ax - 16, ay + 9}, {ax + 16, ay + 9}, {ax, ay - 10}}, rgb(0x2b6cd6))
	} else {
		polygon(dst, []V{{ax - 16, ay - 9}, {ax + 16, ay - 9}, {ax, ay + 10}}, rgb(0x2b6cd6))
	}
	g.addButton(lx, hy, lw, 80, func() { g.vidOpen = !g.vidOpen })
	// la fiche du bureau choisi
	k := g.vidSel
	fy := hy + 110
	roundRect(dst, lx, fy, lw, 330, 18, rgb(0xf1e6d2))
	if gs.PolWatching(k) {
		p := int(math.Round(100 * gs.CatchChance(k)))
		say(dst, tr.F("Chance d'arrêter les voleurs : {p} %", "p", itoa(p)), lx+lw/2, fy+40, 22, true, 0, rgb(0x2b3a5a))
		if p < 100 { // des techniciens : 10 points du primaire pour +1 %, dans CE bureau
			for i, pts := range []int{10, 100} {
				pts := pts
				ok := gs.Points("ouvrier") >= pts
				g.btn(dst, tr.F("+{p} % : {prix}", "p", itoa(pts/10), "prix", ptsPrice("ouvrier", pts)), lx+60, fy+90+float64(i)*90, lw-120, 70, 0x2fa86b, ok, func() {
					if gs.BuyVideo(k, pts) {
						g.snd.play(sBuy)
					}
				})
			}
		} else {
			say(dst, "C'est le maximum.", lx+lw/2, fy+130, 20, false, 0, rgb(0x5a4a3a))
		}
		sayWrap(dst, "Choisis à droite le lieu qu'il surveille.", lx+lw/2, fy+290, lw-60, 18, rgb(0x5a4a3a))
	} else {
		sayWrap(dst, state, lx+lw/2, fy+150, lw-80, 20, rgb(0x5a4a3a))
	}
	defer func() { // la liste du menu, par-dessus tout le reste (dessinée en dernier)
		if !g.vidOpen {
			return
		}
		g.addButton(0, 0, scr.VW, scr.VH, func() { g.vidOpen = false }) // (un clic ailleurs le referme)
		rowH := math.Min(70, (y+h-140-(hy+90))/float64(n))
		ty := hy + 90
		roundRect(dst, lx-6, ty-6, lw+12, rowH*float64(n)+12, 18, rgb(0x8a9ab8))
		for k := 1; k <= n; k++ {
			k := k
			ry := ty + float64(k-1)*rowH
			bg := uint32(0xfaf3e6)
			if k == g.vidSel {
				bg = 0xd9e6f7
			}
			if g.hover(lx, ry, lw, rowH) {
				bg = 0xffffff
			}
			roundRect(dst, lx, ry+1, lw, rowH-2, 10, rgb(bg))
			hd, st := officeLabel(k)
			say(dst, hd, lx+20, ry+rowH/2, math.Min(21, rowH*0.4), true, -1, rgb(0x2b3a5a))
			stW := lw - 220
			if gs.PolOfficeOwned(k) && gs.PolCaptain(k) { // (29/12, demande : la chance d'arrêter les voleurs, au bout de la ligne)
				stW -= 90
				p := int(math.Round(100 * gs.CatchChance(k)))
				say(dst, tr.F("{p} %", "p", itoa(p)), lx+lw-20, ry+rowH/2, math.Min(19, rowH*0.38), true, 1, rgb(0x2b6cd6))
			}
			sayFit(dst, st, lx+200, ry+rowH/2, math.Min(18, rowH*0.36), false, -1, stW, rgb(0x5a4a3a))
			g.addButton(lx, ry, lw, rowH, func() { g.vidSel, g.vidOpen = k, false })
		}
	}()
	// à droite : les lieux
	rx := lx + lw + 40
	rw := x + w - 30 - rx
	say(dst, tr.F("Bureau n° {n} : quel lieu surveille-t-il ?", "n", itoa(g.vidSel)), rx+rw/2, ly+10, 22, true, 0, rgb(0x2b3a5a))
	var ids []string
	for _, id := range sim.TopRow() {
		if q := gs.Place(id); q != nil && q.Owned && !sim.NoThieves(id) { // (le centre aquatique, la mine : jamais de voleurs)
			ids = append(ids, id)
		}
	}
	// (29/12 : avec tous les lieux, deux colonnes serrées sur la hauteur rendaient les boutons plus fins qu'un trait,
	// impossibles à cliquer : comme pour les patrouilles, trois colonnes de taille fixe et un ascenseur)
	const cols, rowSp, bh, sw = 2, 92.0, 60.0, 80.0 // (30/12, demande : deux colonnes)
	bw := (rw - float64(cols-1)*14) / float64(cols)
	can := gs.PolWatching(g.vidSel)
	gtop, gbot := ly+50, y+h-170
	nrows := (len(ids) + cols - 1) / cols
	rvis := max(1, int((gbot-gtop)/rowSp))
	if nrows > rvis {
		bw = (rw - sw - 10 - float64(cols-1)*14) / float64(cols)
		scrollCol(g, dst, rx, gtop, rw, gtop+float64(rvis)*rowSp-12, x+w-30-sw, sw, &g.vidScrollR, nrows-rvis, rvis, nrows)
	} else {
		g.vidScrollR = 0
	}
	for i, id := range ids {
		id := id
		r := i/cols - g.vidScrollR
		if r < 0 || r >= rvis {
			continue
		}
		bx := rx + float64(i%cols)*(bw+14)
		by := gtop + float64(r)*rowSp
		col := uint32(0x5b7fd6)
		mine := gs.PolCamera(g.vidSel) == id
		other := 0
		for c := 1; c <= sim.PolOffices(); c++ {
			if c != g.vidSel && gs.PolCamera(c) == id {
				other = c
			}
		}
		switch {
		case mine:
			col = 0x2fa86b
		case other > 0 || g.patrolledBy(id) > 0:
			col = 0x9a8ab8
		}
		car := g.patrolledBy(id) > 0          // (déjà protégé par une voiture : pas de capitaine)
		attack := gs.UnderAttack(id) && !mine // (attaque en cours : on ne peut pas y mettre un capitaine)
		if attack {
			col = 0xc0504d
		}
		g.placeBtn(dst, id, bx, by, bw, bh, col, can && !car && !attack, func() {
			if mine {
				gs.SetCamera(g.vidSel, "")
			} else {
				gs.SetCamera(g.vidSel, id)
			}
		})
		if attack { // (30/12, demande : plus de « bureau n° x » ni « voiture n° x » sous le bouton, les logos le disent)
			sayFit(dst, tr.T("attaque en cours"), bx+bw/2, by+bh+17, 15, true, 0, bw, rgb(0xc0504d))
		} else if gs.EpidAt(id) { // (31/12, demande : elle y lisait « attaque en cours »)
			sayFit(dst, tr.T("épidémie en cours"), bx+bw/2, by+bh+17, 15, true, 0, bw, rgb(0x2e8b57))
		}
	}
	// la garde à vue
	places := gs.PolCellsOwned() * sim.PolCellCap
	txt := tr.F("Garde à vue : {n} voleur(s) sur {m} place(s). Voleurs en liberté : {v}.", "n", itoa(gs.InCustody()), "m", itoa(places), "v", itoa(gs.Thieves()))
	if gs.InCustody() > 0 {
		txt += " " + tr.F("Prochaine libération dans {t}.", "t", clock(gs.NextRelease()))
	}
	if places == 0 {
		txt = tr.F("Aucune cellule de garde à vue : les voleurs repérés restent libres. Voleurs en liberté : {v}.", "v", itoa(gs.Thieves()))
	}
	tr.Seen(txt)
	sayFit(dst, txt, x+w/2, y+h-130, 20, true, 0, w-60, rgb(0x2b3a5a))
}

// placeBtn : le bouton d'un lieu (patrouilles, vidéosurveillance), avec dedans, après son nom, ses logos (30/12,
// demande : « il n'est pas très simple de s'assurer de quelles zones sont surveillées ou pas et par qui » ; puis « le
// logo dans le bouton bleu après le nom du lieu, pas à côté ») : une petite voiture de police si une patrouille protège
// ce lieu, une caméra si un capitaine le surveille.
func (g *game) placeBtn(dst *ebiten.Image, id string, x, y, w, h float64, col uint32, enabled bool, fn func()) {
	var icons []func(cx, cy float64)
	if g.patrolledBy(id) > 0 {
		icons = append(icons, func(cx, cy float64) { policeCarIcon(dst, cx, cy) })
	}
	for c := 1; c <= sim.PolOffices(); c++ {
		if g.sim.PolCamera(c) == id && g.sim.PolWatching(c) {
			icons = append(icons, func(cx, cy float64) { cameraIcon(dst, cx, cy) })
			break
		}
	}
	g.btn(dst, "", x, y, w, h, col, enabled, fn)
	yy := y
	if enabled && g.hover(x, y, w, h) {
		yy -= 2
	}
	const iw = 52.0 // un logo et sa pastille
	iconsW := float64(len(icons)) * iw
	tw := w - 24 - iconsW
	fs := math.Min(30, h*0.45)
	lw := math.Min(tw, textWidth(mapNames[id], fs, true))
	tx := x + (w-lw-iconsW)/2 // (le nom et ses logos, centrés ensemble)
	sayFit(dst, mapNames[id], tx, yy+h/2, fs, true, -1, tw, rgb(0xffffff))
	for k, f := range icons {
		cx := tx + lw + 8 + float64(k)*iw + iw/2
		roundRect(dst, cx-iw/2+3, yy+h/2-17, iw-6, 34, 10, rgba(0xffffff, 0.85))
		f(cx, yy+h/2+1)
	}
}

// policeCarIcon : une petite voiture de police vue de côté, centrée sur (cx, cy) (environ 40 × 24).
func policeCarIcon(dst *ebiten.Image, cx, cy float64) {
	roundRect(dst, cx-20, cy-3, 40, 12, 4, rgb(0x2b4a8a))  // la caisse
	roundRect(dst, cx-11, cy-11, 22, 10, 4, rgb(0x2b4a8a)) // l'habitacle
	rect(dst, cx-8, cy-9, 7, 6, rgb(0xcfe3f7))             // les vitres
	rect(dst, cx+1, cy-9, 7, 6, rgb(0xcfe3f7))             //
	rect(dst, cx-20, cy+1, 40, 3, rgb(0xffffff))           // la bande blanche
	rect(dst, cx-6, cy-14, 5, 3, rgb(0xe04040))            // le gyrophare
	rect(dst, cx+1, cy-14, 5, 3, rgb(0x3a7ae0))            //
	circle(dst, cx-11, cy+9, 4.5, rgb(0x222222))           // les roues
	circle(dst, cx+11, cy+9, 4.5, rgb(0x222222))           //
}

// cameraIcon : une caméra de surveillance sur son bras, centrée sur (cx, cy) (environ 40 × 24).
func cameraIcon(dst *ebiten.Image, cx, cy float64) {
	rect(dst, cx+12, cy-10, 4, 20, rgb(0x6a6a6a))          // le mur
	line(dst, cx+12, cy+2, cx+4, cy-2, 3, rgb(0x6a6a6a))   // le bras
	roundRect(dst, cx-18, cy-11, 26, 13, 3, rgb(0xe8e8e8)) // le boîtier
	rect(dst, cx-16, cy-13, 22, 3, rgb(0x9a9a9a))          // la visière
	circle(dst, cx-18, cy-4.5, 5, rgb(0x2b2b2b))           // l'objectif
	circle(dst, cx-18, cy-4.5, 2, rgb(0x5a8ad6))           //
	circle(dst, cx+4, cy-8, 1.6, rgb(0xe04040))            // le voyant
}
