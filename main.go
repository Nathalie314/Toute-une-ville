package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"ville/sim"
	"ville/tr"
)

// Toute une Ville — un jeu de gestion où l'on construit Clairbourg,
// lieu après lieu, en commençant par la ferme.

var errQuit = errors.New("quitter")

// scr : taille de l'écran. L'interface fait toujours 1080 unités de haut.
var scr struct {
	W, H   float64 // pixels
	S      float64 // pixels par unité
	K      float64 // sur-échantillonnage du dessin (anticrénelage)
	VW, VH float64 // taille en unités
	Small  bool    // petit écran (téléphone dans le navigateur) : textes d'aide plus gros
}

type scene int

const (
	sceneMap scene = iota
	scenePlace
)

type panel int

const (
	panelNone panel = iota
	panelMairie
	panelWardrobe
	panelWelcome
	panelHelp
	panelReset
	panelBadges
	panelBuy
	panelPoints
	panelLang
	panelGains
	panelPlaceHelp // le « ? » d'un lieu : comment fonctionne ce lieu
	panelQuit      // « Quitter le jeu ? » (Échap)
	panelTempWarn  // le jeu a été lancé depuis le zip : extraire d'abord
	panelStart     // première partie : « Bienvenue… » (Jouer ou Tutoriel)
	panelPolice    // le parking du commissariat : les patrouilles
	panelPoliceTuto
	panelPrison      // la prison : les améliorations (points d'école)
	panelCaserne     // la caserne : la prévention (PPI), les camions
	panelBiblio      // la bibliothèque : les tables, l'échange des livres
	panelHistory     // l'historique : les 10 derniers événements (touche J, kiosque à journaux)
	panelZooInfo     // le pupitre d'un enclos du zoo : les nouvelles, les animaux
	panelRebalance   // (25/12) une seule fois : le jeu a été rééquilibré, on conseille de recommencer
	panelFeves       // (26/12) l'album des fèves (les fêtes du mois)
	panelFirstPoint  // (27/12) « Bravo ! Tu as gagné ton premier point… » (first_point.go)
	panelFeveAnnonce // (28/12) la fête du mois, à la première connexion du mois (feves_annonce.go)
	panelFret        // (30/12) le bureau du fret de l'aéroport : les avions et leurs clients (fret_draw.go)
)

type button struct {
	x, y, w, h float64
	fn         func()
	danger     bool // pas d'activation « en restant dessus » (quitter, tout effacer)
}

