package main

import (
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// LES FÈVES (26/12, sa demande) : l'album sous la mairie et le personnage (la carte), sa roue, la fève cachée dans
// un lieu ou une page, les indices ; les décorations au musée (musee_draw.go). La simulation : sim/feves.go.

// ---------------------------------------------------------------- la date

var feveClock struct {
	sync.Mutex
	offset time.Duration // l'heure du site du jeu moins celle de l'ordinateur
	fixed  string        // FEVES_DATE=2027-01-05 : (essais) une date fixe
}

// startFeveClock : demande l'heure au site du jeu (la version iPad) ; sans Internet, l'horloge de l'ordinateur.
// (sa demande : « Le jeu ne peut pas aller chercher la date sur Internet ? » : on ne triche pas en changeant l'heure)
func startFeveClock() {
	if d := os.Getenv("FEVES_DATE"); d != "" {
		feveClock.fixed = d
		return
	}
	go func() {
		c := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequest("HEAD", "https://nathalie314.github.io/Toute-une-ville/", nil)
		if err != nil {
			return
		}
		t0 := time.Now()
		resp, err := c.Do(req)
		if err != nil {
			return
		}
		resp.Body.Close()
		t, err := http.ParseTime(resp.Header.Get("Date"))
		if err != nil {
			return
		}
		feveClock.Lock()
		feveClock.offset = t.Sub(t0.Add(time.Since(t0) / 2))
		feveClock.Unlock()
	}()
}

// feveToday : la date du jour, à l'heure de chez soi.
func feveToday() string {
	if feveClock.fixed != "" {
		return feveClock.fixed
	}
	feveClock.Lock()
	o := feveClock.offset
	feveClock.Unlock()
	return feveLocal(time.Now().Add(o)).Format("2006-01-02")
}

// ---------------------------------------------------------------- la fève cachée

// feveSpot : la cachette affichée en ce moment (« lieu:ferme », « aide », « carte »…).
func (g *game) feveSpot() string {
	switch g.panel {
	case panelNone:
		if g.scene == scenePlace && g.sim.Cur != nil {
			return "lieu:" + g.sim.Cur.ID
		}
		return "carte"
	case panelHelp:
		return "aide"
	case panelPlaceHelp:
		if g.sim.Cur != nil {
			return "aide:" + g.sim.Cur.ID
		}
	case panelGains:
		return "gains"
	case panelBadges:
		return "badges"
	case panelMairie, panelPoints:
		return "mairie"
	case panelWardrobe:
		return "perso"
	case panelHistory:
		return "journal"
	}
	return ""
}

// feveSpotName : le nom de la cachette (premier indice).
func feveSpotName(ou string) string {
	switch {
	case strings.HasPrefix(ou, "lieu:"):
		return sim.PlaceName(ou[5:])
	case strings.HasPrefix(ou, "aide:"):
		return tr.F("l'aide de {lieu} (le « ? » dans le lieu)", "lieu", tr.T(sim.PlaceName(ou[5:])))
	}
	return map[string]string{"carte": "la carte de la ville", "aide": "la page « Comment jouer » (le « ? » de la carte)", // (sa remarque : « la page d'aide » était ambigu, chaque lieu a la sienne)
		"gains":  "le tableau des gains",
		"badges": "la page des badges", "mairie": "la mairie", "perso": "la page du personnage", "journal": "le journal"}[ou]
}

var feveWhereNames = []string{"en haut à gauche", "en haut", "en haut à droite", "à gauche", "au milieu", "à droite",
	"en bas à gauche", "en bas", "en bas à droite"}

// drawHiddenFeve : la fève du jour, si elle se cache ici (un clic : trouvée).
func (g *game) drawHiddenFeve(dst *ebiten.Image) {
	gs := g.sim
	s := gs.FeveState()
	if gs.FeveNow() == nil || s.Tiree == "" || s.Fini || g.feveSpinning() || g.feveSpot() != s.Ou {
		return
	}
	if t := g.feveTab(); t >= 0 && g.feveCurTab(s.Ou) != t { // (pas sur cet onglet)
		return
	}
	var x, y float64
	r := 20.0
	switch {
	case strings.HasPrefix(s.Ou, "lieu:"):
		px, py := g.worldCam.P(s.X, s.Y)
		k := scr.S * scr.K
		x, y = float64(px)/k, float64(py)/k
		r = math.Max(12, math.Min(34, 30*g.zoom))
		if x < -r || y < -r || x > scr.VW+r || y > scr.VH+r {
			return
		}
	default: // une page, ou la carte
		x, y = g.fevePagePos(s)
	}
	ellipse(dst, x+3, y+r*0.7, r*1.1, r*0.35, rgba(0x000000, 0.2))
	feveIcon(dst, s.Tiree, x, y, r)
	g.addButton(x-r-8, y-r-8, 2*r+16, 2*r+16, func() { g.feveFound() })
	g.btns[len(g.btns)-1].danger = true // (seulement d'un clic)
}

func (g *game) feveFound() {
	gs := g.sim
	id := gs.FeveState().Tiree
	fam := gs.FeveFound()
	f, _ := sim.FeveByID(id)
	g.snd.play(sBadge)
	if f.Gold {
		g.toast(tr.F("Tu as trouvé {fève} !", "fève", tr.T(lcFirst(f.Name))), "+5 % aux gains de toute la ville, pendant tout le mois")
	} else {
		g.toast(tr.F("Tu as trouvé {fève} !", "fève", tr.T(lcFirst(f.Name))), "+1 % aux gains de toute la ville, pendant tout le mois")
	}
	if fam != nil {
		g.toast(tr.F("Famille complète : {famille} !", "famille", tr.T(fam.Name)),
			tr.F("{déco} t'attend au musée : +2 % aux gains de toute la ville, pour toujours.", "déco", tr.T(fam.Deco)))
	}
	g.openPanel(panelFeves)
}

// ---------------------------------------------------------------- l'album

func (g *game) feveSpinning() bool { return g.feveSpinAt > 0 && g.t-g.feveSpinAt < 2.4 }

// feveHot : la tuile s'illumine (la roue n'a pas encore tourné aujourd'hui).
func (g *game) feveHot() bool {
	s := g.sim.FeveState()
	return g.sim.FeveNow() != nil && s.Tirages == 0 && len(g.sim.FeveMissing()) > 0
}

var monthNames = []string{"", "janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func (g *game) drawFevesPanel(dst *ebiten.Image) {
	gs := g.sim
	e := gs.FeveNow()
	w, h := math.Min(1760, scr.VW-60), 980.0
	if e == nil {
		x, y := g.panelFrame(dst, "Fêtes du mois", w, h)
		say(dst, "Pas de fête ce mois-ci.", x+w/2, y+90, 34, true, 0, rgb(0x3b2a10))
		nx := gs.FeveNext()
		say(dst, tr.F("La prochaine : {fête}, en {mois}.", "fête", tr.T(nx.Name), "mois", tr.T(monthNames[nx.Month])), x+w/2, y+140, 26, false, 0, rgb(0x5a4a3a))
		g.drawFeveDecos(dst, x+80, y+230, w-160)
		return
	}
	x, y := g.panelFrame(dst, e.Name, w, h)
	s := gs.FeveState()
	miss := gs.FeveMissing()
	// à gauche : la roue
	lw := 600.0
	cx, cy, R := x+lw/2, y+205, 165.0
	spinning := g.feveSpinning()
	ang := g.feveAng
	if spinning {
		k := (g.t - g.feveSpinAt) / 2.4
		ang += 14 * (-math.Pow(1-k, 3)) // (feveAng est déjà l'angle d'arrivée)
	}
	cols := []uint32{0xf2c14e, 0xe76f51, 0x2a9d8f, 0x8e7dbe, 0xf4a261, 0x5aa0e0}
	for i := 0; i < 12; i++ {
		a0, a1 := ang+float64(i)*math.Pi/6, ang+float64(i+1)*math.Pi/6
		pts := []V{{X: cx, Y: cy}}
		for j := 0; j <= 8; j++ {
			a := a0 + (a1-a0)*float64(j)/8
			pts = append(pts, V{X: cx + R*math.Cos(a), Y: cy + R*math.Sin(a)})
		}
		polygon(dst, pts, rgb(cols[i%len(cols)]))
	}
	ring(dst, cx, cy, R, 10, rgb(0x8a5a33))
	for i := 0; i < 12; i++ {
		a := ang + float64(i)*math.Pi/6
		circle(dst, cx+(R-5)*math.Cos(a), cy+(R-5)*math.Sin(a), 6, rgb(0xffe6a0))
	}
	polygon(dst, []V{{X: cx - 22, Y: cy - R - 30}, {X: cx + 22, Y: cy - R - 30}, {X: cx, Y: cy - R + 14}}, rgb(0xd9342b))
	circle(dst, cx, cy, 80, rgb(0xfff8ea))
	ring(dst, cx, cy, 80, 6, rgb(0x8a5a33))
	ty := y + 425.0
	switch {
	case spinning:
		say(dst, "?", cx, cy, 90, true, 0, rgb(0x8a5a33))
	case s.Tiree != "":
		f, fam := sim.FeveByID(s.Tiree)
		feveIcon(dst, s.Tiree, cx, cy, 62)
		say(dst, f.Name, cx, ty, 30, true, 0, rgb(0x3b2a10))
		if fam != nil {
			say(dst, tr.F("Famille : {famille}", "famille", tr.T(fam.Name)), cx, ty+36, 20, false, 0, rgb(0x5a4a3a))
		} else {
			say(dst, e.T("or"), cx, ty+36, 20, true, 0, rgb(0xb8860b))
		}
	default:
		feveIcon(dst, "", cx, cy, 62)
	}
	by := ty + 70
	switch {
	case len(miss) == 0 && s.Tiree == "":
		sayFit(dst, e.T("toutes"), cx, by+30, 26, true, 0, lw-40, rgb(0x2f8a4a))
	case s.Fini:
		sayFit(dst, e.T("demain"), cx, by+30, 24, true, 0, lw-40, rgb(0x2f8a4a))
	case spinning:
	case s.Tirages == 0:
		g.btn(dst, "Lancer la roue", cx-170, by, 340, 66, 0x2fa86b, true, func() { g.feveSpin() })
	default:
		left := sim.FeveSpins - s.Tirages
		if left > 0 && len(miss) > 1 {
			c := gs.FeveSpinCost(s.Tirages)
			g.btn(dst, tr.F("Relancer · {prix}", "prix", money(c)), cx-170, by, 340, 58, 0x8e7dbe, gs.Money >= c, func() { g.feveSpin() })
			say(dst, tr.F("{n} tirage(s) restant(s) aujourd'hui", "n", itoa(left)), cx, by+80, 18, false, 0, rgb(0x5a4a3a))
		}
		// les indices
		iy := by + 110
		say(dst, e.T("ici"), cx, iy, 20, true, 0, rgb(0x3b2a10))
		iy += 34
		if s.Indices >= 1 {
			sayFit(dst, tr.F("Cachette : {où}", "où", tr.T(feveSpotName(s.Ou))), cx, iy+22, 22, true, 0, lw-40, rgb(0x2b6cd6))
		} else {
			c := gs.FeveHintCost(0)
			g.btn(dst, tr.F("Indice : où ? · {prix}", "prix", money(c)), cx-210, iy, 420, 50, 0x2b6cd6, gs.Money >= c, func() { gs.FeveHint() })
		}
		iy += 62
		if s.Indices >= 2 {
			// (26/12, sa demande) dans un lieu : ce qui est acheté le plus près (et sa zone) ; dans une page : l'onglet
			// et le mot le plus proche ; la case du lieu ou de la page en plus
			where := tr.T(feveWhereNames[gs.FeveWhere()])
			l1, l2 := tr.F("Endroit : {où}", "où", where), ""
			if obj, zone := gs.FeveNear(); obj != "" {
				l1 = tr.F("Endroit : près de « {objet} »", "objet", tr.T(obj))
				l2 = where
				if zone != "" {
					l2 = tr.F("{zone}, {où}", "zone", tr.T(zone), "où", where)
				}
			} else if w := g.feveWord(); w != "" {
				l1 = tr.F("Endroit : près du mot « {mot} »", "mot", w)
				l2 = where
				if t := g.feveTab(); t >= 0 {
					l2 = tr.F("onglet « {onglet} », {où}", "onglet", tr.T(feveTabs(s.Ou)[t]), "où", where)
				}
			}
			sayFit(dst, l1, cx, iy+12, 22, true, 0, lw-40, rgb(0x2b6cd6))
			if l2 != "" {
				sayFit(dst, l2, cx, iy+42, 20, false, 0, lw-40, rgb(0x2b6cd6))
			}
		} else if s.Indices == 1 {
			c := gs.FeveHintCost(1)
			g.btn(dst, tr.F("Indice : à quel endroit ? · {prix}", "prix", money(c)), cx-210, iy, 420, 50, 0x2b6cd6, gs.Money >= c, func() { gs.FeveHint() })
		}
	}
	// le bonus
	say(dst, tr.F("Bonus du mois : +{p} % aux gains de toute la ville", "p", pctStr(gs.FeveMonthBonus())), cx, y+h-178, 20, true, 0, rgb(0x3b2a10))
	if d := gs.FeveDecoBonus(); d > 0 {
		say(dst, tr.F("Décorations du musée : +{p} % aux gains de toute la ville", "p", pctStr(d)), cx, y+h-148, 18, false, 0, rgb(0x5a4a3a))
	}
	rect(dst, x+lw, y+20, 3, h-140, rgba(0x8a5a33, 0.3))
	// à droite : l'album
	ax, aw := x+lw+40, w-lw-80
	ay := y + 24
	most := 7 // (avril : des familles de 10)
	for _, fam := range e.Fams {
		most = max(most, len(fam.Feves))
	}
	slot := math.Min(130, aw/float64(most))
	ir := math.Min(38, slot*0.32)
	row := func(title string, fs []sim.Feve, done int) {
		say(dst, title, ax, ay+16, 24, true, -1, rgb(0x3b2a10))
		if done > 0 {
			sayFit(dst, tr.F("Au musée : ×{n}", "n", itoa(done)), ax+aw, ay+16, 20, true, 1, 300, rgb(0xb8860b))
		}
		for i, f := range fs {
			fx, fy := ax+slot*(float64(i)+0.5), ay+86
			if gs.FeveHas(f.ID) {
				feveIcon(dst, f.ID, fx, fy, ir)
			} else {
				circle(dst, fx, fy, ir, rgba(0x8a5a33, 0.15))
				say(dst, "?", fx, fy, ir*0.9, true, 0, rgba(0x8a5a33, 0.45))
			}
			sayFit(dst, f.Name, fx, fy+56, 15, false, 0, slot-8, rgb(0x5a4a3a))
		}
		ay += 166
	}
	for _, fam := range e.Fams {
		n := 0
		if s.Decos != nil {
			n = s.Decos[fam.ID]
		}
		title := fam.Name
		if s.Faites[fam.ID] {
			title = tr.F("{famille} : complète !", "famille", tr.T(fam.Name))
		}
		row(title, fam.Feves, n)
	}
	if golds := gs.FeveGolds(e); len(golds) > 0 {
		row(e.T("ors"), golds, 0)
	}
	sayFit(dst, e.T("regle"),
		x+w/2, y+h-110, 18, false, 0, w-80, rgb(0x5a4a3a))
}

// drawFeveDecos : (hors du mois de la fête) les décorations gagnées.
func (g *game) drawFeveDecos(dst *ebiten.Image, x, y, w float64) {
	s := g.sim.FeveState()
	i := 0
	for _, e := range sim.FeveEvents {
		for _, fam := range e.Fams {
			n := s.Decos[fam.ID]
			if n == 0 {
				continue
			}
			fx := x + 120 + float64(i%6)*(w-240)/5
			fy := y + 120 + float64(i/6)*260
			musDecoArt(dst, fam.ID, fx, fy, 1.3)
			sayFit(dst, fam.Deco, fx, fy+100, 18, true, 0, 260, rgb(0x3b2a10))
			if n > 1 {
				say(dst, "×"+itoa(n), fx+60, fy-60, 26, true, 0, rgb(0xb8860b))
			}
			i++
		}
	}
	if i == 0 {
		sayFit(dst, "Complète une famille pendant une fête du mois : sa décoration rejoindra le musée.", x+w/2, y+60, 22, false, 0, w, rgb(0x5a4a3a))
	} else {
		say(dst, tr.F("Décorations du musée : +{p} % aux gains de toute la ville", "p", pctStr(g.sim.FeveDecoBonus())), x+w/2, y+20, 22, true, 0, rgb(0x3b2a10))
	}
}

func (g *game) feveSpin() {
	if g.sim.FeveSpin() {
		g.feveSpinAt = g.t
		g.feveAng = math.Mod(g.feveAng+14, 2*math.Pi)
		g.snd.play(sBuy)
	}
}

// ---------------------------------------------------------------- les dessins

// feveIcon : une fève de porcelaine (vide : une fève sans motif).
func feveIcon(dst *ebiten.Image, id string, x, y, r float64) {
	// (26/12, ses photos de vraies fèves : de petites figurines de porcelaine brillante, à la forme de l'objet, sans
	// médaillon) une ombre au sol, la figurine, un reflet
	f, _ := sim.FeveByID(id)
	ellipse(dst, x, y+r*0.74, r*0.6, r*0.14, rgba(0x000000, 0.13))
	if id == "" { // (la roue avant le tirage)
		say(dst, "?", x, y, r*1.3, true, 0, rgb(0x8a5a33))
		return
	}
	// le petit socle de porcelaine blanche (ses photos : les figurines sont posées dessus)
	// (seulement les personnages et les animaux : les douceurs et le ciel d'hiver n'en ont pas, comme sur ses photos)
	if strings.HasPrefix(id, "rois_cour") || strings.HasPrefix(id, "rois_ferme") || strings.HasPrefix(id, "fev_amoureux") ||
		id == "fev_carnaval_3" || id == "fev_carnaval_4" || id == "fev_carnaval_5" ||
		(strings.HasPrefix(id, "mar_bebes") && id != "mar_bebes_6" && id != "mar_bebes_7") || id == "mar_patrick_2" {
		sc := uint32(0xf4efe6)
		ellipse(dst, x, y+r*0.72, r*0.72, r*0.2, rgb(shade32(sc, 0.8)))
		rect(dst, x-r*0.72, y+r*0.6, r*1.44, r*0.12, rgb(shade32(sc, 0.8)))
		ellipse(dst, x, y+r*0.6, r*0.72, r*0.2, rgb(sc))
		y -= r * 0.12 // (la figurine, un peu plus haut : debout sur son socle)
	}
	_ = f
	k := r / 30 // les motifs sont dessinés pour r = 30 (ils remplissent la place)
	P := func(dx, dy float64) (float64, float64) { return x + dx*k, y + dy*k }
	C := func(dx, dy, rr float64, c uint32) { px, py := P(dx, dy); circle(dst, px, py, rr*k, rgb(c)) }
	E := func(dx, dy, rx, ry float64, c uint32) { px, py := P(dx, dy); ellipse(dst, px, py, rx*k, ry*k, rgb(c)) }
	R := func(dx, dy, w, h float64, c uint32) { px, py := P(dx, dy); rect(dst, px, py, w*k, h*k, rgb(c)) }
	RR := func(dx, dy, w, h, rr float64, c uint32) {
		px, py := P(dx, dy)
		roundRect(dst, px, py, w*k, h*k, rr*k, rgb(c))
	}
	L := func(x1, y1, x2, y2, lw float64, c uint32) {
		a, b := P(x1, y1)
		cc, d := P(x2, y2)
		line(dst, a, b, cc, d, lw*k, rgb(c))
	}
	G := func(c uint32, pts ...float64) {
		var vs []V
		for i := 0; i+1 < len(pts); i += 2 {
			px, py := P(pts[i], pts[i+1])
			vs = append(vs, V{X: px, Y: py})
		}
		polygon(dst, vs, rgb(c))
	}
	crown := func(dy, w float64, c uint32) {
		G(c, -w, dy+8, -w, dy-6, -w/2, dy+2, 0, dy-10, w/2, dy+2, w, dy-6, w, dy+8)
	}
	face := func(skin uint32) {
		C(0, 4, 13, skin)
		C(-4, 2, 1.8, 0x3b2a10)
		C(4, 2, 1.8, 0x3b2a10)
		L(-4, 9, 4, 9, 1.6, 0xb0505a)
	}
	gold, red, blue, pink := uint32(0xe0b020), uint32(0xd9342b), uint32(0x2b6cd6), uint32(0xf07aa8)
	heart := func(dx, dy, sz float64, c uint32) { // un cœur : deux ronds et une pointe
		C(dx-sz*0.5, dy-sz*0.2, sz*0.55, c)
		C(dx+sz*0.5, dy-sz*0.2, sz*0.55, c)
		G(c, dx-sz*1.02, dy, dx+sz*1.02, dy, dx, dy+sz*1.1)
	}
	choc, chocL, chocD := uint32(0x7a4a24), uint32(0x9a6a3a), uint32(0x5a3418)
	egg := func(c uint32) { // un œuf de Pâques
		E(0, 2, 15, 20, c)
		E(-5, -7, 4, 6, 0xffffff)
	}
	fish := func(body, fin uint32) { // un poisson, vers la gauche
		G(fin, 12, 0, 24, -10, 24, 10)
		E(-2, 0, 16, 11, body)
		G(fin, -2, -9, 6, -16, 8, -8)
		C(-10, -3, 2.5, 0xffffff)
		C(-10, -3, 1.3, 0x2a2a2a)
	}
	crepe := func() { // une crêpe pliée vue de haut
		E(0, 4, 24, 13, 0xd89a4a)
		E(0, 2, 22, 11, 0xf2c878)
		C(-9, 0, 2, 0xd8a050)
		C(6, 5, 2.5, 0xd8a050)
		C(10, -2, 1.5, 0xd8a050)
	}
	muguet := func(dx, dy float64, bell uint32) { // un brin de muguet : la feuille, la tige courbée, les clochettes
		G(0x3a9a4a, dx-4, dy+26, dx-14, dy+4, dx-10, dy-14, dx-2, dy+6)
		L(dx, dy+26, dx+2, dy-18, 2, 0x3a8a3a)
		L(dx+2, dy-18, dx+12, dy-20, 2, 0x3a8a3a)
		for i := 0; i < 4; i++ {
			yy := dy - 12 + float64(i)*8
			L(dx+1, yy, dx+7, yy+2, 1, 0x3a8a3a)
			C(dx+8, yy+4, 4.6-float64(i)*0.3, shade32(bell, 0.6)) // (un contour : blanc sur crème, sinon invisible)
			C(dx+8, yy+4, 3.6-float64(i)*0.3, bell)
		}
	}
	bee := func(dx, dy, s float64, body uint32) { // une abeille : les ailes, le corps rayé, la tête
		wing, dark := uint32(0xe8f4ff), uint32(0x2a2a2a)
		if body == 0xd8a82a { // (l'abeille d'or : toute en or)
			wing, dark = 0xf6e6a0, 0x9a6a10
		}
		E(dx-4*s, dy-12*s, 8*s, 10*s, 0x9ab0c0)
		E(dx+6*s, dy-12*s, 8*s, 10*s, 0x9ab0c0)
		E(dx-4*s, dy-12*s, 7*s, 9*s, wing)
		E(dx+6*s, dy-12*s, 7*s, 9*s, wing)
		E(dx, dy, 16*s, 11*s, body)
		for _, xx := range []float64{-4, 4} {
			R(dx+(xx-2)*s, dy-10*s, 4*s, 20*s, dark)
		}
		G(dark, dx+15*s, dy-2*s, dx+22*s, dy, dx+15*s, dy+2*s)
		C(dx-16*s, dy-2*s, 7*s, dark)
		C(dx-19*s, dy-4*s, 1.6*s, 0xffffff)
		L(dx-18*s, dy-8*s, dx-22*s, dy-15*s, 1*s, dark)
		L(dx-15*s, dy-8*s, dx-15*s, dy-16*s, 1*s, dark)
	}
	tie := func(c, dot uint32) { // une cravate
		G(c, -6, -20, 6, -20, 3, -12, -3, -12)
		G(c, -3, -12, 3, -12, 10, 16, 0, 26, -10, 16)
		G(shade32(c, 0.75), -6, -20, 6, -20, 0, -16)
		for _, p := range [][2]float64{{-2, -4}, {3, 4}, {-3, 12}, {2, 18}} {
			C(p[0], p[1], 1.6, dot)
		}
	}
	tieBow := func(c, mid uint32) { // un nœud papillon
		G(c, 0, 0, -22, -12, -22, 12)
		G(c, 0, 0, 22, -12, 22, 12)
		RR(-5, -6, 10, 12, 3, mid)
	}
	note := func(c uint32) { // une double croche
		E(-12, 16, 8, 6, c)
		E(12, 10, 8, 6, c)
		L(-5, 16, -5, -18, 3, c)
		L(19, 10, 19, -24, 3, c)
		G(c, -6.5, -18, 20.5, -24, 20.5, -16, -6.5, -10)
	}
	star5 := func(dx, dy, rr float64, c uint32) { // une étoile à 5 branches
		var pts []float64
		for i := 0; i < 10; i++ {
			a := -math.Pi/2 + float64(i)*math.Pi/5
			l := rr
			if i%2 == 1 {
				l = rr * 0.45
			}
			pts = append(pts, dx+math.Cos(a)*l, dy+math.Sin(a)*l)
		}
		G(c, pts...)
	}
	guitar := func(body, dark uint32) { // une guitare, penchée
		L(6, -6, 22, -26, 4, 0x5a3418)
		RR(18, -32, 9, 9, 2, 0x3a2418)
		C(-4, 8, 15, body)
		C(4, -2, 11, body)
		C(-2, 4, 5, 0x3a2418)
		L(-14, 16, 22, -26, 0.6, 0xf6efe0)
		L(-12, 18, 23, -25, 0.6, 0xf6efe0)
		R(-12, 12, 8, 3, dark)
	}
	flagFR := func(dx, dy, s float64) { // le drapeau français, sur sa hampe
		L(dx-20*s, dy-22*s, dx-20*s, dy+26*s, 2.5*s, 0x8a5a33)
		R(dx-18*s, dy-20*s, 13*s, 26*s, 0x2b4ca8)
		R(dx-5*s, dy-20*s, 13*s, 26*s, 0xffffff)
		R(dx+8*s, dy-20*s, 13*s, 26*s, 0xd9342b)
		L(dx-18*s, dy-20*s, dx+21*s, dy-20*s, 0.8*s, 0xd8d8d8)
		L(dx-18*s, dy+6*s, dx+21*s, dy+6*s, 0.8*s, 0xd8d8d8)
	}
	flagUS := func(dx, dy, s float64) { // le drapeau américain, sur sa hampe
		L(dx-20*s, dy-22*s, dx-20*s, dy+26*s, 2.5*s, 0x8a5a33)
		for i := 0; i < 7; i++ {
			c := uint32(0xd9342b)
			if i%2 == 1 {
				c = 0xffffff
			}
			R(dx-18*s, dy+(-20+float64(i)*26/7)*s, 39*s, 26.0/7*s+0.3, c)
		}
		R(dx-18*s, dy-20*s, 17*s, 14*s, 0x2b4ca8)
		for i := 0; i < 3; i++ {
			for j := 0; j < 4; j++ {
				C(dx+(-15+float64(j)*4)*s, dy+(-17+float64(i)*4)*s, 0.9*s, 0xffffff)
			}
		}
	}
	jet := func(dx, dy float64) { // un petit avion de chasse, vers la droite
		G(0x8a9aa8, dx-8, dy, dx+10, dy-2, dx+14, dy, dx+10, dy+2)
		G(0x6a7a88, dx-2, dy, dx+4, dy, dx-4, dy-8)
		G(0x6a7a88, dx-2, dy, dx+4, dy, dx-4, dy+8)
		G(0x6a7a88, dx-8, dy, dx-4, dy, dx-8, dy-5)
	}
	firework := func(dx, dy, rr float64, c uint32) { // une gerbe de feu d'artifice
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			L(dx+math.Cos(a)*rr*0.3, dy+math.Sin(a)*rr*0.3, dx+math.Cos(a)*rr, dy+math.Sin(a)*rr, 1.6, c)
			C(dx+math.Cos(a)*rr, dy+math.Sin(a)*rr, 1.6, 0xfff0a0)
		}
		C(dx, dy, 2, 0xfff6d0)
	}
	note8 := func(dx, dy float64, c uint32) { // une croche
		E(dx-3, dy+8, 4, 3, c)
		L(dx, dy+8, dx, dy-6, 1.5, c)
		L(dx, dy-6, dx+5, dy-2, 1.5, c)
	}
	bike := func(c uint32) { // un vélo de course
		ring(dst, x-15*k, y+10*k, 10*k, 2.2*k, rgb(0x2a2a2a))
		ring(dst, x+15*k, y+10*k, 10*k, 2.2*k, rgb(0x2a2a2a))
		L(-15, 10, -2, 10, 2.2, c)
		L(-2, 10, 10, -6, 2.2, c)
		L(-15, 10, -6, -6, 2.2, c)
		L(-6, -6, 10, -6, 2.2, c)
		L(10, -6, 15, 10, 2.2, c)
		L(-6, -6, -8, -12, 2, c)
		RR(-13, -14, 10, 4, 2, 0x2a2a2a)
		L(10, -6, 12, -14, 2, c)
		L(12, -14, 18, -12, 2, 0x2a2a2a)
		C(-2, 10, 2.5, 0x5a5a5a)
	}
	parasol := func(dx, dy, s float64) { // un parasol rayé
		L(dx, dy-14*s, dx+3*s, dy+26*s, 2*s, 0xa8a8a8)
		G(0xa82418, dx-26*s, dy-5*s, dx-13*s, dy-22*s, dx, dy-26*s, dx+13*s, dy-22*s, dx+26*s, dy-5*s) // (le bord)
		G(0xd9342b, dx-24*s, dy-6*s, dx-12*s, dy-20*s, dx, dy-24*s, dx+12*s, dy-20*s, dx+24*s, dy-6*s)
		G(0xffffff, dx-12*s, dy-19*s, dx-8*s, dy-7*s, dx+8*s, dy-7*s, dx, dy-22*s) // (une bande blanche, bordée de rouge)
		L(dx-24*s, dy-6*s, dx+24*s, dy-6*s, 1*s, 0xa82418)
		C(dx, dy-25*s, 2*s, 0xd9342b)
	}
	pencil := func(dx, dy float64, c uint32, s float64) { // un crayon couché en biais (la pointe en haut à droite)
		ux, uy := 0.8*s, -0.6*s
		px, py := -uy, ux
		w := 3.5
		G(c, dx+px*w, dy+py*w, dx+ux*40+px*w, dy+uy*40+py*w, dx+ux*40-px*w, dy+uy*40-py*w, dx-px*w, dy-py*w)
		G(0xf0d8b0, dx+ux*40+px*w, dy+uy*40+py*w, dx+ux*52, dy+uy*52, dx+ux*40-px*w, dy+uy*40-py*w)
		G(shade32(c, 0.6), dx+ux*48+px*1.2, dy+uy*48+py*1.2, dx+ux*52, dy+uy*52, dx+ux*48-px*1.2, dy+uy*48-py*1.2)
		G(0xf6a0a0, dx+px*w, dy+py*w, dx-px*w, dy-py*w, dx-ux*6-px*w, dy-uy*6-py*w, dx-ux*6+px*w, dy-uy*6+py*w)
	}
	grapes := func(dx, dy, s float64, c uint32) { // une grappe de raisin
		L(dx, dy-18*s, dx+2*s, dy-26*s, 2*s, 0x6a4a1a)
		G(0x5aa04a, dx+2*s, dy-22*s, dx+14*s, dy-28*s, dx+16*s, dy-18*s, dx+6*s, dy-16*s)
		for _, p := range [][2]float64{{-8, -14}, {0, -14}, {8, -14}, {-4, -6}, {4, -6}, {-8, 2}, {0, 2}, {8, 2}, {-4, 10}, {4, 10}, {0, 18}} {
			C(dx+p[0]*s, dy+p[1]*s, 5*s, shade32(c, 0.75))
			C(dx+p[0]*s, dy+p[1]*s, 4.2*s, c)
			C(dx+(p[0]-1.5)*s, dy+(p[1]-1.5)*s, 1.2*s, 0xe8d0f0)
		}
	}
	barrel := func(dx, dy, s float64) { // un tonneau couché debout
		G(0x9a6a3a, dx-14*s, dy-20*s, dx+14*s, dy-20*s, dx+18*s, dy, dx+14*s, dy+20*s, dx-14*s, dy+20*s, dx-18*s, dy)
		for i := -2; i <= 2; i++ {
			L(dx+float64(i)*6*s, dy-20*s, dx+float64(i)*7*s, dy+20*s, 0.8*s, 0x7a4a1a)
		}
		for _, yy := range []float64{-13, 13} {
			R(dx-16.5*s, dy+(yy-2)*s, 33*s, 4*s, 0x5a5a5a)
		}
		E(dx, dy-20*s, 14*s, 3*s, 0xb8804a)
	}
	mushroom := func(dx, dy, s float64, capC, stem uint32, dots bool) { // un champignon
		RR(dx-6*s, dy-2*s, 12*s, 24*s, 5*s, stem)
		RR(dx-6*s, dy-2*s, 12*s, 24*s, 5*s, shade32(stem, 0.85))
		RR(dx-5*s, dy-1*s, 10*s, 22*s, 4*s, stem)
		var pts []float64
		for i := 0; i <= 16; i++ {
			a := math.Pi + math.Pi*float64(i)/16
			pts = append(pts, dx+math.Cos(a)*22*s, dy+math.Sin(a)*18*s)
		}
		G(shade32(capC, 0.75), pts...)
		for i := range pts {
			if i%2 == 1 {
				pts[i] += 1.5 * s
			} else {
				pts[i] *= 1
			}
		}
		E(dx, dy, 22*s, 3*s, shade32(capC, 0.75))
		G(capC, pts[2:len(pts)-2]...)
		if dots {
			for _, p := range [][2]float64{{-12, -6}, {0, -12}, {10, -8}, {-4, -3}, {14, -2}} {
				C(dx+p[0]*s, dy+p[1]*s, 2.4*s, 0xfffaf0)
			}
		} else {
			E(dx-8*s, dy-10*s, 5*s, 2*s, shade32(capC, 1.3))
		}
	}
	gland := func(dx, dy, s float64) { // un gland et son chapeau
		E(dx, dy+6*s, 9*s, 13*s, 0xc8903a)
		E(dx-3*s, dy+4*s, 2*s, 5*s, 0xe8b860)
		E(dx, dy-6*s, 11*s, 6*s, 0x7a5a2a)
		for i := -2; i <= 2; i++ {
			C(dx+float64(i)*4*s, dy-6*s, 1*s, 0x5a3a1a)
		}
		L(dx, dy-11*s, dx+3*s, dy-17*s, 2*s, 0x5a3a1a)
	}
	oak := func(dx, dy, s float64, c uint32) { // une feuille de chêne : un contour à lobes arrondis
		var pts []float64
		for i := 0; i <= 64; i++ { // le bord : la largeur ondule (4 lobes de chaque côté)
			t := float64(i) / 64        // de la queue (0) à la pointe (0,5) et retour
			yy := 1 - 4*math.Abs(t-0.5) // 1 en bas, -1 à la pointe
			hw := (12 - 3*math.Abs(yy+0.1)) * (0.6 + 0.4*math.Abs(math.Sin(yy*math.Pi*2.2)))
			hw *= math.Sqrt(math.Max(0, 1-yy*yy*0.85))
			side := 1.0
			if t > 0.5 {
				side = -1
			}
			pts = append(pts, dx+side*hw*s, dy+yy*20*s)
		}
		G(shade32(c, 0.7), pts...)
		for i := 0; i < len(pts); i += 2 {
			pts[i] = dx + (pts[i]-dx)*0.88
			pts[i+1] = dy + (pts[i+1]-dy)*0.92
		}
		G(c, pts...)
		L(dx, dy+26*s, dx, dy-18*s, 1.4*s, shade32(c, 0.55))
		for i := 0; i < 4; i++ {
			yy := dy + (-12+float64(i)*8)*s
			L(dx, yy+4*s, dx-7*s, yy-1*s, 0.8*s, shade32(c, 0.55))
			L(dx, yy+4*s, dx+7*s, yy-1*s, 0.8*s, shade32(c, 0.55))
		}
	}
	crescent := func(c uint32, rr float64) { // un croissant de lune (ouvert vers la droite)
		var pts []float64
		for i := 0; i <= 20; i++ { // le grand bord
			a := math.Pi/2 + math.Pi*float64(i)/20
			pts = append(pts, math.Cos(a)*rr, math.Sin(a)*rr)
		}
		for i := 20; i >= 0; i-- { // le creux
			a := math.Pi/2 + math.Pi*float64(i)/20
			pts = append(pts, rr*0.25+math.Cos(a)*rr*0.55, math.Sin(a)*rr)
		}
		G(c, pts...)
	}
	tent := func(dx, dy, s float64, c uint32) { // une tente canadienne
		G(shade32(c, 0.7), dx-24*s, dy+18*s, dx, dy-20*s, dx+24*s, dy+18*s)
		G(c, dx-22*s, dy+18*s, dx, dy-18*s, dx+22*s, dy+18*s)
		G(shade32(c, 0.5), dx-8*s, dy+18*s, dx, dy+2*s, dx+8*s, dy+18*s)
		L(dx, dy-18*s, dx, dy-24*s, 1.5*s, 0x5a3a1a)
		L(dx-22*s, dy+18*s, dx-28*s, dy+22*s, 1*s, 0x8a8a8a)
		L(dx+22*s, dy+18*s, dx+28*s, dy+22*s, 1*s, 0x8a8a8a)
	}
	compass := func(c, edge uint32) { // une boussole
		C(0, 0, 20, edge)
		C(0, 0, 16, c)
		C(0, 0, 13, 0xfffaf0)
		G(0xd9342b, -3, 0, 3, 0, 0, -12)
		G(0x3a4a5a, -3, 0, 3, 0, 0, 12)
		C(0, 0, 2, 0x5a5a5a)
		C(0, -22, 3, edge)
	}
	telescope := func(dx, dy, s float64) { // une lunette astronomique sur trépied
		L(dx, dy+4*s, dx-12*s, dy+26*s, 2*s, 0x5a5a5a)
		L(dx, dy+4*s, dx+12*s, dy+26*s, 2*s, 0x5a5a5a)
		L(dx, dy+4*s, dx, dy+26*s, 2*s, 0x5a5a5a)
		L(dx-18*s, dy+10*s, dx+18*s, dy-14*s, 8*s, 0x2b4ca8)
		L(dx+14*s, dy-11*s, dx+22*s, dy-17*s, 10*s, 0x1a3a88)
		L(dx-18*s, dy+10*s, dx-22*s, dy+13*s, 4*s, 0x3a3a3a)
	}
	suitcase := func(dx, dy, s float64, c uint32) { // une valise et sa poignée
		ring(dst, x+dx*k, y+(dy-16*s)*k, 6*s*k, 2*s*k, rgb(0x5a3a1a))
		RR(dx-20*s, dy-12*s, 40*s, 28*s, 4*s, c)
		R(dx-12*s, dy-12*s, 3*s, 28*s, shade32(c, 0.7))
		R(dx+9*s, dy-12*s, 3*s, 28*s, shade32(c, 0.7))
		C(dx+14*s, dy, 4*s, 0xf6efe0)
	}
	lighthouse := func(dx, dy, s float64) { // un phare rayé
		G(0xffffff, dx-9*s, dy+22*s, dx+9*s, dy+22*s, dx+6*s, dy-12*s, dx-6*s, dy-12*s)
		for i := 0; i < 3; i++ {
			y0 := dy + (16-float64(i)*12)*s
			G(0xd9342b, dx-(8.5-float64(i)*0.9)*s, y0, dx+(8.5-float64(i)*0.9)*s, y0, dx+(7.6-float64(i)*0.9)*s, y0-6*s, dx-(7.6-float64(i)*0.9)*s, y0-6*s)
		}
		R(dx-7*s, dy-20*s, 14*s, 8*s, 0x3a3a3a)
		R(dx-5*s, dy-19*s, 10*s, 6*s, 0xfff0a0)
		G(0xd9342b, dx-8*s, dy-20*s, dx+8*s, dy-20*s, dx, dy-28*s)
		G(0xfff6c0, dx+5*s, dy-18*s, dx+26*s, dy-26*s, dx+26*s, dy-10*s)
		E(dx, dy+23*s, 16*s, 3*s, 0x8a8a8a)
	}
	anchor := func(c uint32) { // une ancre
		ring(dst, x, y-20*k, 5*k, 2.2*k, rgb(c))
		L(0, -15, 0, 18, 4, c)
		L(-12, -8, 12, -8, 3, c)
		var pts []float64
		for i := 0; i <= 8; i++ {
			a := math.Pi * float64(i) / 8
			pts = append(pts, math.Cos(a)*18, 6+math.Sin(a)*14)
		}
		for i := 0; i+3 < len(pts); i += 2 {
			L(pts[i], pts[i+1], pts[i+2], pts[i+3], 3.5, c)
		}
		G(c, 18, 6, 24, 8, 16, 12)
		G(c, -18, 6, -24, 8, -16, 12)
	}
	weddingCake := func(dx, dy, s float64) { // une pièce montée : des étages de choux, une figurine en haut
		for i, w := range []float64{20, 15, 10, 6} {
			yy := dy + (16-float64(i)*10)*s
			for j := -w; j <= w; j += 5 {
				C(dx+j*s, yy, 3.6*s, 0xc8904a)
				C(dx+j*s-0.8*s, yy-0.8*s, 2.6*s, 0xe8b870)
			}
		}
		E(dx, dy+22*s, 24*s, 4*s, 0xe8e8f0)
		C(dx, dy-24*s, 3*s, 0xfffaf0)
		heart(dx, dy-28*s, 3*s, 0xf07aa8)
	}
	// ---- (28/12) octobre : la citrouille, la fusée, le bretzel, un arc
	arc := func(cx, cy, rr, a0, a1, lw float64, c uint32) { // un arc de cercle (angles en radians, y vers le bas)
		const n = 14
		for i := 0; i < n; i++ {
			t0, t1 := a0+(a1-a0)*float64(i)/n, a0+(a1-a0)*float64(i+1)/n
			L(cx+rr*math.Cos(t0), cy+rr*math.Sin(t0), cx+rr*math.Cos(t1), cy+rr*math.Sin(t1), lw, c)
		}
	}
	pumpkin := func(dx, dy, s float64, c uint32, face bool) { // une citrouille (face : sculptée, éclairée)
		R(dx-2*s, dy-20*s, 4*s, 8*s, 0x5a7a2a)
		E(dx-10*s, dy, 10*s, 14*s, shade32(c, 0.85))
		E(dx+10*s, dy, 10*s, 14*s, shade32(c, 0.85))
		E(dx, dy, 11*s, 15*s, c)
		L(dx, dy-14*s, dx, dy+14*s, 1*s, shade32(c, 0.7))
		if face {
			glow := uint32(0xf6d030)
			G(glow, dx-11*s, dy-2*s, dx-3*s, dy-2*s, dx-7*s, dy-9*s)
			G(glow, dx+3*s, dy-2*s, dx+11*s, dy-2*s, dx+7*s, dy-9*s)
			G(glow, dx-12*s, dy+3*s, dx-6*s, dy+6*s, dx-3*s, dy+3*s, dx, dy+7*s, dx+3*s, dy+3*s, dx+6*s, dy+6*s,
				dx+12*s, dy+3*s, dx+8*s, dy+11*s, dx-8*s, dy+11*s)
		}
	}
	rocket := func(c, nose uint32) { // une fusée, ses ailerons, son hublot, sa flamme
		G(0xf6a020, -5, 16, 5, 16, 0, 28)
		G(0xf6e060, -2.5, 16, 2.5, 16, 0, 23)
		G(nose, -8, 4, -16, 18, -8, 14)
		G(nose, 8, 4, 16, 18, 8, 14)
		RR(-8, -14, 16, 30, 4, c)
		G(nose, -8, -12, 8, -12, 0, -28)
		C(0, -2, 4.5, shade32(c, 0.75))
		C(0, -2, 3.5, 0x5ab0e8)
		R(-2, 14, 4, 3, nose)
	}
	pretzel := func(c uint32) { // un bretzel : deux boucles en haut, le grand arc en bas, les bras qui se croisent
		arc(-9, -6, 10, math.Pi*0.15, math.Pi*1.95, 5, c)
		arc(9, -6, 10, math.Pi*1.05, math.Pi*2.85, 5, c)
		arc(0, 2, 21, math.Pi*0.08, math.Pi*0.92, 5, c)
		L(-2, 0, 16, 12, 5, c)
		L(2, 0, -16, 12, 5, c)
		for _, p := range [][2]float64{{-12, -12}, {10, -13}, {-17, -3}, {16, -2}, {0, 20}, {-12, 16}, {12, 16}} {
			C(p[0], p[1], 1.1, 0xfffaf0)
		}
	}
	// ---- (28/12) novembre : la dinde, la petite lampe, le gâteau d'anniversaire
	turkey := func(body, tail uint32) { // une dinde, sa roue de plumes
		for i := 0; i < 7; i++ {
			a := math.Pi*1.1 + float64(i)*math.Pi*0.8/6
			c := tail
			if i%2 == 1 {
				c = shade32(tail, 0.75)
			}
			E(4+math.Cos(a)*16, 2+math.Sin(a)*16, 6, 6, c)
		}
		E(4, 8, 14, 12, body)
		C(-10, -4, 6, body)
		G(0xf6a020, -16, -4, -21, -2, -16, -1)
		C(-11, -6, 1.2, 0x2a2a2a)
		E(-16, 2, 2, 4, 0xd9342b)
		L(0, 18, -2, 24, 2, 0xf6a020)
		L(8, 18, 10, 24, 2, 0xf6a020)
	}
	diya := func(c, flame uint32) { // la petite lampe à huile en terre, sa flamme
		G(c, -18, 4, 18, 4, 10, 16, -10, 16)
		E(0, 4, 18, 5, shade32(c, 1.15))
		E(0, 4, 13, 3, 0x8a4a1a)
		G(c, 14, 2, 24, -2, 16, 6)
		G(flame, 18, -2, 24, -2, 22, -16)
		G(0xf6e060, 20, -3, 23, -3, 22, -10)
		for i := 0; i < 4; i++ {
			C(-9+float64(i)*6, 11, 1.4, shade32(c, 0.7))
		}
	}
	cake := func(c, icing uint32, candles bool) { // le gâteau d'anniversaire, ses bougies
		E(0, 20, 22, 5, 0xe8e8ee)
		RR(-18, -2, 36, 22, 4, c)
		E(0, -2, 18, 5, icing)
		for i := 0; i < 5; i++ {
			C(-14+float64(i)*7, 2, 2.5, icing)
		}
		R(-18, 10, 36, 3, shade32(c, 0.8))
		if candles {
			for i, cc := range []uint32{0x3a8ae0, 0xe8403a, 0x3aa84a} {
				xx := -8 + float64(i)*8
				R(xx-1.5, -16, 3, 12, cc)
				G(0xf6a020, xx-2, -16, xx+2, -16, xx, -23)
			}
		}
	}
	// décembre (28/12) : le sapin, le chandelier, l'horloge, la clochette, le flocon
	tree := func(c, trunk uint32, balls bool) { // un sapin, ses trois étages
		R(-4, 16, 8, 8, trunk)
		G(c, -22, 18, 22, 18, 0, -2)
		G(c, -17, 6, 17, 6, 0, -14)
		G(c, -12, -6, 12, -6, 0, -24)
		if balls {
			for i, p := range [][2]float64{{-10, 14}, {8, 12}, {-4, 2}, {6, 0}, {0, -10}} {
				C(p[0], p[1], 2.4, []uint32{0xd9342b, 0xf6c832, 0x3a8ae0}[i%3])
			}
		}
	}
	menorah := func(c, flame uint32, lit int) { // le chandelier à neuf branches (celle du milieu plus haute)
		R(-12, 20, 24, 4, c)
		R(-2, 0, 4, 20, c)
		for i := 0; i < 4; i++ {
			rr := 5.5 * float64(i+1)
			arc(0, 0, rr, 0, math.Pi, 2, c)
		}
		for i := -4; i <= 4; i++ {
			xx := float64(i) * 5.5
			top := -6.0
			if i == 0 {
				top = -14
			}
			R(xx-1.5, top, 3, 6, 0xf6f6ff)
			if i*i < lit*lit {
				G(flame, xx-2, top, xx+2, top, xx, top-6)
			}
		}
	}
	clock := func(c uint32) { // l'horloge qui marque minuit
		C(0, 0, 22, shade32(c, 0.7))
		C(0, 0, 19, 0xfffaf0)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			C(15*math.Sin(a), -15*math.Cos(a), 1.6, 0x2a2a2a)
		}
		L(0, 0, 0, -14, 2.6, 0x2a2a2a)
		L(0, 0, 1, -10, 3.4, 0x2a2a2a)
		C(0, 0, 2.2, c)
	}
	bell := func(c uint32) { // une clochette et son ruban
		G(c, -16, 14, 16, 14, 10, -8, 0, -16, -10, -8)
		E(0, 14, 17, 4, shade32(c, 0.85))
		C(0, 19, 4, shade32(c, 0.7))
		G(0xd9342b, -2, -16, -12, -24, -10, -16)
		G(0xd9342b, 2, -16, 12, -24, 10, -16)
		C(0, -16, 3, 0xb8201a)
	}
	flake := func(c uint32) { // un flocon de neige
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			ca, sa := math.Cos(a), math.Sin(a)
			L(0, 0, 22*ca, 22*sa, 3, c)
			for _, d := range []float64{10, 16} {
				for _, sg := range []float64{-1, 1} {
					b := a + sg*math.Pi/4
					L(d*ca, d*sa, d*ca+6*math.Cos(b), d*sa+6*math.Sin(b), 2, c)
				}
			}
		}
		C(0, 0, 4, c)
	}
	switch id {
	case "rois_cour_1": // le roi
		face(0xf2c8a0)
		E(0, 18, 10, 5, 0x8a5a33)
		crown(-12, 13, gold)
	case "rois_cour_2": // la reine
		E(0, 8, 17, 16, 0x8a4a2a)
		face(0xf2c8a0)
		crown(-12, 10, gold)
		C(0, -14, 2.5, red)
	case "rois_cour_3": // le prince
		face(0xf2c8a0)
		R(-13, -10, 26, 6, blue)
		crown(-14, 9, gold)
	case "rois_cour_4": // la princesse
		E(0, 8, 16, 15, 0xe8c060)
		face(0xf2c8a0)
		G(pink, -9, -8, 9, -8, 0, -30)
		L(0, -30, 8, -22, 1.5, pink)
	case "rois_cour_5": // la couronne
		crown(4, 22, gold)
		R(-22, 10, 44, 8, 0xc89a10)
		C(0, -6, 3.5, red)
		C(-11, 2, 2.5, blue)
		C(11, 2, 2.5, blue)
	case "rois_cour_6": // le trône
		RR(-13, -24, 26, 34, 6, red)
		R(-17, 4, 34, 8, gold)
		R(-15, 12, 4, 12, gold)
		R(11, 12, 4, 12, gold)
		RR(-8, -18, 16, 20, 4, 0xe85a4a)
	case "rois_cour_7": // le château
		R(-20, -6, 40, 26, 0xb8b0a0)
		R(-24, -18, 10, 38, 0xa8a090)
		R(14, -18, 10, 38, 0xa8a090)
		G(blue, -26, -18, -12, -18, -19, -30)
		G(blue, 12, -18, 26, -18, 19, -30)
		RR(-6, 6, 12, 14, 5, 0x5a3a2a)
	case "rois_ferme_1": // la vache
		E(0, 0, 20, 17, 0xffffff)
		E(-8, -6, 6, 5, 0x2a2a2a)
		E(9, 4, 5, 6, 0x2a2a2a)
		E(0, 12, 12, 7, 0xf2a0b0)
		C(-4, 12, 1.8, 0x6a3a3a)
		C(4, 12, 1.8, 0x6a3a3a)
		C(-6, -2, 2, 0x2a2a2a)
		C(6, -2, 2, 0x2a2a2a)
		G(0xe8d8b0, -16, -12, -24, -22, -12, -16)
		G(0xe8d8b0, 16, -12, 24, -22, 12, -16)
	case "rois_ferme_2": // le cochon
		C(0, 0, 20, 0xf5a8b8)
		G(0xe890a0, -16, -10, -18, -24, -6, -16)
		G(0xe890a0, 16, -10, 18, -24, 6, -16)
		E(0, 6, 9, 6, 0xe8909f)
		C(-3, 6, 1.8, 0x8a4a5a)
		C(3, 6, 1.8, 0x8a4a5a)
		C(-7, -4, 2, 0x2a2a2a)
		C(7, -4, 2, 0x2a2a2a)
	case "rois_ferme_3": // la poule
		E(0, 6, 18, 15, 0xffffff)
		C(-8, -10, 9, 0xffffff)
		G(red, -14, -18, -10, -24, -6, -18, -2, -22, -2, -16)
		G(0xf0a020, -18, -10, -24, -8, -18, -6)
		C(-9, -11, 1.6, 0x2a2a2a)
		G(0xe8e8e8, 14, 0, 22, -10, 18, 6)
	case "rois_ferme_4": // le mouton
		for _, p := range [][2]float64{{-12, -4}, {12, -4}, {0, -12}, {-10, 8}, {10, 8}, {0, 10}} {
			C(p[0], p[1], 10, 0xffffff)
		}
		E(0, 0, 8, 10, 0x3a3a3a)
		C(-3, -2, 1.5, 0xffffff)
		C(3, -2, 1.5, 0xffffff)
	case "rois_ferme_5": // la chèvre
		E(0, 2, 13, 17, 0xd8d0c0)
		G(0x8a7a5a, -6, -12, -14, -26, -10, -12)
		G(0x8a7a5a, 6, -12, 14, -26, 10, -12)
		G(0xc8c0b0, -4, 16, 4, 16, 0, 28)
		C(-5, -2, 1.8, 0x2a2a2a)
		C(5, -2, 1.8, 0x2a2a2a)
	case "rois_ferme_6": // le lapin
		E(-7, -18, 4, 13, 0xc8c8c8)
		E(7, -18, 4, 13, 0xc8c8c8)
		E(-7, -18, 2, 9, 0xf2a0b0)
		E(7, -18, 2, 9, 0xf2a0b0)
		C(0, 6, 15, 0xc8c8c8)
		C(-5, 3, 1.8, 0x2a2a2a)
		C(5, 3, 1.8, 0x2a2a2a)
		C(0, 9, 2.2, 0xf07aa8)
	case "rois_ferme_7": // le canard
		C(0, -2, 17, 0xf6d23a)
		G(0xf08a20, 10, 2, 26, 4, 10, 10)
		C(4, -6, 2.2, 0x2a2a2a)
		E(-6, 14, 10, 5, 0xe8c030)
	case "rois_douceurs_1": // le croissant
		for i := -2; i <= 2; i++ {
			a := float64(i) * 0.5
			E(math.Sin(a)*18, 6-math.Cos(a)*10, 9-math.Abs(float64(i))*1.5, 8-math.Abs(float64(i)), 0xd8963a)
		}
		E(0, -4, 7, 6, 0xe8a84a)
	case "rois_douceurs_2": // le macaron
		E(0, -8, 20, 9, pink)
		R(-18, -3, 36, 6, 0xfff0f0)
		E(0, 8, 20, 9, pink)
	case "rois_douceurs_3": // l'éclair
		RR(-24, -6, 48, 16, 8, 0xd8a050)
		RR(-22, -9, 44, 9, 5, 0x6a3a1a)
	case "rois_douceurs_4": // le chou à la crème
		C(0, 4, 18, 0xd8a050)
		E(0, -6, 14, 7, 0xffffff)
		C(0, -12, 3, 0xffffff)
	case "rois_douceurs_5": // le cupcake
		G(0x5aa0e0, -14, 2, 14, 2, 10, 22, -10, 22)
		C(-7, -2, 9, pink)
		C(7, -2, 9, pink)
		C(0, -10, 9, pink)
		C(0, -20, 3.5, red)
	case "rois_douceurs_6": // la sucette
		L(0, 4, 0, 28, 3, 0xe8e0d0)
		C(0, -8, 16, red)
		ring(dst, x, y-8*k, 10*k, 3*k, rgb(0xffffff))
		ring(dst, x, y-8*k, 4*k, 2.5*k, rgb(0xffffff))
	case "rois_douceurs_7": // la part de galette
		G(0xe8b050, -22, 14, 22, 14, 0, -22)
		L(-11, -4, 11, -4, 1.5, 0xb8802a)
		L(-16, 5, 16, 5, 1.5, 0xb8802a)
		L(-5, 14, 4, -13, 1.2, 0xb8802a)
		L(6, 14, -3, -13, 1.2, 0xb8802a)
	case "rois_hiver_1": // l'étoile
		px, py := P(0, 0)
		star(dst, px, py, 22*k, rgb(0xf6c832))
	case "rois_hiver_2": // la lune
		for i := 0; i <= 30; i++ { // un croissant : des ronds le long d'un arc, épais au milieu, fins aux pointes
			t := float64(i) / 30
			a := (60 + t*240) * math.Pi / 180
			C(math.Cos(a)*13-2, math.Sin(a)*13, 1.5+6.5*math.Sin(t*math.Pi), 0xf6d860)
		}
	case "rois_hiver_3": // le soleil
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			L(math.Cos(a)*14, math.Sin(a)*14, math.Cos(a)*24, math.Sin(a)*24, 3.5, 0xf0a020)
		}
		C(0, 0, 13, 0xf6c832)
	case "rois_hiver_4": // le flocon
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			L(0, 0, math.Cos(a)*22, math.Sin(a)*22, 3, 0x5aa0e0)
			L(math.Cos(a)*13, math.Sin(a)*13, math.Cos(a+0.5)*18, math.Sin(a+0.5)*18, 2, 0x5aa0e0)
			L(math.Cos(a)*13, math.Sin(a)*13, math.Cos(a-0.5)*18, math.Sin(a-0.5)*18, 2, 0x5aa0e0)
		}
	case "rois_hiver_5": // le bonhomme de neige
		C(0, 10, 14, 0xffffff)
		C(0, -10, 10, 0xffffff)
		ring(dst, x, y+10*k, 14*k, 1.2*k, rgb(0xc8d8e8))
		ring(dst, x, y-10*k, 10*k, 1.2*k, rgb(0xc8d8e8))
		R(-8, -24, 16, 6, 0x2a2a2a)
		R(-5, -32, 10, 9, 0x2a2a2a)
		G(0xf08a20, 0, -9, 8, -8, 0, -7)
		C(-3, -12, 1.4, 0x2a2a2a)
		C(3, -12, 1.4, 0x2a2a2a)
	case "rois_hiver_6": // le sapin
		G(0x2a8a4a, -20, 10, 20, 10, 0, -10)
		G(0x2a8a4a, -16, -2, 16, -2, 0, -24)
		R(-4, 10, 8, 10, 0x8a5a33)
		px, py := P(0, -24)
		star(dst, px, py, 6*k, rgb(0xf6c832))
	case "rois_hiver_7": // la comète
		G(0xf6e0a0, -24, 16, -18, 22, 6, 2, 2, -2)
		G(0xfff0c0, -22, 10, -26, 4, 0, -6, 2, -2)
		px, py := P(6, -6)
		star(dst, px, py, 13*k, rgb(0xf6c832))
	case "rois_or_1": // la fève d'or
		E(0, 0, 20, 14, 0xd8a82a)
		E(-5, -4, 8, 4, 0xfff0a0)
	case "rois_or_2": // la galette d'or
		C(0, 0, 22, 0xd8a82a)
		for i := -2; i <= 2; i++ {
			L(float64(i)*8-8, -18, float64(i)*8+8, 18, 1.4, 0xa8801a)
		}
		crown(-20, 10, 0xfff0a0)
	case "rois_or_3": // la clé d'or
		ring(dst, x-10*k, y, 9*k, 4*k, rgb(0xb8860b))
		R(-2, -2, 24, 5, 0xb8860b)
		R(14, 3, 4, 7, 0xb8860b)
		R(20, 3, 3, 5, 0xb8860b)
	// ---- février (26/12) : la Chandeleur, le carnaval, la Saint-Valentin
	case "fev_crepes_1": // la crêpe au sucre
		crepe()
		for i := 0; i < 9; i++ {
			C(-12+float64(i%3)*12+float64(i/3)*2, -4+float64(i/3)*5, 1.4, 0xffffff)
		}
	case "fev_crepes_2": // la crêpe au chocolat
		crepe()
		L(-14, -2, 14, 6, 3, 0x5a3010)
		L(-10, 6, 10, -4, 3, 0x5a3010)
	case "fev_crepes_3": // la crêpe à la fraise
		crepe()
		heart(-7, 0, 6, red)
		heart(7, 2, 6, red)
		C(-7, -4, 1.5, 0x3a8a3a)
		C(7, -2, 1.5, 0x3a8a3a)
	case "fev_crepes_4": // la galette au fromage
		G(0xa86a2a, -20, 0, 0, -18, 20, 0, 0, 18)
		G(0xc88a40, -14, 0, 0, -12, 14, 0, 0, 12)
		E(0, 0, 9, 7, 0xf6d860)
		C(-2, -2, 2, 0xfff0a0)
	case "fev_crepes_5": // la poêle
		C(-6, 2, 19, 0x2a2a2a)
		C(-6, 2, 15, 0x4a4a4a)
		E(-6, 2, 11, 9, 0xf2c878)
		RR(11, -2, 20, 7, 3, 0x6a4a2a)
	case "fev_crepes_6": // la louche
		L(-2, 2, 16, -24, 3.5, 0xa8b0b8)
		E(-8, 10, 13, 9, 0xa8b0b8)
		E(-8, 8, 10, 6, 0xf2e8d0)
	case "fev_crepes_7": // la chandelle
		E(0, 18, 18, 6, 0xc8a050)
		RR(-6, -10, 12, 28, 2, 0xf8f0e0)
		G(0xf6a020, -5, -12, 0, -28, 5, -12)
		C(0, -14, 4, 0xf6c832)
	case "fev_carnaval_1": // le masque vénitien
		G(0x8e3a9e, -6, -10, -12, -28, -2, -12)
		G(0x2b9d8f, -2, -10, 0, -30, 4, -11)
		E(-10, 0, 13, 9, gold)
		E(10, 0, 13, 9, gold)
		E(-9, 0, 5, 3.5, 0x3a2a40)
		E(9, 0, 5, 3.5, 0x3a2a40)
		L(-22, 0, -24, 22, 2, 0x8a5a33)
	case "fev_carnaval_2": // le masque d'arlequin
		E(-10, 0, 13, 9, red)
		E(10, 0, 13, 9, 0x2a9a4a)
		G(0xf6c832, -4, -8, 4, -8, 4, 8, -4, 8)
		E(-9, 0, 5, 3.5, 0x2a2a2a)
		E(9, 0, 5, 3.5, 0x2a2a2a)
	case "fev_carnaval_3": // le clown
		C(-12, -6, 7, 0xe85a2a)
		C(12, -6, 7, 0xe85a2a)
		face(0xffffff)
		C(0, 6, 4, red)
		G(blue, -10, -8, 10, -8, 0, -28)
		C(0, -28, 3, 0xf6c832)
	case "fev_carnaval_4": // le pirate
		face(0xf2c8a0)
		G(0x2a2a2a, -18, -6, 18, -6, 12, -18, -12, -18)
		C(0, -12, 2.5, 0xffffff)
		C(-4, 2, 3.5, 0x2a2a2a)
		L(-14, -4, 6, 6, 1.4, 0x2a2a2a)
	case "fev_carnaval_5": // la princesse
		E(0, 8, 16, 15, 0x8a5a2a)
		face(0xf2c8a0)
		G(0xbfd8f8, -9, -8, -9, -14, -4, -11, 0, -17, 4, -11, 9, -14, 9, -8)
		C(0, -13, 2, pink)
	case "fev_carnaval_6": // la trompette
		R(-20, -3, 28, 6, gold)
		G(gold, 6, -3, 22, -12, 22, 12, 6, 3)
		C(-6, -7, 2.5, 0xc89a10)
		C(0, -7, 2.5, 0xc89a10)
		RR(-24, -4, 6, 8, 2, 0xc89a10)
	case "fev_carnaval_7": // les confettis
		cs := []uint32{red, blue, 0xf6c832, 0x2a9a4a, pink, 0x8e3a9e}
		for i := 0; i < 16; i++ {
			a := float64(i) * 2.4
			d := 6 + float64(i%4)*5
			C(math.Cos(a)*d, math.Sin(a)*d, 3, cs[i%len(cs)])
		}
	case "fev_amoureux_1": // le cygne
		E(2, 8, 18, 10, 0xffffff)
		G(0xf2f2f2, 4, 2, 22, -2, 16, 8)
		L(-12, 6, -12, -14, 4, 0xffffff)
		C(-10, -16, 5, 0xffffff)
		G(0xf08a20, -6, -17, 2, -15, -6, -13)
		heart(14, -16, 5, red)
	case "fev_amoureux_2": // la colombe
		E(0, 4, 18, 11, 0xffffff)
		G(0xe8eef4, -4, 0, 10, -18, 14, 2)
		C(-14, -2, 6, 0xffffff)
		G(0xf0a040, -20, -2, -26, 0, -20, 2)
		C(-15, -3, 1.4, 0x2a2a2a)
		L(-22, 6, -10, 14, 1.5, 0x3a8a3a)
		heart(16, -16, 5, red)
	case "fev_amoureux_3": // le pingouin
		E(0, 4, 15, 19, 0x2a2a3a)
		E(0, 7, 10, 14, 0xffffff)
		C(-4, -8, 1.8, 0xffffff)
		C(4, -8, 1.8, 0xffffff)
		G(0xf08a20, -3, -4, 3, -4, 0, 1)
		E(-6, 23, 5, 2.5, 0xf08a20)
		E(6, 23, 5, 2.5, 0xf08a20)
		heart(14, -16, 5, red)
	case "fev_amoureux_4": // le chaton
		G(0xf0a050, -16, -4, -14, -22, -4, -12)
		G(0xf0a050, 16, -4, 14, -22, 4, -12)
		C(0, 2, 16, 0xf0a050)
		C(-6, 0, 2.2, 0x2a2a2a)
		C(6, 0, 2.2, 0x2a2a2a)
		G(pink, -2, 5, 2, 5, 0, 7)
		L(-8, 8, -20, 6, 1, 0x8a5a33)
		L(8, 8, 20, 6, 1, 0x8a5a33)
		heart(14, -18, 5, red)
	case "fev_amoureux_5": // l'ourson
		C(-12, -12, 6, 0x9a6a3a)
		C(12, -12, 6, 0x9a6a3a)
		C(0, 2, 16, 0x9a6a3a)
		E(0, 8, 8, 6, 0xe8c8a0)
		C(0, 5, 2.5, 0x2a2a2a)
		C(-6, -2, 2, 0x2a2a2a)
		C(6, -2, 2, 0x2a2a2a)
		heart(0, 22, 5, red)
	case "fev_amoureux_6": // le panda
		C(-12, -12, 6, 0x2a2a2a)
		C(12, -12, 6, 0x2a2a2a)
		C(0, 2, 16, 0xffffff)
		E(-6, 0, 4, 5, 0x2a2a2a)
		E(6, 0, 4, 5, 0x2a2a2a)
		C(-6, 0, 1.4, 0xffffff)
		C(6, 0, 1.4, 0xffffff)
		C(0, 7, 2.5, 0x2a2a2a)
		heart(14, -18, 5, red)
	case "fev_amoureux_7": // la coccinelle
		C(-14, 0, 8, 0x2a2a2a)
		C(2, 2, 17, red)
		L(-3, -14, -3, 18, 1.5, 0x2a2a2a)
		C(-4, -6, 3.5, 0x2a2a2a)
		C(8, -6, 3.5, 0x2a2a2a)
		C(-4, 10, 3, 0x2a2a2a)
		C(9, 9, 3, 0x2a2a2a)
	case "fev_motsdoux_1": // la rose
		L(0, 4, 0, 26, 2.5, 0x3a8a3a)
		E(7, 16, 6, 3, 0x3a8a3a)
		C(0, -6, 12, 0xc8243a)
		C(-5, -9, 7, 0xe03a50)
		C(4, -4, 6, 0xb81a30)
		ring(dst, x, y-7*k, 4*k, 1.2*k, rgb(0x8a1020))
	case "fev_motsdoux_2": // la lettre d'amour
		R(-21, -13, 42, 28, 0xd89aa8)
		R(-20, -12, 40, 26, 0xfbe0e6)
		L(-20, -12, 0, 4, 1.5, 0xd89aa8)
		L(20, -12, 0, 4, 1.5, 0xd89aa8)
		heart(0, 2, 6, red)
	case "fev_motsdoux_3": // la boîte de chocolats
		heart(0, -4, 20, 0xc8243a)
		heart(0, -4, 16, 0xe85a6a)
		C(-8, -8, 3.5, 0x5a3010)
		C(8, -8, 3.5, 0x5a3010)
		C(0, -2, 3.5, 0x6a3a18)
		C(-5, 6, 3, 0x5a3010)
		C(5, 6, 3, 0x6a3a18)
	case "fev_motsdoux_4": // la bague
		ring(dst, x, y+6*k, 14*k, 3.5*k, rgb(gold))
		G(0xbfe8ff, -7, -10, 7, -10, 0, -2)
		G(0xe8f8ff, -7, -10, -3, -16, 3, -16, 7, -10)
	case "fev_motsdoux_5": // le ballon en cœur
		heart(0, -10, 16, red)
		L(0, 8, 4, 28, 1.2, 0x8a8a8a)
		G(0xb81a30, -2, 7, 2, 7, 0, 10)
	case "fev_motsdoux_6": // la flèche de Cupidon
		L(-22, 18, 14, -14, 2.5, 0x8a5a33)
		G(0xe0e0e0, -22, 18, -28, 14, -24, 10, -18, 14)
		G(0xe0e0e0, -22, 18, -26, 24, -20, 26, -16, 20)
		heart(16, -16, 8, red)
	case "fev_motsdoux_7": // le cadenas des amoureux
		ring(dst, x, y-8*k, 10*k, 3.5*k, rgb(0xa8b0b8))
		heart(0, 0, 14, gold)
		C(0, 2, 2.5, 0x6a4a10)
		R(-1, 3, 2, 6, 0x6a4a10)
	case "fev_or_1": // le cœur d'or
		heart(0, -2, 20, 0xd8a82a)
		E(-8, -8, 5, 3, 0xfff0a0)
	// ---- mars (26/12) : le jardin, les bébés du printemps, la Saint-Patrick, les giboulées
	case "mar_jardin_1": // la tulipe
		L(0, 0, 0, 26, 2.5, 0x3a8a3a)
		G(0x3a8a3a, 0, 22, -12, 6, -2, 16)
		G(0xe0305a, -11, -14, -11, 2, 11, 2, 11, -14, 5, -6, 0, -18, -5, -6)
	case "mar_jardin_2": // la jonquille
		L(0, 4, 0, 26, 2.5, 0x3a8a3a)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			E(math.Cos(a)*9, -4+math.Sin(a)*9, 7, 7, 0xf6e060)
		}
		C(0, -4, 7, 0xf0a020)
		C(0, -4, 4, 0xf6c832)
	case "mar_jardin_3": // l'arrosoir
		RR(-14, -8, 24, 24, 4, 0x3aa0a0)
		G(0x3aa0a0, 8, 8, 26, -12, 28, -8, 10, 14)
		E(27, -11, 4, 3, 0x2a8080)
		ring(dst, x-14*k, y+2*k, 8*k, 2.5*k, rgb(0x2a8080))
	case "mar_jardin_4": // la brouette
		G(0x5a9a3a, -22, -8, 14, -8, 8, 10, -16, 10)
		L(14, -6, 26, -12, 2.5, 0x8a5a33)
		L(-16, 10, -20, 20, 2.5, 0x8a5a33)
		C(10, 14, 7, 0x3a3a3a)
		C(10, 14, 3, 0xa8a8a8)
		C(-12, -10, 4, red)
		C(-2, -12, 4, 0xf6c832)
		C(6, -10, 4, pink)
	case "mar_jardin_5": // le nichoir
		G(red, -18, -6, 0, -22, 18, -6)
		R(-14, -6, 28, 28, 0xc88a4a)
		C(0, 4, 5, 0x3a2a1a)
		R(-1, 12, 2, 6, 0x8a5a33)
	case "mar_jardin_6": // le pot de fleurs
		G(0xc8603a, -14, 2, 14, 2, 10, 24, -10, 24)
		R(-16, -2, 32, 6, 0xd8704a)
		L(-6, -2, -10, -14, 2, 0x3a8a3a)
		L(6, -2, 10, -14, 2, 0x3a8a3a)
		L(0, -2, 0, -18, 2, 0x3a8a3a)
		C(-10, -16, 5, pink)
		C(10, -16, 5, 0xf6c832)
		C(0, -20, 5, blue)
	case "mar_jardin_7": // l'escargot
		E(0, 14, 24, 6, 0xc8a878)
		C(4, 2, 13, 0xb8703a)
		ring(dst, x+4*k, y+2*k, 7*k, 2*k, rgb(0x8a4a2a))
		C(-18, 6, 5, 0xc8a878)
		L(-20, 2, -24, -8, 1.2, 0xc8a878)
		L(-16, 2, -16, -8, 1.2, 0xc8a878)
	case "mar_bebes_1": // le poussin
		C(0, 6, 15, 0xf6d840)
		C(0, -10, 10, 0xf6d840)
		G(0xf08a20, -3, -9, 3, -9, 0, -4)
		C(-4, -12, 1.6, 0x2a2a2a)
		C(4, -12, 1.6, 0x2a2a2a)
		E(-6, 21, 4, 2, 0xf08a20)
		E(6, 21, 4, 2, 0xf08a20)
	case "mar_bebes_2": // l'agneau
		for i := 0; i < 7; i++ {
			a := float64(i) * 2 * math.Pi / 7
			C(4+math.Cos(a)*12, 4+math.Sin(a)*8, 7, 0xf8f8f0)
		}
		E(-14, -4, 7, 8, 0x3a3a3a)
		C(-16, -6, 1.4, 0xffffff)
		R(-2, 14, 3, 8, 0x3a3a3a)
		R(10, 14, 3, 8, 0x3a3a3a)
	case "mar_bebes_3": // le caneton
		E(2, 8, 17, 11, 0xf6d840)
		C(-10, -6, 9, 0xf6d840)
		G(0xf08a20, -18, -6, -26, -4, -18, -2)
		C(-11, -8, 1.6, 0x2a2a2a)
		E(8, 6, 7, 5, 0xe8c030)
	case "mar_bebes_4": // le faon
		E(4, 6, 18, 10, 0xc8803a)
		C(-14, -6, 8, 0xc8803a)
		G(0xc8803a, -18, -12, -24, -22, -14, -14)
		C(-17, -7, 1.6, 0x2a2a2a)
		C(2, 4, 2, 0xffffff)
		C(10, 2, 2, 0xffffff)
		C(6, 10, 2, 0xffffff)
		R(-6, 14, 3, 10, 0xa8602a)
		R(14, 14, 3, 10, 0xa8602a)
	case "mar_bebes_5": // le lapereau
		E(-5, -18, 4, 10, 0xd8c8b8)
		E(5, -18, 4, 10, 0xd8c8b8)
		C(0, 0, 11, 0xd8c8b8)
		E(0, 14, 13, 9, 0xd8c8b8)
		C(-4, -2, 1.6, 0x2a2a2a)
		C(4, -2, 1.6, 0x2a2a2a)
		C(0, 3, 2, pink)
		C(12, 18, 4, 0xffffff)
	case "mar_bebes_6": // le papillon
		E(-11, -6, 11, 9, 0x8e7dbe)
		E(11, -6, 11, 9, 0x8e7dbe)
		E(-9, 10, 8, 7, 0xf4a2c8)
		E(9, 10, 8, 7, 0xf4a2c8)
		E(0, 2, 3, 14, 0x3a2a1a)
		L(-1, -12, -6, -22, 1.2, 0x3a2a1a)
		L(1, -12, 6, -22, 1.2, 0x3a2a1a)
	case "mar_bebes_7": // la chenille
		for i := 0; i < 5; i++ {
			C(14-float64(i)*7, 6-math.Sin(float64(i))*4, 6, []uint32{0x5ab84a, 0x7ac85a}[i%2])
		}
		C(-20, 0, 7, 0x5ab84a)
		C(-22, -2, 1.6, 0x2a2a2a)
		L(-20, -6, -24, -14, 1.2, 0x3a2a1a)
	case "mar_patrick_1": // le trèfle à quatre feuilles
		L(0, 0, 4, 24, 2.5, 0x2a8a3a)
		for i := 0; i < 4; i++ { // quatre feuilles, chacune deux ronds
			a := float64(i)*math.Pi/2 + math.Pi/4
			for _, d := range []float64{-0.45, 0.45} {
				C(math.Cos(a+d)*10, math.Sin(a+d)*10-2, 7, 0x3aa84a)
			}
		}
		C(0, -2, 4, 0x2a8a3a)
	case "mar_patrick_2": // le lutin
		E(0, 12, 12, 8, 0xc8602a)
		face(0xf2c8a0)
		R(-14, -10, 28, 4, 0x1a7a3a)
		R(-9, -26, 18, 17, 0x2a9a4a)
		R(-9, -14, 18, 3, 0x2a2a2a)
		R(-3, -15, 6, 5, gold)
	case "mar_patrick_3": // le chapeau vert
		E(0, 12, 24, 7, 0x1a7a3a)
		R(-13, -16, 26, 28, 0x2a9a4a)
		R(-13, 2, 26, 5, 0x2a2a2a)
		RR(-5, 1, 10, 7, 1, gold)
		heart(8, -8, 4, 0x7ad87a)
	case "mar_patrick_4": // le chaudron d'or
		E(0, 6, 20, 16, 0x2a2a2a)
		E(0, -6, 18, 5, 0x3a3a3a)
		C(-8, -8, 5, gold)
		C(2, -10, 5, gold)
		C(10, -7, 5, gold)
		C(-2, -6, 4, 0xf6d860)
		R(-14, 18, 4, 6, 0x2a2a2a)
		R(10, 18, 4, 6, 0x2a2a2a)
	case "mar_patrick_5": // le fer à cheval
		for i := 0; i <= 28; i++ { // un arc de ronds, ouvert en bas
			a := -math.Pi*0.15 - float64(i)/28*math.Pi*1.3
			C(math.Cos(a)*16, 2+math.Sin(a)*16, 4.5, 0xa8a8b0)
		}
		C(-12, -8, 1.5, 0x5a5a60)
		C(12, -8, 1.5, 0x5a5a60)
		C(-15, 4, 1.5, 0x5a5a60)
		C(15, 4, 1.5, 0x5a5a60)
	case "mar_patrick_6": // la harpe
		L(-14, 22, -14, -20, 4, gold)
		L(-14, -20, 14, -8, 4, gold)
		L(14, -8, -14, 22, 4, gold)
		for i := 1; i < 5; i++ {
			t := float64(i) / 5
			L(-14+28*t*0.85, -20+12*t, -14+28*t*0.85, 22-30*t, 1, 0xf8f0d0)
		}
		heart(-14, -22, 4, 0x3aa84a)
	case "mar_patrick_7": // la pièce d'or
		C(0, 0, 19, 0xc89a10)
		C(0, 0, 15, gold)
		heart(0, -2, 6, 0x3aa84a)
	case "mar_giboulees_1": // le parapluie
		G(blue, -24, 0, -18, -12, -6, -18, 6, -18, 18, -12, 24, 0)
		L(0, -18, 0, 20, 2, 0x5a3a2a)
		ring(dst, x+4*k, y+20*k, 4*k, 1.6*k, rgb(0x5a3a2a))
		G(0x5a8ae0, -8, 0, -6, -16, 6, -16, 8, 0)
	case "mar_giboulees_2": // les bottes de pluie
		R(-18, -16, 12, 28, 0xf6c832)
		RR(-20, 8, 18, 10, 3, 0xf6c832)
		R(4, -12, 12, 28, 0xf6c832)
		RR(2, 12, 18, 10, 3, 0xf6c832)
		R(-18, -16, 12, 3, 0xd8a820)
		R(4, -12, 12, 3, 0xd8a820)
	case "mar_giboulees_3": // le nuage
		C(-10, 4, 10, 0xd8e0e8)
		C(4, -2, 13, 0xe8eef4)
		C(14, 6, 9, 0xd8e0e8)
		R(-10, 4, 24, 10, 0xe0e6ee)
		for i := 0; i < 3; i++ {
			L(-6+float64(i)*8, 18, -8+float64(i)*8, 24, 2, 0x5aa0e0)
		}
	case "mar_giboulees_4": // l'arc-en-ciel
		for i, c := range []uint32{0xe8403a, 0xf6a020, 0xf6e040, 0x5ab84a, 0x3a8ae0, 0x8e5abe} {
			rr := 24 - float64(i)*3.2
			var pts []float64
			for j := 0; j <= 12; j++ {
				a := math.Pi * float64(j) / 12
				pts = append(pts, math.Cos(a)*rr, 10-math.Sin(a)*rr)
			}
			for j := 0; j+3 < len(pts); j += 2 {
				L(pts[j], pts[j+1], pts[j+2], pts[j+3], 3.4, c)
			}
		}
		C(-22, 12, 6, 0xffffff)
		C(22, 12, 6, 0xffffff)
	case "mar_giboulees_5": // la flaque
		E(0, 8, 24, 10, 0x5aa0e0)
		E(-4, 6, 16, 6, 0x8ac0f0)
		ring(dst, x+6*k, y+8*k, 5*k, 1*k, rgb(0xd8ecff))
		C(-8, -14, 3, 0x5aa0e0)
		G(0x5aa0e0, -11, -14, -5, -14, -8, -22)
	case "mar_giboulees_6": // le cerf-volant
		G(red, 0, -24, 14, -6, 0, 10, -14, -6)
		G(0xf6c832, 0, -24, 0, 10, -14, -6)
		L(0, 10, 6, 26, 1, 0x5a5a5a)
		heart(4, 18, 3, blue)
		heart(8, 24, 3, 0x5ab84a)
	case "mar_giboulees_7": // la girouette
		L(0, -10, 0, 24, 2, 0x3a3a3a)
		G(0x3a3a3a, -20, -14, 14, -14, 14, -10, -20, -10)
		G(0x3a3a3a, 14, -18, 22, -12, 14, -6)
		G(0x3a3a3a, -20, -18, -14, -12, -20, -6)
		C(0, -12, 3, gold)
		L(-10, 6, 10, 6, 1.5, 0x3a3a3a)
	case "mar_or_1": // le trèfle d'or
		L(0, 0, 4, 24, 2.5, 0xb8860b)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			for _, d := range []float64{-0.45, 0.45} {
				C(math.Cos(a+d)*10, math.Sin(a+d)*10-2, 7, 0xd8a82a)
			}
		}
	case "mar_or_2": // l'arrosoir d'or
		RR(-14, -8, 24, 24, 4, 0xd8a82a)
		G(0xd8a82a, 8, 8, 26, -12, 28, -8, 10, 14)
		ring(dst, x-14*k, y+2*k, 8*k, 2.5*k, rgb(0xb8860b))
	case "mar_pi_1", "mar_pi_2", "mar_pi_3", "mar_pi_4", "mar_pi_5", "mar_pi_6", "mar_pi_7": // les chiffres de pi
		d := map[string]string{"mar_pi_1": "3", "mar_pi_2": "1", "mar_pi_3": "4", "mar_pi_4": "1", "mar_pi_5": "5", "mar_pi_6": "9", "mar_pi_7": "2"}[id]
		c := map[string]uint32{"mar_pi_1": 0xe8403a, "mar_pi_2": 0xf6a020, "mar_pi_3": 0x3aa84a, "mar_pi_4": 0x2b9d8f, "mar_pi_5": 0x3a8ae0, "mar_pi_6": 0x8e5abe, "mar_pi_7": 0xe0508a}[id]
		sayOutlined(dst, d, x, y, 58*k, 0, rgb(c), rgb(shade32(c, 0.6)))
	case "mar_or_3": // le pi d'or
		RR(-22, -18, 44, 8, 3, 0xd8a82a)
		G(0xd8a82a, -12, -12, -6, -12, -10, 20, -18, 20)
		G(0xd8a82a, 6, -12, 12, -12, 12, 14, 18, 18, 14, 22, 6, 16)
		E(-8, -16, 8, 2, 0xfff0a0)
	// ---- avril (26/12) : les chocolats de Pâques, les œufs colorés, les poissons colorés
	case "avr_chocolats_1": // le lapin en chocolat
		E(-5, -18, 4, 11, choc)
		E(5, -18, 4, 11, choc)
		C(0, -2, 10, choc)
		E(0, 14, 13, 11, choc)
		C(-3, -4, 1.5, 0x2a1a0a)
		C(3, -4, 1.5, 0x2a1a0a)
		R(-12, 8, 24, 4, red)
		E(-4, -8, 3, 2, chocL)
	case "avr_chocolats_2": // la poule en chocolat
		E(2, 6, 18, 15, choc)
		C(-10, -10, 9, choc)
		G(red, -14, -18, -10, -24, -6, -18)
		G(0xf0a020, -19, -10, -25, -8, -19, -6)
		C(-11, -11, 1.5, 0x2a1a0a)
		E(6, 4, 8, 6, chocL)
	case "avr_chocolats_3": // la cloche en chocolat
		G(choc, -8, -16, 8, -16, 12, 6, 18, 14, -18, 14, -12, 6)
		C(0, -18, 4, choc)
		C(0, 16, 4, chocD)
		R(-12, 0, 24, 4, 0xf6c832)
		G(0xf6c832, -2, -2, -12, -10, -12, 4)
		G(0xf6c832, 2, -2, 12, -10, 12, 4)
	case "avr_chocolats_4": // le coq en chocolat
		E(2, 8, 16, 13, choc)
		C(-10, -8, 8, choc)
		G(red, -16, -14, -14, -22, -10, -16, -6, -22, -6, -14)
		G(chocD, 14, 4, 26, -16, 20, 10)
		G(0xf0a020, -18, -8, -23, -6, -18, -4)
		C(-11, -9, 1.5, 0x2a1a0a)
	case "avr_chocolats_5": // l'œuf en chocolat
		E(0, 2, 15, 20, choc)
		E(-5, -6, 4, 6, chocL)
		R(-15, 0, 30, 4, 0xd9342b)
		G(0xd9342b, 0, 2, -10, -8, -10, 10)
		G(0xd9342b, 0, 2, 10, -8, 10, 10)
	case "avr_chocolats_6": // le nid de Pâques
		E(0, 8, 24, 12, chocD)
		for i := 0; i < 7; i++ {
			L(-20+float64(i)*7, 2, -16+float64(i)*7, 16, 1.5, choc)
		}
		E(-9, 0, 6, 8, 0xf07aa8)
		E(1, -2, 6, 8, 0x5aa0e0)
		E(10, 1, 6, 8, 0xf6d860)
	case "avr_chocolats_7": // l'agneau en chocolat
		for i := 0; i < 7; i++ {
			a := float64(i) * 2 * math.Pi / 7
			C(4+math.Cos(a)*12, 4+math.Sin(a)*8, 7, chocL)
		}
		E(-14, -4, 7, 8, choc)
		C(-16, -6, 1.4, 0x2a1a0a)
		R(-2, 14, 3, 8, choc)
		R(10, 14, 3, 8, choc)
	case "avr_chocolats_8": // le canard en chocolat
		E(2, 8, 17, 11, choc)
		C(-10, -6, 9, choc)
		G(0xf0a020, -18, -6, -26, -4, -18, -2)
		C(-11, -8, 1.6, 0x2a1a0a)
		E(8, 6, 7, 5, chocL)
		R(-12, 0, 6, 3, 0x5aa0e0)
	case "avr_chocolats_9": // l'escargot en chocolat
		E(0, 14, 24, 6, chocL)
		C(4, 2, 13, choc)
		ring(dst, x+4*k, y+2*k, 7*k, 2*k, rgb(chocD))
		C(-18, 6, 5, chocL)
		L(-20, 2, -24, -8, 1.2, chocL)
		L(-16, 2, -16, -8, 1.2, chocL)
	case "avr_chocolats_10": // le panier de chocolats
		ring(dst, x, y-4*k, 16*k, 2.5*k, rgb(0xa8703a))
		E(-8, -2, 6, 8, choc)
		E(4, -4, 6, 8, chocL)
		E(10, 0, 5, 7, chocD)
		G(0xc88a4a, -20, 0, 20, 0, 14, 20, -14, 20)
		L(-17, 7, 17, 7, 1.2, 0xa8703a)
		L(-15, 13, 15, 13, 1.2, 0xa8703a)
	case "avr_oeufs_1", "avr_oeufs_2", "avr_oeufs_3", "avr_oeufs_4", "avr_oeufs_5", "avr_oeufs_6": // les œufs d'une couleur
		c := map[string]uint32{"avr_oeufs_1": 0xe8403a, "avr_oeufs_2": 0x3a8ae0, "avr_oeufs_3": 0xf6d040, "avr_oeufs_4": 0x5ab84a, "avr_oeufs_5": 0xf07aa8, "avr_oeufs_6": 0x8e5abe}[id]
		egg(c)
		L(-15, 2, 15, 2, 2.5, 0xffffff)
	case "avr_oeufs_7": // l'œuf à rayures
		egg(0x5ab8c8)
		for i := -1; i <= 1; i++ {
			L(-14, float64(i)*10, 14, float64(i)*10, 3, []uint32{0xf6d040, 0xffffff, 0xe85a6a}[i+1])
		}
	case "avr_oeufs_8": // l'œuf à pois
		egg(0xf6a040)
		for i := 0; i < 6; i++ {
			a := float64(i) * 1.1
			C(math.Cos(a)*8, math.Sin(a)*12, 2.6, 0xffffff)
		}
		C(0, 0, 2.6, 0xffffff)
	case "avr_oeufs_9": // l'œuf à fleurs
		egg(0xbfe0f0)
		for _, p := range [][2]float64{{-6, -8}, {6, 2}, {-4, 10}} {
			for j := 0; j < 5; j++ {
				a := float64(j) * 2 * math.Pi / 5
				C(p[0]+math.Cos(a)*3.2, p[1]+math.Sin(a)*3.2, 2.2, 0xf07aa8)
			}
			C(p[0], p[1], 1.6, 0xf6d040)
		}
	case "avr_oeufs_10": // l'œuf arc-en-ciel
		bands := []uint32{0xe8403a, 0xf6a020, 0xf6e040, 0x5ab84a, 0x3a8ae0, 0x8e5abe}
		for yy := -17.5; yy <= 21.5; yy += 0.5 { // (ligne à ligne : les bandes suivent la forme de l'œuf)
			w := 15 * math.Sqrt(math.Max(0, 1-math.Pow((yy-2)/20, 2)))
			L(-w, yy, w, yy, 0.8, bands[min(5, int((yy+18)/40*6))])
		}
		E(-5, -7, 3, 5, 0xffffff)
	case "avr_poissons_1": // le poisson rouge
		fish(0xf0702a, 0xf8a040)
	case "avr_poissons_2": // le poisson-clown
		fish(0xf08a20, 0xf08a20)
		L(-4, -10, -4, 10, 3.5, 0xffffff)
		L(8, -8, 8, 8, 3, 0xffffff)
	case "avr_poissons_3": // le poisson bleu
		fish(0x3a8ae0, 0x7ab8f0)
	case "avr_poissons_4": // le poisson-ange
		G(0xf6d040, -4, -4, 6, -24, 12, -2)
		G(0xf6d040, -4, 4, 6, 24, 12, 2)
		fish(0xf6d040, 0x3a6aa8)
		L(0, -10, 0, 10, 2.5, 0x3a6aa8)
	case "avr_poissons_5": // le poisson-globe
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			L(math.Cos(a)*14-2, math.Sin(a)*14, math.Cos(a)*20-2, math.Sin(a)*20, 1.5, 0xc8a050)
		}
		C(-2, 0, 15, 0xf6d880)
		G(0xe8c060, 12, 0, 22, -8, 22, 8)
		C(-8, -4, 2, 0x2a2a2a)
		C(-14, 2, 2, 0xe85a6a)
	case "avr_poissons_6": // le poisson rayé
		fish(0xf6d040, 0x2a6ac8)
		for _, dx := range []float64{-8, 0, 8} {
			L(dx, -9, dx, 9, 2.5, 0x2a6ac8)
		}
	case "avr_poissons_7": // le poisson à pois
		fish(0x2a9d8f, 0x7ad8c8)
		for _, p := range [][2]float64{{-4, -4}, {4, 3}, {8, -5}, {-2, 5}} {
			C(p[0], p[1], 2, 0xffffff)
		}
	case "avr_poissons_8": // le poisson arc-en-ciel
		fish(0x8e5abe, 0x3a8ae0)
		for i, c := range []uint32{0xe8403a, 0xf6a020, 0xf6e040, 0x5ab84a} {
			C(-6+float64(i)*5, -2+float64(i%2)*4, 3, c)
		}
	case "avr_poissons_9": // le poisson-chat
		fish(0x8a7a6a, 0xa8988a)
		L(-14, 2, -24, -4, 1, 0x3a3a3a)
		L(-14, 3, -24, 6, 1, 0x3a3a3a)
	case "avr_poissons_10": // le poisson en papier (le poisson d'avril !)
		G(0x9a8a70, -20, 0, 0, -14, 12, -4, 26, -14, 26, 14, 12, 4, 0, 14)
		G(0xfaf6ee, -18, 0, 0, -12, 12, -2, 24, -12, 24, 12, 12, 2, 0, 12)
		L(-18, 0, 0, -12, 1, 0xc8b8a0)
		L(-18, 0, 0, 12, 1, 0xc8b8a0)
		C(-8, -2, 2, 0x2a2a2a)
		R(-2, -14, 8, 4, 0xd8d0c0)
	// ---- mai (27/12) : le muguet, la fête des mères, les abeilles, le pique-nique
	case "mai_muguet_1": // le brin de muguet
		muguet(0, 0, 0xffffff)
	case "mai_muguet_2": // la clochette (une fleur de muguet, en grand)
		L(0, -16, 0, -26, 2.5, 0x3a8a3a)
		L(0, -26, 14, -28, 2.5, 0x3a8a3a)
		G(0xa8b8a0, -17, 14, -13, -12, 0, -20, 13, -12, 17, 14)
		E(0, 14, 19, 8, 0xa8b8a0)
		G(0xfcfcf6, -14, 12, -10, -10, 0, -17, 10, -10, 14, 12)
		E(0, 12, 16, 6, 0xfcfcf6)
		for _, dx := range []float64{-10, 0, 10} { // les petites pointes
			G(0xfcfcf6, dx-5, 14, dx+5, 14, dx, 21)
		}
		E(0, 13, 10, 3, 0xd8e0d0)
		E(-5, -4, 3, 6, 0xffffff)
	case "mai_muguet_3": // le petit pot
		G(0xc8603a, -12, 6, 12, 6, 9, 24, -9, 24)
		R(-14, 2, 28, 6, 0xd8704a)
		muguet(0, -6, 0xffffff)
	case "mai_muguet_4": // le ruban
		G(red, 0, 0, -22, -12, -22, 10)
		G(red, 0, 0, 22, -12, 22, 10)
		G(0xb8241c, 0, 2, -10, 24, -4, 24)
		G(0xb8241c, 0, 2, 10, 24, 4, 24)
		C(0, 0, 6, 0xe8483a)
	case "mai_muguet_5": // le panier de muguet
		ring(dst, x, y-2*k, 18*k, 2.5*k, rgb(0x9a6a3a))
		for _, dx := range []float64{-10, 0, 10} {
			L(dx, 4, dx+2, -16, 1.5, 0x3a8a3a)
			C(dx+4, -14, 3, 0xffffff)
			C(dx+4, -8, 3, 0xffffff)
		}
		G(0xc8904a, -20, 2, 20, 2, 14, 22, -14, 22)
		L(-17, 8, 17, 8, 1.2, 0x9a6a3a)
		L(-15, 15, 15, 15, 1.2, 0x9a6a3a)
	case "mai_muguet_6": // la carte porte-bonheur
		RR(-18, -22, 36, 44, 3, 0xfff8ea)
		RR(-18, -22, 36, 44, 3, 0xe8dcc0)
		RR(-16, -20, 32, 40, 2, 0xfff8ea)
		muguet(-2, 2, 0xffffff)
		C(10, -12, 4, 0x3a9a4a)
		C(14, -12, 4, 0x3a9a4a)
		C(12, -16, 4, 0x3a9a4a)
		C(12, -8, 4, 0x3a9a4a)
	case "mai_muguet_7": // la coccinelle
		E(0, 4, 18, 15, 0xd9342b)
		C(0, -12, 8, 0x2a2a2a)
		L(0, -10, 0, 18, 1.5, 0x2a2a2a)
		for _, p := range [][2]float64{{-8, -2}, {8, -2}, {-9, 10}, {9, 10}} {
			C(p[0], p[1], 3.5, 0x2a2a2a)
		}
		C(-3, -14, 1.5, 0xffffff)
		C(3, -14, 1.5, 0xffffff)
	case "mai_mamans_1": // le collier de pâtes
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			c := []uint32{0xf2c878, 0xe8403a, 0x3a8ae0, 0x5ab84a}[i%4]
			RR(math.Cos(a)*18-3, math.Sin(a)*16-4, 6, 8, 2, c)
		}
		heart(0, 20, 5, pink)
	case "mai_mamans_2": // le dessin d'enfant
		R(-20, -18, 40, 36, 0xfffef8)
		R(-20, 10, 40, 8, 0x8ad06a)
		C(12, -10, 5, 0xf6c832)
		C(-6, -4, 4, 0xf2c8a0)
		L(-6, 0, -6, 10, 1.5, 0xe0508a)
		L(-10, 4, -2, 4, 1.5, 0xe0508a)
		C(4, 0, 3, 0xf2c8a0)
		L(4, 3, 4, 10, 1.5, blue)
		L(-20, -18, 20, -18, 1, 0xd8d0c0)
	case "mai_mamans_3": // le bouquet
		G(0x5aa04a, -8, 4, 8, 4, 2, 26, -2, 26)
		G(0xf6e6f0, -10, 8, 10, 8, 4, 20, -4, 20)
		C(-9, -8, 7, pink)
		C(9, -8, 7, 0xe8403a)
		C(0, -16, 7, 0xf6c832)
		C(0, -4, 6, 0x8e5abe)
		C(-9, -8, 2.5, 0xf6c832)
		C(9, -8, 2.5, 0xf6c832)
	case "mai_mamans_4": // la carte en cœur
		heart(0, -4, 18, 0xe8403a)
		heart(0, -4, 13, 0xf6a0b8)
		L(-6, -6, 6, -6, 1.5, 0xffffff)
		L(-4, 0, 4, 0, 1.5, 0xffffff)
	case "mai_mamans_5": // le flacon de parfum
		RR(-14, -6, 28, 30, 8, 0xe8b0d0)
		RR(-10, -2, 20, 22, 6, 0xf6d0e4)
		R(-5, -14, 10, 9, 0xd8a82a)
		C(0, -18, 6, 0xe8b0d0)
		E(-6, 4, 3, 6, 0xffffff)
	case "mai_mamans_6": // le petit déjeuner au lit
		RR(-24, 8, 48, 8, 3, 0xb87a3a)
		L(-20, 16, -20, 24, 3, 0xb87a3a)
		L(20, 16, 20, 24, 3, 0xb87a3a)
		E(-10, 2, 9, 7, 0xffffff)
		C(-10, 0, 4, 0xf6c832)
		RR(4, -8, 12, 14, 3, 0xffffff)
		ring(dst, x+18*k, y-2*k, 4*k, 1.5*k, rgb(0xffffff))
		E(10, -8, 6, 2, 0x8a5a33)
		L(-22, 8, -18, -10, 1.5, 0x3a8a3a)
		C(-18, -12, 4, 0xe8403a)
	case "mai_mamans_7": // le bisou (une bouche en cœur)
		G(0xe8403a, -22, 2, -14, -8, -6, -10, 0, -6, 6, -10, 14, -8, 22, 2)
		G(0xd9342b, -22, 2, 22, 2, 14, 10, 0, 13, -14, 10)
		L(-20, 2, 20, 2, 1.5, 0x9a1a20)
		E(-9, -5, 4, 1.8, 0xf6a0a0)
		E(6, 7, 5, 2, 0xf06a60)
		heart(18, -18, 5, pink)
		heart(-18, -16, 4, pink)
	case "mai_abeilles_1": // l'abeille
		bee(0, 0, 1, 0xf6c832)
	case "mai_abeilles_2": // la ruche
		for i, w := range []float64{14, 20, 22, 20} {
			RR(-w, -16+float64(i)*10, 2*w, 11, 5, 0xe8b040)
			L(-w+3, -6+float64(i)*10, w-3, -6+float64(i)*10, 1, 0xb8862a)
		}
		E(0, -18, 10, 5, 0xe8b040)
		E(0, 16, 5, 6, 0x5a3a1a)
	case "mai_abeilles_3": // le pot de miel
		RR(-15, -8, 30, 30, 6, 0xf0a020)
		R(-16, -14, 32, 8, 0xe8dcc0)
		G(0xd9342b, -18, -14, 18, -14, 14, -20, -14, -20)
		RR(-9, 2, 18, 10, 2, 0xfff0c0)
		E(-8, 0, 3, 7, 0xffd870)
	case "mai_abeilles_4": // l'alvéole
		hexa := func(dx, dy float64) {
			var pts []float64
			for i := 0; i < 6; i++ {
				a := float64(i)*math.Pi/3 + math.Pi/6
				pts = append(pts, dx+math.Cos(a)*9, dy+math.Sin(a)*9)
			}
			G(0xd89a20, pts...)
			var in []float64
			for i := 0; i < 6; i++ {
				a := float64(i)*math.Pi/3 + math.Pi/6
				in = append(in, dx+math.Cos(a)*6.5, dy+math.Sin(a)*6.5)
			}
			G(0xf6c840, in...)
		}
		hexa(0, 0)
		hexa(-15.6, 0)
		hexa(15.6, 0)
		hexa(-7.8, -13.5)
		hexa(7.8, -13.5)
		hexa(-7.8, 13.5)
		hexa(7.8, 13.5)
	case "mai_abeilles_5": // la fleur butinée
		L(-6, 6, -6, 26, 2.5, 0x3a8a3a)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			E(-6+math.Cos(a)*9, -2+math.Sin(a)*9, 6, 6, pink)
		}
		C(-6, -2, 5, 0xf6c832)
		bee(12, -16, 0.55, 0xf6c832)
	case "mai_abeilles_6": // la cuillère à miel
		L(-20, 20, 6, -6, 3, 0xb87a3a)
		for i := 0; i < 3; i++ {
			E(10+float64(i)*3, -10-float64(i)*3, 8-float64(i), 5, 0xc88a4a)
			L(4+float64(i)*3, -10-float64(i)*3, 16+float64(i)*3, -10-float64(i)*3, 1, 0x9a6a3a)
		}
		G(0xf0a020, 12, -2, 16, -2, 15, 14, 13, 14)
		C(14, 16, 3, 0xf0a020)
	case "mai_abeilles_7": // la reine des abeilles
		bee(0, 4, 1, 0xf6c832)
		crown(-14, 9, gold)
	case "mai_piquenique_1": // la nappe à carreaux
		G(0xb8a8a0, -26, 0, 0, -15, 26, 0, 0, 15) // (le bord : blanc sur crème, sinon invisible)
		G(0xffffff, -24, 0, 0, -14, 24, 0, 0, 14)
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if (i+j)%2 == 0 {
					cx, cy := -18+float64(i)*6+float64(j)*6, -3+float64(j)*3.5-float64(i)*3.5
					G(0xd9342b, cx-3, cy, cx, cy-1.75, cx+3, cy, cx, cy+1.75)
				}
			}
		}
	case "mai_piquenique_2": // le panier en osier
		ring(dst, x, y-4*k, 14*k, 2.5*k, rgb(0x9a6a3a))
		RR(-20, -4, 40, 26, 5, 0xc8904a)
		L(-18, 4, 18, 4, 1.2, 0x9a6a3a)
		L(-18, 12, 18, 12, 1.2, 0x9a6a3a)
		R(-20, -6, 40, 5, 0xd9342b)
		R(-8, -6, 5, 5, 0xffffff)
		R(4, -6, 5, 5, 0xffffff)
	case "mai_piquenique_3": // le sandwich
		G(0xe8b870, -22, 8, 22, 8, 18, -6, -18, -6)
		G(0x5ab84a, -22, 6, 22, 6, 24, 2, -24, 2)
		G(0xe8786a, -20, 2, 20, 2, 20, -2, -20, -2)
		G(0xf6d860, -20, -2, 20, -2, 18, -4, -18, -4)
		G(0xf2c878, -18, -4, 18, -4, 14, -14, -14, -14)
		C(-6, -9, 1.2, 0xd8a050)
		C(6, -10, 1.2, 0xd8a050)
	case "mai_piquenique_4": // la limonade
		RR(-9, -10, 18, 34, 5, 0xc8e8f0)
		R(-5, -18, 10, 9, 0xc8e8f0)
		R(-6, -22, 12, 5, red)
		RR(-7, 0, 14, 14, 2, 0xf6e060)
		C(-3, 4, 1.5, 0xffffff)
		C(2, 9, 1.2, 0xffffff)
		E(-5, -4, 2, 6, 0xffffff)
	case "mai_piquenique_5": // le cerf-volant
		G(0xe8403a, 0, -24, 14, -6, 0, 10, -14, -6)
		G(0xf6c832, 0, -24, 14, -6, 0, -6)
		G(0x3a8ae0, 0, -6, -14, -6, 0, 10)
		L(0, 10, -6, 28, 1, 0x8a8a8a)
		G(0xe8403a, -4, 16, 0, 18, -4, 20)
		G(0x5ab84a, -6, 22, -2, 24, -6, 26)
	case "mai_piquenique_6": // la fourmi
		C(-14, -2, 7, 0x3a2418)
		C(-2, 2, 6, 0x3a2418)
		E(12, 4, 10, 8, 0x3a2418)
		for _, dx := range []float64{-6, -1, 4} {
			L(dx, 4, dx-6, 16, 1.5, 0x3a2418)
			L(dx, 4, dx+6, 16, 1.5, 0x3a2418)
		}
		L(-18, -7, -24, -16, 1.2, 0x3a2418)
		L(-14, -8, -16, -18, 1.2, 0x3a2418)
		C(-16, -4, 1.5, 0xffffff)
		RR(-4, -20, 10, 8, 2, 0xf2c878) // (elle emporte une miette)
	case "mai_piquenique_7": // la pastèque
		G(0x3a8a3a, -24, -4, 24, -4, 0, 22)
		G(0xf0f8e0, -21, -4, 21, -4, 0, 19)
		G(0xe8404a, -18, -4, 18, -4, 0, 16)
		for _, p := range [][2]float64{{-8, 0}, {0, 3}, {8, 0}, {-3, 8}, {4, 9}} {
			E(p[0], p[1], 1.2, 2, 0x2a2a2a)
		}
	case "mai_or_1": // le muguet d'or
		muguet(0, 0, 0xd8a82a)
	case "mai_or_2": // le cœur de maman d'or
		heart(0, -2, 20, 0xd8a82a)
		heart(0, -2, 14, 0xe8c050)
		E(-8, -8, 5, 3, 0xfff0a0)
	case "mai_or_3": // l'abeille d'or
		bee(0, 0, 1, 0xd8a82a)
	// ---- juin (27/12) : la fête des pères, la fête de la musique, les feux de la Saint-Jean, les mariages
	case "juin_papas_1": // la cravate
		tie(0x2b6cd6, 0xf6c832)
	case "juin_papas_2": // le mug « Super papa »
		RR(-16, -16, 28, 34, 4, 0xffffff)
		RR(-16, -16, 28, 34, 4, 0xc8c0b8)
		RR(-15, -15, 26, 32, 3, 0xffffff)
		ring(dst, x+14*k, y+1*k, 7*k, 3*k, rgb(0xc8c0b8))
		heart(-2, -2, 7, red)
		L(-11, 10, 7, 10, 2, blue)
		E(-2, -16, 12, 3, 0x7a4a24)
	case "juin_papas_3": // le barbecue
		E(0, -2, 22, 10, 0x2a2a2a)
		G(0x3a3a3a, -22, -2, 22, -2, 14, 14, -14, 14)
		for _, dx := range []float64{-12, -4, 4, 12} {
			L(dx, -8, dx, 2, 1, 0x8a8a8a)
		}
		E(-8, -6, 5, 2.5, 0xb85a3a)
		E(6, -5, 6, 2.5, 0xa84a2a)
		L(-12, 14, -16, 26, 2.5, 0x5a5a5a)
		L(12, 14, 16, 26, 2.5, 0x5a5a5a)
		C(-16, 26, 3, 0x2a2a2a)
		C(-6, -18, 3, 0xd8d8d8)
		C(4, -22, 4, 0xe8e8e8)
	case "juin_papas_4": // la canne à pêche
		L(-20, 24, 18, -22, 2.5, 0x8a5a33)
		L(18, -22, 22, 10, 1, 0x8a8a8a)
		C(-12, 14, 5, 0x5a5a5a)
		C(-12, 14, 2, 0xa8a8a8)
		C(22, 12, 4, red)
		C(22, 9, 3.5, 0xffffff)
		L(22, 16, 20, 22, 1.2, 0x8a8a8a)
	case "juin_papas_5": // la boîte à outils
		RR(-22, -4, 44, 26, 3, red)
		R(-22, 4, 44, 3, 0xa82418)
		ring(dst, x, y-6*k, 8*k, 2.5*k, rgb(0x8a8a8a))
		L(-10, -18, -4, -2, 3, 0x8a5a33) // le marteau
		R(-16, -22, 14, 6, 0x7a7a7a)
		L(10, -18, 14, -2, 2.5, 0xa8a8a8) // le tournevis
		RR(6, -24, 6, 9, 2, 0xf6c832)
		R(-4, 10, 8, 4, 0xc8c0b8)
	case "juin_papas_6": // les pantoufles
		for _, dx := range []float64{-11, 11} {
			E(dx, 4, 9, 18, 0x6a4a8a)
			E(dx, 10, 7, 11, 0x8a6aaa)
			E(dx, -6, 6, 6, 0xc8b0d8)
		}
	case "juin_papas_7": // la montre
		RR(-6, -26, 12, 52, 3, 0x8a5a33)
		C(0, 0, 15, 0xb8a060)
		C(0, 0, 12, 0xfffaf0)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			C(math.Cos(a)*9.5, math.Sin(a)*9.5, 0.9, 0x5a5a5a)
		}
		L(0, 0, 0, -8, 1.8, 0x2a2a2a)
		L(0, 0, 6, 2, 1.5, 0x2a2a2a)
		C(16, 0, 2.5, 0xb8a060)
	case "juin_musique_1": // la guitare
		guitar(0xd88a3a, 0x8a4a1a)
	case "juin_musique_2": // le tambour
		E(0, 12, 20, 7, 0xa82418)
		R(-20, -6, 40, 18, 0xd9342b)
		E(0, -6, 20, 7, 0xf6efe0)
		E(0, -6, 18, 5.5, 0xfffaf0)
		for i := 0; i < 5; i++ {
			xx := -16 + float64(i)*8
			L(xx, -2, xx+4, 12, 1.2, 0xf6c832)
		}
		L(-14, -26, -4, -10, 2, 0x8a5a33)
		L(16, -24, 6, -10, 2, 0x8a5a33)
		C(-14, -26, 3, 0xf6efe0)
		C(16, -24, 3, 0xf6efe0)
	case "juin_musique_3": // la trompette
		R(-22, -4, 30, 6, 0xd8a82a)
		G(0xd8a82a, 6, -2, 22, -14, 22, 12)
		E(22, -1, 3, 13, 0xb8860b)
		RR(-26, -6, 6, 10, 2, 0xd8a82a)
		for _, dx := range []float64{-10, -4, 2} {
			R(dx, -12, 3, 8, 0xd8a82a)
			C(dx+1.5, -13, 2.5, 0xe8c050)
		}
		E(-6, -3, 8, 1.2, 0xfff0a0)
	case "juin_musique_4": // le micro
		L(0, 4, 0, 26, 3, 0x3a3a3a)
		E(0, 26, 10, 3, 0x3a3a3a)
		C(0, -10, 12, 0x5a5a5a)
		C(0, -10, 10, 0x8a8a8a)
		for i := -2; i <= 2; i++ {
			L(float64(i)*4, -19, float64(i)*4, -1, 0.8, 0x5a5a5a)
		}
		R(-7, 0, 14, 6, 0x3a3a3a)
	case "juin_musique_5": // la note de musique
		note(0x2a2a2a)
	case "juin_musique_6": // l'accordéon
		RR(-26, -14, 12, 30, 3, 0xd9342b)
		RR(14, -14, 12, 30, 3, 0xd9342b)
		for i := 0; i < 6; i++ {
			xx := -14 + float64(i)*4.7
			G(0xf6efe0, xx, -12, xx+4.7, -14, xx+4.7, 16, xx, 14)
			L(xx, -12, xx, 14, 1, 0x8a8a8a)
		}
		for j := 0; j < 3; j++ {
			C(-20, -8+float64(j)*9, 2, 0xffffff)
			C(20, -8+float64(j)*9, 2, 0x2a2a2a)
		}
	case "juin_musique_7": // les maracas
		for _, m := range [][3]float64{{-10, 0, 0xe8403a}, {10, 4, 0x3aa84a}} {
			L(m[0], m[1]+6, m[0]+m[0]*0.3, m[1]+26, 3.5, 0x8a5a33)
			E(m[0], m[1]-6, 10, 13, uint32(m[2]))
			L(m[0]-9, m[1]-6, m[0]+9, m[1]-6, 2, 0xf6c832)
			C(m[0]-4, m[1]-12, 2, 0xffffff)
		}
	case "juin_stjean_1": // le feu de joie
		L(-20, 20, 16, 10, 4, 0x8a5a33)
		L(20, 20, -16, 10, 4, 0x7a4a24)
		G(0xe8403a, -16, 14, -10, -6, -4, 2, 0, -24, 6, 0, 12, -10, 16, 14)
		G(0xf6a020, -10, 14, -6, 0, 0, -12, 6, 2, 10, 14)
		G(0xf6e060, -5, 14, 0, 0, 5, 14)
		C(14, -20, 1.5, 0xf6a020)
		C(-12, -18, 1.2, 0xf6c832)
	case "juin_stjean_2": // la lanterne
		ring(dst, x, y-22*k, 5*k, 1.5*k, rgb(0x3a3a3a))
		G(0x3a3a3a, -10, -18, 10, -18, 14, -12, -14, -12)
		R(-12, -12, 24, 28, 0x3a3a3a)
		R(-9, -10, 18, 24, 0xfff0a0)
		E(0, 2, 3, 6, 0xf6a020)
		E(0, 4, 1.5, 3, 0xffffff)
		R(-14, 16, 28, 5, 0x3a3a3a)
	case "juin_stjean_3": // la luciole
		C(0, 0, 14, 0xfff6a0)
		E(-4, -8, 6, 8, 0xe8f4ff)
		E(4, -8, 6, 8, 0xe8f4ff)
		E(0, 2, 7, 11, 0x3a3a2a)
		C(0, 10, 6, 0xf6e040)
		C(0, -10, 5, 0x3a3a2a)
		L(-2, -14, -6, -20, 1, 0x3a3a2a)
		L(2, -14, 6, -20, 1, 0x3a3a2a)
	case "juin_stjean_4": // la couronne de fleurs
		ring(dst, x, y, 18*k, 4*k, rgb(0x5aa04a))
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			c := []uint32{0xe8403a, 0xf6c832, 0xf07aa8, 0xffffff}[i%4]
			C(math.Cos(a)*18, math.Sin(a)*18, 5, c)
			C(math.Cos(a)*18, math.Sin(a)*18, 1.8, 0xf6a020)
		}
		L(14, 14, 18, 26, 2, pink)
		L(18, 12, 24, 22, 2, 0xf6c832)
	case "juin_stjean_5": // le lampion
		L(0, -26, 0, -20, 1.2, 0x5a5a5a)
		R(-6, -20, 12, 4, 0x3a3a3a)
		E(0, 0, 16, 18, 0xf6a020)
		for _, dx := range []float64{-10, 0, 10} {
			E(dx, 0, 2, 17, 0xe88a10)
		}
		R(-6, 16, 12, 4, 0x3a3a3a)
		E(-6, -6, 3, 6, 0xffd070)
	case "juin_stjean_6": // l'étoile filante
		for i, c := range []uint32{0xf6e060, 0xf6c832, 0xf6a020} {
			L(4, -4+float64(i)*4, -24, 18+float64(i)*4, 3, c)
		}
		star5(10, -8, 14, 0xf6d030)
		star5(10, -8, 8, 0xfff0a0)
	case "juin_stjean_7": // la guimauve grillée
		L(-24, 24, 8, -8, 2, 0x8a5a33)
		RR(4, -22, 14, 18, 5, 0xe8c090)
		RR(6, -20, 10, 14, 4, 0xfff6ee)
		E(11, -20, 6, 3, 0xc88a4a)
	case "juin_mariages_1": // les alliances
		ring(dst, x-7*k, y+2*k, 12*k, 3.5*k, rgb(0xd8a82a))
		ring(dst, x+7*k, y+2*k, 12*k, 3.5*k, rgb(0xe8c050))
		C(7, -10, 3.5, 0xd8f0ff)
		C(6, -11, 1.2, 0xffffff)
	case "juin_mariages_2": // la pièce montée
		weddingCake(0, 0, 1)
	case "juin_mariages_3": // le bouquet de la mariée
		G(0x5aa04a, -6, 6, 6, 6, 2, 26, -2, 26)
		R(-6, 10, 12, 5, 0xffffff)
		for _, p := range [][2]float64{{-9, -6}, {9, -6}, {0, -14}, {0, -2}, {-5, -12}, {5, -12}} {
			C(p[0], p[1], 6, 0xfff6f6)
			C(p[0], p[1], 6, 0xd8c8c8)
			C(p[0], p[1], 5, 0xfffafa)
			C(p[0], p[1], 2, 0xf6a0b8)
		}
	case "juin_mariages_4": // le voile
		G(0xc8c8d0, -14, -18, 14, -18, 24, 26, -24, 26)
		G(0xfafaff, -12, -16, 12, -16, 22, 24, -22, 24)
		for _, dx := range []float64{-14, -4, 6, 16} {
			C(dx, 20, 2, 0xe8e8f0)
		}
		for i := 0; i < 5; i++ {
			C(-12+float64(i)*6, -18, 3.5, []uint32{0xf6a0b8, 0xffffff}[i%2])
		}
	case "juin_mariages_5": // le nœud papillon
		tieBow(0x2a2a2a, 0x4a4a4a)
	case "juin_mariages_6": // les dragées
		E(0, 14, 22, 8, 0xd8d0e0)
		E(0, 12, 20, 6, 0xf6f0fa)
		for _, d := range [][3]float64{{-10, 4, 0xf6c0d0}, {0, 0, 0xc0d8f6}, {10, 4, 0xfffaf0}, {-4, 8, 0xd8f0c0}, {6, -4, 0xf6c0d0}} {
			E(d[0], d[1], 6, 4.5, shade32(uint32(d[2]), 0.85))
			E(d[0], d[1]-0.5, 5.5, 4, uint32(d[2]))
			E(d[0]-2, d[1]-2, 1.5, 1, 0xffffff)
		}
	case "juin_mariages_7": // la voiture des mariés
		RR(-24, -2, 48, 14, 5, 0xffffff)
		RR(-24, -2, 48, 14, 5, 0xc8c8d0)
		RR(-23, -1, 46, 12, 4, 0xfafaff)
		G(0xc8c8d0, -12, -2, -6, -14, 10, -14, 16, -2)
		G(0xd8ecff, -9, -3, -5, -12, 1, -12, 1, -3)
		G(0xd8ecff, 4, -3, 4, -12, 8, -12, 13, -3)
		C(-14, 12, 6, 0x2a2a2a)
		C(14, 12, 6, 0x2a2a2a)
		C(-14, 12, 2.5, 0xa8a8a8)
		C(14, 12, 2.5, 0xa8a8a8)
		heart(0, 4, 4, pink)
		L(24, 6, 30, 16, 1, 0x8a8a8a)
		C(30, 18, 2.5, 0xd8d8d8)
	case "juin_or_1": // la cravate d'or
		tie(0xd8a82a, 0xfff0a0)
	case "juin_or_2": // la note d'or
		note(0xd8a82a)
	// ---- juillet (27/12) : le 14 juillet, le 4 juillet, le Tour de France, la plage
	case "juil_france_1": // le drapeau français
		flagFR(0, 0, 1)
	case "juil_france_2": // la Patrouille de France (trois avions et leurs fumées)
		for i, c := range []uint32{0x2b4ca8, 0xffffff, 0xd9342b} {
			yy := -10 + float64(i)*10
			L(-26, yy+4, -2, yy, 4, c)
			if c == 0xffffff {
				L(-26, yy+4, -2, yy, 1, 0xd8d8d8)
			}
			jet(6, yy-2)
		}
	case "juil_france_3": // le soldat du défilé
		R(-7, 4, 14, 18, 0x2b3c6a)
		L(-4, 22, -4, 28, 3, 0x2a2a2a)
		L(4, 22, 4, 28, 3, 0x2a2a2a)
		C(0, -4, 7, 0xf2c8a0)
		R(-8, -16, 16, 8, 0x2b3c6a) // le képi
		R(-8, -10, 16, 2, 0xd9342b)
		R(-9, -9, 18, 2, 0x2a2a2a)
		L(7, 6, 12, 18, 2, 0x2b3c6a)
		L(-7, 6, -10, -6, 2, 0x2b3c6a)
		R(-3, 6, 6, 2, 0xf6c832)
	case "juil_france_4": // le cheval de la Garde républicaine
		E(0, 6, 18, 9, 0x6a3a1a)
		G(0x6a3a1a, -14, 2, -22, -16, -14, -18, -8, 0)
		E(-20, -16, 6, 4, 0x6a3a1a)
		for _, dx := range []float64{-12, -6, 6, 12} {
			L(dx, 12, dx, 26, 3, 0x6a3a1a)
		}
		L(18, 4, 24, 14, 3, 0x3a1a0a)
		R(-6, -2, 12, 10, 0xd9342b) // la selle
		C(0, -12, 4, 0xf2c8a0)      // le cavalier
		R(-3, -8, 6, 8, 0x2b3c6a)
		G(0xd8a82a, -4, -16, 4, -16, 0, -24)
		L(0, -24, 2, -30, 1.5, 0xd9342b)
	case "juil_france_5": // le bouquet final
		firework(-12, -6, 10, 0x2b6cd6)
		firework(10, -10, 12, 0xd9342b)
		firework(0, 10, 9, 0xf6c832)
	case "juil_france_6": // le bal des pompiers
		R(-12, -2, 24, 22, 0xd9342b)
		C(0, -10, 7, 0xf2c8a0)
		G(0xd8a82a, -9, -14, 9, -14, 6, -22, -6, -22) // le casque
		R(-10, -15, 20, 3, 0xb8860b)
		note8(16, -14, 0x2a2a2a)
		note8(-18, -8, 0x2a2a2a)
	case "juil_france_7": // la cocarde
		C(0, 0, 18, 0xd9342b)
		C(0, 0, 12, 0xffffff)
		C(0, 0, 6, 0x2b4ca8)
		G(0x2b4ca8, -6, 14, -12, 28, -2, 24)
		G(0xd9342b, 6, 14, 12, 28, 2, 24)
	case "juil_usa_1": // le drapeau américain
		flagUS(0, 0, 1)
	case "juil_usa_2": // la majorette
		G(0xd9342b, -10, 18, 10, 18, 6, 2, -6, 2)
		R(-6, -6, 12, 9, 0x2b4ca8)
		C(0, -12, 6, 0xf2c8a0)
		R(-6, -24, 12, 10, 0xffffff)
		R(-6, -24, 12, 10, 0xd8d8d8)
		R(-5, -23, 10, 8, 0xffffff)
		L(-2, -24, 0, -30, 1.5, 0xd9342b)
		L(-3, 18, -3, 26, 2, 0xf2c8a0)
		L(3, 18, 3, 26, 2, 0xf2c8a0)
		L(6, -2, 18, -20, 1.8, 0xc8c8c8) // le bâton
		C(18, -20, 2.5, 0xffffff)
		C(6, -2, 2.5, 0xffffff)
	case "juil_usa_3": // le char de la parade
		RR(-24, -4, 48, 16, 4, 0x2b4ca8)
		for i := 0; i < 6; i++ {
			C(-20+float64(i)*8, 12, 4, []uint32{0xd9342b, 0xffffff}[i%2])
		}
		C(-14, 16, 5, 0x2a2a2a)
		C(14, 16, 5, 0x2a2a2a)
		L(-14, -4, -14, -24, 1.5, 0x8a8a8a)
		flagUS(-4, -18, 0.45)
		star5(12, -12, 8, 0xf6c832)
	case "juil_usa_4": // la fusée d'artifice
		L(0, 10, -4, 28, 1.5, 0x8a5a33)
		R(-5, -12, 10, 22, 0xd9342b)
		R(-5, -6, 10, 4, 0xffffff)
		R(-5, 2, 10, 4, 0x2b4ca8)
		G(0xf6c832, -6, -12, 6, -12, 0, -24)
		G(0xf6a020, -3, 10, 3, 10, 0, 18)
	case "juil_usa_5": // le hot-dog
		E(0, 4, 24, 9, 0xe0a050)
		E(0, 0, 24, 6, 0xb84a2a)
		E(0, -2, 22, 4, 0xc85a3a)
		for i := 0; i < 6; i++ {
			xx := -15 + float64(i)*6
			L(xx, -4, xx+3, -1, 2, 0xf6c832)
		}
		E(0, 8, 23, 5, 0xe8b060)
	case "juil_usa_6": // la tarte aux pommes
		E(0, 8, 24, 10, 0xb8702a)
		E(0, 4, 22, 9, 0xe0a050)
		for i := -2; i <= 2; i++ { // le croisillon
			L(float64(i)*8-6, -4, float64(i)*8+6, 12, 2, 0xc88a3a)
			L(float64(i)*8+6, -4, float64(i)*8-6, 12, 2, 0xc88a3a)
		}
		E(-8, 0, 3, 1.5, 0xfff0c0)
	case "juil_usa_7": // le chapeau de l'oncle Sam
		E(0, 16, 22, 6, 0x2b4ca8)
		R(-12, -18, 24, 34, 0xffffff)
		R(-12, -18, 24, 34, 0xd8d8d8)
		R(-11, -17, 22, 32, 0xffffff)
		for _, dx := range []float64{-7, 1} {
			R(dx, -17, 5, 32, 0xd9342b)
		}
		R(-12, 6, 24, 7, 0x2b4ca8)
		star5(0, 9.5, 3.5, 0xffffff)
		E(0, -18, 12, 3, 0xe8e8e8)
	case "juil_tour_1": // le vélo
		bike(0x2b6cd6)
	case "juil_tour_2", "juil_tour_3", "juil_tour_4": // les maillots
		c := map[string]uint32{"juil_tour_2": 0xf6d030, "juil_tour_3": 0xffffff, "juil_tour_4": 0x3aa84a}[id]
		G(shade32(c, 0.7), -12, -18, 12, -18, 26, -8, 20, 2, 14, -2, 14, 24, -14, 24, -14, -2, -20, 2, -26, -8)
		G(c, -11, -16, 11, -16, 24, -8, 20, 0, 12, -4, 12, 22, -12, 22, -12, -4, -20, 0, -24, -8)
		E(0, -16, 6, 3, shade32(c, 0.7))
		if id == "juil_tour_3" { // à pois rouges
			for _, p := range [][2]float64{{-6, -6}, {5, -8}, {0, 2}, {-7, 10}, {6, 8}, {-2, 17}, {17, -6}, {-17, -6}} {
				C(p[0], p[1], 2.6, 0xd9342b)
			}
		}
	case "juil_tour_5": // le casque
		E(0, 4, 20, 14, 0x2a2a2a)
		E(0, 0, 20, 14, 0xd9342b)
		for _, dx := range []float64{-8, 0, 8} {
			E(dx, -4, 3, 8, 0x5a1a1a)
		}
		R(-20, 4, 40, 4, 0x2a2a2a)
		L(-12, 8, -8, 20, 1.5, 0x2a2a2a)
		L(12, 8, 8, 20, 1.5, 0x2a2a2a)
		E(-8, -8, 4, 2, 0xf6a0a0)
	case "juil_tour_6": // la gourde
		RR(-9, -14, 18, 36, 6, 0x3a8ae0)
		R(-4, -22, 8, 8, 0x2a2a2a)
		R(-2, -26, 4, 4, 0x5a5a5a)
		R(-9, -2, 18, 8, 0xffffff)
		E(-4, -8, 2, 5, 0xa8d0ff)
	case "juil_tour_7": // le bouquet du vainqueur
		G(0x5aa04a, -6, 4, 6, 4, 2, 26, -2, 26)
		R(-6, 8, 12, 5, 0xf6d030)
		for _, p := range [][3]float64{{-9, -6, 0xf6d030}, {9, -6, 0xffffff}, {0, -14, 0xf6d030}, {0, -2, 0xe8403a}, {-6, -14, 0xffffff}, {6, -14, 0xe8403a}} {
			C(p[0], p[1], 5.5, shade32(uint32(p[2]), 0.75))
			C(p[0], p[1], 4.5, uint32(p[2]))
		}
	case "juil_plage_1": // le seau et la pelle
		G(0xd9342b, -14, -8, 8, -8, 4, 18, -10, 18)
		R(-15, -10, 24, 4, 0xe8483a)
		ring(dst, x-3*k, y-10*k, 10*k, 1.5*k, rgb(0x8a8a8a))
		L(10, -20, 18, 10, 2.5, 0xf6c832)
		G(0xf6c832, 14, 6, 24, 6, 22, 22, 16, 22)
	case "juil_plage_2": // le château de sable
		sandC := uint32(0xe8c880)
		R(-20, 2, 40, 20, sandC)
		R(-20, -12, 10, 14, sandC)
		R(10, -12, 10, 14, sandC)
		R(-6, -18, 12, 20, sandC)
		for _, xx := range []float64{-20, -14, 10, 16, -6, 0} {
			yy := -16.0
			if xx == -6 || xx == 0 {
				yy = -22
			}
			R(xx, yy, 4, 4, sandC)
		}
		RR(-4, 10, 8, 12, 4, 0xc8a060)
		L(0, -22, 0, -32, 1.2, 0x8a5a33)
		G(0xd9342b, 0, -32, 8, -29, 0, -26)
	case "juil_plage_3": // le parasol
		parasol(0, 0, 1)
	case "juil_plage_4": // le coquillage
		G(0xf0b8a0, -18, 14, -22, -2, -12, -16, 0, -20, 12, -16, 22, -2, 18, 14)
		for i := -3; i <= 3; i++ {
			L(0, 14, float64(i)*6, -14+math.Abs(float64(i))*2, 1.2, 0xd8907a)
		}
		G(0xe0a088, -6, 14, 6, 14, 4, 20, -4, 20)
	case "juil_plage_5": // l'étoile de mer
		star5(0, 2, 22, 0xe8703a)
		star5(0, 2, 18, 0xf6904a)
		for _, p := range [][2]float64{{0, -8}, {-8, 0}, {8, 0}, {-5, 9}, {5, 9}} {
			C(p[0], p[1], 1.5, 0xfff0c0)
		}
	case "juil_plage_6": // la bouée
		ring(dst, x, y, 16*k, 8*k, rgb(0xd9342b))
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			C(math.Cos(a)*16, math.Sin(a)*16, 5, 0xffffff)
		}
	case "juil_plage_7": // les lunettes de soleil
		E(-11, 2, 10, 8, 0x2a2a2a)
		E(11, 2, 10, 8, 0x2a2a2a)
		E(-13, 0, 3, 2, 0x6a6a8a)
		E(9, 0, 3, 2, 0x6a6a8a)
		L(-2, 0, 2, 0, 2, 0x2a2a2a)
		L(-21, 0, -26, -6, 2, 0x2a2a2a)
		L(21, 0, 26, -6, 2, 0x2a2a2a)
	case "juil_or_1": // le coq d'or
		E(2, 6, 14, 11, 0xd8a82a)
		C(-10, -8, 8, 0xd8a82a)
		G(0xb8860b, -14, -16, -10, -22, -6, -16, -2, -20, -2, -12)
		G(0xb8860b, -18, -8, -24, -6, -18, -4)
		G(0xe8c050, 14, 2, 26, -16, 20, -2, 28, -6, 18, 10)
		C(-11, -9, 1.5, 0x6a4a10)
		L(-2, 16, -4, 26, 2, 0xb8860b)
		L(6, 16, 8, 26, 2, 0xb8860b)
	case "juil_or_2": // l'étoile d'or
		star5(0, 2, 24, 0xb8860b)
		star5(0, 2, 20, 0xd8a82a)
		E(-6, -4, 4, 2, 0xfff0a0)
	case "juil_or_3": // le vélo d'or
		bike(0xd8a82a)
	// ---- août (27/12) : le camping, la nuit des étoiles, le voyage, le bord de mer
	case "aout_camping_1": // la tente
		tent(0, 0, 1, 0x3aa84a)
	case "aout_camping_2": // le sac de couchage
		RR(-12, -22, 24, 46, 10, 0x2b6cd6)
		RR(-10, -20, 20, 14, 7, 0x8ab8f0)
		L(10, -6, 10, 22, 1.5, 0xf6c832)
		for i := 0; i < 4; i++ {
			L(-10, 2+float64(i)*6, 10, 2+float64(i)*6, 1, 0x1a4ca6)
		}
	case "aout_camping_3": // la lampe de poche
		G(0xfff6a0, 12, -6, 30, -18, 30, 18, 12, 6)
		RR(-22, -6, 26, 12, 4, 0x3a3a3a)
		G(0x5a5a5a, 2, -8, 14, -10, 14, 10, 2, 8)
		C(14, 0, 4, 0xfff0a0)
		R(-14, -8, 6, 3, 0xd9342b)
	case "aout_camping_4": // la boussole
		compass(0xd8d0c0, 0x9a9a8a)
	case "aout_camping_5": // le sac à dos
		RR(-14, -16, 28, 38, 8, 0xe8703a)
		RR(-12, 4, 24, 14, 4, 0xd85a2a)
		RR(-10, -22, 20, 10, 5, 0xd85a2a)
		R(-1, -14, 2, 18, 0x8a3a1a)
		E(-12, 22, 6, 3, 0x5a5a5a)
		R(-4, 9, 8, 3, 0xf6c832)
	case "aout_camping_6": // le réchaud
		R(-16, 6, 32, 16, 0x5a6a7a)
		R(-14, 22, 4, 4, 0x3a3a3a)
		R(10, 22, 4, 4, 0x3a3a3a)
		G(0x3a8ae0, -6, 6, 6, 6, 0, -2)
		G(0xf6a020, -3, 6, 3, 6, 0, 1)
		RR(-14, -12, 28, 12, 3, 0x8a8a8a)
		L(14, -8, 24, -12, 2.5, 0x3a3a3a)
		C(-4, -18, 2.5, 0xe8e8e8)
		C(3, -22, 3, 0xf0f0f0)
	case "aout_camping_7": // la caravane
		RR(-24, -14, 40, 26, 8, 0xffffff)
		RR(-24, -14, 40, 26, 8, 0xc8c0b8)
		RR(-23, -13, 38, 24, 7, 0xfffaf0)
		R(-23, 2, 38, 5, 0x5ab0c8)
		RR(-16, -8, 12, 8, 2, 0xa8d8f0)
		RR(2, -8, 8, 16, 1, 0xe8b070)
		C(-6, 14, 5, 0x2a2a2a)
		C(-6, 14, 2, 0xa8a8a8)
		L(16, 8, 26, 10, 2, 0x5a5a5a)
	case "aout_etoiles_1": // le télescope
		telescope(0, 0, 1)
	case "aout_etoiles_2": // la lune
		crescent(0xd8c070, 22)
		crescent(0xf6e6a0, 20)
		C(-12, 4, 2.5, 0xe8d080)
		C(-8, -8, 1.8, 0xe8d080)
	case "aout_etoiles_3": // la constellation (la Grande Ourse)
		R(-26, -22, 52, 44, 0x1a2a4a)
		pts := [][2]float64{{-20, -8}, {-10, -12}, {0, -8}, {8, -2}, {10, 10}, {22, 12}, {22, 0}}
		for i := 0; i+1 < len(pts); i++ {
			L(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], 0.8, 0x8aa0d0)
		}
		L(8, -2, 22, 0, 0.8, 0x8aa0d0)
		for _, p := range pts {
			star5(p[0], p[1], 3.2, 0xfff6c0)
		}
	case "aout_etoiles_4": // la planète
		C(0, 0, 14, 0xe0a050)
		E(0, -4, 13, 3, 0xd08a3a)
		E(0, 5, 12, 2.5, 0xd08a3a)
		ring(dst, x, y, 24*k, 2*k, rgb(0xc8a878))
		E(-5, -6, 4, 2, 0xf6d090)
	case "aout_etoiles_5": // la comète
		G(0x9ad0f6, 8, -10, -26, 18, 14, 2)
		G(0xd0ecff, 8, -8, -18, 12, 12, 0)
		C(10, -6, 7, 0xffffff)
		C(10, -6, 7, 0xb8d8f0)
		C(10, -6, 5, 0xffffff)
	case "aout_etoiles_6": // la chouette
		E(0, 4, 15, 18, 0x8a6a4a)
		E(0, 8, 9, 11, 0xd8c0a0)
		G(0x8a6a4a, -14, -10, -10, -22, -4, -12)
		G(0x8a6a4a, 14, -10, 10, -22, 4, -12)
		for _, dx := range []float64{-6, 6} {
			C(dx, -6, 6, 0xffffff)
			C(dx, -6, 3.5, 0xf6a020)
			C(dx, -6, 2, 0x2a2a2a)
		}
		G(0xe8a020, -2, 0, 2, 0, 0, 4)
		L(-6, 22, -6, 26, 1.5, 0xe8a020)
		L(6, 22, 6, 26, 1.5, 0xe8a020)
	case "aout_etoiles_7": // la fusée
		G(0xd9342b, -10, 10, -16, 22, -6, 18)
		G(0xd9342b, 10, 10, 16, 22, 6, 18)
		RR(-8, -14, 16, 32, 6, 0xe8e8f0)
		G(0xd9342b, -8, -10, 8, -10, 0, -26)
		C(0, -2, 4.5, 0x5a6a7a)
		C(0, -2, 3, 0x8ad0f6)
		G(0xf6a020, -5, 18, 5, 18, 0, 28)
		G(0xf6e060, -3, 18, 3, 18, 0, 24)
	case "aout_voyage_1": // la valise
		suitcase(0, 4, 1, 0xc8603a)
	case "aout_voyage_2": // le passeport
		RR(-14, -20, 28, 40, 3, 0x7a1a2a)
		C(0, -2, 7, 0xd8a82a)
		C(0, -2, 5, 0x7a1a2a)
		L(-5, -2, 5, -2, 1, 0xd8a82a)
		L(0, -7, 0, 3, 1, 0xd8a82a)
		R(-8, 10, 16, 2, 0xd8a82a)
		R(-6, -14, 12, 2, 0xd8a82a)
	case "aout_voyage_3": // la carte postale
		R(-24, -16, 48, 32, 0xd8d0c0)
		R(-23, -15, 46, 30, 0xfffaf0)
		R(-21, -13, 22, 26, 0x8ad0f0)
		R(-21, 4, 22, 9, 0xe8c880)
		C(-6, -6, 4, 0xf6c832)
		L(4, -12, 4, 12, 0.8, 0xc8c0b0)
		R(12, -12, 8, 9, 0xd9342b)
		for i := 0; i < 3; i++ {
			L(7, -1+float64(i)*5, 20, -1+float64(i)*5, 0.8, 0x9a9a9a)
		}
	case "aout_voyage_4": // l'appareil photo
		RR(-22, -10, 44, 28, 4, 0x3a3a3a)
		R(-10, -16, 14, 7, 0x3a3a3a)
		C(0, 4, 10, 0x8a8a8a)
		C(0, 4, 7, 0x2a3a4a)
		C(-2, 2, 2, 0x8ab0d0)
		R(12, -7, 6, 4, 0xf6c832)
		R(-22, -2, 44, 3, 0x5a5a5a)
	case "aout_voyage_5": // l'avion
		G(0xe8e8f0, -24, 2, 18, -2, 26, 0, 18, 4, -24, 6)
		G(0xc8d0e0, -2, 2, 10, 2, -8, 20)
		G(0xc8d0e0, -2, 0, 10, 0, -8, -16)
		G(0xd9342b, -24, 2, -18, 2, -24, -10)
		for i := 0; i < 5; i++ {
			C(-12+float64(i)*5, 2, 1.2, 0x3a8ae0)
		}
	case "aout_voyage_6": // le globe
		L(0, 18, 0, 24, 2.5, 0x8a5a33)
		E(0, 25, 10, 3, 0x8a5a33)
		C(0, -2, 18, 0x3a8ae0)
		G(0x5ab84a, -12, -12, -2, -16, 2, -8, -6, 0, -12, -4)
		G(0x5ab84a, 4, -2, 14, -6, 14, 6, 6, 10)
		G(0x5ab84a, -10, 6, -4, 8, -6, 14)
		ring(dst, x-4*k, y-2*k, 21*k, 1.5*k, rgb(0xb8a060))
	case "aout_voyage_7": // le billet de train
		RR(-24, -12, 48, 24, 3, 0xf6e0a0)
		L(10, -12, 10, 12, 1, 0xc8a860)
		R(-20, -8, 26, 5, 0xd9342b)
		for i := 0; i < 2; i++ {
			L(-20, 2+float64(i)*5, 4, 2+float64(i)*5, 1, 0x8a7a5a)
		}
		RR(14, -6, 8, 12, 2, 0x3a8ae0)
	case "aout_mer_1": // le voilier
		G(0x8a5a33, -20, 10, 20, 10, 14, 20, -14, 20)
		L(0, 10, 0, -24, 2, 0x5a3a1a)
		G(0xffffff, 2, -22, 2, 6, 18, 6)
		G(0xd8d0c0, 2, -22, 2, 6, 3, 6)
		G(0xd9342b, -2, -18, -2, 6, -16, 6)
		G(0x3a8ae0, -24, 20, 24, 20, 24, 24, -24, 24)
	case "aout_mer_2": // le phare
		lighthouse(0, 0, 1)
	case "aout_mer_3": // la mouette
		E(0, 4, 14, 8, 0xffffff)
		E(0, 4, 14, 8, 0xc8c8c8)
		E(0, 3, 13, 7, 0xffffff)
		G(0x8a9aa8, -6, 0, 10, 0, 22, -14, 6, -6)
		C(-12, -2, 6, 0xffffff)
		C(-12, -2, 6, 0xc8c8c8)
		C(-12, -2, 5, 0xffffff)
		G(0xf6c832, -17, -2, -26, 0, -17, 1)
		C(-13, -4, 1.3, 0x2a2a2a)
		G(0x8a9aa8, 12, 4, 22, 2, 22, 8)
	case "aout_mer_4": // l'ancre
		anchor(0x3a4a5a)
	case "aout_mer_5": // le crabe
		E(0, 4, 16, 11, 0xe8483a)
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 3; i++ {
				L(s*12, 6+float64(i)*3, s*22, 12+float64(i)*4, 1.8, 0xd03a2a)
			}
			L(s*12, -2, s*18, -12, 2.2, 0xd03a2a)
			C(s*20, -16, 5, 0xe8483a)
			G(0xfff8ea, s*20, -16, s*26, -20, s*24, -12)
			L(s*4, -6, s*6, -12, 1.2, 0xd03a2a)
			C(s*6, -13, 2, 0x2a2a2a)
		}
	case "aout_mer_6": // le bateau de pêche
		G(0x3a6ab8, -22, 4, 22, 4, 16, 16, -18, 16)
		R(-22, 2, 44, 3, 0xffffff)
		R(-4, -10, 14, 12, 0xffffff)
		R(-4, -10, 14, 12, 0xc8c8c8)
		R(-3, -9, 12, 10, 0xffffff)
		R(0, -7, 6, 4, 0x8ad0f0)
		R(-2, -14, 10, 4, 0xd9342b)
		L(-14, 4, -20, -18, 1.5, 0x5a3a1a)
		L(-20, -18, -26, 4, 0.8, 0x8a8a8a)
		G(0x3a8ae0, -26, 16, 26, 16, 26, 20, -26, 20)
	case "aout_mer_7": // la longue-vue
		L(-20, 14, 18, -12, 7, 0xb8860b)
		L(-20, 14, -6, 4, 9, 0x8a5a33)
		L(6, -4, 18, -12, 5, 0xd8a82a)
		C(19, -13, 3, 0x8ad0f0)
	case "aout_or_1": // la boussole d'or
		compass(0xd8a82a, 0xb8860b)
	case "aout_or_2": // la lune d'or
		crescent(0xb8860b, 22)
		crescent(0xd8a82a, 20)
		C(-12, 4, 2.5, 0xb8860b)
		E(-12, -8, 2, 4, 0xfff0a0)
	case "aout_or_3": // l'ancre d'or
		anchor(0xd8a82a)
	// ---- septembre (28/12) : la rentrée, les vendanges, les champignons et la forêt, la brocante
	case "sept_rentree_1": // le cartable
		RR(-20, -12, 40, 32, 5, 0xc8502a)
		RR(-20, -14, 40, 14, 5, 0xa83a1a)
		R(-6, -2, 12, 6, 0xd8a82a)
		L(-10, -14, -10, -22, 2, 0x8a3a1a)
		L(10, -14, 10, -22, 2, 0x8a3a1a)
		L(-10, -22, 10, -22, 2, 0x8a3a1a)
	case "sept_rentree_2": // la trousse
		RR(-24, -8, 48, 18, 8, 0x5a6ad8)
		L(-18, -6, 18, -6, 2, 0xc8c8c8)
		C(20, -6, 2.5, 0xd8d8d8)
		L(-24, 2, 24, 2, 0.8, 0x3a4ab8)
		pencil(-12, -16, 0xf6c832, 0.5)
	case "sept_rentree_3": // les crayons de couleur
		for i, c := range []uint32{0xd9342b, 0xf6a020, 0xf6d030, 0x3aa84a, 0x2b6cd6, 0x8a3ab8} {
			xx := -15 + float64(i)*6
			R(xx-2.5, -12, 5, 30, c)
			G(0xf0d8b0, xx-2.5, -12, xx+2.5, -12, xx, -20)
			G(c, xx-1, -17, xx+1, -17, xx, -20)
		}
	case "sept_rentree_4": // le cahier
		R(-16, -22, 32, 44, 0x3a8ae0)
		R(-14, -20, 28, 40, 0x5aa0f0)
		for i := 0; i < 5; i++ {
			C(-16, -16+float64(i)*8, 2, 0xc8c8c8)
		}
		R(-8, -10, 16, 10, 0xffffff)
		L(-6, -6, 6, -6, 0.8, 0x9a9a9a)
		L(-6, -3, 4, -3, 0.8, 0x9a9a9a)
	case "sept_rentree_5": // la règle
		G(0xf6d060, -26, 4, 22, -14, 26, -4, -22, 14)
		for i := 0; i < 9; i++ {
			t := float64(i) / 8
			xx, yy := -24+46*t, 6-18*t
			l := 3.0
			if i%2 == 0 {
				l = 5
			}
			L(xx, yy, xx+l*0.35, yy+l*0.93, 1, 0x8a6a20)
		}
	case "sept_rentree_6": // le taille-crayon
		RR(-12, -10, 24, 22, 3, 0xc8c8d0)
		RR(-12, -10, 24, 22, 3, 0x9a9aa8)
		RR(-11, -9, 22, 20, 3, 0xd8d8e0)
		C(-2, 1, 5, 0x5a5a6a)
		R(4, -8, 6, 18, 0x8a8a98)
		pencil(-24, 1, 0x2b6cd6, 0.6)
	case "sept_rentree_7": // l'ardoise
		R(-22, -18, 44, 34, 0xa8743a)
		R(-18, -14, 36, 26, 0x2a3a3a)
		L(-12, -6, -4, 4, 1.5, 0xe8e8e8)
		L(-4, -6, -12, 4, 1.5, 0xe8e8e8)
		L(2, -2, 12, -2, 1.5, 0xe8e8e8)
		L(7, -7, 7, 3, 1.5, 0xe8e8e8)
		R(10, 18, 10, 3, 0xf6f6f6)
	case "sept_vendanges_1": // la grappe de raisin
		grapes(0, 4, 1, 0x7a3a9a)
	case "sept_vendanges_2": // la hotte du vendangeur
		G(0x9a6a3a, -14, -16, 14, -16, 10, 22, -10, 22)
		for i := 0; i < 5; i++ {
			yy := -12 + float64(i)*8
			L(-13+float64(i)*0.8, yy, 13-float64(i)*0.8, yy, 1, 0x7a4a1a)
		}
		for _, p := range [][2]float64{{-8, -18}, {0, -20}, {8, -18}, {-4, -22}, {4, -22}} {
			C(p[0], p[1], 4, 0x7a3a9a)
		}
		L(-14, -14, -20, 10, 2, 0x5a3a1a)
	case "sept_vendanges_3": // le sécateur
		L(-4, 0, -20, 20, 4, 0xd9342b)
		L(4, 0, 20, 20, 4, 0xd9342b)
		G(0xb8b8c8, -4, 0, 0, -26, 4, -24, 2, 0)
		G(0x9a9aa8, 4, 0, 0, -26, -4, -22, -2, 0)
		C(0, 0, 3, 0x5a5a5a)
	case "sept_vendanges_4": // le tonneau
		barrel(0, 0, 1)
	case "sept_vendanges_5": // le pressoir
		R(-18, 0, 36, 20, 0x9a6a3a)
		for i := 0; i < 6; i++ {
			L(-15+float64(i)*6, 0, -15+float64(i)*6, 20, 1, 0x6a4a1a)
		}
		R(-22, 18, 44, 4, 0x5a3a1a)
		L(0, 0, 0, -22, 3, 0x5a5a5a)
		L(-14, -18, 14, -18, 3, 0x3a3a3a)
		C(0, -18, 3, 0x5a5a5a)
		C(-6, -2, 3, 0x7a3a9a)
		C(4, -2, 3, 0x7a3a9a)
	case "sept_vendanges_6": // la bouteille de vin
		RR(-8, -6, 16, 30, 4, 0x2a5a2a)
		R(-3, -22, 6, 18, 0x2a5a2a)
		R(-3.5, -26, 7, 5, 0x8a2a3a)
		R(-7, 4, 14, 12, 0xf6efe0)
		R(-7, 4, 14, 12, 0xd8d0c0)
		R(-6, 5, 12, 10, 0xfaf4e8)
		R(-4, 8, 8, 2, 0x8a2a3a)
		E(-4, 0, 1.5, 5, 0x5a8a5a)
	case "sept_vendanges_7": // le tire-bouchon
		L(-16, -18, 16, -18, 5, 0x8a5a33)
		L(0, -18, 0, -8, 2.5, 0x8a8a98)
		for i := 0; i < 4; i++ {
			yy := -8 + float64(i)*7
			L(-5, yy, 5, yy+3.5, 2, 0x9a9aa8)
			L(5, yy+3.5, -5, yy+7, 2, 0x9a9aa8)
		}
	case "sept_foret_1": // le cèpe
		mushroom(0, 0, 1, 0x8a5a2a, 0xf0e0c0, false)
	case "sept_foret_2": // la girolle
		G(0xf6b030, -4, 22, 4, 22, 6, 0, -6, 0)
		G(0xf6a020, -20, -8, -6, 2, 6, 2, 20, -8, 12, -14, -12, -14)
		E(0, -12, 16, 4, 0xf8c050)
		L(-2, 2, -4, 18, 0.8, 0xd88a20)
		L(2, 2, 3, 18, 0.8, 0xd88a20)
	case "sept_foret_3": // l'amanite (rouge à pois blancs)
		mushroom(0, 0, 1, 0xd9342b, 0xf6f0e0, true)
	case "sept_foret_4": // le hérisson
		for i := 0; i < 11; i++ {
			a := math.Pi + float64(i)*math.Pi/10
			L(4+math.Cos(a)*10, 4+math.Sin(a)*8, 4+math.Cos(a)*22, 4+math.Sin(a)*17, 3, 0x5a3a1a)
		}
		E(4, 6, 18, 12, 0x6a4a2a)
		G(0xd8b890, -14, 2, -26, 10, -12, 14)
		C(-25, 10, 2, 0x2a2a2a)
		C(-16, 6, 1.6, 0x2a2a2a)
		L(-6, 16, -6, 20, 2, 0x3a2a1a)
		L(10, 16, 10, 20, 2, 0x3a2a1a)
	case "sept_foret_5": // l'écureuil
		E(14, -6, 10, 18, 0xc8602a)
		E(14, -6, 6, 13, 0xd8783a)
		E(-2, 8, 10, 12, 0xc8602a)
		C(-8, -8, 8, 0xc8602a)
		G(0xc8602a, -12, -14, -10, -22, -6, -14)
		C(-11, -9, 1.6, 0x2a2a2a)
		E(-4, 8, 5, 8, 0xf0d0a0)
		gland(-10, 4, 0.5)
	case "sept_foret_6": // le gland
		gland(0, 0, 1)
	case "sept_foret_7": // la feuille de chêne
		oak(0, 0, 1, 0xc88a2a)
	case "sept_brocante_1": // le phonographe
		R(-18, 8, 36, 14, 0x8a5a33)
		R(-18, 8, 36, 3, 0xa8703a)
		E(-4, 8, 12, 3, 0x2a2a2a)
		L(8, 8, 8, -6, 2, 0xb8860b)
		G(0xd8a82a, 8, -4, 4, -8, 10, -28, 28, -18)
		G(0xf0c850, 10, -8, 12, -24, 24, -16)
		R(6, 10, 4, 3, 0xb8860b)
	case "sept_brocante_2": // la poupée ancienne
		G(0x8a3a5a, -14, 22, 14, 22, 8, -2, -8, -2)
		G(0xf6efe0, -12, 22, 12, 22, 11, 18, -11, 18)
		R(-6, -6, 12, 6, 0x8a3a5a)
		C(0, -14, 8, 0xf6dcc8)
		G(0xe8c050, -9, -16, -8, -24, 8, -24, 9, -16, 10, -6, 6, -12, -6, -12, -10, -6)
		C(-3, -14, 1.3, 0x3a5a9a)
		C(3, -14, 1.3, 0x3a5a9a)
		E(0, -10, 2, 1, 0xd8606a)
		C(-5, -11, 1.5, 0xf6b0b0)
		C(5, -11, 1.5, 0xf6b0b0)
	case "sept_brocante_3": // le vieux réveil
		C(-12, -16, 6, 0xb8860b)
		C(12, -16, 6, 0xb8860b)
		C(0, 2, 18, 0xb8860b)
		C(0, 2, 15, 0xfff8e8)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			C(math.Cos(a)*12, 2+math.Sin(a)*12, 0.9, 0x5a5a5a)
		}
		L(0, 2, 0, -8, 1.6, 0x2a2a2a)
		L(0, 2, 7, 5, 1.6, 0x2a2a2a)
		L(-10, 18, -14, 24, 2.5, 0x8a6a10)
		L(10, 18, 14, 24, 2.5, 0x8a6a10)
	case "sept_brocante_4": // la lampe à pétrole
		E(0, 18, 14, 5, 0xb8860b)
		E(0, 8, 12, 10, 0xd8a82a)
		R(-4, -4, 8, 4, 0xb8860b)
		G(0xf0f6f8, -6, -4, 6, -4, 8, -14, 4, -26, -4, -26, -8, -14)
		G(0xc8d8e0, -6, -4, -8, -14, -4, -26, -3, -26, -5, -14, -4, -4)
		G(0xf6a020, -2, -6, 2, -6, 0, -16)
		G(0xf6e060, -1, -7, 1, -7, 0, -12)
		L(12, 6, 18, 2, 2, 0x8a6a10)
	case "sept_brocante_5": // la malle
		RR(-24, -8, 48, 28, 4, 0x6a8a5a)
		RR(-24, -16, 48, 12, 6, 0x5a7a4a)
		for _, xx := range []float64{-14, 12} {
			R(xx-2, -16, 4, 36, 0x8a5a33)
		}
		R(-4, -6, 8, 8, 0xd8a82a)
		C(0, -1, 1.5, 0x5a4a1a)
		for _, p := range [][2]float64{{-23, -15}, {23, -15}, {-23, 19}, {23, 19}} {
			C(p[0], p[1], 2, 0xb8860b)
		}
	case "sept_brocante_6": // le disque vinyle
		C(0, 0, 22, 0x1a1a1a)
		for _, r := range []float64{18, 14, 10} {
			ring(dst, x, y, r*k, 0.5*k, rgb(0x3a3a3a))
		}
		C(0, 0, 7, 0xd9342b)
		C(0, 0, 1.5, 0xfff8ea)
		E(-10, -10, 4, 2, 0x5a5a5a)
	case "sept_brocante_7": // la théière
		E(0, 6, 16, 14, 0xffffff)
		E(0, 6, 16, 14, 0xc8c8d0)
		E(0, 6, 15, 13, 0xffffff)
		G(0x3a6ab8, -15, 4, 15, 4, 14, 10, -14, 10)
		G(0xffffff, 14, 6, 28, -6, 26, -8, 12, 0)
		L(14, 6, 27, -7, 1, 0xc8c8d0)
		ring(dst, x-18*k, y+6*k, 6*k, 2*k, rgb(0xc8c8d0))
		E(0, -8, 8, 3, 0xd8d8e0)
		C(0, -12, 2.5, 0x3a6ab8)
	case "sept_or_1": // le crayon d'or
		pencil(-20, 14, 0xd8a82a, 1.2)
	case "sept_or_2": // la grappe d'or
		grapes(0, 4, 1, 0xd8a82a)
	// ---- octobre (28/12) : les citrouilles et les bonbons, les monstres, la fête de la science, la fête de la bière
	case "oct_citrouille_1": // la citrouille sculptée
		pumpkin(0, 4, 1.1, 0xf08a20, true)
	case "oct_citrouille_2": // le seau à bonbons
		arc(0, -6, 15, math.Pi, 2*math.Pi, 2, 0x3a3a3a)
		for _, c := range [][3]float64{{-9, -8, 0xe8403a}, {-2, -10, 0x3aa84a}, {6, -9, 0xf6d030}, {11, -7, 0x8a3ab8}, {2, -6, 0x3a8ae0}} {
			C(c[0], c[1], 4, uint32(c[2]))
		}
		G(0xf08a20, -16, -6, 16, -6, 12, 22, -12, 22)
		G(0x2a2a2a, -8, 0, -3, 0, -5.5, -4)
		G(0x2a2a2a, 3, 0, 8, 0, 5.5, -4)
		G(0x2a2a2a, -7, 6, 7, 6, 4, 12, -4, 12)
	case "oct_citrouille_3": // la sucette
		L(0, 2, 0, 28, 3, 0xf6efe0)
		C(0, -8, 15, 0xe8403a)
		for _, rr := range []float64{11, 7, 3} {
			ring(dst, x, y-8*k, rr*k, 1.6*k, rgb(0xfff0f0))
		}
		L(-6, 6, 6, 9, 3, 0x3aa84a) // le ruban
	case "oct_citrouille_4": // la bougie
		E(0, 22, 14, 4, 0xd8c8a8)
		R(-7, -6, 14, 28, 0xf6efd8)
		R(-7, -6, 3, 28, 0xe8dcc0)
		E(4, -6, 3, 6, 0xf6efd8) // une coulure
		L(0, -6, 0, -10, 1.2, 0x3a3a3a)
		G(0xf6a020, -4, -10, 4, -10, 0, -24)
		G(0xf6e060, -2, -11, 2, -11, 0, -18)
	case "oct_citrouille_5": // le chaudron
		L(-12, 16, -16, 24, 3, 0x2a2a2a)
		L(12, 16, 16, 24, 3, 0x2a2a2a)
		E(0, 4, 20, 16, 0x2a2a2a)
		E(0, -10, 21, 5, 0x3a3a3a)
		E(0, -10, 18, 3.5, 0x6ac83a)
		for _, p := range [][3]float64{{-6, -16, 3}, {4, -18, 4}, {10, -24, 2.5}, {-2, -26, 2}} {
			C(p[0], p[1], p[2], 0x8ae05a)
		}
		E(-10, 2, 3, 6, 0x4a4a4a)
	case "oct_citrouille_6": // le chat noir
		E(0, 10, 13, 14, 0x2a2a2a)
		C(0, -10, 10, 0x2a2a2a)
		G(0x2a2a2a, -9, -14, -8, -26, -2, -18)
		G(0x2a2a2a, 9, -14, 8, -26, 2, -18)
		E(-4, -11, 2.5, 3, 0xf6d030)
		E(4, -11, 2.5, 3, 0xf6d030)
		E(-4, -11, 0.8, 2.5, 0x1a1a1a)
		E(4, -11, 0.8, 2.5, 0x1a1a1a)
		G(0xe88a9a, -1.5, -6, 1.5, -6, 0, -4)
		arc(16, 12, 10, -math.Pi*0.5, math.Pi*0.5, 3.5, 0x2a2a2a) // la queue
	case "oct_citrouille_7": // la pomme d'amour
		L(0, -8, 0, -28, 2.5, 0xc8a070)
		C(0, 6, 17, 0xc8202a)
		E(0, 20, 16, 4, 0xa81a20)
		E(-7, -1, 4, 6, 0xf07070)
		G(0x3a8a2a, 0, -10, 10, -16, 4, -8)
	case "oct_monstres_1": // le fantôme (un contour gris : blanc sur le fond crème, il disparaissait)
		G(0xc8c4bc, -17.5, -7, 17.5, -7, 19.5, 24, 12, 19, 6, 25, 0, 19, -6, 25, -12, 19, -19.5, 24)
		C(0, -8, 17.5, 0xc8c4bc)
		L(-16, 0, -24, -6, 5, 0xc8c4bc)
		L(16, 0, 24, -6, 5, 0xc8c4bc)
		G(0xfaf8f4, -16, -6, 16, -6, 18, 22, 12, 17, 6, 23, 0, 17, -6, 23, -12, 17, -18, 22)
		C(0, -8, 16, 0xfaf8f4)
		E(-6, -8, 3, 4.5, 0x2a2a2a)
		E(6, -8, 3, 4.5, 0x2a2a2a)
		E(0, 4, 3.5, 4.5, 0x2a2a2a)
		L(-16, 0, -24, -6, 3, 0xfaf8f4)
		L(16, 0, 24, -6, 3, 0xfaf8f4)
	case "oct_monstres_2": // la sorcière
		G(0x2a2a2a, -16, 24, 16, 24, 10, 8, -10, 8) // la robe
		C(0, 0, 10, 0x8ac85a)
		G(0x8ac85a, 8, 0, 14, 4, 8, 4) // le nez
		C(-4, -2, 1.5, 0x2a2a2a)
		C(3, -2, 1.5, 0x2a2a2a)
		L(-10, -4, -14, 14, 3, 0x8a3ab8) // les cheveux
		L(10, -4, 14, 12, 3, 0x8a3ab8)
		E(0, -8, 20, 4, 0x2a2a2a) // le chapeau
		G(0x2a2a2a, -11, -8, 11, -8, 6, -22, 14, -30)
		R(-10, -12, 20, 3, 0x8a3ab8)
	case "oct_monstres_3": // le balai
		L(16, -26, -6, 10, 3.5, 0x8a5a2a)
		G(0xd8a82a, -4, 6, -10, 2, -26, 22, -12, 26)
		G(0xe8c050, -6, 8, -12, 4, -22, 22, -14, 24)
		L(-8, 4, -2, 10, 3, 0xc8302a)
	case "oct_monstres_4": // la chauve-souris
		G(0x3a2a4a, -4, -4, -28, -12, -22, -4, -26, 4, -16, 0, -12, 8, -4, 6)
		G(0x3a2a4a, 4, -4, 28, -12, 22, -4, 26, 4, 16, 0, 12, 8, 4, 6)
		E(0, 2, 6, 10, 0x2a1a3a)
		C(0, -8, 6, 0x2a1a3a)
		G(0x2a1a3a, -5, -10, -5, -18, -1, -12)
		G(0x2a1a3a, 5, -10, 5, -18, 1, -12)
		C(-2.5, -8, 1.3, 0xf6d030)
		C(2.5, -8, 1.3, 0xf6d030)
	case "oct_monstres_5": // la momie
		RR(-11, -8, 22, 32, 6, 0xe8dcc0)
		C(0, -14, 10, 0xe8dcc0)
		for i := 0; i < 7; i++ {
			yy := -20 + float64(i)*6.5
			L(-11, yy, 11, yy+3, 1, 0xb8a888)
		}
		R(-8, -16, 16, 5, 0x3a2a1a)
		C(-4, -13.5, 1.8, 0xf6f6f6)
		C(4, -13.5, 1.8, 0xf6f6f6)
		L(-11, 0, -20, 8, 4, 0xe8dcc0)
		L(11, 0, 20, 8, 4, 0xe8dcc0)
	case "oct_monstres_6": // le squelette (la tête de mort et ses os)
		L(-20, 12, 20, 26, 4, 0xf0ece0)
		L(20, 12, -20, 26, 4, 0xf0ece0)
		for _, p := range [][2]float64{{-20, 12}, {20, 26}, {20, 12}, {-20, 26}} {
			C(p[0], p[1], 3.5, 0xf0ece0)
		}
		C(0, -6, 15, 0xf6f2e8)
		RR(-8, 4, 16, 9, 3, 0xf6f2e8)
		E(-6, -6, 4.5, 5, 0x2a2a2a)
		E(6, -6, 4.5, 5, 0x2a2a2a)
		G(0x2a2a2a, -2, 2, 2, 2, 0, -2)
		for i := 0; i < 4; i++ {
			L(-5+float64(i)*3.3, 6, -5+float64(i)*3.3, 12, 0.8, 0x8a8a8a)
		}
	case "oct_monstres_7": // l'araignée, au bout de son fil
		L(0, -28, 0, -6, 0.8, 0x9a9a9a)
		for i := 0; i < 4; i++ {
			yy := -2 + float64(i)*4
			L(-6, yy, -16, yy-6+float64(i)*3, 1.8, 0x2a2a2a)
			L(-16, yy-6+float64(i)*3, -22, yy+2+float64(i)*3, 1.8, 0x2a2a2a)
			L(6, yy, 16, yy-6+float64(i)*3, 1.8, 0x2a2a2a)
			L(16, yy-6+float64(i)*3, 22, yy+2+float64(i)*3, 1.8, 0x2a2a2a)
		}
		E(0, 8, 9, 11, 0x2a2a2a)
		C(0, -4, 6, 0x3a3a3a)
		C(-2.5, -5, 1.4, 0xe8403a)
		C(2.5, -5, 1.4, 0xe8403a)
	case "oct_science_1": // le microscope
		RR(-18, 18, 36, 6, 2, 0x3a3a4a)
		L(8, 18, 8, -2, 5, 0x5a5a6a)
		arc(4, -2, 10, -math.Pi*0.6, 0, 5, 0x5a5a6a)
		L(-8, -22, 2, 6, 6, 0x3a3a4a) // le tube, penché
		R(-14, 4, 22, 3, 0x5a5a6a)    // la platine
		R(-8, 2, 10, 2, 0x8ad0f0)     // la lame de verre
		R(-11, -26, 7, 4, 0x2a2a2a)
		C(12, 4, 3, 0x8a8a98)
	case "oct_science_2": // l'éprouvette
		RR(-7, -22, 14, 44, 7, 0xe0f0f8)
		RR(-6, -2, 12, 23, 6, 0x5ad06a)
		R(-6, -2, 12, 6, 0x5ad06a)
		R(-9, -24, 18, 4, 0xc8d8e0)
		for _, p := range [][3]float64{{-2, 8, 2}, {2, 2, 1.5}, {-1, -8, 1.8}, {2, -14, 1.2}} {
			C(p[0], p[1], p[2], 0xd8f8d8)
		}
		L(-4, -16, -4, -4, 1.2, 0xffffff)
	case "oct_science_3": // la fusée
		rocket(0xf6f6f6, 0xd9342b)
	case "oct_science_4": // l'aimant (en fer à cheval)
		arc(0, 0, 14, 0, math.Pi, 9, 0xd9342b)
		L(-14, 0, -14, -18, 9, 0xd9342b)
		L(14, 0, 14, -18, 9, 0xd9342b)
		R(-18.5, -26, 9, 8, 0xc8c8d0)
		R(9.5, -26, 9, 8, 0xc8c8d0)
		for _, p := range [][2]float64{{-26, -22}, {26, -22}, {-24, -30}, {24, -30}} {
			L(p[0]*0.85, p[1], p[0], p[1]-2, 1.2, 0x9a9aa8)
		}
	case "oct_science_5": // la loupe
		L(8, 8, 22, 24, 6, 0x8a5a2a)
		C(-4, -4, 16, 0x8a8a98)
		C(-4, -4, 13, 0xd8eef8)
		E(-9, -9, 4, 2.5, 0xffffff)
	case "oct_science_6": // l'atome : trois orbites autour du noyau
		for _, a := range []float64{0, math.Pi / 3, 2 * math.Pi / 3} {
			var px, py float64
			for i := 0; i <= 24; i++ {
				t := float64(i) * 2 * math.Pi / 24
				ex, ey := 24*math.Cos(t), 9*math.Sin(t)
				qx, qy := ex*math.Cos(a)-ey*math.Sin(a), ex*math.Sin(a)+ey*math.Cos(a)
				if i > 0 {
					L(px, py, qx, qy, 1.6, 0x3a8ae0)
				}
				px, py = qx, qy
			}
			C(24*math.Cos(a), 24*math.Sin(a), 2.5, 0x2a5ab8)
		}
		C(0, 0, 5, 0xd9342b)
		C(-1.5, -1.5, 1.5, 0xf07070)
	case "oct_science_7": // le globe terrestre
		RR(-12, 22, 24, 5, 2, 0x8a5a2a)
		L(0, 16, 0, 22, 3, 0x8a5a2a)
		arc(0, -4, 21, -math.Pi*0.35, math.Pi*0.65, 2.5, 0xb8860b)
		C(0, -4, 17, 0x3a8ae0)
		G(0x5ab04a, -12, -14, -4, -16, -2, -8, -8, -2, -12, -6)
		G(0x5ab04a, 2, -2, 10, -6, 14, 2, 6, 10, 2, 6)
		E(6, -16, 4, 2, 0x5ab04a)
	case "oct_biere_1": // le bretzel
		pretzel(0xb8702a)
	case "oct_biere_2": // la chope
		ring(dst, x+14*k, y+4*k, 8*k, 3*k, rgb(0xc8c8d0))
		RR(-12, -10, 26, 32, 4, 0xe8f0f0)
		RR(-10, -8, 22, 28, 3, 0xf6b830)
		for _, p := range [][3]float64{{-8, -12, 6}, {0, -14, 7}, {8, -12, 6}, {12, -8, 4}, {-12, -8, 4}} {
			C(p[0], p[1], p[2], 0xfffaf0)
		}
		for _, p := range [][2]float64{{-4, 4}, {3, 10}, {6, -2}} {
			C(p[0], p[1], 1.2, 0xfff0a0)
		}
	case "oct_biere_3": // le chapeau tyrolien
		E(0, 8, 26, 7, 0x3a6a3a)
		G(0x4a7a4a, -14, 8, 14, 8, 10, -12, 0, -16, -10, -12)
		L(0, -15, 0, -6, 1.2, 0x2a5a2a)
		R(-14, 1, 28, 5, 0xc8302a)
		L(10, 2, 22, -24, 2, 0x5a4a3a) // la plume
		L(12, -4, 18, -20, 3, 0x7a6a5a)
		C(-8, 3.5, 2, 0xd8a82a)
	case "oct_biere_4": // l'accordéon
		for i := 0; i < 7; i++ {
			c := uint32(0xd9342b)
			if i%2 == 1 {
				c = 0x8a1a1a
			}
			R(-12+float64(i)*3.5, -14, 3.5, 28, c)
		}
		RR(-24, -16, 12, 32, 3, 0x2a2a2a)
		RR(12, -16, 12, 32, 3, 0x2a2a2a)
		for i := 0; i < 4; i++ {
			C(-18, -10+float64(i)*6.5, 1.8, 0xf6f6f6)
			R(15, -12+float64(i)*7, 6, 4, 0xf6f6f6)
		}
		L(-24, -16, 24, -16, 1, 0xb8860b)
	case "oct_biere_5": // la saucisse (et sa moutarde)
		RR(-24, -8, 48, 16, 8, 0xc8703a)
		RR(-22, -7, 44, 6, 3, 0xd8884a)
		L(-24, 0, -27, -3, 2, 0x8a4a1a)
		L(24, 0, 27, -3, 2, 0x8a4a1a)
		for i := 0; i < 6; i++ {
			xx := -16 + float64(i)*6
			L(xx, -2, xx+3, 2, 2, 0xf6c832)
			L(xx+3, 2, xx+6, -2, 2, 0xf6c832)
		}
	case "oct_biere_6": // le cœur en pain d'épice
		arc(0, -14, 14, math.Pi*1.1, math.Pi*1.9, 1.5, 0x3a6ab8) // le ruban pour le porter
		C(-9, -4, 11, 0xa8642a)
		C(9, -4, 11, 0xa8642a)
		G(0xa8642a, -19.5, 0, 19.5, 0, 0, 22)
		for i := 0; i < 10; i++ { // le glaçage
			a := math.Pi*0.8 + float64(i)*math.Pi*0.14
			C(-9+8*math.Cos(a), -4+8*math.Sin(a), 1.1, 0xfffaf0)
			C(9-8*math.Cos(a), -4+8*math.Sin(a), 1.1, 0xfffaf0)
		}
		L(-14, 2, 0, 16, 1.2, 0xfffaf0)
		L(14, 2, 0, 16, 1.2, 0xfffaf0)
		E(-6, 0, 3, 2, 0xd9342b)
		E(6, 0, 3, 2, 0x3aa84a)
	case "oct_biere_7": // la culotte de peau (et ses bretelles)
		G(0x8a5a2a, -16, -6, 16, -6, 18, 22, 4, 22, 0, 8, -4, 22, -18, 22)
		R(-16, -8, 32, 4, 0x6a4a1a)
		L(-10, -6, -12, -26, 3, 0x6a4a1a)
		L(10, -6, 12, -26, 3, 0x6a4a1a)
		R(-11, -20, 22, 4, 0x6a4a1a) // la barre de poitrine
		G(0x3a6a3a, -4, -22, 4, -22, 0, -16)
		for _, p := range [][2]float64{{-10, -4}, {10, -4}} {
			C(p[0], p[1], 1.6, 0xd8a82a)
		}
		L(-12, 14, -6, 14, 1, 0xd8a82a)
		L(6, 14, 12, 14, 1, 0xd8a82a)
	case "oct_or_1": // la citrouille d'or
		pumpkin(0, 4, 1.1, 0xd8a82a, false)
	case "oct_or_2": // la fusée d'or
		rocket(0xd8a82a, 0xb8860b)
	case "oct_or_3": // le bretzel d'or
		pretzel(0xd8a82a)
	// ---- novembre (28/12) : Thanksgiving, Diwali, la Toussaint, l'anniversaire
	case "nov_thanks_1": // la dinde
		turkey(0x8a5a2a, 0xc8702a)
	case "nov_thanks_2": // la tarte à la citrouille
		E(0, 8, 24, 10, 0xc8904a)
		E(0, 5, 21, 8, 0xe07a20)
		G(0xc8904a, -24, 8, 24, 8, 22, 14, -22, 14)
		G(0xe07a20, 0, 5, 20, 1, 18, 9) // (une part entamée)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			C(math.Cos(a)*22, 6+math.Sin(a)*9, 2, 0xd8a05a)
		}
		C(-4, 2, 4, 0xfffaf0) // la chantilly
	case "nov_thanks_3": // l'épi de maïs coloré
		G(0xc8b070, -4, 20, -14, 6, -10, 24)
		G(0xd8c080, 4, 20, 14, 4, 10, 24)
		E(0, -2, 9, 22, 0xb8501a)
		cols := []uint32{0xd9342b, 0xf6c832, 0x8a3ab8, 0xf6efe0, 0xe07a20}
		for j := 0; j < 7; j++ {
			for i := -1; i <= 1; i++ {
				C(float64(i)*5, -18+float64(j)*5.5, 2.2, cols[(i+2+j*2)%5])
			}
		}
	case "nov_thanks_4": // la corne d'abondance
		G(0xb8804a, 18, -12, 22, 10, 0, 8, -16, 14, -26, 4, -12, 0)
		for i := 0; i < 4; i++ {
			L(16-float64(i)*7, -10+float64(i)*3, 18-float64(i)*7, 8+float64(i), 1, 0x8a5a2a)
		}
		C(18, -6, 7, 0xd9342b)
		C(24, 2, 6, 0xf6a020)
		grapes(26, -12, 0.45, 0x7a3a9a)
		E(12, -14, 4, 7, 0x3aa84a)
	case "nov_thanks_5": // le chapeau de pèlerin
		E(0, 14, 26, 6, 0x2a2a2a)
		G(0x2a2a2a, -14, 14, 14, 14, 11, -16, -11, -16)
		E(0, -16, 11, 3, 0x3a3a3a)
		R(-13, 4, 26, 6, 0x6a4a2a)
		R(-5, 3, 10, 8, 0xd8a82a)
		R(-3, 5, 6, 4, 0x2a2a2a)
	case "nov_thanks_6": // les canneberges
		G(0xd8b880, -20, 6, 20, 6, 14, 22, -14, 22) // un petit bol
		for _, p := range [][2]float64{{-10, 2}, {0, -2}, {10, 2}, {-5, -8}, {5, -8}, {0, -14}, {-14, 6}, {14, 6}} {
			C(p[0], p[1], 5, 0xb81a2a)
			C(p[0]-1.5, p[1]-1.5, 1.4, 0xf07080)
		}
		E(8, -18, 5, 2.5, 0x3a8a2a)
	case "nov_thanks_7": // la feuille d'érable
		G(0xd9442b, 0, -26, 5, -14, 14, -18, 11, -6, 24, -8, 18, 2, 22, 8, 8, 8, 4, 16, 0, 12, -4, 16, -8, 8, -22, 8, -18, 2, -24, -8, -11, -6, -14, -18, -5, -14)
		L(0, 12, 0, 26, 2, 0x8a3a1a)
		L(0, 10, 0, -18, 1, 0xa83a1a)
	case "nov_diwali_1": // la petite lampe à huile
		diya(0xc8602a, 0xf6a020)
	case "nov_diwali_2": // le rangoli
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			c := []uint32{0xe83a8a, 0xf6a020}[i%2]
			E(math.Cos(a)*14, math.Sin(a)*14, 7, 7, c)
		}
		C(0, 0, 12, 0x3a8ae0)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			C(math.Cos(a)*7, math.Sin(a)*7, 3, 0xf6e060)
		}
		C(0, 0, 4, 0x3aa84a)
	case "nov_diwali_3": // la guirlande de fleurs orange
		arc(0, -26, 28, math.Pi*0.15, math.Pi*0.85, 1, 0x3a8a2a)
		for i := 0; i < 9; i++ {
			a := math.Pi*0.15 + float64(i)*math.Pi*0.7/8
			c := uint32(0xf6a020)
			if i%2 == 1 {
				c = 0xf6c832
			}
			C(28*math.Cos(a), -26+28*math.Sin(a), 4.5, c)
			C(28*math.Cos(a), -26+28*math.Sin(a), 1.5, 0xd8701a)
		}
		for _, xx := range []float64{-24, 24} {
			L(xx, -14, xx, 10, 1, 0x3a8a2a)
			C(xx, 12, 4, 0xf6a020)
		}
	case "nov_diwali_4": // le feu de Bengale
		L(-14, 24, 4, -2, 2.5, 0x5a5a5a)
		for i := 0; i < 12; i++ {
			a := float64(i) * math.Pi / 6
			L(6, -4, 6+math.Cos(a)*16, -4+math.Sin(a)*16, 1.2, 0xf6d030)
			C(6+math.Cos(a)*17, -4+math.Sin(a)*17, 1.3, 0xfff0a0)
		}
		C(6, -4, 4, 0xfffaf0)
	case "nov_diwali_5": // les douceurs (sur une petite assiette)
		E(0, 14, 24, 7, 0xd8a82a)
		E(0, 12, 21, 5, 0xf0c850)
		for _, p := range [][3]float64{{-10, 4, 0xf6a020}, {0, 2, 0xf6c832}, {10, 4, 0xf6a020}, {-5, -6, 0xe8d0a0}, {5, -6, 0xf6c832}, {0, -14, 0xf6a020}} {
			C(p[0], p[1], 6, uint32(p[2]))
			C(p[0]-2, p[1]-2, 1.5, 0xfff0c0)
		}
	case "nov_diwali_6": // la fleur de lotus
		E(0, 18, 22, 5, 0x3a9a5a)
		for _, a := range []float64{-0.9, -0.45, 0, 0.45, 0.9} {
			px, py := math.Sin(a)*14, 8-math.Cos(a)*14
			G(0xf2a0c0, 0, 14, px-6*math.Cos(a), py+4, px, py-8, px+6*math.Cos(a), py+4)
		}
		G(0xf8c8d8, -6, 14, 0, -10, 6, 14)
		C(0, 10, 3, 0xf6d030)
	case "nov_diwali_7": // l'éléphant décoré
		E(4, 4, 18, 13, 0x8a8a9a)
		C(-14, -2, 10, 0x8a8a9a)
		E(-8, -2, 6, 9, 0x7a7a8a) // l'oreille
		L(-20, 2, -24, 16, 4, 0x8a8a9a)
		L(-24, 16, -20, 20, 3, 0x8a8a9a)
		for _, xx := range []float64{-6, 2, 12, 18} {
			R(xx-2.5, 12, 5, 10, 0x8a8a9a)
		}
		G(0xd9342b, -4, -8, 14, -8, 18, 10, -6, 10) // la couverture brodée
		L(-4, 6, 18, 6, 1.5, 0xd8a82a)
		C(7, -1, 2.5, 0xd8a82a)
		G(0xd8a82a, -20, -12, -12, -12, -16, -6) // le bijou du front
		C(-16, -2, 1.3, 0x2a2a2a)
	case "nov_toussaint_1": // le chrysanthème
		G(0xa8643a, -12, 6, 12, 6, 9, 24, -9, 24)
		R(-13, 4, 26, 4, 0x8a4a1a)
		L(0, 4, 0, -4, 2, 0x3a8a2a)
		for i := 0; i < 16; i++ {
			a := float64(i) * math.Pi / 8
			E(math.Cos(a)*9, -10+math.Sin(a)*8, 4, 3, 0xd8a8e0)
		}
		for i := 0; i < 8; i++ {
			a := float64(i)*math.Pi/4 + 0.3
			E(math.Cos(a)*5, -10+math.Sin(a)*4, 3, 2.5, 0xe8c0f0)
		}
		C(0, -10, 3, 0xf6d070)
	case "nov_toussaint_2": // la gerbe de fleurs (une couronne posée)
		ring(dst, x, y, 18*k, 6*k, rgb(0x3a7a3a))
		for i := 0; i < 10; i++ {
			a := float64(i) * math.Pi / 5
			c := []uint32{0xf6f0f0, 0xd8a8e0, 0xf6c832}[i%3]
			C(math.Cos(a)*18, math.Sin(a)*18, 4, c)
		}
		G(0x8a3ab8, -4, 18, 4, 18, 8, 28, 0, 24, -8, 28) // le ruban
	case "nov_toussaint_3": // la pierre tombale (avec un bouquet)
		E(0, 22, 22, 4, 0x6a9a4a)
		G(0xa8a8b0, -14, 22, 14, 22, 14, -8, 0, -22, -14, -8)
		C(0, -8, 14, 0xa8a8b0)
		R(-14, -8, 28, 30, 0xa8a8b0)
		R(-2, -14, 4, 16, 0x8a8a92)
		R(-7, -10, 14, 4, 0x8a8a92)
		for _, p := range [][2]float64{{-10, 18}, {-6, 16}, {-2, 19}} {
			C(p[0], p[1], 3, 0xd8a8e0)
		}
	case "nov_toussaint_4": // la lanterne du souvenir
		R(-7, -24, 14, 4, 0x5a5a6a)
		G(0x5a5a6a, -9, -20, 9, -20, 0, -27)
		RR(-10, -20, 20, 34, 3, 0x6a6a7a)
		R(-7, -17, 14, 28, 0xf6e8c0)
		E(0, 4, 4, 6, 0xd9342b) // la bougie rouge
		G(0xf6a020, -2, -2, 2, -2, 0, -9)
		R(-12, 14, 24, 5, 0x5a5a6a)
	case "nov_toussaint_5": // l'arrosoir
		E(-2, 6, 15, 14, 0x3a8a5a)
		R(-17, 4, 30, 16, 0x3a8a5a)
		E(-2, 20, 15, 3, 0x2a6a4a)
		L(12, 8, 26, -10, 4, 0x3a8a5a)
		E(27, -11, 3, 5, 0x2a6a4a)
		arc(-2, -6, 11, math.Pi*1.05, math.Pi*1.95, 3, 0x2a6a4a)
	case "nov_toussaint_6": // la grille du cimetière
		R(-26, 18, 52, 4, 0x3a3a3a)
		R(-26, -6, 52, 3, 0x3a3a3a)
		for i := 0; i < 8; i++ {
			xx := -21 + float64(i)*6
			L(xx, 20, xx, -12, 1.8, 0x3a3a3a)
			G(0x3a3a3a, xx-2, -12, xx+2, -12, xx, -17)
		}
		arc(0, -6, 14, math.Pi, 2*math.Pi, 2, 0x3a3a3a)
		C(0, -20, 2, 0x3a3a3a)
	case "nov_toussaint_7": // l'ange de pierre
		G(0xc8c8d0, -20, -4, -6, -10, -8, 14, -24, 6)
		G(0xc8c8d0, 20, -4, 6, -10, 8, 14, 24, 6)
		G(0xd8d8e0, -8, -6, 8, -6, 12, 22, -12, 22)
		C(0, -14, 7, 0xd8d8e0)
		ring(dst, x, y-24*k, 6*k, 1.5*k, rgb(0xd8a82a))
		L(-4, 2, 0, 8, 1.2, 0xb8b8c0) // (les mains jointes)
		L(4, 2, 0, 8, 1.2, 0xb8b8c0)
		R(-14, 22, 28, 4, 0xa8a8b0)
	case "nov_anniv_1": // le gâteau et ses bougies
		cake(0xf2a0c0, 0xfffaf0, true)
	case "nov_anniv_2": // le cadeau
		RR(-18, -6, 36, 28, 2, 0x3a8ae0)
		R(-20, -12, 40, 8, 0x2a6ac8)
		R(-3, -12, 6, 34, 0xf6c832)
		G(0xf6c832, 0, -12, -14, -22, -12, -12)
		G(0xf6c832, 0, -12, 14, -22, 12, -12)
		C(0, -12, 3, 0xe8b020)
		for _, p := range [][2]float64{{-11, 4}, {11, 12}, {-11, 16}, {10, 0}} {
			C(p[0], p[1], 1.5, 0xfffaf0)
		}
	case "nov_anniv_3": // le ballon
		L(2, 14, -2, 30, 1, 0x8a8a8a)
		E(0, -6, 15, 19, 0xe8403a)
		G(0xe8403a, -3, 12, 3, 12, 0, 16)
		E(-6, -14, 3.5, 6, 0xf6a0a0)
	case "nov_anniv_4": // le chapeau pointu
		G(0x8a3ab8, -16, 20, 16, 20, 0, -22)
		for i := 0; i < 4; i++ {
			t := float64(i+1) / 5
			yy := -22 + 42*t
			L(-16*t, yy, 16*t, yy, 2, 0xf6c832)
		}
		C(0, -24, 4, 0xf6c832)
		E(0, 20, 16, 3, 0x6a2a98)
	case "nov_anniv_5": // la langue de belle-mère (le serpentin qui siffle)
		RR(-26, -4, 14, 8, 3, 0x3aa84a)
		L(-12, 0, 6, 0, 6, 0xe8403a)
		arc(8, -6, 6, math.Pi*0.5, math.Pi*2.2, 6, 0xe8403a)
		for i := 0; i < 4; i++ {
			L(-8+float64(i)*5, -3, -8+float64(i)*5, 3, 1, 0xf6c832)
		}
		for _, p := range [][2]float64{{16, 8}, {20, -14}, {-4, -14}} { // les petites notes de son coup de sifflet
			C(p[0], p[1], 1.5, 0x8a8a8a)
		}
	case "nov_anniv_6": // les confettis
		cols := []uint32{0xe8403a, 0xf6c832, 0x3a8ae0, 0x3aa84a, 0xe83a8a, 0x8a3ab8}
		for i := 0; i < 22; i++ {
			a := float64(i) * 2.4
			d := 4 + float64(i%7)*3.3
			px, py := math.Cos(a)*d, math.Sin(a)*d*0.85
			if i%3 == 0 {
				C(px, py, 2.5, cols[i%6])
			} else {
				L(px-2, py-1.5, px+2, py+1.5, 2.5, cols[i%6])
			}
		}
	case "nov_anniv_7": // la carte d'anniversaire
		G(0xe8d8c8, -2, -20, 22, -14, 22, 24, -2, 18)
		RR(-22, -20, 24, 38, 2, 0xf6e0a0)
		cake(0xf2a0c0, 0xfffaf0, false)
		for _, p := range [][3]float64{{-16, -14, 0xe8403a}, {-6, -16, 0x3a8ae0}, {16, -8, 0xf6c832}} {
			C(p[0], p[1], 2, uint32(p[2]))
		}
	case "nov_or_1": // le gâteau d'or
		cake(0xd8a82a, 0xf0d070, true)
	case "nov_or_2": // la dinde d'or
		turkey(0xd8a82a, 0xb8860b)
	// ---- décembre (28/12) : Noël, la Saint-Nicolas, Hanoukka, le réveillon
	case "dec_noel_1": // le sapin
		tree(0x2a8a4a, 0x7a4a24, true)
		star5(0, -24, 5, 0xf6c832)
	case "dec_noel_2": // le Père Noël
		E(0, 18, 18, 10, red)
		face(0xf2c8a0)
		E(0, 14, 12, 7, 0xfafafa) // la barbe
		C(0, 9, 3, 0xe89a8a)
		G(red, -13, -4, 13, -4, 6, -24)
		R(-14, -6, 28, 5, 0xfafafa)
		C(7, -24, 3.5, 0xfafafa)
	case "dec_noel_3": // le renne
		E(0, 14, 12, 10, 0x9a6a3a)
		E(0, -2, 10, 12, 0xa8764a)
		E(0, 8, 6, 5, 0xc8986a)
		C(0, 10, 3.5, red) // le nez rouge
		C(-4, -4, 1.8, 0x2a2a2a)
		C(4, -4, 1.8, 0x2a2a2a)
		for _, sg := range []float64{-1, 1} {
			L(sg*6, -12, sg*14, -26, 2.4, 0x6a4a24)
			L(sg*10, -19, sg*18, -20, 2, 0x6a4a24)
			L(sg*12, -23, sg*8, -28, 2, 0x6a4a24)
		}
	case "dec_noel_4": // la bûche de Noël
		RR(-24, -6, 46, 20, 9, 0x6a3a1a)
		E(22, 4, 6, 10, 0x8a5a2a)
		E(22, 4, 3, 6, 0xc8904a)
		for i := 0; i < 4; i++ {
			L(-20+float64(i)*10, -3, -14+float64(i)*10, 10, 1.4, 0x4a2410)
		}
		E(-6, -8, 16, 4, 0xfafafa)  // le sucre glace
		E(-10, -12, 4, 3, 0x3aa84a) // le houx
		E(-3, -12, 4, 3, 0x3aa84a)
		C(-6, -12, 2, red)
	case "dec_noel_5": // la chaussette accrochée
		R(-14, -24, 20, 6, 0xfafafa)
		G(red, -12, -18, 4, -18, 4, 6, 18, 8, 20, 18, -2, 20, -12, 10)
		E(16, 13, 5, 6, 0xfafafa)
		L(-6, -24, -6, -28, 2, 0x8a5a2a)
		for i := 0; i < 3; i++ {
			C(-6+float64(i)*4, -8+float64(i)*6, 1.8, 0xfafafa)
		}
	case "dec_noel_6": // la boule de Noël
		R(-4, -24, 8, 6, 0xd8a82a)
		arc(0, -26, 3, math.Pi, math.Pi*2, 1.4, 0xd8a82a)
		C(0, 2, 20, 0x2a6ab8)
		E(0, 2, 20, 4, 0xf6c832)
		for i := 0; i < 5; i++ {
			C(-14+float64(i)*7, -8, 1.6, 0xfafafa)
		}
		C(-7, -6, 5, 0x4a8ad8)
	case "dec_noel_7": // le sucre d'orge
		arc(-6, -14, 8, math.Pi, math.Pi*2, 6, 0xfafafa)
		L(2, -14, 2, 24, 6, 0xfafafa)
		for i := 0; i < 6; i++ {
			yy := -12 + float64(i)*6
			L(-1, yy+2, 5, yy-2, 2.4, red)
		}
		L(-14, -14, -12, -8, 6, 0xfafafa)
		L(-14, -16, -10, -12, 2.4, red)
		L(-6, -22, -2, -20, 2.4, red)
	case "dec_nicolas_1": // saint Nicolas
		E(0, 18, 18, 10, red)
		face(0xf2c8a0)
		E(0, 15, 11, 8, 0xfafafa)
		G(red, -12, -6, 12, -6, 8, -24, 0, -30, -8, -24) // la mitre
		L(0, -28, 0, -8, 2, gold)
		L(-6, -16, 6, -16, 2, gold)
		L(18, 24, 18, -18, 2.4, gold) // la crosse
		arc(14, -18, 4, math.Pi, math.Pi*2.2, 2.4, gold)
	case "dec_nicolas_2": // l'âne
		E(2, 8, 16, 10, 0x8a8a92)
		E(-14, -4, 7, 9, 0x9a9aa2)
		E(-17, 2, 5, 4, 0xc8c8d0)
		E(-12, -16, 2.5, 8, 0x8a8a92)
		E(-17, -16, 2.5, 8, 0x8a8a92)
		C(-13, -6, 1.6, 0x2a2a2a)
		for _, xx := range []float64{-8, -2, 8, 14} {
			R(xx, 14, 3, 10, 0x7a7a82)
		}
		RR(-2, -2, 14, 12, 3, 0xb8864a) // un panier
		C(2, -3, 3, 0xf6a020)
		C(8, -3, 3, 0xf6a020)
	case "dec_nicolas_3": // la mandarine
		C(0, 4, 20, 0xf68a20)
		C(-6, -2, 5, 0xf8a848)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			C(12*math.Cos(a), 4+12*math.Sin(a), 1, 0xd86a10)
		}
		E(6, -16, 8, 4, 0x3aa84a)
		L(0, -16, 0, -20, 2, 0x6a4a24)
	case "dec_nicolas_4": // le bonhomme en pain d'épice
		C(0, -14, 9, 0xb8703a)
		E(0, 6, 10, 13, 0xb8703a)
		L(-8, 0, -20, -6, 7, 0xb8703a)
		L(8, 0, 20, -6, 7, 0xb8703a)
		L(-5, 16, -10, 26, 7, 0xb8703a)
		L(5, 16, 10, 26, 7, 0xb8703a)
		C(-3, -15, 1.6, 0x2a2a2a)
		C(3, -15, 1.6, 0x2a2a2a)
		arc(0, -12, 4, 0.2, math.Pi-0.2, 1.2, 0xfffaf0)
		for i := 0; i < 3; i++ {
			C(0, 0+float64(i)*6, 1.8, []uint32{red, 0x3aa84a, 0xf6c832}[i])
		}
		L(-22, -8, -18, -4, 1.2, 0xfffaf0)
		L(18, -4, 22, -8, 1.2, 0xfffaf0)
	case "dec_nicolas_5": // le Père Fouettard (gentil, juste un peu grognon)
		E(0, 18, 18, 10, 0x3a2a2a)
		face(0xf2c8a0)
		E(0, 12, 10, 7, 0x4a3a2a) // la barbe noire
		C(-4, 2, 1.8, 0x3b2a10)
		C(4, 2, 1.8, 0x3b2a10)
		L(-7, -3, -2, -1, 1.6, 0x3a2a1a) // les sourcils froncés
		L(7, -3, 2, -1, 1.6, 0x3a2a1a)
		G(0x2a2a2a, -14, -6, 14, -6, 10, -14, -10, -14)
		R(-18, -8, 36, 4, 0x2a2a2a)     // le chapeau
		L(16, 24, 22, -12, 2, 0x8a5a2a) // les verges
		L(18, 24, 26, -10, 1.4, 0x8a5a2a)
	case "dec_nicolas_6": // la mitre
		G(0xd9342b, -16, 20, 16, 20, 14, -6, 0, -26, -14, -6)
		R(-16, 14, 32, 6, gold)
		L(0, -22, 0, 14, 3, gold)
		L(-10, -2, 10, -2, 3, gold)
		C(0, -2, 3, 0xfafafa)
		G(gold, -6, 20, -2, 20, -4, 28)
		G(gold, 2, 20, 6, 20, 4, 28)
	case "dec_nicolas_7": // le sac de friandises
		G(0x8a5a2a, -18, 22, 18, 22, 14, -6, -14, -6)
		E(0, 22, 18, 4, 0x7a4a1a)
		L(-10, -6, 10, -6, 3, 0xd9342b)
		C(-6, -12, 5, 0xf68a20)
		C(4, -14, 5, red)
		RR(-2, -22, 4, 10, 2, 0xfafafa)
		C(10, -10, 4, 0x3aa84a)
	case "dec_hanoukka_1": // le chandelier à neuf branches
		menorah(0xd8a82a, 0xf6a020, 5)
	case "dec_hanoukka_2": // la toupie
		G(0x3a6ab8, -14, -10, 14, -10, 14, 6, 0, 22, -14, 6)
		R(-3, -22, 6, 12, 0x2a4a8a)
		R(-14, -10, 28, 4, 0x5a8ad8)
		L(-4, -4, 4, 8, 2, 0xf6f6ff)
		L(4, -4, -4, 8, 2, 0xf6f6ff)
		L(-6, -4, 6, -4, 2, 0xf6f6ff)
	case "dec_hanoukka_3": // les beignets
		for _, p := range [][2]float64{{-12, 8}, {12, 8}, {0, -6}} {
			C(p[0], p[1], 11, 0xd8904a)
			E(p[0], p[1]-4, 9, 4, 0xfafafa)  // le sucre
			C(p[0]+2, p[1]-6, 2.5, 0xd9342b) // la confiture
		}
	case "dec_hanoukka_4": // l'étoile de David
		G(0x3a6ab8, 0, -24, 21, 12, -21, 12)
		G(0x3a6ab8, 0, 24, 21, -12, -21, -12)
		G(0x7aaaf0, 0, -16, 14, 8, -14, 8)
		G(0x7aaaf0, 0, 16, 14, -8, -14, -8)
	case "dec_hanoukka_5": // la bougie bleue
		RR(-6, -10, 12, 32, 2, 0x3a7ae0)
		R(-6, -10, 3, 32, 0x6a9af0)
		L(0, -10, 0, -14, 1.4, 0x2a2a2a)
		E(0, -20, 4, 7, 0xf6a020)
		E(0, -18, 2, 4, 0xfff0a0)
		E(0, 22, 12, 3, 0xd8a82a)
	case "dec_hanoukka_6": // les pièces en chocolat
		for _, p := range [][2]float64{{-10, 8}, {10, 10}, {0, -8}} {
			C(p[0], p[1], 12, 0xb8860b)
			C(p[0], p[1], 10, 0xd8a82a)
			C(p[0], p[1], 6, 0xe8c050)
		}
		C(-3, -11, 2, 0xfff0a0)
	case "dec_hanoukka_7": // la petite fiole d'huile
		E(0, 8, 14, 14, 0xa8c8d8)
		E(0, 12, 11, 9, 0xd8b030) // l'huile
		R(-4, -16, 8, 12, 0xa8c8d8)
		R(-5, -22, 10, 6, 0x8a5a2a)
		E(-5, 2, 3, 5, 0xe8f4ff)
	case "dec_reveillon_1": // la coupe de champagne
		G(0xe8d890, -14, -22, 14, -22, 4, 0, -4, 0)
		G(0xf6e8a8, -12, -18, 12, -18, 3, -2, -3, -2)
		R(-1.5, 0, 3, 18, 0xd8d8e0)
		E(0, 20, 10, 3, 0xd8d8e0)
		for _, p := range [][2]float64{{-4, -12}, {2, -8}, {-1, -4}, {6, -24}, {-8, -26}} {
			C(p[0], p[1], 1.4, 0xfffaf0)
		}
	case "dec_reveillon_2": // les cotillons
		for i, c := range []uint32{0xd9342b, 0x3a8ae0, 0xf6c832} {
			xx := -12 + float64(i)*12
			G(c, xx-6, 20, xx+6, 20, xx, -10)
			L(xx, -10, xx+4*float64(i-1), -20, 1.6, 0xfafafa)
		}
		for i, p := range [][2]float64{{-20, -8}, {18, -14}, {-4, -24}, {22, 6}, {-22, 10}} {
			R(p[0], p[1], 3, 3, []uint32{0xf07aa8, 0x3aa84a, 0xf6a020}[i%3])
		}
	case "dec_reveillon_3": // l'horloge de minuit
		clock(0x6a4a8a)
	case "dec_reveillon_4": // le chapeau haut-de-forme
		E(0, 18, 24, 6, 0x2a2a2a)
		R(-14, -20, 28, 38, 0x2a2a2a)
		E(0, -20, 14, 4, 0x3a3a3a)
		R(-14, 8, 28, 6, 0xd9342b)
		C(8, -14, 2, 0x4a4a4a)
	case "dec_reveillon_5": // le brin de gui
		L(0, -24, 0, -12, 1.6, 0x8a5a2a)
		G(0xd9342b, -2, -24, -10, -28, -8, -22)
		G(0xd9342b, 2, -24, 10, -28, 8, -22)
		E(-10, -4, 11, 5, 0x6a9a3a)
		E(10, -4, 11, 5, 0x6a9a3a)
		E(-6, 8, 9, 4, 0x5a8a2a)
		E(6, 8, 9, 4, 0x5a8a2a)
		for _, p := range [][2]float64{{-2, -6}, {2, -6}, {0, -2}, {0, 4}} {
			C(p[0], p[1], 3, 0xf6f6ea)
		}
	case "dec_reveillon_6": // les serpentins
		for i, c := range []uint32{0xd9342b, 0x3a8ae0, 0xf6c832, 0x3aa84a} {
			y0 := -18 + float64(i)*11
			for j := 0; j < 6; j++ {
				x1 := -24 + float64(j)*8
				dy := 4.0
				if j%2 == 1 {
					dy = -4
				}
				L(x1, y0, x1+8, y0+dy, 2.4, c)
			}
		}
	case "dec_reveillon_7": // la carte de vœux
		RR(-20, -16, 40, 32, 3, 0xfffaf0)
		R(-16, -12, 32, 24, 0x2a4a8a)
		firework(-6, -2, 7, 0xf6c832)
		firework(7, 2, 5, 0xf07aa8)
		L(-12, 8, 12, 8, 1.4, 0xfafafa)
	case "dec_or_1": // l'étoile d'or (du sapin)
		star5(0, 2, 24, 0xb8860b)
		star5(0, 2, 20, 0xd8a82a)
		C(-5, -4, 3, 0xfff0a0)
	case "dec_or_2": // la clochette d'or
		bell(0xd8a82a)
	case "dec_or_3": // le flocon d'or
		flake(0xd8a82a)
	}
	// le reflet de la porcelaine
	ellipse(dst, x-r*0.28, y-r*0.32, r*0.16, r*0.08, rgba(0xffffff, 0.75))
	circle(dst, x-r*0.1, y-r*0.42, r*0.04, rgba(0xffffff, 0.75))
}

// lcFirst : « Le roi » → « le roi » (au milieu d'une phrase).
func lcFirst(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = []rune(strings.ToLower(string(r[0])))[0]
	}
	return string(r)
}
