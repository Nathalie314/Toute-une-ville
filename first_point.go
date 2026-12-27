package main

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// (27/12, sa demande : « Quand un joueur gagne pour la première fois un point primaire, une page s'ouvre (où qu'il
// soit) et lui dit "Bravo ! Tu as gagné ton premier point primaire. Les points primaires permettent, entre autres,
// d'accélérer la caissière, les ouvriers, la vitesse de pousse des plantes, les drones, les camions..." Et en
// dessous, deux boutons : "Aller sur la page d'aide des points primaire" et "Continuer à jouer". S'il choisit le
// premier bouton, le joueur est téléporté à l'école et la page d'aide école primaire s'ouvre. Bien sûr, on fait la
// même chose avec le premier point collège, le premier point lycée et le premier point université »)

var firstPtTitle = []string{
	"Bravo ! Tu as gagné ton premier point primaire.",
	"Bravo ! Tu as gagné ton premier point collège.",
	"Bravo ! Tu as gagné ton premier point lycée.",
	"Bravo ! Tu as gagné ton premier point université.",
}

var firstPtText = []string{
	"Les points primaires permettent, entre autres, d'accélérer la caissière, les ouvriers, la vitesse de pousse des plantes, les drones, les camions...",
	"Les points collège permettent, entre autres, de faire revenir les clients plus vite, de leur faire acheter davantage, de recevoir plus de cadeaux, de rendre les clients des restaurants plus heureux...",
	"Les points lycée permettent, entre autres, de faire rapporter davantage chaque vente, d'avoir plus de temps pour les commandes, de s'assurer contre les incendies, de recevoir des pourboires...",
	"Les points université permettent, entre autres, de former les élèves plus vite et d'embaucher les métiers les plus qualifiés (pharmaciens, vétérinaires, commissaire, médecins...). Et la bibliothèque s'ouvre : elle t'est offerte !",
}

var firstPtButton = []string{
	"Aller sur la page d'aide des points primaire",
	"Aller sur la page d'aide des points collège",
	"Aller sur la page d'aide des points lycée",
	"Aller sur la page d'aide des points université",
}

// checkFirstPoint : ouvre la page au moment même où le premier point est gagné (sans couvrir les fenêtres du
// démarrage ; sa réponse : « Je veux le moment où le joueur gagne le premier point »).
func (g *game) checkFirstPoint() {
	gs := g.sim
	gs.FirstPointsInit()
	switch g.panel {
	case panelStart, panelWelcome, panelLang, panelTempWarn, panelRebalance, panelReset, panelQuit, panelFirstPoint:
		return
	}
	if l := gs.FirstPoint(); l >= 0 {
		g.firstPtLevel = l
		g.openPanel(panelFirstPoint)
		g.snd.play(sBadge)
	}
}

func (g *game) drawFirstPoint(dst *ebiten.Image) {
	l := g.firstPtLevel
	w, h := 1160.0, 560.0
	x, y := g.panelFrame(dst, "L'école", w, h)
	for i, s := range wrap(firstPtTitle[l], 34, w-100, true) {
		say(dst, s, x+w/2, y+60+float64(i)*46, 34, true, 0, rgb(0x2f7a3a))
	}
	for i, s := range wrap(firstPtText[l], 27, w-120, false) {
		say(dst, s, x+w/2, y+170+float64(i)*40, 27, false, 0, rgb(0x5a4a3a))
	}
	g.btn(dst, firstPtButton[l], x+30, y+h-170, 700, 76, 0x5b8bd9, true, func() {
		g.closePanel()
		if e := g.sim.Place("ecole"); e != nil && e.Owned {
			g.goPlace(e)
			g.openPanel(panelPlaceHelp)
			g.schoolTab = l + 1
		}
	})
	g.btn(dst, "Continuer à jouer", x+w-400, y+h-170, 370, 76, 0x2fa86b, true, func() { g.closePanel() })
}
