package main

import (
	"os"

	"ville/tr"

	"github.com/hajimehoshi/ebiten/v2"
)

// La fenêtre du début du mois (28/12, sa demande : « Le 1er jour du mois, quand le joueur se connecte, il faudrait
// qu'une fenêtre fasse la pub pour l'évènement. En janvier, ça commence par "Bonne année" puis un petit texte sympa et
// un bouton "Aller à la page évènement" ou "Jouer" si le joueur s'en fiche. ») Une seule fois par mois, à la première
// connexion du mois (sim.FeveAnnounce).

// feveHello : le premier mot de chaque fête, puis sa petite phrase.
var feveHello = map[string][2]string{
	"rois":    {"Bonne année !", "Pour bien commencer l'année, la galette des rois arrive à Clairbourg : le roi, la reine et leurs fèves se cachent partout en ville."},
	"fevrier": {"Vive février !", "Les crêpes sautent, les masques du carnaval sortent et les amoureux s'écrivent des mots doux."},
	"mars":    {"Le printemps arrive !", "Les fleurs se réveillent, les trèfles de la Saint-Patrick poussent et même le nombre pi fait la fête."},
	"avril":   {"Joyeuses Pâques !", "Les œufs en chocolat sont cachés dans toute la ville… et attention aux poissons d'avril !"},
	"mai":     {"Joli mois de mai !", "Le muguet porte bonheur, on fête les mamans, les abeilles butinent et on sort la nappe du pique-nique."},
	"juin":    {"Bonjour l'été !", "On fête les papas, la musique résonne dans les rues, les feux de la Saint-Jean s'allument et les mariés dansent."},
	"juillet": {"Vive les vacances !", "Les drapeaux flottent, les cyclistes du Tour filent et la plage t'attend."},
	"aout":    {"Bel été !", "On plante la tente, on regarde les étoiles filantes, les valises sont prêtes et la mer est belle."},
	"sept":    {"C'est la rentrée !", "Les cartables sont prêts, les vendangeurs remplissent leurs paniers, les champignons poussent et la brocante s'installe."},
	"oct":     {"Joyeux Halloween !", "Les citrouilles s'allument, les petits fantômes sortent, les savants font des expériences et on trinque à la fête de la bière."},
	"nov":     {"Bonjour novembre !", "On partage la dinde de Thanksgiving, les lampes de Diwali brillent, on fleurit les souvenirs et on souffle des bougies."},
	"dec":     {"Joyeuses fêtes !", "Le sapin brille, saint Nicolas passe avec son âne, les chandelles de Hanoukka s'allument et on attend les douze coups de minuit."},
}

// checkFeveAnnounce : ouvre la fenêtre de la fête du mois, une fois, sans couvrir une autre fenêtre ni le tutoriel.
func (g *game) checkFeveAnnounce() {
	if g.panel != panelNone || g.tuto > 0 || (g.shots != nil && os.Getenv("CAPANNONCE") == "") {
		return
	}
	if e := g.sim.FeveAnnounce(); e != nil {
		g.sim.FeveAnnounced()
		g.openPanel(panelFeveAnnonce)
		g.snd.play(sBadge)
	}
}

func (g *game) drawFeveAnnounce(dst *ebiten.Image) {
	e := g.sim.FeveNow()
	if e == nil {
		g.closePanel()
		return
	}
	w, h := 1160.0, 760.0
	x, y := g.panelFrame(dst, e.Name, w, h)
	hello := feveHello[e.ID]
	if hello[0] == "" {
		hello = [2]string{"C'est la fête !", ""}
	}
	say(dst, hello[0], x+w/2, y+70, 52, true, 0, rgb(0xc0392b))
	// les trésors du mois : le premier de chaque famille, et une fève d'or
	var ids []string
	for _, f := range e.Fams {
		ids = append(ids, f.Feves[0].ID)
	}
	if len(e.Golds) > 0 {
		ids = append(ids, e.Golds[0].ID)
	}
	for i, id := range ids {
		feveIcon(dst, id, x+w/2+(float64(i)-float64(len(ids)-1)/2)*150, y+190, 50)
	}
	yy := y + 290
	if e.Month == 1 {
		day := g.sim.Today()
		if len(day) >= 4 {
			say(dst, tr.F("Toute la ville te souhaite une belle année {année} !", "année", day[:4]), x+w/2, yy, 30, true, 0, rgb(0x3b2a10))
			yy += 50
		}
	}
	for _, l := range wrap(hello[1], 28, w-140, false) {
		say(dst, l, x+w/2, yy, 28, false, 0, rgb(0x5a4a3a))
		yy += 40
	}
	yy += 14
	for _, l := range wrap("Chaque jour, fais tourner la roue : un trésor se cache dans un de tes lieux ou une de tes pages. Trouve-le, et toute la ville gagne plus pendant tout le mois !", 26, w-140, false) {
		say(dst, l, x+w/2, yy, 26, false, 0, rgb(0x7a6a5a))
		yy += 38
	}
	g.btn(dst, "Aller à la page évènement", x+60, y+h-215, 560, 80, 0xe0802a, true, func() {
		g.panel = panelNone
		g.openPanel(panelFeves)
	})
	g.btn(dst, "Jouer", x+w-60-400, y+h-215, 400, 80, 0x2fa86b, true, g.closePanel)
}
