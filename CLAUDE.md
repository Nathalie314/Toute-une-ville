# Toute une Ville — consignes pour Claude

Jeu idle pour Windows (Go + Ebitengine) : la ville de Clairbourg (ferme, ateliers, supermarché, école, port…).
La conceptrice est une joueuse, pas une programmeuse : réponds en français, tutoie-la, genre-toi au masculin.
Elle aime discuter des points flous avant qu'on code ; une demande claire peut être faite directement.
NOTES.md dit les règles et décisions en vigueur (court, à lire avant de toucher à un système) ; NOTES-historique.md
raconte toute l'histoire, entrée par entrée (son index par lieu est en bas de NOTES.md).

## Règles absolues

- **Ne jamais remettre la sauvegarde à zéro** (« Je le ferai moi-même si j'en ai envie ») : ne jamais augmenter
  `SaveVersion` (sim/save.go, actuellement 14). Toute nouveauté doit se charger avec une sauvegarde existante
  (champs nouveaux à zéro = valeur par défaut raisonnable ; niveaux trop hauts → bornés au chargement).
- Les commandes peuvent demander des produits qui n'existent pas encore : c'est voulu (« pour amener le joueur à
  ouvrir les nouvelles marchandises »). Ne jamais remplacer un produit demandé par un produit disponible.
- Jamais de machine derrière la caissière : décaler la deuxième rangée de machines vers la droite.
- Employés par espace = nombre de ressources exploitables (champs, machines, bâtiments d'animaux, parcs).
  Au supermarché : un magasinier par rayon.
- Une caisse sans caissière garde ses clients, qui attendent puis repartent fâchés : voulu, ne pas « corriger ».
- Tout futur lieu où des animaux mangent reçoit le point d'école « Sélection génétique » (pts_soin_rent),
  sauf le zoo (elle l'a fait enlever : « Faim apaisée » y joue déjà ce rôle).
- Un lieu avec beaucoup de marchandises demande plus de points de mécaniciens (camions) : voulu.
- Le jeu doit rester « aéré » : de la place entre les machines, les rayons, les zones.
- Chaque nouveau lieu reçoit ses badges (sim/badges.go : placeBadges + 2 ou 3 badges propres à ce qu'il fabrique) et sa
  section dans la page des badges (ui.go, sects) ; sa vitrine au musée vient toute seule (MapOrder). Chaque badge fait monter les gains de son lieu (sim/musee.go).
- **Prix : la règle des paliers** (sim/prices.go). Dans chaque lieu (dès la crèmerie), tout débloquer coûte
  1,2 fois le prix du lieu suivant : on peut finir un lieu avant de passer au suivant. Le coefficient de chaque lieu
  en découle. Supermarché : les produits d'un lieu y ont des rayons qui coûtent ensemble ¼ de son prix d'achat, et
  des magasiniers ½ (superPrices, sim/super.go ; crèmerie : ½ et ¼ de ses machines), et dans chaque espace les prix montent (+10 % d'un produit au suivant, jamais moins cher que le lieu d'avant) ; tout nouveau produit vendu doit avoir son lieu d'origine (SourceOf). Marchandises ajoutées à un lieu existant : plus chères que les précédentes, sans faire baisser les
  anciennes (monter `extension[lieu]`) ; `go test ./sim` (TestPaliers) le vérifie. Nouveau lieu : ajouter son
  coefficient au test. Ne jamais figer ni bricoler un prix à la main hors de cette règle.
- **Gains : la règle des gains** (sim/gains.go). Échelle : ferme 125 000 € (fictifs), crèmerie 500 000, × 2 par lieu.
  Chaque lieu regagne son prix en 1 h (ma ferme), 2 h (crèmerie), +1 h par lieu, 15 h au plus, mesuré avec ses seules
  marchandises du départ et ses propres ventes (le supermarché seulement si le lieu ne vend rien lui-même : huilerie).
  Prix de vente = temps de fabrication × gainK[lieu] pour les marchandises du départ ; les suivantes : ingrédients
  ×1,5 (+10 % par ingrédient au-delà de deux) et +10 % sur le dernier produit vendu. Lieux de service : SellMult.
  Nouveau lieu : mesurer son gainK (`MESURE=1 MESURE_LIEUX=id go test ./sim -run TestMesureGains -v`), jamais de prix à la main.
- **Temps : la règle des temps** (sim/temps.go) : aucun temps de machine à la main ; chaque lieu a son rythme, une
  recette prend T × (1 + (c − 1)/3), c = somme de ses ingrédients (1 + ⅓ par transformation subie). Rangements,
  laboratoires de la pharmacie, sève/brou/feuilles à part. Après un changement : remesurer les gainK.
- Tableau des gains (clic sur l'argent) : tout lieu qui gagne de l'argent y apparaît, nouveaux lieux compris (son nom
  dans gainNames, ui.go) ; un lieu qui ne rapporte rien par définition (école, ferme d'élevage) n'y est pas :
  Place.EarnsMoney (sim/school.go, sells) doit le dire pour chaque nouveau lieu.

- **Deux langues (et plus)** : le français est la langue du code ; chaque texte affiché passe par `say()`/`tr.T()`
  et se traduit grâce à `langues/en.txt` (« texte français = traduction »). Tout nouveau texte doit être ajouté à
  en.txt (en anglais américain, monnaie $). Une phrase avec des nombres ou des noms : `tr.F("Il te faut {prix}.",
  "prix", money(x))`, jamais des morceaux collés (« Il te faut " + … + " »). Clairbourg = ClearTown.
  Outil : `TR_LANGUE=en TR_MANQUANTS=manque.txt` (avec `-captures`) note les textes affichés sans traduction.
  Une ligne à trous sert aussi de modèle ; majuscules et articles (« @début la = the ») se déduisent : pas de doublons.

## Compiler et tester

- Sous Windows (chez elle) : `go build -ldflags "-H windowsgui" -o ToutUneVille.exe .` puis lancer l'exe.
- Depuis Linux (cloud) : `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui" -o dist/ToutUneVille.exe .`
  (jamais `-s -w` pour l'exe : les antivirus le prenaient pour un virus ; la carte d'identité de l'exe — icône, version,
  auteur — est dans winres/winres.json, régénérée par la release : `go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json --arch amd64 --out rsrc`)
  (les `replace` de go.mod passent par les miroirs GitHub de golang.org/x : nécessaires dans le cloud, sans effet gênant ailleurs).
- Pour lui envoyer le jeu : toujours un **.zip** contenant l'exe (dist/ToutUneVille.zip) ; un .exe seul ne se télécharge pas dans son application.
- Deux versions à tenir à jour ensemble : l'exe Windows ET la version navigateur (WebAssembly, pour son iPad).
  Le workflow de release fabrique les deux à chaque push sur main (Pages : https://nathalie314.github.io/Toute-une-ville/).
  Tester la version web en local : `GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o dist/web/toutuneville.wasm .`,
  copier `$(go env GOROOT)/lib/wasm/wasm_exec.js` et `web/*` dans dist/web, puis `python3 -m http.server` dans dist/web.
  Code propre au web : save_web.go (localStorage), pointer.go (tactile, pincement) ; `isWeb` pour les différences.
- Page publique : README.md bilingue (FR puis EN) à tenir à jour (nouveaux lieux, commandes) ; chaque push sur main
  publie une Release (.github/workflows/release.yml).
- Tests de la simulation : `go test ./sim`.
- Équilibrage : `go run ./cmd/balance N` (bot rapide) ; `go run ./cmd/balance -humain [jours]` (bot qui joue comme
  elle : séances courtes, gros gains hors ligne) ; `BALANCE_SAVE=fichier.json` écrit la sauvegarde finale.
- Captures d'écran : l'exe accepte `-captures <dossier>` (shots.go : un bot joue puis on photographie les écrans) ;
  avec `CAPSAVE=sauvegarde.json`, il charge sa partie et photographie chaque lieu (shots_save.go).
- Pour étudier sa partie : charger sa sauvegarde dans un test (`struct{ Jeu *Save \`json:"jeu"\` }` puis
  `g.Restore(f.Jeu, f.Jeu.Unix)`), faire tourner `g.Step(1.0/30)` et mesurer. Supprimer ces tests de débogage après.

## Organisation

- `sim/` : toute la simulation, sans dessin (lieux, IA des ouvriers, clients, camions, drones, école, commandes…).
- Racine : dessin et interface (`world.go`, `ui.go`, `*_draw.go`), sauvegarde sur disque (`save.go`), son.
- `cmd/balance` : simulateur d'équilibrage.
- Après une modification : `gofmt`, `go vet ./sim`, `go test ./sim`, compiler, ajouter une entrée datée à la fin de
  NOTES-historique.md (et mettre à jour NOTES.md si une règle change).