type game struct {
	crash         string     // l'erreur qui a arrêté le jeu (crash.go)
	wheelAcc      float64    // crans de molette pas encore utilisés par une liste
	light         bool       // « Image légère » : pas de sur-échantillonnage (gardé dans la sauvegarde)
	windowed      bool       // PC : le joueur préfère jouer en fenêtre (gardé dans la sauvegarde)
	lastPlace     *sim.Place // le dernier lieu visité (Tab sur la carte y ramène)
	mapHover      string     // carte : le lieu sous la main ou la souris (un chiffre en fait un favori)
	idlePos       sim.V      // (26/12) où le personnage s'est arrêté, et depuis combien de temps (la bulle du nom)
	idleT         float64
	sim           *sim.Game
	scene         scene
	panel         panel
	helpPage      int      // page de l'aide (petits écrans : l'aide tient sur plusieurs pages)
	helpTab       int      // onglet de l'aide de la carte : 0 l'aide, 1 les touches du clavier
	schoolTab     int      // onglet du « ? » de l'école : 0 l'école, 1 à 4 les usages des points de chaque niveau (21/12)
	polSel        int      // menu des patrouilles : la voiture choisie (1, 2…)
	polSlot       int      // … et sa case (0 ou 1)
	polScroll     int      // … l'ascenseur des voitures
	polScrollR    int      // … celui des lieux (quand ils ne tiennent plus)
	polTuto       int      // tutoriel du commissariat : 0 la question, puis la page
	polTab        int      // menu du commissariat : 0 les patrouilles, 1 la vidéosurveillance
	vidSel        int      // … le bureau de capitaine choisi (1, 2…)
	vidOpen       bool     // … son menu déroulant est ouvert
	vidScrollR    int      // … l’ascenseur de ses lieux (29/12 : trop de lieux, les boutons devenaient des traits)
	polZoneIn     bool     // le joueur est sur la case des patrouilles (le menu s'est ouvert)
	fretZoneIn    bool     // … sur la case du bureau du fret (aéroport)
	fretSel       int      // menu du fret : l'avion choisi (0…)
	fretTab       int      // … 0 mes clients, 1 négocier
	fretScroll    int      // … l'ascenseur de la liste
	fretPlace     string   // … le lieu choisi pour négocier ("" : la liste des lieux)
	fretConfirm   bool     // … la question « ce chargement sera perdu »
	fretConfirmIt sim.Item // … le client demandé (−1 : aucun)
	prisZoneIn    bool     // … sur la case des améliorations de la prison
	casZoneIn     bool     // … sur une case du hall de la caserne
	casTab        int      // menu de la caserne : 0 la prévention, 1 les camions
	bibZoneIn     bool     // … sur la case du guichet de la bibliothèque
	musZone       int      // (le musée) la vitrine devant laquelle on s'est arrêté (+1 ; 0 : aucune ; -1 : le guichet)
	badgeSect     string   // la page des badges : une seule vitrine ("" : toutes)
	zooLecIn      int      // zoo : le joueur est devant le pupitre de cet enclos (+1 ; 0 : aucun)
	zooEnc        int      // … l'enclos dont la fenêtre est ouverte
	zooTab        int      // … son onglet : 0 les nouvelles, 1 les animaux
	zooSp         int      // … l'espèce choisie (onglet des animaux)
	worldCam      view     // la caméra du monde (pour cliquer sur un endroit du lieu)
	feveSpinAt    float64  // (fèves) le moment où la roue a été lancée
	// (le mot le plus proche du trésor dans sa page : feves_probe.go)
	feveWordKey, feveWordVal string
	fevePlanche              bool // (captures : la planche des trésors du mois)
	firstPtLevel             int  // (la page du premier point : son niveau)
	probeImg                 *ebiten.Image
	feveAng                  float64   // (fèves) l'angle de la roue
	gains                    gainsView // la page des gains par lieu (calculée à son ouverture)
	zoom                     float64
	camPos                   V
	t                        float64

	parts      []particle
	toasts     []toastMsg
	snd        *soundBank
	saveT      float64
	scroll     float64
	barDrag    bool // on tient l'ascenseur d'une liste (page des badges)
	walkHeld   bool // souris tenue : on marche vers walkTarget (fixé au clic, tant qu'elle ne bouge pas)
	walkAnchor V    // où la souris a été enfoncée (pixels d'écran)
	walkSnap   bool // le point visé est le centre d'un téléporteur (on s'y arrête pile, même au doigt)
	walkTarget V
	bubble     string // le lieu dont la bulle des achats est ouverte (carte, clic sur le macaron « ! »)
	bubbleAt   V

	btns    []button
	mouse   V // position de la souris en unités d'interface
	pressUI bool
	welcome struct {
		amount, secs float64
	}
	pending              map[string]int // points de l'école choisis mais pas encore validés
	ptsTab               int            // onglet des points (primaire…)
	ptsPlace             string         // lieu choisi dans l'onglet
	ptsScroll            int            // ascenseur de la liste des lieux (points)
	bijPtsScroll         int            // (13/12) ascenseur horizontal des zones de la bijouterie (points)
	casScroll            int            // ascenseur de la liste des lieux (caserne, prévention)
	gainScroll           int            // ascenseur du tableau des gains
	ambiT                float64        // écran Personnage : temps appuyé sur « Ambidextre »
	seenPark, seenCart   map[string]int // supermarché, Palais : clients refusés déjà signalés
	refusedAt            float64
	refusedWhat          string
	busT                 float64   // attente sur un téléporteur de l'hélicoptère
	vestDone             bool      // la page « Personnage » s'est ouverte au vestiaire (on attend qu'il en sorte)
	kioskDone            bool      // l'historique s'est ouvert au kiosque à journaux (on attend qu'il en sorte)
	hand                 handState // la main (menus au clavier)
	panelBtn0            int       // premier bouton de la fenêtre ouverte
	lastPay              float64
	coinSnd              float64
	shots                *shotScript
	typed                []rune // caractères tapés à cette image
	saveShots            *saveShots
	capName              string
	helpSeen             bool
	langThenHelp         bool // premier lancement : après le choix de la langue, l'aide
	quit                 bool
	lastTick             time.Time             // horloge du dernier Update (le temps du jeu suit le temps réel)
	lag                  float64               // retard du jeu sur l'horloge (secondes)
	tuto                 int                   // étape du tutoriel (tuto.go ; 0 : pas de tutoriel)
	tutoBase             int                   // compteur au début de l'étape (clients servis, pousses…)
	tutoT                float64               // temps passé dans l'étape
	tutoReady            bool                  // tutoBase est à jour (après un chargement)
	panelRect            [4]float64            // la fenêtre ouverte (le tutoriel s'écrit dans sa barre de titre)
	tutoMairie, tutoVeil [4]float64            // le bouton de la mairie, le bandeau du veilleur (flèches du tutoriel)
	mapRects             map[string][4]float64 // carte : la tuile de chaque lieu (flèches du tutoriel)
	off                  *ebiten.Image
	buying               *sim.Place
}

