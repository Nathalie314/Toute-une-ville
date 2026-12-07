package sim

// CapRhum : (captures) tout le rhum acheté.
func (g *Game) CapRhum() {
	ex, dm := g.Place("exotique"), g.Place("domaine")
	for _, id := range []string{"stock_canne"} {
		if u := ex.unlock(id); u != nil && !u.Done {
			ex.complete(u)
		}
	}
	for _, id := range []string{"pal_canne", "pressoir_canne", "rhum"} {
		if u := dm.unlock(id); u != nil && !u.Done {
			dm.complete(u)
		}
	}
	g.Levels["exotique."+droneKey(Canne)] = 1
	g.Levels["domaine."+droneKey(SiropCanne)] = 1
	g.Levels["domaine."+droneKey(Rhum)] = 1
	g.Levels["domaine."+teamKey("distillerie")] = 7
}
