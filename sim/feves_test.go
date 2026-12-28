package sim

import "testing"

// TestFeves : la roue, la cachette, les indices, la trouvaille, la famille complète, les bonus.
func TestFeves(t *testing.T) {
	g := NewGame()
	g.Money = 1e9
	g.SetToday("2027-01-05")
	if g.FeveNow() == nil || len(g.FeveMissing()) != 31 {
		t.Fatalf("janvier : %d fèves à trouver (31 attendues)", len(g.FeveMissing()))
	}
	if !g.FeveSpin() || g.FeveState().Tiree == "" || g.FeveState().Ou == "" {
		t.Fatal("le premier tirage n'a rien donné")
	}
	first, ou := g.FeveState().Tiree, g.FeveState().Ou
	g.FeveSpin()
	g.FeveSpin()
	if g.FeveSpin() {
		t.Fatal("un quatrième tirage a été permis")
	}
	if g.FeveState().Ou != ou || g.FeveState().Tiree == first && len(g.FeveMissing()) > 1 && g.FeveState().Tirages < 2 {
		t.Fatal("la relance a changé la cachette")
	}
	if !g.FeveHint() || !g.FeveHint() || g.FeveHint() {
		t.Fatal("indices : deux, pas plus")
	}
	// une famille presque complète : la 7e fève la complète
	fam := FeveEvents[0].Fams[1]
	for _, f := range fam.Feves[:6] {
		g.Feves.Trouve = append(g.Feves.Trouve, f.ID)
	}
	g.Feves.Tiree = fam.Feves[6].ID
	if got := g.FeveFound(); got != fam {
		t.Fatalf("la famille %s n'a pas été complétée", fam.ID)
	}
	if g.Feves.Decos[fam.ID] != 1 {
		t.Fatal("pas de décoration au musée")
	}
	if m := g.feveMult(); m < 1.0899 || m > 1.0901 {
		t.Fatalf("multiplicateur %.4f (7 fèves + 1 décoration : 1,09 attendu)", m)
	}
	// février : plus de bonus des fèves, la décoration reste
	g.SetToday("2027-02-01")
	if m := g.feveMult(); m < 1.0199 || m > 1.0201 {
		t.Fatalf("février : multiplicateur %.4f (1,02 attendu)", m)
	}
	// janvier suivant : on recommence, la famille refaite donne ×2
	g.SetToday("2028-01-03")
	if len(g.FeveMissing()) != 31 {
		t.Fatal("les fèves ne sont pas remises à zéro le janvier suivant")
	}
	for _, f := range fam.Feves[:6] {
		g.Feves.Trouve = append(g.Feves.Trouve, f.ID)
	}
	g.FeveSpin()
	g.Feves.Tiree = fam.Feves[6].ID
	g.FeveFound()
	if g.Feves.Decos[fam.ID] != 2 {
		t.Fatalf("famille refaite : ×%d (×2 attendu)", g.Feves.Decos[fam.ID])
	}
	// une sauvegarde sans fèves se charge
	s := g.Snapshot(0)
	s.Feves = nil
	h := NewGame()
	h.Restore(s, 0)
	if h.feveMult() != 1 {
		t.Fatal("sauvegarde sans fèves : multiplicateur différent de 1")
	}
	// février : 28 fèves, aucune en or (2028 : bissextile, une)
	h.SetToday("2027-02-10")
	if n := len(h.FeveGolds(FeveEvents[0])); n != 0 {
		t.Fatalf("février 2027 : %d fèves en or", n)
	}
}