func newGame() *game {
	g := &game{sim: sim.NewGame(), zoom: 1.15, scene: scenePlace}
	g.camPos = g.sim.Player.Pos
	return g
}

// ---------------------------------------------------------------- boucle

func (g *game) Update() error {
	const dt = 1.0 / 60
	g.sim.SetToday(feveToday()) // (les fèves : la date du site du jeu, sinon de l'horloge)
	if g.saveShots != nil {
		return g.saveShots.update(g)
	}
	if g.shots != nil {
		return g.shots.update(g)
	}
	if g.crash != "" {
		return nil // (l'écran d'erreur reste affiché)
	}
	defer g.catch("Update")
	if g.quit {
		return errQuit
	}
	if ebiten.IsWindowBeingClosed() {
		g.save()
		return errQuit
	}
	// le temps du jeu suit l'horloge : un appareil qui n'arrive pas à dessiner 60 images
	// par seconde (téléphone) fait plusieurs pas de simulation d'un coup, au lieu de
	// tourner au ralenti (au plus 10 par appel ; une longue pause n'est pas rattrapée ;
	// un appel de rattrapage du navigateur, déjà compté, n'avance pas le jeu)
	now := time.Now()
	// (30/12, demande) le navigateur arrête le jeu quand sa page est cachée (autre onglet, écran éteint, autre
	// application) : au retour, après plus de 2 minutes, ce temps compte comme une absence (veilleur de nuit)
	if !g.lastTick.IsZero() && g.shots == nil {
		if gap := now.Sub(g.lastTick).Seconds(); gap > 120 {
			amount, secs := g.sim.Resume(g.lastTick.Unix(), now.Unix())
			if secs > 120 {
				g.welcome.amount, g.welcome.secs = amount, secs
				g.openPanel(panelWelcome)
			}
			g.save()
		}
	}
	n := 1
	real := dt // (le temps vraiment écoulé depuis l'image d'avant : le personnage et la caméra le suivent)
	if !g.lastTick.IsZero() {
		real = math.Min(0.1, now.Sub(g.lastTick).Seconds())
		g.lag += math.Min(0.25, now.Sub(g.lastTick).Seconds())
		most := 10
		if isWeb {
			// (22/12, iPad : « lenteur, image saccadée ») : au navigateur, 4 pas au plus par image ; au-delà,
			// le rattrapage prenait tant de temps que l'image suivante arrivait encore plus tard (cercle vicieux)
			most = 4
		}
		n = max(0, min(most, int(math.Floor(g.lag/dt+0.5)))) // (arrondi : un léger flottement de l'horloge ne saccade pas)
		g.lag = math.Max(-dt, math.Min(dt, g.lag-float64(n)*dt))
	}
	g.lastTick = now
	if pp := g.sim.Player.Pos; math.Hypot(pp.X-g.idlePos.X, pp.Y-g.idlePos.Y) > 2 {
		g.idlePos, g.idleT = pp, 0
	} else {
		g.idleT += real
	}
	step := float64(n) * dt
	g.t += step
	// (18/12, une testeuse sur iPhone : « les déplacements du personnage sont hachés », avec des chaussures
	// rapides) : le personnage avançait par pas de simulation entiers (0, 1 ou 2 selon l'image) ; il avance
	// maintenant selon le temps réel, d'un mouvement régulier, comme la caméra qui le suit
	g.input(real)
	g.updateBus(step)
	for i := 0; i < n; i++ {
		g.sim.Step(dt)
		g.handleEvents()
	}
	g.updateTuto(step)
	g.checkFirstPoint()
	g.checkFeveAnnounce()
	g.updateParticles(step)
	if g.scene == scenePlace && g.sim.Cur != nil {
		g.updateCamera(g.sim.Cur, real)
	}
	g.saveT += step
	if g.saveT > 20 {
		g.save()
	}
	return nil
}

