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
	case g.panel == panelNone: // la carte
		x, y = 60+s.X*(scr.VW-120), 160+s.Y*(scr.VH-300)
	default:
		pr := g.panelRect
		x, y = pr[0]+30+s.X*(pr[2]-60), pr[1]+110+s.Y*(pr[3]-140)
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
		nx := sim.FeveEvents[0]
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
			say(dst, "Fève en or : +5 % aux gains de la ville", cx, ty+36, 20, true, 0, rgb(0xb8860b))
		}
	default:
		feveIcon(dst, "", cx, cy, 62)
	}
	by := ty + 70
	switch {
	case len(miss) == 0 && s.Tiree == "":
		sayFit(dst, "Tu as toutes les fèves du mois. Bravo !", cx, by+30, 26, true, 0, lw-40, rgb(0x2f8a4a))
	case s.Fini:
		sayFit(dst, "Trouvée ! Reviens demain pour une nouvelle fève.", cx, by+30, 24, true, 0, lw-40, rgb(0x2f8a4a))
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
		say(dst, "Cherche-la dans tes lieux et tes pages, et clique dessus.", cx, iy, 20, true, 0, rgb(0x3b2a10))
		iy += 34
		if s.Indices >= 1 {
			sayFit(dst, tr.F("Cachette : {où}", "où", tr.T(feveSpotName(s.Ou))), cx, iy+22, 22, true, 0, lw-40, rgb(0x2b6cd6))
		} else {
			c := gs.FeveHintCost(0)
			g.btn(dst, tr.F("Indice : où ? · {prix}", "prix", money(c)), cx-210, iy, 420, 50, 0x2b6cd6, gs.Money >= c, func() { gs.FeveHint() })
		}
		iy += 62
		if s.Indices >= 2 {
			sayFit(dst, tr.F("Endroit : {où}", "où", tr.T(feveWhereNames[gs.FeveWhere()])), cx, iy+22, 22, true, 0, lw-40, rgb(0x2b6cd6))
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
	slot := math.Min(130, aw/7)
	row := func(title string, fs []sim.Feve, done int) {
		say(dst, title, ax, ay+16, 24, true, -1, rgb(0x3b2a10))
		if done > 0 {
			sayFit(dst, tr.F("Au musée : ×{n}", "n", itoa(done)), ax+aw, ay+16, 20, true, 1, 300, rgb(0xb8860b))
		}
		for i, f := range fs {
			fx, fy := ax+slot*(float64(i)+0.5), ay+86
			if gs.FeveHas(f.ID) {
				feveIcon(dst, f.ID, fx, fy, 38)
			} else {
				circle(dst, fx, fy, 38, rgba(0x8a5a33, 0.15))
				say(dst, "?", fx, fy, 34, true, 0, rgba(0x8a5a33, 0.45))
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
		row("Fèves en or", golds, 0)
	}
	sayFit(dst, "Une fève : +1 % aux gains de la ville pendant le mois (en or : +5 %). Une famille complète : sa fève géante au musée, +2 % pour toujours (refaite une autre année : ×2, ×3…).",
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
			feveIcon(dst, feveDecoIcon(fam), fx, fy, 70)
			sayFit(dst, fam.Deco, fx, fy+100, 18, true, 0, 260, rgb(0x3b2a10))
			if n > 1 {
				say(dst, "×"+itoa(n), fx+60, fy-60, 26, true, 0, rgb(0xb8860b))
			}
			i++
		}
	}
	if i == 0 {
		sayFit(dst, "Complète une famille de fèves pendant une fête : sa fève géante rejoindra le musée.", x+w/2, y+60, 22, false, 0, w, rgb(0x5a4a3a))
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

// feveDecoIcon : la fève qui orne la fève géante de la famille.
func feveDecoIcon(fam *sim.FeveFam) string {
	switch fam.ID {
	case "rois_cour":
		return fam.Feves[4].ID // la couronne
	case "rois_douceurs":
		return fam.Feves[6].ID // la part de galette
	}
	return fam.Feves[0].ID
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
	if strings.HasPrefix(id, "rois_cour") || strings.HasPrefix(id, "rois_ferme") {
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