// TestFevesFevrier : (26/12) la fête de février : 28 surprises, une en or les années bissextiles ; la prochaine fête.
func TestFevesFevrier(t *testing.T) {
	g := NewGame()
	g.SetToday("2028-02-05")
	e := g.FeveNow()
	if e == nil || e.ID != "fevrier" {
		t.Fatalf("février 2028 : pas de fête")
	}
	if n := len(g.FeveAll(e)); n != 29 {
		t.Fatalf("février 2028 : %d surprises (29 attendues)", n)
	}
	g.SetToday("2027-02-05")
	if n := len(g.FeveAll(g.FeveNow())); n != 28 {
		t.Fatalf("février 2027 : %d surprises (28 attendues)", n)
	}
	if nx := g.FeveNext(); nx.ID != "mars" {
		t.Fatalf("après février : %s (mars attendu)", nx.ID)
	}
	g.SetToday("2027-03-05")
	if e := g.FeveNow(); e == nil || e.ID != "mars" || len(g.FeveAll(e)) != 31 {
		t.Fatalf("mars : pas de fête, ou pas 31 trésors")
	}
	g.SetToday("2027-04-05") // (avril : 3 familles de 10, pas d'or)
	if e := g.FeveNow(); e == nil || e.ID != "avril" || len(g.FeveAll(e)) != 30 || len(g.FeveGolds(e)) != 0 {
		t.Fatalf("avril : pas de fête, ou pas 30 trésors sans or")
	}
	g.SetToday("2027-03-05")
	if nx := g.FeveNext(); nx.ID != "avril" {
		t.Fatalf("après mars : %s (avril attendu)", nx.ID)
	}
	g.SetToday("2027-05-05") // (mai : 4 familles de 7 et 3 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "mai" || len(g.FeveAll(e)) != 31 || len(g.FeveGolds(e)) != 3 {
		t.Fatalf("mai : pas de fête, ou pas 31 trésors dont 3 d'or")
	}
	g.SetToday("2027-04-05")
	if nx := g.FeveNext(); nx.ID != "mai" {
		t.Fatalf("après avril : %s (mai attendu)", nx.ID)
	}
	g.SetToday("2027-06-05") // (juin : 4 familles de 7 et 2 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "juin" || len(g.FeveAll(e)) != 30 || len(g.FeveGolds(e)) != 2 {
		t.Fatalf("juin : pas de fête, ou pas 30 trésors dont 2 d'or")
	}
	g.SetToday("2027-05-05")
	if nx := g.FeveNext(); nx.ID != "juin" {
		t.Fatalf("après mai : %s (juin attendu)", nx.ID)
	}
	g.SetToday("2027-07-05") // (juillet : 4 familles de 7 et 3 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "juillet" || len(g.FeveAll(e)) != 31 || len(g.FeveGolds(e)) != 3 {
		t.Fatalf("juillet : pas de fête, ou pas 31 trésors dont 3 d'or")
	}
	g.SetToday("2027-06-05")
	if nx := g.FeveNext(); nx.ID != "juillet" {
		t.Fatalf("après juin : %s (juillet attendu)", nx.ID)
	}
	g.SetToday("2027-08-05") // (août : 4 familles de 7 et 3 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "aout" || len(g.FeveAll(e)) != 31 || len(g.FeveGolds(e)) != 3 {
		t.Fatalf("août : pas de fête, ou pas 31 trésors dont 3 d'or")
	}
	g.SetToday("2027-07-05")
	if nx := g.FeveNext(); nx.ID != "aout" {
		t.Fatalf("après juillet : %s (août attendu)", nx.ID)
	}
	g.SetToday("2027-09-05") // (septembre : 4 familles de 7 et 2 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "sept" || len(g.FeveAll(e)) != 30 || len(g.FeveGolds(e)) != 2 {
		t.Fatalf("septembre : pas de fête, ou pas 30 trésors dont 2 d'or")
	}
	g.SetToday("2027-08-05")
	if nx := g.FeveNext(); nx.ID != "sept" {
		t.Fatalf("après août : %s (septembre attendu)", nx.ID)
	}
	g.SetToday("2027-10-05") // (octobre : 4 familles de 7 et 3 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "oct" || len(g.FeveAll(e)) != 31 || len(g.FeveGolds(e)) != 3 {
		t.Fatalf("octobre : pas de fête, ou pas 31 trésors dont 3 d'or")
	}
	g.SetToday("2027-09-05")
	if nx := g.FeveNext(); nx.ID != "oct" {
		t.Fatalf("après septembre : %s (octobre attendu)", nx.ID)
	}
	g.SetToday("2027-11-05") // (novembre : 4 familles de 7 et 2 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "nov" || len(g.FeveAll(e)) != 30 || len(g.FeveGolds(e)) != 2 {
		t.Fatalf("novembre : pas de fête, ou pas 30 trésors dont 2 d'or")
	}
	g.SetToday("2027-10-05")
	if nx := g.FeveNext(); nx.ID != "nov" {
		t.Fatalf("après octobre : %s (novembre attendu)", nx.ID)
	}
	g.SetToday("2027-12-05") // (décembre 2027 : 4 familles de 7 et 3 d'or)
	if e := g.FeveNow(); e == nil || e.ID != "dec" || len(g.FeveAll(e)) != 31 || len(g.FeveGolds(e)) != 3 {
		t.Fatalf("décembre : pas de fête, ou pas 31 trésors dont 3 d'or")
	}
	g.SetToday("2027-11-05")
	if nx := g.FeveNext(); nx.ID != "dec" {
		t.Fatalf("après novembre : %s (décembre attendu)", nx.ID)
	}
	g.SetToday("2026-12-28") // (sa demande : rien en décembre 2026, la première fête en janvier)
	if g.FeveNow() != nil || g.FeveNext().ID != "rois" {
		t.Fatalf("décembre 2026 : pas de fête, la prochaine en janvier")
	}
	g.SetToday("2026-11-05")
	if nx := g.FeveNext(); nx.ID != "rois" {
		t.Fatalf("novembre 2026 : %s (janvier attendu, décembre 2026 n'existe pas)", nx.ID)
	}
	g.SetToday("2027-01-05")
	if nx := g.FeveNext(); nx.ID != "fevrier" {
		t.Fatalf("après janvier : %s (février attendu)", nx.ID)
	}
	ids := map[string]bool{}
	for _, ev := range FeveEvents {
		for _, fam := range ev.Fams {
			if fam.Place != "mur" && fam.Place != "vitrine" && fam.Place != "entree" {
				t.Fatalf("%s : place %q", fam.ID, fam.Place)
			}
			for _, f := range fam.Feves {
				if ids[f.ID] {
					t.Fatalf("%s en double", f.ID)
				}
				ids[f.ID] = true
			}
		}
	}
}