func (g *game) input(dt float64) {
	pollPointer() // (souris ou doigt)
	mx, my := pointerPos()
	g.mouse = V{X: float64(mx) / scr.S, Y: float64(my) / scr.S}
	g.updateHand(dt)
	// plein écran
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) || (inpututil.IsKeyJustPressed(ebiten.KeyEnter) && ebiten.IsKeyPressed(ebiten.KeyAlt)) {
		g.toggleWindow()
	}
	// les caractères tapés (et non la position des touches : sur un clavier AZERTY,
	// la touche « , ? » est à la place du M d'un clavier anglais)
	g.typed = ebiten.AppendInputChars(g.typed[:0])
	if g.typedAny('m', 'M') {
		g.toggleMute()
	}
	// $ : la gestion de l'argent (le tableau des gains, comme un clic sur l'argent)
	if g.typedAny('$') && g.panel == panelNone && !g.tutoLock() {
		g.openGains()
	}
	// clics sur les boutons (ceux dessinés à l'image précédente)
	if pointerJustPressed() {
		g.pressUI = false
		for i := len(g.btns) - 1; i >= 0; i-- {
			b := g.btns[i]
			if g.mouse.X >= b.x && g.mouse.X <= b.x+b.w && g.mouse.Y >= b.y && g.mouse.Y <= b.y+b.h {
				g.pressUI = true
				g.snd.play(sClick)
				if b.fn != nil {
					b.fn()
				}
				break
			}
		}
		if g.panel != panelNone {
			g.pressUI = true
		}
		if !g.pressUI {
			g.bubble = "" // (un clic à côté ferme la bulle des achats)
		}
	}
	_, wy := ebiten.Wheel()
	// (28/12, sa testeuse puis sa belle-mère dans le navigateur : « il n'y a que 2 niveaux de zoom » à la molette) :
	// certaines souris, et les navigateurs, envoient pour un seul cran une grosse valeur (3, voire 100) : le zoom
	// sautait d'un bout à l'autre ; un cran compte maintenant pour un seul pas, comme les touches + et -
	if wy != 0 {
		wy = math.Max(-1, math.Min(1, wy))
	}
	wy += pinchZoom() // (deux doigts : on zoome en pinçant)
	g.wheelAcc += wy  // (pour les listes des fenêtres, lues au dessin)
	// Tab : la carte de la ville (et retour au lieu) ; Échap : fermer une fenêtre
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		switch {
		case g.panel != panelNone:
			g.closePanel()
		case g.scene == scenePlace:
			g.goMap()
		case g.scene == sceneMap && g.lastPlace != nil && g.lastPlace.Owned:
			g.goPlace(g.lastPlace)
		}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && g.panel != panelNone {
		g.closePanel()
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && !isWeb {
		g.openPanel(panelQuit) // Échap, rien d'ouvert : quitter ?
	}
	// l'aide : la touche « , ? » (avec ou sans majuscule), aussi sur la carte
	if g.panel == panelNone && (g.typedAny(',', '?') || inpututil.IsKeyJustPressed(ebiten.KeyF1)) && !g.tutoLock() {
		g.openHelp()
	}
	if g.panel != panelNone {
		// (21/12 : un seul cran par image, certaines souris en envoient plusieurs d'un coup)
		g.scroll -= math.Max(-1, math.Min(1, wy)) * 60
		g.sim.MovePlayer(V{}, dt)
		return
	}
	if g.scene == scenePlace {
		if inpututil.IsKeyJustPressed(ebiten.KeyB) {
			g.badgeSect = ""
			g.openPanel(panelBadges)
		}
		// zoom : molette, ou + et - au clavier
		if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
			wy++
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) || inpututil.IsKeyJustPressed(ebiten.Key6) {
			wy--
		}
		minZ := 0.6
		if g.sim.Cur != nil && (g.sim.Cur.ID == "parc" || g.sim.Cur.ID == "zoo" || g.sim.Cur.ID == "aqua" || g.sim.Cur.ID == "mine" || g.sim.Cur.ID == "bijouterie" || g.sim.Cur.ID == "japon" || g.sim.Cur.ID == "fleuriste" || g.sim.Cur.ID == "sylvi" || g.sim.Cur.ID == "papeterie" || g.sim.Cur.ID == "bricolage" || g.sim.Cur.ID == "meubles" || g.sim.Cur.ID == "hotel" || g.sim.Cur.ID == "grand" || g.sim.Cur.ID == "italien" || g.sim.Cur.ID == "aeroport" || g.sim.Cur.ID == "animalerie" || g.sim.Cur.ID == "veto" || g.sim.Cur.ID == "cirque" || g.sim.Cur.ID == "musee" || g.sim.Cur.ID == "teinturerie" || g.sim.Cur.ID == "parfumerie" || g.sim.Cur.ID == "filature" || g.sim.Cur.ID == "mode" || g.sim.Cur.ID == "pharma" || g.sim.Cur.ID == "hopital") {
			minZ = 0.2 // (le parc, le zoo, la bijouterie… sont immenses : on peut reculer bien plus)
		}
		g.zoom = math.Max(minZ, math.Min(1.9, g.zoom*math.Pow(1.1, wy)))
		dir := V{}
		k := ebiten.IsKeyPressed
		if k(ebiten.KeyArrowUp) || k(ebiten.KeyW) || k(ebiten.KeyZ) {
			dir.Y--
		}
		if k(ebiten.KeyArrowDown) || k(ebiten.KeyS) {
			dir.Y++
		}
		if k(ebiten.KeyArrowLeft) || k(ebiten.KeyA) || k(ebiten.KeyQ) {
			dir.X--
		}
		if k(ebiten.KeyArrowRight) || k(ebiten.KeyD) {
			dir.X++
		}
		if !pointerPressed() {
			g.walkHeld = false
		}
		if dir.Len() == 0 && pointerPressed() && !g.pressUI {
			// on va vers la souris (ou vers le doigt)
			// (21/12, demande d'un testeur : la caméra suit le personnage, donc le point visé
			// glissait sous la souris immobile) on garde le point visé au moment du clic tant que
			// la souris ne bouge pas ; sur un téléporteur, on vise son centre (on s'y arrête pile)
			// (22/12, une testeuse sur iPad : « mon personnage se bloque, je dois lever le doigt et rappuyer ») :
			// au doigt, le point visé suit le doigt à chaque image, comme un joystick (un doigt immobile = on
			// continue d'avancer dans sa direction) ; seul le centre d'un téléporteur reste fixe
			mx, my := pointerPos()
			touch := len(touchIDs) > 0
			if !g.walkHeld || (touch && !g.walkSnap) || math.Hypot(float64(mx)-g.walkAnchor.X, float64(my)-g.walkAnchor.Y) > 25*scr.S {
				g.walkHeld = true
				g.walkSnap = false
				g.walkAnchor = V{X: float64(mx), Y: float64(my)}
				g.walkTarget = g.worldView(1).toLogical(float64(mx), float64(my))
				if p := g.sim.Cur; p != nil && g.scene == scenePlace {
					for _, bd := range g.busDests(p) {
						if bd.zone.Has(g.walkTarget) && !bd.here {
							g.walkTarget = bd.zone.C()
							g.walkSnap = true
						}
					}
				}
			}
			target := g.walkTarget
			d := target.Sub(g.sim.Player.Pos)
			if d.Len() > 12 {
				dir = d.Mul(1 / math.Max(d.Len(), 60))
			}
		}
		if dir.Len() > 1 {
			dir = dir.Norm()
		}
		if g.isoHere() && dir.Len() > 0 { // flèche vers le haut de l'écran : vers le haut du losange
			l := dir.Len()
			x, y := isoInv(dir.X, dir.Y)
			dir = V{X: x, Y: y}.Norm().Mul(l)
		}
		g.sim.MovePlayer(dir, dt)
	}
}

