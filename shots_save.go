package main

import (
	"encoding/json"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"ville/sim"
	"ville/tr"
)

// Captures d'une vraie sauvegarde (développement) : CAPSAVE=fichier.json et
// -captures dossier. On charge la partie, on la laisse tourner un peu
// (CAPSEC secondes, 20 par défaut), puis on photographie chaque lieu : en
// entier, puis par morceaux (zoom CAPZOOM, 0,55 par défaut) de gauche à droite.
// CAPPLACES=boulangerie,glacier : seulement ces lieux.

type saveShots struct {
	dir   string
	queue []func(g *game) string
}

func newSaveShots(dir, file string) *saveShots {
	s := &saveShots{dir: dir}
	s.queue = append(s.queue, func(g *game) string {
		b, err := os.ReadFile(file)
		if err == nil {
			var f struct {
				Jeu *sim.Save `json:"jeu"`
			}
			if json.Unmarshal(b, &f) == nil && f.Jeu != nil {
				g.sim.Restore(f.Jeu, f.Jeu.Unix)
			}
		}
		for _, p := range g.sim.Places {
			g.sim.Enter(p)
			for t := 0.0; t < envF("CAPSEC", 20); t += 1.0 / 30 {
				g.sim.Step(1.0 / 30)
			}
			g.sim.Events = g.sim.Events[:0]
		}
		if os.Getenv("CAPTUTO") != "" { // CAPTUTO=1 : les écrans du tutoriel
			ferme, ecole := g.sim.Place("ferme"), g.sim.Place("ecole")
			s.queue = append(s.queue,
				func(g *game) string { g.newStart(); g.openPanel(panelStart); return "tuto_0_bienvenue" },
				func(g *game) string { g.panel = panelNone; g.setTuto(tutoMap); return "tuto_1_carte" },
				func(g *game) string { g.goPlace(ferme); g.zoom = 1.15; g.setTuto(tutoHarvest); return "tuto_2_recolte" },
				func(g *game) string { g.setTuto(tutoServe); return "tuto_4_client" },
				func(g *game) string { g.setTuto(tutoSchool); return "tuto_10_ecole" },
				func(g *game) string { g.goPlace(ecole); g.setTuto(tutoMairie); return "tuto_12_maison" },
				func(g *game) string {
					g.setTuto(tutoPoints)
					g.openPanel(panelMairie)
					g.ptsTab, g.ptsPlace = 0, "ferme"
					return "tuto_13_points"
				},
				func(g *game) string {
					g.closePanel()
					g.goPlace(ferme)
					g.setTuto(tutoVest)
					return "tuto_15_vestiaire"
				},
				func(g *game) string { g.setTuto(tutoWard); g.openPanel(panelWardrobe); return "tuto_16_perso" },
				func(g *game) string { g.closePanel(); g.setTuto(tutoMusee); return "tuto_14b_musee" },
				func(g *game) string { g.closePanel(); g.setTuto(tutoBravo); return "tuto_17_bravo" },
			)
			return ""
		}
		if os.Getenv("CAPPATROL") != "" {
			patrolAt = envF("CAPPATROL", 0.5)
		}
		if v := os.Getenv("CAPZOO"); v != "" { // CAPZOO=1 : un zoo tout équipé (2 : et le pupitre d'un enclos)
			g.sim.ZooShowcase()
			if v == "2" {
				e := g.sim.Place("zoo").Zoo.Encs[0]
				now := time.Now().Unix()
				e.News = append([]sim.ZooNews{{Unix: now - 20, K: sim.ZooNewsBorn, Sp: "zebre"}, {Unix: now - 400, K: sim.ZooNewsOld, Sp: "girafe", M: true, Kids: 3},
					{Unix: now - 900, K: sim.ZooNewsHunger, Sp: "antilope"}}, e.News...)
				if len(e.News) > sim.ZooNewsMax {
					e.News = e.News[:sim.ZooNewsMax]
				}
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("zoo"))
					g.zooEnc, g.zooTab, g.zooSp = 0, 0, 0
					g.openPanel(panelZooInfo)
					return "zoo_nouvelles"
				}, func(g *game) string { g.zooTab = 1; return "zoo_animaux" }, func(g *game) string { g.zooSp = 2; return "zoo_girafes" }, func(g *game) string { g.closePanel(); return "" })
			}
		}
		if os.Getenv("CAPEXO") != "" { // CAPEXO=1 : une ferme exotique toute équipée
			if os.Getenv("CAPEXOPAL") != "" { // (CAPEXOPAL=1 : avec le palais, pour la sève)
				g.sim.Place("palais").Owned = true
			}
			g.sim.ExoShowcase()
		}
		if os.Getenv("CAPFERME") != "" { // CAPFERME=1 : ma ferme toute équipée (le verger et son mûrier)
			g.sim.Showcase("ferme")
			if os.Getenv("CAPFERME") == "2" { // (2 : tous les lieux achetés, pour voir tous les quais)
				for _, q := range g.sim.Places {
					q.Owned = true
				}
			}
		}
		if os.Getenv("CAPPERLES") != "" { // CAPPERLES=1 : le port tout équipé, avec le parc à huîtres perlières (19/12)
			g.sim.Place("bijouterie").Owned = true
			g.sim.Showcase("port")
		}
		if v := os.Getenv("CAPWORK"); v != "" { // CAPWORK=cremerie : un atelier tout débloqué (et les lieux de ses parfums)
			g.sim.WorkshopShowcase(v, "port", "huilerie", "palais")
		}
		if os.Getenv("CAPRHUM") != "" { // CAPRHUM=1 : la réserve de canne, la palette, le pressoir et l'alambic à rhum
			g.sim.CapRhum()
		}
		if os.Getenv("CAPAQUA") != "" { // CAPAQUA=1 : un centre aquatique tout équipé
			g.sim.AquaShowcase()
		}
		if v := os.Getenv("CAPMINE"); v != "" { // CAPMINE=1 : une mine toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.MineShowcase(n)
		}
		if v := os.Getenv("CAPBIJOU"); v != "" { // CAPBIJOU=1 : une bijouterie toute équipée, et sa mine (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.BijShowcase(n)
		}
		if v := os.Getenv("CAPJAPON"); v != "" { // CAPJAPON=1 : un restaurant japonais tout équipé (2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			g.sim.JapShowcase(n)
		}
		if v := os.Getenv("CAPTEINT"); v != "" { // CAPTEINT=1 : une teinturerie toute équipée
			n, _ := strconv.Atoi(v)
			if n == 3 { // (3 : avec ma ferme, l'huilerie et le fleuriste, pour la cire, le brou et les réserves de fleurs)
				g.sim.Place("teinturerie").Owned = true
				for _, id := range []string{"ferme", "ferme", "huilerie", "huilerie"} {
					g.sim.Showcase(id)
				}
				g.sim.FleurShowcase(1)
				n = 1
			}
			g.sim.TeintShowcase(n)
		}
		if v := os.Getenv("CAPPARF"); v != "" { // CAPPARF=1 : une parfumerie toute équipée (3 : avec ses fournisseurs)
			n, _ := strconv.Atoi(v)
			if n == 3 {
				g.sim.Place("parfumerie").Owned = true
				for _, id := range []string{"ferme", "ferme", "huilerie", "huilerie", "exotique", "domaine", "herbo"} {
					g.sim.Showcase(id)
				}
				g.sim.FleurShowcase(1)
				n = 1
			}
			g.sim.ParfShowcase(n)
		}
		if v := os.Getenv("CAPFIL"); v != "" { // CAPFIL=1 : une filature toute équipée (3 : avec ses fournisseurs)
			n, _ := strconv.Atoi(v)
			if n == 3 {
				g.sim.Place("filature").Owned = true
				for _, id := range []string{"ferme", "ferme"} {
					g.sim.Showcase(id)
				}
				g.sim.TeintShowcase(1)
				n = 1
			}
			g.sim.FilShowcase(n)
		}
		if v := os.Getenv("CAPMODE"); v != "" { // CAPMODE=1 : une Maison de la Mode toute équipée (2 : tout juste achetée ; 3 : avec la mine et la bijouterie, le train ; 4 : premier vêtement, personne d'embauché)
			n, _ := strconv.Atoi(v)
			if n == 3 {
				g.sim.BijShowcase(1)
				n = 1
			}
			g.sim.ModeShowcase(n)
		}
		if v := os.Getenv("CAPPAP"); v != "" { // CAPPAP=1 : une papeterie toute équipée (3 : avec le sylviculteur ; 2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			if n == 3 {
				g.sim.Place("papeterie").Owned = true
				g.sim.SylShowcase(1)
				n = 1
			}
			g.sim.PapShowcase(n)
		}
		if v := os.Getenv("CAPBRICO"); v != "" { // CAPBRICO=1 : un bricolage tout équipé (3 : avec la mine et le sylviculteur ; 2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			if n == 3 {
				g.sim.Place("bricolage").Owned = true
				g.sim.MineShowcase(1)
				g.sim.SylShowcase(1)
				n = 1
			}
			g.sim.BricoShowcase(n)
		}
		if v := os.Getenv("CAPMEUB"); v != "" { // CAPMEUB=1 : un magasin de meubles tout équipé (3 : avec la mine, le bricolage et le sylviculteur ; 2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			if n == 3 {
				g.sim.Place("meubles").Owned = true
				g.sim.Place("bricolage").Owned = true
				g.sim.MineShowcase(1)
				g.sim.BricoShowcase(1)
				g.sim.SylShowcase(1)
				n = 1
			}
			g.sim.MeubShowcase(n)
		}
		if v := os.Getenv("CAPHOTEL"); v != "" { // CAPHOTEL=1 : un hôtel tout équipé (2 : tout juste acheté ; 3 : trois chambres, un employé de chaque)
			n, _ := strconv.Atoi(v)
			g.sim.HotShowcase(n)
		}
		if v := os.Getenv("CAPMUSEE"); v != "" { // CAPMUSEE=5 : la moitié des badges au musée (v/10), et la page d'une vitrine
			n, _ := strconv.Atoi(v)
			g.sim.MusShowcase(float64(n) / 10)
			s.queue = append(s.queue, func(g *game) string {
				g.goPlace(g.sim.Place("musee"))
				g.badgeSect, g.scroll = "boulangerie", 0
				g.openPanel(panelBadges)
				return "musee_vitrine"
			}, func(g *game) string { g.closePanel(); g.badgeSect = ""; return "" })
		}
		if v := os.Getenv("CAPSYL"); v != "" { // CAPSYL=1 : un sylviculteur tout équipé (2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			g.sim.SylShowcase(n)
		}
		if v := os.Getenv("CAPAIR"); v != "" { // CAPAIR=1 : un aéroport tout équipé (2 : tout juste acheté ; 3 : le premier de chaque)
			n, _ := strconv.Atoi(v)
			g.sim.AirShowcase(n)
			if os.Getenv("CAPFRET") != "" { // CAPFRET=1 (avec CAPAIR=1) : des clients du fret, puis le menu du fret
				g.sim.FretShowcase()
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("aeroport"))
					g.fretSel, g.fretTab = 0, 0
					g.openPanel(panelFret)
					return "fret_clients"
				}, func(g *game) string {
					g.fretTab, g.fretPlace = 1, ""
					return "fret_lieux"
				}, func(g *game) string {
					g.fretPlace = "domaine"
					return "fret_negocier"
				}, func(g *game) string {
					g.fretTab = 0
					g.fretConfirm, g.fretConfirmIt = true, -1
					return "fret_question"
				}, func(g *game) string { g.fretConfirm = false; g.closePanel(); return "" })
			}
		}
		if v := os.Getenv("CAPANIM"); v != "" { // CAPANIM=1 : une animalerie toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.AnimShowcase(n)
		}
		if v := os.Getenv("CAPCIRQUE"); v != "" { // CAPCIRQUE=1 : un cirque tout équipé (2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			g.sim.CirqShowcase(n)
		}
		if v := os.Getenv("CAPVET"); v != "" { // CAPVET=1 : une clinique vétérinaire toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.VetShowcase(n)
		}
		if v := os.Getenv("CAPITAL"); v != "" { // CAPITAL=1 : un restaurant italien tout équipé (2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			g.sim.ItalShowcase(n)
		}
		if v := os.Getenv("CAPGRAND"); v != "" { // CAPGRAND=1 : un Grand Restaurant tout équipé (2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			g.sim.GrandShowcase(n)
		}
		if v := os.Getenv("CAPMER"); v != "" { // CAPMER=1 : un restaurant de la mer tout équipé (2 : tout juste acheté)
			n, _ := strconv.Atoi(v)
			g.sim.MerShowcase(n)
		}
		if v := os.Getenv("CAPFLEUR"); v != "" { // CAPFLEUR=1 : un fleuriste tout équipé
			n, _ := strconv.Atoi(v)
			g.sim.FleurShowcase(n)
		}
		if v := os.Getenv("CAPHOP"); v != "" { // CAPHOP=1 : un hôpital tout équipé (2 : le début)
			n, _ := strconv.Atoi(v)
			g.sim.HerboShowcase(1)
			g.sim.PharShowcase(1)
			g.sim.HopShowcase(n)
		}
		if v := os.Getenv("CAPPHARMA"); v != "" { // CAPPHARMA=1 : une pharmacie toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.HerboShowcase(1)
			g.sim.PharShowcase(n)
		}
		if v := os.Getenv("CAPPATES"); v != "" { // CAPPATES=1 : une fabrique de pâtes toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.PatesShowcase(n)
		}
		if v := os.Getenv("CAPSAUCE"); v != "" { // CAPSAUCE=1 : une Saucière toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.SauceShowcase(n)
		}
		if v := os.Getenv("CAPHERBO"); v != "" { // CAPHERBO=1 : une herboristerie toute équipée (2 : tout juste achetée)
			n, _ := strconv.Atoi(v)
			g.sim.HerboShowcase(n)
		}
		if v := os.Getenv("CAPPALAIS"); v == "2" { // CAPPALAIS=2 : un Palais des Douceurs tout juste acheté
			if pl := g.sim.Place("palais"); !pl.Owned {
				g.sim.Money += g.sim.PriceOf(pl)
				g.sim.BuyPlace(pl)
			}
		} else if v != "" { // CAPPALAIS=1 : un Palais des Douceurs tout équipé
			g.sim.PalaisShowcase()
		}
		if v := os.Getenv("CAPPOL"); v != "" { // CAPPOL=1 : un commissariat équipé (2 : et son menu, 3 : le tutoriel)
			lv := g.sim.Levels
			lv["commissariat.commissaire"], lv["commissariat.lieutenant_1"], lv["commissariat.lieutenant_2"], lv["commissariat.voiture_2"] = 1, 1, 1, 1
			lv["commissariat.bureau_1"], lv["commissariat.capitaine_1"], lv["commissariat.bureau_2"], lv["commissariat.cellule_1"], lv["commissariat.cellule_2"], lv["commissariat.video_1"] = 1, 1, 1, 1, 1, 90
			g.sim.SetCamera(1, "ferme")
			lv["commissariat.cellule_3"], lv["commissariat.cellule_6"] = 1, 1
			g.sim.Custody = append(g.sim.Custody, &sim.Custody{N: 1, Left: 3000, Cell: 1, Asked: true}, &sim.Custody{N: 1, Left: 2900, Cell: 2, Ask: sim.InterroTime(2) / 2},
				&sim.Custody{N: 1, Left: 2800, Cell: 3}, &sim.Custody{N: 1, Left: 2700, Cell: 6})
			if v != "3" {
				lv["commissariat.tuto"] = 1
			}
			g.sim.SetPatrol(1, 0, "super")
			if v == "4" { // (4 : tous les lieux et toutes les voitures, pour l'ascenseur des patrouilles)
				for _, id := range sim.TopRow() {
					if q := g.sim.Place(id); q != nil {
						q.Owned = true
					}
				}
				g.sim.Place("commissariat").Owned = true // (CAPPLACES=commissariat : sa photo)
				for k := 1; k <= sim.PolCars(); k++ {
					lv["commissariat.voiture_"+strconv.Itoa(k)], lv["commissariat.lieutenant_"+strconv.Itoa(k)] = 1, 1
				}
				lv["commissariat.double_2"] = 1
				g.sim.SetPatrol(2, 0, "boulangerie")
				g.sim.SetPatrol(2, 1, "zoo")
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("commissariat"))
					g.openPanel(panelPolice)
					g.polTab = 0
					g.polSel = 2
					return "patrouilles"
				}, func(g *game) string { g.polScroll = 99; return "patrouilles_bas" }, func(g *game) string { g.closePanel(); return "" })
			}
			if v == "2" || v == "4" { // (4 : aussi l'ascenseur de la vidéosurveillance)
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("commissariat"))
					g.openPanel(panelPolice)
					g.polTab = 1
					return "video"
				}, func(g *game) string { g.vidScrollR = 99; return "video_bas" }, func(g *game) string { g.vidOpen = true; return "video_menu" },
					func(g *game) string { g.vidOpen = false; g.closePanel(); return "" })
			}
		}
		if v := os.Getenv("CAPBIB"); v != "" { // CAPBIB=1 : une bibliothèque équipée (2 : et son menu ; 3 : tout juste ouverte)
			lv := g.sim.Levels
			g.sim.Place("biblio").Owned = true
			if v != "3" {
				lv["biblio.directeur"] = 1
				for _, k := range []string{"table_1", "table_2", "table_3", "etagere_contes", "etagere_romans", "etagere_sciences"} {
					lv["biblio."+k] = 1
				}
				for n := 1; n <= 8; n++ {
					lv["biblio.auteur_"+itoa(n)] = 1
				}
				lv["biblio.genre_1"], lv["biblio.genre_2"], lv["biblio.genre_3"] = 1, 3, 2
				lv["biblio.prog_1"], lv["biblio.prog_2"], lv["biblio.prog_3"] = 600000, 250000, 850000
				lv["biblio.livres_contes"], lv["biblio.livres_romans"], lv["biblio.livres_sciences"] = 23, 9, 2
				lv["biblio.ecrits"] = 41
			}
			if v == "2" {
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("biblio"))
					g.openPanel(panelBiblio)
					return "biblio_menu"
				}, func(g *game) string { g.openPanel(panelPlaceHelp); return "biblio_aide" }, func(g *game) string { g.closePanel(); return "" })
			}
		}
		if v := os.Getenv("CAPCAS"); v != "" { // CAPCAS=1 : une caserne équipée (2 : et son menu)
			lv := g.sim.Levels
			for _, k := range []string{"commandant", "bureau_1", "bureau_2", "charge_1", "camion_1", "camion_2", "pompier_1", "pompier_2"} {
				lv["caserne."+k] = 1
			}
			lv["pts.ppi"] = 35
			lv["caserne.pts_prevention"] = 25
			lv["caserne.ppi_boulangerie"] = 9
			if v == "3" { // (3 : tous les lieux à risque achetés, pour l'ascenseur de la prévention)
				for _, id := range sim.HotPlaces() {
					if q := g.sim.Place(id); q != nil {
						q.Owned = true
					}
				}
			}
			if v != "1" {
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("caserne"))
					g.openPanel(panelCaserne)
					return "caserne_menu"
				}, func(g *game) string { g.casScroll = 99; return "caserne_menu_bas" }, func(g *game) string { g.casTab = 1; return "caserne_camions" }, func(g *game) string { g.openPanel(panelPlaceHelp); return "caserne_aide" }, func(g *game) string { g.closePanel(); return "" })
			}
		}
		if os.Getenv("CAPGAINS") != "" { // CAPGAINS=1 : le tableau des gains (et son ascenseur, en bas)
			s.queue = append(s.queue, func(g *game) string { g.openGains(); return "gains" },
				func(g *game) string { g.gainScroll = 99; return "gains_bas" }, func(g *game) string { g.closePanel(); return "" })
		}
		if os.Getenv("CAPBADGES") != "" { // CAPBADGES=1 : la page des badges, en haut puis plus bas (ascenseur, pages)
			s.queue = append(s.queue, func(g *game) string { g.openPanel(panelBadges); return "badges" },
				func(g *game) string { g.scroll = 2000; return "badges_bas" }, func(g *game) string { g.closePanel(); return "" })
		}
		if os.Getenv("CAPKEYS") != "" { // CAPKEYS=1 : la carte (lettres des lieux) et l'onglet « Touches » de l'aide
			s.queue = append(s.queue, func(g *game) string { g.goMap(); return "carte" },
				func(g *game) string { g.helpTab = 1; g.openPanel(panelHelp); return "touches" },
				func(g *game) string { g.helpTab = 0; return "aide" }, func(g *game) string { g.closePanel(); return "" })
		}
		if os.Getenv("CAPHIST") != "" { // CAPHIST=1 : un historique rempli, et sa fenêtre
			now := time.Now().Unix()
			g.sim.History = []sim.HistEntry{
				{Unix: now - 30, Place: "boulangerie", Good: 1, Text: tr.F("Commande livrée : {qui} !", "qui", tr.T("la cantine de l'école")) + " — " + tr.F("Cadeau : {cadeau}", "cadeau", "formations ×2 (5 min)")},
				{Unix: now - 700, Place: "boucherie", Good: 1, Text: tr.F("Grâce à la vidéosurveillance, {n} voleur(s) arrêté(s) en partant : garde à vue pendant 30 minutes.", "n", "5")},
				{Unix: now - 720, Place: "boucherie", Good: -1, Text: tr.F("Des voleurs ont attaqué {lieu} : {prix} volés.", "lieu", "la boucherie", "prix", money(52859))},
				{Unix: now - 3000, Place: "creperie", Good: -1, Text: tr.F("L'incendie {delieu} est éteint : les pompiers ont sauvé {n} élément(s) sur {m}. Tout le reste est détruit.", "delieu", "de la crêperie", "n", "3", "m", "31")},
				{Unix: now - 5000, Place: "commissariat", Text: tr.F("Fin de la garde à vue : {n} voleur(s) relâché(s).", "n", "5")},
				{Unix: now - 9000, Place: "prison", Good: 1, Text: tr.F("Un prisonnier sort réinséré ({r} points de récidive) : un voleur de moins en ville !", "r", "0")},
			}
			s.queue = append(s.queue, func(g *game) string { g.openPanel(panelHistory); return "historique" }, func(g *game) string { g.closePanel(); return "" })
		}
		if os.Getenv("CAPPRIS") != "" { // CAPPRIS=1 : une prison bien équipée, avec des détenus
			lv := g.sim.Levels
			lv["commissariat.arrestations"] = 5
			g.sim.Place("prison").Owned = true
			for _, k := range []string{"directeur", "surveillant_1", "surveillant_2", "surveillant_3", "surveillant_4", "surveillant_5", "surveillant_6", "cellule_1", "cellule_2", "cellule_3", "cellule_4", "cellule_5", "cellule_6", "cellule_7", "cellule_8", "cellule_9", "cellule_10", "cellule_11", "cellule_12",
				"fourgon_1", "fourgon_2", "cantine", "table_1", "table_2", "table_3", "bains", "cabine_1", "cabine_2", "cabine_3", "sport", "agres_1", "agres_2", "agres_3", "agres_4", "agres_5", "agres_6", "agres_7", "agres_8",
				"famille_1", "famille_2", "travail", "poste_1", "poste_2", "poste_3", "poste_4", "poste_5", "poste_6", "psy", "as"} {
				lv["prison."+k] = 1
			}
			lv["prison.niv_cellule_1"], lv["prison.niv_cellule_2"], lv["prison.niv_cellule_3"], lv["prison.niv_cantine"] = 10, 4, 7, 3
			for k := 0; k < 5; k++ {
				g.sim.Custody = append(g.sim.Custody, &sim.Custody{N: 1, Left: 1500, Asked: true})
			}
			for i := 0; i < 30*60*12; i++ { // (12 minutes : les détenus vivent leur vie)
				g.sim.Step(1.0 / 30)
			}
			if os.Getenv("CAPPRIS") == "3" { // des détenus à table et au sport (captures)
				spots := []struct {
					need int
					at   sim.V
				}{
					{sim.NeedRepas, sim.V{X: sim.PrisTable(1).X + 40, Y: sim.PrisTable(1).Y - 10}},
					{sim.NeedRepas, sim.V{X: sim.PrisTable(1).X + 160, Y: sim.PrisTable(1).Y + sim.PrisTable(1).H + 40}},
					{sim.NeedRepas, sim.V{X: sim.PrisTable(2).X + 40, Y: sim.PrisTable(2).Y + sim.PrisTable(2).H + 40}},
					{sim.NeedTravail, sim.PrisPoste(1).C().Add(sim.V{Y: 40})},
					{sim.NeedTravail, sim.PrisPoste(3).C().Add(sim.V{Y: 40})},
					{sim.NeedTravail, sim.PrisPoste(5).C().Add(sim.V{Y: 40})},
					{sim.NeedCour, sim.PrisYardSpot(0, 0.5)},
					{sim.NeedCour, sim.PrisYardSpot(0, 2.5)},
					{sim.NeedCour, sim.PrisYardSpot(1, 4)},
					{sim.NeedBain, sim.PrisCabin(1).C().Add(sim.V{Y: 40})},
					{sim.NeedBain, sim.PrisCabin(2).C().Add(sim.V{Y: 40})},
					{sim.NeedPsy, sim.PrisPsy().C().Add(sim.V{X: 60, Y: 40})},
					{sim.NeedAS, sim.PrisAS().C().Add(sim.V{X: 60, Y: 40})},
					{sim.NeedFamille, sim.V{X: sim.PrisFamily(1).C().X, Y: sim.PrisFamily(1).Y + 120}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(5).X + 50, Y: sim.PrisAgresAt(5).Y + sim.PrisAgresAt(5).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(1).X + 50, Y: sim.PrisAgresAt(1).Y + sim.PrisAgresAt(1).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(6).X + 50, Y: sim.PrisAgresAt(6).Y + sim.PrisAgresAt(6).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(2).X + 50, Y: sim.PrisAgresAt(2).Y + sim.PrisAgresAt(2).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(3).X + 50, Y: sim.PrisAgresAt(3).Y + sim.PrisAgresAt(3).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(4).X + 50, Y: sim.PrisAgresAt(4).Y + sim.PrisAgresAt(4).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(7).X + 50, Y: sim.PrisAgresAt(7).Y + sim.PrisAgresAt(7).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(7).X + 120, Y: sim.PrisAgresAt(7).Y + sim.PrisAgresAt(7).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(8).X + 50, Y: sim.PrisAgresAt(8).Y + sim.PrisAgresAt(8).H - 20}},
					{sim.NeedSport, sim.V{X: sim.PrisAgresAt(6).X + 120, Y: sim.PrisAgresAt(6).Y + sim.PrisAgresAt(6).H - 20}},
				}
				ps := g.sim.Place("prison").Pris
				for len(ps.Pris) > 0 && len(ps.Pris) < len(spots) { // (assez de détenus pour la photo)
					c := *ps.Pris[0]
					c.Look += len(ps.Pris) * 37
					ps.Pris = append(ps.Pris, &c)
				}
				for i, pr := range ps.Pris {
					if i < len(spots) {
						pr.Need, pr.State, pr.Pos, pr.Moving, pr.Left = spots[i].need, 2, spots[i].at, false, 1e9
						if spots[i].need == sim.NeedCour {
							pr.Slot = 0
							if spots[i].at.X > sim.PrisDirector().X {
								pr.Slot = 1
							}
						}
					}
				}
				for k := 1; k <= 2 && len(ps.Pris) > 0; k++ { // deux détenus qui dorment (cellules 1 et 2 : haut et bas)
					c := *ps.Pris[0]
					c.Look += 500 + k*37
					c.Cell, c.Need, c.State, c.Pos, c.Moving, c.Left = k, sim.NeedDormir, 2, sim.PrisCell(k).C(), false, 1e9
					ps.Pris = append(ps.Pris, &c)
				}
			}
			if os.Getenv("CAPPRIS") == "2" {
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(g.sim.Place("prison"))
					g.openPanel(panelPrison)
					return "prison_menu"
				}, func(g *game) string { g.closePanel(); return "" })
			}
		}
		if os.Getenv("CAPMAP") != "" { // CAPMAP=1 : la carte de la ville d'abord
			s.queue = append(s.queue, func(g *game) string {
				g.goMap()
				return "carte"
			})
			if v := os.Getenv("CAPMAP"); v != "1" { // CAPMAP=cremerie : et la bulle des achats de ce lieu (macaron « ! »)
				s.queue = append(s.queue, func(g *game) string {
					r := g.mapRects[v]
					g.bubble, g.bubbleAt = v, V{X: r[0] + r[2] - 8, Y: r[1] + 8}
					return "carte_bulle"
				})
			}
		}
		for _, p := range g.sim.Places {
			p := p
			if !p.Owned || (os.Getenv("CAPPLACES") != "" && !strings.Contains(","+os.Getenv("CAPPLACES")+",", ","+p.ID+",")) {
				continue
			}
			if os.Getenv("CAPQUIT") != "" { // CAPQUIT=1 : la fenêtre « Quitter le jeu ? »
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(p)
					g.openPanel(panelQuit)
					return p.ID + "_quitter"
				}, func(g *game) string { g.closePanel(); return "" })
			}
			if os.Getenv("CAPPOINTS") != "" { // CAPPOINTS=1 : la page des points de l'école, pour ce lieu
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(p)
					g.openPanel(panelPoints)
					g.ptsTab, g.ptsPlace = 0, p.ID
					if v, err := strconv.Atoi(os.Getenv("CAPPOINTS")); err == nil && v > 1 { // CAPPOINTS=4 : l'onglet Université
						g.ptsTab = v - 1
					}
					return p.ID + "_points"
				}, func(g *game) string { g.closePanel(); return "" })
			}
			if os.Getenv("CAPHELP") != "" { // CAPHELP=1 : le « ? » de chaque lieu
				s.queue = append(s.queue, func(g *game) string {
					g.goPlace(p)
					g.openPanel(panelPlaceHelp)
					if v, err := strconv.Atoi(os.Getenv("CAPHELP")); err == nil && v > 1 { // CAPHELP=2…5 : l'onglet d'un niveau (école)
						g.schoolTab = v - 1
					}
					return p.ID + "_aide"
				}, func(g *game) string { g.closePanel(); return "" })
			}
			if at := os.Getenv("CAPAT"); at != "" { // CAPAT=x,y : une seule photo, centrée sur ce point
				var x, y float64
				fmt.Sscanf(at, "%f,%f", &x, &y)
				for k := 0; k < int(envF("CAPN", 1)); k++ {
					k := k
					s.queue = append(s.queue, func(g *game) string {
						g.goPlace(p)
						if k == 0 && os.Getenv("CAPVOL") != "" { // CAPVOL=1 : des voleurs attaquent le lieu
							g.sim.StartTheft(p.ID)
						}
						if k == 0 && os.Getenv("CAPEPID") != "" { // CAPEPID=1 : une épidémie ferme le lieu
							g.sim.StartEpid(p.ID)
							for t := 0.0; t < 8; t += 1.0 / 30 {
								g.sim.Step(1.0 / 30)
							}
						}
						if k == 0 && os.Getenv("CAPFEU") != "" { // CAPFEU=1 : le lieu prend feu
							g.sim.StartFire(p.ID)
							for t := 0.0; t < envF("CAPFEUT", 0); t += 1.0 / 30 { // CAPFEUT=10 : quelques secondes d'incendie (les camions)
								g.sim.Step(1.0 / 30)
							}
						}
						if k > 0 {
							for t := 0.0; t < envF("CAPDT", 3); t += 1.0 / 30 {
								g.sim.Step(1.0 / 30)
							}
						}
						g.zoom = envF("CAPZOOM", 0.55)
						g.sim.Player.Pos = sim.V{X: x, Y: y}
						if os.Getenv("CAPIDLE") != "" { // CAPIDLE=1 : le joueur arrêté sur la case du premier étal (la bulle du nom)
							for _, st := range p.Stations {
								if nameStation(st) && st.Kind == sim.Shelf {
									g.sim.Player.Pos = st.Zone.C()
									g.camPos = st.Zone.C()
									break
								}
							}
							g.idlePos, g.idleT = g.sim.Player.Pos, 10
						}
						if f := strings.Split(os.Getenv("CAPFACE"), ","); len(f) == 2 { // CAPFACE=x,y : vers où le joueur regarde
							fx, _ := strconv.ParseFloat(f[0], 64)
							fy, _ := strconv.ParseFloat(f[1], 64)
							g.sim.Player.Face = sim.V{X: fx, Y: fy}
						}
						if id := os.Getenv("CAPBETE"); id != "" && p.Zoo != nil { // CAPBETE=zebre : centré sur un animal de cette espèce
							for _, e := range p.Zoo.Encs {
								for _, an := range e.Animals {
									if sim.ZooSpecs[an.Sp].ID == id && an.Adult() {
										g.sim.Player.Pos = an.Pos.Add(sim.V{X: 300, Y: -40})
									}
								}
							}
						}
						for i := 0; i < 60; i++ {
							g.updateCamera(p, 1)
						}
						return p.ID + "_vise_" + itoa2(k)
					})
				}
				continue
			}
			s.queue = append(s.queue, func(g *game) string {
				g.goPlace(p)
				w, h := p.MaxX()-p.MinX(), p.H-p.Top+300
				g.zoom = min(scr.VW/w, scr.VH/h)
				g.sim.Player.Pos = sim.V{X: (p.MinX() + p.MaxX()) / 2, Y: (p.Top + p.H) / 2}
				for i := 0; i < 60; i++ {
					g.updateCamera(p, 1)
				}
				return p.ID + "_0"
			})
			z := envF("CAPZOOM", 0.55)
			step := scr.VW / z * 0.8
			n := 1
			for x := p.MinX() + scr.VW/z/2; x-scr.VW/z/2 < p.MaxX(); x += step {
				x, k := x, n
				for _, y := range []float64{p.Top + scr.VH/z/2, p.H - scr.VH/z/2 + 200} {
					y := y
					s.queue = append(s.queue, func(g *game) string {
						g.goPlace(p)
						g.zoom = z
						g.sim.Player.Pos = sim.V{X: x, Y: y}
						for i := 0; i < 60; i++ {
							g.updateCamera(p, 1)
						}
						if y > p.Top+scr.VH/z/2 {
							return p.ID + "_" + itoa2(k) + "b"
						}
						return p.ID + "_" + itoa2(k) + "a"
					})
				}
				n++
			}
		}
		return ""
	})
	return s
}

