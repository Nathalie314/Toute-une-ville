package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// drawFevePlanche : (captures, FEVEPLANCHE=1) les trésors du mois en grand sur fond crème, puis les décorations du
// musée : pour vérifier les dessins.
func (g *game) drawFevePlanche(dst *ebiten.Image) {
	e := g.sim.FeveNow()
	if e == nil {
		return
	}
	rect(dst, 0, 0, float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy()), rgb(0xfff8ea))
	w, h := float64(dst.Bounds().Dx())/cam.s, float64(dst.Bounds().Dy())/cam.s // (l'écran de l'interface)
	all := g.sim.FeveAll(e)
	cols := 8
	cw := w / float64(cols+1)
	for i, f := range all {
		x := cw * (float64(i%cols) + 1)
		y := 80 + float64(i/cols)*170
		feveIcon(dst, f.ID, x, y, 50)
		say(dst, f.Name, x, y+72, 18, false, 0, rgb(0x4a3a22))
	}
	for i, fam := range e.Fams {
		musDecoArt(dst, fam.ID, w*(float64(i)+0.5)/float64(len(e.Fams)), h-130, 1.4)
	}
}