// openHelp : dans un lieu, le « ? » explique ce lieu ; sur la carte de la ville, comment jouer.
func (g *game) openHelp() {
	if g.scene == scenePlace && g.sim.Cur != nil {
		g.openPanel(panelPlaceHelp)
		return
	}
	g.openPanel(panelHelp)
}

func (g *game) openPanel(p panel) {
	g.panel = p
	g.scroll = 0
	g.helpPage = 0
}

func (g *game) closePanel() {
	if g.panel == panelTempWarn { // (l'avertissement passe avant : on rouvre ce qu'il cachait)
		switch {
		case g.langThenHelp:
			g.openPanel(panelLang)
			return
		case g.welcome.secs > 120:
			g.openPanel(panelWelcome)
			return
		}
	}
	if g.panel == panelLang && g.langThenHelp {
		g.langThenHelp = false
		if g.tuto == tutoWelcome {
			g.openPanel(panelStart)
		} else {
			g.openPanel(panelHelp)
		}
		return
	}
	if g.panel == panelStart { // (fermer la bienvenue : on joue, sans tutoriel)
		g.tuto = 0
	}
	g.panel = panelNone
	g.pending = nil
	g.save()
}

func (g *game) goMap() {
	if g.sim.Cur != nil {
		g.lastPlace = g.sim.Cur // (Tab sur la carte : on y retourne)
	}
	g.sim.Enter(nil)
	g.scene = sceneMap
	g.save()
}

