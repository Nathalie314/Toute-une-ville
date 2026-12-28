package main

import (
	"errors"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"ville/sim"
)

// Mode « captures » (développement) : un joueur automatique joue en accéléré,
// puis on enregistre des images des différents écrans.

var errDone = errors.New("fini")

type shotScript struct {
	dir   string
	step  int
	bot   *sim.Bot
	frame int
}

func newShotScript(dir string) *shotScript {
	return &shotScript{dir: dir, bot: &sim.Bot{}}
}

func saveScreenshot(img *ebiten.Image, name string) {
	f, err := os.Create(name)
	if err != nil {
		return
	}
	defer f.Close()
	_ = png.Encode(f, img)
}

func envF(k string, d float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(k), 64); err == nil {
		return v
	}
	return d
}

func (s *shotScript) update(g *game) error {
	if g.capName != "" {
		return nil
	}
	s.frame++
	cap := func(n string) { g.capName = s.dir + "/" + n + ".png" }
	switch s.step {
	case 0:
		// début de partie
		g.openPanel(panelHelp)
		cap("01_aide")
	case 1:
		g.closePanel()
		for i := 0; i < 90; i++ {
			g.sim.Step(1.0 / 60)
			g.handleEvents()
			g.updateParticles(1.0 / 60)
		}
		g.camPos = g.sim.Player.Pos
		cap("02_debut")
	case 2:
		// on joue en accéléré
		mins := envF("MINUTES", 25)
		if v := envF("SECONDES", 0); v > 0 {
			mins = v / 60
		}
		for g.sim.T < mins*60 {
			s.bot.Step(g.sim, 1.0/30)
			g.sim.Step(1.0 / 30)
			g.sim.Events = g.sim.Events[:0]
		}
		g.parts = nil
		for i := 0; i < 60; i++ {
			s.bot.Step(g.sim, 1.0/60)
			g.sim.Step(1.0 / 60)
			g.t += 1.0 / 60
			g.handleEvents()
			g.updateParticles(1.0 / 60)
			g.updateCamera(g.sim.Cur, 1)
		}
		cap("03_ferme")
	case 3:
		if os.Getenv("FEVESHOTS") != "" { // (26/12) les fèves seulement
			s.step = 24
			break
		}
		g.zoom = 0.6
		g.updateCamera(g.sim.Cur, 1)
		cap("04_ferme_large")
	case 4:
		g.zoom = 1.15
		cap("05_ferme_zoom")
	case 5:
		g.closePanel()
		g.goMap()
		cap("06_carte")
	case 6:
		g.openPanel(panelMairie)
		cap("07_mairie")
	case 7:
		g.openPanel(panelWardrobe)
		cap("08_vetements")
	case 8:
		g.openPanel(panelReset)
		cap("10_remise_a_zero")
	case 9:
		g.welcome.amount, g.welcome.secs = 1234, 3*3600+720
		g.openPanel(panelWelcome)
		cap("09_retour")
	case 10:
		g.openPanel(panelBadges)
		cap("12_badges")
	case 11:
		g.closePanel()
		g.sim.Money += g.sim.Place("super").Price
		g.buying = g.sim.Place(envS("CAPBUY", "super"))
		g.openPanel(panelBuy)
		cap("12b_achat")
	case 12:
		// le supermarché
		g.closePanel()
		sup := g.sim.Place("super")
		g.sim.BuyPlace(sup)
		g.goPlace(g.sim.Places[0])
		end := g.sim.T + envF("SUPERMIN", 15)*60
		for g.sim.T < end {
			s.bot.Step(g.sim, 1.0/30)
			g.sim.Step(1.0 / 30)
			g.sim.Events = g.sim.Events[:0]
		}
		g.updateCamera(g.sim.Cur, 1)
		g.camPos = g.sim.Place("ferme").Station("quai").Body.C()
		cap("13_ferme_quai")
	case 13:
		g.goPlace(g.sim.Place("super"))
		for i := 0; i < 120; i++ {
			s.bot.Step(g.sim, 1.0/60)
			g.sim.Step(1.0 / 60)
			g.t += 1.0 / 60
			g.handleEvents()
			g.updateParticles(1.0 / 60)
			g.updateCamera(g.sim.Cur, 1)
		}
		cap("14_super")
	case 14:
		g.zoom = 0.6
		g.updateCamera(g.sim.Cur, 1)
		cap("15_super_large")
	case 15:
		g.zoom = 1.15
		g.goMap()
		cap("16_carte")
	case 16:
		for _, id := range []string{"ecole", "boulangerie", "glacier"} {
			pl := g.sim.Place(id)
			g.sim.Money += pl.Price
			g.sim.BuyPlace(pl)
		}
		end := g.sim.T + envF("SUPERMIN", 15)*60
		g.goPlace(g.sim.Places[0])
		for g.sim.T < end {
			s.bot.Step(g.sim, 1.0/30)
			g.sim.Step(1.0 / 30)
			g.sim.Events = g.sim.Events[:0]
		}
		g.zoom = 0.45
		g.updateCamera(g.sim.Cur, 1)
		cap("17_ferme_entiere")
	case 17:
		g.zoom = 0.6
		g.goPlace(g.sim.Place("boulangerie"))
		g.updateCamera(g.sim.Cur, 1)
		cap("18_boulangerie")
	case 18:
		g.goPlace(g.sim.Place("glacier"))
		g.updateCamera(g.sim.Cur, 1)
		cap("19_glacier")
	case 19:
		g.goPlace(g.sim.Place("ecole"))
		g.zoom = 0.55
		g.sim.Player.Pos = sim.V{X: sim.SchoolAccueil().C().X, Y: 1100}
		for i := 0; i < 8; i++ {
			g.updateCamera(g.sim.Cur, 1)
		}
		cap("19b_ecole")
	case 20:
		g.zoom = 1.15
		g.sim.Player.Pos = g.sim.Place("ecole").Rooms[0].Body.C()
		for i := 0; i < 8; i++ {
			g.updateCamera(g.sim.Cur, 1)
		}
		cap("19c_classe")
	case 21:
		g.sim.Levels["pts.ouvrier"] += 23
		g.sim.Levels["pts.marketing"] += 7
		g.sim.Levels["pts.comptable"] += 2
		g.goMap()
		g.openPanel(panelPoints)
		g.pending = map[string]int{"ferme.pts_agro": 10, "ferme.pts_cam_vit": 3, "super.pts_marketing": 1}
		cap("19d_points")
	case 22:
		g.closePanel()
		g.zoom = 1.15
		g.goPlace(g.sim.Place("ecole"))
		g.openPanel(panelHelp)
		cap("19e_aide_ecole")
	case 23:
		g.closePanel()
		g.openGains()
		cap("19f_gains")
	case 24:
		g.closePanel()
		g.resetGame()
		cap("11_apres_remise")
	case 25:
		g.goMap()
		if os.Getenv("CAPANNONCE") != "" { // (28/12) la fenêtre du début du mois
			g.sim.SetToday(os.Getenv("FEVES_DATE"))
			g.openPanel(panelFeveAnnonce)
			cap("f0_annonce")
			break
		}
		cap("f1_carte")
	case 26:
		g.openPanel(panelFeves)
		cap("f2_album_avant")
	case 27:
		gs := g.sim
		gs.Money += 1e7
		if ou := os.Getenv("FEVEOU"); ou != "" { // (essai des indices : la cachette imposée)
			gs.Feves.Ou, gs.Feves.X, gs.Feves.Y, gs.Feves.Onglet = ou, 0.62, 0.45, 3
			if p := gs.Place(strings.TrimPrefix(ou, "lieu:")); p != nil && strings.HasPrefix(ou, "lieu:") {
				gs.Feves.X, gs.Feves.Y = p.MinX()+(p.MaxX()-p.MinX())*0.55, p.Top+(p.H-p.Top)*0.4
			}
		}
		g.feveSpin()
		g.feveSpinAt = -10
		gs.FeveHint()
		gs.FeveHint()
		e := gs.FeveNow()
		for _, f := range e.Fams[1].Feves[:5] {
			gs.Feves.Trouve = append(gs.Feves.Trouve, f.ID)
		}
		gs.Feves.Trouve = append(gs.Feves.Trouve, e.Fams[0].Feves[2].ID, e.Fams[len(e.Fams)-1].Feves[4].ID)
		if len(e.Golds) > 0 { // (avril : pas d'or)
			gs.Feves.Trouve = append(gs.Feves.Trouve, e.Golds[0].ID)
		}
		if os.Getenv("FEVESTOUTES") != "" { // (toutes les fèves : pour les montrer)
			gs.Feves.Trouve = nil
			for _, f := range gs.FeveAll(e) {
				gs.Feves.Trouve = append(gs.Feves.Trouve, f.ID)
			}
		}
		cap("f3_album")
	case 28:
		g.closePanel()
		gs := g.sim
		gs.Feves.Ou, gs.Feves.X, gs.Feves.Y = "carte", 0.42, 0.55
		cap("f4_carte_feve")
	case 29:
		gs := g.sim
		g.goPlace(gs.Places[0])
		gs.Feves.Ou, gs.Feves.X, gs.Feves.Y = "lieu:ferme", gs.Player.Pos.X+160, gs.Player.Pos.Y-80
		g.camPos = gs.Player.Pos
		cap("f5_ferme_feve")
	case 30:
		gs := g.sim
		gs.Feves.Decos = map[string]int{"rois_cour": 1, "rois_ferme": 2, "rois_douceurs": 1, "rois_hiver": 3}
		for _, e := range sim.FeveEvents {
			for _, fam := range e.Fams {
				if gs.Feves.Decos[fam.ID] == 0 {
					gs.Feves.Decos[fam.ID] = 1
				}
			}
		}
		switch ou := os.Getenv("FEVEOU"); ou {
		case "aide", "aide:ecole": // (essai des indices : la page du trésor, sur son onglet)
			gs.Feves.Ou, gs.Feves.X, gs.Feves.Y = ou, 0.62, 0.45
			if ou == "aide" {
				g.openPanel(panelHelp)
				g.helpTab = g.feveTab()
			} else {
				g.goPlace(gs.Place("ecole"))
				g.openPanel(panelPlaceHelp)
				g.schoolTab = g.feveTab()
			}
		default:
			gs.Feves.Ou, gs.Feves.X, gs.Feves.Y = "aide", 0.8, 0.3
			g.openPanel(panelHelp)
		}
		cap("f6_aide_feve")
	case 31:
		gs := g.sim
		g.closePanel()
		g.goPlace(gs.Place("musee"))
		fid := os.Getenv("FEVESPOT")
		if fid == "" {
			fid = "rois_hiver"
		}
		sp := musDecoSpots()[fid]
		gs.Player.Pos = V{X: sp.x + 150, Y: sp.y + 60}
		g.camPos = V{X: sp.x, Y: sp.y}
		g.zoom = 0.7
		cap("f7_musee")
	case 32:
		g.sim.SetToday("2027-06-03")
		feveClock.fixed = "2027-06-03"
		g.zoom = 1
		g.goMap()
		g.openPanel(panelFeves)
		cap("f8_hors_fete")
	case 33:
		g.firstPtLevel = 0
		g.openPanel(panelFirstPoint)
		cap("f9_premier_point")
	case 34:
		g.firstPtLevel = 3
		cap("f9_premier_point_univ")
	case 35: // (la planche des trésors du mois, en grand, pour vérifier les dessins)
		if os.Getenv("FEVEPLANCHE") == "" {
			return errDone
		}
		g.closePanel()
		g.sim.SetToday(os.Getenv("FEVES_DATE"))
		g.fevePlanche = true
		cap("f10_planche")
	default:
		return errDone
	}
	s.step++
	return nil
}

func envS(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