func itoa2(n int) string { return string(rune('0'+n/10)) + string(rune('0'+n%10)) }

func (s *saveShots) update(g *game) error {
	if g.capName != "" {
		return nil
	}
	if len(s.queue) == 0 {
		return errDone
	}
	f := s.queue[0]
	s.queue = s.queue[1:]
	if n := f(g); n != "" {
		g.capName = s.dir + "/" + n + ".png"
	}
	return nil
}

// capStudio (CAPSTUDIO=zebre,girafe) : les animaux du zoo en grand sur fond clair (captures) :
// par espèce, le mâle vers la droite, la femelle vers la gauche en marchant, un petit.
var capStudio = os.Getenv("CAPSTUDIO")

func (g *game) drawStudio(dst *ebiten.Image) {
	rect(dst, 0, 0, scr.VW, 1080, rgb(0xf4f1e8))
	ids := strings.Split(capStudio, ",")
	for r, id := range ids {
		sp := sim.ZooSpecByID(id)
		y := 1080*float64(r+1)/float64(len(ids)) - 60
		for c, a := range []*sim.ZooAnimal{
			{Sp: sp, Male: true, Grow: sim.ZooGrowN, Face: V{X: 1}},
			{Sp: sp, Male: false, Grow: sim.ZooGrowN, Face: V{X: -1}, Moving: true, WalkT: 0.12},
			{Sp: sp, Male: true, Grow: 0, Face: V{X: 1}},
		} {
			x := scr.VW * (0.2 + 0.3*float64(c))
			a.Pos = V{X: x, Y: y}
			k := 4.2 / float64(len(ids))
			k /= math.Max(1, sim.ZooSpecs[sp].Size*0.85) // (les grands animaux un peu moins zoomés)
			if id == "girafe" {
				k *= 0.6
			}
			scaled(x, y, k, func() { drawZooAnimal(dst, a, 0) })
		}
	}
}
