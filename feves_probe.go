package main

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
	"ville/tr"
)

// (26/12, sa demande : « si c'est une page, ça peut être l'onglet concerné, ou "près du mot [...]" ce qui oblige à
// chercher le mot ») le deuxième indice d'un trésor caché dans une page : le jeu dessine la page en cachette (sans
// l'afficher), note où tombe chaque mot, et garde le plus proche du trésor.

// sayRec : (non nil pendant ce dessin en cachette) les textes écrits, en points de l'image.
var sayRec *[]recText

type recText struct {
	s          string // déjà traduit
	x, y, size float64
	bold       bool
	align      int
}

// feveTabs : les onglets d'une cachette qui en a ; le trésor n'est que sur l'un d'eux.
func feveTabs(ou string) []string {
	switch ou {
	case "aide":
		return []string{"Aide", "Touches"}
	case "aide:ecole":
		return []string{"L'école", "Primaire", "Collège", "Lycée", "Université"}
	}
	return nil
}

// feveTab : l'onglet du trésor (-1 : la page n'en a pas).
func (g *game) feveTab() int {
	s := g.sim.FeveState()
	if t := feveTabs(s.Ou); len(t) > 0 {
		return s.Onglet % len(t)
	}
	return -1
}

// feveCurTab : l'onglet affiché en ce moment dans la cachette ou (-1).
func (g *game) feveCurTab(ou string) int {
	switch ou {
	case "aide":
		return g.helpTab
	case "aide:ecole":
		return g.schoolTab
	}
	return -1
}

// fevePagePos : la place du trésor dans une page (ou sur la carte), en unités de l'interface.
func (g *game) fevePagePos(s *sim.FeveSave) (x, y float64) {
	if g.panel == panelNone { // la carte
		return 60 + s.X*(scr.VW-120), 160 + s.Y*(scr.VH-300)
	}
	pr := g.panelRect
	return pr[0] + 30 + s.X*(pr[2]-60), pr[1] + 110 + s.Y*(pr[3]-140)
}

// feveWord : le mot le plus proche du trésor dans sa page (vide : dans un lieu, ou rien trouvé). Gardé tant que la
// cachette, l'onglet et la langue ne changent pas.
func (g *game) feveWord() string {
	gs := g.sim
	s := gs.FeveState()
	if s.Ou == "" || strings.HasPrefix(s.Ou, "lieu:") {
		return ""
	}
	key := gs.Today() + "|" + s.Ou + "|" + itoa(s.Onglet) + "|" + tr.Lang() + "|" + itoa(int(s.X*1000)) + "|" + itoa(int(s.Y*1000))
	if key == g.feveWordKey {
		return g.feveWordVal
	}
	g.feveWordKey, g.feveWordVal = key, g.probeWord(s)
	return g.feveWordVal
}

func (g *game) probeWord(s *sim.FeveSave) string {
	// ce qu'on change le temps du dessin, remis ensuite
	panel, scene, cur, helpTab, schoolTab := g.panel, g.scene, g.sim.Cur, g.helpTab, g.schoolTab
	scroll, helpPage, rect, btn0, nb, camWas := g.scroll, g.helpPage, g.panelRect, g.panelBtn0, len(g.btns), cam
	defer func() {
		g.panel, g.scene, g.sim.Cur, g.helpTab, g.schoolTab = panel, scene, cur, helpTab, schoolTab
		g.scroll, g.helpPage, g.panelRect, g.panelBtn0, g.btns, cam = scroll, helpPage, rect, btn0, g.btns[:nb], camWas
		sayRec = nil
	}()
	flush()
	g.scroll, g.helpPage = 0, 0
	if t := g.feveTab(); t >= 0 {
		if s.Ou == "aide" {
			g.helpTab = t
		} else {
			g.schoolTab = t
		}
	}
	k := scr.S * scr.K
	if g.probeImg == nil || g.probeImg.Bounds().Dx() != int(scr.VW*k) || g.probeImg.Bounds().Dy() != int(scr.VH*k) {
		if g.probeImg != nil {
			g.probeImg.Deallocate()
		}
		g.probeImg = ebiten.NewImage(int(scr.VW*k), int(scr.VH*k))
	}
	img := g.probeImg
	cam = view{s: k}
	var recs []recText
	sayRec = &recs
	switch {
	case s.Ou == "carte":
		g.panel = panelNone
		g.drawMap(img)
	case s.Ou == "aide":
		g.panel = panelHelp
		g.drawHelp(img)
	case strings.HasPrefix(s.Ou, "aide:"):
		p := g.sim.Place(s.Ou[5:])
		if p == nil {
			return ""
		}
		g.panel, g.sim.Cur = panelPlaceHelp, p
		g.drawPlaceHelp(img)
	case s.Ou == "gains":
		g.panel = panelGains
		g.drawGains(img)
	case s.Ou == "badges":
		g.panel = panelBadges
		g.drawBadges(img)
	case s.Ou == "mairie":
		g.panel = panelMairie
		g.drawMairiePanel(img)
	case s.Ou == "perso":
		g.panel = panelWardrobe
		g.drawWardrobePanel(img)
	case s.Ou == "journal":
		g.panel = panelHistory
		g.drawHistoryPanel(img)
	default:
		return ""
	}
	flush()
	fx, fy := g.fevePagePos(s)
	fx, fy = fx*k, fy*k
	x0, y0, x1, y1 := 0.0, 0.0, scr.VW*k, scr.VH*k
	if g.panel != panelNone {
		pr := g.panelRect
		x0, y0, x1, y1 = pr[0]*k, pr[1]*k, (pr[0]+pr[2])*k, (pr[1]+pr[3])*k
	}
	best, word := math.MaxFloat64, ""
	for _, r := range recs {
		w := textWidthRaw(r.s, r.size, r.bold)
		left := r.x
		switch r.align {
		case 0:
			left -= w / 2
		case 1:
			left -= w
		}
		if r.y < y0 || r.y > y1 {
			continue
		}
		// les mots, et où ils tombent dans la ligne
		pos := 0
		for _, f := range strings.FieldsFunc(r.s, func(c rune) bool { return !unicode.IsLetter(c) && c != '-' }) {
			i := strings.Index(r.s[pos:], f) + pos
			pos = i + len(f)
			f = strings.Trim(f, "-")
			if utf8.RuneCountInString(f) < 4 {
				continue
			}
			cx := left + textWidthRaw(r.s[:i], r.size, r.bold) + textWidthRaw(f, r.size, r.bold)/2
			if cx < x0 || cx > x1 {
				continue
			}
			d := math.Hypot(cx-fx, r.y-fy)
			if d < 26*k { // (sous le trésor : on ne le lirait pas)
				continue
			}
			if d < best {
				best, word = d, f
			}
		}
	}
	return word
}