func (g *game) goPlace(p *sim.Place) {
	g.bubble = ""
	g.sim.Enter(p)
	g.scene = scenePlace
	g.camPos = g.sim.Player.Pos
}

// toggleWindow : plein écran ou fenêtre (F11, ou le bouton de la carte) ; le choix est gardé.
func (g *game) toggleWindow() {
	full := !ebiten.IsFullscreen()
	ebiten.SetFullscreen(full)
	g.windowed = !full
	g.save()
}

func (g *game) toggleMute() {
	g.snd.muted = !g.snd.muted
}

// ---------------------------------------------------------------- dessin

// Draw dessine tout dans une image deux fois plus grande que l'écran puis la
// réduit : c'est l'anticrénelage, bien plus rapide que de lisser chaque forme.
func (g *game) Draw(screen *ebiten.Image) {
	if g.crash != "" {
		g.drawCrash(screen)
		return
	}
	defer g.catch("Draw")
	k := 2.0
	if scr.H > 1500 {
		k = 1.5
	}
	if scr.H > 2200 || (isWeb && ebiten.Monitor().DeviceScaleFactor() >= 1.75) {
		// (écran déjà très fin, téléphone ou tablette : pas de sur-échantillonnage,
		// quatre fois moins de points à dessiner, et la différence ne se voit pas)
		k = 1
	}
	if g.light {
		k = 1 // « Image légère » : quatre fois moins de points à dessiner (ordinateurs peu puissants)
	}
	scr.K = k
	w, h := int(math.Ceil(scr.W*k)), int(math.Ceil(scr.H*k))
	if g.off == nil || g.off.Bounds().Dx() != w || g.off.Bounds().Dy() != h {
		if g.off != nil {
			g.off.Deallocate()
		}
		g.off = ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
	}
	dst := g.off
	dst.Clear()
	g.btns = g.btns[:0]
	g.panelBtn0 = 0
	ui := view{s: scr.S * k}
	if g.scene == scenePlace && g.sim.Cur != nil {
		g.drawWorld(dst, g.sim.Cur)
		cam = ui
		g.drawHUD(dst)
	} else {
		cam = ui
		g.drawMap(dst)
		if g.tutoLock() && g.panel == panelNone { // (tutoriel : seule la ferme se clique)
			r := g.mapRects["ferme"]
			keep := g.btns[:0]
			for _, b := range g.btns {
				if b.x == r[0] && b.y == r[1] {
					keep = append(keep, b)
				}
			}
			g.btns = keep
		}
	}
	cam = ui
	g.drawToasts(dst)
	switch g.panel {
	case panelMairie:
		g.drawMairiePanel(dst)
	case panelWardrobe:
		g.drawWardrobePanel(dst)
	case panelWelcome:
		g.drawWelcome(dst)
	case panelHelp:
		g.drawHelp(dst)
	case panelHistory:
		g.drawHistoryPanel(dst)
	case panelPlaceHelp:
		g.drawPlaceHelp(dst)
	case panelQuit:
		g.drawQuitPanel(dst)
	case panelTempWarn:
		g.drawTempWarn(dst)
	case panelReset:
		g.drawReset(dst)
	case panelRebalance:
		g.drawRebalance(dst)
	case panelBadges:
		g.drawBadges(dst)
	case panelBuy:
		g.drawBuyPlace(dst)
	case panelPoints:
		g.drawPointsPanel(dst)
	case panelLang:
		g.drawLangPanel(dst)
	case panelGains:
		g.drawGains(dst)
	case panelStart:
		g.drawStart(dst)
	case panelPolice:
		g.drawPolicePanel(dst)
	case panelPoliceTuto:
		g.drawPoliceTuto(dst)
	case panelPrison:
		g.drawPrisonPanel(dst)
	case panelCaserne:
		g.drawCasernePanel(dst)
	case panelBiblio:
		g.drawBiblioPanel(dst)
	case panelZooInfo:
		g.drawZooInfo(dst)
	case panelFeves:
		g.drawFevesPanel(dst)
	case panelFirstPoint:
		g.drawFirstPoint(dst)
	case panelFret:
		g.drawFretPanel(dst)
	case panelFeveAnnonce:
		g.drawFeveAnnounce(dst)
	}
	g.drawHiddenFeve(dst) // (la fève du jour, si elle se cache dans ce qui est affiché)
	if capStudio != "" {
		g.drawStudio(dst)
	}
	g.drawTuto(dst)
	g.drawHand(dst)
	if g.fevePlanche {
		g.drawFevePlanche(dst)
	}
	g.wheelAcc = 0 // (un cran de molette ne sert qu'une fois)
	flush()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1/k, 1/k)
	screen.DrawImage(dst, op)
	if g.capName != "" {
		saveScreenshot(screen, g.capName)
		g.capName = ""
	}
}

