package main

import (
	"fmt"
	"image/color"
	"runtime/debug"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"ville/tr"
)

// Une erreur du jeu (18/12, une testeuse sur iPhone : « il se lance mais ensuite, rien ne répond ») :
// dans un navigateur, une erreur arrêtait tout sans rien dire et l'image restait figée. Désormais
// le jeu l'attrape et l'affiche (avec ce qu'il faut pour la corriger), au lieu de se figer.

// catch : à placer en « defer » dans Update et Draw.
func (g *game) catch(where string) {
	r := recover()
	if r == nil || g.crash != "" {
		return
	}
	st := string(debug.Stack())
	println("Toute une Ville :", where, fmt.Sprint(r), "\n", st) // (dans la console du navigateur)
	// la pile, réduite aux fonctions du jeu
	var lines []string
	for _, l := range strings.Split(st, "\n") {
		l = strings.TrimSpace(l)
		if strings.Contains(l, ".go:") { // (le fichier et la ligne de la fonction d'au-dessus)
			if len(lines) > 0 && (strings.HasPrefix(l, "ville/") || strings.HasPrefix(l, "main.")) {
				if i := strings.Index(l, " +0x"); i > 0 {
					l = l[:i]
				}
				lines[len(lines)-1] += "  " + l
			}
			continue
		}
		if (strings.HasPrefix(l, "ville") || strings.HasPrefix(l, "main.")) && !strings.Contains(l, ".catch(") {
			if i := strings.LastIndex(l, "("); i > 0 {
				l = l[:i]
			}
			lines = append(lines, l)
		}
		if len(lines) >= 14 {
			break
		}
	}
	g.crash = fmt.Sprintf("%s : %v\n\n%s", where, r, strings.Join(lines, "\n"))
	func() { // (la partie telle qu'elle était : rien n'est perdu ; sans risquer une deuxième erreur)
		defer func() { recover() }()
		g.save()
	}()
}

// drawCrash : l'écran d'erreur (une photo de cet écran suffit pour trouver la cause).
func (g *game) drawCrash(screen *ebiten.Image) {
	b := screen.Bounds()
	s := max(1, int(ebiten.Monitor().DeviceScaleFactor()+0.5))
	if b.Dx()/s < 500 {
		s = max(1, b.Dx()/500)
	}
	img := ebiten.NewImage(b.Dx()/s, b.Dy()/s)
	defer img.Deallocate()
	img.Fill(color.RGBA{0x5a, 0x1e, 0x1e, 0xff})
	txt := tr.T("Oups ! Le jeu a rencontré une erreur et s'est arrêté.") + "\n" +
		tr.T("Ta partie est enregistrée. Fais une photo de cet écran pour la conceptrice, puis recharge la page.") + "\n\n" + g.crash
	cols := max(20, img.Bounds().Dx()/6-2)
	var out []string
	for _, l := range strings.Split(txt, "\n") {
		for len([]rune(l)) > cols {
			r := []rune(l)
			out = append(out, string(r[:cols]))
			l = "  " + string(r[cols:])
		}
		out = append(out, l)
	}
	ebitenutil.DebugPrintAt(img, strings.Join(out, "\n"), 8, 8)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(s), float64(s))
	screen.DrawImage(img, op)
}