// TestFeveNear : (26/12) le deuxième indice dans un lieu nomme ce qui est acheté le plus près.
func TestFeveNear(t *testing.T) {
	g := NewGame()
	p := g.Place("ferme")
	var u *Unlock
	for _, x := range p.Unlocks {
		if x.ID == "moulin_mais" {
			u = x
		}
	}
	u.Done = true
	c := u.Zone.C()
	if st := p.Station(u.ID); st != nil {
		c = st.Body.C()
	}
	g.feveState().Ou, g.feveState().X, g.feveState().Y = "lieu:ferme", c.X+5, c.Y+5
	if obj, _ := g.FeveNear(); obj != u.Name {
		t.Fatalf("près du moulin à maïs : %q", obj)
	}
	g.feveState().Ou = "aide"
	if obj, _ := g.FeveNear(); obj != "" {
		t.Fatalf("dans une page : %q", obj)
	}
}

// TestFeveAnnounce (28/12) : la fenêtre de la fête s'ouvre une fois par mois, et jamais un mois sans fête.
func TestFeveAnnounce(t *testing.T) {
	g := NewGame()
	g.SetToday("2026-12-28")
	if g.FeveAnnounce() != nil {
		t.Fatal("décembre 2026 : rien à annoncer")
	}
	g.SetToday("2027-01-01")
	if e := g.FeveAnnounce(); e == nil || e.ID != "rois" {
		t.Fatal("le 1er janvier : la galette des rois à annoncer")
	}
	g.FeveAnnounced()
	if g.FeveAnnounce() != nil {
		t.Fatal("déjà annoncée")
	}
	g.SetToday("2027-01-14")
	if g.FeveAnnounce() != nil {
		t.Fatal("toujours annoncée le 14")
	}
	g.SetToday("2027-02-03") // (pas joué le 1er : annoncée à la première connexion)
	if e := g.FeveAnnounce(); e == nil || e.ID != "fevrier" {
		t.Fatal("février : à annoncer")
	}
}