func (g *game) Layout(ow, oh int) (int, int) {
	return ow, oh
}

func (g *game) LayoutF(ow, oh float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	w, h := ow*s, oh*s
	scr.W, scr.H = w, h
	scr.S = h / 1080
	scr.VW, scr.VH = w/scr.S, 1080
	scr.Small = isWeb && oh < 600
	return w, h
}

func (g *game) addButton(x, y, w, h float64, fn func()) {
	g.btns = append(g.btns, button{x: x, y: y, w: w, h: h, fn: fn})
}

func (g *game) hover(x, y, w, h float64) bool {
	return g.mouse.X >= x && g.mouse.X <= x+w && g.mouse.Y >= y && g.mouse.Y <= y+h
}

// ---------------------------------------------------------------- lancement

func main() {
	capDir := flag.String("captures", "", "dossier de captures (développement)")
	windowed := flag.Bool("fenetre", false, "démarrer en fenêtre")
	flag.Parse()
	startFeveClock()

	g := newGame()
	g.snd = newSoundBank()
	if *capDir == "" {
		g.load()
	} else {
		g.shots = newShotScript(*capDir)
		if f := os.Getenv("CAPSAVE"); f != "" {
			g.saveShots = newSaveShots(*capDir, f)
		}
	}

	ebiten.SetWindowTitle("Toute une Ville")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowIcon([]image.Image{appIcon()})
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetTPS(60)
	if isWeb {
		// (18/12) dans un navigateur : une mise à jour par image affichée (sinon, quand l'image n'arrive pas
		// pile toutes les 1/60 s, deux mises à jour tombent sur la même image puis aucune : ça saccade ;
		// la simulation suit toujours l'horloge, voir Update)
		ebiten.SetTPS(ebiten.SyncWithFPS)
	}
	ebiten.SetWindowSize(1280, 720)
	if isWeb {
		onPageHide(g.save) // (navigateur : on enregistre quand on quitte la page)
	} else if *capDir == "" && !*windowed && !g.windowed {
		ebiten.SetFullscreen(true)
	} else if *capDir == "" {
		ebiten.SetWindowSize(1600, 900) // (en fenêtre : le choix du joueur est gardé)
	} else {
		ebiten.SetWindowSize(1600, 900)
		var w, h int // CAPWIN=1200x900 : une autre taille de fenêtre (captures : écran d'iPad…)
		if n, _ := fmt.Sscanf(os.Getenv("CAPWIN"), "%dx%d", &w, &h); n == 2 {
			ebiten.SetWindowSize(w, h)
		}
	}
	if os.Getenv("TR_LANGUE") != "" { // outil de traduction : jouer dans une langue et noter ce qui manque
		tr.Set(os.Getenv("TR_LANGUE"))
		tr.Track()
	}
	err := ebiten.RunGame(g)
	if os.Getenv("TR_LANGUE") != "" {
		if f := os.Getenv("TR_MANQUANTS"); f != "" {
			_ = os.WriteFile(f, []byte(strings.Join(tr.Missing(), "\n")+"\n"), 0o644)
		}
	}
	if err != nil && err != errQuit && err != errDone {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// appIcon : une petite maison sur fond vert.
func appIcon() image.Image {
	const n = 64
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			c := color.RGBA{0x6c, 0xb8, 0x4a, 255}
			dx, dy := float64(x)-31.5, float64(y)-31.5
			if math.Hypot(dx, dy) > 31 {
				c = color.RGBA{}
			}
			// toit
			if y >= 12 && y < 32 && math.Abs(dx) < float64(y-12)*1.1+2 {
				c = color.RGBA{0xc0, 0x39, 0x2b, 255}
			}
			// murs
			if y >= 32 && y < 52 && math.Abs(dx) < 18 {
				c = color.RGBA{0xf3, 0xea, 0xd8, 255}
				if y >= 38 && math.Abs(dx) < 5 {
					c = color.RGBA{0x8a, 0x5a, 0x33, 255}
				}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

var _ = time.Now

// typedAny : un de ces caractères a-t-il été tapé à cette image ?
func (g *game) typedAny(rs ...rune) bool {
	for _, t := range g.typed {
		for _, r := range rs {
			if t == r {
				return true
			}
		}
	}
	return false
}
