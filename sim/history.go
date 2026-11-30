package sim

import (
	"strings"
	"time"
)

// L'HISTORIQUE (30/11, demande) : les 10 derniers événements de la ville (commandes livrées ou
// ratées, vols, arrestations, gardes à vue, incendies, prison), avec leur issue. Touche H, ou le
// kiosque à journaux de la zone du joueur. Sauvegardé (Save.Histo).

// HistMax : les événements gardés.
const HistMax = 10

// HistEntry : un événement passé. Good : 1 bonne nouvelle, −1 mauvaise, 0 neutre.
type HistEntry struct {
	Unix  int64
	Place string `json:",omitempty"`
	Text  string
	Good  int `json:",omitempty"`
}

// histNow : l'heure (une variable : les tests la font varier).
var histNow = func() int64 { return time.Now().Unix() }

// hist : note un événement (le plus récent en premier).
func (g *Game) hist(place string, good int, text string) {
	text = strings.ReplaceAll(text, GiftSep, " — ")
	e := HistEntry{Unix: histNow(), Place: place, Text: text, Good: good}
	g.History = append([]HistEntry{e}, g.History...)
	if len(g.History) > HistMax {
		g.History = g.History[:HistMax]
	}
}
