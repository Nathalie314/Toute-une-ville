package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Les cartes des points d'école : un petit dessin de ce qu'elles font aller plus vite, et sa couleur
// (7/12, demande : « je dois tout le temps chercher si j'accélère les gens, les drones ou les camions »).
var pointIconCol = map[string]uint32{
	"gens":     0x3b7dd8, // bleu : les employés
	"cuisine":  0xe0663a, // orange brûlé : les chefs, le four
	"machine":  0x6b7280, // gris : les machines
	"plante":   0x3aa655, // vert : champs, serre, verger
	"animal":   0xa0673a, // brun : les animaux
	"drone":    0x8e5cd9, // violet : les drones
	"vehicule": 0xe8a32a, // jaune orangé : camions, scooters, voiturettes
	"bateau":   0x1f9bb0, // bleu canard : les bateaux
	"caisse":   0x2f8f6f, // vert sapin : les caisses
	"clients":  0xd9558c, // rose : les clients
	"argent":   0xc9a227, // or : l'argent
	"commande": 0xc8463c, // rouge : les commandes et leurs cadeaux
	"ecole":    0x34495e, // bleu ardoise : l'école
}

// pointIconColor : la couleur d'une sorte de carte (gris clair sans sorte).
func pointIconColor(icon string) uint32 {
	if c, ok := pointIconCol[icon]; ok {
		return c
	}
	return 0xb0a590
}

// drawPointIcon : le rond coloré et son dessin blanc, centré en (x, y), de rayon r.
func drawPointIcon(dst *ebiten.Image, icon string, x, y, r float64) {
	circle(dst, x, y, r, rgb(pointIconColor(icon)))
	w := rgb(0xffffff)
	c := rgb(pointIconColor(icon))
	s := r / 16 // (dessiné pour un rayon de 16)
	switch icon {
	case "gens": // un bonhomme
		circle(dst, x, y-5*s, 4.5*s, w)
		roundRect(dst, x-7*s, y+1*s, 14*s, 10*s, 5*s, w)
	case "cuisine": // une toque
		circle(dst, x-5*s, y-4*s, 5*s, w)
		circle(dst, x+5*s, y-4*s, 5*s, w)
		circle(dst, x, y-7*s, 5.5*s, w)
		rect(dst, x-7*s, y-3*s, 14*s, 10*s, w)
		line(dst, x-7*s, y+4*s, x+7*s, y+4*s, 1.5*s, c)
	case "machine": // un engrenage
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			line(dst, x, y, x+10*s*math.Cos(a), y+10*s*math.Sin(a), 4*s, w)
		}
		circle(dst, x, y, 7.5*s, w)
		circle(dst, x, y, 3*s, c)
	case "plante": // une pousse
		line(dst, x, y+10*s, x, y-3*s, 2.2*s, w)
		ellipse(dst, x-5*s, y-4*s, 5.5*s, 3*s, w)
		ellipse(dst, x+5*s, y-7*s, 5.5*s, 3*s, w)
		rect(dst, x-7*s, y+7*s, 14*s, 3*s, w)
	case "animal": // une patte
		circle(dst, x, y+4*s, 5.5*s, w)
		circle(dst, x-7*s, y-1*s, 2.6*s, w)
		circle(dst, x-3*s, y-7*s, 2.6*s, w)
		circle(dst, x+3*s, y-7*s, 2.6*s, w)
		circle(dst, x+7*s, y-1*s, 2.6*s, w)
	case "drone": // vu de dessus : quatre hélices
		line(dst, x-7*s, y-7*s, x+7*s, y+7*s, 2*s, w)
		line(dst, x-7*s, y+7*s, x+7*s, y-7*s, 2*s, w)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			ring(dst, x+7*s*d[0], y+7*s*d[1], 3.6*s, 1.6*s, w)
		}
		roundRect(dst, x-3.5*s, y-3.5*s, 7*s, 7*s, 2*s, w)
	case "vehicule": // un camion
		rect(dst, x-11*s, y-6*s, 13*s, 10*s, w)
		roundRect(dst, x+3*s, y-3*s, 8*s, 7*s, 2*s, w)
		circle(dst, x-6*s, y+6*s, 3*s, w)
		circle(dst, x+6*s, y+6*s, 3*s, w)
	case "bateau": // une coque et sa voile
		polygon(dst, []V{{x - 11*s, y + 2*s}, {x + 11*s, y + 2*s}, {x + 7*s, y + 8*s}, {x - 7*s, y + 8*s}}, w)
		line(dst, x, y+2*s, x, y-10*s, 1.8*s, w)
		polygon(dst, []V{{x + 1.5*s, y - 9*s}, {x + 1.5*s, y}, {x + 9*s, y}}, w)
		polygon(dst, []V{{x - 1.5*s, y - 6*s}, {x - 1.5*s, y}, {x - 7*s, y}}, w)
	case "caisse": // une caisse enregistreuse
		roundRect(dst, x-10*s, y-1*s, 20*s, 10*s, 2*s, w)
		rect(dst, x-6*s, y-8*s, 9*s, 6*s, w)
		rect(dst, x-4.5*s, y-6.5*s, 6*s, 3*s, c)
		line(dst, x-6*s, y+4*s, x+6*s, y+4*s, 1.5*s, c)
	case "clients": // deux personnes
		circle(dst, x-5*s, y-4*s, 3.6*s, w)
		roundRect(dst, x-10*s, y+1*s, 10*s, 9*s, 4*s, w)
		circle(dst, x+5*s, y-4*s, 3.6*s, w)
		roundRect(dst, x, y+1*s, 10*s, 9*s, 4*s, w)
	case "argent": // une pile de pièces
		for i := 0; i < 3; i++ {
			yy := y + 6*s - float64(i)*5*s
			ellipse(dst, x, yy, 9*s, 3.6*s, w)
			ellipse(dst, x, yy-0.8*s, 7*s, 2.2*s, c)
		}
		ellipse(dst, x, y-4*s, 9*s, 3.6*s, w)
	case "commande": // un paquet cadeau
		rect(dst, x-9*s, y-3*s, 18*s, 12*s, w)
		line(dst, x, y-3*s, x, y+9*s, 2.2*s, c)
		line(dst, x-9*s, y+1*s, x+9*s, y+1*s, 2.2*s, c)
		circle(dst, x-3*s, y-6*s, 3*s, w)
		circle(dst, x+3*s, y-6*s, 3*s, w)
	case "ecole": // un livre ouvert
		polygon(dst, []V{{x - 11*s, y - 6*s}, {x - 1*s, y - 4*s}, {x - 1*s, y + 8*s}, {x - 11*s, y + 6*s}}, w)
		polygon(dst, []V{{x + 11*s, y - 6*s}, {x + 1*s, y - 4*s}, {x + 1*s, y + 8*s}, {x + 11*s, y + 6*s}}, w)
	}
}
