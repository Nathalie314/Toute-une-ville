# Toute une Ville — notes de développement

Jeu de gestion « idle arcade » pour PC (Windows, plein écran), en français.
On construit la ville de **Clairbourg** lieu après lieu. Version 1.0 : la ferme,
la carte de la ville, la mairie et la boutique de vêtements.

## Principe
- On dirige un personnage (ZQSD / flèches / clic maintenu). Molette : zoom. F11 : plein écran.
- Champs : on marche dedans pour récolter. Les objets s'empilent dans les bras.
- Machines (moulin, four, pâtisserie) : dépôt à gauche (bleu), sortie à droite.
- Animaux (poulailler, étable, ruches) : production automatique, on ramasse devant.
- Étals : on dépose sur la zone claire au-dessus ; les clients se servent puis paient à la caisse
  (il faut quelqu'un à la caisse : le joueur ou la caissière).
- Zones en pointillés jaunes : on reste dessus, l'argent s'y verse, le bâtiment apparaît.
- E : améliorations du lieu. Échap : carte de la ville.

## Version 1.1 — début plus rapide
- Chaque champ commence avec **une seule pousse**. Les suivantes s'achètent une par une sur la case « +1 »
  (prix = prix de vente × 1,18^(n-1) : 3 €, 4 €, 4 €, 5 €… ; champ de blé complet ≈ 150 €, maïs ≈ 260 €).
- On ne paie une zone (pousse ou bâtiment) que si l'on **s'arrête** dessus : traverser ne coûte rien.
- Caisse déplacée à gauche, près du blé ; clients plus rapides, arrivant plus près ; premier client tout de suite.
- Un client qui a déjà un peu d'un produit n'attend plus longtemps le reste.
- Blé : 5 s pour pousser.
- Rythme mesuré : 1re pousse ≈ 30 s, maïs ≈ 3 min, blé complet ≈ 5 min, moulin ≈ 7 min, caissière ≈ 8 min.

## Version 1.2
- Bouton « Améliorations » en surbrillance (halo + « ! ») quand un achat est possible ; idem sur la carte.
- Bouton « Recommencer à zéro » sur la carte (avec confirmation).
- Les niveaux des champs et bâtiments s'achètent sur une case « Niveau N » au sol, à côté de chacun
  (à droite des bâtiments, sous le coin droit des champs). Le panneau E ne garde que personnel et ventes.

## Version 1.3 — tout au sol
- Plus de bouton « Améliorations » ni de touche E : tout s'achète sur des cases au sol (on s'arrête dessus).
- Caissière : case à gauche de la caisse. Ouvriers, bottes, brouettes : cases devant le hangar (en bas à droite de la boutique ;
  bottes et brouettes apparaissent après le 1er ouvrier). Pancarte et label bio : au bord de la route, de part et d'autre du portail.
- Poubelle remontée un peu ; les ouvriers inoccupés attendent près du hangar.

## Version 1.4 — réputation et badges
- Réputation par lieu (1 à 5 étoiles, départ 3) affichée sous l'argent et sur la carte.
  Client content +0,012 ; impatient +0,002 ; servi incomplètement −0,02 ; reparti sans rien −0,12 ; abandon à la caisse −0,15.
  Fréquentation × (0,5 + réputation / 6) : de ×0,67 (1 étoile) à ×1,33 (5 étoiles).
- 36 badges (25 pour la ferme, 11 pour Clairbourg), purement décoratifs : bouton « Badges » (touche B) en jeu et sur la carte.
  Annonce + carillon quand on en gagne un. Les badges déjà mérités dans une ancienne partie sont attribués sans fanfare.

## Version 2.0 — le supermarché
- S'achète sur la carte (15 000 €). Vend les produits de la ferme 2 × plus cher.
- À la ferme : « Quai du camion » (en bas à gauche, au bord de la route). On y dépose les produits
  (10 max par produit, seulement ceux qui ont un rayon au supermarché). Les ouvriers de la ferme l'alimentent aussi.
- Camion : toutes les 25 s, 20 produits (mairie « Camion de livraison » : jusqu'à 7 s et 80 produits).
- Supermarché : réserve en haut (une palette par produit), 11 rayons (blé offert, les autres de 450 € à 16 500 €,
  seulement si le produit est débloqué à la ferme), 3 caisses (2e : 3 000 €, 3e : 9 000 €).
- Cases au sol : caissière par caisse (600 / 1 500 / 4 000 €), employés de rayon (6), rollers, chariots,
  enseigne lumineuse (clients), carte de fidélité (prix).
- Les clients du supermarché ne viennent chercher que ce qui est en rayon (articles réservés) ;
  réputation plus lente à monter (+0,004 par client content).
- 12 badges supermarché + « Poids lourd » (camion au maximum).
- Mesure (joueur automatique) : achat vers 3 h 20 ; revenus 17 → 37 €/s dans les 40 minutes suivantes.
- Plusieurs caisses par lieu (chaque caisse a sa file et sa caissière).

## Version 2.1
- Les PNJ calculent leur chemin (A* sur une grille de 30 px) et contournent les bâtiments.
- « Stock + » : case sous la case « Niveau » de chaque bâtiment (moulin, four, poulailler, étable, ruches, pâtisserie) :
  +5 en entrée et +6 en sortie par niveau (5 niveaux).
- « Étals + » (ferme, sous la caissière) et « Rayons + » (supermarché, sous les employés) : +4 produits par étal/rayon et par niveau (6 niveaux).

## Version 2.2 — fromage
- Ferme élargie (3 150 de large au lieu de 2 700) : 7ᵉ bâtiment « Fromagerie » (lait → fromage, 5 s), 9 000 €,
  débloquée après l'étable. Fromage vendu 45 €. 12ᵉ étal, rayon Fromage au supermarché (6 750 €), badge « Maître fromager ».
- À prévoir : rayon fromage au futur restaurant.
- Le quai passe après les étals de la ferme (priorité ×0,6) pour ne pas vider la boutique de la ferme.
- Mairie : le camion est verrouillé tant que le supermarché n'est pas acheté.
- Les clients passent en caisse dans leur ordre d'arrivée à la caisse (ticket).

## Version 2.3 — porcherie
- Ferme élargie à 3 600 : 8ᵉ bâtiment « Porcherie » (légumes → saucisses, 5,5 s), 15 000 €, après le champ de fleurs, avant les ruches.
  Saucisses vendues 50 €. 13ᵉ étal ; rayon Saucisses au supermarché (7 500 €) ; 13ᵉ palette ; badge « Charcutier ».
- Supermarché réorganisé : 7 rayons en haut, 6 en bas.

## Version 2.4
- Champ de blé double (10 colonnes, 30 pousses) ; les autres champs décalés vers la droite.
- Ordre des bâtiments : moulin, four, poulailler, étable, fromagerie, porcherie, ruches, pâtisserie.
- Étal du fromage juste après le lait. Ferme : jusqu'à 10 ouvriers (7ᵉ à 10ᵉ : 220 k, 450 k, 900 k, 1,8 M€).

## Ferme : déblocages (dans l'ordre, 2 visibles à la fois)
| Lieu | Prix | Produit (prix de vente) |
|---|---|---|
| Champ de blé | départ | Blé 3 € |
| Champ de maïs | 25 € | Maïs 5 € |
| Moulin | 100 € | Farine 10 € (1 blé) |
| Four à pain | 300 € | Pain 22 € (1 farine) |
| Poulailler | 900 € | Œufs 12 € |
| Potager | 2 800 € | Légumes 15 € |
| Étable | 6 000 € | Lait 18 € |
| Fromagerie | 9 000 € | Fromage 45 € (1 lait) |
| Champ de fleurs | 11 000 € | Fleurs 24 € (futur fleuriste) |
| Porcherie | 15 000 € | Saucisses 50 € (1 légume) |
| Ruches | 22 000 € | Miel 40 € |
| Pâtisserie | 50 000 € | Gâteau 110 € (farine + œufs + lait) |
| Canne à sucre | 400 000 € | Canne 45 € — volontairement hors de portée de la ferme seule |

## Améliorations
- Ferme : caissière (150 €), 6 ouvriers, bottes (vitesse), brouettes (capacité), pancarte (clients), label bio (prix),
  niveau de chaque champ / bâtiment (+35 % de vitesse par niveau, 9 niveaux) — case au sol à côté.
- Mairie (toute la ville) : veilleur de nuit (gains hors-ligne 1 h → 24 h), sac à dos (+2 objets / niveau), camion, points de l'école.
- Vêtements (joueur seulement) : survêtement, salopette à poches, tablier de chef, rollers, costume chic, super-héros.

## Hors-ligne
Gains = revenu moyen des 5 dernières minutes × durée (plafonnée par le veilleur de nuit)
× (4 % + 1 % par ouvrier, max 8 % ; avant la 4.3 : 15 % + 3 %, max 30 %). Rien sans caissière.

## Version 3.0 — la grande réorganisation
- Ferme (5450 de large) : chaque champ au-dessus des bâtiments qu'il nourrit.
  maïs → moulin à maïs, poulailler ; blé (invendable) → moulin à blé, étable → fromagerie, crèmerie ;
  potager → porcherie ; verger (fruits vendus tels quels : la « respiration » du milieu de partie) ;
  fleurs (invendables) → ruches ; canne (invendable) → sucrerie ; cacao (invendable) + sucre → chocolaterie.
- Ordre / prix : moulin à maïs 60, poulailler 200, blé 400, moulin 700, étable 1800 (améliorations ×0,3),
  fromagerie 3000, crèmerie 4500, potager 6000, porcherie 9000, verger 12000, fleurs 16000, ruches 22000,
  canne 32000, sucrerie 45000, cacao 70000, chocolaterie 100000.
- Trois quais à la ferme : → supermarché, → boulangerie, → glacier (un camion chacun).
- Boulangerie-pâtisserie (20 000 €) : baguette, baguette de maïs, pain blé-maïs, brioches, pain d'épices,
  gâteau aux fruits, tartes, gâteau au chocolat.
- Glacier (40 000 €) : glace vanille, sorbet aux fruits, glace au chocolat.
- Boulangerie et glacier ont leur propre quai → supermarché (25 rayons, prix ×2).
- Sauvegarde version 3 : l'ancienne partie est convertie, mais une remise à zéro est conseillée.

## Version 3.1 — un ouvrier par zone
- Les ouvriers de la ferme appartiennent à une zone (maïs ×2, blé ×2, potager, verger, fleurs, canne, cacao : 9 en tout).
  Ils ne servent que les bâtiments et étals de leur zone, se reposent sous leur champ, et ne remplissent pas les quais.
- Ordre conseillé par les prix : maïs, blé, maïs, blé, potager, verger, fleurs, canne, cacao
  (250, 1000, 3500, 8000, 9000, 14000, 22000, 40000, 85000 €). Case à gauche du « Niveau » du champ.
- Bottes et brouettes restent devant le hangar. Sauvegarde version 4 : les anciens ouvriers sont répartis dans l'ordre.
- Supermarché : 1 objet livré = 10 objets en réserve. Étable : 2 laits par ration de blé.

## Version 3.2 — les drones
- Les ouvriers ne chargent plus les camions. Un drone par étal de la ferme (base « H » sous l'étal ; même prix pour tous : 800 € à la ferme, 2 500 € à la boulangerie, 4 000 € au glacier),
  achetable dès qu'un lieu reçoit les camions. Il prend les produits de SON étal et les porte au quai qui en manque le plus.
- Au départ : 1 objet, aller-retour 25 s (= intervalle du camion) → un seul objet par livraison.
- Hangar (après le premier drone) : Soute (jusqu'à 10 objets, 9 niveaux) et Hélices (6 niveaux, aller-retour 25 s → 9 s).
- Le joueur peut toujours déposer lui-même sur les quais. Boulangerie et glacier aussi : un drone par vitrine,
  soute et hélices à côté des employés (prix ×2 à la boulangerie, ×3 au glacier). Aucun employé ne remplit de quai.

## Version 4.0 — l'école
- L'école (5 000 €, sur la carte avant le supermarché). Les élèves arrivent au portail ; on les inscrit à l'accueil
  (le joueur ou la secrétaire, 1 200 €). 13 salles : 6 primaire, 4 collège, 2 lycée, 1 université.
  Chaque salle : 1 à 6 tables (case « Table » à l'endroit de la prochaine), un prof (case sur son bureau).
  Une classe avance si elle a un prof, ou si le joueur s'y tient.
- Formation : primaire 10 min, collège 20, lycée 40, université 80 (÷ 1 + points de formation / 100).
  Fin : l'élève monte au niveau supérieur (table libre + prof), sinon il part et rapporte 1 point :
  primaire → ouvrier, collège → marketing, lycée → comptable, université → formation.
- Points répartis à la mairie (bouton « Points de l'école »), définitifs après « Valider ». Pas de plafond.
  Ouvriers/employés : +1 % vitesse, +1 objet porté / 20 points ; mécaniciens (drones) : pareil pour les drones ;
  marketing : +1 % de clients ; comptables : +1 % de gains ; formation (école) : +1 % de vitesse de formation.
- Pancarte et label bio (et équivalents) supprimés ; sauvegarde v5 : niveaux convertis (20 marketing / 12 comptable par niveau).
- Absence : les classes avec prof continuent à moitié vitesse (points crédités au retour).
- Prix : salles primaire 0 / 1 500 / 4 000 / 9 000 / 20 000 / 45 000 ; collège 6 000 → 80 000 ; lycée 30 000 / 90 000 ;
  université 200 000. Tables 300 / 2 000 / 8 000 / 30 000 (×1,5 par table), profs 800 / 6 000 / 25 000 / 80 000.

## Version 4.1 — champs plus lents
- Durée de pousse : la 1re pousse d'un champ pousse à la vitesse de base ; à partir de 11 pousses, 6 fois plus lentement
  (progression linéaire entre les deux). Mesure (joueur automatique) : avant, 90-97 % des pousses étaient mûres en
  permanence ; maintenant 17 % à 15 min, 40-60 % dans la première heure.
- Potager, verger, fleurs, canne, cacao : 9 pousses (au lieu de 15).
- Niveau d'un champ : à partir du niveau 5, chaque pousse donne 2 récoltes (3 au niveau 9).
- Embauche libre : la case d'ouvrier apparaît dès que le champ de la zone existe ; seuls les prix guident
  (maïs 250 / 3 500, blé 1 000 / 8 000, potager 9 000, verger 14 000, fleurs 22 000, canne 40 000, cacao 85 000).
- Mairie : panneaux publicitaires supprimés (doublon avec le marketing) ; sauvegarde v6 : chaque niveau devient
  15 points de marketing dans chaque lieu.
- Correctif : un ouvrier (ou le joueur automatique) qui cherchait le compost partait vers le hangar (décor).

## Version 4.2 — le personnage
- La tuile « Vêtements » devient « Personnage » ; carte : Mairie et Personnage à gauche (séparés), lieux à droite.
- Équipements cumulables (clés perso.*) :
  pieds (chaussures, 8 niv., +10 % → +110 % de vitesse, 500 → 300 000 €) ;
  dos (sac, 8 niv., +2 → +20 objets, 250 → 260 000 €, remplace le sac à dos de la mairie) ;
  tête (toque, 6 niv., bâtiments proches +25 %/niv., 2 000 → 250 000 €) ;
  main, au choix (1 objet en main, 2 avec « Ambidextre » 150 000 €) : arrosoir (pousses proches +30 %/niv.),
  sifflet (ouvriers proches +20 %/niv.), mégaphone (+15 %/niv. de clients dans le lieu où tu es).
- Torse : tenues purement décoratives (200 → 10 000 €) ; sauvegarde v7 : la différence de prix est remboursée.
- Le personnage montre sa toque, son sac, ses chaussures et l'objet en main ; cercle de portée autour de lui.
- En jeu : deux boutons ronds (mairie, personnage) à côté du « ? », qui brillent quand un achat est possible.

## Version 4.3 — le matériel scolaire
- Local des fournitures (école) : 8 étagères qui se remplissent seules (crayons, cahiers ; géométrie, atlas ;
  calculatrice, microscope ; ordinateur, blouse), achetées avec la 1re classe de leur niveau (sans niveaux : elles restaient toujours pleines ; sauvegarde v8 : remboursés).
- Chaque étagère achetée : +15 % de vitesse de formation pour les classes de son niveau (et ses demandes).
- Une classe occupée demande de temps en temps un matériel de son niveau (bulle près du tableau). L'apporter :
  vitesse ×2 pendant 1 min. Le joueur ne ramasse au local que ce qui est demandé.
- Surveillant (2 max, 3 000 / 15 000 €) : apporte le matériel demandé, un peu moins vite que le joueur.
- Gains hors ligne : 4 % + 1 % par ouvrier (max 8 %).
- Le « ! » des lieux sur la carte ne compte que les achats réellement possibles.
- Près d'un achat au sol (bâtiment, champ, salle, étagère…), la bande d'aide dit à quoi il sert.

## Version 4.4 — passage en caisse
- Chaque objet prend du temps à passer en caisse : caissière 1,2 s (÷ 1 + 0,5 × niveau), joueur 0,5 s.
  Barre de progression au-dessus du client servi. Améliorations (8 niv., case près de la caisse, après la caissière) :
  Tiroir-caisse (ferme, 300 €), Scanners (supermarché, 1 500 €), Caisse rapide (boulangerie, glacier).
- En file, impatience après 25 s (au lieu de 12) et départ après 90 s (au lieu de 60).
- 5 s par objet testé : la ferme (une seule caisse) s'effondrait (réputation à 1, revenus ÷ 10).
- Crème : 48 € (au lieu de 26).

## Version 4.5 — l'arrêt de bus
- Dans chaque lieu, à gauche du portail : un arrêt de bus avec une case par destination (carte + lieux achetés).
  On reste 1 s dessus pour partir. Raccourcis : 1 ferme, 2 école, 3 supermarché, 4 boulangerie, 5 glacier, 0 carte,
  V mairie, P personnage.
- Points de l'école : « +10 » place jusqu'à 10 points (ce qui reste), cumulable.

## Version 4.6 — moins de creux avant le supermarché
- Supermarché : 8 000 € (au lieu de 15 000). Joueur automatique : école ≈ 1 h, supermarché ≈ 2 h (au lieu de 2 h 35),
  ≈ 116 €/s à 4 h (au lieu de ≈ 60).
- Commandes spéciales (ferme) : dès 3 étals, un habitant commande 2 ou 3 produits (5 à 12 de chaque) ; 5 min pour les
  déposer dans la caisse des commandes (à droite des étals) ; récompense = 3 × leur prix. Une à la fois, une nouvelle
  3 à 5 min après. Affichée sous l'argent, partout. Sauvegardée (le temps s'arrête jeu fermé) ;
  si le temps est écoulé, ce qui a été livré est payé au prix normal. (Plus tard : commandes des lieux, ex. la cantine de l'école.)
- Prix des rayons du supermarché selon la progression : ferme 800 + ½ du prix du bâtiment/champ du produit
  (farine de maïs 850 … chocolat 50 800) ; boulangerie 3 000 + ½ recette ; glacier 5 000 + ½ recette.
- Bandeau « Objectif » en haut : le prochain lieu à acheter et la progression de l'argent.

## Version 4.7 — tout au clavier
- Sur la carte et dans les fenêtres, les flèches (ou ZQSD) déplacent une grosse main. Restée 1 s sur un bouton, elle
  l'active (cercle qui se remplit ; on peut répéter, ex. « +1 ») ; Entrée ou Espace : tout de suite.
  « Quitter » et « Oui, tout effacer » : seulement avec Entrée. La main ne vise que la fenêtre ouverte ;
  en haut/bas d'une liste, elle la fait défiler. La souris reste utilisable (la main disparaît dès qu'elle bouge).

## Version 4.8
- Camions animés : celui du quai repart vers la droite au départ, le suivant arrive par la gauche et attend ;
  à la réserve des lieux livrés, le camion arrive, décharge et repart.
- Drones : base → étal (ils y prennent la marchandise) → quai → base, à vitesse constante (80, +30 %/niveau
  d'hélices) ; les trajets n'ont plus tous la même durée ; petite pause aléatoire sur la base.
- École : les salles ont des murs (porte en bas) ; élèves, surveillants et joueur passent par la porte.
- Blé : 3e ouvrier (18 000 €, entre le verger et les fleurs). Équipe complète : 10 ouvriers.
- Gains hors ligne : calculés sur le revenu moyen des 15 dernières minutes, sans les commandes spéciales.
- Réserve pleine : un quai n'accepte plus un produit dont la palette d'arrivée serait pleine (en comptant ce qui
  attend sur les quais) ; le camion ne charge que ce qui rentre : plus rien ne se perd.
- Correctif : le « 1 objet = 10 » du supermarché n'était en fait pas appliqué par les camions ; il l'est maintenant.

## Rythme mesuré (joueur automatique, cmd/balance, v3.0)
moulin à maïs ≈ 4 min, blé ≈ 9 min, moulin ≈ 16 min, étable ≈ 42 min, fromagerie ≈ 1 h,
crèmerie ≈ 1 h 30, potager ≈ 2 h, verger ≈ 2 h 15, supermarché ≈ 2 h 45, boulangerie ≈ 7 h, ruches ≈ 8 h.
Un humain sera sans doute un peu plus lent.

## Technique
- Go 1.24 + Ebitengine 2.8. Tout est dessiné par le code (formes + police Go), sons synthétisés.
- Dessin : triangles regroupés en lots, rendu 2× puis réduit (anticrénelage).
- Interface : 1080 unités de haut, largeur selon l'écran.
- `sim/` : toute la logique (sans affichage) ; `cmd/balance` : simulation accélérée.
- Sauvegarde : ToutUneVille_sauvegarde.json à côté de l'exe (jeu portable sur clé USB), toutes les 20 s et en quittant.
  Secours si le dossier n'est pas modifiable : %AppData%\ToutUneVille\sauvegarde.json (aussi relue au premier lancement).
- Compilation Windows :
  `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o dist/ToutUneVille.exe .`
- Options : `-fenetre` (démarrer en fenêtre), `-captures dossier` (captures automatiques, développement).

## Prochaines étapes prévues
- Fleuriste (vend les fleurs), restaurant (rayon fromage, fruits), hôtel, zoo, école, hôpital, prison, parc d'attractions…

- Affichage de l’argent : sous 1 M le montant entier (999 999 €), au-delà notation scientifique avec un chiffre après la virgule : 1,2 × 10⁶ €, 1,5 × 10⁹ €…
- Ouvriers qui s’ennuient : après 8 s sans travail, ils s’installent (assis sur une botte de foin et s’endorment après 40 s, bâillent en s’étirant, ou sifflotent). Ils repartent dès qu’il y a du travail.
- Tenues du personnel selon le lieu (staffLook) : ferme vert + casquette ; boulangerie veste blanche, tablier fariné, charlotte ; glacier tablier rayé rose + calot ; supermarché polo bleu, gilet orange, badge ; école gilet + sifflet. Caissières assorties. Hors ferme, l’ouvrier qui s’ennuie s’assoit sur une caisse.
- Parking sous la route de chaque boutique (ferme, supermarché, boulangerie, glacier) : sim/parking.go + parking_draw.go. Clients en voiture (≈64 %), vélo, moto (casque), trottinette ; ils se garent, traversent au passage piéton, reviennent au véhicule. Sans place libre : à pied. Les voitures s’arrêtent au passage piéton et derrière le véhicule de devant ; voitures de passage toutes les 6–16 s. Les clients encore en voiture ou qui retournent à leur véhicule ne comptent pas dans le plafond de clients (équilibre inchangé : école 1:04, super 2:01, boulangerie 4:05). Hauteur des lieux : ParkH.
- Clients : ils contournent les rayons et caisses (cWalk, A* de nav.go, comme les employés). Supermarché : abri à caddies (24) à droite de l’entrée ; on prend un caddie en entrant (sinon on porte à la main), les articles vont dedans (puis des sacs après la caisse) et on le rapporte avant de sortir. Équilibre inchangé.
- Commandes de la cantine : sources de commandes à parts égales (orderSources : ferme ; + école dès que école ET boulangerie ouvertes ; plus tard hôpital, prison…). La cantine commande, à livrer à la BOULANGERIE (caisse « Commandes » à droite des améliorations), 1 pain par personne présente : primaire = baguette, surveillants + secrétaire = baguette de maïs, profs = pain blé-maïs, collège = brioche, lycée = pain d’épices, université = gâteau aux fruits. 10 min, récompense ×3 comme à la ferme, livré partiel payé au prix normal. Order.At = lieu de livraison (sauvegardé). Bandeau hors du lieu : « Commande à livrer : Boulangerie » ; pastille sur la tuile de la carte et « ! » sur l’arrêt de bus.
- Réserve de fleurs (Kind Store, « reserve_fleurs ») à droite du champ de fleurs, construite avec lui : 40 fleurs. L’ouvrier des fleurs n’y porte que le surplus (priorité ×0,12, les ruches d’abord) ; le joueur peut y déposer. Base de drone prévue dessous (StorePad, en pointillés « Drone : avec le fleuriste ») pour le futur camion vers le fleuriste.
- Camions et mécaniciens (save v9) : plus d’amélioration « Camion » à la mairie (niveaux remboursés au chargement). Les camions d’un lieu s’améliorent avec ses points « mécaniciens » : intervalle 25 s/(1+pts/100), charge 20+pts/2, quai 10+pts/10 places par produit. Les mécaniciens n’agissent plus sur les drones (soutes et hélices seulement). Badge « Poids lourd » : 100 points de mécaniciens dans un lieu. Bot : avant le supermarché il économise au-delà de 3 000 € (reproduit l’ancien blocage), et met la moitié de ses points « ouvrier » en mécaniciens une fois le supermarché acheté. Équilibre : école 1:04, super 1:58, boulangerie 3:49, 203 €/s à 5 h.
- Entrées des machines (icône + quantité) dessinées par-dessus les personnages (machineInputs) : la caissière de la boulangerie cachait le miel du pain d’épices. 3 entrées : nombres en quinconce.
- Mairie = page des points de l’école (touche V, tuile, raccourci), avec le veilleur de nuit en bandeau en haut. Avant l’école : petite fenêtre avec le veilleur seul. Tuile : « Points de l’école, veilleur » ou « N point(s) à répartir ! ».
- Quais : 20 places par produit au départ (+1 tous les 10 points de mécaniciens). Soute des drones : +2 objets par niveau (19 au max), prix ×1,48 par niveau (dernier ≈ 35 000 € à la ferme).
- Commandes : le hasard est ré-amorcé à chaque chargement (graine fixe → même première commande à chaque lancement) ; jamais deux fois la même commande ni le même habitant de suite (lastOrder).
- Soute : 30 niveaux (61 objets), hélices : 15 niveaux (×1,9 par niveau). Quai = 20 + 2 × niveau de soute du lieu + points de mécaniciens/10. Camion : 60 produits par voyage + points/2.
- Points « ouvrier » : à la ferme = Agronomes, à la boulangerie et au glacier = Chefs : +1 % de vitesse de production (champs, animaux, machines) par point. Ils n’agissent plus sur les ouvriers (vitesse et charge : bottes/brouettes, baskets/plateaux seulement). Supermarché : pas de case (croix « Rien à fabriquer ici ») ; case mécaniciens vide : croix « Pas de camions ici ».
- Glacier : 4 machines. Glace nature (lait, gratuite, 42 €), Sorbets (fruits, 12 000, 55 €), Glace aux fruits (lait + fruits, 22 000, 90 € — nouveau produit GlaceFruitLait ajouté en fin de liste), Glace au chocolat (lait + chocolat, 40 000, 130 €). La crème ne sert plus au glacier. Badges : « Cent boules » (glaces nature), « Quatre parfums ».
- Commande ratée (temps écoulé) : −1 étoile de réputation au lieu de livraison (ferme ou boulangerie). Annoncé dans le message de la nouvelle commande.
- Ferme : on apparaît juste après le portail (1250, 1440), comme dans les autres lieux (avant : sur le chemin sous les champs).
- « FERME » (lu « fermé ») et « La ferme » (insulte) remplacés par « MA FERME » / « Ma ferme » : panneau d’entrée, pancarte, camions, bus, carte, badges, nom du lieu.

## Version 4.0 — nouvelle ferme, crèmerie, immense supermarché (sauvegarde v10 : les parties d'avant repartent de zéro)
- **Ferme** (6 900 px de large, 14 emplacements de bâtiments) :
  - maïs (16 colonnes, 48 pousses) → moulin à maïs, poulailler, **mare aux canards** (cuisses de canard, 2 500 €) ;
  - blé (22 colonnes, 66 pousses) → moulin, étable, **chèvrerie** (lait de chèvre, 3 500 €), **bergerie** (lait de brebis, 5 000 €) ;
    plus de fromagerie ni de crèmerie à la ferme ;
  - potager, verger, fleurs (+ réserve), canne, cacao, puis **caféiers** (café vert, non vendable, 150 000 €) →
    **torréfacteur** (café en grains, 220 000 €) → **moulin à café** (café moulu à partir du café torréfié, 320 000 €) ;
  - champs remplis **en serpent** (rangée du bas →, milieu ←, haut →) ; prix des pousses inchangé (1,18^n) ;
  - ouvriers : 3 au maïs, 4 au blé, 1 au café (13 au total) ; 16 étals ; caisse des commandes, hangar et cases déplacés à droite ;
  - quais : supermarché, boulangerie, **crèmerie**, glacier.
- **Boulangerie** : pains et viennoiseries seulement (baguette, baguette de maïs, pain blé-maïs, brioche,
  **croissant** = farine + beurre, **pain au chocolat / chocolatine** = farine + beurre + chocolat ; il faut la crèmerie).
  Tartes, gâteaux et pain d'épices iront à la future pâtisserie. Cantine : lycée = croissant, université = pain au chocolat.
- **Crèmerie** (35 000 €, entre la boulangerie et le glacier) : 3 laits ; crème, beurre (fait avec la crème,
  chaîne interne), fromage blanc, yaourts et fromages de vache, chèvre, brebis (9 machines, 5 par rangée, 3 400 px).
  Quais vers le supermarché et la boulangerie (le beurre).
- **Glacier** : 60 000 €. Ateliers paramétrables (largeur, machines par rangée, quais) ; recettes « needs » (lieu requis).
- **Supermarché immense** : 4 800 px, 3 allées de 13 rayons (39 places, 35 produits), 5 caisses, 10 employés,
  40 caddies, 45 clients, parking 3 000 px.
- Carte : 5 colonnes de tuiles (réduites à la taille de l'écran) ; crèmerie ; pâtisserie et crêperie « Bientôt ». Bus : touche 6.
- Camions : le nom du lieu de départ sur le flanc. Nouveaux badges (chèvrerie, bergerie, mare, café, crèmerie).
- Bot : laisse tomber les commandes sans pénalité ; au-delà de 30 pousses, il fait d'abord les bâtiments.
- Équilibre (bot) : école 1:09, super 2:02, boulangerie 4:02, crèmerie 5:26, glacier 7:22, chocolaterie 9:06 ; 590 €/s à 10 h.
- Crèmerie : 2e rangée de machines décalée d’un cran à droite (shift2), plus rien derrière la caissière.
- Mare aux canards : proposée juste après le poulailler (1 000 €, cuisses à 22 €), étal juste après les œufs.
- Ferme : une cour tout à gauche (près du portail, qui ne bouge pas) : le hangar en haut avec bottes, brouettes, soute, hélices ; la caisse des commandes sous le chemin central. Le reste de la ferme est décalé de FarmX0 = 650 (shiftFarm), largeur 7 550.
- Cour de gauche (réservée au joueur, dalle de béton avec liseré jaune « RÉSERVÉ AU FERMIER ») : hangar en haut (niveau des champs), dessous 1re colonne bottes/brouettes, 2e colonne soute/hélices ; caisse des commandes sous le chemin central. Le chemin du haut commence au champ de maïs.

## 4.1 — étape 1 : corrections en vrac
- Laits de vache, chèvre et brebis au même prix : 30 € (à 18 €, le revenu chutait de 40 % ; à rediscuter avec le supermarché). Dessins distincts : bouteille bleue (vache), brique verte (chèvre), pichet en terre (brebis).
- Moulins : les pales tournent dans l'autre sens. Veilleur : bouton d'achat vert.
- Commandes : plus d'annonce « −1 étoile » dans le bandeau ; l'encart montre « Gain : X € » et « Perte : 1 ★ ». Gain doublé si livrée en moins d'1 min (ferme) ou 2 min (cantine) : Order.Fast, FastLeft().
- Niveau des machines écrit en clair (« Niv. N ») au lieu d'étoiles ; mot « DÉPÔT » retiré.
- 40 noms de clients pour les commandes.
- Ouvriers : ce qu'ils portent sans destination est gardé, et les places libres servent à d'autres travaux ; compost seulement les bras pleins depuis 30 s.
- Camion vers le supermarché seulement s'il y a un rayon ouvert pour un produit du lieu (DockActive).
- Drone d'une vitrine proposé dès qu'un lieu acheté a une palette pour son produit (beurre → boulangerie).
- Croissants : il faut la baratte à beurre de la crèmerie ; pains au chocolat / chocolatines : beurre + chocolaterie (recipe.needs « lieu:station »).
- Ouvriers du blé : 6 (15 ouvriers à la ferme).
- Crèmerie plus haute (rangées 470 / 820, vitrines à 1190 ; file de 4). Boulangerie : 2e rangée décalée (rien derrière la caissière).
- Entrepôt (nouvelle amélioration, case dans la réserve) : palettes des ateliers 40 → 100 (+5 × 12), supermarché 300 → 600 (+25 × 12).
- Réserve de fleurs invisible tant que le fleuriste n'existe pas.
- Équilibre : école 1:12, super 2:13, boulangerie 4:37.

## 4.1 — étape 2 : école et points (sauvegarde v11)
- L'école est offerte dès le début (une table, un prof). Hors ligne, plus d'élèves : seulement de l'argent. Aide « ? » propre à l'école (avertissement en rouge, durée des formations, taux d'échec).
- Échec en fin de formation : 1 sur 6 (Pédagogie : 1 sur 7, 8…) ; l'élève repart avec un point du niveau d'en dessous (rien au primaire). Levels « ecole.echecs ».
- Points (sim/school.go, PointKind{Key, Type, Group, Name, Desc, Val}) :
  - Primaire (ouvrier) : Agronomes (champs), Soigneurs (animaux), Entraînement (vitesse, charge /10), Mécaniciens (drones vitesse/charge, camions départs/charge, machines de la ferme vitesse/rentabilité), Chefs (machines qui cuisinent, vitesse/rentabilité).
  - Collège (marketing) : Marketing, Patience (multiplie les seuils d'attente des clients).
  - Lycée (comptable) : Comptables, Négociation (améliorations ×1/(1+n/100)), Logistique (temps des commandes).
  - Université (formation) : Formation, Pédagogie.
  - Rentabilité : chance de ne pas consommer un ingrédient n/(n+100), au plus 75 %.
- Les champs n'ont plus de niveau (remplacé par les Agronomes).
- Mairie : 4 onglets (un par niveau), liste des lieux à gauche, cartes à droite, +1 / +10, Valider / Annuler.
- Bot : répartit chaque type de point là où il y en a le moins parmi ses usages préférés.
- Équilibre : super ~2:15 (inchangé).

## 4.1 — étape 3 : zones du joueur et personnage (sauvegarde v12)
- Chaque lieu a sa zone du joueur (sim/yard.go, yard_draw.go) : dalle de béton grise (même fond que la cour de la ferme),
  560 de large ; à gauche de la ferme, des ateliers et de l'école (x = -620 pour les ateliers et l'école), à droite du supermarché (près de son entrée).
  De haut en bas : hélicoptère + téléporteurs (2 colonnes × 3), « OUVRIERS » (embauche, vitesse, capacité),
  caisse des commandes, vestiaire. Le joueur arrive à l'hélicoptère.
  Le hangar de la ferme est supprimé. Le surveillant de l'école est aussi dans la zone.
- L'hélicoptère remplace le bus (même fonctionnement : 1 s sur une case, raccourcis 0-6) ; son rotor tourne pendant l'attente.
- Vestiaire : s'arrêter sur son paillasson ouvre la page « Personnage » (aussi touche P et la carte). Le bouton rond du HUD est supprimé.
- Personnage : tenues décoratives supprimées. Zones tête / dos / mains / pieds, un objet porté par zone (« porte.<id> » dans Levels),
  mains : 1 objet (2 avec Ambidextre, acheté en restant appuyé 1,2 s sur la 2e case). Le premier niveau acheté se porte tout seul si la zone est libre.
  Un objet rangé n'agit pas.
- Ensemble du diplômé (5 niveaux chacun) : chapeau (tête), toge (dos), craie (main), mocassins (pieds) :
  +20 % de vitesse de formation par niveau, seulement dans la classe où se trouve le joueur (jusqu'à ×5 avec les 4 au max).
  Prix 2 000 → 220 000 €. Badges « Nouveau look » (un équipement) et « Diplômé » (les 4 portés).
- Correctif : plus de Soute ni d'Hélices à acheter (zone du joueur) ; les drones ne s'améliorent qu'avec les points
  « Mécaniciens » de l'école : charge 1 objet + 1 tous les 2 points, vitesse +3 % par point. Le joueur automatique y met des points.
  Les commandes remontent sous les améliorations des ouvriers.

## 4.1 — étape 4a : la nouvelle ferme (sauvegarde v12)
- Plus de viande : mare aux canards, potager et porcherie supprimés (cuisses de canard, légumes, saucisses).
  Champ de maïs : 10 colonnes (au-dessus de ses 2 bâtiments), 2 ouvriers au lieu de 3.
- La canne, le cacao et le café (avec sucrerie, chocolaterie, torréfacteur, moulin à café) quittent la ferme : ils iront
  à la ferme exotique (tuile « Bientôt » sur la carte, entre la crèmerie et la boulangerie). En attendant, pas de sucre en poudre
  ni de chocolat : glaces et pains au chocolat sont bloqués (« ferme exotique, bientôt ») ; la cantine commande des croissants à la place.
- Serre (6 colonnes : carottes, tomates, courgettes, poireaux, choux, pommes de terre) et verger (fraisiers, pommier, poirier,
  cerisier, abricotier, figuier) : une colonne par produit, achetée à part (6 000 → 42 000 €, serre et verger mêlés).
  Chaque colonne a 1 case au départ ; on achète les suivantes vers le haut (8 max, prix = prix du produit × 12 × 1,4^n).
  La ferme monte donc au-dessus des champs (Place.Top = -420, grille de chemins décalée) ; au-dessus du maïs et du blé : un étang (décor).
- Serre : après chaque récolte la case est vide ; on prend des sachets de graines (gratuits, caisse au pied de la colonne ;
  on ne prend que ce qu'il faut) et on marche sur les cases vides. Les ouvriers (1 par colonne) replantent aussi.
- Petits marchés (étals à auvent) sous la serre et sous le verger ; les 7 autres étals s'élargissent jusqu'à la serre ; le miel sous les ruches.
- Fleurs 50 000 €, ruches 65 000 €. 21 ouvriers (2 maïs, 6 blé, 12 colonnes, 1 fleurs), 250 → 60 000 €.
- Glacier (6 machines) : sorbet à la fraise (gratuit), sorbet à la cerise ; glaces fraise, cerise, chocolat, poire-chocolat
  (lait + crème + sucre en poudre + œufs + fruit ou chocolat). La crèmerie envoie aussi un camion au glacier.
- Ordre des lieux : supermarché 7 000 €, crèmerie 25 000 €, (ferme exotique), boulangerie 45 000 €, glacier 100 000 €.
  Joueur automatique : supermarché ≈ 2 h 05, crèmerie ≈ 3 h 30 (boulangerie à 60 000 € : ≈ 6 h 05). Il économise pour le prochain lieu
  quand il est à ~10 min de recettes, et n'achète plus les niveaux de champs (que le joueur ne peut pas acheter).
- Supermarché : 14 rayons par allée (41 produits), palettes plus étroites. Nouveaux produits : sucre roux / en morceaux / en poudre (pour plus tard).
- Badges : potager, canne, mare, café, sucrerie, chocolaterie, cacao, porcherie retirés ; « Main verte », « Serre pleine »,
  « Jardinier » (100 sachets plantés), « Verger plein » ajoutés.

## 4.1 — étape 5 : le nouveau supermarché (sauvegarde v12)
- Plan (sim/super.go, sim/superpark.go, super_draw.go) : zone du joueur à gauche ; entrepôt (en haut) et magasin découpés en espaces
  (Produits de la ferme, Légumes, Fruits, Crèmerie, Boulangerie, Glaces, puis Boucherie-charcuterie, Pâtisserie, Alcools « Bientôt ») ;
  colonne des caddies et sas d'entrée/sortie ; route d'accès ; parking (168 places au sol) et parking à étages (70 places par étage).
  Route du haut : camions et voitures ; route du bas : voitures. Chaque camion s'arrête derrière l'espace de son lieu.
- Un espace est fermé (barrière, « Il faut la crèmerie »…) tant que son lieu n'est pas acheté (légumes : la serre ; fruits : le verger).
- Magasiniers par espace (4 chacun, « super.ouvriers_<espace> ») : ils ne remplissent que leurs rayons.
- Même prix que partout (SellMult 1) ; 1 objet livré = 2 en réserve (au lieu de 10).
- Clients : tous en voiture et avec un caddie. Au plus (rayons ouverts × 5) × (1 + marketing) en même temps (300 max).
  Chacun achète entre 3 et (rayons ouverts × 2) articles, de droite à gauche, puis passe à la caisse la plus avantageuse (file + distance).
  Pas de place ou pas de caddie : il repart aussitôt, mécontent (réputation −0,02) ; l'aide le signale.
- Places et caddies : 10 au départ, +10 par achat (case au bord du parking, case au-dessus des caddies), 300 au plus.
- 12 caisses (1 500 € → ~200 000 €) et leurs caissières ; caisses à scanner : 0,5 s par article (÷ points « Caisses »).
  Scanners supprimés. Points Mécaniciens du supermarché : Caisses (vitesse) et Caddies (vitesse de marche des clients).
- Petits magasins (ferme, boulangerie, crèmerie, glacier) : un client prend 3 produits différents au plus, 10 objets au plus ;
  10 clients en même temps au plus (+1 tous les 10 points de marketing).
- Performances : ~0,2 ms par pas de simulation avec 160 clients ; les clients et voitures hors de l'écran ne sont pas dessinés.
- Prix des lieux revus : supermarché 7 000 €, crèmerie 22 000 €, boulangerie 50 000 €, glacier 80 000 €.
  Joueur automatique : supermarché ≈ 2 h 10, crèmerie ≈ 2 h 45, boulangerie ≈ 4 h 45, glacier ≈ 7 h (estimé).
  Il économise aussi au supermarché (et ailleurs) pour le prochain lieu quand il est à ~10 min de recettes.

## 4.1 — l'école redessinée (d'après le plan)
- À gauche, la cour des petits (parcours de tricycles avec trois petits qui roulent, toboggan et balançoires, marelle).
- En haut, la cour de récréation : terrain de basket, deux tables de ping-pong, tables de pique-nique, bancs sous les arbres, joli parc avec bassin.
- Rangée du haut : P1, P2, P3, C1, C2, C3, L1, L2 (porte en bas, sur le couloir). Rangée du bas : P6, P5, P4 (porte en haut à droite),
  l'accueil (portes sur le couloir et sur la rue, en face du portail) et le local des fournitures (sous C2 à L2).
  À droite, sur les deux rangées : l'amphithéâtre de l'université (gradins en arc, 6 places, porte sur le couloir).
  Collège : 3 salles (au lieu de 4). Géométrie : SchoolX0, SchoolColW, SchoolRow1Y/2Y, SchoolAmphi(), SchoolAccueil(), SchoolFourn().
- Chaque salle a une case « Vidéoprojecteur » (prix du prof × 1,5) : formation 50 % plus rapide dans la salle (écran et faisceau quand on y fait cours).
- Personnage : la craie devient un livre (livre de poche → livre d'or), même effet.

## 4.1 — retouches après essai
- Drones : achetables dès que le rayon du supermarché peut être acheté (ou est ouvert), ou dès que le lieu qui s'en sert
  est acheté (ex. le beurre, dès la boulangerie), même sans sa machine.
- Personnage : plus de niveaux (chaussures et sac 12, toque 10, objets en main et ensemble du diplômé 9 ; jusqu'à ~7 M€).
- Boulangerie et glacier « hauts » comme la crèmerie (plus d'espace entre les rangées de machines et les vitrines).
  Ateliers : le bâtiment commence à x = 20 (les cases caissière, vitrines, caisse rapide sont dedans).
- Ferme : la case d'embauche est sous le milieu de son champ et dit « Ouvrier du blé 1/6 », « Ouvrier du maïs 1/2 »…
- Bandeau « Va accueillir les élèves à l'école (touche 2) ! » ailleurs qu'à l'école, quand des élèves attendent, qu'une table
  est libre et qu'il n'y a pas de secrétaire (après les 5 premiers clients de la ferme).
- Bottes, brouettes, baskets, plateaux, rollers, chariots supprimés partout : seuls les points d'Entraînement (primaire) font
  marcher et porter les employés (charge : +1 objet tous les 5 points, au lieu de 10).
  Joueur automatique : supermarché ≈ 2 h 12, crèmerie ≈ 2 h 47, boulangerie ≈ 5 h 05.
- Vitesse des caisses : seulement les points « Caisses » (Mécaniciens, +2 % par point) dans tous les lieux qui vendent ;
  tiroir-caisse et caisse rapide supprimés.
- Plus de niveaux pour les bâtiments (fours, moulins, animaux…) : seuls les points de l'école les accélèrent
  (soigneurs, mécaniciens, chefs : +3 % par point). La case « Stock + » reste, à la place de l'ancienne case « Niveau ».
  Badges « … au maximum » de la ferme : agrandir le stock au maximum.
- École : tables moins chères (primaire 60 € → 300 € pour la 1re salle) ; l'accueil n'a plus de murs.
  Joueur automatique : supermarché ≈ 2 h, crèmerie ≈ 2 h 55, boulangerie ≈ 4 h 55.

## 4.1 — étape 6 : la ferme d'élevage et la boucherie-charcuterie (sauvegarde v13)
- Deux nouveaux lieux après le glacier : la ferme d'élevage (90 000 €) et la boucherie-charcuterie (140 000 €).
  Raccourcis 7 et 8 ; l'hélicoptère a maintenant 4 rangées de téléporteurs (la rangée des employés descend à y = 640).
- Ferme : le grenier à foin (20 000 €, au-dessus du champ de blé, invisible tant que la ferme d'élevage n'est pas achetée)
  transforme le blé en foin, rangé dans la grange à foin. L'étang est plus petit. Nouveau quai « → ferme d'élevage ».
  Les ouvriers du blé s'occupent aussi du foin.
- Ferme d'élevage (pas de clients, ne gagne rien elle-même) : réserve maïs / foin / pommes de terre ; 4 espaces, chacun
  ses éleveurs (embauche dans la zone du joueur) :
  volaille (poulailler et mare : maïs → poulets, canards ; abattoir à deux entrées), bovins (grand pré : foin → vaches
  et veaux, avec le taureau), ovins (grand pré : foin → moutons et agneaux), porcs (porcherie : pommes de terre → cochons).
  Les carcasses vont dans les frigos (chambre froide) ; des drones de fret (5 × plus de charge) les portent au camion
  frigorifique vers la boucherie. Déblocages : mare 15 000, bovins 40 000 et ovins 60 000 (il faut le grenier),
  porcs 80 000 (il faut les pommes de terre). Points : soigneurs (bâtiments d'animaux), mécaniciens (abattoirs, drones, camions).
- Boucherie-charcuterie : une caissière, peu de clients (mais chers), 4 espaces avec leurs bouchers, chaque espace
  montre son prochain déblocage.
  Volaille : poulet cru entier (préparation), rôtisserie, cuisses, puis aiguillettes, magret, foie gras (canards).
  Bœuf et veau : steaks, hachoir, rôtis, morceaux de veau. Mouton et agneau : gigots, côtes. Charcuterie : saucisses,
  jambons, côtelettes, pâtés. Quai vers le supermarché, dont l'espace « Boucherie-charcuterie » ouvre (6 colonnes).
- Nouvelles mécaniques (sim) : machines à deux sorties (Two / Item2 / Pile2 / OutZone2, pour les prés), étals sans
  clients (NoSale : grange, frigos), stations d'un espace (Team) et ShopZone (elevageZones, boucherieZones).
- Joueur automatique : supermarché ≈ 2 h, crèmerie ≈ 3 h, boulangerie ≈ 4 h 55, glacier ≈ 7 h 05,
  ferme d'élevage ≈ 7 h 35, boucherie ≈ 9 h 20.

## 4.1 — retouches après l'étape 6
- Partout : les cases d'embauche disent « +1 » (« Ouvrier du maïs +1 », « Magasinier +1 », « Volaille +1 », « Surveillant +1 », « Table +1 »…) au lieu de « 1/2 » ; les messages aussi.
- Commandes : « Nouvelle commande : le coiffeur ! », « Commande livrée (le coiffeur) : +… € » (plus de « de le » / « de les »).
- École : les surveillants sans travail attendent dans le couloir, devant l'accueil et le local des fournitures
  (avant : dehors, en bas de l'école, hors de vue et cachés par le bandeau d'aide).
- Supermarché, taille des caddies : le client tire bien 3 à (rayons ouverts × 2) articles. Il réserve ce qui est
  libre en rayon ; le reste de sa liste, il le prend s'il le trouve à son passage, ou attend un peu le magasinier,
  puis repart sans râler s'il a au moins 3 articles. Un client ne vient que s'il y a au moins 3 articles libres.
  Rayons : 30 articles (au lieu de 16), +4 par niveau.
  Correction : un client qui prenait plus que sa réservation faisait « grossir » les réservations du rayon (fuite).

## 4.1 — petites modifications (commandes crèmerie, formation express…)
- Crèmerie : une caisse des commandes (zone du joueur) ; des particuliers y commandent 2 ou 3 de ses produits.
- École : le local des fournitures est plus haut (le nom des étagères ne touche plus le mur) et a 3 portes,
  une entre deux colonnes d'étagères. Panneau du local entre deux colonnes.
- École : formation express. Case « Formation express » dans chaque classe (en haut à gauche) ; le prix dépend de ce
  qu'il reste à faire aux élèves assis (formation complète : 200 € primaire, 800 € collège, 3 000 € lycée,
  12 000 € université, par élève). Un intervenant (costume, mallette) arrive par le portail, fait cours 10 s :
  toute la classe est formée (même sans prof), puis il repart. Il faut quitter la case pour en racheter une.
- Ferme : le maïs pousse plus vite (5,5 s au lieu de 7) pour un début de partie plus rapide.
- Supermarché : dans l'entrepôt, seulement le nombre sous chaque palette (le dessin est déjà sur la palette),
  et plus le nom des espaces (il est déjà sur le panneau des rayons).
- Sons : on n'entend que ce qui se passe dans le lieu où l'on est (les messages des autres lieux s'affichent quand même).
- Nouvelle commande : sonnerie de téléphone à l'ancienne (« drriing… drriing »), entendue partout.
- Graines : les ouvriers replantent sans bruit ; le joueur fait juste un tout petit « pof » très doux (le son joyeux reste pour l'achat d'une nouvelle case).
- Serre et verger, ouvriers plus malins : ils prennent d'abord leurs sachets de graines (au pied de la colonne),
  attendent les pousses qui mûrissent dans moins de 5 s pour cueillir toute la colonne d'un coup, replantent
  chaque case sur place, puis vont à l'étal. Ils ont une cagette (8 places : toute la colonne).
  Les sachets de graines ne prennent plus de place dans les bras (joueur compris).
  Mesure (une colonne de tomates de 8 cases, 1 ouvrier, étal vidé en continu, 20 min) : 99 → 225 tomates livrées.
- Verger : une case achetée est d'abord de la terre nue, puis l'arbre (ou le fraisier) pousse : petit, moyen, grand
  (Plant.Young, durée = 1,5 pousse de fruits). Ensuite les fruits : petits, moyens, gros (verts), puis gros et de la
  bonne couleur → on cueille ; seuls les fruits disparaissent, l'arbre reste. Dessin : drawOrchard (farm_draw.go),
  colonne dessinée du haut vers le bas (l'arbre de devant cache celui de derrière).
- Carte : « Port » (bientôt) après le glacier, « Caviste » (bientôt) après la boucherie.

## 4.1 — la ferme exotique (sauvegarde v14)
- Nouveau lieu après la crèmerie (35 000 €), touche 5 (l'hélicoptère a 5 rangées de téléporteurs, touches 1 à 9).
  Comme ma ferme : champs, bâtiments, étals, caissière, clients, commandes de particuliers, drones, camions
  (supermarché, boulangerie, glacier). Six espaces, chacun ses ouvriers (embauche sous le premier champ de l'espace) :
  fruits (ananas, bananier, cocotier, manguier : colonnes comme le verger, l'arbre pousse puis les fruits),
  sucre (canne → raffinerie : sucre en morceaux → moulin à sucre : sucre en poudre),
  cacao (cacaoyers → chocolaterie : cacao + sucre en poudre = tablettes), café (caféiers → torréfacteur : grains →
  moulin à café : moulu), riz (grande rizière, sachets), épices (vanille, théiers → séchoir : boîtes de thé, cannelle).
  Le moulin à sucre est « partagé » (Station.Shared) : la chocolaterie (espace cacao) s'y sert.
- Ordre et prix : ananas offert, canne 3 000, raffinerie 6 000, bananier 8 000, moulin à sucre 11 000, cocotier 15 000,
  cacao 20 000, chocolaterie 26 000, manguier 32 000, café 38 000, torréfacteur 45 000, moulin à café 55 000,
  rizière 65 000, vanille 80 000, théiers 95 000, séchoir 105 000, cannelle 120 000.
- Glaces au sucre : il faut le moulin à sucre (exotique:moulin_sucre) ; au chocolat : la chocolaterie.
- Supermarché : les fruits exotiques vont dans l'espace Fruits (4 colonnes) ; nouvel espace « Épicerie exotique »
  (sucres, chocolat, cafés, riz, vanille, thé, cannelle).
- Nouveaux produits : ananas, bananes, noix de coco, mangues, riz, vanille, feuilles de thé, thé, cannelle.
- Joueur automatique : crèmerie ≈ 2 h 45, ferme exotique ≈ 3 h 50, boulangerie ≈ 4 h 50, glacier ≈ 6 h 10.
- Supermarché : plus personne n'attend devant un rayon qui a des articles (il se sert, même s'ils étaient réservés
  par d'autres ; les réservations ne dépassent jamais le stock). Le compteur des caddies affiche ceux qui sont pris
  (« Caddies pris : 108 / 150 »), comme le parking (avant : ceux qui restaient, ce qui prêtait à confusion).
- Serre : la caisse de sachets est à gauche, sa zone juste à droite, dans l'axe étal ↔ colonne (trajet tout droit).

## ⚠️ Règle : ne jamais remettre la sauvegarde à zéro
La joueuse le fait elle-même si elle le veut. Ne plus changer SaveVersion : les nouveautés doivent se charger
avec une sauvegarde existante (lieux, stations et niveaux absents : valeurs par défaut).

## 4.1 — école, supermarché
- École : quand il y a des tables libres en primaire (plus que d'élèves dans la file), un élève arrive toutes les
  2 à 4 s (sinon 8 à 12 s) : l'école tourne à pleine capacité même quand la formation est très rapide.
- Supermarché : l'épicerie exotique a sa barrière « FERMÉ » (toutes les barrières « barriere_* » se dessinent).
- Supermarché en miroir : les premiers espaces (ferme, légumes, fruits…) sont à droite, près de l'entrée, et dans
  chaque espace les premiers rayons et palettes aussi. Mur gauche à x = 100.
- Zone du joueur du supermarché : sous la route du bas, à l'horizontale (setupYardH : hélico, 5 × 2 téléporteurs,
  Rayons +, Entrepôt, vestiaire). Un passage piéton mène de la zone aux caddies et au sas d'entrée.
- Supermarché : les caisses 6 à 12 se dessinent (la liste des caisses dessinées s'arrêtait à 5).
- Parking du supermarché en sens unique (plus aucun croisement) : arrivée par la route du bas (voie proche), route
  d'accès à gauche du parking (on monte), allées vers la droite, route de sortie à droite des places au sol
  (SuperExitX, on monte) jusqu'à la route du haut, départ vers la droite. Le parking à étages est de l'autre côté de
  la sortie (porte sur la sortie, à l'allée n° 3 ; on y va par l'allée du bas). Flèches peintes, « ENTRÉE » / « SORTIE ».
- Crèmerie : les quais juste après la dernière vitrine (fromage de brebis), le premier vers le supermarché ; le
  compost dans la boutique, à droite des vitrines. Ferme : le compost à droite de l'étal du miel.
- École : local des fournitures encore plus haut (rangées d'étagères plus espacées).
- Ferme : la serre et le verger ont chacun une seule équipe (« Ouvrier de la serre », « Ouvrier du verger »),
  6 ouvriers au plus, un par colonne ouverte ; un ouvrier va où il y a du travail. Les anciennes équipes par
  colonne (sauvegardes) rejoignent leur équipe. Un ouvrier ne monte plus en haut d'une colonne pour moins de
  3 légumes ; les sachets de graines en trop sont rangés (plus de promenade avec un sachet inutile).
- Points d'école « Mains expertes » (Entraînement, tous les lieux avec employés) : les employés prennent et posent
  la marchandise plus vite (+1 % par point ; pts_mains).
- Serre, verger, fruits exotiques : quand il reste de la place dans ses bras après une colonne, l'ouvrier va
  cueillir dans une autre colonne de son équipe (chainJob : au moins 2 mûrs ou presque, la plus proche), puis livre
  tout. Mesure (3 colonnes, 1 ouvrier, 10 min) : il couvre les 3 colonnes et porte jusqu'à 2 sortes à la fois.
- Ferme exotique aérée (W = 5800 ; espaces écartés, passages entre les champs). Sucre et café : 3 ouvriers ;
  riz : 1 seul (un niveau d'embauche plus haut que le maximum est ramené au maximum). Des canards dans la rizière.
- Fleurs et miel : champ de fleurs doublé (6 colonnes, 18 cases ; la ferme s'élargit de 240), six ruches au lieu
  de trois (une ruche toutes les 3 s au lieu de 6 : deux fois plus de miel), 2 ouvriers des fleurs (le 2e à
  75 000 €, dernier de l'ordre d'embauche).
- Touches : Tab ouvre la carte de la ville (et, sur la carte, ramène au dernier lieu) ; Échap ne sert plus qu'à fermer une fenêtre.
- Supermarché : le message « Parking plein » / « Plus de caddies » passe avant les autres conseils (il était caché
  par « Tu peux acheter… ») ; en arrivant au supermarché, on voit aussi les refus survenus pendant qu'on était ailleurs.
  Mesure sur la vraie sauvegarde (marketing 111 : 263 clients voulus pour 250 places) : la réputation tombe de 2,1
  à 1,2 en 10 min ; avec assez de places et de caddies, elle remonte à 5. Mains plus rapides (×2, ×4, ×10) ou
  2 magasiniers de plus par espace : aucun effet mesurable (ce ne sont pas eux qui manquent) → non changés.
- Ferme exotique : la case d'embauche dit tout ce dont s'occupe l'ouvrier (« Épices » : vanille, théiers,
  cannelliers et séchoir à thé).
- Simulateur : `go run ./cmd/balance -humain [jours]` (options -seance 30 -pause 120) : séances de 30 min entre
  8 h et 23 h, jeu fermé entre deux (vraie sauvegarde écrite puis relue : gains hors ligne compris), partie
  commencée un dimanche à 15 h. Le bot « humain » finit ses lieux avant d'en acheter un autre (rien de bon marché
  restant, champs complets « pour le plaisir »), embauche volontiers, prend le veilleur de nuit, répartit ses
  points sur tout ce qui existe, gère pousses/niveaux/stocks des autres lieux ; pas de formation express.
  BALANCE_SAVE=fichier.json écrit la sauvegarde finale (pour comparer avec une vraie).
  Comparaison avec la vraie partie (dim 15 h → mar 17 h, 6 h de jeu) : la joueuse a 805 €/s, 8,9 M gagnés,
  super + crèmerie + exotique ; le bot humain 71 €/s, 1 M, super seulement (récoltes ×3, livraisons ×7 chez elle).
  Le bot reste donc très en dessous d'une vraie joueuse : ses temps sont un minimum pessimiste.
- Commandes : plus d'argent, un cadeau (sim/gifts.go), annoncé dès l'arrivée de la commande (message, bandeau,
  caisse) ; tirage au hasard parmi les habitants, donc les cadeaux spéciaux sont rares :
  particuliers → ventes ×2 dans le lieu de la commande (5 min) ; la maîtresse d'école → 1 point université
  (pts.formation) ; la cantine de l'école → l'école forme 2 fois plus vite ; le maire → lieux à moitié prix
  (PriceOf, ancien prix barré, conseil « va sur la carte ») ; le garagiste → camions et drones ×2 ; la fleuriste →
  « embellissement » : des fleurs poussent partout dans le lieu (en pot à l'intérieur) et des pétales volent,
  pour faire joli (flowers_draw.go) ; le vétérinaire → animaux et ruches ×2 dans toute la ville ; le marin →
  bateaux ×2 (seulement quand le port existera : il ne commande pas avant).
  Livraison express : cadeau doublé (voir plus bas : l'effet, pas la durée). Commande ratée : cadeau perdu et −1 étoile.
  Un seul cadeau à la fois : la commande suivante attend la fin du cadeau en cours (bandeau « Cadeau » avec le
  temps restant, à la place de la commande). Le temps du cadeau ne s'écoule que jeu ouvert (sauvegarde : Cadeau,
  relu après le calcul des gains d'absence). Les ventes ×2 ne comptent pas dans le revenu des absences.
  Une ancienne commande d'une sauvegarde (sans cadeau) est encore payée en argent.
- Ferme exotique, décor du nord (exoticWild, exotique_draw.go) : une cascade en haut à gauche (falaise, au-dessus des
  arbres fruitiers, x ≈ 420) tombe dans une rivière rapide qui file vers la droite (y −540 à −425, courant animé,
  rochers tous les 520), fougères sur la berge ; la forêt amazonienne au nord (deux rangs d'arbres) et sur les
  côtés ouest et est. Le joueur monte jusqu'à la rivière (Top −400) ; Place.DecoTop (−950) laisse la caméra
  montrer le décor.
- Supermarché : jamais plus de 290 clients à la fois (SuperMaxClients), quel que soit le nombre de rayons et de
  points de marketing. Parking (300) ou caddies (300) au maximum et plus de place : le client ne vient pas, sans
  mécontentement (les refus ne comptent que tant qu'on peut encore acheter places ou caddies ; des voitures qui
  repartent gardent leur place un moment, d'où 63 refus en 10 min avec 290 clients avant ce changement).
- Caisses : une caisse sans caissière garde ses clients (ils attendent puis repartent fâchés) : c'est voulu, le
  joueur doit encaisser lui-même ou embaucher (ne pas « corriger »).
  Mesure (sa sauvegarde, tous les rayons, 10 min) : 9 caisses avec caissière suffisent pour 290 clients (files de
  10 au plus, 2 fâchés, réputation 3 → 5) ; même résultat de 150 à 290 clients, et avec 12 caisses.
- LE PORT (sim/port.go, port_draw.go), 85 000 €, après le glacier (touche 0 ; Tab : la carte). Plan : la mer à
  gauche (et au nord), la criée en bois sans murs au centre (x 2700 à 4150), la zone du joueur à droite en haut
  (setupYard(4300)), le parking à droite en bas ; la route passe sur un pont au-dessus de la mer. Place.Water :
  rectangles d'eau où personne ne marche (solidAt).
  Une jetée part de la criée vers l'ouest (y 640 à 960). Quatre sections de 520 (de la criée vers le large) :
  au nord les bateaux (sardine, cabillaud, thon, saumon), au sud les parcs (huîtres, moules, saint-jacques,
  bassin à gambas). Un panier (Pallet, 40) par produit au bord de la jetée.
  Bateaux (Boat, pas sauvegardés) : 1 offert avec la section (la sardine dès l'achat), jusqu'à 4 (« Bateau +1 »
  sur la jetée) ; chacun a son couloir (il part tout droit vers le nord, disparaît, revient : jamais de croisement) ;
  20 s le voyage ; il vide sa soute (1 + pts/3) dans le panier. Aucun humain à bord.
  Parcs : 4 × 4 cases sous l'eau (Field Dredged : seule la drague récolte), 1 case au départ, « Case +1 » depuis
  la jetée ; une drague par parc (bras jaune, filet pour les gambas) va chercher la case mûre la plus proche et
  ramène 1 + pts/4 coquillages dans le panier.
  Ouvriers du port (8 au plus, embauche à l'entrée de la jetée) : paniers → étals. Le joueur porte et encaisse.
  Criée : deux rangées de 4 étals (poissons en haut, coquillages en bas ; un drone par étal vers le quai du camion),
  la caisse au milieu, clients seulement pour ce qui est en stock. Supermarché : espace « Poissonnerie ».
  Points (mécaniciens) : bateaux vitesse / soute, dragues vitesse / quantité ; plus les points habituels.
  Prix de vente : sardine 30, cabillaud 50, thon 70, saumon 90, huîtres 110, moules 125, saint-jacques 150,
  gambas 170. Déblocages : 15 000 → 250 000 €. Mesure (sa sauvegarde, sans points) : 6 €/s au début, 26 €/s avec
  3 poissons, 2 bateaux chacun et 4 ouvriers, 71 €/s tout acheté (sa ferme : 30, crèmerie 71, exotique 46).
  Le marin commande au port ; son cadeau (bateaux ×2) marche.
- Zone du joueur : six rangées de téléporteurs (11 destinations avec le port) ; améliorations, commandes et
  vestiaire un peu plus bas. Zone horizontale (supermarché) : trois rangées de cinq.
- Port : « Paniers + » (clé port.entrepot, comme l'entrepôt ailleurs), dans la criée à droite de « Étals + » :
  40 → 100 produits par panier en 12 niveaux (6 000 € puis ×1,6).
- Port : au départ, 1 poisson par voyage (+1 tous les 3 points « Bateaux : soute ») et 1 coquillage par passage
  de drague (+1 tous les 4 points « Dragues : quantité ») : les points de l'école sont indispensables.
- Favoris (Game.Fav, sauvegardé : Favoris) : les touches 1 à 9 et 0 vont aux lieux choisis. Sur la carte, la main
  (ou la souris) sur un lieu + un chiffre : il prend cette touche (il quitte l'ancienne ; l'ancien occupant n'a plus
  de touche). Au départ : les touches d'avant (DefaultFav). La touche s'affiche sur la vignette de la carte et sur
  les téléporteurs (rien si le lieu n'est pas un favori). Tab : la carte.
- Zone du joueur plus large (YardW 830, elle grandit vers la gauche : les lieux donnent toujours l'ancien bord
  gauche, sauf le port qui la décale) : 32 téléporteurs (4 colonnes × 8 rangées) ; améliorations à y 912 ;
  commandes en bas à gauche, vestiaire en bas à droite. Zone horizontale (supermarché) : 2 150 de large, vers la
  gauche, 30 téléporteurs (10 × 3).
- Port : jetée deux fois plus large (y 520 à 1040, 520 de large) : paniers et cases au bord, une allée libre au
  milieu ; bateaux et parcs suivent (PortBerthY, PortParcY dépendent de la jetée). Ouvriers du port en
  poissonniers (marinière, grand tablier ciré bleu, bottes jaunes, bonnet ; look.mariniere, look.boots) ;
  caissière en marinière.
- Cadeau du maire : il marchait (PriceOf) mais se voyait mal ; sur la carte, bandeau rouge « Cadeau du maire …
  Encore m:ss » et « (−50 %) » après le prix des lieux à vendre.
- Règle des employés : autant d'employés que de lieux exploitables de la zone (champs, machines, bâtiments
  d'animaux, parcs). Ferme : maïs 3 (champ, moulin, poulailler), blé 5 (champ, moulin, étable, chèvrerie,
  bergerie), serre 6, verger 6, fleurs 2 (champ, ruches). Exotique : fruits 4, sucre 3, cacao 2, café 3, riz 1,
  épices 4. Élevage : volaille 4, bovins 3, ovins 3, porcs 2. Boucherie : volaille 6, bœuf 4, agneau 2,
  charcuterie 4. Boulangerie 6, crèmerie 9, glacier 6 (autant que de machines). Port 8.
  Pas appliquée : supermarché (4 magasiniers par espace, pas de ressources) et école (2 surveillants).
  Une sauvegarde avec plus d'employés que le maximum en garde le maximum (blé : 6 → 5).
- Supermarché : un magasinier par rayon (Max = nombre de rayons de l'espace ; coûts ×3 jusqu'au 4e, puis ×1,15).
- Points des collégiens (type « marketing ») : « Clients » (pts_marketing) et « Patience » (pts_patience) ne
  s'achètent plus (les points déjà placés comptent toujours). À la place :
  Panier moyen (pts_panier, lieux qui vendent) : +1 % par point ; chaque article d'un client : +1 produit tous
  les 100 points, le reste en chance ; 10 objets au plus, +1 tous les 10 points.
  Clients fidèles (pts_fidele) : gains d'absence × (1 + moyenne des points des lieux qui vendent / 100).
  Réclame (pts_reclame, lieux à commandes) : durée du cadeau × (1 + pts/100), fixée à l'annonce (Order.Dur) ;
  si la personne tirée est un particulier, chance min(50 %, pts/200) de tirer à la place une personne spéciale.
  Badges « Bien en vue » et « Star de la pub » : points de collégiens (anciens et nouveaux) au lieu du marketing.
- Points « Soigneurs : Sélection génétique » (pts_soin_rent, ferme et ferme d'élevage) : les animaux qui mangent
  (poulailler, étable, chèvrerie, bergerie, ruches ; mare, prés, porcherie) consomment moins, comme la rentabilité
  des machines (RentSave : −50 % à 100 points, 75 % au plus). À ajouter dans tout futur lieu où des animaux mangent.
- Mairie, cartes des points : leur hauteur s'adapte au nombre de cartes (tout tient au-dessus de Valider/Annuler ;
  textes et boutons +1/+10 réduits d'autant, police à 80 % au moins).
- Serre : plus de graines. Les légumes repoussent tout seuls après la récolte (comme le maïs, le blé, les fruits) ;
  plus de caisses de sachets. Station.Serre marque les colonnes de la serre (dessin, achat de case) ; Replant et
  le code des graines restent mais ne servent plus (anciens sachets : les ouvriers les jettent). Badge « Jardinier » :
  ouvrir les six colonnes de la serre (ou 100 sachets déjà plantés).
- Livraison express : c'est l'effet du cadeau qui double, pas sa durée (Boost.Mult 4 au lieu de 2) : ventes ×4,
  lieux au quart du prix, école/camions et drones/animaux/bateaux ×4, grand embellissement (fleurs plus grandes,
  deux fois plus de pétales), 2 points université. La commande l'annonce : « Livrée avant m:ss : ventes ×4 … ! ».
- Correction : les rayons « Poissonnerie » du supermarché restaient fermés (« D'abord à la ferme ») : produced()
  ne connaissait pas le port ; et sans rayon au supermarché, les drones du port ne s'affichaient pas. Le port
  compte maintenant (étal construit au port → rayon achetable), et un rayon fermé dit « D'abord au port ».
- Boulangerie, recettes : brioche = farine, œufs, beurre, sucre en poudre ; croissant = farine, œufs, lait, beurre,
  sucre en poudre ; pain au chocolat = farine, œufs, beurre, chocolat. Brioches et croissants demandent donc le
  beurre (crèmerie) et le moulin à sucre (ferme exotique). La réserve reçoit aussi le sucre en poudre (camion de
  la ferme exotique).
- Commande de l'école : tous les adultes (profs, surveillants, secrétaire) veulent du pain blé-maïs (plus de
  baguette de maïs). ⚠️ Règle : une commande peut demander un produit pas encore fabriqué (c'est voulu : ça
  pousse à ouvrir la nouvelle marchandise) ; ne jamais remplacer par un produit disponible.
- Ateliers : une machine à plusieurs ingrédients est plus large (260 + 70 par ingrédient au-delà de 2), sa zone
  de dépôt aussi (jeu aéré). Réserve : palettes resserrées s'il y en a beaucoup.
- Supermarché : caisses plus bas (SuperRegY 1390), rangées de rayons un peu plus serrées (220), espaces et
  barrières jusqu'à 1170 (SuperBarY1), bas du magasin à 1604 (SuperFloorY1) : un couloir derrière les caissières
  permet de passer d'un espace ouvert à l'autre même quand celui du milieu est fermé. L'entrepôt est interdit aux
  clients (Place.NoCust ; grille de chemins à part pour les clients : gridFor(true), routeC, clearC).
- Camions : le camion du port porte « LE PORT » (avant : « MA FERME » par défaut, d'où l'impression qu'il
  s'arrêtait au mauvais endroit ; il s'arrête bien au-dessus de la poissonnerie).
- Glacier (7 recettes, 3 300 de large, 11 palettes) : sorbet fraise, sorbet mangue (15 000 €), sorbet ananas
  (25 000), glace cerise (35 000), glace noix de coco (50 000), glace chocolat (65 000), glace poire-chocolat
  (90 000). Glaces : lait, crème, sucre en poudre, œufs + le parfum. Nouveaux produits SorbetMangue, SorbetAnanas,
  GlaceCoco (sorbet cerise et glace fraise ne se font plus).
- ⚠️ Règle : jamais de machine derrière la caissière (au-dessus de la caisse, à gauche des vitrines) : la 2e rangée
  de machines est décalée d'un cran vers la droite (shift2) ; glacier corrigé.
- Supermarché : chaque espace a assez de colonnes pour tous ses rayons (3 par colonne, calculé) ; colonnes de
  320 (un rayon de 180 : grand passage entre voisins, marges égales) ; poissonnerie avant la boucherie.
- Glacier : machines écartées (colW 720), rangées plus hautes (row0 440, écart 300 : passage avant les vitrines) ;
  quai juste après la dernière vitrine, compost à droite de la 4e machine (glace cerise) ; toutes les fabriques de
  la même couleur (la glace chocolat était bleue : reste d'une ancienne couleur).
- Ferme : grenier à foin au milieu du champ de blé (au-dessus), grange décalée à droite (la case « Stock + »
  ne la touche plus).
- Ferme d'élevage : « Frigos + » dans la zone du joueur après les éleveurs ; « Entrepôt » à gauche de la réserve ;
  compost à droite de la porcherie ; plus de conseil « Embauche une caissière » là où il n'y a pas de caisse ;
  route du haut (camions de ma ferme) ; quai du camion frigorifique entre les frigos bovins et ovins (x 1420).
- Ateliers (boulangerie, crèmerie, glacier, boucherie) : « Entrepôt » à gauche de la réserve, compost bien dans
  le bâtiment. Boucherie : le carrelage partout (plus de sol coloré par espace, seulement leur nom).
- Points du lycée : « Négociation » ne s'achète plus (points déjà placés : comptent toujours). Mairie : la liste
  des lieux défile (molette ou boutons Haut / Bas) quand elle est trop longue.
- Camions : « Camions : charge » renforcé : +2 produits par voyage par point (avant +1 tous les 2) et quais
  +1 place tous les 2 points (avant tous les 10). Mesure sur sa sauvegarde (8 min) : le quai de la ferme était
  plein (32 par produit) — les camions limitaient bien. Mais l'essentiel des rayons vides venait des magasiniers
  (rayons vides avec palette pleine : 9 en moyenne ; avec un magasinier par rayon : 1) et, pour le reste, de la
  production (œufs, choux, pommes de terre, beurre, fromage blanc, yaourts, fruits exotiques : quai vide).
- Rayons vides du supermarché (sim/rayons.go) : sa sauvegarde du 11/11 (7 000 €/s) avait ~20 rayons presque
  vides, entrepôt vide, magasiniers inoccupés. Les maillons qui bloquaient, lieu par lieu : boulangerie et glacier
  = drones (charge 3 et 1) ; viennoiseries = beurre de la crèmerie ; glaces = crème ; sorbets mangue/ananas = fruits
  de l'exotique ; exotique = camion (100 par voyage pour 13 produits) puis drones (thé, cannelle : 60 s de trajet) ;
  crèmerie = production. Elle refuse un camion « par produit » : un lieu riche demande plus de mécaniciens, voulu.
  Ajouté : sous le quart de sa contenance, un rayon montre une pastille (magasinier bleu, camion orange, drone
  violet, usine rouge + l'ingrédient qui manque, cadenas gris), selon la cause la plus fréquente des ~30 dernières
  secondes ; devant le rayon, une bulle explique et dit quoi faire (taille constante à l'écran) ; le message du bas
  résume les deux causes principales (après les conseils urgents, avant les achats possibles).

## 4.1 — prix selon la carte, ateliers aérés (12 novembre)
- Constat sur sa sauvegarde (8 500 €/s, 10 lieux) : le supermarché fait 96 % des revenus (8 111 €/s ; port 80,
  crèmerie 61, exotique 48, glacier 48, boulangerie 40, ferme 31, boucherie 10). Les lieux tardifs étaient presque
  gratuits : ferme exotique 35 000 € et tout son contenu ≈ 1,9 M (≈ 3 min de revenus) ; le bot humain achetait
  exotique, boulangerie et glacier en 20 min.
- ⚠️ Règle : les prix dépendent de la POSITION DU LIEU SUR LA CARTE (sim.MapOrder, = ordre des tuiles de drawMap),
  pas de l'ordre d'achat : il faut inciter à ouvrir les lieux dans l'ordre de la carte. Un nouveau lieu se met dans
  MapOrder, à sa place. g.Places est trié dans cet ordre (points d'école, listes…).
- sim/prices.go : les 4 premiers lieux (ferme, école, supermarché, crèmerie) gardent leurs prix (début rapide). Dès
  le 5e (ferme exotique), chaque lieu coûte 2 × plus que le précédent : achat 500 000 € (exotique), 1 M, 2 M, 4 M,
  8 M, 16 M (boucherie) ; contenu complet = contenu de la crèmerie (≈ 16 M) × 2^(rang − 4). Place.Scale = cible /
  contenu de base : tous les prix du lieu (déblocages, améliorations au sol, stocks, drones, employés, pousses) sont
  multipliés par ce même coefficient (exotique ×17, boulangerie ×15, glacier ×13, port ×45, élevage ×144, boucherie
  ×43), arrondis à 3 chiffres. Les rayons du supermarché gardent leurs prix (calculés avant).
  Choix de la conceptrice : ×2 à chaque lieu, POUR TOUJOURS ; pour que ça tienne jusqu'au 20e lieu, les futurs lieux
  devront vendre plus cher (chaque nouveau lieu doit à peu près doubler les revenus). Elle prévoit aussi des lieux
  qui n'envoient rien au supermarché (pour qu'il ne soit plus le centre de tout).
- Sauvegarde : les montants payés (déblocages, cases au sol, stocks, pousses) sont écrits SANS le coefficient du lieu
  et remultipliés au chargement : une ancienne sauvegarde garde tout ce qui était payé (pas de SaveVersion changée).
- Supermarché : 1 objet livré = 3 en réserve (avant 2).
- Ateliers (atelier.go) : chaque machine est placée selon sa vraie largeur + sa case « Stock + » (stockBoxW 118) +
  une allée (machineGap 240 ; glacier 320) ; le lieu s'élargit s'il le faut (boulangerie 3 140, crèmerie 3 620,
  glacier 4 020). Rangées à 450 et 800, vitrines plus bas (shelfY + 120) : un couloir de ~100 sous la 2e rangée
  (on passe sans marcher dans une zone). Bases des drones plus près des vitrines (Station.PadOff 85 : le mur du
  bas est à 1 514). Compost contre le mur de droite, à hauteur de la 1re rangée (crèmerie : il n'est plus dans
  l'allée ; glacier : il ne chevauche plus le « Stock + » de la glace cerise). Quais juste après la dernière vitrine
  (boulangerie : à droite des pains au chocolat). Boucherie : mêmes rangées et vitrines.
- Ferme d'élevage : cases « Stock + » pour les bâtiments d'animaux (poulailler, mare, prés, porcherie ; pas les
  abattoirs) ; le lieu s'élargit (3 500) et tout est espacé (espaces 150–1110, 1160–1810, 1860–2510, 2560–3010 ;
  quai à 1680 ; compost à 3130).
- Boucherie : « Il faut les bovins » alors qu'ils étaient achetés : needsMet cherchait une station « bovin » (le pré
  s'appelle pre_bovin) ; il accepte maintenant aussi l'identifiant d'un déblocage payé (builtOrUnlocked).
- Ferme : un 4e ouvrier du maïs (95 000 €) et un 7e ouvrier de la serre (120 000 €, quand les 6 colonnes sont
  ouvertes), en fin d'ordre d'embauche (demandés par la conceptrice, au-delà de la règle « un par ressource »).
- Captures d'une vraie sauvegarde (shots_save.go) : `CAPSAVE=sauvegarde.json ./jeu -captures dossier`
  (CAPPLACES=boulangerie,glacier pour quelques lieux ; CAPSEC, CAPZOOM). Sous Linux : paquets libasound2-dev,
  libgl1-mesa-dev, libx*-dev, xvfb-run, et un ~/.asoundrc « pcm.!default { type null } ».
- Glacier (8 recettes) : la glace à la cerise devient la glace à la vanille (même place, 35 000 € de base ;
  produit GlaceVanille, renommé « Glace à la vanille », 160 €) ; nouvelle glace au café juste après (GlaceCafe,
  ajoutée en fin de liste des produits, 165 € ; 42 000 € de base). Les glaces n'ont plus ni lait ni sucre :
  vanille = crème, œufs, vanille ; café = crème, œufs, café moulu ; coco = crème, œufs, noix de coco ;
  chocolat = crème, œufs, chocolat ; poire-chocolat = crème, œufs, poires, chocolat. Réserve du glacier : fraises,
  mangues, ananas, vanille, café moulu, noix de coco, crème, œufs, chocolat, poires (plus de lait, sucre, cerises).
  8 serveurs (un par fabrique : 1,5 M et 3,2 M de base en plus). Supermarché : rayons Glace à la vanille et
  Glace au café. Sauvegarde : ce qui était payé pour la glace à la cerise (fabrique, stock, drone, rayon du
  supermarché) passe à la vanille (migrateGlaces, au chargement).
- Commandes : le garagiste (cadeau camions et drones ×2) ne commande pas tant que le supermarché n'est pas acheté
  (avant, ni camion ni drone : son cadeau ne servait à rien).
- Caisses : le joueur à moins de 170 d'une caissière (HelpDist, Place.PlayerHelps) l'aide : leurs vitesses
  s'additionnent (petite boutique : 1,2 s → 0,35 s par article ; supermarché : l'aide du joueur s'ajoute aux
  points « Caisses »). Bulle « Tu l'aides : ça va plus vite ! » au-dessus de la caissière. Pas à l'accueil de l'école.

## 4.1 — le domaine (11e lieu), drones en plus, silo à blé (13 novembre)
- LE DOMAINE (sim/domaine.go, domaine_draw.go), à la place de « Caviste » sur la carte (après la boucherie, rang 11 :
  32 M à l'achat, contenu ≈ 2 milliards par la courbe des prix ; coefficient ≈ ×330). Lieu « hybride » d'après son
  plan : au nord le houblon (gauche) et la vigne (droite) ; sous la vigne le stockage du raisin (réserve sans clients)
  et la machine à jus de raisin ; un chemin ; les fabriques : brasserie, presse à vin blanc, presse à vin rouge (une
  bassine, la presse et un foudre ; le rouge fermente plus longtemps : 10 s contre 6) ; à droite la distillerie en
  colonne (whisky, vodka, alcool de poire, cidrerie, pressoir à pommes), chacune en face de sa palette ; la réserve
  (palettes blé, pommes de terre, poires, pommes) contre une ROUTE VERTICALE des camions au bord droit (choix de la
  conceptrice : chaque lieu doit avoir sa particularité) ; les quais (supermarché, crêperie, zoo) au nord de la
  réserve ; le camion de ma ferme monte la route jusqu'à la réserve (backTruckV, drawDockV).
  Boutique : caisse + étals vin blanc, vin rouge, bière, cidre, alcool de poire, vodka, whisky ; réserves sans clients
  pour le jus de raisin et le jus de pomme (drones → quais). Le raisin ne se vend qu'au supermarché (rayon Fruits).
  Quais crêperie (cidre) et zoo (jus) : prêts, invisibles tant que ces lieux n'existent pas.
  Rien n'est offert : vigne, jus de raisin, vin blanc, vin rouge, houblon, brasserie, palette de pommes (il faut le
  pommier), pressoir, cidrerie, palette de poires (poirier), alambic, palette de pommes de terre (serre), vodka,
  palette de blé (silo à blé de ma ferme), whisky. Chaque machine de la distillerie attend sa palette.
  Équipes : vigne 4, houblon 2, distillerie 5 (embauches dans la zone du joueur). Points : agronomes, mécaniciens
  (machines, drones, camions), entraînement, caisses, panier, fidèles, réclame, comptables, logistique.
  Commandes : des particuliers (comme à la ferme). Zone du joueur : « L'alcool est dangereux pour la santé.
  À consommer avec modération. » (au-dessus du vestiaire).
  Prix de vente (le domaine doit doubler les revenus) : raisin 60, jus de raisin 120, jus de pomme 130, vin blanc 350,
  vin rouge 450, bière 500 (après les vins, à sa demande), cidre 550, alcool de poire 650, vodka 750, whisky 1 000.
  Mesure (tout débloqué, champs pleins, palettes pleines, sans points, 15 min) : tout est fabriqué, ≈ 300 €/s sur
  place, le reste part au supermarché.
- Supermarché : l'espace « Alcools » devient « Boissons » (jus, vins, bière, cidre, alcools ; ouvert avec le domaine) ;
  le raisin au rayon Fruits. Les rayons gardent les prix du supermarché (9 000 € + la moitié du déblocage de base).
- Ferme : silo à blé (30 000 €, à gauche du grenier à foin, caché tant que le domaine n'est pas acheté) : les ouvriers
  du blé y rangent du blé, un drone de fret l'emporte au quai « → domaine » (nouveau quai de la ferme).
- Palettes : une palette pas encore construite n'existe pas pour les camions (pallet() : Built).
- Ferme : un 2e puis un 3e drone par étal (« Drone +1 », 3 puis 9 fois le prix du 1er) quand le produit part vers au
  moins 2 lieux (DroneMax, destCount). Station.Drones (liste) ; les drones d'un étal se partagent le stock (rien de
  pris deux fois) et vont chacun au quai qui en manque le plus. Mesure sur sa partie à 10 lieux : la plupart des
  drones volent 20 à 50 % du temps ; fraises (61 %, quai en manque 27 % du temps), pommes de terre (53 %, 20 %) et
  œufs (29 %, 12 %) saturaient. Elle craint que la production de pommes de terre ne suive pas : à surveiller.
- Ferme : la case d'embauche des ouvriers de la serre (et du verger) est une grande case (300 × 92) au milieu,
  sous les six colonnes, dans l'herbe entre les deux chemins (y 684 ; pas sur le chemin, à sa demande ; avant :
  petite case sous la 1re colonne) : le texte se lit en entier et on
  comprend que l'ouvrier est pour toute la serre, tout le verger.

## 4.1 — retouches (salade, quais, parking, aide…)
- La salade remplace le chou (nom « Salades », dessin de feuilles frisées) ; l'identifiant reste Chou / « chou »
  (sauvegardes, rayon du supermarché, drones…).
- Supermarché : le parking au sol est décalé de 90 vers la droite (SuperParkX = SuperCartX + 510) : la route
  d'accès (jusqu'à SuperCartX + 480) ne passe plus dessus ; ses allées partent de la route d'accès.
- Caissière sans client depuis 5 s (CashierBoredAfter ; Agent.Bored compté dans Place.step) : elle sifflote (notes
  de musique, comme les ouvriers qui s'ennuient : drawNotes).
- Ferme, quais (x définitifs, non décalés) : supermarché 1 700, boulangerie 2 050, crèmerie 2 892 (sous le lait de
  chèvre, au milieu des laits), ferme d'élevage 3 250, domaine 3 600, glacier 4 380 (juste à gauche des fruits).
- Supermarché, rayon d'un lieu pas encore ouvert : « Depuis la ferme exotique » (et « Depuis la crèmerie »,
  « Depuis le glacier », « Depuis le port », « Depuis le domaine »…) au lieu de « D'abord à… ».
- L'aide s'ouvre avec la touche « , ? » (avec ou sans majuscule), dans un lieu ou sur la carte. Les touches de
  caractères se lisent maintenant par le caractère tapé (AppendInputChars) : sur son clavier AZERTY, la touche
  « , ? » est à la place du M anglais (avant, elle coupait le son) ; M coupe le son (le caractère m).
- Ruches : stock plus cher (BaseCost 12 000 : 6 000 € puis ×2,2, après la bergerie ; avant 60 €).
- Ferme exotique : les noms des espaces (sucre, cacao, café…) au milieu de leurs champs ; la case « Ouvrier
  Fruits +1 » est une grande case dans l'herbe, au milieu sous les quatre arbres (comme la serre et le verger).
- Ressenti de la conceptrice (nouvelle partie, 4 h 55 de jeu, 1 375 €/s, ferme exotique en cours) : le délai pour
  atteindre le lieu suivant lui plaît ; elle doit bien choisir son prochain achat (c'est le but). Seule déception :
  le stock des ruches trop bon marché (corrigé). Garder ce rythme comme référence.
- Drones, dans TOUS les lieux (plus seulement la ferme) : un drone par lieu acheté qui demande le produit de l'étal
  (DroneMax = destCount : deux lieux → deux drones, trois → trois…), au plus un par quai du lieu ; chaque drone
  de plus coûte 3 fois le précédent. Le drone suivant ne s'achète que quand la demande augmente (nouveau lieu
  acheté, rayon ouvert au supermarché…). Sa partie : seuls les trois laits (supermarché + crèmerie) ont 2 lieux.
- Raffinerie « lente » (sa partie : 36 points de vitesse, ×2,08 → 1,44 s par sucre) : elle travaille 100 % du temps,
  la canne s'entasse devant : c'est le goulot de l'espace sucre. Décision de la conceptrice : ne rien changer, il
  faut mettre plus de points « Machines : vitesse » (pas de 2 sucres par canne, pas de temps de base plus court).
- Supermarché, choix de la caisse (superRegister) : le client estime le TEMPS d'attente (articles de tous les
  caddies devant lui × vitesse de la caisse) + un quart du temps de marche ; caisse sans caissière : +60 s (évitée,
  mais celui qui y va y reste : voulu). Avant : nombre de personnes + distance/700, d'où des files de 5 au milieu et
  de 1 aux bouts. Mesure (sa partie, 9 caisses, 10 min) : files moyennes 0,6 à 5,4 → 1,7 à 2,9.
- Boulangerie : pain de mie (PainMie, ajouté en fin de liste des produits, 32 €), juste après la baguette : farine de
  blé, 3,5 s, 1 500 € de base. 7 machines → 7 boulangers (800 000 € de base en plus). Supermarché : rayon Pain de mie
  (espace Boulangerie). Le contenu de la boulangerie grandit : son coefficient de prix baisse un peu (×15 → ×12).
- Ferme exotique : la case « Ouvrier Épices +1 » est une grande case dans l'herbe, au milieu de l'espace : l'ouvrier
  est pour toutes les épices, pas seulement la vanille. Le séchoir doit rester sous le thé (sa demande) : les champs
  sont dans l'ordre vanille, cannelliers, théiers (le thé en dernier, son séchoir dessous à droite, x 5 310) ; la
  case est sous les cannelliers, au milieu. Étals dans le même ordre. L'ordre d'achat ne change pas.
- Boulangerie : « Four à baguettes » s'appelle « Tradition », « Four à maïs » s'appelle « Baguette maïs »
  (identifiants inchangés).
- Ferme exotique, ordre d'achat des épices = ordre des champs : vanille 80 000, cannelliers 95 000 (avant 120 000),
  théiers 105 000 (avant 95 000), séchoir 120 000 (avant 105 000), prix de base. Sauvegarde : thé et séchoir
  payés en entier à l'ancien prix restent payés (migrateEpices).
- Bases des drones centrées sous leur étal, quelle que soit sa largeur (DronePad) : les étals de la ferme
  exotique (126, 220, 360 de large) avaient leur « H » décalé à gauche. Ferme comprise : son portail est déplacé
  entre la caisse et l'étal du maïs (FarmGateX 1 070 ; avant 1 250, où tombait la base du drone du maïs) ; le
  passage piéton et le parking le suivent (ParkX d'après Gate.X), clôture et panneau aussi.

## Page publique (GitHub)
- README.md bilingue (français puis anglais) : présentation, téléchargement, commandes, captures (docs/images),
  avis (formulaires d'issues), Tipeee (https://fr.tipeee.com/nathalie314/), licence, notes pour développeurs.
  Autrice affichée : Nathalie314.
- Licence : CC BY-NC-SA 4.0 (son souhait : qu'on puisse modifier et utiliser le jeu, mais pas se faire de l'argent
  dessus) ; les bibliothèques (Ebitengine, polices Go) gardent la leur. Fichier LICENSE.
- .github/workflows/release.yml : à chaque push sur main (ou à la main, onglet Actions), tests de sim, compilation
  Windows, ToutUneVille.zip publié dans une Release « version-N » marquée « latest ». Lien permanent :
  https://github.com/Nathalie314/Toute-une-ville/releases/latest/download/ToutUneVille.zip
- .github/ISSUE_TEMPLATE : « Signaler un bug » (bug.yml), « Proposer une idée » (idee.yml), lien Tipeee (config.yml).

## La pâtisserie (12e lieu)
- Atelier (patisserieSpec, newWorkshop), après le domaine sur la carte : 64 M à l'achat, contenu ≈ 4 milliards (×2).
  Particularité : chaque recette demande au moins 3 ingrédients. Rien n'est offert (même la 1re machine s'achète).
  Tartes aux pommes (pommes, beurre, farine ; 5 000 de base), riz au lait (riz, lait, vanille ; 9 000), clafoutis
  aux cerises (cerises, farine, œufs, lait ; 15 000), gâteaux au chocolat (chocolat, beurre, farine, œufs ; 25 000 ;
  produit Gateau qui existait sans être fabriqué), éclairs au café (farine, œufs, lait, beurre, café moulu ; 40 000),
  fraisiers (farine, œufs, lait, beurre, fraises ; 60 000). Prix de vente : 1 100, 1 250, 1 400, 1 600, 1 800, 2 000 €.
  Réserve de 11 palettes ; quais « → pâtisserie » à ma ferme (x 4 750, sous les fruits), à la crèmerie (beurre) et à la
  ferme exotique (riz, vanille, chocolat, café moulu). 6 pâtissiers, points de chefs, commandes de particuliers.
  Supermarché : l'espace « Pâtisserie » s'ouvre. Décor rose, tenues blanches à tablier rose et toque.
- Correction de NOTES : la cantine de l'école ne demande PLUS de pain d'épices ni de gâteau aux fruits (ces produits
  ont disparu du jeu) : primaire baguette, collège brioche, lycée croissant, université pain au chocolat, adultes
  pain blé-maïs (schoolOrder).
- Ateliers : le nom du lieu (panneau du bas) descend sur le mur (les bases des drones sont juste au-dessus).
- Drones : la description du premier drone ne dit plus « un drone de plus » (Desc reçoit le niveau à acheter).
- Ateliers : les derniers carreaux du sol sont coupés au bord (ils débordaient sur l'herbe, à droite et en bas).
  Pâtisserie : son quai « → supermarché » est juste à droite de la vitrine des fraisiers (x 1 610), sur la route.
- Badges pour les lieux qui n'en avaient pas : ferme exotique (9), ferme d'élevage (5), boucherie (8), port (8),
  domaine (8), pâtisserie (8), soit 126 badges. Base commune (placeBadges) : acheter le lieu, tout débloquer,
  toute l'équipe, premier client, N clients servis, 5 étoiles ; plus 2 ou 3 badges de fabrication par lieu.
  Sections Port, Domaine, Pâtisserie dans la page des badges. Glacier : « Cent boules » compte les glaces à la
  vanille (la glace nature n'existe plus), « Tous les parfums » = toutes les fabriques (il y en a 8).
  ⚠️ Règle (CLAUDE.md) : chaque nouveau lieu reçoit ses badges. Elle n'y tient pas, mais des joueurs adorent.

## Version navigateur (pour son iPad)
- Même code, compilé en WebAssembly (GOOS=js GOARCH=wasm) ; l'exe Windows reste identique. Les deux sont fabriqués
  à chaque push sur main (release.yml) : le .zip dans la Release, puis une 2e tâche « web » met la version web sur GitHub Pages
  (https://nathalie314.github.io/Toute-une-ville/ ; réglage à faire une fois : Settings → Pages → Source « GitHub Actions »).
- Sauvegarde : fichier JSON sous Windows (save_file.go), localStorage du navigateur sur le web (save_web.go,
  clé « ToutUneVille_sauvegarde »), avec une sauvegarde de plus quand on quitte ou cache la page (pagehide).
  Les deux parties sont séparées.
- Tactile (pointer.go) : un doigt posé = clic maintenu (on avance vers lui, on appuie sur les boutons) ; deux
  doigts = pincer pour zoomer. Pas de bouton « Quitter » sur le web ; la ligne d'aide du bas parle du doigt.
- web/index.html : écran de chargement vert avec barre de progression (≈ 19 Mo), plein écran sur iPad avec
  « Sur l'écran d'accueil » (icône web/icone.png).
- Téléphones (Android, iPhone) : le jeu se joue à l'horizontale. Tenu à la verticale (écran tactile), la page
  affiche « Tourne ton téléphone » (web/index.html) ; pas de mode vertical (décision : les gens tournent leur téléphone).
  Petit écran (navigateur, moins de 600 px de haut : scr.Small) : l'aide « Comment jouer » s'écrit en gros (36 au
  lieu de 22) et continue sur plusieurs pages (« Suite → », « ← Retour », 1 / 2) ; la ligne d'aide du bas grossit.
  Partout : les points de l'aide trop longs passent à la ligne (ils débordaient de la fenêtre) ; fenêtre un peu plus
  large (1 500) ; dans le navigateur, le 1er point parle du doigt et du pincement.
- Correction : le badge « Brigade complète » (boulangerie) se donnait au 6e boulanger, alors qu'il y en a 7 depuis
  le pain de mie. Il demande maintenant toute l'équipe (staffFull, comme les badges des autres lieux) ; « Toutes les
  recettes » dit « tous les fours ». Les badges déjà gagnés restent gagnés. Vérifié : la ferme (24 ouvriers) est juste.

## Point d'étape (sa partie, 8 h 20 de jeu)
- 6 lieux (jusqu'à la boulangerie), 70 M gagnés, ≈ 3 000 €/s (4 800 €/s après 10 min de plus). Elle trouve le
  rythme bon jusque-là. Le bot « -humain » est bien plus lent qu'elle (36 €/s à 5 h) : pour l'équilibrage, se fier
  à ses sauvegardes plutôt qu'au bot. À surveiller : la série élevage → boucherie → domaine → pâtisserie (8 à 64 M).

## Langues (français / anglais)
- Demande : choisir la langue à l'ouverture (français par défaut), textes faciles à modifier par des humains pour
  que la communauté ajoute des langues. Elle relit l'anglais. Choix : anglais américain, $ au lieu de €, nombres à
  l'anglaise ($1,234.5), Clairbourg → « ClearTown » (son choix), pain au chocolat → « chocolate croissant ».
- Système (package tr) : le français est la clé. langues/en.txt : « texte français = traduction », {trous}
  remplis par le jeu (tr.F), « \= » pour un = dans un texte, # commentaire, ligne absente → français.
  langues/LISEZMOI.txt explique comment ajouter une langue (copier en.txt). Les fichiers sont intégrés au jeu ;
  sous Windows, un dossier « langues » à côté de l'exe est lu en plus (essayer sans compiler).
- say(), textWidth() et wrap() traduisent tout seuls : un texte écrit d'un bloc se traduit sans toucher au code.
  Les phrases faites de morceaux sont réécrites avec tr.F (« {n} client(s) attendent ! »).
- La sauvegarde ne change pas (seul l'affichage est traduit) ; la langue est notée à côté (« langue »).
- Premier lancement : fenêtre « Langue / Language », puis l'aide. Les parties existantes restent en français.
  Bouton « Langue / Language » dans l'aide et sur la carte (écrit dans les deux langues pour qu'on le trouve).
- Page web : textes de chargement en anglais si la partie (ou le navigateur) est en anglais.
- Outil pour traduire : TR_LANGUE=en TR_MANQUANTS=fichier avec -captures (et CAPSAVE) : liste des textes affichés
  sans traduction.
- Étape 1 (menus, aide, carte, boutons, panneaux) faite ; étapes 2 (lieux, produits, machines, badges) et 3
  (messages, commandes, école, mairie, reste) à suivre.
- Retiré : les conseils sur les graines (« Les graines se plantent toutes seules… », « Prends les sachets… »,
  « La colonne … est vide ») ne pouvaient plus s'afficher depuis la suppression des graines ; supprimés du code
  et de en.txt.
- Ménage du label bio (supprimé en v5, converti en points de comptable) : l'ancienne fenêtre « Améliorations de la
  ferme » (BIO, MA FERME), qui ne s'ouvrait plus, est retirée. Badges devenus impossibles, remplacés (son accord) :
  ferme « 100 % bio » → « Bons comptes » (70 points de comptable à la ferme) ; supermarché « Clients fidèles » →
  100 points « Clients fidèles » au supermarché (mêmes identifiants : rien ne change dans la sauvegarde).
- En anglais, Clairbourg s'appelle « ClearTown » (son choix).
- Étape 2 (lieux, produits, machines, améliorations, badges, panneaux) : ≈ 800 lignes de plus dans en.txt.
  Nouveauté du système : une ligne à trous sert aussi de **modèle** (« Étal : {p} = Stand: {p} » traduit
  « Étal : Maïs » en « Stand: Corn », le morceau étant traduit à son tour ; les nombres à la française d'un morceau
  passent à l'anglaise : 1 000 → 1,000, 20 % → 20%). Ainsi les noms composés de la simulation (« Étal : … »,
  « Drone acheté pour l'étal « … » ! ») se traduisent sans changer le code ; les modèles les plus précis
  passent d'abord. Les produits gardent leur nom français dans la sauvegarde (statistiques) : seul l'affichage change.
- Produits qui ne servent plus (pain d'épices, tarte et gâteau aux fruits, sorbet et glace aux fruits, glaces et
  sorbets cerise et fraise, cuisses de canard, sucre roux, sachets de graines) : gardés dans la liste (numéros
  dans les sauvegardes), mais retirés de en.txt (rien à traduire).
- Simplification de en.txt (sa demande : « la ferme », « La ferme », « Ferme » faisaient doublon). Le jeu déduit
  maintenant la majuscule (« Crèmerie » ← « crèmerie = dairy ») et les articles grâce aux lignes « @début la = the »
  (le, la, l', les) en tête de fichier ; une phrase traduite par modèle garde la majuscule de départ. 46 lignes
  retirées. Une ligne complète reste prioritaire (utile pour les langues où l'article dépend du mot).
  Outil : TR_SIMPLIFIER=chemin/en.txt go test ./tr -run Simplifier liste les lignes déductibles (.inutiles).
  Conséquence acceptée : les noms de lieux en anglais passent en minuscules après le 1er mot (« Exotic farm »).
- Retiré : le dessin des caisses de sachets de graines (étiquette « GRATUIT »), qui ne s'affichait plus depuis la
  suppression des graines. « CIEL » est en haut de la marelle de la cour de l'école (« SKY » en anglais).
- Carte : le bouton « Langue / Language » devient de petits boutons ronds à drapeaux (son choix) : bleu-blanc-rouge
  pour le français, drapeau américain pour l'anglais ; la langue choisie est entourée de jaune ; un clic suffit.
  Une langue ajoutée par la communauté a un rond bleu avec son code (ES, DE…). Les drapeaux sont aussi dans la
  fenêtre de choix. L'aide garde son bouton « Langue / Language ».
- Étape 3 (commandes et cadeaux, messages des rayons vides, école, points de la mairie, vestiaire, panneaux
  restants) : ≈ 370 lignes. Les phrases à préposition (« à la crèmerie », « de la crèmerie ») passent par tr.F
  avec deux trous : {alieu}/{delieu} (français, bonne préposition) et {lieu} (« the dairy », sim.theName) que la
  traduction utilise. Le cadeau d'une commande est séparé du message par sim.GiftSep (seconde ligne du toast).
  Les montants des messages de la simulation : sim.moneyText ($ en anglais).
- Garde-fou : un texte déjà traduit n'est jamais retraduit (sinon un modèle court comme « {h} h {m} » abîmait des
  phrases anglaises) ; un modèle marche aussi avec une minuscule au début (« en main : … »).
- README : le jeu existe en français et en anglais ; lien vers langues/LISEZMOI.txt pour traduire.
- Anglais : les clients des commandes ont des noms américains (son idée : « Mr. Smith » plutôt que « Mr. Dupont ») :
  Mrs. Miller, the Johnson family, Grandma Jean, Mr. White…
- École, aide « ? » : tableau des durées de formation (son modèle) : par niveau, de base, avec une étagère, avec
  deux étagères, avec deux étagères et un vidéoprojecteur (×1,5), puis le temps réel du moment (ses étagères
  déjà achetées, ses vidéoprojecteurs — moyenne des classes ouvertes du niveau si toutes n'en ont pas —, ses
  points université « Formation », le cadeau de la cantine s'il dure ; pas les livraisons des surveillants ni
  l'ensemble du diplômé). Il remplace l'ancien
  encadré « Durée d'une formation aujourd'hui ». Durées en m:ss (h:mm:ss au-delà d'une heure).
- Clic sur l'argent (en haut à gauche, dans un lieu ou sur la carte) : page « Gains par lieu » (son modèle). Pour
  chaque lieu acheté sauf l'école : gain par minute, gain estimé en 10 minutes, % des gains totaux ; du lieu qui
  rapporte le plus au moins rentable, puis une ligne Total. Calculé sur les 10 dernières minutes de jeu (moins au
  début d'une séance : rien n'est compté pendant que le jeu est fermé), photo prise à l'ouverture de la page (elle
  ne bouge plus tant qu'elle reste ouverte). Compte l'argent vraiment gagné : ventes, cadeau « ventes ×2 » et
  commandes livrées. (sim : incomeRec garde le lieu et le montant réel ; EarningsByPlace ; sessionStart.)
  Règle (sa demande) : tout lieu qui ne rapporte pas d'argent par définition (école, ferme d'élevage) n'apparaît pas ;
  tout nouveau lieu qui gagne de l'argent doit apparaître (Place.EarnsMoney ; règle notée dans CLAUDE.md).
- Commandes de la cantine de l'école élargies (sa demande) : boulangerie, crèmerie ET glacier. Même calcul qu'avant
  (un produit par personne présente à l'école à l'apparition de la commande, récompense ×3 la valeur, 10 min,
  express en 2 min) ; menus (primaire, collège, lycée, université, adultes = profs + surveillants + secrétaire) :
  boulangerie baguette, brioche, croissant, pain au chocolat, pain blé-maïs ; crèmerie lait (pris dans sa réserve),
  fromage blanc, yaourt de vache, fromage de vache, beurre ; glacier sorbet fraise, sorbet mangue, sorbet ananas,
  glace vanille, glace café. Chacun de ces trois ateliers est une source de commandes à part entière : à chaque
  tirage, moitié particuliers, moitié cantine (si l'école est ouverte) — la boulangerie et le glacier reçoivent
  donc aussi des commandes de particuliers. Le glacier a maintenant sa caisse « Commandes » (zone du joueur), et
  donc les points Logistique et Réclame.

## Le parc d'attractions (13e lieu) — étape 1
- Sa demande (discutée avant de coder) : immense et aéré ; ne consomme rien, ne livre rien, autonome, rapporte de
  l'argent. Parking au sud (10 → 300 places, 1 à 4 visiteurs par voiture) ; caisses : une ouverte au départ (sans
  caissière), 10 au final ; entrée payante, son prix monte avec le nombre d'attractions ouvertes (pas leur taille).
  Attractions : aucune offerte ; chacune a son employé (ou le joueur dans sa cabine) qui fait monter et descendre ;
  une « taille » 1 à 10 (tour plus long, bonheur plus grand, dessin qui grandit) ; wagons ≤ taille (un tous les deux
  niveaux pour les attractions à 4 places ; tour volante : nacelles par deux, 10 paires). Le parc attire 1 à 2
  visiteurs par place à bord selon les étoiles (+ réclame). Jauge de bonheur : baisse en file (6 par minute),
  monte à chaque tour (6 + 3,5 × taille) ; à la sortie de CHAQUE attraction : jauge au plus bas → −réputation,
  jauge haute → +réputation ; un visiteur ne quitte jamais une file, sauf dans une attraction SANS employé
  embauché, à 0 de bonheur (−réputation). Autre attraction seulement si jauge ≥ 75 % (la 1re est obligatoire) ;
  il peut donc toutes les faire. Trottinettes (600 max, par 10) : prises à l'entrée, posées à l'entrée de chaque
  attraction, rendues en sortant ; le joueur, lui, roule toujours en trottinette au parc (2 fois plus vite).
- Attractions : petit train (2 par wagon, 10), train fantôme (2, 10), tour volante (chaises volantes géantes : 1
  par nacelle, par paires, 20), petits bateaux (4, 5), grand huit (4, 5), grand splash (rondins, 4, 5), les pieds
  dans le vide (2 par rangée, 10). Pas de commandes au parc. Points d'école : caisses, « Opérateurs :
  embarquement » (pts_embarq), « Mécaniciens : trottinettes » (pts_trott), panier, clients fidèles, réclame
  (= plus de visiteurs), comptables ; pas d'entraînement (personne ne marche).
- Plan : 9000 de large ; deux rangées de quatre terrains (7 attractions, un terrain libre) de part et d'autre d'un
  grand boulevard ; avenue jusqu'à la place de l'entrée et ses 10 caisses ; route ; parking (3 allées × 2 rangées
  × 50). Code : sim/parc.go (Place.Parc : attractions, caisses, visiteurs ; stepParc), parc_draw.go.
- Étape 1 : tout fonctionne ; le petit train a son vrai dessin (circuit qui s'allonge, étang et pont, colline et
  tunnel, village, montagne et cascade) ; les autres attractions ont un dessin provisoire (étape 2). Étape 3 :
  stands, badges, réglage du prix d'entrée (parcFeeBase, provisoire) pour rapporter ~2 fois la pâtisserie.
- Pour qu'elle essaie : une partie d'essai (sa sauvegarde, tous les lieux jusqu'à la pâtisserie achetés, 2 × 10⁹ €)
  dans un dossier à part avec l'exe (la sauvegarde est rangée à côté de l'exe : sa vraie partie n'est pas touchée).
- Retours d'essai : le parc est sur la carte juste après la pâtisserie (avant les « Bientôt ») ; l'agrandissement du
  parking est dans la zone du joueur (rangée des améliorations) ; les trottinettes se voient mieux : un râtelier
  avec son toit et son panneau « TROTTINETTES » sur la place, à droite des caisses (30 places dessinées, compteur
  libres / total, visible même vide), sa case d'achat juste à côté, des trottinettes plus grandes et colorées
  sous les visiteurs et sous le joueur.
- Retours d'essai (2) : bandeau d'aide du parc pas à pas (parcHint) : caissière de la caisse 1 → petit train → son
  employé → trottinettes → petit train plus grand ; puis : attraction sans employé avec une file, caisse sans
  personne avec une file, parking plein. Case de la caissière remontée (on voit son prix), panneau d'entrée
  remonté au-dessus. Le parking sort de l'herbe : seules les places achetées sont goudronnées ; il grandit allée par
  allée (la plus proche de la route d'abord), du centre vers les côtés, et ses routes d'accès et de sortie
  s'écartent avec lui (ParcAccessX/ParcExitX). Les caisses pas encore achetables ne s'affichent plus.

## Le parc d'attractions — étape 2 : les dessins des attractions (parc_rides.go)
- Chaque attraction grandit avec sa taille (1 à 10) ; tout est dessiné par le code (circuit qui s'allonge et se
  tortille avec la taille, décor de plus en plus riche), pas 70 images :
  - train fantôme : maison hantée qui s'agrandit (tours aux tailles 3, 6, 9), fenêtres qui luisent, tombes,
    citrouilles, arbres morts, fantômes et chauves-souris ; les wagons disparaissent dans la maison ;
  - petits bateaux : rivière dans un jardin (fleurs, saules), ponts (un tous les 3 niveaux), kiosque (4),
    fontaine (5), cygnes ; bateaux blancs à auvent coloré ;
  - tour volante : mât rouge et blanc de plus en plus haut, couronne et nacelles (par paires) ; pendant le tour,
    la couronne monte en haut du mât et les nacelles s'envolent en tournant, puis redescendent ; drapeaux (5+) ;
  - grand huit : rails rouges sur pylônes, montée à chaîne au départ, un looping tous les 3 niveaux ;
  - grand splash : canal en bois sur l'eau, chutes dans les rochers (une de plus tous les 3 niveaux) avec bassin,
    éclaboussures quand un rondin passe la chute ; sapins ;
  - les pieds dans le vide : rails bleu et jaune sur grosses colonnes, vrilles (une tous les 2 niveaux),
    passagers suspendus sous les rails, jambes qui balancent.
- Bandeau d'aide du parc : après les premières étapes, il propose l'achat le moins cher à portée (attraction,
  caisse) ; plus jamais de conseils d'un autre lieu (« remplis son quai… »).
- Outil de capture : CAPAT=x,y (photo centrée sur ce point), CAPN (nombre de photos), CAPDT (secondes entre deux).
- Train fantôme redessiné (sa demande) : circuit à lui, en allers-retours (1 + taille/3, arrondis) très différent
  de la boucle du petit train ; il disparaît sous des tunnels sombres (1 + taille/3, courts) ; des squelettes,
  momies, vampires et zombies (2 + taille, 14 au plus) surgissent de leur tombe, sarcophage, cercueil ou tas de terre
  quand un wagon passe près d'eux ; une sorcière touille son chaudron (feu, bulles vertes) près des rails ; plus de
  maison hantée. La partie d'essai a maintenant 10¹³ € pour tout débloquer.

## Nouveau style « nature » pour toute la ville (sa demande, sans copier aucun jeu)
- Elle a montré des images d'un jeu de parc pour l'ambiance (vue de biais, nature, relief), en précisant bien
  qu'elle ne veut rien copier. On reste vu du dessus, en formes tracées par le code, avec une fausse profondeur :
  lumière en haut à gauche, ombres portées vers le bas à droite, côté gauche des formes plus clair.
- decor_draw.go : décor automatique de tous les lieux. Le sol du lieu est dessiné une fois en tout petit
  (une case = 20 unités) ; les cases restées « herbe » (loin des machines, zones, cases d'achat, cour, parking
  du parc…) reçoivent arbres ronds, sapins, buissons (parfois fleuris), rochers, fleurs et touffes, groupés en
  bosquets par un bruit doux. Recalculé quand le lieu change (decorKey : stations construites). Dans le lieu
  lui-même, pas de forêt (il doit rester aéré) : seulement quelques arbres isolés, buissons et fleurs ; les
  bosquets sont autour. Au parc, les bosquets vont aussi entre les attractions.
- L'herbe a de grandes taches plus claires ou plus foncées ; dalles en relief (slab : cour du joueur, bâtiments des
  ateliers, du supermarché, de l'école) ; ombre sous chaque machine ou bâtiment (stationShadow) ; building() a un
  toit à deux pans (clair / ombre) et une ombre portée ; route avec bordures et joints de trottoir.
- Carte de la ville : arbres et sapins autour des tuiles (mapTrees), ombre sous les tuiles, berges de sable.
- Le parc (parc_style.go) : boulevard et avenue en sable aux bords bosselés, bouts d'allée devant les entrées et
  sorties, haies autour des attractions (ouvertes côté file et sortie), lampadaires, bancs, poubelles et massifs de
  fleurs le long des allées, grande porte d'entrée (deux tours, toits pointus, drapeaux qui flottent, arche et
  guirlande qui clignote). Grand huit en hauteur : ombre au sol, gros piliers orange, rails bleus, loopings sur
  pieds ; « pieds dans le vide » : ombre au sol, colonnes violettes.
- Outil de capture : CAPMAP=1 photographie aussi la carte de la ville.

## Le parc d'attractions — étape 3 : stands, badges, prix d'entrée
- sim/parc_stands.go : 8 stands au bord du boulevard, chacun devant une attraction (il apparaît quand elle est
  ouverte) : ballons (petit train), marchand de glaces (train fantôme), pop-corn (tour volante), barbe à papa
  (petits bateaux), photo souvenir (sortie du grand huit), food truck (grand splash), pêche aux canards et
  boutique de souvenirs (pieds dans le vide). 40 k€ à 12 M€. Personne ne les tient, rien n'est livré (« c'est
  magique ») : un visiteur qui passe devant (une fois par stand), de bonne humeur (55 % ou plus), achète une fois
  sur deux (part du prix d'entrée de base : 6 à 20 %), gagne un peu de bonheur et garde son achat à la main
  25 s (ballon au-dessus de la tête, glace, pop-corn…). Chaque stand est surmonté en géant de ce qu'il vend.
- Points d'école « Panier moyen » au parc : « Stands », les visiteurs y dépensent plus (+1 % par point).
- Badges : placeBadges (Ticket d'entrée, Tout le parc, Équipe au complet — toutes les caissières et tous les
  employés —, Premier client, Bonne adresse, Parc étoilé) + Grand frisson (ouvrir le grand huit), Barbe à papa
  et pop-corn (1 000 ventes aux stands, sauvegardées dans PlaceSave.Stands), Toujours plus grand (une attraction
  à la taille 10). Section « Le parc d'attractions » dans la page des badges.
- Prix d'entrée : parcFeeBase = 3 000 (au lieu de 2 000 provisoire). Mesure : pâtisserie tout acheté, ingrédients
  illimités ≈ 72 k€/min ; parc tout acheté, ≈ 95 k€/min à 2 000 → ≈ 140 k€/min à 3 000 (deux fois la pâtisserie).

## Le parc : retours d'essai (3)
- Au parc aussi, le joueur près d'une caissière embauchée l'aide : la caisse va deux fois plus vite
  (ParcPlayerHelps, « Tu l'aides : ça va plus vite ! ») — comme dans les autres lieux (PlayerHelps).
- Parc agrandi (visiteurs à taille réelle dans les attractions) : terrains de 3 000 × ~1 550 au lieu de
  1 900 × ~900 (ParcW 13 800, ParcTop −2 950, boulevard à −900, avenue à 6 900), stands repositionnés.
  Rien de tout ça n'est dans la sauvegarde : les parties existantes se chargent telles quelles.
- Petits bateaux et grand splash : chaque bateau (rondin) est autonome (sim/parc_boats.go, Ride.Boats) : au quai,
  il se remplit, part dès qu'il est plein (ou après 8 s d'attente avec au moins un passager), 3 s entre deux
  départs ; au retour il débarque et se range derrière le quai.
- Dessins refaits à la taille des visiteurs (parc_rides.go) : wagons, bateaux, rondins, voitures et sièges avec
  leurs passagers assis (seated : buste, tête, cheveux, couleurs du visiteur).
  - Train fantôme : nouveau circuit en serpentin + retour par le fond, voies bien écartées, virages larges ;
    monstres, citrouilles et arbres toujours à l'écart des rails (trackDist) ; la sorcière est à l'endroit le plus
    loin des rails et aucun monstre ne se dresse devant elle.
  - Tour volante : sièges à dossier pendus à deux chaînes (sur les côtés), barre de sécurité, jambes qui pendent.
  - Petit train : plus de « triangles » (le village était fait de maisons minuscules) : de vraies maisons autour de
    l'étang ; montagne à facettes (trois sommets, faces éclairées et à l'ombre, neige, rochers, cascade et bassin) ;
    plus d'arbres dans l'étang ni sur les maisons.
  - Grand huit : circuit en relief (coasterPath : montée à chaîne, descentes et bosses, piliers de hauteur
    variable, ombre au sol décalée selon la hauteur) ; les loopings font partie du circuit et le train les
    emprunte ; vitesse selon la hauteur (lent en montée, très rapide en bas) ; deux tours de circuit par tour ;
    passagers bras levés.
  - Pieds dans le vide : rails plus hauts, sièges suspendus et jambes dans le vide à taille réelle, un tour et demi.
- Mesure (tout au max, avec les stands) : environ 120 000 €/min en moyenne (par vagues) : parcFeeBase reste 3 000.
- Partie d'essai : parking, trottinettes, caisses et attractions au max ; 10¹³ € pour acheter les stands.

## Retours sur les autres lieux (domaine, ferme, aide)
- Domaine : les camions de la route verticale sont dessinés vus du dessus (drawTruckTop), cabine vers le nord
  (ils montent, voie de droite), et d'où ils viennent est écrit sur le toit ; les camions garés aux quais aussi.
- Les foudres (presses à vin blanc et rouge) sont debout : grand tonneau, douelles, cercles de fer, étiquette.
- Le jus de pomme est une bouteille en verre jaune orangé (le jus de raisin reste une brique).
- Palette de blé du domaine : rien d'écrit tant qu'on ne peut pas l'acheter (Secret).
- Drone d'un étal qui n'a encore nulle part où livrer (DroneLock) : il dit où ouvrir la suite : la palette d'un lieu
  (« Achète sa palette | au domaine » pour le silo à blé), sinon le rayon du supermarché, et rien s'il n'y a ni l'un
  ni l'autre (avant : toujours « Ouvre son rayon au supermarché », faux pour le blé du silo).
- Le « ? » d'un lieu (bouton, touches « , ? », H, F1) explique ce lieu (placeDesc, les mêmes textes qu'à l'achat ;
  un texte pour la ferme ; l'école garde son aide). « Comment jouer » est le « ? » de la carte de la ville (nouveau
  bouton « ? » à côté des drapeaux). Capture : CAPHELP=1.
- Parc : le food truck (×1,7) et la boutique de souvenirs (×1,8) sont agrandis, à l'échelle du parc agrandi (un peu
  plus bas sur le boulevard) ; au parc, on peut reculer le zoom jusqu'à 0,2 (0,6 ailleurs, ramené à 0,6 en sortant).
- Petits bateaux (ses retours) : plus de ponts (ils ne passaient pas par-dessus l'eau) ; rivière en grande boucle
  aux courbes douces (boatTrack : deux ou trois larges méandres) ; un vrai quai en bois sur la berge, côté cabine ;
  décor qui grandit avec la taille : parterres de fleurs (2 + taille), statues (1 + taille/2 : personnage ou vase),
  fontaines (taille/3), loin de la rivière et du kiosque.
- Petits bateaux (ses retours) : la rivière passe sous le boulevard (deux ponts de bois, le boulevard les traverse),
  monte dans le terrain d'en face (rangée du haut, à droite : il devient un jardin quand l'attraction est achetée) et
  redescend ; le méandre grandit avec la taille (boatGeom). Barbe à papa et boutique de souvenirs décalées à gauche.
  Haies et mobilier s'écartent là où passe la rivière ; le décor (statues, parterres, fontaines) va des deux côtés.
- Parking et trottinettes à la mesure des visiteurs : tout au max, ~283 visiteurs à la fois, ~130 places de parking
  prises, ~280 trottinettes. Parking 200 places au plus (deux allées au lieu de trois ; ParcH réduit), trottinettes
  400 au plus (de la marge pour les points « Réclame »). Une sauvegarde au-delà est bornée au chargement.
- Petits bateaux : le boulevard s'arrête avant la rivière (ParcBoulEnd) : au-delà, le terrain d'en face, l'entre-deux
  et le terrain des bateaux ne font qu'un, entouré d'une haie (plus de ponts) ; la sortie est près de l'entrée.
  Les bateaux ne sautent plus quand ils se vident : chacun garde sa couleur (Col) et glisse vers sa place dans la
  file (Back, EndBack : son tour se termine au bout de la file qui attend).
- Tour volante : l'angle s'accumule (lente en bas, de plus en plus vite en montant, vitesse maximale en haut) ;
  en haut, chaque chaîne s'allonge et raccourcit à son rythme.
- Grand splash : les rondins vont très vite dans les descentes (le temps du tour est réparti selon une vitesse
  qui monte dans la chute puis retombe) ; au pied d'une chute, deux grandes gerbes d'eau jaillissent à gauche et
  à droite du canal (plus de cercles sur les passagers).
- Partie d'essai : tout le parc débloqué (stands compris), 10¹³ €.
- Fontaines (fountains_draw.go, d'après une image qu'elle a montrée, redessinées vues du dessus) : sept modèles :
  à étages, à la boule, grande à colonnes, bassin carré à jets, bassin octogonal, jets qui sortent des dalles, mur
  d'eau. Petits bateaux : 1 + taille/2 fontaines, chacune d'un modèle différent (à la place des petites). Ailleurs
  dans la ville : le décor automatique en pose de temps en temps (jusqu'à 3 par lieu, très espacées, là où il y a
  beaucoup de place ; rien d'autre autour).

## Essai : vue isométrique du parc (version à part)
- Elle a demandé si tout le jeu pourrait être en 2D isométrique ; on fait d'abord un essai sur le parc, dans une
  version à part. Le vrai jeu n'est pas touché : l'essai ne s'active qu'avec un exe construit avec
  -ldflags "-X main.isoTrial=parc" (isoTrial vide sinon).
- Comment : la simulation ne change pas. Le dessin projette le sol (view.iso, view.P : rotation de 45°, hauteur
  divisée par 2 ; rect, roundRect, ellipse, cercle, ligne, polygone, texte) ; ce qui est debout (personnages,
  arbres, rochers, bâtiments, stands, lampadaires, porte, monstres, sorcière, statues, fontaines, montagne, tour
  volante, cabine de la loco…) est dessiné droit, posé sur son pied projeté (upright) ; ce qui est en hauteur
  (rails du grand huit et des pieds dans le vide, piliers, gerbes d'eau) passe par lift(sol, hauteur). Les
  objets sont triés par x + y (drawable.x). Flèches et souris tournées pour suivre le losange ; caméra non bornée.

## Hélicoptère et sons
- Téléporteurs de la zone du joueur : le parc manquait (busOrder) ; le lieu où l'on est garde sa case, grisée,
  « Tu es ici » (avant, elle disparaissait : on croyait qu'il manquait la pâtisserie quand on y était).
- Sons (« insupportable » avec beaucoup d'ouvriers rapides) : chaque son a son volume (sfxVol) et un écart minimal
  entre deux fois le même (sfxGap). Les petits sons courts (récolte, dépôt, pièces, caisse, client fâché) sont très
  doux et s'atténuent encore quand ils s'enchaînent (jusqu'à 4 fois). Le téléphone (commande) reste au maximum,
  et un peu plus fort qu'avant.
- À faire plus tard (sa demande) : réfléchir à une musique.
- Verdict : elle n'aime pas le parc entier en isométrique (l'essai reste dans le code, inactif). En revanche, un
  mélange : la vue reste de dessus, et certaines attractions deviennent une petite maquette vue de biais
  (isoLocal : la projection isométrique autour du centre de l'attraction). Le grand huit d'abord : hauteurs,
  piliers et loopings bien visibles ; ses wagons sont en volume (vehicle3D : une boîte, côtés ombrés, dessus,
  intérieur), les passagers assis dedans.
- Grand huit plus grand (ses retours) : le circuit, dessiné « de dessus », est replacé pour que la maquette vue de
  biais remplisse tout le terrain (isoMapPts) ; rails, piliers, loopings et wagons plus épais.
- Même maquette vue de biais pour les pieds dans le vide (rails à 200 de haut) et le grand splash (rochers debout
  aux chutes, rondins en volume) ; arbres et sapins autour restent vus de dessus.
- En volume (vehicle3D) : wagons et locomotive du petit train, wagons du train fantôme, bateaux des petits bateaux
  (coque, proue, auvent) ; les fontaines ont une margelle épaisse.
- Grand splash (ses retours) : le canal a un relief : avant chaque chute, il monte lentement sur des tréteaux
  de bois (ombre au sol), puis plonge de plus en plus raide jusqu'au bassin ; les rondins suivent cette hauteur,
  lents dans la montée (×0,45), très rapides dans la chute, puis les gerbes d'eau au pied.
- Grand splash : canal en boucle presque ronde une fois vue de biais (splashTrack : plus de virages serrés) ; le
  rondin suit la pente et la courbe du canal (direction prise entre un peu devant et un peu derrière lui), plus
  court, pour ne plus déborder du canal.
- Bateaux et rondins : au départ, le suivant n'avance vers le quai qu'à mesure que celui qui part s'éloigne
  (target = rang + max(0, 1 − gapT/2,5)) : ils ne se rentrent plus dedans.
- Bateaux et rondins : ceux qui attendent ne reculent plus jamais (la limite « à mesure que le bateau parti
  s'éloigne » ne fait que retenir ; avant, elle les renvoyait d'une place en arrière à chaque départ).
- Points de l'école : la molette fait de nouveau défiler la liste des lieux. Les crans de molette sont lus dans
  Update (g.wheelAcc) et utilisés une seule fois au dessin ; toute la colonne des lieux réagit ; tourner la
  molette rend la main à la souris (la « main » du clavier gardait sa position et le survol ratait la liste).

## Téléphone et tablette : jouer en plein écran
- Une testeuse sur iPhone se plaignait de la barre de recherche de Safari au-dessus du jeu : une page web ne peut
  pas la cacher ; la solution est d'ajouter le jeu à l'écran d'accueil (il s'ouvre alors en plein écran).
- web/index.html : sur téléphone ou tablette, jeu ouvert dans le navigateur (pas depuis l'écran d'accueil), un
  conseil s'affiche une fois (Safari : Partager → Sur l'écran d'accueil ; Android : menu ⋮ → Ajouter à l'écran
  d'accueil), avec l'avertissement que la partie de l'icône est à part. Bouton « Jouer ici quand même ».
- Le « ? » de la carte (Comment jouer) a alors un bouton « Plein écran » qui rouvre ce conseil (screenTipUseful,
  showScreenTip : save_web.go ; rien hors du navigateur, ni sur ordinateur, ni depuis l'écran d'accueil).

## Sons, touche $, pages « ? » des lieux
- Trois boutons de son (en jeu et sur la carte) : couper les petits sons (pièces, ramassage, dépôt, caisse, client
  fâché, graines), couper la sonnerie du téléphone des commandes, couper la musique (prévue pour plus tard ; le
  bouton existe déjà). Sauvegardés (sans_petits, sans_tel, sans_musique). La touche M coupe toujours tout.
- Touche $ : la gestion de l'argent (le tableau des gains, comme un clic sur l'argent).
- Pages « ? » des lieux réécrites sur son modèle (place_help.go) : ce que fait le lieu, ce qu'il reçoit et d'où,
  où partent ses produits, ses commandes ; un paragraphe par ligne, le conseil dans un cadre. Les circuits ont été
  vérifiés dans le code (palettes et quais). Seule la ferme a un conseil (le sien) ; les autres conseils, elle les
  écrira. Les textes à l'achat d'un lieu restent les courts (placeDesc).
- Commandes du parc d'attractions (« le parc d'attractions », cadeau « parc ») : 200 maïs à la ferme (pop-corn),
  50 sucres en poudre à la ferme exotique (barbe à papa), 10 glaces de chaque parfum au glacier (le marchand de
  glaces), à livrer dans la case commande de ce lieu ; 10 min. Livrée : gains du parc ×2 (×4 en express) pendant
  5 min (allongé par la réclame du lieu qui livre). Ratée : gains du parc ÷2 pendant 5 min (jamais allongé), à la
  place de la perte d'étoile.
- Commandes de la cantine ratées : l'école forme 2 fois moins vite pendant 5 min, à la place de la perte d'étoile.
- Une pénalité occupe la place du cadeau (Boost « parc_malus » / « ecole_malus ») : jamais deux effets à la fois,
  la commande suivante attend la fin. Bandeau rouge « Pénalité : … ».
- Ses conseils ajoutés (école, supermarché, crèmerie, ferme exotique, boulangerie, glacier, port) ; retirés à sa
  demande : au supermarché « Chaque rayon… » et « Les clients viennent… », à la ferme exotique « Elle ne reçoit
  rien… » et « Chaque espace a ses ouvriers », au port « Il ne reçoit rien ». La page de l'école a son conseil
  sous le tableau des formations. Les lieux que le parc fait commander le disent.
- En haut à droite, les boutons sont resserrés (trois boutons du son plus étroits, « Ville » et « Badges » moins
  larges ; le texte se réduit tout seul pour tenir) : ils prennent 790 de large au lieu de 930, et l'objectif ne
  passe plus sous « Ville ». S'il n'y a pas la place (écran presque carré, iPad), l'objectif ne s'affiche pas,
  comme avant. Outil de capture : CAPWIN=1200x900 (taille de la fenêtre).

## Reprendre des produits dans les étals pour une commande
- Sa demande : à haut niveau, il était pénible de se battre contre les ouvriers pour avoir les produits d'une
  commande. Le joueur arrêté sur une petite case sous un étal, à côté de la place du client (PickZone), y reprend
  le produit de l'étal, mais seulement ce que la commande en cours dans ce lieu demande encore (en comptant ce qu'il
  porte) ; sans commande, rien. La case « PRENDRE » ne s'affiche que dans ce cas et si l'étal n'est pas vide (vide :
  il faut aller chercher au-dessus, comme avant : « il faut que le joueur galère un peu »). Supermarché, école et
  ferme d'élevage n'ont pas de commandes. Les cases ont été vérifiées : elles ne tombent sur aucun bâtiment, zone,
  case d'achat ou place de client.

## Rentabilité (points d'école) : nouvelle règle
- Problème : RentSave = n/(n+100) plafonné à 75 % (atteint vers 300 points) : au-delà, les points ne servaient à
  rien, sans que le jeu le dise.
- Sa règle : 5 points = 1 %, 90 % au plus, à 450 points (RentMax) ; un seul tirage par fabrication : réussi, la
  machine (ou l'animal) ne consomme aucun ingrédient. Elle accepte que les petites quantités soient moins fortes
  qu'avant (100 points : 20 % au lieu de 50 %) : le jeu est en test.
- Page des points : « {p} % gratuites », la règle écrite sous la case (5 points = 1 %…), les boutons +1 et +10
  ne dépassent jamais 450, et la case devient grise avec « MAX » quand le maximum est atteint. SpendPoints borne
  aussi. Une sauvegarde au-delà de 450 rend le surplus aux points ouvrier au chargement.
- Outil de capture : CAPPOINTS=1 (la page des points de chaque lieu).

## École : les tables de primaire restaient vides
- Sa remarque : formation du primaire en 2 min 38, mais les élèves arrivent trop lentement : la moitié des tables
  vides. Mesuré sur une partie (36 tables, 2 min 38) : 22,6 élèves assis en moyenne, 11 tables sans élève. Causes :
  pas plus de 6 élèves en chemin ou dans la file (ils viennent du bout de la rue), une arrivée toutes les 2 à 4 s,
  la secrétaire met 2,5 s par inscription, et les classes finissent souvent ensemble (beaucoup de places d'un coup).
- Maintenant : autant d'élèves en chemin que de places libres (+3, 16 au plus), une arrivée toutes les 0,4 à 0,8 s
  tant qu'il y a des places, ils marchent plus vite (260 vers l'accueil, 320 vers leur table), la secrétaire inscrit
  en 0,8 s (avant 2,5 s ; avec elle, le joueur n'est plus plus lent qu'elle). Même partie : 29,2 assis sur 36.
  Le reste : les élèves qui marchent vers leur table (la place est déjà à eux).

## Quitter le jeu, ne plus perdre sa partie (retour d'un joueur sur PC)
- Un joueur n'a pas trouvé comment quitter (plein écran, bouton « Quitter » seulement sur la carte), a fermé le jeu
  « sauvagement » et a perdu sa partie. Le jeu sauvegardait déjà toutes les 20 s et à la fermeture de la fenêtre :
  la cause probable est un lancement depuis le zip (dossier temporaire effacé par Windows).
- Échap (aucune fenêtre ouverte) : « Quitter le jeu ? » (Quitter / Continuer) ; une porte rouge en haut à droite,
  en jeu (pas dans le navigateur). Aide et README : « Échap : quitter ».
- Lancé depuis un dossier temporaire (runFromTemp : %TEMP%, \Temp\, .zip dans le chemin ; Windows seulement) :
  la sauvegarde va dans AppData (elle reste) et une fenêtre explique d'extraire le zip.
- Copie de secours : à chaque sauvegarde, l'ancienne devient ToutUneVille_sauvegarde_secours.json (navigateur :
  clé « …_secours »). Une sauvegarde illisible n'est jamais écrasée : elle est renommée « …_abimee_date.json » et la
  partie reprend depuis la copie de secours (message).
- Outil de capture : CAPQUIT=1.

## Mode fenêtre, maniabilité à grande vitesse
- PC : bouton « Fenêtre » / « Plein écran » sur la carte de la ville (comme F11) ; le choix est gardé dans la
  sauvegarde (« fenetre ») et repris au lancement. La phrase d'aide de la carte est remontée au-dessus des boutons.
- Le joueur démarre doucement puis prend toute sa vitesse (25 % → 100 % en 0,45 s) : une petite pression sur une
  flèche ne fait qu'un petit pas, on peut se placer précisément même avec de gros bonus de vitesse.

## Ferme exotique : un pays chaud, des bateaux sur la rivière
- Demande : qu'on se croie dans un pays chaud et que les marchandises partent par bateau sur la rivière du nord
  (pour faire sentir que l'endroit est loin), les points « camion » devenant « bateau ».
- Les 4 quais (`riverDock`, sim/farm.go) sont au bord de la rivière, au nord, à droite des colonnes de fruits.
  Un cargo vert « EXOTIQUE » attend au ponton, part vers la droite au départ ; le suivant arrive par la gauche.
- Les quais étant loin des étals, les drones de l'exotique volent 4× plus vite : les livraisons ne ralentissent pas.
- Points d'école : mêmes clés (pts_cam_vit, pts_cam_cap), mêmes effets, noms « Bateaux : départs / charge ».
- Décor : palmiers, bananiers et hibiscus remplacent arbres, sapins et buissons ; perroquets en vol, singes aux
  lianes, flamants roses au bord de l'eau (loin des quais), toucan près de la cascade.

## Commandes : « Réussite » et « Échec »
- Le cadre des commandes de la cantine (et du parc) affichait « Perte : 1 ★ », alors qu'une commande ratée y coûte
  « l'école forme 2 fois moins vite » (ou « gains du parc ÷2 ») pendant 5 min, jamais une étoile.
- Désormais : « Réussite : … » (le cadeau ou l'argent) et « Échec : … » ; pour la cantine et le parc, une ligne
  rouge dit la vraie pénalité (Order.FailText, sim/gifts.go) ; ailleurs, « Échec : 1 ★ ».

## Début de partie : bienvenue et tutoriel
- Première partie (et après « Recommencer à zéro ») : choix de la langue, puis la carte de la ville avec la fenêtre
  « Bienvenue à Toute une Ville… » : « Jouer » (ou X) ou « Tutoriel ». Elle remplace la page d'aide du premier lancement.
- Le tutoriel (tuto.go) : 17 étapes (carte → maïs, étal, client, pousse, récolte, client → école, élève → mairie
  (« maison »), page des points ouverte sur la ferme, veilleur entouré → retour à la ferme → vestiaire → bravo).
  Chaque étape se valide toute seule dès qu'elle est faite, même en avance ; une flèche montre où aller (et
  l'hélicoptère quand on n'est pas au bon lieu) ; les conseils habituels se taisent. Sur la carte, au début, seule la
  ferme se clique (clic, main ou touche 1). Encadré en bas, ou dans la barre de titre quand une page est ouverte.
  « Passer le tutoriel » l'arrête ; « Revoir le tutoriel » (aide de la carte) le relance sans rien effacer.
- L'étape est gardée dans la sauvegarde (`tuto`, absent = 0 : les parties en cours ne le voient pas).
- Captures : `CAPTUTO=1 CAPSAVE=/inexistant` photographie les écrans du tutoriel.
- Décidé : un dossier sans sauvegarde reprend celle d'AppData s'il y en a une (le joueur qui a lancé le jeu depuis le
  zip puis l'a extrait retrouve sa partie) ; la bienvenue n'apparaît donc que sans aucune sauvegarde, ou après une remise à zéro.

## Lenteur sur téléphone (retour d'une testeuse Android, navigateur)
- Constat : sur un téléphone, à la ferme du début, tout avançait au ralenti. Deux causes :
  1. l'anticrénelage dessinait une image 2 fois plus grande que l'écran (≈ 4800 × 2160 points sur un téléphone) ;
  2. chaque Update avançait le jeu de 1/60 s : à 10 images par seconde, le jeu tournait 6 fois trop lentement.
- Navigateur avec un écran très fin (devicePixelRatio ≥ 1,75 : téléphones, tablettes, iPad) : plus de
  sur-échantillonnage (k = 1), quatre fois moins de points à dessiner, sans différence visible.
- Le temps du jeu suit l'horloge (main.go, Update) : quand l'appareil prend du retard, plusieurs pas de 1/60 s d'un
  coup (10 au plus ; une longue pause n'est pas rattrapée, l'arrondi évite les saccades sur PC).
- Mesure (Chromium logiciel, téléphone simulé, ferme) : images/s ×2 ; un compte à rebours avançait de 1 s pendant
  20 s réelles, il avance maintenant presque au rythme de l'horloge.

## Ferme exotique : citronnier et oranger
- Deux colonnes d'arbres de plus après le manguier (Citron 64 €, Orange 70 € ; produits ajoutés à la fin de la liste :
  sauvegardes intactes). Achats : citronnier 34 000, oranger 36 000 (avant les caféiers).
- Les autres espaces (sucre, cacao, café, riz, épices), les quais du bateau et le chemin entre fruits et sucre sont
  décalés de 340 vers la droite (largeur 5 800 → 6 140). Le portail reste au même endroit.
- Ouvriers des fruits : 6 (un par arbre), les deux derniers à 100 000 et 150 000.
- Supermarché : le rayon des fruits prend citrons et oranges (5 colonnes au lieu de 4 : légumes et produits de la
  ferme décalés vers la droite) ; l'épicerie exotique ne reprend pas les fruits (ExoticSold[len(ExoFruits):]).
- À venir : citrons et oranges serviront dans d'autres lieux (à décider avec elle).

## Pressoirs exotiques, supermarché plus court, abattoirs à part
- Ferme exotique : « Pressoir à citrons » (limonade, 110 €) et « Pressoir à oranges » (jus d'orange, 120 €) sous le
  manguier et les agrumes, achetés après l'oranger (37 000 et 40 000) ; leurs étals à droite des fruits. La case
  « Ouvrier Fruits » passe sous les trois premiers arbres (dans l'herbe, hors des chemins). Espace des fruits : 8 ouvriers
  (6 arbres + 2 pressoirs). Les autres espaces sont encore décalés de 400 (largeur 6 540).
- Supermarché : « Boissons » reçoit limonade et jus d'orange (le rayon s'ouvre aussi avec un pressoir exotique, avant
  le domaine) ; « Épicerie » (ex-« Épicerie exotique ») : sucre, chocolat, café, riz, épices + noisettes et noix ;
  « Fruits » : + olives après le raisin. Noisettes, noix et olives viendront d'un futur lieu (« Bientôt : un nouveau lieu »).
- Supermarché : les 12 caisses sont serrées près de l'entrée (380 d'écart, un peu plus haut : 1330) ; chaque file
  serpente sur trois rangées sous sa caisse (QueueLane). Les espaces plus loin que les caisses ont 4 rangées de rayons
  au lieu de 3 : magasin plus court d'environ 1 300.
- Ferme d'élevage : chaque abattoir s'achète à part, après le bâtiment de ses animaux (poulets 4 000, canards 10 000,
  bœufs 25 000, veaux 30 000, moutons 35 000, agneaux 40 000, porcs 50 000) ; son frigo vient avec lui. Les abattoirs
  ont leur case « Stock + ». L'abattoir des canards est sous la mare ; bovins, ovins et porcs sont décalés (largeur 3 850).
  La boucherie attend l'abattoir correspondant (et non plus les animaux).
- Anciennes parties (migrateAbattoirs, marque `elevage.abattoirs_a_part`) : un abattoir dont les animaux étaient achetés
  reste acheté. Sa partie : ferme d'élevage remise à zéro à sa demande (toujours achetée).
- Retouche : « Boissons » vient juste après l'épicerie, limonade et jus d'orange en tête du rayon. Les magasiniers
  gardent le prix de leur ancienne place (SuperZone.rank ; les espaces suivants reprennent leur ancien rang).

## La crêperie (12e lieu, après le domaine) : le premier restaurant
- Carte : entre le domaine et la pâtisserie (les prix de la pâtisserie et du parc doublent pour ce qui n'est pas encore
  acheté : courbe des prix). Pas de réputation (ni étoiles sur la carte ni dans l'en-tête) ; elle a ses badges.
- Bâtiment (sim/creperie.go, creperie_draw.go) : en haut la cuisine (route des livraisons au-dessus, réserve de 18
  palettes, 9 postes), le comptoir dans le mur, en bas la salle ; la terrasse dehors, à droite. Murs = stations « mur_ » ;
  portes : cuisine ↔ salle (à gauche), salle ↔ zone du joueur, entrée des clients (en bas), terrasse (à droite).
- Cuisine (un atelier, newWorkshop) : « Crêpes nature » (lait, œufs, beurre) tourne sans arrêt (pile 12, « Stock + ») ;
  les 8 crêpes garnies (chef compris dans l'achat, dans l'ordre : sucre, saucisse-œufs, pomme-cannelle, thon-poireaux,
  banane-chocolat, steak haché-brebis, poire-glace vanille, canard flambé au whisky) ne se font que sur commande
  (crepDemand) et le chef attend qu'un commis emporte son plat (pile 1). Une crêpe nature ne va à un poste que pour un
  plat commandé ; un commis ne dépose qu'au poste où il va (sinon il vidait sa crêpe au premier poste traversé).
  Ce qu'une table attend passe avant les réserves (×6 dans pickJob).
- Salle : 6 tables de 2, puis 6 de 4, puis la terrasse (120 000) et ses 4 + 4 tables ; chaque table s'achète, dans
  l'ordre. Voitures de 2 (puis 2 ou 4 selon les tables), parking 5 places (+5, jusqu'à tables + 5). Autant de tables
  de clients que de tables (plus avec la réclame). Menu choisi avant d'entrer : une salée et une sucrée chacun (le plat
  préféré, sinon un autre et −15 % de bonheur), cidre (1 bouteille par 2). Sans table : file sur le trottoir (90 s).
  Serveurs (autant que de tables) : servir ce qui est prêt, sinon prendre une commande (6 s, tablette), sinon nettoyer
  (5 s). Le cidre : frigo de la salle, rempli par le camion du domaine. Pas de caisse : la table paie ce qu'elle a reçu
  en partant (le cidre 5 fois son prix du domaine) ; crêpes garnies 5 000 à 13 000 € ; pourboire = 1 % (+1 % tous les 5 points « pts_pourboire », étape 3), avec une chance égale au bonheur ;
  il reste sur la table (sauvegardé) et seul le joueur le ramasse. Le joueur peut tout faire en salle.
- Quais « → crêperie » : ferme (sous les fleurs), crèmerie (crèmerie élargie à 4 000), exotique (bateau), glacier,
  port, boucherie, domaine (il existait déjà).
- Étape 3 :
  - Points d'école propres (crepPointKinds) : primaire — commis (vitesse, mains, charge), serveurs (tablette,
    nettoyage), chef des crêpes nature, chefs des salées, chefs des sucrées (vitesse +3 %, rentabilité à part :
    pts_chef_nat/sal/suc_vit et _rent) ; collège — réclame (tables de clients à la fois), clients fidèles ; lycée —
    pourboires (pts_pourboire : +1 % tous les 5 points, sans maximum), comptables, logistique. Les serveurs ne
    profitent pas des points des commis (vitesse 230, plateau de 4).
  - Commandes : seulement des crêpes nature, livrées à la caisse des commandes (dans la zone du joueur, comme partout). La cantine :
    une par élève du primaire, deux pour tous les autres (adultes compris). Le parc : 100 crêpes nature.
  - Au parc, la « Pêche aux canards » devient le « Stand de crêpes » (même identifiant « canards » : sauvegardes).
  - Icônes : la crêpe garnie est un quart de disque (pliée en quatre) : en triangle, elle ressemblait à « ⚠ ».

## Boucherie : plus de préparation des poulets, des pilons, vitrines dans l'ordre
- La « Préparation des poulets » et le poulet cru entier disparaissent (boucherie et supermarché) ; la rôtisserie prend
  directement le poulet abattu et devient la machine offerte. « Pilons de poulet » (80 €) après les cuisses (25 000).
- Les vitrines de chaque espace sont rangées dans l'ordre d'achat de ses machines.
- Icônes : le poulet et le canard abattus sont plumés, roses, avec leur tête (poulet : bec pointu, crête et barbillon
  rouges ; canard : bec rond et plat, pas de crête) ; les pilons, crus, au bout de leur os.

## Boucherie : des commandes de particuliers
- Comme à la pâtisserie : des habitants commandent 2 ou 3 produits des vitrines ouvertes (shopOrder), avec leurs
  cadeaux ; la caisse des commandes est dans la zone du joueur. La boucherie gagne donc les points « Réclame :
  cadeaux » (collège) et « Logistique » (lycée).

## Ferme d'élevage : sans réputation, un conseil
- Plus d'étoiles à la ferme d'élevage (ni dans l'en-tête ni sur la carte) : elle n'a pas de clients (Place.NoRep,
  comme la crêperie).
- Son aide : « Chaque espace a ses éleveurs » retiré ; son conseil (écrit par elle) : améliorer les drones et les
  camions pour que les livraisons à la boucherie soient régulières.

## Boucherie : vitrines de volaille écartées, nouveau steak
- Les 6 vitrines de la volaille s'étalent sur tout son espace (de 440 à 2 300), au lieu d'être serrées à gauche.
- Le steak (d'après son image) : une côte de bœuf vue de dessus, bord cuit brun, gras crème, viande rouge orangé,
  l'os en T et la moelle ; bords arrondis (coins coupés trois fois).
- Le quai du supermarché de la boucherie est au milieu de la boutique (W/2) : les drones des vitrines y vont de partout
  sans traverser tout le lieu. Celui de la crêperie reste à droite.
- Carcasses de bœuf et de veau (d'après son image) : une demi-carcasse pendue par la patte arrière à son crochet,
  bords plus foncés, intérieur plus clair, traînées de gras blanc et marbrures ; le veau plus clair que le bœuf.
- D'après ses images : la cuisse de poulet (haut de cuisse en biais, pilon fin et son petit bout, peau dorée et
  grains d'épices), le steak haché (palet rose épais, sillons de viande hachée en biais), le rôti de bœuf (boudin rouge
  sombre ficelé, en travers et en long, nœuds en haut).
- Carcasses de mouton et d'agneau au style du bœuf (mouton plus petit, plus sombre et plus gras ; agneau petit et
  rosé) ; le porc d'après son image (pendu par les pattes arrière à une barre, ouvert au milieu : échine et côtes).
- Poulet rôti d'après son image : couché sur le flanc, cerné de brun, aile repliée, deux cuisses aux os blancs.
- Côtes d'agneau d'après son image : médaillon rose épais, noix de viande rouge veinée de gras, manche jusqu'à l'os.
- Gigot de mouton d'après son image : gigot rôti orangé coupé à gauche (tranche rouge, bord rose, os rond), manche et
  os à droite, une tranche posée devant.
- Saucisse d'après son image : une saucisse rouge courbée, nouée aux deux bouts, bord sombre, entailles et reflet.
- Jambon d'après son image : deux tranches roses en haricot, l'une sur l'autre, couenne rouge foncé, liseré clair.
- Boulangerie aérée : vitrines écartées (280 au lieu de 190 ; champ shelfStep des ateliers, les autres inchangés).
- Ferme d'élevage : les prés des bovins et des ovins remplissent leur espace (630 de large, case « Stock + » au bout) ;
  l'espace des porcs a la même taille que les autres (lieu élargi à 4150, compost déplacé), grande porcherie avec
  truies, porcelets et cochons ; la chambre froide et la piste des drones vont jusqu'au bout de l'espace des porcs.
- Ferme d'élevage plus aérée : quatre espaces de même largeur (1090) écartés de 60, bâtiments espacés (allée de
  ~200 entre deux), prés et porcherie de 850 ; une large allée entre animaux et abattoirs (rowB 790), frigos plus bas
  (1185) et centrés sous leur abattoir ; drones juste au-dessus du quai (PadOff 94) ; lieu élargi à 5050.
- Élevage : la sortie des veaux (et des agneaux) est au-dessus de l'abattoir des veaux (des agneaux).
- Élevage : l'abattoir des porcs au milieu de la porcherie, son frigo et son drone avec lui.
- Élevage : les cases de la porcherie (pommes de terre, sortie des cochons) au milieu, au-dessus de l'abattoir.
- Ferme exotique : l'avocatier (7e colonne, après le manguier, avant les agrumes) ; avocats (64) vendus à l'étal et
  au rayon fruits du supermarché. Tout ce qui suit est décalé de 170 vers la droite (lieu à 6710), un 9e ouvrier
  fruits (330 000). Prix relevés derrière lui : citronnier 36 000, oranger 38 000, pressoirs 40 000 et 43 000 ;
  citrons 70, oranges 76, limonade 120, jus d'orange 130. Anciennes parties : ce qui était payé reste payé
  (migrateAvocatier, marque exotique.avocatier).
- Correctif : avec l'avocatier, les rayons citrons, oranges, limonade et jus d'orange (prix suivant ceux de la ferme
  exotique) coûtaient 1 000 à 1 500 de plus : déjà payés, ils semblaient « à 1 000 € ». Payés à l'ancien prix, ils
  restent payés (migrateRayonsAgrumes, marque super.rayons_agrumes).
- Domaine : les jus (raisin, pomme) ne se vendent pas sur place ; leurs réserves sont à côté du quai du supermarché,
  avec leur drone (dalle grise) ; elles et le stockage du raisin ont l'air d'étagères de stockage (montants en métal,
  deux planches, remplissage « n/30 », pas de prix : drawStorageRack pour tout étal NoSale dessiné par drawShelf).
  Le champ de houblon est descendu juste au-dessus du chemin et de la brasserie (DomHopY).
- Pâtisserie : tarte au citron meringuée (œufs, citrons, farine, beurre ; 50 000), entre les éclairs et les
  fraisiers ; un 7e pâtissier ; les citrons arrivent de la ferme exotique.
- Ferme : concombres, 7e colonne de la serre (NSerre ; achat après le figuier, 48 000) ; verger, fleurs, ruches,
  compost et les quais glacier / pâtisserie / crêperie décalés de 150 ; un 8e ouvrier de la serre (150 000) ;
  SerreIDs / VergerIDs remplacent ColumnIDs[:6] / [6:] ; badge « Main verte » : les 7 colonnes.
- Crêperie : les commis remplissent les postes en crêpes nature même sans commande (plus de limite à la demande ;
  ce qu'une table attend reste prioritaire, ×6). Un chef fait un plat à la fois : une seule place en sortie, même avec
  « Stock + » (qui n'agrandit que ses ingrédients) ; il attend qu'un commis emporte son plat.
- Crêperie : le parking grandit avec ses achats (de l'herbe avant) : ParkX suit les places achetées (ParksBought).
- Crêperie : points d'école « Serveurs : vitesse » (+1 % de marche par point, pts_serv_vit).
- Boucherie : le quai de la crêperie juste à droite de celui du supermarché.
- Cidre d'après son image : bouteille bouchée (col vert, liège et muselet), cidre brun, étiquette orange à l'hermine.
- Crêperie : le plat prêt d'un chef (une seule place) se voit en grand dans sa case de sortie.
- Correctif : des ronds sombres apparaissaient sous l'objectif : des messages vides (une commande prise à la
  crêperie envoie un événement sans texte, pour ses étincelles et son son). Un message vide ne s'affiche plus.
- Crêperie ouverte seulement quand on joue (comme l'école) : les clients attablés sont sauvegardés (PlaceSave.Attables :
  table, commande, ce qui reste à servir, jauge…) et reprennent à ton retour, leur voiture garée ; ceux qui ne sont pas
  encore assis repartent. Gain hors ligne nul pour elle : son revenu est retiré du taux sauvegardé (RateOffline).
  « Clients fidèles » y devient « Clients heureux » (pts_bonheur : la jauge de bonheur baisse moins vite, -0,5 % par
  point) ; les points déjà placés passent de l'un à l'autre. Une ligne de plus dans son aide.
- Crêperie : sur les zones de dépôt du comptoir, une seule crêpe, plus grosse.
- Crêperie : le nom de chaque poste en bas de son plan de travail (au-dessus des zones), plus sur la tête du chef.
- Des femmes parmi les gens (clients, employés) : la moitié ; cheveux jusqu'aux épaules et mèches de chaque côté du
  visage, joues roses, lèvres, cils ; deux sur trois en jupe ou en robe (look.woman, look.skirt ; le joueur ne change pas).
- Femmes : les cheveux ne passent plus sous le menton (on aurait dit une barbe) : de face, ils tombent de chaque côté.
- Crêperie : la salade n'est plus un ingrédient des crêpes ; elle a son frigo en salle (à gauche de celui du cidre) et
  chaque client en reçoit une, apportée par les serveurs (×3 son prix de la ferme, CrepSaladMult). Les camions de la
  ferme la livrent au frigo (crepFridge).
- Crêperie : le joueur arrive dans sa zone (plus sur l'embauche des serveurs) ; pourboires visibles à côté de la
  table : trois pièces qui tournent, des étincelles, le montant dessous.
- Parc : comme la crêperie, ouvert seulement quand on joue : les visiteurs entrés sont sauvegardés et reprennent leur
  visite (leur voiture garée) ; rien hors ligne (RateOffline) ; « Clients fidèles » y devient « Visiteurs heureux »
  (pts_bonheur : la jauge baisse moins vite dans les files) ; une ligne de plus dans son aide.
- Ferme : les étals montent jusqu'à 100 produits (22 niveaux de +4 au lieu de 6) ; les 6 premiers niveaux gardent leurs
  prix (200 à 12 873), les suivants ×1,6 (20 600 … 23,8 M pour le dernier).
- Étals : la marchandise s'étale sur toute la largeur de l'étal ; plein, il est rempli d'un bout à l'autre (on montre
  la part occupée : avant, au plus 18 objets dessinés, sur la moitié des grands étals de la ferme).
- Ferme : récolte double dans la serre et le verger (chaque case mûre donne 2 produits ; la cagette des ouvriers en
  tient 16). Mesuré sur sa partie (10 min) : étals des légumes et des fruits à ~29/36 en moyenne (avant ~25 ;
  pommes de terre 28 au lieu de 19) ; les ouvriers étaient le goulot, pas la pousse (agronomes à 516 %).
- Correctif : le prix écrit sous un étal ou une vitrine utilisait les comptables de la ferme dans tous les lieux
  (tarte aux pommes : « 2 923 € » affiché, 1 100 € payés) ; il utilise maintenant ceux du lieu. Les petits marchés de
  la serre et du verger se remplissent aussi entièrement (part occupée).

## L'huilerie (15e lieu, après le parc) — 20 novembre
- Choix de la conceptrice : nom « L'huilerie » ; aucune vente sur place, aucune commande ; six cultures, un espace
  chacune (ses ouvriers : champ + presse = 2 ; arbres : 3 colonnes + presse = 4) ; tournesol, colza, lin en champs
  (graines non vendables) ; oliviers, noisetiers, noyers en trois colonnes d'arbres chacun ; une presse par culture
  (moulin pour les olives). Huiles → supermarché, nouvel espace « Huiles » (après l'Épicerie ; magasiniers au rang 13,
  les espaces suivants gardent leurs prix) ; olives → rayon Fruits, noisettes et noix → Épicerie (rayons déjà prévus) ;
  l'huile d'olive ira à la pizzeria (quai « quai_pizzeria » déjà là, invisible tant que la pizzeria n'existe pas).
- Rien n'est offert ; ordre : tournesol, presse, colza, presse, oliviers, moulin, 2e et 3e colonnes, lin, presse,
  noisetiers…, noyers… (prix de base 5 000 → 170 000, puis ×coefficient de la carte : le lieu coûte 512 M).
- Points d'école : Agronomes « Champs » (tournesol, colza, lin) et Arboriculteurs « Arbres » (pts_arbres : oliviers,
  noisetiers, noyers) à part ; Mécaniciens « Machines » pour toutes les presses ; entraînement, drones, camions.
- Pas d'étoiles (NoRep), pas dans le tableau des gains (sells() faux) ; badges : placeBadges + « Huile vierge »,
  « Plein soleil », « Bosquet » ; aide, achat, anglais, README. Carte : « L'huilerie », puis « Pizzeria » (bientôt).
- Fichiers : sim/huilerie.go (HuilCultures), huilerie_draw.go (sol, plantes, arbres, presses, bouteilles).
- L'huilerie recentrée (elle aime le symétrique, le centré, l'aéré) : espaces de 840 avec une allée de 120 entre eux
  (lieu à 6 260) ; dans chaque espace, la culture, la presse et les réserves sont centrées sur l'axe de l'espace (trois
  colonnes d'arbres symétriques ; deux réserves de part et d'autre de l'axe) ; les quais de part et d'autre du milieu
  du lieu ; le portail dans l'allée entre les deux premiers espaces ; le sol de chaque espace descend sous ses réserves.
- Parc, tour volante : le mât traverse la couronne en son centre (au-dessus du centre, il passe devant la moitié du
  fond ; un collier sombre marque la traversée) : avant, la couronne le cachait entièrement et la 3D était faussée.
- Crèmerie : les vitrines montent jusqu'à 100 produits, comme les étals de la ferme (shelvesTo100 : 22 niveaux de +4,
  les 6 premiers à leur prix d'avant, puis ×1,6 ; crèmerie : 4 200 … 270 000 au 6e … 499 M au dernier).
- Crêperie : la case « Serveur +1 » remonte au-dessus de celle du parking (920) : en entrant par la porte de gauche,
  on ne marche plus dessus.
- Parc : le point « Mécaniciens : Caisses » dit ce qu'il fait là-bas : « Les caisses de l'entrée encaissent les
  visiteurs plus vite » (il accélérait déjà l'encaissement des entrées ; le texte parlait d'articles).
- Crèmerie : vitrines écartées comme à la boulangerie (shelfStep 280) ; le lieu passe à 4 750 pour garder ses cinq
  quais à l'intérieur (juste après la dernière vitrine).
- Crèmerie agrandie vers le haut (lift 150 : réserve, machines, vitrines, caisse et achats montent ; route du haut et
  camions de livraison aussi ; Place.Lift) : ses cinq quais sont sous les vitrines, le premier juste à droite de la
  porte des clients (dockX0 1340, puis tous les 350) ; le lieu ne s'allonge plus vers la droite pour eux (w 3300).
- Clients : après avoir payé (sans caddie), ils repartent avec un sac en papier kraft à la main, leurs achats
  dépassant en haut (drawPaperBag) ; avant, ils portaient leurs produits à bout de bras.
- Crêperie : tables de 4 plus grandes (260 × 132 au lieu de 180 × 100 ; chaises écartées) : les assiettes, salades et
  bouteilles de quatre personnes tiennent sur la nappe (5 par rangée).
- Sacs kraft : ils ne se voyaient pas, car le client vidait ses achats (Carry) au moment de payer. Il les garde
  maintenant jusqu'à sa sortie : sac en papier à la main, ou sacs dans le caddie.
- Étals vides à chaque ouverture du jeu : vrai bug de sauvegarde. Au chargement, les palettes des réserves étaient
  coupées à leur taille de départ (300 au supermarché, 40 ailleurs) avant que la taille de l'entrepôt soit appliquée
  (syncPallets, au premier pas de jeu). Dans sa partie : ~8 000 produits perdus à chaque lancement (6 477 au
  supermarché, 504 au glacier, 375 à la boulangerie…). Les palettes ayant soudain de la place, les quais acceptaient
  tout, et les 33 drones de la ferme décollaient ensemble (600 produits pris aux étals en 2 s). Corrigé dans Restore
  (PalletMax appliqué avant de remettre les piles) ; vérifié : sauvegarder puis recharger ne perd plus rien.
- Les drones en vol vers un quai ne perdent plus leur chargement en quittant le jeu : il est posé sur le quai dans la
  sauvegarde. (Une première rustine, « les drones laissent un quart de l'étal », a été retirée : elle cachait le bug.)
- Domaine : étals écartés (tous les 370 au lieu de 230) sur toute la largeur de la boutique, jusqu'au compost.
- Sons : le bouton « pièce » coupe maintenant tous les sons sauf le téléphone, qui garde son propre bouton. Avant, il
  ne coupait que les petits sons ; les élèves qui réussissent, les clients qui partent, les achats… restaient.
- Supermarché : l'espace « Huiles » passe à la fin, après la pâtisserie (rang des magasiniers 13 conservé ; les
  espaces après les boissons reprennent la règle zi-1).
- Glacier : vitrines écartées comme à la crèmerie (shelfStep 280) ; ses deux quais tiennent largement (lieu de 4 370).
- Crêperie, pourboires : ils s'additionnent sur la table (t.Tips +=) jusqu'à ce que le joueur passe les ramasser.
- POIVRE (ferme exotique) : 4e champ de l'espace Épices, à droite des théiers (« Poivriers », 3 colonnes, 10 s ;
  lianes sur tuteurs, grappes vertes qui rougissent). Déblocage après le séchoir (140 000 €). L'espace s'élargit
  (X1 6 890, lieu à 7 090) ; 5 ressources → 5 ouvriers (le 5e : 280 000 €) ; la case de l'ouvrier est au milieu
  de l'espace. Étal à la ferme exotique, rayon à l'Épicerie du supermarché. Prix 110. Badge « Poivre et piment ».
- MARAIS SALANT (port, après les gambas, 330 000 €) : au nord de la criée, une terre de digues (PortSalTop -830)
  avec 2 rangées de 3 bassins (400 × 220). Un bassin à l'achat, « Bassin +1 » ensuite (5 de plus, 9 000 € puis
  ×1,35), dans l'ordre : en bas au milieu, à gauche, à droite, puis la rangée du haut. Station Field « marais »
  (Dredged, 24 s) : le bassin passe du bleu au blanc, des cristaux apparaissent, puis un petit tas (prêt).
  Le râteau mécanique (jaune, sur chenilles, au pied des bassins) va au bassin blanc le plus proche, racle, et
  rapporte le sel sur le « tas de sel » (Pallet, 40 + entrepôt) ; le bassin redevient bleu. Points Mécaniciens
  « Râteau à sel : vitesse » (+3 %) et « quantité » (3 + pts/3 par bassin). Les ouvriers du port (9 au plus
  maintenant) portent le sel à son étal, à gauche de la caisse de la criée (sa base de drone à sa gauche) ; le
  drone le porte au quai du supermarché (rayon Épicerie). Prix 180. Badge « Fleur de sel ».
  Personne ne va sur le marais : bassins et digues sont de l'eau (Place.Water) ; on achète depuis le bord.
- Les « pousses +1 » des champs ne concernent plus les parcs et le marais (Dredged) : la flèche d'aide montrait un
  bassin, impossible à atteindre.
- Station.Pad : base de drone placée ailleurs que sous l'étal (si W > 0).
- Poivre séché : les poivriers donnent des « Baies de poivre » (non vendues), le « Séchoir à poivre » (sous les
  poivriers, 160 000 €, après eux) en fait du poivre, vendu à son étal et à l'Épicerie du supermarché. Épices :
  6 ressources → 6 ouvriers (le 6e : 420 000 €) ; la case d'embauche est centrée sous la vanille et la cannelle
  (elle était à moitié sous le séchoir à thé) ; lieu élargi à 7 240 pour aérer le séchoir et le compost.
- BUG des prix (20/11) : la courbe des prix prend comme référence le prix total du contenu de la crèmerie (rang 4).
  En passant ses vitrines à 100 produits (22 niveaux, jusqu'à 499 M), ce total est passé de 15,9 M à 1,35 G (×85) :
  tout ce qu'on achète dans les lieux, à partir de la ferme exotique, coûtait 85 fois trop cher (ferme exotique :
  coefficient 642 au lieu de 7,6 ; 6e ouvrier des épices 2,7 × 10⁸ au lieu de 3,2 M). Les prix d'achat des lieux
  (PlacePrice) n'étaient pas touchés. Corrigé : la référence est figée (refContent = 15 881 319, sa valeur
  d'avant) ; ajouter du contenu à la crèmerie ne change plus les prix des autres lieux. Les sommes déjà versées en
  partie sont sauvegardées sans coefficient : elles gardent leur proportion.
- Supermarché, Épicerie : le poivre et le sel passent avant les noisettes et les noix.
- LENTEUR (21/11 : « ça rame tellement que ça n'est plus jouable », exe sur son portable). Mesure avec sa sauvegarde
  (un pas de simulation, 60 par seconde) : 4,7 ms, dont 65 % dans palletRoom. Depuis que les palettes ne sont plus
  tronquées au chargement, celles du supermarché sont pleines : les drones posés redemandaient à chaque image si la
  palette d'arrivée avait de la place, en parcourant tous les quais de tous les lieux. Corrections :
  ce qui arrive vers chaque lieu est calculé une fois par pas (Game.coming) ; palettes et étals d'un lieu indexés par
  produit (Place.byItem : pallet, shelfFor) ; les améliorations de la ferme ne sont plus refaites à chaque image
  (PlaceUpgrades les garde). Résultat : 0,87 ms par pas (5,4 fois plus rapide). Le dessin ne concernait déjà que
  le lieu affiché.
- LENTEUR, suite (« ça rame encore ») :
  - Dessin : on ne dessine plus que ce qui est à l'écran (avec une marge) : champs, ombres, zones, déblocages,
    cases, stations, ouvriers, drones, ce que demandent les machines (world.go : viewTL/viewBR, stationSeen,
    rectSeen, pointSeen). Avant, tout le lieu était dessiné à chaque image (le supermarché : des dizaines de rayons
    hors de l'écran, avec leurs textes, qui coupent les lots de dessin).
  - Bouton « Image légère » / « Image fine » sur la carte (à gauche de « Plein écran »), gardé dans la sauvegarde
    (image_legere) : sans le sur-échantillonnage ×2, quatre fois moins de points à dessiner. Mesure (rendu logiciel,
    sa sauvegarde) : ferme 103 → 203 images en 15 s, supermarché 137 → 275.
- LENTEUR, 3e partie (« ça rame dès que les clients arrivent, dès qu'il y a du mouvement », à la pâtisserie et au
  domaine). Mesure avec sa sauvegarde : un pas de jeu prend 1 ms en général, mais il y avait des pics jusqu'à
  100 ms (une dizaine par minute), venant surtout du supermarché, qui tourne aussi quand on n'y est pas. Cause :
  la recherche de chemin des clients et des employés.
  - Le lissage du trajet testait toutes les paires de points (coût au carré de la longueur), et chaque test
    « tout droit ? » comparait chaque point à tous les bâtiments du lieu. Maintenant : on avance tant que c'est
    libre, et solidAt n'interroge que les bâtiments du carré de 256 où il se trouve (index Place.solid, refait quand
    le nombre de bâtiments construits change).
  - A* garde ses tableaux d'une recherche à l'autre (tampons de génération), au lieu d'en allouer trois grands à
    chaque trajet (600 Ko au supermarché).
  Résultat : pas habituel 0,6 ms ; pire pas ~20 ms (un par minute) au lieu de 100 ms.
  (L'audio semblait coûteux dans les mesures du cloud : c'est l'absence de carte son de la machine de test.)
- PORT AGRANDI (21/11, d'après son dessin) :
  - La route n'est plus horizontale : elle passe à la verticale, à droite de la criée (PortRoadX 4300, deux voies :
    PortLaneS vers le sud, PortLaneN vers le nord). De l'autre côté : la zone du joueur en haut, le parking dessous
    (trois allées horizontales, PortAisles ; coin des deux-roues près de la route). Les voitures arrivent par le haut
    ou par le bas, entrent dans leur allée ; les clients traversent au passage piéton (PortGateY 1960) face à
    l'entrée de la criée. Code : parking.go (setupPortParking, portArrive, portWalkFromCar/ToCar, portDepart,
    portPassing ; arrêt des voitures au passage vertical), port_draw.go (drawPortRoad). Lieu : W 5 750, H 3 500.
  - La criée longe toute la mer (y 150 → 3 350) : l'étal du sel en haut au milieu (face au marais), les poissons
    (y 760), les coquillages du ponton 1 (y 1 200), la caisse dessous (y 1 650 ; caissière à droite, « Étals + » et
    « Paniers + » à gauche), puis les étals du ponton 2 (nord y 2 150, sud y 2 700). Les deux quais des camions
    contre la route, à hauteur de la caisse (camions garés sur la route : drawDockV, comme au domaine).
  - Le ponton 1 ne change pas. Le second ponton (y 2 230 → 2 750), sous les parcs : 4 bassins au nord, 4 au sud
    (4 × 4 cases, une drague chacun, « Case +1 » depuis le ponton) : bigorneaux, palourdes, araignées de mer,
    homards au nord ; crabes, tourteaux, langoustines, langoustes au sud. Achat du moins cher au plus cher, après
    le marais salant (prix de base 400 000 → 1 350 000, × coefficient du port). Prix de vente 190 → 430.
    Les parcs sont décrits par PortParcs (ponton, côté, section, filet pour les crustacés).
  - Ouvriers du port : 17 au plus (+8 pour les bassins). Supermarché : les 8 produits à la Poissonnerie.
    Badges « Pince-mi, pince-moi » (200 crabes) et « Homard bleu » (100 homards).
  - Prix : les coefficients des lieux sont figés (frozenScale, prices.go). Avant, ajouter du contenu à un lieu
    faisait baisser le prix de tout ce qu'il contenait déjà (le second ponton aurait divisé par deux les prix du port).
- Quais le long d'une route verticale (port, domaine) : plus hauts (zone de 154, le texte « QUAI DU CAMION → … »
  au-dessus, le quai dessous) ; avant, le quai cachait la destination. Domaine : quais à y -300, tous les 170.
- PRIX DU PORT rééquilibrés (21/11, « le joueur qui en est au port doit pouvoir débloquer tout le port avant de passer
  au lieu suivant »). Mesure : total des déblocages de chaque lieu / prix du lieu suivant = 0,6 à 4,4 partout (exotique
  9) ; le port était à 38 (6 sans le second ponton). Son coefficient passe de 40,95 à 1,5 (frozenScale) : tout le
  port (bateaux, parcs, marais, 8 bassins) coûte 11,2 M, 1,4 fois la ferme d'élevage (8 M). Tous ses prix baissent
  ensemble (ouvriers, cases, drones, étals…), l'ordre et les écarts restent. Exemples : cabillaud 22 500, gambas
  375 000, marais 495 000, bigorneaux 600 000, langoustes 2,03 M ; ouvriers 6 000 → 2,4 M.
- RÈGLE DES PALIERS (21/11, « que tout le jeu soit cohérent et harmonieux, et que ce genre de problème ne se
  reproduise pas quand j'ajoute des lieux ou des marchandises »). Mesure : total des déblocages d'un lieu / prix du
  lieu suivant = de 0,6 (pâtisserie) à 38 (port) selon les lieux. Nouvelle règle (prices.go) : pour chaque lieu dès
  la ferme exotique, ce total vaut palier (1,2) × le prix du lieu suivant ; le coefficient du lieu en découle et
  s'applique à tout ce qu'on y achète. Changements : exotique ÷8, élevage ÷2,5, domaine ÷3,7, parc ÷1,6, huilerie
  ÷5,6, port ÷1,2 ; boulangerie et glacier ×1,8, crêperie ×1,6, pâtisserie ×2 ; boucherie inchangée.
  Ajout de marchandises à un lieu existant : monter extension[lieu] pour que les anciens prix ne bougent pas.
  Garde-fou : TestPaliers (sim/prices_test.go) vérifie le coefficient de chaque lieu et que tout débloquer ne
  dépasse pas 3 fois le lieu suivant. Consigne ajoutée à CLAUDE.md. (frozenScale supprimé.)
- RÈGLE DES PALIERS étendue (21/11) :
  - La crèmerie y entre (palierFrom = 4) : ses déblocages passent de 210 000 à 600 000 (× 2,86), 1,2 fois la ferme
    exotique ; elle garde son prix d'achat (22 000). La ferme et l'école (lieux de départ, tutoriel) restent hors règle.
  - Supermarché (superPrices, super.go), avant : rayons presque gratuits pour les lieux récents (pâtisserie : 172 000
    pour un lieu à 128 M) et magasiniers selon la place de l'espace dans le magasin (× 2,2 par espace, × 3 par
    embauche) : de 2 à 181 fois le prix du lieu fournisseur selon l'espace. Maintenant, chaque produit suit le
    lieu qui le fabrique (SourceOf) : ses rayons coûtent ensemble ¼ du prix d'achat du lieu, ses magasiniers ½
    (le k-ième magasinier d'un espace coûte selon le k-ième produit). Exemples : exotique 6 600 le rayon, 13 000 le
    magasinier ; domaine 800 000 / 1,6 M ; pâtisserie 4,6 M / 9,1 M ; huilerie 14 M / 28 M. Produits de la ferme :
    prix d'avant. TestSuperPaliers vérifie ces totaux et que chaque produit a son lieu d'origine.
- Port : sur chaque parc et chaque bassin, côté ponton, entre le panier et la drague, un panneau dit ce qu'il contient (icône et nom du produit).
- Port : les noms des parcs et des bassins dans l'eau sont retirés (inutiles avec les panneaux côté ponton ; avant l'achat, la case de déblocage donne le nom).
- Port : le panneau du contenu est aussi sur les parcs et bassins pas encore achetés (un peu pâle).
- Port : l'embauche des ouvriers descend à gauche de la caisse (« Étals + » à sa gauche) ; « Paniers + » passe à droite de la caisse, à côté de la caissière.
- Port : les camions ne stationnent plus sur le passage piéton. Les quais descendent sous lui (PortDockY0 2 110, tous
  les 190), et une voie de livraison (baie entre la criée et la route, y 2 010 → 2 470, entrée et sortie en biais,
  « LIVRAISONS ») accueille les camions hors de la circulation : ils arrivent du nord par la route, s'y rangent,
  puis repartent vers le sud (drawPortTruck).
- Port : les camions roulent vers le sud cabine devant (drawTruckTopDir, le camion vu de dessus retourné) ; leur étiquette dit « LE PORT ».
- Port : la caisse, l'étal du sel et le panneau « CRIÉE » sont centrés sur les quatre colonnes d'étals (PortMidX) ; autour de la caisse, en miroir : « Ouvrier du port +1 » | caisse | « Paniers + », puis « Étals + » … caissière.
- Le camion de la ferme vers la crèmerie est un camion-citerne de lait (drawMilkTruck : citerne d'inox, « LAIT », cabine verte de la ferme), au quai de la ferme comme à la crèmerie (truckTo : la destination du camion dessiné).
- ÉVÉNEMENTS ET SÉCURITÉ, étape 1 (22/11 ; plan : 1 carte + événements, 2 voleurs, 3 commissariat, 4 bureaux et
  garde à vue ; plus tard prison, pompiers). Décisions : voleurs = 50 + 5 par lieu débloqué de la rangée du haut
  (ils attaquent par 5) ; un vol dure [lieux débloqués de la rangée du haut] minutes ; événements seulement en jeu,
  mais garde à vue (2 h) et prison (12 h) comptent hors ligne ; les prix gardent le rang de MapOrder.
  - Carte : en haut, 3 rangées de 7 pour les lieux qui rapportent ou produisent (ferme, supermarché, crèmerie…,
    puis pizzeria, fleuriste, restaurant, hôtel, zoo à venir) ; en bas, à part : école, commissariat, prison,
    hôpital (bientôt ; pas de tribunal).
  - Événements (orders.go) : un seul à la fois, le suivant 1 à 10 min après la fin du précédent (cadeau compris).
    On tire au sort un lieu débloqué de la rangée du haut (TopRow), tous à égalité, parmi ceux où un groupe peut
    se manifester ; puis le groupe selon son poids : particuliers 50 (lieux qui vendent : ferme, boulangerie,
    crèmerie, glacier, exotique, port, domaine, pâtisserie, boucherie), cantine de l'école 50 (boulangerie,
    crèmerie, glacier, crêperie), parc 50 (ferme, exotique, glacier, crêperie : parcOrderAt). 50 particuliers
    (7 noms ajoutés). Avant : une source tirée parmi une liste, toutes les 3 à 5 min.
  - Prix : le rang qui fixe les prix est celui de la rangée du haut (PriceRank : 1 ferme, 2 supermarché, 3 crèmerie,
    4 ferme exotique…) ; l'école et les lieux de la rangée du bas n'y comptent plus. scaleFrom 4, palierFrom 3 :
    les montants ne changent pas (l'école était déjà hors de la courbe) ; « le 4e lieu » = la ferme exotique.
- ÉVÉNEMENTS, étape 2 : LES VOLEURS (sim/theft.go, theft_draw.go). Dès que le supermarché est ouvert, les voleurs
  sont un groupe du tirage dans tous les lieux de la rangée du haut : 50 + 5 par lieu débloqué en haut. Un vol dure
  [lieux débloqués en haut] minutes (2 avec la ferme et le supermarché). Dans le lieu : les clients fuient sans
  payer en jetant leurs achats (fleeCustomer ; crêperie : crepLeave ; parc : parcFlee, attractions et caisses
  arrêtées), personne n'arrive ; les ouvriers courent au vestiaire et disparaissent (Agent.Hidden) ; caissières,
  serveurs de la crêperie, employés des attractions lèvent les bras (dessin) ; les drones jettent leur chargement
  et restent posés ; les camions de ce lieu (départ ou arrivée) ne bougent plus ; champs et animaux continuent.
  Cinq voleurs en noir, visage découvert (casquette, pied-de-biche, sac de butin), vont de caisse en caisse : chaque
  caisse est vidée une fois, d'une minute des gains du lieu (EarningsByPlace, dans la limite de l'argent du joueur).
  Sans caisse (élevage, huilerie) : ils rôdent. Bandeau rouge « Vol en cours » à la place de la commande, « Des
  voleurs ! » sur la tuile de la carte. Un vol n'est pas sauvegardé ; un seul événement à la fois (le suivant 1 à
  10 min après). Outil : CAPVOL=1 (captures). Test : TestVol.
- Vol sauvegardé (Save.Vol : lieu, temps restant, caisses déjà vidées) et en pause jeu fermé : quitter puis revenir ne chasse plus les voleurs (« Les voleurs sont toujours là… »). Test : TestVolSauvegarde.
- Hors ligne pendant un vol : le lieu attaqué ne compte pas dans les gains d'absence (RateOffline l'exclut, comme la crêperie et le parc) ; il reste arrêté, le vol reprend au retour. Test : TestVolHorsLigne.
- Vol et absence (demande : « décompter le temps hors ligne de l'attaque ») : le temps du vol s'écoule aussi jeu fermé.
  Revenir avant la fin : les voleurs sont toujours là (pour le temps restant) et le lieu n'a rien rapporté. Revenir après :
  ils sont partis, et le lieu a rapporté normalement une fois le vol fini (TheftSave.Taux : son revenu par seconde,
  retiré de Save.Rate, rendu pour le temps d'absence au-delà du reste du vol). Tests : TestVolSauvegarde, TestVolHorsLigneRetour.
- Crêperie (pas de caisse) : les voleurs raflent les pourboires laissés sur les tables (robTips). Les cinq voleurs se
  répartissent les caisses/tables (aimed) au lieu de viser tous la même. Test : TestVolPourboires.
- Pendant un vol, le joueur ne peut pas sortir de sa zone (MovePlayer le retient, il glisse le long du bord) ; s'il était
  ailleurs dans le lieu quand les voleurs arrivent, il est terrorisé (demande) : on perd le contrôle, il court tout seul
  jusqu'à sa zone (Theft.Scared, playerFlee ; un « ! » rouge tremble au-dessus de sa tête), et là seulement on le
  dirige de nouveau. Test : TestVolZoneJoueur.
- LE COMMISSARIAT (événements, étape 3 ; demande : « Rajoute le commissariat ») : sim/police.go, police_draw.go, police_ui.go.
  Rangée du bas de la carte (BottomRow : école, commissariat, prison, hôpital ; TopRow les exclut, PriceRank 0). Offert :
  il s'ouvre avec le supermarché (openPolice), même dans une ancienne partie. Tout est dans Levels (pas de champ de
  sauvegarde nouveau) : commissariat.commissaire, .voiture_k, .lieutenants, .double_k, .patrouille_k_s (rang du lieu
  dans TopRow), .tuto.
  - Commissaire : 10 points d'université, sur sa case dans son bureau (Upgrade.Pts : une amélioration payée en points
    d'école, d'un coup, sans coefficient de prix). La 1re voiture est offerte avec lui.
  - Voitures : la n-ième coûte PlacePrice(4(n−1)) et n'existe que si le lieu n° 4(n−1) existe (PolCars = lieux du haut / 4 + 1 :
    4 aujourd'hui avec 14 lieux ; la 5e viendra avec le 16e lieu, la 6e avec le 20e…, demande). 2e : prix du 4e lieu (ferme
    exotique), 3e : du 8e (ferme d'élevage), 4e : du 12e (pâtisserie). Le parking (et la largeur du lieu, PolW) grandit avec.
    Une case au parking, quand la précédente est achetée.
  - Lieutenants : un par voiture (commissariat.lieutenant_k), formé sur la case sous sa voiture (demande), points du collège
    (10, 50, 250… ×5 d'une voiture à l'autre). Sans patrouille, il erre sur le parking en sifflotant. La case des
    patrouilles est passée à droite des voitures.
  - Patrouilles : la case « Patrouilles » du parking (ou un clic sur le parking) ouvre le menu (voitures à gauche, lieux
    débloqués de la rangée du haut à droite). Un lieu patrouillé n'a plus de voleurs dans le tirage des événements
    (eventGroups) ; un lieu qui n'a que des voleurs (supermarché, élevage, huilerie) ne tire plus rien. Une patrouille
    par lieu. On voit la voiture passer sur la route du lieu (patrolDrawables ; au port, sur la route verticale).
  - Mécaniciens (points du primaire, 100 × les points du lieutenant : 1 000, 5 000, 25 000) : la voiture protège un
    2e lieu (menu des patrouilles).
  - Tutoriel facultatif à la première visite (Oui / Non merci ; trois pages). Aide « ? » du lieu. Pas de réputation,
    pas dans le tableau des gains (sells faux). Badges : ouvert, commissaire, toute la flotte, toute la brigade, en
    patrouille, deux lieux à la fois. Captures : CAPPOL=1 (équipé), 2 (menu), 3 (tutoriel) ; CAPPATROL=0.5.
  - Disposition (demandes) : le bâtiment seul au-dessus de la route ; en dessous, la zone du joueur (à l'horizontale, à
    gauche) et le parking (à droite). Le bureau du commissaire au sommet et au centre (« symbole de sa mission »), le hall
    (porte, accueil) dessous ; à gauche les bureaux des capitaines, à droite la garde à vue (symétrique).
  - ÉTAPE 4 : vidéosurveillance et garde à vue. Tous les lieux peuvent être protégés : la moitié par des voitures, la
    moitié par des capitaines. En théorie, voiture 1 : lieux 1 et 2 ; caméra : 3 ; voiture 2 : 4 et 5 ; caméras : 6 et 7…
    Le bureau n° n coûte le prix du lieu survRank(n) = 3, 6, 7, 10, 11, 14, 15… (PolOffices : ceux qui existent, 6 avec
    14 lieux), dans l'ordre. Capitaine : case dans son bureau, points du lycée 50, 500, 5 000… (×10). Le menu (onglet
    « Vidéosurveillance », case du hall) lui confie un lieu (un capitaine par lieu). Chance de repérer les voleurs : 1 %,
    +1 % par 10 points du primaire placés dans CE bureau (BuyVideo, 990 au plus : 100 %). Un seul tirage au début du vol
    pour tout le groupe : s'ils sont repérés (Theft.Spotted), ils volent quand même mais sont arrêtés en partant.
  - Garde à vue : 10 cellules quel que soit le nombre de bureaux (la prison les videra), 5 voleurs chacune, moitié du prix
    du bureau de même rang. Sans place : les voleurs repérés restent libres. 2 heures, même jeu fermé (Save.Garde ; un
    vol fini pendant l'absence fait arrêter ses voleurs à l'heure où il a fini). Les voleurs en garde à vue ne comptent
    plus (Thieves) ; moins de 5 en liberté : ils attaquent à ce qu'ils sont ; plus aucun : plus d'attaque. Un lieu protégé
    par une voiture dont le seul événement possible est le vol ne participe plus au tirage. Test : TestVideosurveillance.
- Un capitaine ne peut pas surveiller un lieu déjà confié à une voiture de police (demande ; bouton grisé, SetCamera refuse) ; une voiture envoyée dans un lieu surveillé libère son capitaine.
- Commissariat aéré (demande) : deux rangées de bureaux et de cellules séparées par un couloir horizontal (PolCorH) ; le hall descend jusqu'en bas, ses portes de côté ouvrent sur les couloirs ; plus d'espace entre bureaux (PolOffGap) et cellules (PolCellGap) ; les barreaux des cellules côté couloir. Bâtiment remonté (PolBldY 480).
- L'objectif (en haut de l'écran) ne vise que les lieux de la rangée du haut (demande : plus de « Objectif : le commissariat »).
- Carte : pas de « ! » sur une tuile fermée (le commissariat, gratuit, en avait un dès le début : 0 € « achetable »).
- Correctif : le 1er bureau de capitaine et la 1re cellule étaient gratuits (PlacePrice vaut 0 avant le 4e lieu). Les voitures, bureaux et cellules suivent maintenant le vrai prix du lieu de ce rang (RankPrice, policePrices) : 1er bureau 22 000 € (crèmerie), 1re cellule 11 000 €.
- Garde à vue : 30 minutes au lieu de 2 heures (demande, avec l'arrivée de la prison).
- LA PRISON (demande, avec ses règles) : sim/prison.go, prison_draw.go. Rangée du bas, après le commissariat. Offerte,
  elle s'ouvre avec la première garde à vue (commissariat.arrestations). Elle ne tourne que pendant qu'on joue (comme le
  commissariat désormais : la garde à vue ne s'écoule plus jeu fermé ; 30 minutes). Tout est dans Levels (prison.xxx) ;
  les détenus et les fourgons en route dans Save.Prison.
  - Disposition : au-dessus de la route, le bâtiment dans son mur d'enceinte : deux quartiers de 10 cellules (deux
    rangées face à face, un couloir ; le surveillant n° k entre ses cellules 2k−1 et 2k), au centre la direction (en
    haut), la psy et l'assistant social, deux cours ; sous le grand couloir : cantine, salle de bain, 5 salles des
    familles, salle de sport, salle de travail. Sous la route : la zone du joueur, le garage des 5 fourgons.
  - Directeur : 100 points d'université (case dans son bureau). Ensuite TOUT s'achète, dans l'ordre qu'on veut
    (demande), au prix fixe du tableau (selon son numéro) : seule une cellule demande son surveillant, et
    l'équipement d'une salle la salle. Fourgons 8, 16, 32, 64, 128 M€ ; cellules 8 M€ ×1,25 ; cantine 64 M€ (tables
    16/32/64 M€ : 4, 4 et 2 places) ; salle de bain 64 M€ (cabines 8 M€ ×1,25) ; sport 128 M€ (8 équipements, 10
    places, 16 M€ ×1,25) ; familles 32 M€ ×2 ; travail 256 M€ (postes 16 M€ ×1,25) ; surveillants 10, 20, 40… points
    du lycée ; psy et assistant social 1 000 points d'université.
  - Fourgon : il emmène un voleur de la garde à vue dès qu'une cellule (gardée) est libre ; 1 min aller, 1 min retour.
  - Détenu : 100 points de récidive, 90 minutes. Aux minutes 10…80, il essaie ses besoins non remplis : psy et AS
    d'abord, puis du besoin qui a le moins de places au plus (selon les achats ; needOrder), dormir en dernier ; il
    prend le premier qui a une place libre (5 min sur place, −niveau de la pièce) ; aucun : +10. Niveaux : 10 au plus,
    10 × n points le niveau n (menu « Améliorations » du grand couloir) : chaque cellule (lit, lavabo, toilettes,
    armoire, miroir, tapis, table, chaise, télévision, console) et chaque cabine (primaire), cantine et sport
    (collège), chaque salle des familles et salle de travail (lycée) ; psy et AS : niveau 10. Au mieux 20 points à la
    sortie : 80 % de chances. Sortie : tirage 1–100 > points → réinséré (prison.reinseres : un voleur de moins pour
    toujours, Thieves) ; sinon récidiviste. Test : TestPrison. Captures : CAPPRIS=1 (équipée), 2 (et son menu).
- Commandes du commissariat et de la prison (demande ; sim/police_orders.go) : deux groupes de plus dans le tirage
  (poids 50, comme la cantine), selon les gens présents et leur rang. Commissariat (avec son commissaire) :
  boulangerie brioche / pain au chocolat (capitaines) / croissant (lieutenants) / baguette (voleurs en garde à vue) ;
  pâtisserie fraisier / tarte au citron meringuée / éclair au café ; ferme exotique un café moulu par policier.
  Livrée : policiers ÷2 en points d'école (PtsMult) ; ratée : ×2. Prison (avec son directeur) : détenus / personnel /
  directeur : boulangerie baguette / croissant / pain au chocolat ; crèmerie yaourt / fromage de vache / de brebis ;
  avec la cantine : boucherie steak haché / rôti de bœuf / foie gras, ferme pommes de terre / salade / fraises.
  Livrée : besoins ×2 (reinsertMult) ; ratée : ÷2. Pas de minimum. Test : TestCommandesPolicePrison.
- INCENDIES ET CASERNE DE POMPIERS (demande ; sim/fire.go, caserne_draw.go). Dès la boulangerie : un groupe « incendie »
  dans le tirage, poids 10 × zones chaudes achetées (boulangerie et pâtisserie : toutes leurs machines ; crêperie : ses
  crêpières ; boucherie : rôtisserie, foie gras, jambons, pâtés ; domaine : distilleries de whisky et de vodka,
  alambic ; pas la ferme exotique, en plein air). Le feu prend avec la chance FireRisk = 1 − PPI/1000 (10 % au moins) ;
  sinon « un début d'incendie… la prévention… ». L'incendie est un Theft avec Fire (1 minute) : tout le monde fuit, le
  joueur court à sa zone ; il finit aussi jeu fermé (comme un vol). À la fin (burn) : les camions prêts sauvent
  SaveCapacity éléments, dans l'ordre caissière, employés, objets (Unlocks) du plus cher au moins cher ; le reste est
  détruit : déblocages défaits, niveaux et stocks agrandis des machines (même celle de départ) remis à zéro, tous les
  stocks vidés, drones, étals, entrepôt et cases remis à zéro (sauf les employés sauvés). Le lieu reste acheté ; ses
  points d'école restent.
  - Caserne (rangée du bas, offerte avec la boulangerie) : commandant 50 points d'université ; prévention (à gauche) :
    6 bureaux (100 000 € ×4) et leurs chargés (lycée 20 ×3) ; chacun rapporte 1 PPI toutes les 2 heures (+1 % par point
    d'université placé sur la caserne : menu des points d'école) ; action (à droite) : 5 camions (200 000 € ×5) et leurs
    pompiers (collège 10 ×5) ; chaque camion sauve 1 élément, +1 par 1 000 points du primaire (menu « Camions »), au
    plus de quoi sauver ensemble le plus grand lieu à risque (TruckLvlMax, calculé). Menu « Prévention » : PPI par lieu
    (900 au plus). Ne tourne que jeu ouvert. Tests : TestIncendie. Captures : CAPCAS=1/2, CAPFEU=1.
- Incendies (demande) : le premier four de la boulangerie (800 €) et la rôtisserie de la boucherie (10 000 €) ne sont
  plus offerts : un incendie peut les détruire, ils se rachètent. extension[boulangerie|boucherie] garde les autres
  prix des deux lieux. Une partie d'avant les garde (migration migr.depart dans Restore). Test : TestFourDepartAncienne.
  Calcul de risque au début (avec la joueuse) : boulangerie tirée 1 fois sur 5, incendie 10/235 → ≈ 1/118 par
  événement (≈ un incendie toutes les 12-13 h de jeu à ce stade, sans PPI).
- Voleurs (précision de la joueuse) : 50 à l'ouverture du supermarché, puis +5 par lieu débloqué ENSUITE (ni la ferme ni le supermarché ne comptent ; afterSuper).
- Panneaux d'urgence (demande) : « 18 » à droite du bureau du commandant (caserne), « 17 » dans le bureau du commissaire (emergencySign).
- Voie de livraison (demande : « les voitures traversent les camions à l'arrêt ») : la route du bas est descendue de
  120 dans tous les lieux (roadY 1640 → 1760 ; sim.RoadY pour le dessin ; ce qui était sous la route suit : zones
  du joueur du commissariat, de la prison, de la caserne et du supermarché à roadY + 240 / + 210). Sous les quais
  des ateliers (et de la ferme, de l'élevage, de l'huilerie), une voie de livraison (drawLayBy, entre les quais et la
  route, en biais aux deux bouts). Les camions roulent dans le bon sens : sur la voie du haut, vers la gauche
  (truckLeft retourne drawTruck, le camion-citerne et le frigorifique) : ils arrivent par la droite, se rangent
  dans la voie de livraison, puis repartent vers la gauche ; avec des départs rapprochés, ils roulent plus vite et
  restent surtout rangés.
- Commandes (demande) : la crêperie reçoit aussi des crêpes nature : commissariat 2 par policier + 1 par voleur en
  garde à vue ; prison 2 par employé (directeur compris) + 1 par détenu ; caserne 2 par pompier (tous grades). La
  caserne commande aussi (dès son commandant), selon les rangs (commandant / chargés de prévention / conducteurs) :
  boulangerie brioche / pain au chocolat / croissant ; crèmerie fromage de brebis / de chèvre / yaourt ; pâtisserie
  fraisier / tarte au citron meringuée / gâteau au chocolat. Livrée : PPI ×2 (ppiMult) ; ratée : ÷2.
  Test : TestCommandesCaserne.
- Bulles d'aide (demande) : plus de « sachets de graines » ni de « replanter » pour les légumes de la serre (ils repoussent tout seuls) : nouvelle bulle du déblocage des colonnes de la serre.
- Raccourcis (demande) : O ouvre le menu des patrouilles, C celui de la vidéosurveillance (S, demandé, déplace déjà le personnage : ZQSD/WASD), de partout, dès que le commissaire est là. Aide et README.
- Correctif incendie (signalé) : les livraisons promises (Station.claim) par les employés partis restaient accrochées aux machines : le four racheté se croyait livré et les nouveaux employés l'ignoraient. burn les efface. (Elles ne sont pas sauvegardées : recharger la partie débloquait déjà.) Test : TestIncendieLivraisons.
- Garde à vue (demande) : le temps qu'il reste s'affiche au fond de chaque cellule (« encore 12:30 », le premier relâché de la cellule) et dans l'onglet Vidéosurveillance (« Prochaine libération dans … »). CustodyLeft, NextRelease.
- Règle des employés (29/11, demande : les serveurs du glacier allaient jusqu'à 47,7 M€, 35 fois sa plus chère machine ; même défaut à la boulangerie, la crèmerie, la pâtisserie, la crêperie, le domaine, l'huilerie…). Dans chaque lieu soumis aux paliers, les employés (ouvriers, serveurs, éleveurs, bouchers…, pas les caissières), rangés du moins cher au plus cher, coûtent chacun AU PLUS la moitié de la machine (déblocage) de même rang (au-delà de la dernière : la moitié de la dernière). capStaff (prices.go) ; aucun prix ne monte ; test TestRegleEmployes. Glacier : 112 000 → 670 000 € (au lieu de 119 000 → 47,7 M€).
- Capitaine (demande, « pas de triche ») : impossible de mettre un capitaine sur un lieu en cours d'attaque s'il ne le surveillait pas déjà (bouton rouge « attaque en cours »). Seul celui qui surveillait au début de l'attaque peut repérer les voleurs. UnderAttack ; test TestCapitaineAttaque.
- Parking du supermarché (demande, capture : voitures embouteillées ; mesuré sur sa grande partie : à l'arrêt la moitié du temps).
  - Le parking à étages a sa propre rampe d'entrée (depuis la route du bas, à son pied) et de sortie (de son toit à la route du haut) : ses voitures ne traversent plus l'allée du bas, la plus bouchée. SuperEtageIn/Out/Top/Bottom. Les piétons gardent la porte côté allées.
  - Priorité : une voiture ne sort de sa place en marche arrière que si l'allée est libre (150 px de chaque côté, ni voisin d'en face en train de reculer) ; une fois partie, elle ne s'arrête plus (avant, les deux voitures s'attendaient 4 s). Vehicle.backing ; patience 15 s avant de passer quand même.
  - 500 places et 500 caddies (SuperMaxPark ; 49 niveaux, même progression de prix), 490 clients au plus (SuperMaxClients) ; jusqu'à 5 étages. Caddies : 20 par rangée. Badges « Parking géant » / « Armée de caddies » : toujours 300.
  - Mesure (sa partie, 10 min) : voitures visibles à l'arrêt 5 % du temps.
- École (demande : « plus de la moitié de l'école est vide », surtout avec le cadeau ×4 de la cantine). Mesuré sur sa partie, cadeau ×4 : primaire remplie à 30 % (collège 71 %). Les freins : quand assez d'élèves étaient déjà en route, plus personne ne partait pendant 8 à 12 s (alors qu'une table se libère presque chaque seconde) ; les élèves ne partaient qu'une fois une table libre, et mettent ~12 s à venir du bout de la rue ; inscription 0,8 s.
  Maintenant : on compte aussi les tables qui vont se libérer pendant le trajet (tables × 12 s / durée de formation), on revient voir toutes les 1 à 2 s, inscription 0,3 s (secrétaire) / 0,6 s (joueur), file jusqu'à 60. Pendant le cadeau de la cantine, tout suit (arrivées et inscription ×N, et les élèves courent jusqu'à leur table, ×2 au plus). seatsOf.
  Résultat (sa partie, 5 min) : sans cadeau, primaire 82 % (67 % avant) ; cadeau ×4, primaire 66 % (30 %), collège 83 % (71 %), 627 élèves accueillis (280).
- Supermarché, deux sorties (demande : embouteillage en haut à droite, où les voitures du rez-de-chaussée et celles des étages se rejoignaient sur la même voie et s'attendaient). Le rez-de-chaussée sort par sa route de sortie puis part vers la GAUCHE sur la route du haut (voie du haut) ; le parking à étages descend de son toit et part vers la droite (voie du bas, panneau « SORTIE »). Les deux flux ne se croisent plus. Mesure (sa partie, 500 places, 10 min) : arrêts en haut à droite ÷10.
- Caserne, vitesse des PPI (demande : être transparent). Onglet « Prévention » : vitesse actuelle (1 PPI toutes les…), le calcul (2 heures ÷ chargés ; +1 % par point d'université ; cadeau ou commande ratée), et ce qu'apporte un chargé de plus ou 10 points d'université de plus. Le « ? » de la caserne donne la vitesse actuelle et renvoie au détail. « Prochain PPI dans » s'affiche en h:mm:ss. PPIEvery, PPIBonus, PPIGift ; ppiSpeedLines (caserne_draw.go).
- Caserne (signalé : 9 PPI affichaient 99 % de risque, alors qu'il faut 10 PPI pour 1 %). Le calcul était juste (chaque PPI retire 0,1 % : 99,1 %), l'affichage arrondissait. Le risque s'affiche maintenant au dixième (pct1), et la phrase dit « chaque PPI le baisse de 0,1 % (10 PPI : 1 %) ».
- Touche I (demande, comme Incendie) : ouvre la caserne (onglet Prévention) de partout, dès que le commandant est là. Aide et README.
- Caserne, éléments par lieu (demande : « le joueur a le droit de savoir »). Onglet Prévention : sur chaque lieu, « 33 éléments sur 33 (les camions en sauvent 3) » ; onglet Camions : « Éléments par lieu (aujourd'hui / tout acheté) : Boulangerie 15/15 · … ». FireElems (aujourd'hui), FireElemsMax (tout acheté ; MaxFireElems en prend le plus grand). Sa partie : la crêperie a 59 éléments au plus (9 commis, 20 serveurs, 9 recettes, 12 tables, la terrasse et ses 8 tables), 31 aujourd'hui ; la boucherie est la plus remplie (33/33).
- Incendie (signalé : « la caissière met les mains en l'air : les flammes la braquent avec une arme ? » ; « les employés sont censés fuir au vestiaire »). Le dessin réutilisait la pose des voleurs. Maintenant, pendant un incendie, la caissière et les serveurs de la crêperie fuient eux aussi au vestiaire (hideWorker), en criant, un « ! » au-dessus de la tête (firePlace, world.go) ; après, ceux qui sont sauvés reprennent leur place. Devant des voleurs, rien ne change (bras levés). Place.Burning ; test TestIncendieCaissiereFuit.
- Assurance incendie (30/11, demande, à la place d'un retour de « Négociation » ; jusqu'à −90 %). Points du lycée, dans chaque lieu qui peut brûler (pts_assurance, 90 au plus) : racheter ce qui a brûlé coûte 1 % de moins par point. À l'incendie, burn note ce qui est perdu dans Levels (sauvegardé, rien de nouveau dans la sauvegarde) : « assur.<clé> » = le niveau qu'avait l'amélioration (employés, étals, entrepôt, drones, niveaux et stocks des machines) ; « assurm.<lieu>.<déblocage> » = 1 pour une machine détruite. Upgrade.Cost applique la réduction aux niveaux perdus (InsureMult) ; pour une machine, l'assurance en paie d'avance sa part (Paid, stepInsurance), même si les points sont placés après l'incendie. Aide de la caserne. Test TestIncendieAssurance.
- Historique (30/11, demande). Les 10 derniers événements (sim/history.go : g.hist, HistEntry ; Save.Histo, rien à migrer) : commandes livrées (avec le cadeau) ou ratées (avec la pénalité), vols (montant volé), arrestations ou voleurs restés libres faute de cellule, fins de garde à vue, débuts d'incendie évités, incendies (éléments sauvés), prisonniers arrivés, réinsérés ou repartis voler. Chacun : il y a combien de temps, le lieu (pastille de sa couleur), le texte, vert / rouge / gris. Touche J (le 30/11 ; H : l'hôpital, plus tard) ; ou le kiosque à journaux (vendeur, auvent rayé) de la zone du joueur, à gauche des commandes (au supermarché et dans les zones horizontales : au-dessus de la porte du vestiaire), dont la case ouvre la fenêtre. history_draw.go ; test TestHistorique ; captures CAPHIST=1.
- Raccourcis clavier (30/11, demande). Chiffres 1 à 9, 0 : les lieux du HAUT de la carte, au départ dans l'ordre de la carte (DefaultFav : TopRow ; migr.fav2 renumérote une fois les anciennes parties, où l'école était sur le 2) ; toujours modifiables sur la carte, sauf pour les lieux du bas. Lettres figées (FixedKeys, écrites sur la carte et sur l'hélicoptère) : E ou K (Kids) l'école et R ou G la prison (on y va) ; C vidéosurveillance, O patrouilles (menu du commissariat, de partout) ; I ou F (Fire) la caserne ; H l'hôpital (écrit, sans effet pour l'instant) ; J l'historique (était sur H) ; V ou T la mairie (points de l'école) ; P le personnage ; ? ou F1 l'aide (« , » marche aussi : c'est la touche du « ? » sans majuscule) ; $ le comptable. Les lettres des déplacements (ZQSD, WASD) restent libres. L'aide de la carte a deux onglets : « Aide » et « Touches » (keyRows, drawKeysTab). README.
- Ménage (30/11) : offlineSchool supprimée (jamais appelée : l'école n'avance pas jeu fermé, voulu) et, avec elle, la ligne « L'école a formé n élève(s) » de l'écran de retour. (Elle m'avait fait annoncer à tort des points d'école hors ligne.)
- Commandes du parc (30/11, signalé : du sucre demandé sans la barbe à papa) : seulement pour les stands que le parc a (pop-corn → maïs à la ferme, barbe à papa → sucre à la ferme exotique, marchand de glaces → glaces, stand de crêpes → crêpes nature). Sans stand, le parc ne commande rien. (La règle « une commande peut demander un produit pas encore débloqué » concerne le lieu qui livre, pas celui qui commande.) Test TestCommandesParcStands ; aide du parc.
- Crêperie, serveurs inactifs (1/12, signalé avec capture : beaucoup de plats prêts, beaucoup de serveurs qui ne font rien). Une table n'était servie que par UN serveur (Table.claim), 4 plats par voyage : une table de 6 qui attend 12 plats bloquait un serveur pendant que les autres restaient à leur place. Maintenant, plusieurs serveurs servent la même table ; chacun prend ce que les autres n'apportent pas déjà (crepStillNeeded : ce qu'attend la table, moins les plateaux et les arrêts au comptoir des autres). La prise de commande et le nettoyage gardent un serveur par table. Mesure (sa partie, 12 serveurs, 15 min) : « une table attend un plat disponible pendant qu'un serveur ne fait rien » 771 s → 8 s. L'attente moyenne ne baisse pas (≈ 2 min 20) : le reste, c'est la cuisine (les crêpes pas encore faites).
- Lot du 2/12 (demandes) :
  - Parc : sur une case d'achat (amélioration ou déblocage), la trottinette freine (250 au lieu de 600) : à pleine vitesse, on la ratait. onBuyZone.
  - Crêperie : « Réclame : Cadeaux » dans ses points du collège (pts_cadeaux), comme les autres lieux qui ont des commandes. Sa « Réclame » à elle (pts_reclame) fait venir plus de clients ; elle allongeait aussi ses cadeaux sans le dire : ce sont maintenant les points « Cadeaux » qui le font (giftPtsKey).
  - Incendie : le parking (dehors) ne brûle plus (burn saute la case « parking »). Test TestIncendieParking.
- Crêperie : la case des commis affichait « Commis +1 +1 » (son nom contenait déjà « +1 », que le dessin ajoute) : « Commis +1 » (2/12, signalé).
- Parc, caisses inutiles (2/12, demande ; options B et C retenues, et la patience) :
  - Autocars : un car (20 à 40 visiteurs) vient de temps en temps (4 % des arrivées × l'attrait du parc), s'il reste de la place pour tout son groupe (ils comptent dans la limite) et une aire libre sur leur parking à part (3 aires, contre-allée le long de la route, à gauche du parking). VBus, parcBus, ParcBusBay ; dessin drawBus. Sauvegardés comme les voitures (ParcVisitorSave.Bus).
  - Les voitures arrivent plus vite avec la réputation et la réclame (parcPull).
  - L'attente aux caisses fait perdre de la joie, comme celle des attractions.
  - Patience : au-delà de 3 minutes d'attente prévue, un visiteur renonce à une attraction (pas à la première) ; s'il n'en reste pas, il rentre (avant : tout le parc s'entassait devant la dernière attraction, à 4 places).
  - Mesure (partie au max, 15 min) : 3 à 6 autocars ; files des caisses jusqu'à 7. Le vrai plafond des entrées reste la capacité du parc divisée par la durée d'une visite (~30 min) : une dizaine d'entrées par minute, qu'une caisse suffit à encaisser hors des cars.
- Prison, dessins (2/12, demande avec capture) :
  - Cellules agrandies (230 × 310 au lieu de 170 × 250) et mobilier reconnaissable (drawCellFurniture) : lit à cadre de métal, matelas, oreiller contre le mur du fond, couverture (bleue dès le « lit confortable ») ; puis, niveau après niveau, comme CellItems : lavabo (et robinet), toilettes (réservoir, cuvette), armoire (deux portes), miroir au-dessus du lavabo, tapis rouge, table, chaise, télé sur la table, console et sa manette. (Avant, les objets étaient décalés d'un niveau.)
  - Cantine : ceux du bas de la table sont vus de dos ; une assiette garnie (trois menus) et un verre d'eau devant chacun (drawPlate).
  - Salle de sport : animations (drawSportsman) : il court sur le tapis, pédale sur le vélo, soulève (banc, haltères), frappe le sac (de dos, face au sac), saute au basket, saute à la corde, sautille au ping-pong.
  - Captures : CAPPRIS=3 met des détenus à table et au sport.
- Capitaines (3/12, demande ; vu sur la partie d'un testeur : 146 h de jeu, 3 capitaines sur 6, 10 001 points du lycée pour un 4e à 50 000) : leur prix double d'un bureau à l'autre au lieu d'être ×10 : 50, 100, 200, 400, 800, 1 600 points du lycée. CaptCost ; aide.
- Simulateur réglé sur deux vraies parties (3/12 ; la sienne et celle d'un testeur). Option -depart (repartir d'une vraie sauvegarde) ; le bot connaît enfin tous les lieux (TopRow : port, crêperie, parc, huilerie) ; -finir (ce qu'elle finit avant d'acheter le lieu suivant : 0,03 par défaut au lieu de 0,3 — elle achète le lieu suivant bien avant d'avoir tout fini).
  Repères de sa partie : 5,2 h de jeu → crèmerie ; 18,6 h → pâtisserie (12 lieux, ~50 000 €/s en jeu) ; 27,7 h → parc (13 lieux, ~170 000 €/s), en 9 jours, ~2,5 h de jeu par jour.
  Le bot, reparti de sa sauvegarde à 5,2 h, 9 jours au même rythme : crêperie (11e lieu) à 26,8 h, ~13 000 à 16 000 €/s. Il reste environ deux lieux derrière elle : il joue toujours à la ferme (achats à distance), ne livre pas les commandes, n'aide pas les caissières. Dans les lieux qu'ils ont tous les deux, ses achats (employés, drones, points) sont proches des siens.
  Testeur : 146 h de jeu, tout acheté (sauf 3 capitaines, trop chers : corrigé), 41 milliards et 106 000 points du primaire non dépensés : il manque des dépenses de fin de partie.
- Port, la nori à la place des crabes (4/12, demande). Le bassin à crabes devient le bassin à algues (même place, même prix ; son ID reste « crabes » : les parties en cours gardent bassin, cases, panier) : la drague ramasse des algues fraîches (AlgueFraiche, nouveau produit en fin de liste, qui ne se vend pas). Le séchoir à algues (machine, dans la criée sous l'étal de la nori ; s'achète à part, après le bassin, pas offert aux parties en cours) en fait de la nori (Nori : au rang de l'ancien Crabe ; 250 €), vendue à l'étal et au supermarché (poissonnerie). L'étal de la nori s'ouvre avec le séchoir. Prix : 620 000 € avant coefficient (796 000 €) ; extension["port"] monte d'autant, les autres prix ne bougent pas (TestPaliers). Un ouvrier du port de plus (18 : un par machine). Badge « Que de Nori ! » (200 feuilles) à la place de « Pince-mi, pince-moi » (« Maki maison » est gardé pour le futur restaurant japonais). Dessins : feuille de nori, algues fraîches. Test TestNori.
- La pizzeria, étape 1 (4/12, demande ; 16e lieu, après l'huilerie). Bâtie comme la crêperie : la structure Creperie prend une configuration (restoCfg : recettes, plat de base, plats principaux, desserts, frigos ; crepCfg / pizzaCfg) et setupResto sert aux deux. Cuisine : le pizzaïolo fait de la pâte sans arrêt (farine, huile d'olive), un chef par pizza garnit sur commande (crème-saumon, poulet-ananas avec les cuisses de poulet, 3 fromages, œuf-olives-tomate, jambon-fromage, magret-figues-noix), les commis portent ingrédients et pizzas. Salle : une pizza et un dessert par client, pas de boisson ; les desserts viennent de la pâtisserie par camion (DockMultFor : 1 gâteau = 8 parts au frigo ; une part coûte 3 × le prix d'une part à la pâtisserie), dans 7 frigos où se servent les serveurs (qui attendent à gauche de la salle : les frigos occupent le devant du comptoir). Fournisseurs : ferme (farine, tomates, œufs, figues : les figues sont à la ferme, pas à la ferme exotique), crèmerie, boucherie, port (saumon), ferme exotique (ananas, par bateau), huilerie, pâtisserie. Pas de gain hors ligne. Commande du parc : le food truck (redessiné en camion à pizzas, une pizza géante sur le toit) demande 10 pizzas de chaque sorte, même pas encore débloquées ; les chefs cuisinent pour elle (crepDemand). Badges (Mamma mia !, Toutes les pizzas, Brigade italienne, Première part, Bella tavola, Tre formaggi, Dolce vita), carte, bus, gains, aide, anglais. Coefficient 1507 (TestPaliers). Test TestPizzeria. À venir : le four (étape 2), les scooters (3), les points d'école et les commandes des autres lieux (4).
- Voleurs à la crêperie et à la pizzeria : ils raflent les pourboires laissés sur les tables (robTips, déjà en place ; vaut pour les deux restaurants). Ça n'enlève rien à l'argent du joueur.
- La pizzeria, étape 2 : le four (5/12, demande : « un seul four », sa taille s'achète). Les chefs posent des pizzas crues (6 nouveaux produits en fin de liste : CrueCremeSaumon… ; RawPizza / CookedPizza), les commis (ou le joueur) les enfournent à gauche du four (nouvelle sorte de station : Oven ; Buf compte crues et cuites, sauvegardé ; les crues recommencent leur cuisson au chargement), elles cuisent OvenTime (20 s), puis un commis emporte les cuites au comptoir (pickJob : le four comme source des étals). Capacité OvenCap : 4, +2 par niveau de « Four plus grand » (8 niveaux, case sous le four). crepDemand compte les crues et le four (un chef ne garnit pas une pizza déjà en route). Le four est la seule zone chaude de la pizzeria (hotIDs) ; un incendie lui fait perdre ses niveaux (assurance). Un 8e commis (un par poste, plus le four). Les badges comptent les pizzas cuites (le four appelle made). Dessin : dôme de briques, braises, cheminée qui fume, pizzas qui cuisent avec leur jauge ; pizzas crues à la pâte pâle. Compost descendu sous le four, commis au repos en bas à droite. Test TestPizzeria (le four sert, ne déborde pas, zone chaude).
- La pizzeria, étape 3 : les scooters (5/12, demande). Huit scooters (sim/scooter.go), achetés un par un sur le trottoir de part et d'autre de la porte (Unlock « scooter_i » ; 15 000 à 175 000 € avant coefficient ; extension["pizzeria"] = 2 200 000 / 1 631 000 : les autres prix ne bougent pas, coefficient 1 506,8 comme avant), chacun avec son livreur. Seul le livreur reçoit les commandes, par téléphone (une bulle : téléphone, pizzas à charger, chrono depuis l'appel), une seule à la fois : un appel 1 à 3 minutes après le retour (le premier aussi), 1 à 10 pizzas parmi celles que la pizzeria fait. Les serveurs les apportent du comptoir (tâche 4 : le scooter et les tables passent par ordre d'attente ; crepWalk sort par la porte), le joueur aussi (arrêté près du scooter). Chargé, il part : aller-retour 5 minutes (ScooterTrip, que les points d'école accéléreront), livraison à mi-chemin, payée entière jusqu'à 8 minutes après l'appel, rien à 20 minutes, linéaire entre les deux (ScooterPay). Les chefs cuisinent pour les scooters (crepDemand). Pas d'appel pendant un vol ou un incendie ; les scooters ne brûlent pas (dehors : outdoor, fire.go). Sauvegardés (PlaceSave.Scooters). Dessin : scooter rouge et son coffre à pizzas, livreur, départ et retour sur la route, « En livraison, retour dans m:ss ». Mesures : jusqu'à 6 tables et 2 scooters, chargement ~2 min 45, tout payé ; avec 20 tables et 8 scooters, la cuisine sature (les commis ne suivent pas : chefs et pizzaïolo attendent leurs ingrédients 75 % du temps, ~5 pizzas/min) : à revoir avec les points d'école (étape 4). Test TestScooters.
- La pizzeria, étape 4 (5/12) : points d'école (pizzaPointKinds) : primaire, les commis (marche, mains, charge), les serveurs (vitesse, tablette, nettoyage), le pizzaïolo (vitesse, rentabilité : pts_chef_nat_*), les chefs des pizzas (pts_chef_sal_* : speedOf les range tous en « sal » à la pizzeria), le four (pts_four_vit, +3 %/pt de cuisson) et les scooters (pts_scoot_vit, +3 %/pt : ScooterTrip) ; collège : réclame (clients, cadeaux), bonheur ; lycée : pourboires, comptables (aussi sur les livraisons), logistique, assurance incendie. Commandes spéciales selon les gens présents, une pizza par personne et par rang : commissariat (magret-figues-noix le commissaire, jambon-fromage les capitaines, 3 fromages les lieutenants, crème-saumon les voleurs en garde à vue), prison (crème-saumon les détenus, poulet-ananas le personnel, magret-figues-noix le directeur), caserne (magret-figues-noix le commandant, jambon-fromage les chargés de prévention, œuf-olives les pompiers). Badge « Pronto ! » : 100 livraisons en scooter (compteur Levels["pizzeria.livrees"]). Aide, README, anglais.
  Équilibrage (partie du testeur, la pizzeria tout achetée avec les mêmes points qu'à sa crêperie, four et scooters à 100) : ~217 000 €/s, contre 31 500 pour sa crêperie et 296 000 pour son supermarché ; prix 1,02 milliard : rentabilisée en ~1 h 20. Prix des pizzas gardés. Sans points, tout acheté, 20 tables et 8 scooters : la cuisine sature (chargement des scooters ~10 min) ; avec 100 points partout au primaire : ~4 min 30.
- Le salon de coiffure, étape 1 (5/12, demande longuement discutée ; 17e lieu, après la pizzeria). sim/salon.go, salon_draw.go. Quatre zones côte à côte (hommes, femmes, garçons, filles ; SalZones), chacune avec son décor (damier gris du barbier, marbre rose, bleu ciel à ballons, lilas à étoiles), sa salle d'attente (8 chaises), jusqu'à 5 bacs à shampoing et 5 postes de coiffure (achetés un par un, Unlock « bac_<zone>_k » / « poste_<zone>_k »), une caisse (offerte avec la zone) et ses coiffeurs polyvalents (Upgrade « ouvriers_<zone> », au plus bacs + postes + 1). Seule la zone des hommes est ouverte à l'achat du salon, vide ; les autres s'achètent (Unlock « zone_<zone> »), vides aussi. Les enfants viennent avec un parent qui les suit debout. Parking en bas (une partie par zone), zone du joueur en haut.
  Client : voiture → salle d'attente → bac (étapes de 30 s : mouiller, shampoing, rincer, démêler si cheveux longs, rincer, masser ; une étape sans son objet est sautée) → poste (discussion, gestes de la coupe, discussion) → caisse → voiture. Il veut une des 10 coupes de sa zone (bulle ; rouge si pas apprise : on fait la plus proche, par numéro, à égalité la plus simple). Réussie : +1 étoile pour la zone ; ratée : −1, et il va payer. Les étoiles (0 à 5, Levels « salon.etoiles_<zone> ») fixent les clients à la fois : 1, 2, 3, 5, 7, 10. Paiement à la caisse selon le niveau de la coupe (réussie ou non ; un shampoing seul rapporte un peu) ; pourboire au poste (seulement la coupe voulue et réussie ; le joueur le ramasse ; les voleurs aussi). Patience 3 min (salle d'attente, bac, poste, caisse) : il repart sans payer, sans toucher aux étoiles. Après la coupe, le poste est sale : un coiffeur le nettoie (le robot viendra à l'étape 3). Pas de gain hors ligne, pas d'incendie. Coefficient 1,201 × 10⁶ (TestPaliers) : les étagères et les robots sont déjà dans les prix (cachés), ils ne le feront pas bouger. 23 nouveaux produits (shampoing… paillettes) pour les étagères de l'étape 2. Sans objet (étape 1), la réussite est de 10 % : les étoiles retombent, c'est attendu. Avec 16 lieux sur la rangée du haut, une 5e voiture de police (prix du 16e lieu). Aide, README, anglais. Test TestSalon. À venir : étagères, objets et formations (étape 2), robots, points d'école, commande, badges (étape 3).
- Le salon de coiffure, étape 2 (5/12, demande) : étagères, objets, formations, réussite.
  Étagères : une par objet de la zone (les trois du shampoing, puis les outils des coupes : 10 à 12 selon la zone), achetées une par une dans n'importe quel ordre (leurs Unlock « etagere_<zone>_j » existaient déjà, cachés : le coefficient ne bouge pas). Deux rangées entre les postes et les bacs, avec un passage au milieu (en face de la 3e colonne) : la rangée du haut se sert depuis le couloir des postes, celle du bas depuis celui des bacs ; salRoute passe par ce passage entre ces deux couloirs (avant : toujours par l'allée de droite). L'objet apparaît tout seul (un toutes les 20 s, 6 au plus ; SalRefillT, point du lycée « Meilleurs fournisseurs », pts_fournisseur) ; stock sauvegardé (Station.Stock).
  Avant un shampoing ou une coupe, le coiffeur réserve les objets disponibles (SalZone.res : deux coiffeurs ne visent pas le même dernier objet), passe les prendre (w.fetch, dans l'ordre de la rangée), puis va au client ; l'action les use (salTake). Abandonnée (client parti, vol), ce qu'il porte retourne sur l'étagère (salDrop). Réussite : 10 % + 90 points partagés entre les objets de l'action (déjà en place à l'étape 1) ; un objet manquant saute son étape.
  Formations : 9 cases par zone (la première coupe est offerte), deux lignes de 5 au-dessus de la zone (SalCutSlot ; la ligne du haut commence par la plaque de la coupe offerte), payées en points : collège 30, 40 ; lycée 20, 30, 40 ; université 20, 30, 40, 50 (SalCutPts ; Upgrade « coupe_<zone>_n », Pts). Au-dessus de chaque case, les objets de la coupe ; une coupe apprise devient une plaque aux couleurs de la zone. Pour leur faire de la place : enseigne de la zone et zone du joueur remontées (SalSignY −680, cour à −1150).
  23 dessins d'objets (salon_items_draw.go), étagères en bois à deux rayons. Mesure (TestSalonObjets : 2 bacs, 2 postes, 5 étagères, 2 coupes) : 5 étoiles en 20 minutes ; sans objet, toujours 0 à 1 (TestSalon). Aide, anglais.
- Le salon de coiffure, étape 3 (5/12, demande ; commande : « les deux, en alternance »).
  Robots de nettoyage : un par zone (Unlock « robot_<zone> », visible dès le premier poste ; il existait déjà, caché : le coefficient ne bouge pas), base de recharge à droite des postes (SalRobotDock). Il roule sous les chaises jusqu'au poste sale le plus proche, le nettoie (20 s), revient ; les coiffeurs ne nettoient plus (salPick le sautait déjà). Point du primaire « Robots de nettoyage » (pts_robot_vit, +1 %/pt : vitesse et nettoyage). Dessin : robot rond, brosses qui tournent, voyant.
  Commandes, chacune son tour (Levels « salon.commande_alt ») : la photo de classe (l'école achetée et une zone d'enfants ouverte : 3 à 5 élèves par zone d'enfants, chacun une coupe au hasard, même pas apprise ; cadeau et pénalité de l'école) et le mariage (le marié : rasage à l'ancienne, 2 ou 3 témoins ; si la zone des femmes est ouverte, la mariée : chignon de mariée, 2 ou 3 demoiselles d'honneur ; cadeau « ventes », ratée : −1 étoile dans chaque zone). Une ligne de commande peut maintenant être une coupe (OrderLine.Coupe = 1 + zone×10 + coupe, omitempty : les sauvegardes ne changent pas) ; ses clients arrivent un par un en plus des autres (4 à la fois au plus, s'il reste une chaise), bulle dorée et cadeau ; chacun compte s'il a la coupe voulue, réussie. Durée : 10 min + 2 min 30 par client. Caisse des commandes dans la zone du joueur (son tableau montre les coupes : des ciseaux aux couleurs de la zone). Point du collège « Réclame : Cadeaux » (pts_cadeaux, comme la crêperie).
  Au passage : placeTo ne connaissait pas la crêperie, la pizzeria, l'huilerie ni le parc (« ventes ×2 à la ferme » pour un cadeau de la pizzeria) : corrigé. Au salon, le vestiaire, le kiosque et les commandes de la zone du joueur sont maintenant dessinés (drawSalonStation les avalait).
  Badges : Coup de peigne, Tout le salon, Coiffeurs au complet, Premier client, Bonne adresse, Salon étoilé (5 étoiles dans toutes les zones ouvertes), Toutes les coupes (40), Souriez ! (une photo de classe), Vive les mariés ! (un mariage).
  Équilibrage : tout acheté, 5 étoiles partout, sans points : ~9 000 €/s ; avec 100 points : ~26 000 €/s, pour un lieu à 2 milliards (la pizzeria : ~217 000 €/s pour 1 milliard). Prix des coupes et des shampoings ×15 (SalCutPrice 600 000, SalShampooPrice 150 000) : ~155 000 €/s sans points, ~400 000 €/s avec 100 points (pourboires compris) : le prix du salon est rendu en ~1 h 25. Tests TestSalonRobotCommande. Aide, README, anglais.

## Retours : huilerie, chefs et commandes, commissariat, pizzeria — 5 décembre

- Huilerie : le kiosque à journaux (historique) cachait le prix de la case « Réserves + » juste au-dessus : il descend de 70 (huilerie seulement).
- Chefs de la crêperie et de la pizzeria : oui, ils cuisinent pour les commandes spéciales (crepDemand compte g.Order.Need pour une commande de ce lieu), en plus des tables et des scooters.
- Commissariat, onglet Vidéosurveillance : à gauche, un menu déroulant (vidOpen) montre le bureau choisi et son lieu ; la liste des bureaux s'ouvre par-dessus (un clic ailleurs la referme), et la fiche du bureau (chance d'arrêter, techniciens) a toute la place. À droite, l'espacement des lieux s'adapte à leur nombre : « voiture n° », « bureau n° » ne chevauchent plus le bouton suivant. Capture : CAPPOL=2 photographie aussi le menu ouvert.
- Pizzeria (et crêperie) : le joueur peut maintenant poser un plat sur le comptoir côté salle aussi, et y prendre ce que veulent un scooter ou une commande. Bulle d'aide quand il porte une pizza : crue → au four ; voulue par un scooter → s'arrêter à côté de lui ; sinon → le comptoir ou une table (pizzaCarryHint).

## La fleuriste des commandes devient la jardinière — 5 décembre

- Parmi les gens qui passent commande, « la fleuriste » troublait le joueur d'essai (un futur lieu s'appellera ainsi) : elle devient « la jardinière » (the gardener), même cadeau (embellissement fleuri). Une commande de « la fleuriste » déjà en cours dans une sauvegarde garde son cadeau.

## Le zoo, étape 1 : terrain, enclos, animaux, auges, soigneurs, entrepôt — 5 décembre

- Le zoo (après le salon sur la carte, sim/zoo.go, zoo_draw.go) : 14 enclos dans 7 milieux (savane, prairie, montagne, désert, grand froid, Amazonie, bassins dauphins et orques), autour d'un anneau d'allées ; au centre, l'esplanade de la future aire de restauration (étape 2). Chaque enclos s'achète (400 000 × 1,42 par enclos) et arrive avec un couple de sa première espèce et une auge pleine.
- Animaux : achetés un par un (10 par espèce, bébés compris, +25 % par animal présent), du sexe qui manque (à égalité : l'inverse du dernier arrivé). Un repas par minute à une auge libre (un animal à la fois) ; bébé adulte après 10 repas ; jauge de joie pleine après 50 repas : deux adultes joyeux de sexe opposé qui se croisent font un bébé (jauges à zéro). Vie : 4 h ; repas manqué (toutes les auges vides) : −5 min de vie. Pause hors ligne.
- Nourriture : foin (quai « → zoo » de la ferme), carcasses de bœuf (élevage), sardines (port). Trois palettes à l'entrepôt (foin, viande, sardines) : une carcasse livrée donne aussitôt 50 morceaux sur la palette de viande, comme au supermarché, sans que le joueur le voie (son idée : pas de palette de carcasses ni de découpe). Auges : 1 à 20 par enclos ; soigneurs : jusqu'à 20, jamais plus que d'auges, en voiturette électrique par les allées (zooRoute) jusqu'à l'entrepôt. Le joueur roule en voiturette de golf et peut remplir les auges lui-même.
- Pas de commandes au zoo (il en passera ailleurs, étape 3), pas d'incendie (« un zoo, ça ne brûle pas »), et les voleurs viendront avec ses caisses (étape 2). Nouvel objet ViandeZoo ajouté en fin de liste (sauvegardes intactes) ; PlaceSave.Zoo optionnel.
- TestPaliers : coefficient provisoire du zoo 76,73 (il changera avec les bâtiments uniques de l'étape 3). Tests TestZooEnclos, TestZooRoute. Aide, anglais. Capture : CAPZOO=1 (avec CAPN=2 CAPDT=20) ouvre tout le zoo.

## Le zoo, étape 2 : visiteurs, caisses, autocars, zones de restauration — 5 décembre

- Ses réponses : les visiteurs viennent en voiture, comme au parc (parking sous la route, « Parking +10 » sur la place de l'entrée), plus les autocars (3 aires, à gauche du parking). Le zoo s'élargit (ZooW 19 200 : zoom arrière jusqu'à 0,2 comme au parc) pour deux zones de restauration, à gauche et à droite, entre le grand tour et les enclos du milieu ; les enclos du milieu ont maintenant leur allée en haut (1re rangée) ou en bas (2e). Le centre reste libre (les bâtiments uniques de l'étape 3).
- Visiteurs (zoo_visit.go, type Visitor du parc + ZooVis) : autant que d'animaux (+10 par bâtiment unique, étape 3). Caisses : une au départ, 10 au plus (caissière, ou le joueur derrière la cabine ; il aide une caissière). Entrée : 50 000 × (1 + 0,3 par enclos de plus) × (1 + 0,06 par espèce de plus) × (1 + animaux/80). Le visiteur note les animaux présents, va voir le plus proche (sur l'allée, devant la clôture, 1,6 s), puis le suivant ; mort entre-temps : rayé. Il repart quand il a tout vu.
- Tous les 10 animaux : la zone de restauration la plus proche qui a quelque chose, un stand au hasard, un article payé tout de suite (50 000 × 0,5 × √(prix du produit/30)), puis une place libre à une table de pique-nique (10 tables de 4 par zone, achetées une à une) ; sans place, il mange debout (« … ») et saute les 5 animaux les plus proches.
- Stands : un par produit, 7 par zone, jamais le même des deux côtés : à gauche baguette, baguette de maïs, brioche, croissant, lait, café, jus de pomme ; à droite pain de mie, pain blé-maïs, pain au chocolat, laits de chèvre et de brebis, thé, jus de raisin. Achetés un à un (l'ordre alterne gauche, droite). Chacun a sa palette devant la réserve de sa zone (les camions livrent : quais « → zoo » de la boulangerie et de la ferme exotique, nouveaux ; ferme et domaine, déjà là) et son employé, acheté à part (polo vert, tablier) : il porte 10 articles de la palette au stand. Le joueur peut aussi remplir les stands.
- Les voleurs visent les caisses ouvertes du zoo (dès qu'il a des visiteurs) ; pas d'incendie. Le zoo ne passe plus par l'étape générique des lieux (place.go : return après stepZoo ; avant, le joueur interagissait deux fois et des clients de boutique auraient pu apparaître avec le parking).
- Équilibrage provisoire (TestDbg, supprimé) : zoo complet (308 animaux, tout acheté, stocks pleins) ≈ 320 000 €/s ; un visiteur y reste ~70 min. Coefficient TestPaliers provisoire : 57,79. Tests TestZooVisiteurs. Aide, anglais. Capture : CAPZOO=1 ajoute caisses, stands, tables et 160 visiteurs.
- À confirmer avec elle : les stands des coins (crêpes, pizzas, glaces, pâtisseries ?) remplis par les commandes du zoo, pour l'étape 3.

- Zoo : tables de pique-nique redessinées d'après son modèle (vue de dessus, planches de bois clair, un banc de
  2 planches de chaque côté, plateau de 5 planches, pieds visibles entre les planches) ; les visiteurs s'assoient sur
  les bancs. Décidé pour l'étape 3 : les stands des coins ont toujours à manger (sans livraison) ; la commande
  particulière du zoo (crêperie, pizzeria…) livrée fait venir un car, ratée → le stand correspondant fermé 5 min.

## Le zoo, étape 3 : stands des coins, bâtiments uniques, commandes, école, badges — 5 décembre

- Stands des coins (sim/zoo_extra.go) : crêpes et pizzas en haut, glaces et pâtisseries en bas, dans les vides entre les enclos. Ils ont toujours à manger (sa réponse : pas de livraison). Un visiteur qui a faim va au stand du coin s'il est plus près que la zone de restauration ; il achète (prix × 1,5) et repart en mangeant, sans s'asseoir. Achat : 1,5 M × 1,6 par stand.
- Douze bâtiments uniques au centre (grotte, insectarium, fossiles, volière, tortues, requins, vivarium, papillons, pandas, nocturama, ferme, otaries), achetés dans l'ordre (1,2 M × 1,32 chacun) ; chacun amène 10 visiteurs de plus, qui y entrent (on ne les voit plus) et le rayent de leur liste.
- Commandes du zoo : foin, bœuf, sardines (nourriture des animaux), produits des zones de restauration, et produits des stands des coins (crêperie, pizzeria, glacier, pâtisserie). Livrée : un car de visiteurs (deux en express) ou +25 de joie pour les animaux de ce régime. Ratée : un stand fermé 5 min (« Fermé » + compte à rebours) ; pour la nourriture des animaux, j'ai choisi −10 de joie (aucun stand ne correspond). La ferme d'élevage a reçu une boîte de commandes (elle n'en avait pas).
- Points d'école du zoo : « Faim apaisée » par enclos, « Sélection génétique » (pts_soin_rent : un repas sur x ne vide pas l'auge), marché, portions, voiturettes, soute, caisses, stands, visiteurs, comptable. Les cartes passent sur 4 colonnes au-delà de 12 points ; la phrase « fabrications gratuites » ne s'affiche plus que pour les points « _rent » (ça corrige aussi la carte de l'assurance).
- Badges : Bienvenue au zoo… Zoo étoilé, Heureux événement, L'arche de Noé (100 animaux), L'âge de glace, Les douze merveilles, Sur le pouce (1000 ventes aux coins), Garde-manger (10 commandes).
- Équilibrage : zoo complet ≈ 1,07 M €/s (amorti en ~64 min), bâtiments ≈ 35 % de ce qu'on débloque. Coefficient TestPaliers : 34,47. Test TestZooEtape3. README, aide, anglais.

## École : les enfants suivent le temps de formation — 5 décembre

- Sa primaire restait à moitié vide (formation 38 s, souvent ÷2). SchoolPace = 120 × (1 + boost) / temps de formation, entre 1 et 5 : la marche des enfants, l'accueil et l'arrivée des suivants vont d'autant plus vite. Remplissage mesuré : 68 % → 92 %.

## Restaurants : tables et clients vus de dessus — 5 décembre

- D'après ses images : à la crêperie, tables rondes (2 places) ou ovales (4) en bois, chaises crème au dossier arrondi ; à la pizzeria, tables carrées ou rectangulaires à nappe à carreaux rouges, chaises bleu ardoise (drawDiningSet, drawDiningChair). Même place qu'avant.
- Les clients attablés sont dessinés vus de dessus, comme sur son image : épaules, tête (cheveux, un peu de visage côté table), bras posés sur la table (drawSeatedTop, world.go). Pareil aux tables de pique-nique du zoo, avec le plat devant chacun (Visitor.ZooAtTable).
- Prison (demande, « de la même manière ») : tables de la cantine et du parloir en acier vues de dessus, tabourets
  ronds fixés au sol (reliés à la table par leur barre) ; les détenus attablés sont vus de dessus, leur plateau devant
  eux ; au parloir, le détenu et ses deux visiteurs sont assis face à face (drawPrisTable, drawPrisFamilyTable).
  Capture : CAPPRIS=3 met aussi un détenu au parloir.

## La prison : salle de sport, salle de travail, cours — 5 décembre

- Salle de sport vue de dessus, d'après son plan de salle : tapis de course (le tapis défile sous le coureur), vélo
  d'appartement (il pédale, les mains au guidon), banc de développé couché (allongé, les coudes qui plient), râtelier
  d'haltères, sac de frappe (gants rouges), bout de terrain de basket, table de ping-pong (la balle passe de l'un à
  l'autre), tapis de corde à sauter. La corde à sauter seule reste vue de face : vue de dessus, on croyait à du yoga.
  drawTopFigure (world.go) : quelqu'un vu de dessus, mains et pieds où l'on veut (drawSeatedTop s'en sert).
- Plus aéré (sa demande : « les prisonniers se marchent dessus ») : salle de sport 760 → 1 280 de large, salle de
  travail 640 → 1 100 ; établis plus larges, chacun avec son outil (marteau, scie, perceuse, pince, tournevis, clé à
  molette, étau, scie circulaire, mètre ruban, pinceau et pot de peinture), panneau perforé au fond ; le détenu y
  travaille vu de dessus.
- Prison élargie à l'horizontale pour les cours (PrisYardW 760, PrisYard) : sol de gravier, une allée de promenade
  autour d'un arbre dans son massif fleuri, quatre bancs tournés vers lui, massifs de fleurs et plantes en pot aux
  coins, petits pots près des bancs. Les pièces du bas se répartissent sur toute la largeur (PrisRoomGap calculé).
  Rien n'est sauvegardé en position : les sauvegardes se chargent sans souci.
- Sa règle : un détenu qui n'a plus rien de libre pour ses besoins garde sa pénalité (+10, le besoin est perdu), mais
  au lieu d'attendre dans sa cellule il va se promener dans la cour de son quartier (NeedCour), en faisant le tour de
  l'arbre. « La cour n'est pas un besoin » : la promenade elle-même ne rapporte ni ne coûte rien. TestPrison mis à
  jour. Capture : CAPPRIS=3 montre aussi travail et promenade.

## Bureaux vus de dessus, douches de la prison — 6 décembre

- D'après ses images (bureaux vus de dessus) : office_draw.go dessine tous les bureaux de la même façon (drawOffice) :
  plateau de bois, fauteuil à roulettes (piétement à 5 branches, dossier, accoudoirs), écran(s), clavier, souris, et
  ce qui va avec chaque métier. La personne est assise, vue de dessus, les mains sur le clavier (l'une passe parfois à
  la souris), comme aux restaurants. Commissaire : dossiers, téléphone, café, plante, pot à crayons, plaque à son nom,
  deux fauteuils de visiteurs. Capitaines : trois écrans de vidéosurveillance (même couleur qu'avant : vert quand il
  surveille, éclairs), café, carnet. Directeur de la prison : écran, porte-documents, café, plante, téléphone, plaque,
  deux visiteurs. Psy : carnet (elle écrit), plante, café, boîte de mouchoirs ; assistant social : écran, papiers,
  téléphone. Le détenu qui les voit est assis en face d'eux (fauteuil des visiteurs). Commandant des pompiers : son
  casque rouge sur le bureau, papiers, téléphone, café, deux visiteurs. Prévention : écran, téléphone, porte-documents,
  imprimante, café.
- Douches de la prison, d'après son image : sol en damier, au fond la douche (petit carrelage, caniveau, pommeau),
  une paroi vitrée, le lavabo et son miroir contre le mur ; le détenu qui se lave est sous le pommeau, les gouttes
  tombent autour de lui. Capture : CAPPRIS=3 met aussi des détenus à la douche, chez la psy et l'assistant social.
- Bras des gens vus de dessus (sa remarque : « on dirait qu'ils viennent de leur estomac ») : ils partent du bord des
  épaules et plient au coude, tourné vers l'extérieur (drawTopFigure) — bureaux, restaurants, zoo, prison.
- Bureaux : les bras étaient croisés (main droite à gauche) ; décroisés (sa remarque). Dans drawTopFigure, hs[0] est
  la main du côté −n : pour quelqu'un tourné vers le bas, c'est la droite de l'écran.
- Cases d'achat de la psy et de l'assistant social descendues en bas de leur pièce (prisLowSpot) : le nouveau bureau
  les cachait.
- Sa règle : « personne ne tourne le dos à une porte ». Les bureaux de la rangée du bas (capitaines, chargés de
  prévention), dont la porte donne sur le couloir au-dessus, sont retournés (officeDesk.up) : la personne s'assoit
  en bas, face à la porte, l'écran au fond, le clavier devant elle.
- Touches R et G : elles ouvrent les améliorations de la prison de partout (sa demande ; avant, elles y emmenaient).
  J reste l'historique. Sans directeur : « Il faut d'abord un directeur à la prison. »

## Prison : la psy et l'assistant social moins chers — 6 décembre

- Sa remarque : à 4 min le point d'université, 1 000 points demandaient 67 h chacun. Son choix : 200 points
  d'université chacun (environ 13 h 30). Aide, textes et anglais mis à jour.

## Le centre aquatique, étape 1 — 6 décembre

- 18e lieu, après le zoo (coefficient des paliers 42,83). Un grand bâtiment carrelé, le hall au milieu en bas (accueil,
  vestiaires, casiers), le parking de 200 places et l'aire des cars en dessous, le « dehors » au soleil à droite.
- 13 zones, toutes achetables dès le départ (il faut l'accueil et une cabine de vestiaire pour que quelqu'un entre) :
  fosse de plongée (5 moniteurs), plongeoir (1 à 10 m, une place de plus par niveau), grand bassin (5 voies de 2 nageurs,
  un dans chaque sens), toboggan intérieur (1/3/5/7/10 places), parcours gonflable (5 éléments de 2), petit bassin
  (10 jeux, enfants seuls), sauna et hammam (2 cabines de 5), jacuzzi (2 bassins de 5), salon de massage (10 cabines,
  un masseur chacune), toboggan extérieur (5 glissades de 2), bassin extérieur (1 à 10 places), transats (10).
  Les bassins avec maître nageur restent fermés sans lui (« Fermé » en rouge).
- Visiteurs : 1/3 d'enfants (petits avec brassards, ados sans), qui marchent seuls. Chacun tire 10 activités au hasard
  parmi les zones ouvertes permises à son âge, les groupe par zone, va à la plus proche qui a de la place (sinon la
  moins attendue), et repart après. Une cabine de vestiaire par personne ; des casiers pour tous. Jamais plus de
  visiteurs que de places (somme des capacités) : la sécurité d'abord, pas de point d'école qui en ajoute.
- Entrée payée à l'accueil (hôtesse, ou le joueur derrière le comptoir ; le joueur à côté d'elle l'aide, ×2) : elle
  monte avec le nombre de zones ouvertes (+30 % par zone), les enfants paient moitié. Tout acheté : ~2 M€/s.
- Lieu calme : pas de marchandise, ni vol, ni incendie, ni réputation, pas de gains hors ligne (comme le parc, le zoo).
  Points d'école : « Accueil » (primaire) et comptables. La police n'y ouvre pas de bureau (watchedN).
- Dessins sobres : maillots une pièce pour les femmes et les filles, shorts de bain pour les hommes.
- À suivre : étape 2 (pannes et réparateurs), étape 3 (cars de l'école, des pompiers, de la police, des surveillants ;
  badges, aide, README).

## Le centre aquatique, étape 2 : pannes et réparateurs — 6 décembre

- Une zone ouverte où il y a du monde tombe en panne au hasard (en moyenne après 45 minutes d'utilisation). Elle
  ferme aussitôt : ceux qui y sont vont à leur activité suivante, la file se disperse, plus personne ne la choisit,
  et le prix d'entrée baisse (il dépend du nombre de zones ouvertes). Panneau orange « En panne » avec la barre
  d'avancement de la réparation ; un message dans le journal (avec « Embauche un réparateur » s'il n'y en a aucun).
- Réparateurs (5 au plus, achetés un par un dans le local du personnel, à gauche du sauna : établi, panneau
  d'outils, casiers) : chacun part vers la panne libre la plus proche par le couloir, la répare (10 minutes), enchaîne
  sur une autre panne s'il y en a, sinon rentre au local. Sans réparateur, la zone reste fermée.
- Le joueur ne répare pas, mais s'il se tient à côté d'un réparateur au travail, ça va deux fois plus vite
  (comme la caissière). Point d'école primaire « Réparations » : +1 % de vitesse par point.
- Sauvegarde : PlaceSave.Aqua (omitempty) garde les pannes en cours et leur avancement ; une partie sans ce champ
  se charge sans panne.
- Tout acheté, sur 3 h : une cinquantaine de pannes (avec l'ancien rythme de 30 min), presque toutes réparées ;
  ~1,8 M€/s au lieu de 2,1.

## Le centre aquatique, étape 3 : cars, badges, aide — 6 décembre

- Les cars : le centre aquatique entre dans la loterie des événements (jamais de vol ni d'incendie) avec un seul
  événement, un car de 20 nageurs (eventGroup.act : un événement sans commande). Il vient de l'école (20 élèves,
  dont un tiers d'ados, et deux professeurs dans l'eau pour le dessin, qui ne prennent pas de place), de la caserne
  (pompiers), du commissariat (policiers) ou de la prison (surveillants), seulement si ce lieu est acheté. Pas de
  car si le grand bassin est fermé ou en panne, sans vestiaire, ou si les trois aires de cars sont prises.
- Les nageurs des cars : grand bassin seul (4 longueurs chacun), devant les autres dans la file, hors du maximum,
  et ils paient l'entrée (les élèves moitié prix). Avant de se changer, chacun porte sa tenue (bleu marine pour les
  pompiers, chemise bleu clair pour les policiers, gris pour les surveillants). À pied, ils longent l'aire des cars
  sans traverser le parking.
- Badges : Plouf !, Tout le centre aquatique, Personnel au complet (hôtesse, maîtres nageurs, masseurs, moniteurs,
  réparateurs), Bonne adresse (1 000 baigneurs), Le grand bleu (100 plongées), Sortie scolaire (un car de l'école),
  Tous à l'eau (les quatre cars). Pas de badge d'étoiles : pas de réputation. Compteurs gardés dans Levels
  (aqua.plongees, aqua.car_1…4, aqua.reparations) pour survivre à la sauvegarde.
- Aide du lieu (place_help.go), README (FR et EN), anglais.
- Équilibrage : le bot ne joue pas les lieux après le parc ; d'après les tests, tout acheté ≈ 1,8 à 2 M€/s
  (pannes comprises), environ le double du zoo ; un car rapporte 20 entrées en plus.
- Sa question : « Chaque zone indique-t-elle son nom ? » — non, seulement avant l'achat. Une plaque blanche bordée de
  bleu porte maintenant le nom de chaque zone achetée (aqNamePlate) : sur le mur du couloir, à droite de sa porte ;
  dehors, à côté de l'entrée (bassin extérieur, transats) ou en bas à droite (toboggan extérieur).
- D'après ses deux images (un parc aquatique vu de dessus, un catalogue de formes de piscines), elle a choisi les
  quatre idées proposées (aqua_pool_draw.go) :
  - reflets : au fond de chaque bassin, un réseau de lignes blanches ondulées qui bouge lentement (aqCaustics) ;
  - margelles de dalles claires avec leurs joints, échelles chromées ;
  - formes : plongeoir en arche, petit bassin en « 8 » couché (ses 10 jeux en deux cercles de 5 : AqPetitPool,
    AqPetitCircles, AqPetitToy), jacuzzis octogonaux, bassin extérieur en lagon aux bords qui ondulent (il garde
    ses agrandissements) ; le grand bassin reste rectangulaire (ses couloirs) ;
  - dehors : dallage gris aux bords courbes autour du lagon, palmiers, bouées et ballons qui dérivent, toboggans
    extérieurs plus larges aux couleurs pastel (rose, jaune, menthe, lilas, pêche) avec leurs bandes claires.
- Sauna d'après sa photo (aqSaunaRoom) : plancher de lames claires, murs en rondins, banc court en haut (seau et
  louche, serviette pliée), deux gradins à lattes à droite, poêle à pierres en bas à gauche, porte vitrée. Les
  places (AqSaunaSeat, sauna seulement) : deux sur le banc du haut, trois sur les gradins.
- Jacuzzi d'après sa deuxième photo (aqSpa ; la première, une baignoire pour deux, convenait moins à 5 places) :
  spa carré aux coins arrondis, rebord gris clair, appuie-tête gris dans les quatre coins et au milieu à gauche,
  sièges moulés autour d'un puits octogonal plus foncé, écume blanche qui tourbillonne, panneau de commande à droite.
  Places : AqJacuzziSeat (les quatre coins, puis le milieu du côté gauche).

### Centre aquatique : matelas flottant et toboggan intérieur (d'après ses photos)
- Bassin extérieur : la bouée jaune est remplacée par un matelas gonflable orange (boudins, oreiller, reflets) qui
  tourne lentement ; la bouée rose et le ballon restent.
- Toboggan intérieur : tube rouge à anneaux de jonction (reflet sur un côté), posé sur une charpente bleue (six pieds
  autour d'un pilier au centre de la spirale, AqToboInHub) ; la tour devient une plateforme d'acier bleu avec sa croix
  de renfort, marches en métal, hauteur sur une plaque.

### Centre aquatique : des bassins qui ne se ressemblent pas tous (ses images)
- aqPool + aqLook (aqua_pool_draw.go) : chaque bassin a sa margelle (dalles grises, carrelage blanc, pierres de
  couleurs mêlées aqStones, galets aqPebbles) et son fond (rien, carrelé aqFloorTiles, mosaïque de bleus aqMosaic).
- Grand bassin olympique : carrelage blanc, fond carrelé, lignes sombres en T au fond, lignes d'eau rouges aux
  bouts et bleu-blanc au milieu, plots de départ rouges numérotés.
- Plongeoir : dalles + fond carrelé ; toboggan intérieur et petit bassin : pierres + mosaïque ; parcours gonflable :
  carrelage + mosaïque ; toboggan extérieur : carrelage + mosaïque sur un dallage beige ; lagon : galets.
- Dehors : plantes tropicales fleuries et rochers aux coins du lagon (aqLagoonDecor), terrasse en bois sous les
  transats (aqDeck), parasols ronds rouge et blanc à huit pans.

### Centre aquatique : le parcours gonflable d'après ses photos
- Elle a envoyé des photos de parcours gonflables « pour qu'ils soient plus réalistes et différents les uns des
  autres ». aqInflatables (aqua_pool_draw.go) : cinq éléments, chacun le style d'une photo, reliés en haut et en bas
  par des passerelles bleues et vertes :
  1. l'échelle (deux tubes verts, rouleaux rayés bleu/jaune et blanc, mur d'escalade jaune, tapis jaune en U) ;
  2. les arches jaunes sur tapis vert, coussins bleus à bande jaune aux bouts ;
  3. deux trampolines carrés (cadre jaune, toile) reliés par une poutre verte ;
  4. l'arc-en-ciel (boudin rose, anneaux colorés, piliers, gros rouleau) ;
  5. rouge, blanc et bleu (passerelle blanche à joints rouges, boules, tunnel, trampoline rond).
- Une guirlande de fanions bleus, blancs et jaunes au-dessus du bassin.

### Centre aquatique : toboggan arc-en-ciel, parcours gonflables indépendants
- Toboggan extérieur (sa photo) : jusqu'à cinq glissades droites, côte à côte (rouge, orange, jaune, vert, bleu),
  séparées par des murets blancs, avec leurs bosses ; une voie s'ouvre à chaque achat « Glissade » (inchangé). Tour
  de départ avec toit et drapeaux, un escalier de chaque côté (AqToboOutStairX) ; bassin de réception raccourci.
- Parcours gonflables : plus de passerelles entre eux, « ils sont indépendants les uns des autres ».
- aqEnter : on prend au hasard une des voies les moins pleines (avant : toujours la première en cas d'égalité) ;
  vaut pour toutes les zones.

### Bureaux : claviers et souris dans le bon sens
- deskKeyboard / deskMouse (office_draw.go) prennent le côté de la personne (en haut du bureau, ou en bas pour les
  bureaux retournés de la rangée du bas) : la barre d'espace est tournée vers elle, la séparation des boutons de la
  souris est à l'opposé. Vaut pour tous les bureaux (commissariat, prison, caserne).

### Incendie : les drones, la vitrine et l'entrepôt comptent comme des éléments (signalé, 6/12)
- Sa pâtisserie a brûlé avec « 15 éléments sur 15 sauvés », et pourtant plus de drones : seuls la caissière, les
  employés et les objets achetés étaient comptés ; les autres cases (drones, vitrine, entrepôt) et les niveaux des
  machines de départ brûlaient toujours.
- Choix (avec elle) : les compter. fireElems : la caissière, les employés (un élément par personne), puis du plus
  cher au moins cher les objets et les autres cases : les drones d'un étal (« 2 drones au même étal : sauver
  l'élément, c'est sauver les deux »), la vitrine, l'entrepôt, le niveau d'une machine de départ font chacun UN
  élément, sauvé avec tous ses niveaux (fireElem.all). « 7 drones, la vitrine et l'entrepôt : 9 éléments de plus ».
- FireElemsMax suit (le plafond des améliorations des camions, TruckLvlMax, monte avec : 60 éléments au plus, à la
  crêperie, soit 11 améliorations par camion). Tout sauvé : rien n'est perdu, seules les marchandises brûlent.
- L'ordre (« selon ce que le joueur a amélioré, l'ordre change ») : chaque élément vaut ce qu'il a coûté avec ses
  niveaux (Game.spent) : une machine, son prix plus ses niveaux et son stock agrandi ; la vitrine, ses niveaux ; les
  drones d'un étal, leurs prix. Les humains d'abord, puis du plus cher au moins cher. Test TestIncendieOrdre.
- Aide et menu de la caserne mis à jour (FR/EN). Test TestIncendieToutSauve.

### Prison : les détenus dorment (question : « je ne les vois jamais dormir »)
- Le besoin « Dormir » se remplit dans sa cellule, mais il y restait debout. drawSleeper (prison_draw.go) : couché
  dans son lit (même place que dans drawCellFurniture), la tête sur l'oreiller, la couverture qui se soulève (il
  respire), les bras dessus, des « Z » qui s'envolent vers le milieu de la cellule. Capture : CAPPRIS=3 (cellules 1 et 2).

### Pizzeria : les scooters roulent à droite (signalé)
- Au départ (vers la droite), le scooter prenait la voie du haut (RoadY+40, celle qui va vers la gauche) : il prend
  maintenant la voie du bas (RoadY+110, laneE des voitures). Au retour (vers la gauche), la voie du haut, inchangé.

### Ouvriers : une machine passe selon ce qu'elle fabrique (signalé : la distillerie de whisky manque de blé)
- pickJob classait les livraisons d'après le prix de ce qu'on porte : le blé (3 €) passait après les pommes de
  terre, les poires, les pommes et le jus de pomme : la distillerie de whisky (1 000 €, la plus chère) restait sans
  blé 61 % du temps (contre ~42 % pour les autres). Pour une machine, on prend maintenant le prix de ce qu'elle
  fabrique (le plus grand des deux). Mesure (5 ouvriers, 20 min, ventes illimitées) : whisky sans blé 20 % du temps,
  106 bouteilles au lieu de 52 ; le cidre (le moins cher) passe après ; le domaine rapporte ~20 % de plus. Vaut pour
  tous les lieux ; tests et bot d'équilibrage (3 h) inchangés.
- Garde à vue (6/12, demande) : un seul voleur par cellule (PolCellCap 1). Chaque voleur est désormais suivi seul
  (Custody : Cell, sa cellule fixe ; Asked, interrogé ; Ask, l'interrogatoire en cours). Un par un, dans l'ordre
  d'arrestation, il va au bureau du commissaire (par le couloir et le hall ; InterroPos), s'assoit devant lui, une
  bulle « bla bla » au-dessus de la tête (le commissaire répond par des « ? »), puis revient dans sa cellule
  (environ 2 minutes : InterroTalk 100 s + la marche). Sans commissaire, pas d'interrogatoire. Le fourgon de la prison
  n'emmène que les voleurs interrogés (takeCustody, Interrogated) ; les 30 minutes continuent : un voleur interrogé
  que la prison ne peut pas prendre est relâché au bout (jamais au milieu de son interrogatoire). Étiquette de la
  cellule : « encore 12:30 » et « interrogé ». Vieilles sauvegardes (groupes de 5 par cellule) : les groupes sont
  séparés au chargement (custodyRestore) ; ceux qui n'ont pas de cellule y entrent quand une se libère. Champs de
  GardeSave ajoutés (Cellule, Interroge, Interro), rien à migrer. Test TestGardeAVueUnParCellule ; capture CAPPOL=1.
- Prison (6/12, sa remarque : la psy débloquée, un seul détenu y est allé, les autres sont partis en promenade et ne
  l'ont jamais vue). La psy occupée et rien d'autre de libre, le détenu perdait son besoin le plus rare. Son choix :
  toujours +10 et la promenade dans la cour, mais le besoin n'est plus perdu : il le retente au tour suivant (askNeed).
  Aide et anglais mis à jour ; test TestPrisonPsyOccupee.

## Lot du 7 décembre : ferme, murs, exotique, salon, rhum

- Ferme : les points d'école primaire de vitesse sont séparés : « Champs » (pts_agro : maïs, blé, fleurs), « Serre »
  (pts_serre, les maraîchers) et « Verger » (pts_verger, les arboriculteurs) ; speedOf0. Une partie d'avant : la serre
  et le verger reçoivent autant de points que les champs (migr.agro3), ils ne perdent pas de vitesse.
- Murs franchissables par le joueur (crêperie, pizzeria, salon, école) : Station.Wall (nom « Mur ») ; le joueur passe
  au travers (moveFor / solidFor avec player) ; employés et clients passent toujours par les portes.
- Ferme exotique (sa correction : seul le citron accélère) : citronnier 14 → 9. Les champs de canne, de vanille et de
  cannelle gagnent deux rangées vers le haut (5 au lieu de 3 : canne 18 → 30 cases, vanille et cannelle 9 → 15) ; les
  nouvelles cases viennent après les anciennes dans Slots, les sauvegardes gardent leurs plants.
- Prison : les prisonniers étaient tous des femmes (lookFrom donne une femme sous 1013, et leurs numéros allaient de
  600 à 800 environ) ; prisonerLook et guardLook alternent maintenant hommes et femmes.
- Salon : 5 coiffeurs par zone au plus (SalStaffCap ; une sauvegarde qui en a plus est ramenée à 5 et l'argent des
  coiffeurs en trop rendu : salClampStaff). Les points primaire (marche, gestes, robot, bacs, postes) sont séparés par
  zone (clés pts_xxx_hommes…, une colonne par zone à l'école ; salSplitPts recopie les anciens points dans chaque
  zone, migr.salpts). Avec le robot, un coiffeur qui allait nettoyer laisse tomber (plus du tout de ménage).
- Le rhum (ses choix : la canne arrive en bateau de la ferme exotique ; le rhum a son étal au domaine, le sirop non) :
  - produits SiropCanne (140) et Rhum (1 050), au rayon « Boissons » du supermarché (DrinksSold) ; rhum dans
    DomaineSold (8 étals, espacés de 350 ; le compost poussé à droite) ;
  - ferme exotique : « Réserve de canne » (à droite du champ de canne, visible avec le domaine, 175 000 avant
    coefficient) que les ouvriers du sucre remplissent, son drone, et un quai du bateau vers le domaine ;
  - domaine (demande : au-dessus des autres) : la palette de canne en haut de la réserve, le pressoir à canne et
    l'alambic à rhum en haut de la distillerie (k = −2, −1) ; quais et réserves de jus remontés de 300 (DomTop −730) ;
    réserve « sirop de canne » à gauche des jus ; deux ouvriers de plus pour la distillerie ; l'alambic peut brûler.
  - prix : extension exotique et domaine (les anciens prix ne bougent pas, TestPaliers) ; badge « Rhum des îles ».
  - capture : CAPRHUM=1 (sim/shots_rhum.go).

## Lot du 7 décembre (suite) : portes du joueur, cartes des points d'école

- Le joueur traversant les murs, ses portes ne servent plus (demande : « elles enlaidissent la zone ») : au salon, le
  mur du haut de chaque zone est continu (plus de paillasson en haut) ; à la crêperie et à la pizzeria, plus de porte
  « Cuisine ↕ Salle » ni de porte à gauche vers la zone du joueur. Les portes des clients et de la terrasse restent ;
  celles de l'école aussi (élèves et professeurs y passent).
- Cartes des points d'école (demande : « je dois tout le temps chercher si j'accélère les gens, les drones ou les
  camions ») : chaque carte a une sorte (PointKind.Icon, pointIcon d'après la clé) : gens, cuisine, machine, plante,
  animal, drone, véhicule, bateau, caisse, clients, argent, commande, école. Un petit dessin blanc dans un rond de sa
  couleur, et une bande de la même couleur à gauche (points_icons.go). Les cartes sont rangées par sorte, dans cet
  ordre, partout (PointKinds : tri stable). Au salon (ses choix) : une colonne par zone, son nom au-dessus dans la
  couleur de son enseigne, le nom de la zone sur chaque carte aussi dans cette couleur. À essayer avec ses testeurs.

## Lot du 7 décembre (fin) : salles de pause, un peu de vie, camions de pompiers

- Demande : « apporter un peu de vie » au commissariat, à la caserne et à la prison. Ses choix : bâtiments allongés
  (une pièce au bout, rien de décalé à l'intérieur), salle de pause offerte, camions de pompiers redessinés d'après
  ses images (dessus et côté).
- Salles de pause : PolPause (au bout du couloir, après la garde à vue ; polCX ne dépend plus de la largeur du
  bâtiment), CasPause (à droite du garage, porte sur l'allée des pompiers CasLaneY), PrisPause (6e pièce de la
  rangée du bas, PrisPauseRoom ; l'écart minimal entre les pièces passe à 100 : le bâtiment s'élargit, les cours
  aussi). Mobilier : comptoir (machine à café qui fume, évier, micro-ondes, tasses), frigo, deux tables rondes et
  leurs chaises, plante, canapé (life_draw.go : breakFloor, breakFurniture, breakSeats).
- La vie (life_draw.go) : tout est du dessin, rien n'est sauvegardé ni simulé. Chacun a une journée type qui se
  répète (lifePlan.at(t)) : à son poste (il sifflote, ou travaille à son bureau), bavarder avec son voisin (bulle aux
  trois points ; deux voisins ont la même journée), laver son véhicule (éponge, bulles, seau), un café (assis dans la
  salle de pause, ou debout au distributeur des parkings).
  - commissariat : les capitaines (une pause café de temps en temps, la vidéosurveillance continue) ; les
    lieutenants sans patrouille (leur errance de sim.Cop n'est plus dessinée) : voiture, voisin, distributeur ;
  - caserne : les pompiers dont le camion est au garage ;
  - prison : les surveillants (voisins du même quartier), la psy et l'assistant social quand personne ne va chez
    eux, les chauffeurs des fourgons garés (nouveaux, driverLook) : fourgon, voisin, distributeur.
- Camions de pompiers : dessus (cabine aux vitres bleues, gyrophares, tourelle et grande échelle, bandes jaunes,
  lance à l'arrière) ; côté (cabine arrondie, coffre à volets, bandes blanche et jaune, échelle en treillis,
  gyrophares, roues dans leurs passages, lance à eau qui arrose le lieu en feu). Espacés de 290 devant un incendie.
- Aide des trois lieux et en.txt : la salle de pause ; le lieutenant sans patrouille ne « erre » plus.
- Suite (sa question : « et le commissaire, le commandant et le directeur ? ») : eux aussi prennent un café de temps
  en temps (chiefLife, commanderLife, wardenLife ; leur fauteuil reste vide pendant ce temps). Le commissaire jamais
  pendant un interrogatoire, le commandant jamais pendant un incendie. Le commandant passe par le hall puis le long
  du mur gauche du garage (les camions sont au milieu) ; le directeur descend entre la psy et l'assistant social.
- Elle : « L'aide n'a pas besoin de le mentionner. C'est juste une jolie animation. » : les phrases de l'aide sur la
  salle de pause et sur le lieutenant sans patrouille sont retirées (aide des lieux, tutoriel du commissariat, en.txt).

## Lot du 7 décembre (suite) : donuts et cannelés à la pâtisserie

- Demande : donut (lait, sucre, œufs, farine) et cannelé (lait, farine, rhum, sucre, beurre, œufs, vanille) ; « de
  celle qui a le moins d'ingrédients à celle qui en a le plus au niveau de l'ordre de déblocage des machines » ; les
  donuts dans la commande du commissariat.
- Nouvel ordre des machines : tarte aux pommes, riz au lait (3) ; clafoutis, gâteau au chocolat, tarte au citron,
  donut (4) ; éclair, fraisier (5) ; cannelé (7). Deux rangées de 5 et 4 (perRow 5), vitrines écartées (shelfStep 280).
- Prix (règle des paliers, aucun ne baisse) : donut 55 000, cannelé 90 000 (de base) ; l'éclair (40 000 → 62 000) et le
  fraisier (60 000 → 70 000) montent en passant après le donut : migratePatisserie garde payé ce qui l'était à
  l'ancien prix. extension["patisserie"] = 381 000 / 204 000 (coefficient inchangé). Deux pâtissiers de plus (4 M, 9 M).
- Produits Donut (1 850) et Canele (2 600 : le rhum coûte cher), ajoutés en fin de liste (sauvegardes). Au
  supermarché, PatisserieSold suit l'ordre des machines (deux rayons de plus).
- Elle : « La pizzeria propose tous les desserts de la pâtisserie » : PizzaDesserts = PatisserieSold (neuf frigos,
  leur contenu est gardé). Elle préfère les lieux aérés : les frigos gardent leur taille (160, tous les 190) et la
  salle de la pizzeria s'élargit de PizzaDX = 400 (Creperie.DX ; RestoBX1/RestoTerX0/RestoTerX1 remplacent les
  constantes, les chemins des portes de la terrasse deviennent des méthodes du lieu) : mur de droite, terrasse et
  ses tables, four, compost décalés. La crêperie ne change pas.
- Le sucre en poudre arrive par le bateau de la ferme exotique (quai existant) ; le rhum par un nouveau quai du
  domaine, au-dessus des trois autres (DomTop -900).
- Commissariat : les lieutenants veulent des donuts (des éclairs au café avant). Badge « La pause des policiers »
  (100 donuts). Aide, en.txt, README FR/EN.

## Lot du 7 décembre (suite) : le fourgon vient chercher le voleur au commissariat

- Elle : le voleur interrogé « retourne dans sa cellule et disparaît soudain » ; « Le camion pénitentiaire arrive. Un
  garde va chercher le prisonnier, l'escorte jusqu'au camion et le camion repart. Là, c'est un peu abrupt. »
- Van.From (sauvegardé : VanSave.Depuis, omitempty ; une vieille sauvegarde n'a pas d'escorte) : la cellule de garde à
  vue du voleur (takeCustody la rend). Le voyage du fourgon (PrisVanTrip, 2 min) ne change pas : après ses 12 s de
  départ de la prison (EscortDepart), il arrive devant le commissariat (7 s, EscortVan : sur la route, devant la porte),
  un surveillant (guardLook) descend, marche jusqu'à la cellule (EscortPath : allée, porte, hall à droite de l'accueil,
  couloir), ouvre (3 s), revient devant le voleur, ils montent, le fourgon repart vers la droite (EscortTimes).
- La cellule reste prise tant que le voleur n'en est pas sorti (escortHolds, dans freeCell). Tout le reste est du
  dessin (escortDrawables, police_draw.go), déduit du temps écoulé.
- Domaine (ses demandes) : l'alambic à rhum et le pressoir à canne échangent leurs places (le pressoir en face de la
  palette de canne, l'alambic au-dessus) ; la dalle grise des réserves de jus s'étend à gauche sous la réserve de sirop.

## Lot du 7 décembre (suite) : le coiffeur nettoie son poste avant le client suivant

- Sa question : avec un robot dans une zone, les coiffeurs des autres zones ne nettoient plus ? Vérifié : non (le robot
  est compté zone par zone), mais le ménage était leur dernière tâche : une zone pleine de clients gardait ses postes
  sales longtemps. Sa règle : « l'employé termine avec son client (il encaisse) puis va s'occuper de nettoyer son poste
  (sauf si un robot est présent) puis va s'occuper d'un nouveau client ».
- SalWorker.own : le poste où il vient de coiffer (posé à la fin de la coupe, s'il est sale et sans robot). salPick :
  la caisse d'abord (si personne n'y est), puis son poste, puis les coupes, les shampoings et les autres postes sales.
  Essai (15 min, zone sans robot) : postes sales 300 s au lieu de 1 050, autant de clients servis.
- Sa partie : les quatre zones ont leur robot (aucun coiffeur n'y nettoie, comme prévu).

## Lot du 7 décembre (suite) : le four à pizza redessiné

- D'après ses images (« juste pour te donner une idée ») : une voûte en arc de briques (15 claveaux de couleurs mêlées,
  joints clairs), la gueule sombre avec la lueur du feu, trois couches de flammes qui dansent (rouge, orange, jaune),
  la sole grise où cuisent les pizzas (leur jauge dessous), un socle de deux rangs de briques. Plus de dôme ni de
  cheminée ; pas d'ombre carrée sous le four (stationShadow), il a la sienne.

## Zoo : arrivée, voiturette de face et de dos, achats dans le désordre — 8 décembre

- Le joueur arrivait au zoo au milieu de sa zone, sur un téléporteur : s'il ne bougeait pas, il partait ailleurs. Il arrive
  maintenant sous l'hélico, comme dans les autres lieux (un peu plus bas : la voiturette est haute).
- La voiturette (joueur et soigneurs) n'avait qu'une vue de profil : elle a maintenant une vue de face (elle descend :
  phares, tableau de bord, conducteur de face) et de dos (elle monte : soute, feux rouges, conducteur de dos).
- Sa demande : « le joueur peut acheter ce qu'il veut, dans l'ordre qu'il veut ». Au zoo, tous les achats sont visibles
  (avant : les deux prochains seulement) et les bâtiments uniques ne s'enchaînent plus (prix inchangés, toujours
  croissants dans la liste). Seules les caisses gardent leur ordre (« Ouvre d'abord la caisse d'avant ») : elles sont
  alignées et se remplissent de gauche à droite.
- Captures : CAPFACE=x,y oriente le joueur (avec CAPAT).

## Boulangerie : vitrines jusqu'à 100 produits — 8 décembre

- Sa demande : plus de niveaux à acheter pour les vitrines de la boulangerie. Comme la crèmerie et les étals de la ferme
  (shelvesTo100) : 22 niveaux au lieu de 6, de 12 à 100 produits par vitrine. Les 6 premiers niveaux gardent leur prix
  (66 700 € à 4,29 M€) ; chacun des suivants coûte 1,6 fois le précédent (6,87 M€ … 7,89 milliards). Le coefficient du
  lieu ne bouge pas (il ne dépend que des déblocages).

## Zoo : animaux redessinés d'après ses images — 8 décembre

- Elle a envoyé des images (zèbre, girafe, rhinocéros, éléphant, loup, bison, cerf, faon, cheval de Przewalski, panthère des neiges) : ces neuf espèces ont maintenant
  chacune leur dessin (zoo_sketch_draw.go), « au trait » comme ses modèles : des pièces simples (ellipses inclinées,
  membres effilés en deux parties avec genou, triangles), toutes cernées d'un contour sombre. Le contour de toutes les
  pièces d'un groupe est dessiné avant leur couleur : elles se fondent sans trait entre elles (pattes du fond, queue,
  corps-cou-tête, cornes/bois/défenses, oreille de l'éléphant par-dessus la tête).
- Zèbre : rayures du corps couchées vers la croupe, en travers du cou, de la tête et des pattes ; crinière rayée,
  museau noir. Girafe : taches sur une grille bousculée (la même pour un animal), crinière le long du cou, ossicônes,
  longue queue à mèche. Rhinocéros : deux cornes, plis de la peau, trois doigts. Éléphant : grande oreille, trompe qui se
  balance, défenses (mâle adulte), ongles. Loup : dos sombre, ventre clair, collerette, queue touffue qui remue.
  Bison : bosse laineuse, tête basse et barbe, petites cornes. Cerf : bois en lyre (mâle adulte), gorge claire ;
  le faon a des taches claires sur le dos. Przewalski : robe beige, museau clair, crinière dressée, bas des pattes noir,
  raie sur le dos, longue queue sombre. Panthère des neiges : pelage blanc-gris, rosettes (anneaux sombres), très longue
  queue épaisse annelée qui remonte au bout, grosses pattes, oreilles rondes, œil pâle, truffe rose.
- Les pattes balancent quand ils marchent ; les autres espèces gardent l'ancien dessin (drawBeast) en attendant ses images.
- Captures : CAPSTUDIO=zebre,girafe (avec CAPAT) dessine ces espèces en grand sur fond clair (mâle, femelle qui marche,
  petit) ; CAPBETE=zebre centre la photo sur un animal de l'espèce.

## 8 décembre — Zoo : bâtiments uniques dispersés, centre retiré, enclos ouverts au joueur

- Demande : « les lieux uniques dispersés un peu partout sur le trajet des visiteurs, et pas tous regroupés au centre » ;
  « le joueur et sa voiturette puissent entrer dans les enclos » ; puis « retire la zone centrale qui ne sert plus à rien ».
- Choix (« Écarter les enclos ») : le zoo s'élargit (ZooW 19 200 → 20 200) ; la grande place centrale disparaît, il ne
  reste que l'avenue (ZooCourtL/R 9 700–10 500). Les 12 bâtiments ont chacun leur emplacement (zooSlots, sim/zoo_extra.go) :
  4 sous l'allée du bas, 6 dans des bandes de pelouse le long des allées de côté, 2 entre les enclos du haut. Chacun a
  son côté (porte vers l'allée la plus proche, petit chemin pavé dessiné selon ce côté).
- Les clôtures du zoo sont des « murs » (Station.Wall) : le joueur passe au travers, les visiteurs non.
- Sauvegardes : les animaux hors de leur nouvel enclos y réapparaissent, les visiteurs sont replacés sur les allées.

## 8 décembre — Zoo : le décor (d'après son image d'inspiration)

- Demande : « pour les sols, les barrières, les panneaux, la carte, bref, les petits éléments pour agrémenter le zoo ».
- zoo_decor_draw.go : clôtures blanches à lisse rose (vues de face en haut et en bas, de dessus sur les côtés ; les
  bassins gardent leur vitre) ; des dalles claires sur toutes les allées ; un panneau fléché à chaque croisement
  (il montre, dans chaque direction, l'enclos ouvert le plus proche, la restauration ou la sortie) ; un pupitre
  d'information devant chaque enclos ouvert ; le grand « Plan du zoo » à gauche de l'avenue, sous l'allée du bas (les
  enclos achetés de la couleur de leur paysage, les bâtiments uniques en rouge, un point rouge « vous êtes ici ») ;
  lampadaires et bacs de fleurs le long de l'avenue.
- Les passages rejoignent maintenant l'avenue (il restait un petit trou d'herbe depuis le retrait de la place).
- Purement du dessin : rien ne change dans la simulation ni dans la sauvegarde.

## 8 décembre — Zoo : un jardin à thème autour de chaque bâtiment unique

- Demande : « agrandir la zone qui leur est réservée pour prendre tout ce qui les entoure » ; pour le musée des fossiles,
  des squelettes de dinosaures dans la terre (son image : silhouettes brunes, os crème) ; pour le parc aux tortues, son
  image (bassin en haricot bordé de sable, rochers gris, buissons à baies orange, fougères, grosses tortues sombres).
- sim.ZooBuildZone(i) : le jardin de chaque bâtiment (sans effet sur la simulation ; les arbres du décor l'évitent).
  Pour leur faire de la place, les emplacements changent : deux bâtiments par côté (au lieu de trois), trois entre les
  enclos du haut (le 3e au-dessus de l'avenue), et les otaries tout en bas à droite.
- zoo_gardens_draw.go : grotte (rochers, stalagmites, bassin sombre, arbre mort aux chauves-souris), insectarium
  (massifs, hôtel à insectes, ruches, coccinelle géante, papillons), fossiles (quatre fosses de fouilles : T-rex,
  diplodocus, stégosaure, ankylosaure/tricératops, cordes, tente, brouettes, pelles), volière (mare aux flamants,
  perchoirs à perroquets, vasques, oiseaux), tortues, requins (bassin aux ailerons, bouées, ancre), vivarium (cactus,
  lézards, serpent), papillons (massifs, arche fleurie, banc, papillons), pandas (bambous, mare et pont rouge, lanternes,
  pandas), nocturama (lampes-lunes, hiboux, champignons lumineux, lucioles), ferme (enclos des chèvres, poules, foin,
  potager de citrouilles), otaries (grand bassin, îlot, otaries au ballon, gradins). Pas encore acheté : pelouse en pointillés.

## 8 décembre — Zoo : dromadaire et chameau redessinés (ses images)

- drawCamel (zoo_sketch_draw.go) : longues pattes aux genoux noueux et pieds larges, cou qui descend puis remonte, tête
  en avant au petit sourire ; dromadaire sable clair à une bosse ; chameau orangé à deux bosses (le haut plus foncé),
  houppe sur la tête, touffe au bout de la queue.

## 8 décembre — Zoo : plus de réputation ; panthère noire redessinée

- Elle a demandé à quoi servait la réputation du zoo : elle ne pouvait que baisser (voitures refusées faute de parking,
  commande ratée — qui ne la touchait d'ailleurs pas), rien ne la faisait monter, et le badge « Zoo étoilé » était
  impossible. Sa décision : « On retire la réputation vu qu'elle ne sert à rien ».
- Place.NoRep inclut le zoo (pas d'étoiles en haut de l'écran) ; zooPull garde le rythme des 3 étoiles de départ (×1,5,
  plus la réclame) ; plus de perte pour les voitures refusées. Badge « Zoo étoilé » retiré (placeBadges : nom d'étoiles
  vide = pas de badge d'étoiles).
- drawPanther (zoo_sketch_draw.go), d'après son image : gris très sombre, haut sur pattes, petite tête levée aux yeux
  ambrés, longue queue fine en crosse, pattes lointaines plus sombres, quelques traits de muscles.

## 8 décembre — Zoo : beaucoup moins d'auges et de soigneurs

- Retour : « Il y a beaucoup trop d'auges et de soigneurs. La plupart du temps, ils ne font rien. »
- Mesuré (zoo complet, 10 animaux par espèce, sans points d'école) : 20 auges + 20 soigneurs par enclos → soigneurs au
  repos 84 % du temps ; 2 auges + 1 soigneur → 18 % de repos, aucun animal affamé.
- ZooTroughMax 20 → 4, ZooKeeperMax 20 → 3 ; auges bien écartées le long de la clôture, voiturettes aussi.
  Sauvegardes : niveaux plus hauts bornés au chargement (sim/save.go). TestPaliers passe toujours.

## 8 décembre — Zoo : lion, lionne, orque et dauphin redessinés (ses images)

- drawLion : lion doré à grande crinière brune (mèches), museau crème, touffe brune de la queue ; lionne orangée,
  poitrail et museau crème, oreilles roses, truffe rouge, grands yeux.
- drawWhale (remplace drawCetacean) : corps arqué, queue à deux lobes, nageoire du dos courbée (bien plus haute chez
  l'orque mâle), nageoires pectorales ; dauphin gris-bleu au ventre clair, rostre, œil brillant et sourire ; orque
  noire, tache derrière l'œil, gorge et tache du flanc blanches. Ils bondissent toujours (sketch.rot : une rotation).

## 9/12 — Zoo : 6 animaux achetés au plus, vies différentes, le pupitre des enclos

Un testeur avait acheté les 10 animaux de chaque espèce d'un coup : la limite (10, bébés compris) bloquait
toute naissance, et tous ayant la même durée de vie, ils sont morts ensemble. Ses propositions :
- **6 achetés au plus** par espèce (vivants, `ZooBuyMax`) ; de 7 à 10, il faut des naissances. La case
  pleine affiche « Les suivants naîtront ici » (puis « Complet » à 10) au lieu de MAX.
- **Durée de vie tirée à l'arrivée** : 4 h ± 10 min (`Span`, sauvegardée `V` ; vieilles sauvegardes : 4 h).
- **Le pupitre** devant chaque enclos (s'arrêter dessus, comme le kiosque) ouvre une fenêtre à deux onglets :
  *Nouvelles* (les 10 dernières : naissances, achats, couple offert, morts de vieillesse ou de faim avec
  le nombre de petits ; sauvegardées par enclos, `Nouvelles`) et *Animaux* (espèce par espèce : sexe,
  né au zoo ou venu d'ailleurs, âge en 5 cases avec un mot — jeune adulte, force de l'âge, vieux jours,
  fin de vie —, faim, bonheur en 10 cases ou croissance pour un bébé, nombre de petits, « envie d'un petit »).
- Nouveaux champs de sauvegarde à zéro par défaut ; SaveVersion inchangée. Test : TestZooAchats.

## 9/12 — Centre aquatique : le toboggan intérieur et le grand bassin plus réalistes

- **Toboggan intérieur** : le tube tournait dans le sens des aiguilles d'une montre puis revenait en arrière à
  travers la spirale pour plonger dans le bassin. Il quitte maintenant la spirale par la droite, dans le sens
  du tube, et descend en courbe jusqu'au bassin (AqToboInPath ; 1 à 3 tours selon sa taille). L'échelle est
  passée à gauche du bassin, côté tour : on arrive dans l'eau, on nage jusqu'à l'échelle, on sort par elle,
  puis on retourne à l'escalier sans traverser le bassin.
- **Grand bassin** : les nageurs « bondissaient » de la porte jusqu'à leur voie (vitesse de nage 1 600).
  Ils marchent maintenant jusqu'au coin du bassin, longent le bord jusqu'à leur voie, puis nagent ; en
  partant, ils sortent par le bord le plus proche et contournent le bassin (aqGrandEdge).

## 9/12 — Centre aquatique figé hors ligne

Comme la pizzeria, le zoo ou la crêperie, le centre aquatique ne fait rien en ton absence : il se fige. Les
baigneurs sont maintenant sauvegardés (aqua_fix.go, `Baigneurs`) : ceux qui nagent dans une voie, qui font la
queue d'une zone, qui y vont ou qui sont aux casiers. Au retour, leur voiture est garée sur le parking et ils
reprennent leur visite là où ils étaient. Vieilles sauvegardes : aucun baigneur, rien ne change. Test : TestAquaFige.

## 9/12 — Le Palais des Douceurs, étape 1 (20e lieu, après le centre aquatique)

Un lieu immense (grand comme le supermarché), couleurs pastel, en trois étapes. Étape 1 : la simulation.
- **Quatre zones d'ateliers** derrière les vitrines, chacune avec sa palette par ingrédient, ses machines et ses
  confiseurs (équipe par zone, teamUpgrades « Confiseur ») : *Confitures* (13 recettes, dont la confiture de lait),
  *Bonbons* (11 : sucre d'orge, caramels, sucettes, pomme d'amour, barbe à papa, nougat, pralines…),
  *Chocolats* (17 : tablettes, bouchées, Père Noël, œuf de Pâques, orangettes, truffes, mendiants, pâte à tartiner)
  et *Pâtes de fruits* (12). La tablette framboise a été retirée comme demandé.
- **Le chaudron de pectine** (pommes) produit sans arrêt ; les confiseurs portent la pectine aux chaudrons des
  pâtes de fruits (fruit + sucre + pectine). Pas de pâte d'avocat.
- Difficulté voulue : il faut du sucre, du citron et du chocolat (exotique), plus la ferme, la crèmerie, le port,
  l'huilerie et le domaine : six fournisseurs ont un quai « palais ». Rien ne part au supermarché ni aux lieux d'avant.
- **Clients** : parking qui s'agrandit (amélioration Parking +6), caddies (+5, 10 au départ : sans caddie libre,
  personne n'arrive), achats dans une zone ou deux voisines, 4 caisses (les 3 dernières à acheter).
- Cour du personnel sous la route, avec les améliorations. Prix : règle des paliers (coefficient 1,145e4 au test).
- Commissariat : un 8e bureau surveille le palais.
- À venir : étape 2 (dessins pastel des chaudrons, machines, tables, vitrines, décor) puis étape 3 (commandes,
  voleurs, incendies, école, badges, README, équilibrage). Test : TestPalais.

## 9/12 — Palais des Douceurs : le plan du supermarché, 8 caisses

Retour sur l'étape 1 (« ça ne me convient pas ») : le palais suit maintenant le plan du supermarché.
- De haut en bas : **les entrepôts** (les palettes de chaque espace), **les machines** (trois rangées),
  une cloison vitrée avec des portes « Personnel », **les vitrines**, puis **une rangée de caisses** près de
  l'entrée (plus de hall au milieu : les quatre espaces sont côte à côte). Entrepôts et machines sont
  interdits aux clients (NoCust).
- **À droite**, comme au supermarché : la colonne des caddies (on en prend un en bas, on passe le sas), puis
  le parking : une route d'accès à gauche, quatre allées vers la droite, une route de sortie qui redescend
  à la route du bas (setupPalaisParking, palaisArrive/Depart/LeavePath). 128 places, 10 au départ,
  +6 par achat ; les places les plus proches des caddies d'abord.
- **8 caisses** au lieu de 4 (« 4 caisses, ça va suffire ? ») : sur 30 minutes, tout acheté, 691 clients servis
  avec 4 caisses, 809 avec 8, 862 avec 12 (là, ce sont les caddies et le parking qui limitent). Coefficient de
  prix du palais : 6 739 (TestPaliers).
- La zone du joueur reste sous la route, face aux caddies ; les cases Caddies et Parking sont dans la
  colonne des caddies et au-dessus du parking.

## 9/12 — Zoo : 12 tables par zone, une aire de restauration décorée, des cartes de points lisibles

- **Tables de pique-nique** : 12 par zone (il y avait la place : trois colonnes, quatre rangées). Le message
  d'achat annonçait une table de trop (« 11 » pour la 10e) : corrigé.
- **Décor** des aires de restauration, juste pour faire joli (zoo_court_draw.go) : une grande fontaine et une
  aire de jeux (balançoires, toboggan, bac à sable, cheval à ressort) dans les marges du bas, deux petites
  fontaines en haut, des parterres de fleurs dans les marges et le long du passage, des poubelles entre les
  tables, des réverbères au bord du passage.
- **Points du primaire** : avec 20 cartes, les phrases du bas rétrécissaient jusqu'à être illisibles. Une
  phrase trop longue passe sur deux lignes ; sur les cartes serrées, les boutons +1/+10 montent en haut à
  droite. Phrases du zoo raccourcies (faim apaisée, marche, portions, voiturettes).
- Palais : le titre « EMPLOYÉS PAR ESPACE » de la zone du joueur s'affichait au milieu des ateliers (zone
  du joueur à l'horizontale) : il n'est peint que s'il tombe dans la zone.

## 9/12 — Zoo : le vétérinaire (points d'université, par enclos)

Pour que les animaux aient des petits plus vite : une carte « Vétérinaire » par enclos, dans l'onglet
Université (« par enclos, je ne veux pas que ça soit trop facile »). Chaque point retire 1 % des repas qu'il
faut à un adulte pour avoir envie d'un petit : 50 repas sans vétérinaire, 25 à 50 points, 5 à 90 points
(-90 % au plus, ZooJoyNeed). La jauge de bonheur de la fiche d'un animal se remplit en conséquence. Test :
TestZooAchats.

## 9/12 — Zoo : les bébés naissent du sexe qui manque

Demande : une femelle antilope en fin de vie, cinq mâles (trois achetés, deux nés au zoo), plus moyen d'avoir
des petits. Le sexe d'un bébé n'est plus tiré au hasard : comme pour un achat, c'est celui qui manque à son
espèce (bébés compris ; à égalité, l'inverse du dernier arrivé — zooNextMale, zooSexes). L'achat reste bloqué
à 6 animaux (« si les sexes des bébés s'équilibrent, le problème disparaîtra de lui-même »). Test : TestZooSexes.

## 9/12 — Palais des Douceurs, étape 2 : les dessins pastel

Tout est dans palais_machines_draw.go (rien ne change dans la simulation).
- **Machines** : un comptoir carrelé de la couleur de l'espace sous un auvent rayé festonné ; le nom de la
  machine est peint sur l'auvent. À droite, sous une cloche de verre, ce qu'elle fabrique.
  - *Confitures* : un grand chaudron de cuivre, la confiture qui bout (bulles, vapeur, flammes) et la cuillère
    en bois qui tourne quand la machine travaille.
  - *Bonbons* : une machine à boule de verre pleine de bonbons, avec sa manivelle ; la barbe à papa a sa cuve
    où le nuage rose tourne ; caramels, nougat et pommes d'amour cuisent dans un chaudron.
  - *Chocolats* : une table en marbre, le bol de chocolat qu'on tempère et une petite fontaine à chocolat.
  - *Pâtes de fruits* : un chaudron et le cadre de bois où la pâte sèche, découpée en cubes sucrés ; le chaudron
    à pectine a sa cagette de pommes.
- **Vitrines** : des comptoirs vitrés sur un socle pastel (deux étages de douceurs, festons, prix).
- **Caisses** : roses et blanches, avec un pot de sucettes.
- **Décor** : des fanions sous la vitre des ateliers ; le long du mur du bas, à gauche des caisses, des sucettes
  géantes en pot, des distributeurs de bonbons, des cupcakes géants et des arches en sucre d'orge.

## 9/12 — Palais des Douceurs, étape 3 : commandes, incendies, points, badges

Décisions (questions posées avant de coder) :
- **Commandes** (caisse des commandes dans la colonne des caddies, au-dessus des caddies rangés) :
  - des particuliers (2 ou 3 douceurs que le palais vend déjà, comme à la pâtisserie) ;
  - **la fête de l'école** (`WhoFete`, même cadeau et même malus que la cantine) : une douceur par
    personne selon sa classe — sucettes à la cerise (primaire), bonbons à la fraise (collège), pâtes de
    fruits à la fraise (lycée), truffes (université), tablettes de chocolat noir (adultes) ;
  - le commissariat : truffes (commissaire), pralines (capitaines), caramels mous (lieutenants), sucres
    d'orge (voleurs en garde à vue) ; la caserne : mendiants (commandant), orangettes (prévention),
    rochers coco (pompiers) ; la prison : sucres d'orge (détenus), nougat (personnel), truffes (directeur) ;
  - le parc d'attractions, s'il a son stand de barbe à papa : 50 barbes à papa et 30 pommes d'amour
    (sa commande de sucre à la ferme exotique reste).
- **Incendies** : toutes les machines sont des zones chaudes (« toutes les machines », demande) : le
  palais brûle souvent et peut tout perdre ; l'assurance incendie (lycée) apparaît. Les voleurs y
  venaient déjà.
- **Points du primaire par espace** : « Confitures / Bonbons / Chocolats / Pâtes de fruits : vitesse »
  (+3 % par point) et « … : rentabilité » (fabrications gratuites, 450 points au plus) ; chaque machine
  suit les points de son espace (speedOf0).
- **Badges** : les badges du lieu (Douceurs royales, Tout le palais, Confiseurs au complet, Premier client,
  « Palais plein » pour 1 000 clients, Palais étoilé) et trois badges propres : Nuage rose (1 000 barbes à
  papa), Chocolatier (500 Pères Noël), Confiturier (les 13 confitures au moins une fois).
- Aide, README (FR/EN), anglais. Test : TestPalaisEtape3.
- Au passage : la ligne anglaise « 5 points = 1 % de fabrications gratuites… » contenait un « = » non
  échappé : les cartes « rentabilité » restaient en français en anglais. Corrigé (`\=`).

## 9/12 — Centre aquatique : plus de clients qui lévitent

Signalé : les clients du massage « lévitent dans les airs entre l'entrée et la table de massage ». Leur pose
(allongé) était donnée dès qu'ils étaient appelés à leur place : ils traversaient la salle allongés. Même
chose, assis, pour le sauna et le hammam, et pour les transats. Maintenant ils marchent jusqu'à leur place
exacte et ne s'allongent ou ne s'assoient qu'une fois arrivés ; dans l'eau (jacuzzi, bassins), ils entrent en
marchant. Vérifié sur 30 minutes, tout ouvert : plus aucun pas où un client allongé ou assis se déplace.

## Fenêtre d'achat et décor du zoo

- Acheter le Palais des Douceurs montrait le texte du supermarché : placeDesc (ui.go) n'avait pas de cas « palais ».
  Ajout des textes du palais, du port, de la crêperie et du centre aquatique (même défaut). Un texte trop long
  s'écrit maintenant plus petit, pour ne jamais toucher le prix (le zoo et la pizzeria débordaient).
- Zoo, décor des enclos (d'après ses modèles) :
  - savane : baobabs (tronc en bouteille) et acacias redessinés (tronc évasé, branches en éventail, couronne plate) ;
  - rochers : six formes (pierre taillée, bloc troué, dalle fendue, allongé, plat, empilés), ocre au désert ;
  - désert : arbres-dragons, arbres parasols, agaves, aiguilles de grès ;
  - forêt amazonienne : 30 décors sur tout l'enclos (sauf devant l'allée), arbres ronds, grands palmiers,
    palétuviers, arbres festonnés : une forêt humide et très verte ;
  - les décors ne se chevauchent plus (nouveau tirage si trop près d'un autre).

## Zoo : plus de « Sélection génétique »

- Elle faisait presque la même chose que « Faim apaisée » (économiser la nourriture des auges) : elle l'a fait
  enlever du zoo. Les points déjà placés retournent aux points ouvrier au chargement. La règle de CLAUDE.md
  (« tout lieu où des animaux mangent reçoit Sélection génétique ») a maintenant cette exception.

## Centre aquatique : escaliers du toboggan extérieur, décor, files

- Toboggan extérieur : les visiteurs montaient tout droit par les glissades. Ils font maintenant le tour du
  bassin, montent par l'escalier de leur côté (gauche pour les glissades 1-2, droite pour les autres), puis
  glissent ; en partant, ils redescendent par l'escalier (aqToboOutWay, aqToboOutDown). Vérifié : plus
  personne à pied sur les glissades.
- Arbres, buissons et cailloux sur les glissades, les escaliers et le bassin : le décor était calculé avant
  l'achat de la zone et ne changeait pas (les zones ne sont pas des stations). Toutes les zones sont
  maintenant réservées d'avance, comme les enclos du zoo.
- Immense file au toboggan intérieur : chaque activité était tirée au hasard, sans tenir compte de ce que
  la zone peut accueillir (une seule piste, une personne toutes les 10 s). Les activités sont maintenant
  tirées selon le monde que chaque zone accueille par minute (aqFlow ; le toboggan extérieur compte moins,
  à cause de la montée). Simulation de 30 min : plus de file nulle part, un peu plus de visiteurs servis.

## Palais : cases d'embauche (retour de son testeur)

- Les caissières des caisses 2 à 8 n'apparaissaient jamais : leur case attendait un niveau « caisseN », or une
  caisse achetée est une station construite (NeedsBuilt). Corrigé.
- Les cases des confiseurs se perdaient parmi les téléporteurs. Demandé : la zone du joueur grandit d'une ligne
  vers le haut (près du bâtiment) ; cette ligne porte, dans l'ordre, les vitrines, l'entrepôt, puis un confiseur
  par espace. Hélico et téléporteurs descendent d'autant (Place.yardOff). Une ligne d'aide dit où embaucher.

## Palais : points du primaire pour la pectine

- Demandé : le chaudron à pectine a ses propres points « Pectine : vitesse » et « Pectine : rentabilité »
  (pts_pectine_vit, pts_pectine_rent), et les points « Pâtes de fruits » ne s'y appliquent plus (speedOf0).
  TestPalaisEtape3 vérifie les deux.

## Caserne : ascenseur de la prévention, textes des camions

- Demandé : l'onglet « Prévention » a une liste qui défile quand les lieux à risque ne tiennent plus (molette,
  boutons « Haut » / « Bas » et une glissière à droite ; casScroll, non sauvegardé).
- Demandé : onglet « Camions », la phrase « Éléments par lieu… » débordait : elle va maintenant à la ligne
  (de même que « D'abord la caissière… », qui rétrécissait jusqu'à devenir illisible).
- Capture : CAPCAS=3 achète tous les lieux à risque (pour voir l'ascenseur).

## Pizzeria : 12 serveurs au plus (20 avant)

- Signalé : ses serveurs ne faisaient rien la moitié du temps. Mesuré sur sa partie (10 min de jeu, salle pleine :
  20 tables, 24 groupes en moyenne) : avec 16 serveurs, inactifs 65 % du temps, jamais plus de 11 occupés à la fois ;
  12 serveurs rapportent autant que 16 (10 : un peu moins ; 8 : nettement moins). La cuisine fixe le rythme.
- PizzaWaitersMax = 12 (la crêperie garde un serveur par table). Au chargement, les serveurs en trop sont remboursés
  au prix du 12e (leurs anciens prix ne sont plus dans la liste). Le coefficient du lieu ne dépend que des recettes :
  aucun autre prix ne bouge.

## Pizzeria : le 8e commis (celui du four) n'était jamais proposé (signalé)

- La caserne affichait 49/50 : la case « Commis » ne se montrait que tant qu'il y avait moins de commis que de postes
  de cuisine (7), alors que la pizzeria en prévoit 8 (un par poste, plus le four). SpotVisible ajoute le four, une fois
  toutes les pizzas achetées. La crêperie ne change pas.

## Incendie : « Rien n'est détruit » quand les camions sauvent tout (signalé)

- À la pâtisserie, les camions avaient sauvé les 30 éléments, mais le message disait « Tout le reste est détruit ».
  Quand tout est sauvé : « L'incendie … est éteint : les pompiers ont tout sauvé (30 élément(s)). Rien n'est détruit. »

## Ferme exotique : étals jusqu'à 100 produits (36 avant)

- Demandé : « Étals plus grands » suit la règle de la ferme, de la crèmerie et de la boulangerie (shelvesTo100) :
  22 niveaux de +4 jusqu'à 100 produits ; les 6 premiers gardent leur prix, les suivants ×1,6 chacun. (Un premier essai
  à 12 niveaux ×2,3 a été remplacé : « les autres lieux, ça monte à 100 ».) Le coefficient du lieu ne dépend que des
  déblocages : rien d'autre ne bouge. Le dessin des étals s'adapte déjà à leur taille.

## Port : tuile « Séchoir : vitesse » ; étals jusqu'à 100 ; ferme exotique : tuile « Arbres fruitiers »

- Demandé : au port, une tuile du primaire pour accélérer les machines (aujourd'hui le séchoir à algues) :
  pts_mac_vit, +3 % par point, vitesse seulement (speedOf0). Les machines n'avaient plus aucun moyen d'aller plus vite
  depuis la fin des niveaux (4.1).
- Demandé : les étals du port montent à 100 produits (shelvesTo100, comme la ferme, la crèmerie, la boulangerie et
  la ferme exotique).
- Demandé : à la ferme exotique, les arbres fruitiers (les 7 colonnes : ananas… oranger) ont leur tuile, « Arbres
  fruitiers » (pts_arbres, comme l'huilerie) ; la tuile « Champs » ne s'y applique plus. Comme pour la serre et le verger
  de la ferme (migr.agro3), le chargement recopie une fois les points « Champs » dans « Arbres fruitiers »
  (migr.exoarbres) : les arbres gardent leur vitesse.

## Port : voie de livraison agrandie ; domaine : quai du Palais remonté

- Demandé (port, 5 camions) : les quais s'écartent (PortDockStep 230 au lieu de 190) et la voie de livraison descend
  jusque sous le dernier camion (PortBayY1 calculé depuis PortDockN) ; « LIVRAISONS » est écrit en bas, hors des camions.
  Avant, la voie s'arrêtait au 3e quai : les deux derniers camions étaient garés sur le trottoir, et chaque
  « Départ dans… » était caché par le camion suivant.
- Signalé (domaine) : le quai du Palais, 5e de la liste, tombait à y = 80, dans les palettes de la réserve. Il passe tout
  en haut, au-dessus de celui de la pâtisserie ; le domaine monte de 170 (DomTop -1070) et le dallage gris des quais aussi.

## Gain par seconde en notation scientifique (demande : « à harmoniser »)

- rateText (sous l'argent, en haut à gauche, et dans le tableau des gains) : à partir du million, il passe par money()
  comme le total : « +1,2 × 10⁷ € / s » (« +$1.2 × 10⁷/s »). En dessous, rien ne change (« +1 234,5 € / s »).

## Tableau des gains : un ascenseur (demande : « ça dépasse maintenant »)

- La fenêtre est bornée à la hauteur de l'écran ; quand les lieux ne tiennent plus, la liste défile (molette, boutons
  « Haut » / « Bas », glissière à droite ; gainScroll, non sauvegardé). La ligne « Total » reste en bas, toujours
  visible, et compte tous les lieux, même ceux qu'on ne voit pas. Capture : CAPGAINS=1.

## Tous les étals à 100 produits (demande : « dans tous les lieux »)

- shelvesTo100 s'applique maintenant partout : vitrines de tous les ateliers (glacier, boucherie, pâtisserie, Palais…),
  domaine ; et, avec des étals de départ à 30 (shelvesTo100From / etalsTo100), frigos de la
  ferme d'élevage, réserves de l'huilerie (18 niveaux ; le dernier borné à 100). Les 6 premiers niveaux gardent leur
  prix, les suivants ×1,6. shelfN(base, l) = min(base + 4 l, 100) : applyCaps et les descriptions. (La réserve de canne
  de la ferme exotique, à 30 au départ, s'arrête aussi à 100.)
- Rayons du supermarché : finalement laissés comme avant (6 niveaux, 54 produits ; « je les trouvais bien comme ça »).
  Les frigos des restaurants (cidre, salades, desserts : palettes liées à l'entrepôt) ne grandissent pas avec les étals.

## Palais des Douceurs : tuile « Caddies » (points primaire, mécaniciens)

- Comme au supermarché : pts_caddie (+1 % de vitesse de marche des clients par point), ajoutée au palais
  (school.go) ; dans customerStep, la vitesse du palais (230, il est très long) est multipliée par superCustSpeed.
  Textes déjà traduits (ceux du supermarché).

## La mine (21e lieu, après le Palais), étape 1 (demande : « tout automatique… pas d'humains »)

- Décisions (discussion) : aucun humain, ni employé ni client ; incendies oui (étape 3), vols non (NoThieves, theft.go) ;
  rien au supermarché ; la ville (« l'État ») achète fer et cuivre par un train de livraison ; commandes spéciales de
  la ville en fer/cuivre de temps en temps (étape 3). L'or et les pierres serviront à la bijouterie (22e lieu).
- sim/mine.go : 8 grottes (charbon, fer, cuivre, or, jade, émeraude, rubis, diamant), 3 sources chacune
  (unlocks src_<minerai>_<k>). La 1re source de charbon est offerte ; tout le reste s'achète, y compris chaque foreuse
  et chaque wagonnet (cases au sol, niveaux mine.foreuse_<m>_<k> / mine.wagonnet_<m>_<k>).
- Voies doubles : chaque source a sa voie (aller à gauche, retour à droite) jusqu'à l'aiguillage ; sur la voie commune
  d'une grotte, les wagonnets restent à 150 l'un de l'autre (mineClamp) et attendent pour entrer. Le charbon longe les
  fonderies (MineCoalA à l'aller, MineCoalR au retour) ; fer et cuivre passent dessus par des ponts.
- Fonderies (fer, cuivre, or) : 1 minerai + 1 charbon = 1 lingot. Le wagonnet de charbon donne à l'aller à chaque
  fonderie sa part (son chargement divisé par les fonderies qui en veulent encore), puis vide le reste au retour :
  sans ça, le fer prenait tout et l'or n'en avait jamais.
- Laverie (jade, émeraude, rubis, diamant) : 2/4/6/10 pierres brutes pour une pure ; avec les points de rentabilité de
  chaque machine (pts_<pierre>_tri), jusqu'à 1 / 1,5 / 2 / 3 ; une valeur à virgule se tire au sort (floor/ceil).
  (Clé « _tri » et non « _rent » : la règle d'affichage des « _rent » parle de fabrications gratuites.)
- Tapis roulants vers l'entrepôt (une case par produit, « Entrepôt + » : 40 + 20 par niveau). Le train de la ville
  passe toutes les 50 s (dès qu'une fonderie de fer ou de cuivre existe), charge les lingots de fer et de cuivre et les
  paie (gains « mine » ; « Wagon +1 » : 30 + 15 par niveau).
- Points d'école : au primaire, pour chaque grotte, vitesse des foreuses, vitesse et charge des wagonnets ; fonte
  (vitesse, rentabilité), lavage (vitesse), rentabilité de chaque machine de la laverie ; au lycée « Vente à la ville ».
  31 cartes ne tenaient pas : la mine a son tableau (drawMinePoints, mine_draw.go), une ligne par grotte.
- À la sauvegarde, le chargement des wagonnets revient au tas de leur source et ce qui roule sur les tapis à la
  machine (mineFlush) : rien de nouveau dans le fichier, SaveVersion inchangée.
- Prix : rang 20, coefficient ≈ 6352 (TestPaliers) ; TestCommissariat : 20 lieux en haut de la carte.
- Captures : CAPMINE=1 (mine tout équipée), CAPMINE=2 (tout juste achetée). Textes anglais ajoutés (en.txt).
- À venir : étape 2 (dessins), étape 3 (incendies, commandes de la ville, badges, README, équilibrage), puis la bijouterie.

## La mine, étape 2 : les dessins

- Foreuse : socle rayé jaune et noir, tour en treillis, poulie, moteur rouge (grille, fumée), vis qui tourne, poussière.
- Sous chaque foreuse, un petit tapis descend le minerai du tas jusqu'à la goulotte du wagonnet (il défile quand la
  foreuse tourne et que le tas n'est pas vide).
- Grottes : pointes de roche sous la voûte, cailloux au sol, câble des lampes. Voies posées sur un lit de gravier
  (mineBallast, tout le gravier d'abord, puis les rails).
- Wagonnets : planches cerclées de fer, rivets, moyeux, chargement en morceaux de la couleur du minerai.
- Fonderies : fenêtres qui rougeoient, poche de métal fondu qui verse dans la lingotière, compteurs sur une plaque.
- Laverie : carrelage du hall, tuyau et douche d'eau sur le tambour, nervures qui défilent, tamis, vaguelettes du bac.
- Entrepôts : tôle ondulée, palettes. Gare : toit, horloge, fenêtres, porte, auvent de verre sur le quai.
- Locomotive : chaudière à bande jaune, dôme, cheminée, phare, chasse-pierres, roues et bielle qui tournent.
- Objets au sol entre les voies (mineProp : caisses, tonneaux, bois d'étai, lampadaires, rochers), jamais sur un rail
  ni sur une case d'achat.

## La mine, étape 3 : incendies, commandes de la ville, badges

- Incendies : hotIDs["mine"] = les trois fonderies (la laverie, c'est de l'eau). 10 points par fonderie achetée dans le
  tirage, comme ailleurs ; pendant le feu, toute la mine s'arrête (train compris). Les sources ne brûlent pas (outdoor :
  « src_… », c'est la roche) ; foreuses, wagonnets, fonderies, laverie, entrepôt et wagons du train sont des éléments
  à sauver, du plus cher au moins cher. Les wagonnets brûlés disparaissent, les tapis se vident. Assurance incendie
  au lycée (comme dans les autres lieux qui brûlent).
- Commandes spéciales de la ville (WhoVille, « la ville de Clairbourg ») : des lingots de fer (et de cuivre si sa fonderie
  est achetée), de 30 à 70 % d'un train plein chacun, 10 minutes (express : 3 minutes). C'est le train qui livre : il
  charge d'abord ce que demande la commande (sans le payer), puis vend le reste comme d'habitude. Cadeau : « la ville paie les
  lingots 2 fois plus cher » (×4 en express). Elle s'affiche sur un tableau bleu à la gare (station « commande », OrderBox, sans case : rien à y déposer ; elle
  ne brûle pas). Essai : livrée en 4 min 46 avec la mine toute équipée.
- Corrigé au passage : placeTo ne connaissait ni le Palais, ni le centre aquatique, ni la mine (« ventes ×2 à la ferme »
  pour une commande du Palais).
- Badges : Coup de pioche (acheter la mine), Toute la mine, Tout roule (toutes les foreuses et tous les wagonnets, à la
  place des employés), Âge du fer (1 000 lingots de fer), Éclat (un diamant), Au service de la ville (10 commandes de la
  ville : Levels « mine.commandes »). Section « La mine » dans la page des badges.
- README FR/EN, aide du lieu, textes anglais. Captures : CAPMINE=3 (avec une commande), CAPMINE=4 (en feu).

## La mine : cadeau de la commande de la ville

« Il n'y a pas de vente à la mine… » : le cadeau « ventes ×2 à la mine » ne voulait rien dire pour elle (c'est le train
qui vend les lingots à la ville). Nouveau cadeau « ville » (giftOf(WhoVille)) : « la ville paie les lingots 2 fois plus
cher » (bandeau « Lingots ×2 », ×4 en express) ; earn() le compte pour tout argent gagné par la mine (le train).

## Palais des Douceurs : caddies et parking comme au supermarché (12/12, demande)

- « Il faut autant de caddies que de places de parking » : jusqu'à 128 caddies (palaisParkMax, les 128 places du
  parking ; 24 achats « Caddies +5 » au lieu de 16). Les 16 premiers gardent leur prix (×1,55), les suivants ×1,2.
- Plus de place au parking ou plus de caddie : le client repart aussitôt, mécontent (réputation −0,02, comme au
  supermarché), sauf si tout est déjà acheté. Le conseil « Parking plein / Plus de caddies » s'affiche aussi au palais
  (compteurs par lieu).

## La bijouterie (22e lieu, après la mine), étape 1 (simulation et dessin simple)

- Décisions (discussion) : 5 zones (or, jade, émeraude, rubis, diamant), seule celle de l'or ouverte à l'achat, vide ;
  10 bijoux par zone (bague, boucles d'oreilles, pendentif, bracelet, chaîne de cheville, broche, collier, montre,
  diadème, parure) : un bijoutier par bijou (son déblocage installe son établi et sa vitrine, l'un après l'autre) ;
  5 vendeurs par zone ; chaque zone a sa caisse (le vendeur encaisse son client) ; pas d'incendie, pas de commandes,
  rien au supermarché ; les voleurs (+50, avec un avertissement à l'achat) à l'étape 3.
- sim/bijou.go : en haut de chaque zone, l'arrière-boutique (deux rangées de 5 établis, couloir au milieu ; la réserve
  à droite : palette d'or, palette de la pierre) ; une cloison avec une porte face à l'allée de service ; en bas, la
  boutique (deux rangées de 5 vitrines, la caisse, 6 chaises), la porte des clients face à l'allée, le parking de la
  zone dessous. Tout le monde se déplace par les couloirs et l'allée (bijRoute).
- Bijoutier : s'il y a de la place dans sa vitrine (5) et de quoi faire son bijou, il va à la réserve, revient,
  fabrique (20 à 90 s), pose le bijou dans sa vitrine. Or : 1 à 4 lingots ; pierres (sauf zone de l'or) : 1 à 5.
- Client : sa voiture, la porte, une chaise. Un vendeur libre prend le client qui attend depuis le plus longtemps (s'il y
  a quelque chose en vitrine) et lui présente chaque vitrine non vide (4 s) : 10 % de chances d'acheter chacun (lycée :
  +1 %/pt, 90 pts au plus). Acheté quelque chose : caisse de la zone, encaissement 5 s, +1 étoile ; rien : −1 étoile ;
  3 min sans vendeur : il part fâché, −1 étoile. Étoiles 0 à 5 → 1 à 6 clients à la fois.
- Le camion de la mine (bijTruck, toutes les 25 s, 60 objets ; points de mécaniciens de la bijouterie) prend l'or et les
  pierres pures dans l'entrepôt de la mine et remplit la palette la moins pleine qui en veut.
- Prix d'un bijou : ce qu'il contient (prix des lingots et pierres de la mine) × 3 × (1 + 0,06 × rang). 50 produits
  ajoutés à la fin de la liste (BijFirst ; NItems = BijFirst + 50).
- Points (déjà en place, la page de l'école sera revue à l'étape 3) : primaire : caisse de chaque zone (+2 %), arrière-
  boutique (marche), camions de la mine ; collège : bijoutiers de chaque zone (vitesse, rentabilité) ; lycée : vendeurs.
- Prix : rang 21, coefficient ≈ 2,946 × 10⁶ (TestPaliers) ; 21 lieux en haut de la carte ; le commissariat a un 9e
  bureau (la bijouterie est un lieu à surveiller).
- Essai (mine et bijouterie toutes équipées, 10 min après 20 min) : les zones montent à 4-5 étoiles, ~37 % des clients
  repartent sans rien (0,9¹⁰) ; l'or de la mine est le facteur limitant (tout est fabriqué dès qu'il arrive).
- Captures : CAPBIJOU=1 (tout équipée, avec sa mine), 2 (tout juste achetée). Dans ce conteneur : Xvfb et un
  ~/.asoundrc « pcm null » (sinon le son fait quitter le jeu ; main.go affiche maintenant l'erreur).
- À venir : étape 2 (dessins), étape 3 (voleurs, page de l'école, badges, aide, README, équilibrage).

## Commissariat : menu des patrouilles plus lisible, avec ascenseur (13/12, demande)

- Les cartes des voitures ont une hauteur fixe (172) au lieu de rétrécir avec leur nombre (avec 5 voitures, les boutons
  débordaient sur la carte suivante) : 3 visibles, un ascenseur (molette, « Haut » / « Bas », glissière) pour les
  autres et pour les voitures à venir. La voiture choisie est entourée de bleu ; l'état est en couleur (vert : en
  patrouille, rouge : sans lieutenant) ; « Lieu 1 / Lieu 2 » sous ses cases.
- Les lieux sont sur 4 colonnes (19 lieux surveillés aujourd'hui) ; s'ils ne tiennent plus, la grille a son propre
  ascenseur. « Rentrer au parking » ne chevauche plus la grille.
- scrollCol (police_ui.go) : l'ascenseur réutilisable. Capture : CAPPOL=4 (tous les lieux et toutes les voitures).

## Palais des Douceurs : plus de clients avec les étals ; les files des caisses (13/12, demande)

- « Tous les étals ouverts, 5 étoiles, et une trentaine de clients » : la limite était fixe (40 + marketing/5), et ceux
  qui retournaient à leur voiture n'étaient pas comptés. Maintenant, comme au supermarché, elle suit les étals ouverts :
  2 clients par étal (PalaisCustPerShelf) × (1 + marketing), au plus 128 (le parking), et tous les clients comptent
  (jusque dans leur voiture), pour ne pas remplir le parking au point de fâcher les suivants. 53 étals : 106 clients.
  Essai (tout équipé, 5 étoiles) : ~65 → ~106 clients, gains +20 %.
- « Augmenter la vitesse des caisses ne change rien » : les points marchent (1,2 s → 0,63 s par article avec 45 pts),
  mais un client n'achète que quelques articles et les 8 caisses n'encaissaient qu'à moitié du temps : la visite (près
  de 2 min de marche dans un palais immense) décide du débit, pas la caisse. Les points ne font gagner que ~2 %.
- Corrigé au passage : le client prenait son ticket de file en choisissant sa caisse, parfois au fond du magasin
  (jusqu'à 9 000 pas) ; la caissière et toute la file attendaient sa traversée. Au palais, il prend maintenant son
  ticket en arrivant au bout de la file (ticket 0 = en route ; ai.go, cQueue). File + traversée : 35 s → 26 s.

## Caisses : le ticket de file partout ; pourquoi les points « Caisses » comptent peu au palais (13/12, question)

- Le ticket de file pris en arrivant au bout de la file (correction du palais) vaut maintenant pour tous les lieux : les
  clients le prenaient de loin (~1 500-1 900 pas dans les petits magasins, ~9 000 au supermarché), et la caissière
  attendait leur traversée.
- Mesures (tout équipé, 0 puis 45 pts « Caisses ») : crèmerie, boulangerie, glacier : une caisse occupée 90-95 % du
  temps, gains +30 à +60 % ; supermarché : 43 articles par client, +90 % ; palais : 7 articles par client, 8 caisses
  occupées à moitié, +6 %. Avec le panier du supermarché au palais (essai, étals remplis à la main) : caisses à 100 %,
  gains ×2 ; mais dans le vrai palais (sa propre fabrication), les étals se vident, les visites s'allongent et les
  gains baissent (5,1 → 4,3 M/s) : question posée avant de le garder (patch de côté).
- Sa réponse : « le joueur n'a qu'à améliorer la vitesse des machines. À ce niveau, son école fonctionne à plein
  régime. » Gardé : un client veut entre 3 et (étals ouverts × 2) articles (53 étals : 55 en moyenne, au lieu de 2 à 6
  produits et 16 objets), 1 à 4 par étal (+ panier moyen), dans un espace puis ses voisins de proche en proche ; le
  reste sans réserver, comme au supermarché. TestPalais donne 100 pts de vitesse aux machines (≈ 9 M/s) et vérifie
  que chaque produit est fabriqué (les vitrines vides sont maintenant normales : tout part).

## La bijouterie, étape 2 : les dessins (13/12)

- Arrière-boutique : établis vus d'un peu au-dessus (plateau, chant et tiroir, pieds, cuir vert, lampe articulée qui
  s'allume quand le bijoutier travaille, loupe sur pied, bigorne, pince, plateau avec un lingot et la pierre de la
  zone ; le bijou en cours scintille sur le cuir). La réserve devient une salle forte : sol d'acier riveté, porte ronde
  du coffre dans le mur du haut ; l'or en lingots empilés en briques, les pierres dans trois plateaux de velours.
- Boutique : vitrines en verre sur un meuble sombre filet d'or, cinq coussins de velours (la couleur de la zone), un
  bijou par coussin qui scintille, reflets et cadre doré ; comptoir de caisse au plateau de marbre (caisse enregistreuse,
  terminal de carte, paquets-cadeaux, bouquet) ; fauteuils de velours capitonnés aux pieds dorés et deux guéridons de
  marbre (fleurs, coupes) ; une pièce maîtresse sous cloche de verre (le diadème de la zone sur une colonne), à droite,
  hors des passages ; tapis rouge de la porte à la caisse ; halos de lustres discrets ; miroirs dorés au mur de droite.
- Côté rue : un auvent à rayures de la couleur de la zone au-dessus de chaque porte, deux jardinières, un lampadaire.
- bijou_draw.go (drawBijDesk, drawBijVitrine, drawBijPallet, drawBijCounter, drawBijChair, drawBijSideTable,
  drawBijCentrepiece, bijShopDecor, bijVault, bijFacade, bijStreetDrawables). Rien de changé dans la simulation.

## La bijouterie, étape 3 : voleurs, école, badges, aide, README, équilibrage (13/12)

- Voleurs (décision : « +50 voleurs avec avertissement ») : la bijouterie compte pour 50 voleurs en ville au lieu de 5
  (BijThieves, bijThieves dans Thieves). Ils y viennent dès le premier bijoutier (eventGroups). Pendant un vol : les
  clients s'en vont sans toucher aux étoiles, bijoutiers et vendeurs lèvent les bras sur place, aucun client ne vient ;
  les voleurs (par la rue, puis la porte de chaque zone : bijRobberRoute) vident la caisse de chaque zone ouverte (une
  minute de gains, comme ailleurs) et raflent les bijoux de chaque vitrine (robBijVit : ce qu'ils auraient rapporté ;
  la vitrine est vide). Bandeau : « Volé (caisses et vitrines) ». Avertissement rouge dans la fenêtre d'achat :
  « Attention : une bijouterie attire les voleurs (50 de plus en ville) ! ». Une patrouille la protège. Test
  TestBijouterieVol (55 cibles quand tout est équipé : 5 caisses et 50 vitrines).
- Page de l'école : une colonne par zone (son nom sur un bandeau de sa couleur), sur les trois onglets : primaire, la
  caisse de chaque zone, puis « TOUTE LA BIJOUTERIE » (marche, camions de la mine : départs, charge) ; collège, vitesse
  puis rentabilité des bijoutiers ; lycée, les vendeurs. BijPointZone ; icônes (bijoutiers : cuisine ; vendeurs :
  clients ; marche : gens).
- Badges : placeBadges (Premier éclat, Toutes les vitrines, Vendeurs au complet, Premier client, Bonne adresse — 1 000
  clients —, Bijouterie étoilée) et trois à elle : Bague au doigt (500 bagues en or), Parure de diamants (une),
  Cinq écrins (les cinq zones à 5 étoiles en même temps). Section déjà dans la page des badges, gains déjà là.
- Aide (place_help.go), README FR/EN (après la mine), anglais (dont les noms de zones en majuscules).
- Équilibrage (tout équipé, 10 min) : sans points d'école, l'or de la mine (15 lingots/min) ne suffit pas aux 50
  bijoutiers (environ 125/min) : bijouterie + mine ≈ 7,5 M/s, des zones à 0-1 étoile. Avec 100 points partout (mine
  et bijouterie) : 90 lingots/min, les cinq zones à 5 étoiles, ≈ 1,1 × 10⁸/s. Comme au palais : c'est l'école qui
  fait tourner la bijouterie (rien changé aux quantités d'or).
- Aide (13/12, « je ne comprends pas : une patrouille de police protège la bijouterie ») : la phrase dit maintenant comment faire (au commissariat, envoyer une voiture patrouiller à la bijouterie, menu des patrouilles).

## La mine d'argent, le train des bijoux, les trains à wagons (13/12)

Demande : « Il faut des drones à la fonderie, qui remplissent des trains, qui livrent à la bijouterie. Ça peut être une
seconde voie, spécialement faite pour ça. Ajouter la mine d'argent (entre le cuivre et l'or) et une zone entière dédiée
à l'argent dans la bijouterie. De plus, les bijoux de haute qualité sont composés d'un mélange d'or, d'argent et de la
pierre précieuse de la zone. Cases d'agrandissement des fonderies comme les machines dans les autres lieux. Case pour
agrandir le train (plus de wagons : d'abord un seul, cinq maximum). Points primaires pour agrandir la contenance des
wagons et la vitesse du train. » Puis : « La route à la mine ne sert à rien, du coup. »
Décisions : les deux trains marchent ainsi ; la zone de l'argent d'abord, puis l'or, puis les pierres ; les 5 plus
beaux bijoux des pierres mêlent or + argent + pierre ; tout passe par le train (le camion disparaît).

- Sa question : « À quoi servent les cases "wagon +1" vu que des points primaires agrandissent déjà la charge et la
  vitesse des wagons ? » Les points des wagonnets (grottes → fonderies) n'ont rien à voir avec le train de la ville ;
  la case s'appelle maintenant « Train de la ville : wagon +1 ».
- La mine d'argent : 9e grotte, entre le cuivre et l'or (MineSilver = 3 ; l'or 4, les pierres à partir de 5). Mine
  plus large (10 900). Ses produits (minerai, lingot d'argent) et les 10 bijoux d'argent ont leurs numéros APRÈS les
  50 bijoux (items.go) : les numéros des anciens produits ne bougent pas (sauvegardes). Le charbon dessert quatre
  fonderies (mineSmelters ; la part de chacune à l'aller était calculée pour 3 : corrigé), la ligne passe sous trois
  ponts. L'or demande d'abord la fonderie d'argent. Prix : extension["mine"] (les anciens prix ne bougent pas).
  Badge « Vif-argent » (500 lingots d'argent).
- Fonderies : une case « Stock » (comme les machines ailleurs ; depuis 4.1 il n'y a plus de niveaux) : +20 minerais
  et +20 charbons par niveau.
- Les trains : d'abord 1 wagon, 5 au plus (TrainCars) ; points du primaire : contenance (30 par wagon, +1 par point)
  et vitesse (+3 % par point : il roule plus vite et revient plus tôt). Train de la ville : points pts_train_vit et
  pts_train_cap à la mine ; ses anciens wagons au-delà de 5 sont remboursés au chargement (au niveau 8 il emportait
  150 lingots, autant qu'avec 5 wagons de 30).
- Le train des bijoux (sim/bijtrain.go, bijtrain_draw.go) : à la mine, la route est remplacée par la seconde voie. Un
  drone par case de l'entrepôt (argent, or, pierres : case d'achat sous la case) charge le train à quai, seulement ce
  dont les réserves ont besoin. Plein, ou quand les drones n'apportent plus rien (après 20 s au moins à quai), il part ; il arrive par une
  voie derrière la bijouterie, s'arrête à la trappe de chaque zone (une goulotte descend à la réserve) et y laisse sa
  part (partagée avec les zones suivantes), puis revient. Case « Train des bijoux : wagon +1 » au début de cette voie.
  Les anciens points des camions de la bijouterie (mêmes clés) sont devenus ceux du train. Pendant un vol, il attend.
  À la sauvegarde, ce que portent le train et les drones retourne à l'entrepôt de la mine.
- La zone de l'argent (bijouterie) : la première (offerte à l'achat), puis l'or (à acheter), puis les pierres. Les
  parties en cours gardent leur zone de l'or (migr.argent) et reçoivent les drones des machines déjà achetées
  (migr.bijtrain), pour être livrées comme avant. Dans les zones de pierres, la réserve a trois palettes (or, argent,
  pierre) ; broche, collier, montre, diadème et parure y demandent autant d'argent que d'or (BijNeeds, BijFine), leur
  prix monte d'autant. Les numéros des bijoux passent par BijZones[z].Base. Badges : « Argenterie » (200 bagues en
  argent) ; « Cinq écrins » devient « Six écrins ». Prix : extension["bijouterie"].
- Au passage : les vendeurs de la zone du diamant étaient habillés comme des bijoutiers (numéros de tenue qui se
  chevauchaient) ; les cases de l'entrepôt de la mine étaient coupées à 40 au chargement d'une partie. Corrigés.
- Mesure (tout équipé, sans points d'école) : le train fait un tour en 2 min 20 environ et apporte 55 à 70 lingots et
  pierres ; c'est la production d'or de la mine (le charbon) qui limite, comme avant.

## 12/12 (suite) — Des drones chargent aussi le train de la ville

- Elle ne voyait pas les drones (« Où sont les drones qui transportent les marchandises des machines aux trains ? ») :
  leurs cases n'apparaissaient qu'avec la bijouterie. Maintenant : « on devrait les voir depuis le début ».
- Le train de la ville est chargé par les drones du fer et du cuivre (MineToCity, MineHasDrone ; stepMineDrones sert
  les deux trains ; mineCityLoad : la commande de la ville d'abord, sinon vendu). Les rampes (tapis) des entrepôts
  jusqu'au quai sont retirées (« Des drones transportent les marchandises »).
- Les cases « Drone » se voient dès que la machine est construite ; celles du train des bijoux restent grisées
  (« Il faut la bijouterie », DroneLock) tant qu'elle n'est pas achetée. « Les drones doivent être achetables, pas
  donnés » : aucun n'est offert (la migration migr.bijtrain, qui en offrait en version 99, n'en donne plus ; ceux
  déjà reçus restent). Sans drone, le train de la ville repart vide.
- « Les trains doivent rester un peu en gare pour laisser le temps aux drones de les remplir » : ils restent au moins
  20 s à quai (TrainDwell), partent plus tôt s'ils sont pleins, plus tard tant qu'un drone vole vers eux.
- La case « Train de la ville : wagon +1 niv. 2 » était illisible (titre trop long, écrit tout petit) : un titre
  trop long avec « : » s'écrit sur deux lignes (« Train de la ville » / « Wagon +1 niv. 2 »).
- Captures : CAPMINE=5 = la mine équipée, sans drones (leurs cases), entrepôt et wagons à moitié.
- Bijouterie : la case d'embauche s'appelle « Vendeur +1 » (et non « Ouvrier +1 »), comme « Coiffeur +1 » au salon.

## 12/12 (suite) — Bijouterie : les ouvriers de l'arrière-boutique ; points des trains ; lisibilité

- Demande : « il y a les vendeurs, qui accueillent les clients, tentent de leur vendre des choses et les encaissent, et
  les ouvriers, dans l'arrière-boutique, qui apportent les matières premières aux bijoutiers et remplissent les
  vitrines ». Décisions : 5 ouvriers par zone ; sans ouvrier, les bijoutiers attendent ; rien n'est offert aux parties
  en cours.
- BijWorker (sim/bijou.go) : libre, il porte d'abord un bijou fini à sa vitrine (le plus proche), sinon il sert un
  bijoutier qui attend (de quoi le faire à la réserve, de la place dans la vitrine en comptant ce qu'on y porte) :
  réserve → à côté du bijoutier (BijHandAt) ; le bijoutier fabrique sans quitter son établi, puis garde le bijou en
  main jusqu'à ce qu'un ouvrier vienne le chercher. La rentabilité (collège) joue toujours à la réserve.
- Case « Ouvrier +1 » (clé arriere_<zone> : « ouvriers_<zone> » était déjà celle des vendeurs, teamKey) en haut de
  l'arrière-boutique, à gauche de la réserve ; mêmes prix que les vendeurs. Ils attendent entre les établis du bas et
  la réserve (BijWorkerRest), en salopette bleue (Look ≥ 20000, bijouLook).
- « Les points Train des bijoux, vu que rien ne part de la bijouterie » : ils rejoignent ceux de la mine, renommés
  « Trains : vitesse / wagons » (demande), qui valent pour les deux trains. Les points déjà placés à la bijouterie
  s'ajoutent à ceux de la mine au chargement (migr.trainpts) : rien n'est perdu.
- Page des points : une phrase trop longue pour deux lignes (cartes étroites de la bijouterie, « Chaque bijou présenté a
  plus… » illisible) passe sur 3 à 5 lignes, le nom et la valeur remontent ; les cartes de la bijouterie montent
  jusqu'à 200 de haut (le texte ne grossit pas au-delà de 150/128).
- Dézoom : la bijouterie recule jusqu'à 0,2 comme le parc, le zoo, le centre aquatique et la mine.
- Mine : points du primaire « Drones : vitesse » (+3 % par point) et « Drones : charge » (+1 lingot ou pierre par point,
  10 au départ ; MineDroneCapAt), pour les drones de l'entrepôt (pts_dr_vit, pts_dr_cap). Le bas du tableau des points
  de la mine passe sur deux rangées (fonte et lavage ; trains et drones).

## 12/12 (suite) — Restaurant japonais (23e lieu) ; tapis de la mine ; cartes des points

- Demande : « ni entrée, ni dessert. Les clients choisissent [étoiles] plats parmi ceux proposés » ; un ordre de
  préférence au hasard parmi les 15 plats ; le client attend ses N premiers ; trop long : il oublie sa préférence et
  passe à la suivante (il paie, mais il est moins content) ; moins de N plats : il prend deux fois le même. Clients =
  5 + 5 × étoiles (30 au plus). Ni serveurs ni commis : les chefs vont chercher leurs ingrédients, les plats partent
  en salle sur des tapis roulants. Cuiseur à riz toujours allumé, branché sur la réserve de riz (les chefs prennent le
  riz cuit à sa sortie) ; distillerie de saké branchée sur la réserve, qui pose le saké sur le tapis.
  Réponses : comptoirs à tabourets ; un chef par plat ; le saké, une boisson en plus ; caisse à la sortie.
  « Il brûle, il peut se faire voler, il reçoit des commandes des particuliers, de l'école, du commissariat, de la
  caserne et de la prison. »
- sim/japon.go : 16 palettes « réserve » (quais depuis la ferme, la ferme exotique, la crèmerie, le port, la
  boucherie), 15 plans de travail, le tapis en boucle (un plat qui a fait 3 tours est jeté), 30 tabourets autour de
  5 doigts du tapis (6 au départ, case « Tabourets »), caisse à la sortie (caissière ou toi ; 2 min sans personne :
  le client part fâché sans payer). Plat préféré servi : +bonheur ; plat de repli : −bonheur ; le bonheur fait la
  réputation. Prix : plat k = 1,2·10⁷ × 1,13^k, saké 5·10⁶ (≈ 2 fois la bijouterie complète). Paliers : 5,573·10⁴.
- Zones chaudes : cuiseur, distillerie, chefs des plats cuits (brochettes, canard, nems). Commandes : particuliers,
  cantine (5 plats), commissariat, caserne, prison. 20e lieu surveillé : pas de bureau de plus, mais une 6e voiture.
- Quais : la crèmerie s'élargit (4150) pour 8 quais ; le compost du port passe à gauche du 6e quai. Les quais
  affichent « → restaurant japonais » (et crêperie, pizzeria, zoo, qui s'affichaient avec leur identifiant).
- Aide d'un lieu : le texte rapetisse (jusqu'à 17) s'il déborde.
- Mine : « la vitesse des tapis roulants doit accélérer en même temps que la vitesse de fonte » : les tapis des
  fonderies (et de la laverie) vont à la vitesse de leur machine.
- Points : sur une carte étroite, la valeur verte (rentabilité de la bijouterie) n'affiche plus que « → nouvelle
  valeur » quand l'ancienne et la nouvelle ne tiennent pas ensemble.

## 12/12 (suite) — Case « wagon » du train des bijoux à la mine ; chemin des pompiers

- « Déplace l'autre case à la mine, c'est plus logique de l'agrandir là-bas » : la case « Train des bijoux : wagon +1 »
  quitte la bijouterie pour la mine, juste sous celle du train de la ville (clé mine.train_bijoux ; elle n'apparaît
  qu'une fois la bijouterie achetée). Les wagons déjà achetés passent à la mine au chargement (migr.bijwagon). Prix
  inchangé (base 14 000 au barème de la mine : ≈ 8,9·10⁷ le premier wagon, contre 8,8·10⁷ avant).
- « Puisqu'il n'y a pas de route à la mine, par où arrivent les camions de pompiers ? » (ils apparaissaient sur les
  voies) — « un chemin de terre réservé aux pompiers (car le joueur a amélioré ses camions) » : MineFireBot,
  MineFireLane, MineFirePad (sim/mine.go). Le chemin vient d'en bas à gauche, traverse les deux voies par un passage à
  niveau et finit sur une aire au-dessus de l'enseigne « LA MINE », avec un panneau « Réservé aux pompiers » ; les
  camions s'y garent et arrosent (fireDrawables). Captures : CAPFEUT=10 laisse brûler 10 s (les camions arrivent à 8 s).

## 12/12 (suite) — Le saphir remplace le jade (mine et bijouterie)

- « Remplace à la mine et à la bijouterie la jade par des saphirs » : grotte, sources, laverie (« Laverie : saphirs »),
  pierre brute et pure (SaphirBrut, Saphir : mêmes places dans la liste des objets, mêmes prix), points
  (« Saphirs : rentabilité »), zone de la bijouterie et ses dix bijoux (« Bague saphir »…), aides, README, en.txt.
  Couleur bleu saphir (0x2f5fc8 ; la zone : 0x23489a / 0x4a7fe0 / 0xe6ecf7) ; la pierre pure est taillée en facettes
  comme les autres (le cabochon du jade n'est plus utilisé). L'identifiant interne reste « jade » (clés zone_jade,
  laverie_jade, pts_jade_…) : les sauvegardes se chargent sans rien perdre.

## 12/12 (suite) — Incendie : la caissière d'une caisse brûlée puis rachetée

- Signalé au Palais des Douceurs : « les caissières sont sauvées […] mais lorsqu'on rachète les caisses, elles
  fonctionnent sans qu'une caissière n'apparaisse ». Pendant l'incendie, la caissière se cache au vestiaire ; à la fin,
  burn() renvoyait les caissières (Cashier = nil, puis réembauche visible) seulement aux caisses encore debout
  (Registers() ne liste que les caisses construites). Celle d'une caisse brûlée restait cachée : la caisse rachetée
  encaissait avec une caissière invisible. burn() remet maintenant à zéro les caissières de toutes les caisses.
  Test : TestIncendieCaisseRachetee. (Une partie déjà touchée se répare en la rechargeant : les caissières ne sont
  pas enregistrées, elles reviennent au chargement.)

## 13/12 — Topaze et obsidienne ; laveries ; japonais ; commissariat ; parking de la bijouterie

- Incendies : elle croyait que chaque lieu pesait 50 « points de feu » et demandait 2 × le nombre de zones chaudes.
  En fait un lieu pèse déjà 10 × ses zones chaudes (les groupes d'événements pèsent 50) : « Garder 10 par zone ».
  Rien ne change.
- Mine : le topaze (pierre jaune, 2 pour 1) avant le saphir, qui passe à 3 pour 1 ; l'obsidienne (pierre noire,
  8 pour 1) juste avant le diamant. Chaîne : fonderie d'or → laverie des topazes → saphirs → … → rubis →
  obsidiennes → diamants. Nouveaux objets en fin de liste (TopazeBrut, Topaze, ObsidienneBrute, Obsidienne et leurs
  bijoux, BijTopFirst, BijObsFirst) ; la mine s'élargit à 13 100. Prix (« entre l'or et le saphir », l'obsidienne
  entre rubis et diamant) : extension de la mine et de la bijouterie remontée pour garder les anciens prix (TestPaliers).
- Laveries : « 10 points = 0,1 plus rentable, quelle que soit la pierre », « jusqu'à 1 pour 1 » : −0,01 par point,
  au plus (Ratio − 1) × 100 points (MineTriMaxOf). Les points du saphir au-delà du nouveau maximum sont rendus au
  chargement (migr.minetri).
- Bijouterie : zones topaze (après l'or) et obsidienne (après le rubis), huit en tout ; couleurs dans bijThemes.
  La page des points défile horizontalement (6 zones visibles ; ◀ ▶, molette, barre de position).
  TestBijouterieVol : les voleurs visitent au moins la moitié des cibles (8 zones : plus de cibles).
- Restaurant japonais : tabourets achetés un par un (« Tabouret +1 », base 30 000 ; les niveaux déjà achetés × 3 au
  chargement, migr.japtab) ; la distillerie à saké achetable dès le début ; une route au nord (JapRoadY) où les camions
  livrent ; les chefs reculés de 60 pour qu'on voie le nom des plats ; jamais plus de plats d'une sorte sur le tapis
  que de clients possibles (JapMaxClients), saké compris.
- Commissariat : l'aile droite ne prend plus la largeur des bureaux (polLeft / polRight) : la salle de pause touche
  les cellules de garde à vue, l'intérieur ne grandit plus avec le parking.
- Parking de la bijouterie : « les voitures se croisent difficilement et n'avancent pas » (une seule allée de 16 000
  de long, dans les deux sens). Plus haut (BijParkBot), avec une double voie au centre : on arrive par la voie du bas
  (vers la droite, comme sur la route), on repart par celle du haut (vers la gauche). Chaque zone a sa sortie et son
  entrée, à sa gauche (BijParkExit, BijParkEntry) : une voiture n'entre et ne sort que par sa zone (bijSpawn,
  bijDepart). Flèches au sol, ligne jaune au milieu ; drawParking laisse la bijouterie dessiner le sien.
- Durée d'un incendie (après discussion) : un vol dure 1 minute par lieu possédé, mais l'incendie durait toujours
  1 minute. Maintenant : 10 secondes par zone chaude, 1 minute au moins (FireTimeOf, sim/fire.go). Pizzeria, mine,
  boucherie, domaine : 1 min ; boulangerie 1 min 10 ; japonais 1 min 20 ; pâtisserie, crêperie 1 min 30 ; Palais des
  Douceurs (54 zones) 9 min. « Les temps me conviennent. » Les pompiers sauvent toujours le même nombre d'éléments.

## 13/12 (suite) — L'antivirus d'un testeur bloque le jeu

- « Mon testeur (PC) indique que le jeu est impossible à télécharger, son antivirus le considère comme vérolé. »
  Fausse alerte classique : exe non signé, écrit en Go et allégé (-s -w), sans réputation. Décidé : « fais l'exe non
  allégé et la carte d'identité ». L'exe Windows est fabriqué sans -s -w (release.yml, CLAUDE.md ; le wasm garde
  -s -w). La carte d'identité passe de winres/app.rc (supprimé) à winres/winres.json (go-winres, pur Go) : icône,
  CompanyName, LegalCopyright, InternalName, Comments (le lien du code source) ; la release régénère
  rsrc_windows_amd64.syso avec la vraie version (1.0.<n° de release>.0). Pas de manifeste (Ebitengine règle seul la
  netteté sur les écrans haute résolution). Reste possible : signaler le faux positif à l'éditeur de l'antivirus.

## 13/12 (suite) — Le maneki-neko du restaurant japonais

- Elle envoie un dessin de maneki-neko : « le chat, pour décorer le restaurant japonais ». drawManekiNeko
  (japon_draw.go) : chat calico assis (blanc, taches rousses et grises, oreilles roses), yeux fermés et souriant,
  collier rouge et grelot d'or, pièce d'or (koban) dans la patte gauche, la droite levée qui se balance. Un grand sur
  un socle de pierre devant la vitrine, à droite de la porte ; un petit sur le comptoir de la caisse (il remplace le
  chat rudimentaire d'avant). Décor seulement : rien ne change dans la simulation.
- Puis trois images « pour te donner des idées » (lanternes, cerisier, torii, éventails, darumas…). Ajouté, en
  restant aéré : un torii rouge devant la porte, au-dessus du chemin des clients (drawJapTorii) ; un cerisier en fleurs
  en face du maneki-neko, ses pétales qui tombent et une lanterne à une branche (drawJapSakura) ; les lanternes de
  l'enseigne redessinées (rondes, nervures, chapeaux noirs, nœud, pompon : japLanternR) ; dans la salle, à gauche
  (la file de la caisse est à droite), un grand éventail au soleil rouge sur son pied et deux darumas sur une
  étagère. Pas retenus (pour l'instant) : carpe koinobori, guirlande de lanternes à kanji, tableau du mont Fuji.

## 13/12 (suite) — La salle du japonais remplie ; le japonais en pause jeu fermé

- « Le restaurant reste trop vide. Remplis les endroits avec des objets à l'intérieur. » Ajouté (japon_draw.go, décor
  seulement) : un bassin de carpes koï (elles tournent, nénuphars) à gauche des comptoirs ; trois tables basses et
  leurs coussins avec un service à thé ; quatre bonsaïs sur leur meuble ; des tonneaux de saké empilés et un paravent
  au mont Fuji à droite ; une guirlande de lanternes (rouges et crème, un caractère à l'encre) le long du mur du bas,
  sauf devant la porte. Les allées (tatamis), le chemin des clients et la file de la caisse restent libres.
- « Le restaurant japonais, tout comme la pizzeria ou la crêperie, doit se mettre en pause lorsque le joueur quitte le
  jeu » : son revenu est retiré du revenu hors ligne (RateOffline, sim/game.go) et ses points « clients fidèles »
  ne comptent plus hors ligne (Restore, sim/save.go). Aide : « n'est ouvert que quand tu joues ».

## 13/12 (suite) — Le cadeau du garagiste accélère aussi les trains et les drones de la mine

- Question : le garagiste accélère-t-il trains et bateaux ? Les bateaux de la ferme exotique, oui (ce sont ses camions,
  même minuteur) ; ceux du port ont le cadeau du marin. Les trains et les drones de la mine, non (un oubli : le cadeau
  annonçait « camions et drones »). « Fais les deux » : boostF("garage") dans MineTrainSpeed, BijTrainSpeed et
  MineDroneSpeed ; le cadeau devient « Camions, trains et drones ×n ».

## 13/12 (suite) — Points de la bijouterie : chaque carte à la couleur de sa pierre

- « Quand on clique sur les flèches pour voir les autres pierres précieuses, rien ne bouge en bas (puisque tout est à
  zéro ou au même point), alors on a l'impression que ça ne fait rien. » Les cartes d'une zone prennent la couleur de
  sa pierre (fond teinté, bande de gauche), comme l'en-tête de leur colonne : en faisant défiler, on voit les couleurs
  glisser. Sur ces cartes étroites, le titre descend un peu (il touchait le petit dessin). (Un essai avec le nom de la
  zone écrit dans la carte chevauchait la valeur : abandonné, l'en-tête de couleur le dit déjà.)

## 13/12 (suite) — Le journal en notation scientifique ; plus de réputation à la mine

- « Dans le journal, la quantité volée doit être indiquée en notation scientifique lorsqu'elle dépasse 1 million, comme
  toutes les autres valeurs monétaires » : moneyText (sim/gifts.go), qui écrit l'argent dans les phrases de la
  simulation (journal des vols, commandes livrées, caisses et vitrines raflées), passe à « 1,2 × 10⁶ € » dès le million
  et groupe les milliers en dessous (12 500 €), comme money(). Les lignes déjà écrites dans le journal ne changent pas.
- « La réputation dans la mine ne renvoie à rien. Il faut l'enlever » : la mine rejoint NoRep (sim/place.go) : plus
  d'étoiles en haut de l'écran ni sur la carte de la ville.

## 14/12 — Projet (pas encore codé) : herboristerie, pharmacie, hôpital

Sa demande, pour mémoire (« on y va tranquille, étape par étape » : d'abord l'herboristerie) :
- **Herboristerie** (après la pâtisserie) : champ d'argan → presse → huile d'argan ; herbes qui poussent derrière la
  boutique (menthe, basilic, ciboulette, passiflore, verveine, estragon, thym, laurier, lavande, citronnelle,
  arnica…) ; vendues fraîches pour celles qui se mangent telles quelles (menthe, basilic, ciboulette, estragon, thym,
  laurier) ; crèmes, tisanes, huiles essentielles ; cinq caisses et leur caissière ; des ouvriers ; une vingtaine de
  produits (propositions demandées).
- **Pharmacie** (après le parc d'attractions) : laboratoires en arrière-boutique (paillasses + laborantins) qui
  créent des médicaments aux noms inventés. 1re paillasse et son laborantin offerts, avec des plantes de
  l'herboristerie (passiflore, verveine…) → 1er médicament. Les 9 autres (points université) transforment des plantes
  rares, une toutes les 5 min. Plantes rares rapportées par des explorateurs (points collège : 500 le 1er, +500
  chacun, 10 au plus ; 10 min par plante ; 100 points collège = −30 s, 1 min au moins). Boutique : 2 caisses,
  pharmacien et pharmacienne (points université : 10 et 20), pas d'étal, des armoires à médicaments ; ils vont
  chercher les 1 à 5 médicaments de chaque patient ; s'il en manque, le client paie ce qu'il a et repart mécontent ;
  clients selon la réputation.
- **Hôpital** (rangée du bas, après la caserne ; possible dès le parc d'attractions, « la ville devient grande ») :
  directeur (100 points), salle d'attente, infirmiers (points lycée) qui accueillent, interrogent et orientent les
  patients (besoin : cœur, dent, main, pied, poumon, cerveau, œil, estomac, foie, grossesse…). Une salle par
  spécialité (bureau à acheter, médecin à 100 points université) ; 10 % de chances de guérir, +30 % par demande du
  médecin satisfaite (3 demandes tirées parmi les possibles, pas parmi les possédés) : médicaments de la pharmacie
  (apportés par les infirmiers), scanner, IRM, radio (plus rapides avec des points du primaire), prise de sang et son
  petit labo (un employé par poste), chirurgie (chirurgien), accouchement (gynécologue) ; matériel cher, employés en
  points lycée.
- **Épidémies** (dès le parc) : événement dans chaque lieu, poids = nombre d'employés du lieu × facteur
  épidémiologique ; le lieu ferme 5 min, tout le monde sort. Facteur = nombre de lieux ouverts en haut à l'ouverture de
  l'hôpital ; −0,1 par patient guéri, +1 par nouveau lieu, jamais sous 0,1, affiché à l'hôpital. Patients : proposé
  [nombre total d'employés de la ville] par heure. Tout reste à discuter.

## 14/12 — L'herboristerie (14e lieu, entre la pâtisserie et le parc d'attractions)

Première étape du projet ci-dessus. `sim/herbo.go`, `herbo_draw.go`.
- **Une boutique et ses champs derrière**, bâtie comme la ferme exotique : une caisse et sa caissière (une seule,
  « comme dans les autres lieux du genre »), des étals, des clients, des commandes de particuliers, des drones, des
  camions. Quatre espaces, chacun avec ses ouvriers (autant que de champs et de machines) :
  - **Aromates** (vendus frais) : basilic (offert avec la boutique : la pizzeria en a besoin), menthe, ciboulette,
    estragon, thym, laurier.
  - **Tisanes** : verveine, citronnelle, passiflore, camomille (ne se vendent pas) → séchoir à verveine, mélangeurs
    verveine-citronnelle, « Nuit calme » (passiflore + verveine), camomille-miel. Le **miel vient de ma ferme**
    (nouveau quai `quai_herbo`, entre la boulangerie et la crèmerie) sur une palette, sous trois ruches de décor.
  - **Huiles essentielles** : lavande, eucalyptus, romarin → trois alambics de cuivre ; l'ensacheuse (sachets de lavande).
  - **Soins** : champ d'argan → presse (3 flacons par noix : elle nourrit cinq débouchés) ; crème au souci, baume à
    l'arnica, crème de nuit (argan + lavande : le champ de lavande est partagé), savon (huile d'argan seule : avec
    les soucis, la machine la plus loin n'était jamais servie), coffret bien-être (crème de nuit + savon + huile
    essentielle de lavande : l'alambic à lavande est partagé).
  - 20 produits vendus, tous aussi au supermarché (nouvel espace « Herboristerie », rayons ¼ et magasiniers ½ du prix
    du lieu, comme les autres).
- **Basilic → pizzeria** : chaque pizza en demande (son quai, une palette de plus dans la cuisine ; les recettes
  demandent l'herboristerie). Voulu : ça change la suite (elle recommencera sa partie quand pharmacie et hôpital
  seront là). **Menthe → glacier** : la glace à la menthe (9e fabrique ; le glacier passe à cinq fabriques par rangée
  et s'élargit ; un 9e serveur ; `extension["glacier"]`). Le thym et le laurier attendent le futur restaurant de la mer ;
  la menthe et la ciboulette ne vont pas au restaurant japonais (elle préfère y servir le thé de la ferme exotique :
  à faire plus tard).
- **Prix** : un lieu inséré après la pâtisserie : tous les lieux suivants coûtent deux fois plus (TestPaliers mis à
  jour, coefficient de l'herboristerie : 290,5). Accepté (« Son apparition change tous les prix qui suivent »).
- Points d'école : agronomes (champs), mécaniciens (machines : vitesse et rentabilité), caisse, drones, camions.
  Les alambics sont des zones chaudes (incendies). Badges : Herboriste en herbe, Toutes les herbes, Herboristes au
  complet, Herboristerie réputée, L'heure de la tisane, Parfum de Provence, Bien-être.
- Colonnes de 400 (la case « Stock + » de chaque machine tient avant la suivante) ; les colonnes sans champ ont des
  pots et des bouquets qui sèchent. Captures : `CAPHERBO=1` (toute équipée) ou `2` (tout juste achetée).

## 14/12 (suite) — Herboristerie aérée, miel de la ferme, thé du restaurant japonais

Demandes après le premier essai : « Aère davantage l'herboristerie qu'on puisse passer entre les objets sans passer sur
des cases d'achat. Le miel doit venir de la ferme, pas être fait sur place. Oui pour le thé. » Puis : « élargis les
trois derniers champs pour qu'ils remplissent tout l'espace à eux trois ».

- Colonnes de 520 (au lieu de 400) : après la case « Stock + » de chaque machine, une allée libre pour passer.
  Allées entre espaces de 280 : l'embauche des ouvriers d'un espace y est, à gauche de l'espace, à hauteur des champs
  (avant : sur le chemin entre les champs et les machines). L'herboristerie fait 12 520 de large.
- Plus de ruches dessinées (on croyait que le miel était fait sur place) : la colonne de la palette du miel a des pots
  comme les autres colonnes sans champ ; l'aide dit « Le miel n'est pas fait ici : il arrive en camion de ma ferme ».
- Soins : les trois champs (argan, souci, arnica) se partagent tout le haut de l'espace (≈ 900 de large, 10 colonnes
  de plants au lieu de 3) ; les pots n'y sont plus.
- Bug : l'aide « remplis son quai « → erboristerie » » (le nom coupé après « L' ») : à l'herboristerie, elle dit
  maintenant de récolter un champ mûr.
- Restaurant japonais : la **théière**, dernier achat (après le chef des nems au poulet), à droite contre le tapis, en
  face du distilleur. Branchée sur une 17e palette (le thé de la ferme exotique, par son quai « → restaurant
  japonais »), elle fait 3 tasses de thé vert par boîte et les pose sur le tapis ; chaque client en boit une s'il en
  passe une (6 000 000, en plus de ses plats et de son saké). Jamais plus de tasses sur le tapis que de clients qui
  n'ont pas encore bu leur thé (sinon elles prenaient la place des plats). Prix : 1,6 M avant coefficient (plus cher
  que le dernier chef) ; `extension["japon"]` monte d'autant, les autres prix ne bougent pas. Point d'école
  « Théière : vitesse » (pts_mac_the), badge « Cérémonie du thé » (1 000 tasses), zone chaude (incendies).
- Puis : « La théière doit être achetable dès le début, comme le distilleur à saké. Chaque client en prend un en plus
  de ses plats et de son saké. » La théière passe en tête des déblocages, juste après le distilleur, sans rien
  attendre (le premier chef non plus) ; chaque client boit une tasse en plus de ses plats et de son saké.

## 15/12 — La pharmacie

Sa demande : la pharmacie, après le parc d'attractions. Des laboratoires en arrière-boutique (la première paillasse et
son laborantin offerts, elle utilise la passiflore et la verveine ; les neuf autres transforment des plantes rares),
des explorateurs achetés avec des points du collège (500, 1 000… 5 000, 10 au plus ; 10 minutes par plante ; 100 points
= −30 s, 1 minute au moins), des paillasses et laborantins contre des points d'université, deux comptoirs, le
pharmacien (10) et la pharmacienne (20) contre des points d'université, pas d'étal mais des armoires, des patients qui
demandent 1 à 5 médicaments (s'il en manque : il paie ce qu'il a eu et repart mécontent), des clients selon la
réputation. Réponses à mes questions : les patients demandent ce dont ils ont besoin, parmi les dix, sans regarder ce
que la pharmacie a ou sait faire ; il faudra des drones et des camions vers l'hôpital, qui aura besoin des
médicaments (pas encore construit : ils viendront avec lui).

- Les dix remèdes (noms inventés) : Sérénix (passiflore + verveine, comprimés calmants), Brumaline (orchidée des
  brumes, sirop contre la toux), Argentol (mousse d'argent, pommade cicatrisante), Dragonine (racine de dragon,
  fortifiant), Givrex (fleur de givre, fièvre), Cimalgine (lys des cimes, maux de tête), Solaris (fougère solaire,
  vitamines), Ambrazol (champignon d'ambre, digestion), Azurol (lotus azur, collyre), Nacrelle (baie de nacre,
  allergies). Prix : Sérénix 15 000, puis 60 000 × 1,35 par remède ; les plantes 500 (elles ne se vendent pas).
- sim/pharma.go. Les laboratoires : deux rangées de cinq paillasses (une machine de l'atelier, avec sa réserve de
  plantes au-dessus et son laborantin : équipes « labo_1 » à « labo_10 », un laborantin par paillasse). Le Sérénix :
  20 s par boîte. Une plante rare : 5 minutes de travail, 10 boîtes (Machine.Yield ; la condition « la sortie a la
  place » tient maintenant compte du Yield, pour tous les lieux : Pile + Yield ≤ PileMax).
- Les paillasses 2 à 10 s'achètent avec de l'argent (20 000 × 1,6 par paillasse, avant coefficient) ; leurs laborantins
  10, 20… 90 points d'université. Coefficient (TestPaliers) : 1 089 ; tous les lieux suivants doublent (huilerie 3 735,
  pizzeria 6 027…).
- Les armoires (une par remède, 20 boîtes, « Armoires + » jusqu'à 100) sont dans le mur entre les laboratoires et la
  boutique : on les remplit par derrière (zone côté laboratoire), on s'y sert côté boutique.
- Les comptoirs : sans pharmacien, c'est le joueur, debout sur la case verte derrière le comptoir, qui sert (il va
  chercher chaque remède, puis encaisse). Le pharmacien tient le premier comptoir, la pharmacienne le second : ils
  vont aux armoires, reviennent, encaissent. Tout eu : réputation +, sinon −. Trop d'attente (150 s) : il part fâché.
  Patients : 2 + 2 par étoile (12 au plus), en voiture par le parking.
- Les explorateurs partent du camp, à gauche (tentes, feu de camp), par un sentier vers le nord ; chacun rapporte la
  plante rare qui manque le plus aux paillasses achetées (aussi pendant l'absence : PharOffline).
- La passiflore et la verveine : l'herboristerie a deux réserves (« Réserve : passiflore (pharmacie) », 30, remplies par
  l'équipe des tisanes, rien à vendre) et un quai « → pharmacie » ; le camion arrive par la route du nord, au-dessus des
  laboratoires. Les étagères de réserve (partout) montrent maintenant l'icône de ce qu'on y range, même vides.
- Pas de rayon au supermarché, pas de voleurs ni d'incendie pour l'instant ; commandes des particuliers seulement.
  Points d'école : paillasses (vitesse, rentabilité), marche, mains, service aux comptoirs, patience, absences,
  cadeaux, gains, commandes. Badges : Docteur ès plantes, Toutes les paillasses, Officine au complet (laborantins et
  pharmaciens), Pharmacie de confiance, Sommeil paisible (500 Sérénix), Remède rare (100 Nacrelle), Grande expédition
  (10 explorateurs). Captures : `CAPPHARMA=1` (toute équipée, avec l'herboristerie) ou `2` (tout juste achetée).

## 15/12 (suite) — Des voleurs à la pharmacie

Sa demande : « la pharmacie peut recevoir des voleurs ». Comme ailleurs (dès que le supermarché est ouvert, sauf si
une voiture de police y patrouille) : les patients s'en vont sans payer (sans toucher à la réputation), plus personne
n'arrive, le pharmacien et la pharmacienne lèvent les bras, les laborantins courent au vestiaire. Les voleurs vident
les deux comptoirs (une minute des gains, comme une caisse) et raflent les boîtes des armoires (comme les vitrines de
la bijouterie). La pharmacie devient un lieu surveillé : le commissariat gagne un 10e bureau de vidéosurveillance
(TestVideosurveillance : 10). Toujours pas d'incendie.

## 16-17/12 — Les épidémies et l'hôpital (en cours)

**Épidémies** (sim/epidemie.go) : dès le parc d'attractions, un nouvel événement. Le lieu ferme 5 minutes (comme un vol :
les clients fuient, les employés se cachent au vestiaire, camions et drones s'arrêtent ; `Theft.Epid`). Le facteur
épidémiologique part du nombre de lieux du haut à l'ouverture du parc, +1 par nouveau lieu, −0,1 par patient guéri à
l'hôpital (au moins 0,1) ; affiché devant l'hôpital, sur la carte, dans le message. Le 17/12, après le tableau des
poids par lieu (particuliers 50, incendie 10 par zone chaude, commandes particulières 50 chacune, vol 50 + 5 par lieu
+ 45 avec la bijouterie − garde à vue − prison − réinsérés), elle a décidé : pas d'épidémie au centre aquatique (« le
lieu où tout va bien, un petit miracle sympa au milieu de la tourmente »), mais oui à la ferme d'élevage et à
l'huilerie (tous les lieux du haut sauf la mine et le centre aquatique) ; le risque compte les personnes présentes au
moment du tirage (employés et clients : PlacePeople). Une patrouille de police sur place ne laisse que l'épidémie : voulu.
Sa formule (17/12) : poids = personnes présentes × facteur ÷ 10 (EpidDiv). Avec un facteur de 15 (l'ouverture du parc) : boulangerie ≈ 33 (son incendie : 70), crêperie ≈ 135, palais ≈ 250, parc ≈ 450, supermarché ≈ 975 (son vol : 195) ; le facteur baisse avec les guérisons.

**Hôpital** (sim/hopital.go, hopital_draw.go) : offert avec le parc ; directeur (100 université), infirmiers, ménage,
10 bureaux de spécialistes, radio/scanner/IRM, prise de sang et laboratoire, blocs, maternité, réserve de médicaments
livrée (et payée) par la pharmacie. Autant de patients par heure que d'employés dans la ville, en ambulance.
10 % de chances de guérir + 90 % × demandes satisfaites. Commandes de l'hôpital (cadeau : guérisons ×2).

**Salles de pause** (16-17/12, ses demandes) : la salle de pause du bas (5 tables, 15 chaises) est celle des
infirmiers et du personnel des salles ; les médecins ont la leur en haut, « du côté des médecins », entre les bureaux et
l'imagerie (4 tables) ; le ménage retourne s'asseoir dans sa salle (2 tables, machine à café, son chariot). Les médecins
et le personnel des salles sont maintenant des personnages (HopStaff) : sans patient ni salle sale, au bout de 20 s, ils
vont en pause ; un patient envoyé dans leur salle les rappelle, et l'examen ne commence qu'à leur retour.
TestHopitalPause.

## 17/12 — École : le couloir deux fois plus large

Demande : « pour que les écoliers puissent se croiser sans se rentrer dedans ». La rangée du bas (SchoolRow2Y) descend
de 120 (1040 → 1160) : le couloir passe de 120 à 240. L'enceinte, la cour des petits, la façade et son portail
descendent d'autant (l'école finit à 1664, la route est à 1760) ; l'entrée (Inside, Start) suit ; le point de repos
des surveillants reste au milieu du couloir. La cour de récréation (en haut) ne bouge pas.

## 17/12 — Le sapotillier, les chewing-gums, les milk-shakes

Demande : un sapotillier à la ferme exotique, dont la sève cuite (le chiclé) fait des chewing-gums au palais ; elle ne
connaissait pas le fruit (« ça pourrait donner envie aux gens de le découvrir ») : il se vend aussi, et part en
milk-shake, en tarte et en glace. Décisions prises avec elle :
- **Ferme exotique** : le sapotillier est la 8e colonne (après l'oranger, 190 000 avant coefficient), un ouvrier de
  plus dans les fruits. Le même arbre donne les fruits (un étal ; ceux de la limonade et du jus d'orange se resserrent)
  et, une fois la **réserve de sève** achetée (secrète tant que le palais n'est pas acheté, 210 000), de la sève : un
  tonneau au pied des arbres (station Animal « seve », une sève toutes les 30 s ÷ le nombre d'arbres adultes, sans
  case « Stock + » : pas la place), les ouvriers des fruits la rangent dans la réserve, son drone (gros drone de fret,
  comme le foin) la porte au bateau du palais. Les sapotilliers ont des entailles et un godet dès que la réserve existe.
- **Palais : 5e espace, « Chewing-gums »** (option B choisie : le four est au palais). Le four à chiclé (comme le
  chaudron à pectine : pas de vitrine, il fait d'avance pour les autres machines, ses propres points d'école
  pts_chicle_vit/rent ; palaisBase()), puis 14 parfums dans l'ordre qu'elle a validé : nature, menthe, fraise, citron,
  cerise, pomme verte, eucalyptus, cannelle, orange, miel-citron, mangue, ananas, café, tutti frutti (fraise, citron,
  orange, ananas). Chacun : chiclé + sucre + parfum. Plus chers que tout le reste du palais (220 000 → 620 000 avant
  coefficient). Un quai herboristerie → palais (menthe, eucalyptus). Commandes : un particulier sur quatre demande des
  chewing-gums (même ceux qu'on ne fait pas encore), la fête de l'école une fois sur trois, et le stand de barbe à papa
  du parc a une commande de chewing-gums.
- **Crèmerie : 12 milk-shakes** (« plutôt à la crèmerie », tous gardés). Chaque machine n'apparaît qu'avec le lieu de son
  parfum : fraise, cerise, miel dès le début (ma ferme) ; vanille, chocolat, banane, café, mangue, coco (ferme
  exotique), sapotille (le sapotillier) ; caramel au beurre salé (port, le sel) ; noisette (huilerie). 11 machines par
  rangée (deux rangées), un crémier par machine. Nouveaux quais vers la crèmerie : la rivière de la ferme exotique
  (5510), le port (7e quai), l'huilerie. Vendus au supermarché, rayon « Boissons ».
  **Limite de prix** : la crèmerie est un lieu du début ; TestPaliers interdit que tout y débloquer coûte plus de
  3 fois le lieu suivant. D'abord les milk-shakes étaient moins chers que les fromages ; elle a demandé l'inverse
  (« ce sont les précédents qui doivent coûter moins cher ») : les 8 machines d'avant coûtent 0,4 fois leur prix
  d'avant (beurre 2 400 … fromage de brebis 24 000 avant coefficient), les milk-shakes 25 000 → 46 000. Le
  coefficient de la crèmerie ne bouge pas ; tout débloquer coûte 2,9 fois le lieu suivant.
- **Pâtisserie** : tarte à la sapotille (100 000). **Glacier** : glace à la sapotille (140 000). Un employé de plus chacun.
- Prix : extension monte pour la ferme exotique, le palais, la crèmerie, la pâtisserie et le glacier (les anciens prix
  ne bougent pas). Badges : Larmes d'arbre (sève), Grosse bulle et Mâchouilleur (palais), Paille rayée (crèmerie),
  Fruit inconnu (pâtisserie), Goût de caramel (glacier). « Toute la crèmerie » ne compte plus « 9 machines ».
- Captures : CAPEXO=1 (CAPEXOPAL=1 : avec le palais), CAPWORK=cremerie (un atelier tout débloqué).

## 17/12 (suite) — Le port : une passerelle, des quais remontés

Le 7e quai du port (crèmerie) tombait sous la criée. Sa demande : « remonte-les, fais passer les piétons par une
passerelle (ou un tunnel) : cela agrandit la zone des camions ». Le passage piéton disparaît : une passerelle couverte
(toit vitré, escaliers aux deux bouts) va de l'entrée de la criée au trottoir d'en face, au-dessus de la voie de
livraison et de la route ; dessinée au-dessus de tout (drawable y = 1e9), les piétons y passent sous le toit. Les
voitures ne s'arrêtent plus pour eux (onCross toujours faux au port). Les quais : PortDockY(i), trois au-dessus de la
passerelle, quatre dessous (même pas de 230) ; la voie de livraison va de PortBayY0 à PortBayY1 autour d'eux. La
criée reprend sa longueur d'avant (PortCrieeY1 = 3350).

## 14/12 — Tableau des gains : plus d'ascenseur inutile

Partie recommencée : avec deux lieux (ferme, supermarché), le tableau ne montrait que la ferme et il fallait
cliquer sur « Bas ». Le calcul du nombre de lignes visibles retirait 68 points de trop. Corrigé : toutes les
lignes s'affichent tant qu'elles tiennent (12 sur un écran 1080), l'ascenseur n'apparaît qu'au-delà.

## 15/12 — La crèmerie ne livrait plus (le glacier sans crème)

Signalé par son testeur : « Le glacier ne peut plus faire de glace car la crèmerie ne livre plus de crème ! ».
En passant la crèmerie sur deux rangées (milk-shakes, 17/12), la liste de ses quais s'était retrouvée au bout
d'un commentaire, sur la même ligne : le jeu ne la lisait plus. La crèmerie n'avait plus que le quai du
supermarché : plus rien vers le glacier, la boulangerie, la pâtisserie, la crêperie, la pizzeria, le palais ni
le japonais. Trois réglages perdus avec (bâtiment haut, 2e rangée décalée, quais près des vitrines) sont
revenus aussi. Test ajouté (sim/docks_test.go) : la crèmerie a bien un quai vers chacun de ces lieux.

## 15/12 — Supermarché : des prix qui montent (rayons et magasiniers)

Demande : « les prix de la ferme, des légumes et des fruits sont chers (juste assez pour une ou deux minutes),
et soudain ceux de la crèmerie sont presque donnés. […] Que les prix croissent au lieu de ces bizarreries ».
- La crèmerie a gardé son prix d'achat d'avant la règle (22 000 €, ses machines 1,46 M) : ses rayons étaient à
  250 €, ses magasiniers 500 € (21 produits avec les milk-shakes). Sa base devient ce que coûtent ses machines
  (choix A) : rayons 11 550 → 28 000 €, magasiniers 23 000 → 55 600 €.
- Dans chaque espace, dans l'ordre où on rencontre les produits (lieu d'origine : ferme, crèmerie, ferme
  exotique…), les prix montent : les produits d'un même lieu se partagent le même total qu'avant, mais
  croissent de 10 % de l'un à l'autre ; un lieu ne commence jamais moins cher que la fin du précédent. Fruits :
  après les figues (rayon 21 800, magasinier 259 200), les fruits exotiques vont de 24 000 / 285 100 à
  46 750 / 555 550 (avant : 6 250 / 12 500). Boissons : les milk-shakes d'abord, puis limonade et jus d'orange.
- Le k-ième magasinier d'un espace suit le k-ième produit dans cet ordre (avant : l'ordre d'affichage).
- TestSuperPaliers : chaque lieu coûte au moins la règle (¼ et ½), et les prix montent dans chaque espace.

## 17/12 — Supermarché : l'espace Boissons juste après la crèmerie

Demande : « mettre le rayon boisson juste après la crèmerie, afin de voir apparaître vite la possibilité de vendre
les milk-shakes ». Ordre des espaces : ferme, légumes, fruits, crèmerie, **boissons**, épicerie, boulangerie…
Dans l'espace : les 12 milk-shakes d'abord, puis limonade et jus d'orange, puis les boissons du domaine.
L'espace s'ouvre aussi dès qu'une machine à milk-shake est construite à la crèmerie (avant : le domaine, ou un
pressoir de la ferme exotique). Les rayons gardent leur identité (un par produit) : rien ne bouge dans les parties
en cours, sauf la place des rayons. Prix des magasiniers de l'épicerie : rang d'avant gardé (rank 4).
Elle l'a vu en jouant : sous le premier milk-shake, « Ouvre son rayon au supermarché » alors qu'il n'y avait
rien à ouvrir (l'espace Boissons restait fermé sans domaine ni pressoir). Avec l'ouverture au premier milk-shake,
le rayon s'achète (comme tous les rayons, ce n'est pas automatique), puis le drone de l'étal est proposé.

## 18/12 — Hôpital : les chambres (1re étape)

Demande (son testeur teste l'hôpital) : « Le patient arrive, voit le médecin. Celui-ci demande des examens. Si au moins
un est disponible, le patient se rend dans une chambre. Il y attend qu'un de ses examens se libère, puis retourne
dans sa chambre… jusqu'à ce que tous ses examens aient été réalisés. Il retourne alors voir le médecin (quitte à
attendre) et repart. Le personnel de service nettoie la chambre. » 50 chambres (« au moins 20, mais 50 serait super »).
Ses réponses : achat **à l'unité** (« les 10 premières aisément achetables par un joueur arrivé au parc, les autres
demandent des gains bien plus élevés ») ; sans chambre libre, il reste sur sa chaise (« et du coup, moins de patients
arrivent ») ; ménage 10 au plus, sa salle agrandie.
- **L'aile des chambres**, au-dessus du bâtiment : un couloir, 25 chambres de chaque côté (lit, table de chevet,
  fenêtre côté dehors, numéro). On y monte par un passage ouvert entre la pause des médecins et la radio (les salles
  d'imagerie se décalent d'une case) ; en face du passage, le poste de soins. Les chambres s'achètent dans l'ordre,
  les plus proches du passage d'abord (HopChambre, hopChamSlots). La première demande le ménage.
- Prix : PlacePrice(12)/10 × 1,3 par chambre jusqu'à la 10e (12,8 M → 136 M : ~545 M les dix, le prix du parc),
  puis × 1,25 (la 50e : ~1 000 milliards, la fin du jeu).
- Le patient (HopPatient.Bed) : après la 1re consultation, si au moins un examen est possible et une chambre libre
  et propre, il quitte sa chaise (elle se libère) ; il part de sa chambre au premier de ses examens qui se libère
  (avant : dans l'ordre de la liste), y revient, puis va à la consultation finale. En partant, la chambre est sale :
  seul le ménage la nettoie. Les chemins passent par le couloir de l'aile et le passage (hopRoute).
- Ménage : 10 au plus (HopCleanMax), sa salle passe de 640 à 1 100 de large, 4 tables.
- Mesure (hôpital tout équipé, 240 patients/h, 45 min) : 53 guéris au lieu de 41 (plus de patients entrent).
- Test TestHopitalChambres. À venir : échographie et quatre spécialités (gynécologie, urologie, proctologie,
  oncologie), anesthésistes dans les blocs, radiothérapie, chimiothérapie en chambre (le 10e médicament).

## 18/12 (suite) — Hôpital : échographie, quatre spécialités, anesthésistes, radiothérapie, chimiothérapie

Propositions validées (son testeur proposait échographie, gynécologie, urologie, proctologie, oncologie, anesthésie,
radiothérapie, chimiothérapie) :
- **Échographie** : 3 salles dans l'imagerie, juste après la radio (les moins chères : PlacePrice 14, 17, 20), un
  échographiste (points du lycée), 25 s, accélérée par les points du primaire (pts_echo). Demandée pour l'estomac, le
  foie, le cœur, et la grossesse à la place de la radio.
- **Quatre spécialités** (bureaux 11 à 14, au bout : PlacePrice 24 à 27) : gynécologie (Ventre : échographie, prise de
  sang), urologie (Reins : échographie, scanner, prise de sang), proctologie (Intestin : scanner, chirurgie),
  oncologie (Tumeur : scanner, IRM, prise de sang, radiothérapie, chimiothérapie). Chacune a aussi ses médicaments.
- **Anesthésie** (option A) : un anesthésiste par bloc (100 points d'université), à la tête du patient ; sans lui,
  pas d'opération (HopReady). Attention : un bloc déjà équipé s'arrête tant que son anesthésiste n'est pas venu.
- **Radiothérapie** : 2 salles au bout de la rangée du bas (PlacePrice 25 et 27), un manipulateur (60 puis 120
  points du lycée), 2 minutes ; l'accélérateur tourne au-dessus de la table.
- **Chimiothérapie** (pas de salle) : « le 10e médicament qu'on a inventé sert à la chimio » (PharUse[9] : « Pour la
  chimiothérapie » ; l'œil n'en demande plus). Un infirmier prend la poche à la réserve et l'apporte au patient, dans
  son lit (ou sur sa chaise) ; elle coule une minute (pied de perfusion), puis la demande est remplie.
- Badges : « Bon repos » (les 50 chambres), « Courage ! » (une première chimiothérapie) ; « Toutes les spécialités »
  en compte quatorze.
- Demande en cours de route : « Dans chaque salle particulière de l'hôpital, indique ce dont il s'agit » : chaque
  salle a sa plaque (hopPlate), pâle tant qu'elle n'est pas achetée ; les chambres « CHAMBRE 12 ».
- Mesure (tout équipé, 240 patients/h, 1 h) : 52 guéris, 9 chimiothérapies ; chacune des 14 spécialités guérit.

## 18/12 — Le sapotillier juste après l'oranger (ferme exotique)

Demande : « rendre achetable le sapotillier après l'oranger et pas en tout dernier ». Il est désormais
proposé juste après l'oranger, à 39 000 (entre l'oranger, 38 000, et le pressoir à citrons, 40 000).
Pour ne pas changer le budget de la ferme exotique (règle des paliers, extension inchangée), les
151 000 retirés passent à la réserve de sève (210 000 → 361 000), qui ne s'ouvre qu'avec le Palais
des Douceurs. Question posée en même temps : la crèmerie a bien 21 crémiers pour 21 machines (fait le 17/12).

## 18/12 — Les machines à milk-shakes de la crèmerie : roses, nappées de chocolat

Demande (avec l'image d'un milk-shake, « pour les couleurs ») : garder des machines différentes de celles
de la crème, du beurre et du fromage, mais sans le marron. Elles ont maintenant un mur rose très pâle, un toit
rose, une couche de chocolat fondu au faîtage et au bord du toit qui coule en gouttes (« comme de la neige qui
tombe du toit ») et une cerise au sommet (chocoRoof, world.go). Seul le dessin change.

## 18/12 — Drones toujours achetables, « P » sur le vestiaire, le cordonnier

- Demande : « on doit pouvoir acheter les drones, même si le rayon correspondant n'a pas été acheté au
  supermarché… même si aucun lieu ne le demande encore ». Le drone d'un étal se propose dès que l'étal est
  construit (droneBuyable, sim/drones.go ; SpotVisible) ; plus de case « Ouvre son rayon au supermarché » ni
  « Il faut le supermarché » (DroneLock supprimé). Le drone attend tant qu'aucun quai ne prend le produit.
  À la mine, les drones vers le train des bijoux se proposent sans la bijouterie. Les drones suivants
  (un par lieu qui demande le produit) gardent leur règle ; les bots n'achètent toujours que des drones utiles
  (droneOK). Test : TestDronesToujoursAchetables.
- Le panneau du vestiaire dit « Vestiaire [P] » (le raccourci clavier).
- Commandes des particuliers : « le pharmacien » devient « le cordonnier » (la pharmacie existe ; les
  commandes déjà en cours dans une sauvegarde gardent leur nom).

## 18/12 — iPhone : le jeu figé dans l'application (écran d'accueil)

Une testeuse (iPhone 17 Pro Max, Safari) : depuis l'icône de l'écran d'accueil, « Bon retour à Clairbourg »
s'affiche puis plus rien ne bouge ni ne répond ; dans Safari directement, ça bouge. Pas reproductible ici
(Chromium : tout marche). Dans un navigateur, une erreur du jeu arrêtait tout sans rien dire (image figée).
- crash.go : Update et Draw attrapent une erreur et affichent un écran rouge qui la décrit (avec les
  fonctions du jeu concernées) ; la partie est enregistrée. Une photo de cet écran suffira pour corriger.
- Piste la plus probable : la mémoire d'un site est limitée (Safari : environ 5 Mo) et le jeu y gardait
  la partie deux fois (avec sa copie de secours), en JSON indenté ; une grosse partie dépassait, le
  navigateur refusait, et ce refus arrêtait le jeu. Désormais (save_web.go) : JSON sans espaces (deux fois
  plus petit), un refus n'arrête plus rien, la copie de secours est sacrifiée si la place manque.

## 18/12 — iPhone : déplacements hachés

La testeuse (iPhone, chaussures niveau 9/12) : « ça fonctionne mais les déplacements du personnage sont hachés ».
Le personnage avançait par pas de simulation entiers (1/60 s) : selon l'image, 0, 1 ou 2 pas, donc des bonds
inégaux, très visibles à grande vitesse. Désormais (main.go, Update) : le personnage et la caméra avancent selon
le temps réellement écoulé depuis l'image d'avant ; dans un navigateur, une mise à jour par image affichée
(SetTPS(SyncWithFPS)). La simulation (ouvriers, clients…) suit toujours l'horloge par pas de 1/60 s.

## 18/12 — Ferme exotique : les pressoirs dans la tuile « Machines : vitesse »

Question : les points « Machines : vitesse » et « rentabilité » s'appliquent-ils aux pressoirs à citrons et à
oranges ? Oui (toutes les machines de la ferme exotique) ; seul le texte de la tuile les oubliait : ajoutés.

## 18/12 — Hôpital : plateaux repas en chambre

Demande (son testeur s'étonnait de l'absence de cantine) : quand un patient attend dans sa chambre, prévoir son
attente ; au-delà de 25 s (HopMealWait), un plateau repas lui est livré. Ni coût, ni gain : pour le décor.
- hopWaitEst : pour chacun de ses examens, la salle qui se libère le plus tôt (examen en cours, ménage), plus
  les patients arrivés avant lui qui attendent le même examen, répartis entre les salles ; le plus court
  compte (une chimiothérapie en cours : son temps). Calculé chaque seconde, un plateau par séjour.
- Un infirmier libre (après les nouveaux patients et les médicaments) le prend au chariot « Repas » du poste
  de soins et le pose sur le lit ; le patient mange 30 s (s'il part à un examen, il le retrouve au retour),
  le plateau vide passe sur la table de chevet, le ménage l'emporte en nettoyant la chambre.
- Les tâches d'un patient parti sont maintenant oubliées (avant, elles restaient dans la liste).
- Test : TestHopitalRepas. Aide de l'hôpital : une ligne.

## 18/12 — Le mûrier (7e arbre du verger) et ses recettes

Discussion du « temple du tissu » : avant La Filature (vers à soie nourris de feuilles de mûrier), la ferme
reçoit un mûrier. Demande : les mûres se vendent comme un fruit ; milk-shake à la crèmerie, glace au glacier,
tarte à la pâtisserie, confiture au Palais des Douceurs (pas de crêpe).
- Objets (sim/mure.go, MureFirst = BijFirst+185, à la fin : sauvegardes) : Mûres, Milk-shake à la mûre, Glace à
  la mûre, Tarte aux mûres, Confiture de mûres. Les feuilles (seconde sortie, comme la sève du sapotillier)
  viendront avec La Filature.
- Ferme : colonne « murier » après le figuier (Fruits, VergerIDs) ; s'achète juste après le figuier (45 000,
  avant les concombres et les fleurs ; demande) ; fleurs, ruches, étal du miel et compost décalés de 150 (FleursX : 7 colonnes) ; un 7e ouvrier
  du verger (190 000) ; dessin : feuillage vert, petites grappes violet-noir ; badge « Verger en fleurs » : 7 arbres.
- Recettes : ms_mure (crèmerie, visible dès le début, bloquée par le mûrier), glace_mure (160 000), tarte_mures,
  conf_mure (140 000, à la fin des confitures) ; un employé de plus à la crèmerie, au glacier, à la pâtisserie.
  Glacier et pâtisserie : 6 machines par rangée (deux rangées de 6).
- Prix : la crèmerie et la pâtisserie étaient au bord de la norme des paliers (tout débloquer : 3 fois le lieu
  suivant). Pour que la nouveauté coûte plus que les autres sans la dépasser : les milk-shakes montent de 1 400
  en 1 400 (25 000 → 41 800 au lieu de 25 000 → 46 000) ; toutes les machines de la pâtisserie coûtent 0,85 fois leur
  prix d'avant (tarte aux mûres : 97 800). Extensions : crèmerie 518 200, pâtisserie 506 600, glacier 742 000,
  palais 11 932 000 (coefficients inchangés). TestIncendieOrdre compare maintenant la première machine toute
  améliorée à la plus chère de celles qui valent moins qu'elle.
- Supermarché : mûres au rayon Fruits, milk-shake au rayon Boissons, glace et tarte dans leurs espaces.
- Badges : « Moustache violette » (100 milk-shakes à la mûre), « Tarte des haies », « Langue violette »,
  « Confiture de grand-mère ». Aide : ferme, crèmerie (treize parfums), glacier, pâtisserie, palais. README.
- Captures : CAPFERME=1 (ma ferme toute équipée, Showcase). Test : TestMurier (colonne, palettes, quais).

## 18/12 — Le fleuriste

Proposition discutée puis validée : tout se fait sur place (la réserve de fleurs de ma ferme disparaît ; ses
fleurs ne servent plus qu'aux ruches), un lieu après le restaurant japonais.
- Objets (sim/fleuriste.go, FleurFirst = BijFirst+190, à la fin : sauvegardes) : 12 fleurs (non vendues) et
  18 produits : 11 bouquets d'une fleur, 4 bouquets mélangés (printanier, d'été, romantique, de mariée),
  centre de table, couronne de fleurs, orchidée en pot. Pas de bouquet champêtre (demande).
- Trois étages : le jardin (12 champs, les orchidées sous une serre chauffée ; équipe « jardin »), la chambre
  froide (un casier par fleur : une Machine dont l'entrée est sa propre fleur, Shared — les jardiniers y
  déposent, les fleuristes y prennent ; pickJob ignore maintenant une source égale à sa destination), l'atelier
  (une table de composition par produit, équipe « atelier »), puis la boutique (une vitrine par produit, caisse).
  Un employé par champ, un par table (teamZonesOf).
- Prix : coefficient 9,954e5 (TestPaliers) ; tulipes et leur table offertes, le reste de 4 000 à 400 000.
  Produits : 2e7 × 1,12^k (mesuré au début à 2,6 fois le japonais avec 2,5e7 : baissé).
- Commandes des particuliers (fleurOrder ; 1 sur 4 : un mariage — bouquet de mariée, couronnes, centres de
  table) ; voleurs oui ; pas de commandes des lieux spéciaux, pas d'incendie, rien au supermarché (demande).
- Points d'école : Agronomes (champs), « Fleuristes » : tables (vitesse, rentabilité).
- Badges : les 4 du lieu, « La vie en rose », « Vive les mariés ! », « Langage des fleurs ».
- Dessin (fleuriste_draw.go) : fleurs du jardin (douze formes), casiers vitrés avec leurs seaux, tables avec
  ruban et bouquet, icônes. Carte, bus, gains, aide, page des badges, README. Captures : CAPFLEUR=1.
- Test : TestFleuriste.

## 19/12 — La teinturerie

Discussion : la teinturerie et la parfumerie deviennent deux lieux (« s'ils n'ont pas de fleurs en commun, à quoi
bon les mettre au même endroit ? ») : le fleuriste, la teinturerie, la parfumerie, La Filature, la Maison de la Mode.
Ses fleurs : les siennes, plus les dahlias et les iris du fleuriste. Bases (demande : « il faut une base ») :
huile de lin (huilerie), gomme arabique (ses acacias), miel et cire d'abeille (ma ferme).
- Objets (sim/teinture.go, TeintFirst = BijFirst+220, à la fin : sauvegardes) : 8 plantes (garance, pastel, gaude,
  coquelicots, safran, indigo, sureau, gomme), cire d'abeille, brou de noix, 11 pigments (non vendus), 15 produits :
  peintures (rouge, bleue, jaune, verte), petite et grande boîte d'aquarelles, pastels (rose, orange, violet),
  encres (bleue, brune, noire), boîte de peinture, boîte de pastels, coffret de l'artiste (une boîte vaut 1,3 fois
  ce qu'elle contient).
- Trois rangées : le jardin (8 champs), les cuves (11 : une par pigment, le mélangeur du noir ; à gauche les
  palettes d'huile de lin, de miel, de cire et la réserve de gomme, un « casier » comme au fleuriste ; les palettes
  de dahlias, d'iris et de brou juste avant leur cuve), l'atelier (une machine par produit), la boutique. Deux
  espaces : « Jardin et cuves » (19 teinturiers : un par champ et par cuve), « Atelier » (15 artisans). Les cuves
  n'ont pas de case « Stock + » (rangée aérée).
- Offerts : la garance, sa cuve, la palette d'huile de lin et la peinture rouge. Le reste : 5 000 → 500 000 avant
  le coefficient (TestPaliers : 1,445e6). Produits : 1,25e8 × 1,12^k ; tout équipée, elle rapporte 4,6e7/s
  (le fleuriste : 2,4e7/s).
- Ailleurs : ma ferme — le cirier (la cire, dès que la teinturerie est achetée et les ruches là), la réserve de cire,
  son drone, le quai « → teinturerie » (le miel y part aussi) ; l'huilerie — le bac à brou (selon les noyers
  adultes, comme la sève), la réserve de brou (190 000), le quai ; le fleuriste — les réserves de dahlias et d'iris
  (450 000, 480 000 ; les jardiniers n'y mettent que le surplus : score × 0,12), leurs drones, le quai.
  Extensions : huilerie 1 506 000 / 1 316 000, fleuriste 3 458 230 / 2 528 230.
- Commandes des particuliers (1 sur 5 : un élève des beaux-arts) ; voleurs ; incendie (les cuves) ; rien au
  supermarché ; plus tard, les pigments iront à La Filature.
- Badges : les 4 du lieu, « L'artiste est servi », « Plume d'or », « Arc-en-ciel » (les 11 pigments).
- Dessin (teinture_draw.go) : plantes, cuves de cuivre (feu, vapeur, couleur), réserve de gomme (bocaux), établis,
  icônes ; le cirier de ma ferme, le bac à brou. Captures : CAPTEINT=1 (3 : avec ma ferme, l'huilerie, le fleuriste).
- Tests : TestTeinturerie, TestTeintureCamions (la cire, le miel, l'huile, le brou, les dahlias, les iris arrivent).

## 19/12 — La parfumerie

Proposition acceptée telle quelle (« 1. oui 2. oui 3. vodka parfait 4. je n'ai pas prévu de faire de verre. Ils sont
fournis de manière magique 5. oui 6. c'est parfait 7. super 8. oui »). sim/parfum.go, parfum_draw.go, comme la
teinturerie : trois étages (jardin, alambics, atelier) et la boutique.

- **Jardin** : violettes, mimosas, orangers (fleur d'oranger), tubéreuses, ylang-ylang, patchouli, vétiver.
- **Alambics** : une essence par fleur (la fleur d'oranger : le néroli) ; roses, jasmin, lys et iris du fleuriste ;
  cuve d'infusion pour la vanille de la ferme exotique. L'alambic des roses et celui de la fleur d'oranger ont deux
  sorties (Two, comme le pré de l'élevage) : l'essence et l'eau florale, vendue telle quelle.
- **Bases** : vodka du domaine (eaux de toilette, parfums), huile d'olive de l'huilerie (savons), cire d'abeille de
  ma ferme (bougies), huile essentielle de lavande de l'herboristerie (eau de toilette et savon à la lavande).
  Les flacons arrivent tout seuls. Onze machines prennent de la vodka ; j'avais fait compter une bouteille pour 5,
  refusé (« Inutile de booster la vodka. Le joueur n'est pas un débutant. Il utilisera ses points école pour
  accélérer sa production au domaine ») : l'aide le lui conseille.
- **Atelier** (16 machines, 18 vitrines avec les eaux florales) : 6 eaux de toilette, 4 parfums de trois essences
  (« Clairbourg », « Soir d'été », « Oriental », « Boisé »), 3 savons, 2 bougies, le coffret (Clairbourg + savon à la
  rose + bougie à la vanille). Testeurs dessinés sur les vitrines ; un client arrêté devant sent le parfum (un nuage
  rose), sans effet sur ses achats.
- **Employés** : distillateurs (jardin et alambics), parfumeurs (atelier). Mesuré : les parfumeurs étaient débordés
  (98 % du temps occupés, l'eau de toilette à la violette ne se faisait jamais). J'avais d'abord fait porter les
  essences par les distillateurs (teamAllows) ; remplacé par le tapis roulant (ci-dessous). La palette de vodka est au
  milieu de la rangée.
- **Rien n'est offert** (demande : « Le joueur n'est plus un débutant ») : les violettes, leur alambic et l'eau de
  toilette à la violette (avec la palette de vodka) sont les trois premiers achats.
- **Prix** : 1,7e8 × 1,12^k (rapporte ~1,8 fois la teinturerie tout équipée) ; coefficient 2,572e6 (prices_test).
- **Commandes** : particuliers (parfois un cadeau de mariage), hôpital (savons à la rose et à la lavande, eau de rose
  pour les patients), école : la fête des mères (WhoMeres, un cadeau par élève selon sa classe, cadeau d'école).
  Voleurs, incendie (les alambics). Rien au supermarché.
- **Fournisseurs** : fleuriste — réserves de lys, roses, jasmin (500 000, 520 000, 540 000 ; secrètes jusqu'à la
  parfumerie), celle d'iris sert la teinturerie OU la parfumerie (« Réserve : Iris »), quai → parfumerie ;
  extension du fleuriste relevée. Ferme — la réserve de cire s'ouvre avec la teinturerie ou la parfumerie ; quai →
  parfumerie à 6950 : la ferme s'élargit de 350 (FarmW). Domaine — quai tout en haut (DomTop −170). Herboristerie,
  huilerie, ferme exotique (bateau) : un quai de plus ; leurs étals ont déjà leurs drones.
- Badges : placeBadges + « Cadeau parfait » (50 coffrets), « L'esprit de Clairbourg » (500 parfums), « Nez d'or »
  (les 12 essences). TestCommissariat : 27 lieux en haut.

## 19/12 — Le tapis roulant des ateliers, et rien n'est offert

Demande : « un système de tapis roulant, comme à la mine, est-il envisageable ? avec des points primaire pour
accélérer leur vitesse ». Ses réponses : les machines se servent toutes seules ; un tapis s'achète par machine ; les
bases (vodka, huile, cire…) y vont aussi ; la teinturerie pareil ; et tout s'achète.
- **sim/tapis.go** : à la teinturerie et à la parfumerie, une boucle dans l'allée entre la rangée du milieu et
  l'atelier (TapisY 385 vers la droite, TapisY2 435 au retour, demi-tours aux bouts). Chaque machine de l'atelier a
  sa case « Tapis » (au-dessus d'elle, moitié du prix de la machine, 2 500 au moins). Une machine branchée prend au
  passage ce qui lui manque, sur l'un ou l'autre brin ; plus aucun employé ne lui apporte ses ingrédients (need = 0).
  Les cuves, les alambics, les palettes et les machines de l'atelier (boîtes, coffrets) posent sur le brin du haut ce
  qu'attendent les machines branchées, moins ce qui roule déjà, un objet tous les 40 au moins.
- Points du primaire « Tapis : vitesse » (+3 % par point, pts_tapis_vit, les deux lieux).
- Sauvegarde : ce qui roule va dans la machine qui l'attend (sinon sur le tas de qui le fabrique) ; l'incendie vide
  le tapis. Le hack des distillateurs qui portaient les essences est retiré.
- Mesuré (15 min, tout équipé) : parfumerie 610 → 779 produits à l'atelier ; teinturerie 482 → 1 093.
- Dessin (tapis_draw.go) : bâti à la couleur du lieu, bande grise à rayures qui défilent ; le parquet de l'atelier
  commence plus bas (462).
- **Rien n'est offert** non plus à la teinturerie (garance, sa cuve, la peinture rouge avec la palette d'huile de lin
  sont les trois premiers achats) ni au fleuriste (tulipes, bouquet de tulipes). Coefficients recalculés : fleuriste
  9,32e5 (extension 5190130/2700130), teinturerie 1,323e6.

## 19/12 — La filature

Demande : « On passe à la Filature » ; liste validée (la mercerie ici plutôt qu'à la Maison de la Mode ; deux
variétés de lin ; des tapis de plusieurs couleurs, des rideaux, des bobines ; le tapis roulant ; commandes : pas
l'école). Rangée après la parfumerie ; en anglais The Spinning Mill.
- **sim/filature.go** : trois rangées comme la parfumerie. En haut, les champs (coton, lin textile, chanvre) et
  quatre bâtiments d'animaux élevés pour leur fibre (bergerie : foin → laine ; clapier : carottes → angora ;
  chèvrerie : foin → cachemire ; magnanerie : feuilles de mûrier → cocons), des machines de l'espace « Élevage et
  champs » (éleveurs). Au milieu, le filage (égreneuse, teilleuses lin et chanvre, rouets laine/angora/cachemire,
  dévidoir) et six palettes (foin, carottes, feuilles ; rouge, bleu, jaune). En bas, l'atelier (16 machines, espace
  « Atelier », tisserands) sur le tapis roulant (un tapis par machine). 22 produits à la mercerie (je lui avais dit
  21) : bobines, pelotes (nature, rouge, bleue, jaune, angora, cachemire), toiles, drap, corde, rideaux, tapis de
  chanvre, de laine et d'Orient, soie, soie teinte, kit de tricot. Rien n'est offert (30 achats, 6 000 → 600 000).
- Rendements : une tonte donne 4 laines, le rouet 3 pelotes, la teilleuse 2 fils de chanvre (sinon six machines se
  disputaient la laine et la corde ne sortait jamais).
- Tapis roulant : chaque objet posé est désormais **adressé** à la machine qui en manque le plus ; une machine ne
  prend que ce qui lui est adressé (ou ce dont la destinataire n'a plus besoin). Les machines à gauche de la source
  ne restaient plus sans rien (vaut aussi pour la teinturerie et la parfumerie).
- Fournisseurs : à ma ferme, le panier de feuilles du mûrier et sa réserve (95 000, secret jusqu'à la filature et le
  mûrier ; l'équipe du verger s'en occupe), un quai « → filature » (FarmW +350 pour lui faire de la place). À la
  teinturerie, trois réserves (rouge, bleu, jaune : 520 000 à 560 000, secrètes jusqu'à la filature et leur cuve),
  avec drones (10 000), et un quai « → filature » près d'elles (x 1450 : tout au bout, les drones n'arrivaient pas).
- Commandes : particuliers (l'hiver, une fois sur cinq : de quoi tricoter), l'hôpital (draps de lin et de coton), le
  marin du port (cordes, si le port est acheté), la caserne (cordes). Voleurs ; incendie (les machines du filage).
- École : « Sélection génétique » (pts_soin_rent) pour les animaux, vitesse des soigneurs, des machines, du tapis.
- Badges : les quatre habituels + « Tapis volant » (50 tapis d'Orient), « Mamie tricote » (100 kits), « Toutes les
  fibres ». Commissariat : 28 lieux en haut, un 12e bureau de capitaine (tests mis à jour).
- Prix : FilBase 2,4e8 (+12 % par produit), coefficient 4,969e6 ; mesuré tout équipé : 5,4e8/s contre 3,0e8/s à la
  parfumerie.
- Dessin (filature_draw.go) : le pré et sa clôture, les abris et enclos (moutons, chèvres, lapins), la serre des vers
  à soie, l'égreneuse, les teilleuses à roue, les rouets, le dévidoir et sa bassine, les métiers à tisser (bandes de
  couleur pour les tapis), la corderie, les bacs de teinture ; la mercerie et sa frise rouge-bleu-jaune, des bobines
  géantes en devanture. CAPFIL=1 (3 : avec ma ferme et la teinturerie) pour les captures.

## 19/12 — La Maison de la Mode

Demandée juste après la filature, « immense, quitte à la séparer en plusieurs zones » ; en anglais The Fashion House.
- **sim/mode.go** : quatre maisons côte à côte (vêtements 33 produits, chaussures 12, maroquinerie 19, haute couture 7 :
  71 en tout, du t-shirt à la robe de mariée), chacune avec son atelier, ses vitrines, ses caisses, ses cabines
  d'essayage et ses miroirs. Un très long tapis roulant traverse les ateliers. Un atelier du cuir (tannerie, tannerie
  du veau, mégisserie, semellerie) à gauche ; rendements (6, 4, 3, 4) sinon le cuir affamait la maroquinerie.
  Clients : ils choisissent, essaient en cabine, se regardent au miroir, puis passent en caisse. Défilés (commande de
  l'école « spectacle ») : trois fois plus de clients pendant le défilé. Rien n'est offert.
- Fournisseurs (tout est secret jusqu'à l'achat de la Mode) : peaux de vache, veau et mouton à la ferme d'élevage (les
  abattoirs ont une **double sortie** : carcasse et peau, Station.Both ; trois réserves, 90 000 à 110 000) ; latex
  d'un **hévéa** à la ferme exotique (400 000, la ferme s'élargit) ; sel du port (nouveau quai) ; tissus, pelotes et
  fils de la filature (14 réserves regroupées en **3 achats**, 620 000 à 660 000 : séparées, elles coûtaient près de
  4 fois le prix du lieu suivant, la règle des paliers l'interdit) ; cuivre (premiers articles) et argent (les plus
  fins) de la mine, par le **train de la bijouterie** qui pousse jusqu'à la Mode (états 8 à 11).
- Commandes : particuliers (une fois sur huit, un mariage), l'hôpital (pyjamas), le commissariat, la prison et la
  caserne (uniformes, bottes, gants), l'école (défilé). Voleurs ; incendie.
- Corrigé au passage : placeTo donnait « à à la teinturerie/parfumerie/filature » dans les commandes.
- Prix : ModeBase 9e7, coefficient 1,035e6 ; mesuré tout équipé 1,22e9/s (filature 5,4e8). Extensions de l'élevage,
  de la filature et de la ferme exotique montées pour leurs nouveaux achats.
- École : vitesse des machines, du tapis, rendement. Badges : les quatre habituels + « La mariée », « Sellier »,
  « Défilés ». Commissariat : 29 lieux, 13 bureaux. CAPMODE=1 (2 : juste achetée ; 3 : avec la mine et la bijouterie).

## 19/12 (suite) — Ma ferme raccourcie, route du nord ; ordre des milk-shakes et des glaces ; compost du port

- Ma ferme s'arrête après les ruches (FarmW = FleursX + 910 ; avant + 1 610, rallongée pour les quais). Les quais qui
  dépassaient (Palais des Douceurs, teinturerie, parfumerie, filature) passent sur une **route du nord**, faite
  seulement pour les camions de livraison : la route au-dessus du verger, une voie de livraison dessous, les quais
  (Station.North, northDock) ; on dépose juste dessous, les drones aussi. FarmTop -420 → -540 (on monte jusqu'aux
  quais), DecoTop pour voir la route. Les arbres du haut passent au-dessus de la route là où sont les quais.
  À l'avenir : un nouveau quai de ma ferme qui ne tient plus en bas va au nord.
- Crèmerie : le milk-shake à la mûre passe juste avant celui au miel (l'ordre de ma ferme), les prix des machines
  suivent leur place (25 000 → 41 800, de 1 400 en 1 400) ; au supermarché, son rayon aussi (MilkShakes, rayon
  Boissons) ; le prix de vente des milk-shakes suit leur rang (95 + 5 × rang).
- Glacier : sorbet à la fraise, glace à la mûre (ma ferme), sorbets mangue et ananas, glaces vanille, café, coco,
  chocolat, poire-chocolat, sapotille, et la menthe (herboristerie, bien plus tard) en dernier : on peut les acheter
  dans l'ordre. Les prix des fabriques suivent leur place ; au supermarché, IceSold dans le même ordre.
- Port : le compost (en bas de la criée) avait sa zone dans l'eau, où le joueur ne va pas : remonté à droite du
  séchoir à algues.
- CAPFERME=2 : ma ferme avec tous les lieux achetés (tous les quais).

## 19/12 (suite) — Les événements arrivent même si on saute un lieu

- Question : « Que se passe-t-il si un joueur n'ouvre jamais la boulangerie mais ouvre les lieux suivants ? » Rien
  n'oblige à acheter dans l'ordre : sans boulangerie, jamais d'incendie (ni de caserne) ; sans supermarché, jamais de
  voleur ; sans parc d'attractions, jamais d'épidémie (ni d'hôpital). Sa réponse : corriger.
- reached(id) : ce lieu ou n'importe quel lieu qui vient après lui dans la rangée du haut de la carte est acheté.
  Incendies et caserne : reached("boulangerie") ; voleurs et commissariat : reached("super") ; épidémies et
  hôpital : reached("parc").

## 19/12 (suite) — Les perles : le port, la bijouterie (9e zone) et la Maison de la Mode

- Demande : des perles pour la Mode et la bijouterie ; « La bijouterie gagne une nouvelle zone, après les diamants. »
- Port : la jetée s'allonge vers l'ouest (PortJettyX0 380 → -170 ; MinX du port suit) pour une 5e section : le
  **parc à huîtres perlières** (1,6 M, secret tant que ni la bijouterie ni la Mode ne sont achetées), sa drague, son
  panier ; les ouvriers rangent les perles dans la **réserve de perles** (en haut de la criée, à gauche du sel ;
  jamais à l'étal), un drone les porte aux camions. Un quai de plus (→ bijouterie) ; la Mode avait déjà le sien.
  extension["port"] remontée (les anciens prix ne bougent pas).
- Nouveaux objets en fin de liste : Perle (36 M, plus qu'un diamant), puis les 10 bijoux de perles (BijPerleFirst).
- Bijouterie : 9e zone « Perle » après le diamant (coefficient 60), or + perles, et l'argent pour les beaux bijoux ;
  sa palette de perles arrive par camion du port (dockAccepts : la bijouterie prend tout ce qui a une palette chez
  elle). Couleurs mauve et nacre ; dessin d'une perle (drawPearl). extension["bijouterie"] remontée.
  Badge « Rang de perles » (100 colliers de perles).
- Mode : la robe de soirée et la robe de mariée prennent des perles à la place de l'argent (palette de perles,
  besoin « le parc à huîtres perlières (port) »).
- Tests : TestPerles (du parc à la réserve de la zone des perles), TestModeCamions (les perles arrivent à la Mode).
  Capture : CAPPERLES=1 (le port avec son parc à huîtres perlières).
- Port (19/12) : « les gens passent sous la passerelle et pas dessus. C'est moche. » Les piétons (clients,
  employés, joueur) qui sont sur la passerelle se dessinent après elle (onBridge, port_draw.go) ; elle reste
  au-dessus des camions et des voitures. Plus de toit vitré : un tablier ouvert en planches, avec garde-corps.
- Mode (20/12) : son testeur ne trouvait pas la caissière. Sa tuile chevauchait le mur de la boutique, à moitié
  cachée par « Vitrines + ». Les deux tuiles sont maintenant dans la boutique, à gauche de la caisse, l'une sous
  l'autre (Caissière en haut). Capture : CAPMODE=4 (premier vêtement débloqué, personne d'embauché).
- Mode (20/12, suite) : la photo de son testeur montrait une boutique vide (le tee-shirt homme pas encore acheté,
  hors de l'écran). « Caisse dès le début » : la caisse des vêtements est là dès l'achat du lieu (son Unlock vide),
  et « seule la caissière est à acheter » : la tuile « Vitrines + » attend la vitrine du premier vêtement
  (NeedsBuilt). Puis « Laisse les caisses visibles dès le début » : les caisses des quatre maisons sont là dès
  l'achat (comme la première caisse des autres lieux) ; seules les caissières restent à embaucher.
- Mode (20/12) : « la maison de la mode n'est pas approvisionnée ». La chaîne marche (vérifié : réserve de toile
  de coton à la filature + son drone → camion → palette de la Mode en quelques minutes) ; sans drone, rien ne part,
  comme partout. Mais l'aide du bas disait « Les ingrédients arrivent de la ferme » : faux pour la Mode. Elle dit
  maintenant ce qui manque et quoi faire (Game.ModeMissing : la première palette vide d'une machine construite,
  son lieu d'origine, le drone de sa réserve à acheter ; cuivre et argent : le train de la bijouterie).
- Ferme exotique (20/12) : « l'hévéa a son drone mais il ne ravitaille pas le quai du bateau ». Le latex ne part que si
  la Mode s'en sert (la semellerie, comme partout : dockAccepts/usesInput) ; son testeur n'avait que les tee-shirts.
  « Hévéas plus tard » : ils ne sont proposés que lorsque la semellerie est l'un des deux prochains achats montrés à
  la Mode (Game.modeSoon, qui compte comme Visible) ; un hévéa déjà acheté reste acheté. Rappel de sa règle : les
  drones s'achètent dès que leur réserve existe, même si la marchandise ne sert pas encore (inchangé). TestHeveaPlusTard.
- Filature (20/12) : « la réserve de fil ne dispose pas de drone pour approvisionner les camions ». Vrai, et pour les
  14 réserves de la Mode : les drones avaient leur prix (droneUpgrades) et leur place (Pad), mais pas de tuile pour les
  acheter (les tests les achetaient directement). Une tuile « Drone » sous chaque réserve (12 000 € avant le
  coefficient, comme prévu).

## 21/12 — Le miel et les mûres

- « Pourquoi les mûres rapportent-elles plus que le miel, pourtant plus difficile à obtenir ? » Le miel valait 40 €
  (fixé bien avant le mûrier, 60 €), alors qu'il faut le champ de fleurs et les ruches, achetés après le mûrier.
  Miel : **70 €**.
- « Malgré un verger à 200 %, mon étal de mûres est tout le temps vide. » Chaque arbre poussait 1 s plus lentement
  que le précédent (fraisiers 8 s … mûrier 14 s, ×2,75 pour une colonne pleine : 22 s contre 38,5 s) ; les mûres
  partent aussi à la crèmerie, au glacier, à la pâtisserie et au Palais. L'écart passe à 0,5 s (fraisiers 8 s …
  mûrier 11 s : 30 s la colonne pleine). Prix des fruits inchangés.

## 21/12 — Les remarques d'une nouvelle testeuse

- Étals et entrepôts (et toutes les tuiles à niveaux, « Stock + » des machines compris) : le niveau sur le total,
  « niv. 4/12 », pour savoir où est le maximum.
- Formation express (école) : son fond se remplit au fur et à mesure du paiement, comme tous les autres achats
  (Room.ExpressPaid) ; le prix affiché est ce qui reste à payer.
- Le « ? » de l'école : cinq onglets (L'école, Primaire, Collège, Lycée, Université). Chaque niveau dit à quoi servent
  ses points dans tous les lieux, même ceux pas encore achetés (schoolPointUses, place_help.go : **à compléter à
  chaque nouveau lieu qui demande des points**). Capture : CAPHELP=2…5.
- Page des badges : « la molette fait défiler trop vite ». Un ascenseur à droite (on l'attrape et on le fait
  glisser) et deux boutons « Page précédente » / « Page suivante » ; la molette ne compte plus qu'un cran par image
  (certaines souris en envoient plusieurs d'un coup), dans toutes les fenêtres. Capture : CAPBADGES=1.
- Téléporteurs de l'hélico : « quand on tient cliqué sur une étiquette, le plan se déplace pendant que le perso s'y
  rend ». La caméra suit le personnage, donc le point sous la souris immobile glissait. Maintenant, le point visé au
  moment du clic reste le même tant que la souris ne bouge pas (on peut toujours la déplacer pour changer de cap), et
  un clic sur un téléporteur vise son centre : le personnage s'y arrête pile.
- Macaron « ! » des lieux sur la carte : « il est toujours là, mais je ne vois pas quelle action ». Il s'allume dès
  qu'un achat du lieu est à portée (tuiles, « Stock + » et améliorations des machines, achats en points). « La bulle
  seulement » : un clic sur le macaron d'un lieu à soi ouvre une bulle avec les 3 achats possibles les moins chers
  et leur prix (ceux en points de l'école à la fin), puis « … et N autres » (buyOptions, drawBuyBubble, ui.go). Un clic
  sur la bulle ou à côté la ferme ; un clic sur le lieu y va, comme avant. Ses testeurs diront si une flèche dans le
  lieu manque encore. Capture : CAPMAP=exotique.
- Le « ? » de l'école, suite (21/12) : « aller à la ligne à chaque lieu » (une ligne par lieu, « Partout : » en tête ;
  le texte rapetisse s'il le faut pour tout tenir), et à l'université « il manque la caserne (le commandant) » et
  « le prix en points, pour que les joueurs soient prévenus » : commissaire 10, commandant 50, directeurs de la prison et
  de l'hôpital 100, médecins 100, psychologue et assistant social 200, pharmaciens 10 et 20, laborantins 10 à 90,
  dernières coupes du salon 20 à 50. Si un de ces prix change, changer aussi schoolPointUses (place_help.go).
- « niv. x/y » (21/12, suite) : « le x doit être le niveau actuel, sinon ce n'est pas clair du tout » (il montrait le
  niveau qu'on allait acheter). Tuiles, « Stock + » et bulle du macaron : le niveau actuel (« niv. 0/5 » avant le
  premier achat). « C'est vraiment écrit petit » : sur les « Stock + », plus de dessin (les trois cartons, « il ne sert
  à rien ») ; « Stock + » en 22 et le niveau en 25, en jaune.
- Étals, vitrines, frigos, réserves et entrepôts (21/12) : « enlève aussi le dessin pour grossir », comme les « Stock + » :
  la case montre son nom (22) et le niveau actuel (« niv. 0/22 », 25, en jaune), puis le prix.
- Hélico (21/12) : « touche R·G » n'est plus écrit sous la case de la prison (R·G ouvre son menu sans y aller).

## 21/12 (suite) — Le restaurant de la mer

- Demande : « un petit lieu facile et classique ». Chaque client prend une entrée et un plat (pas de dessert) ; chaque
  table reçoit une bouteille de vin blanc, une baguette et du beurre **pour deux** (deux de chaque pour une table de 4),
  pris par les serveurs à la desserte (côté salle, à droite du comptoir). Les commis portent les ingrédients aux chefs
  puis les plats finis au comptoir. Ses réponses : le pavé de saumon a du riz ; le look « vue sur la mer » (hublots,
  filet de pêche, bouée, ancre, bleu et blanc, la plage derrière le mur de droite) ; **rien n'est offert** ; la case
  « Restaurant — Bientôt » de la carte devient « Restaurant de la mer » (après la Mode) ; **pas de terrasse** ;
  **les postes s'achètent par deux** (« une entrée avec un plat, du coup deux fois plus cher »).
- Moteur : celui de la crêperie (setupResto, `mer := p.ID == "mer"`), salle plus large (MerDX 400), 12 tables, 12
  serveurs au plus, pas de terrasse (mur de droite plein). Les entrées en haut (glace pilée), les plats en dessous (feu).
- **L'entrée d'abord** : à la prise de commande, les plats partent dans CrepGroup.Later ; ils ne passent dans Wants
  (servables) que MerMainDelay (6 s) après la dernière entrée servie. Le chef les prépare pendant ce temps
  (crepDemand compte Later). Sauvegarde : CrepGroupSave.Later/LT (vides pour les anciennes parties).
- Les paires (mon choix, dans l'ordre de sa liste) : huîtres + brandade, Saint-Jacques + moules frites, gambas +
  tartare, rillettes + pavé de saumon. Un seul achat par paire (merPairCost 120 000 à 500 000 avant coefficient) ;
  le poste du plat et son comptoir se construisent avec l'entrée. La bulle « Il faut… » ne dit que ce qui manque encore.
- Prix des plats : MerBase 4,3e9 (+12 % d'un plat au suivant) ; vin ×6, pain et beurre ×3. Mesuré tout équipé, sans
  points : ≈ 2,4e9/s (la Mode : 1,22e9/s). Coefficient TestPaliers : 5,288e7.
- Fournisseurs (quais « → mer ») : ma ferme (route du nord, pommes de terre, tomates, salade, miel), ferme exotique
  (citrons, mangues, oranges, riz), huilerie (olive, tournesol), port (10e quai : huîtres, cabillaud, Saint-Jacques,
  moules, gambas, saumon, thon, sardines), crèmerie (fromage blanc, beurre), boulangerie (baguettes), domaine (vin
  blanc, quai tout en haut). Ajouter un quai ne change aucun prix.
- Commandes : particuliers (merOrder), commissariat, prison, caserne, hôpital (des plats selon les rangs). Voleurs ;
  incendie : les plats chauds (brandade, Saint-Jacques, moules, pavé). Ouvert seulement quand on joue (RateOffline).
- École : comme la crêperie, « Chefs des entrées » (clés pts_chef_suc_*) et « Chefs des plats » (pts_chef_sal_*).
  Badges : les quatre habituels (« Bienvenue à bord », « Toute la marée », « Brigade marine », premier couvert « Vue
  sur la mer », 1 000 clients « Pêche miraculeuse ») + « Écailler », « Moules-frites ! », « Douceur marine ».
- Commissariat : 30 lieux, 8 voitures (TestCommissariat). Capture : CAPMER=1 (2 : tout juste acheté). Test TestMer.
- Design (21/12, demande : « plus motif marin, les bandes bleu et blanc, genre breton ») : le sol de la salle est une
  marinière (larges bandes blanches et bleues), les murs rayés bleu marine et blanc, les nappes rayées bordées de rouge
  (pour ressortir sur le sol), un auvent rayé au-dessus de l'enseigne, le carrelage bleu et blanc en cuisine, les
  serveurs en marinière. Dessin seulement (mer_draw.go, creperie_draw.go).
- Design (21/12, « illisible, adoucir le bleu, rappeler la marinière ») : rayures du sol en bleu très pâle (#dbe8f5),
  murs bleu ciel (#9dbbdc), nappes rayées bleu clair bordées de bleu doux (le bord rouge est retiré). Seuls
  l'enseigne et son auvent gardent le bleu marine.

## 22/12 — iPad : lenteur, image saccadée, personnage bloqué (retour d'une testeuse)
- « Mon personnage se bloque, je dois lever le doigt et rappuyer » : depuis le 21/12, le point visé restait fixe tant
  que le pointeur ne bougeait pas (demande d'un testeur sur PC, pour les téléporteurs). Au doigt, un doigt immobile ne
  bouge pas : le personnage arrivait au point et s'arrêtait. Maintenant, au doigt, le point visé suit le doigt à chaque
  image (comme un joystick) ; seul le centre d'un téléporteur reste fixe (walkSnap). À la souris : inchangé.
- Lenteur : mesure avec tous les lieux tout équipés (tous les « Showcase ») : 4,5 ms par pas de jeu (pire 41 ms).
  - Les ouvriers demandaient à chaque quai, pour chacun des ~1 300 produits, s'il l'accepte : la réponse est gardée le
    temps d'un pas (Station.acc, dockAcceptList) et on ne teste que les produits qui ont une palette à l'arrivée
    (palletItems).
  - g.Place(id) : un index au lieu de parcourir la liste.
  - Ce qui arrive vers chaque lieu (coming) : un seul passage sur les quais pour tous les lieux, tableaux réutilisés.
  Résultat : 2,8 ms par pas (pire ~15–20 ms).
- Navigateur : 4 pas de rattrapage au plus par image (10 sur PC) : sur un appareil lent, le rattrapage rendait
  l'image suivante encore plus lente.

## 22/12 — Les PPI : 1 PPI = 1 %
- Demande : « les PPI ne servent à rien ; mes camions sauvaient tout, mon lieu le mieux protégé était à 80 % ». Avant :
  10 PPI pour 1 % (900 PPI pour descendre à 10 %). Maintenant : 1 PPI = 1 % de risque en moins, 10 % au moins (90 PPI,
  PPIMax). Au chargement, les PPI placés au-delà de 90 sur un lieu reviennent à répartir (sim/save.go). Boutons
  « +1 PPI » et « +10 PPI » (au lieu de +10 / +100).

## 22/12 (suite) — Le sylviculteur (1re étape : le bois de chauffage)
- Projet (demande) : un sylviculteur (bois de chauffage vendu sur place ; bois d'œuvre pour un magasin de bricolage ;
  papier et tournerie — bols, jouets, crayons — pour une papeterie ; plus tard les bois rares pour un magasin de
  meubles), puis la papeterie, le bricolage, les meubles et une bibliothèque (lieu du bas : elle ne reçoit rien, passe
  des commandes de livres ; on achète étagères et zones contre de l'argent, les gens contre des points d'école ; ils
  écrivent des livres, chaque livre = 1 « point livre », échangé au choix contre 1 000 points primaire, 500 collège,
  200 lycée ou 100 université).
- Décidé : les espaces bois d'œuvre, papier et tournerie arrivent au sylviculteur avec les lieux qui achètent leurs
  produits (comme les réserves du fleuriste avec la teinturerie) : on ne paie jamais pour rien. Le marronnier
  proposé est devenu le châtaignier (le marronnier brûle mal).
- sim/sylvi.go (modèle : le fleuriste) : 31e lieu de la rangée du haut, après le restaurant de la mer. Trois étages :
  la forêt (châtaigniers, hêtres, charmes, chênes, frênes ; 4 × 6 arbres par parcelle), le parc à grumes (un tas par
  essence, IsSylTas), l'atelier (9 machines, une vitrine chacune) : bûches de châtaignier, de hêtre, petit bois
  (charme), bûches de chêne, de frêne, granulés (hêtre + frêne), briquettes (châtaignier + charme), charbon de bois
  (chêne + hêtre : la meule chauffe, zone chaude), paniers de bûches (chêne, hêtre, charme). Prix : 7,4 × 10⁹ €, +12 %
  par produit (tout équipé : ~5 × 10⁹ €/s, environ deux fois la mer ; TestSylvi). 14 déblocages, rien n'est offert.
  Coefficient 9,676 × 10⁷ (TestPaliers).
- Bûcherons (forêt) et artisans (atelier), un par parcelle / par machine. Points d'école : forestiers (pts_agro),
  machines (vitesse, rentabilité). Commandes : particuliers (parfois un gîte : paniers, charbon, petit bois),
  commissariat, prison, hôpital (pour se chauffer) ; voleurs ; incendie (la meule). Badges : placeBadges + « Cœur de
  chêne », « Charbonnier », « Au coin du feu ». Bus : « Forêt ». Capture : CAPSYL=1 (2 : tout juste acheté).
- Dessin (sylvi_draw.go) : sous-bois moussu (fougères, champignons), arbres qui grandissent (une couronne par
  essence), tas de grumes (bouts de bûches et leurs cernes), établis et machines (fendeuse, scie circulaire, broyeur,
  presse, meule qui fume, panier), boutique en parquet de chêne, stères devant la boutique. Bûcherons : chemise à
  carreaux rouges, casque orange.

## 23/12 — La papeterie (et la forêt à papier du sylviculteur)
Demande : « Commencer la papeterie ». Ses réponses : « papier à dessin à grain » (pas de marque) ; magazines et jeux à gratter
imprimés sur place ; la papeterie vend des **livres vides** (plus tard, à la bibliothèque, les gens écriront des livres ; la
bibliothèque ne demandera aucune marchandise, sauf par commandes spéciales).
- **Papeterie** (sim/papeterie.go, papeterie_draw.go), après le sylviculteur sur la carte : en haut la réserve (palettes de pâte à
  papier, pigments rouge/bleu/jaune, bols, jouets, crayons, peaux de vache, bois d'épicéa) et la **tannerie** ; en bas l'atelier,
  12 machines : moulins à feuilles (papier blanc, rouge, bleu, jaune, papier à dessin à grain), presse à bristol, reliure (cahiers
  d'écriture, cahiers de dessin, livres en cuir), maroquinerie (trousses), imprimerie (jeux à gratter, magazines). La boutique :
  12 vitrines + un **rayon en vrac** (bols, jouets, crayons du sylviculteur, vendus tels quels). Deux équipes : magasiniers
  (tannerie + rayons en vrac), papetiers (un par machine). 16 achats.
- La **tannerie est à la papeterie** (pas à la Mode : elle n'a pas de camions qui partent ; le port n'a plus de place pour un
  quai) : peaux de vache de l'élevage (sa réserve s'ouvre avec la Mode OU la papeterie), tannées **à l'écorce d'épicéa**, à
  l'ancienne. Les pigments : réserves de la teinturerie (ouvertes avec la filature OU la papeterie), quai papeterie.
- **Sylviculteur, seconde forêt « Papier et tournerie »** (à droite, sa propre équipe, ses 8 employés) : 4 achats secrets,
  visibles seulement avec la papeterie — forêt à papier (peupliers + épicéas → moulin à papier → pâte), tour à bols (en
  **hêtre**, demande les hêtres), jouets (tilleuls + atelier), crayons (cèdres + fabrique ; la mine est son **charbon de bois**,
  demande la meule). Chaque produit a sa réserve et son drone ; quai papeterie. Avant la papeterie : un pré clôturé et le
  panneau « Terrain réservé à la papeterie ».
- Prix : 4 achats groupés seulement (510 à 570 k) car la règle « tout débloquer ≤ 3 × le lieu suivant » refusait 11 achats ;
  extension sylvi 3824530/1664530 ; papeterie 1,715e8 dans TestPaliers ; ventes PapBase 9,5e9 × 1,12^k (≈ 2 × le sylviculteur).
- Commandes : particuliers (parfois des grands-parents : livre, jouet, cahier de dessin), **rentrée des classes** de l'école (une
  fourniture par élève), commissariat, prison, hôpital. Incendie : tannerie et imprimerie. Badges : Première ramette, Toute la
  papeterie, Papetiers au complet, Papeterie réputée, Cartables pleins (300 cahiers d'écriture ; « Rentrée des classes » existait
  déjà pour l'école), Relieur, Sous presse.
- Captures : `CAPPAP=1` (toute équipée), `2` (tout juste achetée), `3` (avec le sylviculteur, à photographier côté sylvi).
- Tests : TestPapeterie (≈ 1,0e10 €/s, tout fabriqué), TestSylviPapeterie (tout arrive à la papeterie par camion).

## 24/12 — Le magasin de bricolage (son train, le bois d'œuvre du sylviculteur)
Demande : « Commencer le bricolage ». Ses réponses : une seule parcelle de plus au sylviculteur (les pins), la scierie est au
bricolage (le sylviculteur n'envoie que des grumes) ; **un autre train** que celui des bijoux (« ce qui force à payer de nouveau des
wagons et mettre des points primaire pour améliorer les wagons ») ; **deux zones** : « le magasin et la cour des matériaux.
Excellent. Ça donne une particularité à ce lieu » ; commandes : particuliers (une terrasse), caserne, prison.
- **Bricolage** (sim/brico.go, sim/brico_train.go, brico_draw.go), après la papeterie sur la carte. En haut la voie de son train et
  la réserve (9 palettes : fer, frêne, hêtre, huile de lin, brou de noix, pigment jaune, pin, châtaignier, chêne) ; au milieu
  l'atelier (forge : clous, vis, boulons ; outils : marteau, tournevis, scie, pelle, hache — fer + manche de frêne ou de hêtre ;
  finitions : lasure = huile de lin + brou, peinture = huile de lin + jaune) et la scierie (planches et tasseaux en pin, lames de
  terrasse et piquets en châtaignier, linteaux en chêne). 15 produits, 15 achats (5 000 → 500 000 avant coefficient).
- **Le magasin** (à gauche) : 10 vitrines, une caisse. **La cour des matériaux** (à droite, derrière une clôture) : 5 racks
  (NoSale, remplis par les scieurs) ; les voitures (Brico.Cars, CourCar) entrent par la voie du bas (vers la gauche), font
  demi-tour, remontent la voie du haut, s'arrêtent devant chaque rack voulu (un objet par seconde, le conducteur sort charger),
  puis paient à la **guérite** : son gardien (amélioration « guerite ») ou toi dans sa case ; sinon, au bout de 90 s × patience,
  elles repartent fâchées sans payer (réputation −0,15). Rack vide trop longtemps : la voiture passe au suivant, mécontente.
- **Train du bricolage** : troisième voie de la mine (MineTrain3Y = route + 400, sous le chemin des pompiers), voie derrière la
  réserve, trappe vers la palette du fer. Il ne part de chez lui que si la palette attend du fer ; à quai à la mine, le drone du
  fer le charge **avant** le train de la ville. Wagons : « Train du bricolage : wagon » à la mine (1 à 5, base 18 000 × 1,8),
  points du primaire à la mine pts_train3_vit / pts_train3_cap. Sauvegarde : son fer revient à l'entrepôt (mineDroneFlush).
- **Sylviculteur, « Bois d'œuvre »** (encore à droite, sa propre équipe : un bûcheron + un porteur par réserve) : un seul achat
  secret, avec le bricolage, **280 000** (la parcelle de pins + 5 réserves NoSale : pin, châtaignier, chêne, frêne, hêtre, avec
  leurs drones ; quai bricolage). Moins cher que les achats de la papeterie : à 590 000, le sylviculteur sortait de la norme
  (tout débloquer ≤ 3 × le lieu suivant) ; extension sylvi 4104530/1664530. Avant le bricolage : « Terrain réservé au bricolage ».
- Fournisseurs : huilerie (quai bricolage ; sa réserve de brou s'ouvre avec la teinturerie OU le bricolage), teinturerie (quai
  bricolage ; la réserve de jaune s'ouvre aussi avec le bricolage).
- Prix : BricoBase 9,5e9 (comme le premier produit de la papeterie) × 1,12^k ; tout équipé ≈ 2,6e10 €/s (≈ 2,5 × la papeterie :
  la cour vend en gros) ; coefficient 3,639e8 dans TestPaliers.
- Commandes : particuliers (1 fois sur 4 « un particulier qui fait sa terrasse » : lames, vis, lasure), caserne (une hache par
  pompier, des pelles pour ceux des camions), prison (planches et clous pour l'atelier des détenus, marteaux, une scie).
  Incendie : la forge. Voleurs : la caisse. Badges : Premier clou, Tout le bricolage, Bricoleurs au complet, Bricolage réputé,
  Belle terrasse (500 lames), Coup de marteau (200 marteaux), Bois protégé (200 pots de lasure).
- Captures : `CAPBRICO=1` (tout équipé), `2` (tout juste acheté), `3` (avec la mine et le sylviculteur).
- Tests : TestBrico (tout fabriqué, des voitures paient), TestBricoTrain (le fer arrive par le train), TestSylviBrico (les bois
  arrivent par camion).

## 24/12 (suite) — Jamais de décor sur une case
- Signalé (capture du domaine) : un arbre cachait « niv. x/y » de la case « Stock + » de la brasserie. Le masque du décor
  (placeDecor, decor_draw.go) ne réservait que les bâtiments, leurs cases d'entrée/sortie, les achats et les cases au sol.
  Il réserve maintenant aussi, dans tous les lieux, les cases « Stock + » (et leur prix), la case de niveau des champs,
  les cases « +1 » des pousses et la case de reprise sous les étals. Un arbre garde toujours sa couronne hors de ces cases.

## 25/12 — « Depuis la ferme » sur le milk-shake à la noisette
- Signalé : au supermarché, la case grisée du milk-shake à la noisette (rayon Boissons) disait « Depuis la ferme ».
  whereLocked (sim/super.go) ne connaissait pas les milk-shakes (liste MilkShakes, ajoutée après CremerieSold) ni la
  sapotille : ils tombaient sur la réponse par défaut. Les treize milk-shakes disent maintenant « Depuis la crèmerie »,
  la sapotille « Depuis la ferme exotique ». Vérifié : plus aucun produit du supermarché hors ferme n'affiche « la ferme ».

## 25/12 (suite) — Plus de plantes de l'herboristerie au supermarché
- Elle a été surprise de les y trouver : ce n'était pas dans sa demande (je l'avais ajouté seul, le 14/12, comme pour
  les lieux d'avant). Décision : « On l'enlève et tu rends l'argent au cas où mes testeurs en seraient déjà là ».
- L'espace « Herboristerie » du supermarché disparaît (c'était le dernier : les autres espaces ne bougent pas), et le
  quai « → supermarché » de l'herboristerie aussi. Ses produits se vendent seulement sur place (et partent toujours à
  la pizzeria, au glacier, à la pharmacie, au Palais, à la parfumerie).
- Remboursement au chargement (migrateHerboSuper, save.go), une seule fois : ce qui avait été payé pour ses rayons,
  et ses magasiniers au prix de la règle (la moitié du prix de l'herboristerie, en prix qui montent de 10 %).
  Vérifié : un rayon et deux magasiniers rendus au premier chargement, rien au second.

## 25/12 (suite) — L'huilerie passe juste après la pâtisserie
- Sa demande : « mettre l'huilerie après la pâtisserie et avant l'herboristerie, pour finir avec le supermarché et passer
  aux lieux supérieurs qui ne passent plus par le supermarché » (« et tu adaptes tous les prix »). L'huilerie est
  maintenant le dernier lieu dont les produits vont au supermarché (rayons Huiles, Fruits, Épicerie).
- Nouvel ordre : … crêperie, pâtisserie, **huilerie**, herboristerie, parc d'attractions, pharmacie, pizzeria…
  (MapOrder, game.go ; et dans le même ordre : les tuiles de la carte, le bus et ses touches, la page des badges,
  le README). La règle des paliers recalcule tout : l'huilerie coûte 8 fois moins (trois rangs plus tôt :
  coefficient 466,9 au lieu de 3 735), l'herboristerie, le parc et la pharmacie 2 fois plus (581, 57,99, 2 177) ; la
  pizzeria et la suite ne bougent pas. Ses rayons et magasiniers au supermarché suivent (superPrices).
- Ce qui est déjà payé reste payé (les sauvegardes gardent les montants sans coefficient).

## 25/12 — Le magasin de meubles (35e lieu, après le bricolage)
`sim/meubles.go`, `meubles_draw.go`, `sim/meubles_test.go`. Ses réponses : bois rares « à la sylviculture » (en baissant
les autres arbres pour tenir le budget), salle d'exposition et camions « ton idée est parfaite : chaque lieu a sa
particularité », l'horloge « super », commandes de l'école, de l'hôpital, du commissariat, de la prison « oui super ».
- **Trois parties** : en haut la réserve (13 palettes) et la voie du train du bricolage ; au milieu l'atelier (deux
  espaces : l'ébénisterie, 13 établis ; les bois rares, 3) ; en bas la salle d'exposition, cinq pièces meublées (salle
  à manger, chambre à coucher, salon, coin bureau, galerie des bois rares), la caisse ; à droite le quai de livraison.
- **16 meubles** : chaise (hêtre), table (chêne), buffet (chêne, fer, huile de lin), table de chevet (frêne, fer), lit
  (hêtre, toile de lin), commode (chêne, fer), armoire (frêne, fer), étagère (pin), fauteuil (hêtre, toile), canapé
  (pin, toile), bureau, coffre (châtaignier, cuivre), horloge comtoise (chêne, cuivre), table en teck (teck, huile de
  lin), commode en acajou (acajou, or), cabinet en ébène (ébène, or).
- **Sa particularité : la livraison.** Les clients choisissent dans les pièces, paient à la caisse et repartent les
  mains vides ; leur commande attend au quai. Un camion (acheté avec son livreur : un seul achat, 6 au plus) en charge
  4 (+1 tous les 2 points du primaire « Livraisons : charge »), roule jusqu'au bout de la route, et l'argent arrive à
  son retour (« Livraisons : vitesse »). Trop de commandes en attente : les clients ne viennent plus.
- **Fournisseurs** : le train du bricolage pousse jusqu'aux meubles et y décharge fer, cuivre et or par trois trappes
  (l'or : le drone de l'or charge le train du bricolage quand la bijouterie n'en attend pas). Le sylviculteur envoie
  hêtre, chêne, frêne, pin, châtaignier (réserves du bricolage) et ses **bois rares** ; l'huilerie l'huile de lin (quai),
  la filature la toile de lin (réserve de tissus de la Mode, quai).
- Choix faits seul, à lui dire : la finition est l'huile de lin de l'huilerie (pas la lasure du bricolage : un lieu ne
  dépend pas d'un lieu qui vend au public) ; pas de vis du bricolage (le métal vient du train) ; camion et livreur en
  un seul achat.
- **Bois rares** (sylviculteur, tout à droite, après le bois d'œuvre) : tecks, puis acajous, puis ébéniers, chacun avec
  sa réserve « (meubles) » et son équipe « Bois rares ». Pour tenir le budget (tout débloquer ≤ 3 fois le lieu
  suivant), **tous les achats du sylviculteur coûtent 0,7 fois** ce qu'ils coûtaient (sylRabais) : « Diminue les prix
  des autres arbres si besoin ».
- Commandes : particuliers (1 fois sur 4, « un jeune couple qui s'installe » : toute une pièce), les nouvelles classes
  de l'école (chaises, bureaux, étagères), l'hôpital, le commissariat, la prison. Badges : Premier meuble, Tous les
  meubles, Ébénistes au complet, Magasin de meubles réputé, Prenez place (500 chaises), Tic-tac (100 horloges), Bois
  précieux (50 cabinets en ébène). Incendies : le buffet et la table en teck (l'huile). MeubBase = 5e10 (environ 2 fois
  ce que rapporte le bricolage). Captures : `CAPMEUB=1` (tout équipé), `2` (tout juste acheté), `3` (avec la mine, le
  bricolage et le sylviculteur).

## 26/12 — Points de l'école plus pratiques, nom des marchandises

- Cartes des points : les mots du groupe (ENTRAÎNEMENT, MÉCANICIENS…) disparaissent, l'icône et la couleur suffisent
  (pas de légende, d'accord avec elle) ; au salon, plus de HOMMES/FEMMES… dans les cartes (la colonne est nommée).
  Trois boutons +1, +10, +100 (demande d'une testeuse), plus grands, en haut à droite de chaque carte.
  Mine : +100 aussi ; les cartes du train du bricolage passent dans la colonne de la laverie (en face du charbon…
  de l'or, sans laverie) : elles passaient sous « Valider ». Livraisons des meubles : icône de camion.
- Nom des marchandises (demande d'une testeuse : « du mal à repérer l'élément d'après son seul logo ») :
  souris sur un étal ou un stock → une étiquette avec son nom ; personnage arrêté 1,5 s près d'un étal ou d'un
  stock → une bulle de pensée au-dessus de lui (marche aussi au doigt, sur l'iPad). names_draw.go ;
  capture : CAPIDLE=1 avec CAPAT.
- Domaine : les palettes de canne et de blé ne sont plus cachées (« il faut guider le joueur ») ; celle de la canne dit « Il faut la réserve de canne (ferme
  exotique) » (elle ne voyait pas d'où viendrait le sucre de canne après le whisky).

## 27/12 — La bibliothèque
Demande : « Commencer la bibliothèque ». Ses réponses : une seule salle, des étagères par genre (contes → primaire, romans → collège,
sciences → lycée, histoire → université) ; le directeur (20 points d'université) ; le joueur choisit le livre à écrire ; un livre
s'échange contre 1 000 primaire, 500 collège, 200 lycée ou 100 université ; auteurs et autrices en points d'université (10, 20,
30… ; 20 au plus), 5 par livre, chacun divise le temps par deux ; ouverte avec le premier point d'université, juste après l'école
sur la carte. Puis : le directeur écrit seul au temps de base, tables et étagères achetées avec de l'argent, contes 4 h, romans 8 h,
sciences 16 h, histoire 32 h, rien hors ligne (comme les autres lieux du bas), échange au guichet (un bouton).
- sim/biblio.go (modèle : la caserne) : 4 tables (1 × 10⁵ €, ×100 chacune : la 2e sert dès le 6e auteur), 4 étagères
  (5 × 10⁴ €, ×10), 20 auteurs assis 5 par table (les auteurs 6 à 10 à la table 2…). Le genre d'une table se choisit au
  guichet ; un livre fini, le suivant du même genre commence (en changer abandonne le livre en cours). L'état tient dans
  g.Levels (biblio.genre_n, prog_n en millionièmes, livres_<genre>, ecrits) : rien à ajouter à la sauvegarde.
- Ouverture : compteur ecole.univ_gagnes (school.go, graduate) ; les parties d'avant : des points d'université en poche ou
  un achat payé en points d'université suffisent.
- biblio_draw.go : direction et accueil (guichet, case du menu) à gauche, salle d'écriture au tapis vert (tables, lampes
  vertes, livre ouvert qui se remplit, plume), rayonnages à droite (une reliure par livre rangé). Menu : tables (genre,
  avancement, temps restant) et échange (1 ou tout). Touche L de partout. Badges : Rat de bibliothèque, Chut !, Il était
  une fois, Grande bibliothèque, Cercle des écrivains. Capture : CAPBIB=1 (2 : menu et aide ; 3 : tout juste ouverte).
- Équilibrage vérifié sur deux parties (la sienne : un élève d'université en 31 min, 6 tables → 100 points ≈ 8 h 30 ;
  son testeur : 46 s → ≈ 13 min). Sa décision : on garde. Un vrai gain en début de partie, peu d'intérêt ensuite,
  « et c'est tant mieux ». À revoir après les tests.

## 26/12 — L'hôtel
Demande : « Hôtel — Le joueur achète un agent d'accueil, des chambres, les hommes et femmes à tout faire, le personnel de
ménage… » puis ses réponses (linge à la filature, plan A, un employé de chaque par étage, meubles du magasin de meubles jusqu'au
niveau 5, truffe du palais, pâte à tartiner, un étage par étoile, croissant, pain au chocolat, miel, lait). « Oui, ça me va,
tu peux commencer l'hôtel. »
- Sur la carte après le magasin de meubles (rangée du haut, règle des paliers : coefficient 2,362e8 dans TestPaliers).
  Pas d'incendie (absent de hotIDs), des voleurs (les clients du rez-de-chaussée s'en vont sans payer).
- Plan : à gauche le rez-de-chaussée (restaurant du petit-déjeuner en haut, réserve et salle de pause au milieu, accueil et
  ses quatre guichets en bas, la porte au tapis rouge) ; à droite les quatre étages côte à côte (2 × 5 chambres de part et
  d'autre du couloir, l'ascenseur en bas, le chariot de ménage au milieu du couloir). L'ascenseur : un petit temps d'attente
  puis on réapparaît à l'étage.
- Achats (argent) : 40 chambres une à une, 19 buffets un à un, les agents d'accueil (4), les hommes et femmes à tout faire
  (un par étage), le ménage (un par étage), la réserve (10 produits par palette, +5 par niveau). Formations des hommes et
  femmes à tout faire : une case par étage dans la salle de pause, 10 puis 20 points du collège, 10 puis 20 du lycée.
- Meubles (lit, table de chevet, armoire, chaise, table) : niveau = nombre de meubles montés dessus. Durée de vie en
  clients : lit 5, chevet 7, armoire 3, table 10, chaise 20 ; au bout, −1 niveau (au niveau 1 : il disparaît, on le
  remplace). L'employé apporte d'un coup tous les meubles qui manquent (un chariot) et, une fois par départ de client, un
  meuble de plus pour monter le plus bas jusqu'à son niveau. Jamais dans une chambre prête ou occupée.
- Ménage : draps obligatoires, puis serviette, savon, feuille, crayon, truffe ; un objet par voyage, +1 tous les 5 points
  du collège (6 : toute la chambre). Chaque employé fait les chambres de son étage chacune son tour (au début, il revenait
  toujours aux trois premières et les autres restaient « à faire »).
- Panneaux : occupée (rouge), à faire (orange), prête (vert), fermée (gris, pas de lit).
- Clients : taxi → clé à l'accueil (sans agent : le joueur derrière le premier guichet ; sinon, fâché au bout de 2 min) →
  une chambre prête d'un étage ouvert (un par étoile) → nuit de 90 s (60 % à 5 étoiles, et des taxis deux fois plus
  souvent) → 3 envies parmi les 19 → buffet, table → paiement : HotBase × niveau moyen des meubles (HotBase 4,5e11 : un
  hôtel tout équipé rapporte environ deux fois le magasin de meubles tout équipé, TestHotel). Sur 8 : 0-3 la réputation
  baisse, 4-7 elle monte, 8 elle monte et +20 % de pourboire.
- Fournitures : pas de quais ni de drones ; la camionnette de l'hôtel achète un de chaque produit qui manque toutes les 4 s
  aux vitrines (ou réserves) des commerces, qui sont payés (comme l'hôpital et sa pharmacie). Nouveaux produits : Draps (toile
  de coton) et Serviette de bain (fil de coton), deux métiers de la filature, cachés tant que l'hôtel n'est pas acheté
  (extension de la filature montée : 7 351 471,7 / 4 051 216,9).
- Points d'école : primaire (marche, montage, vitesse du ménage, guichets), collège (charge du ménage), lycée (gains).
- Badges : Bienvenue à l'hôtel, Toutes les chambres, Personnel au complet, Premier client, Bonne adresse, Palace, Tout
  confort (500 meubles), Draps tout propres (1 000 chambres), Petites attentions (100 pourboires), Suite royale (une chambre
  tout en niveau 5). Capture : CAPHOTEL=1 (2 : tout juste acheté ; 3 : trois chambres, un employé de chaque).
- Ses retours, le même jour :
  - « A la filature, ouvre tout de suite les draps et les serviettes de bain et mets-les en vente là où est vendu le
    reste » : les deux métiers ne demandent plus l'hôtel ; leurs vitrines étaient déjà à la mercerie.
  - Le chariot de ménage : « il faut que quelqu'un remplisse le chariot, non ? ». C'est l'homme ou la femme à tout faire
    de l'étage : quand il n'a pas de meuble à monter, il va à la réserve et le remplit (6 de chaque : draps, serviettes,
    savons, feuilles, crayons, truffes) ; tout de suite s'il n'y a plus de draps (sans eux, aucune chambre ne rouvre). Le
    ménage ne se sert plus qu'au chariot.
  - Chaque chambre a sa salle de bain (d'après celle de la prison : damier, douche à paroi vitrée, lavabo et miroir,
    toilettes), contre le mur du fond ; la serviette y pend, le savon est sur le lavabo. Les chambres passent de 620 à
    920 de large, les étages de 1 500 à 2 280.
  - « Dans les couloirs, les gens doivent pouvoir se croiser sans se superposer » : couloirs de 400 (au lieu de 220) et
    deux voies (on tient sa droite : ceux qui montent à 80 à gauche du milieu, ceux qui descendent à 80 à droite) ; de
    même dans l'allée du rez-de-chaussée, dont le tapis s'élargit.
  - La charge du ménage passe en points du primaire, comme ailleurs.
  - Avec le chariot à remplir, un hôtel tout équipé rapportait moins : HotBase 5,5e11 (≈ 2 fois le magasin de meubles).
  - « Le lit doit être posé contre un mur et pas devant une porte » : la tête du lit contre la cloison de la salle de
    bain, dont la porte descend en bas de cette cloison ; « La table peut être dans un angle. La chaise devant la
    longueur » : la table dans l'angle du bas côté couloir, la chaise au-dessus, son dossier vers la chambre.

## 28/12 — Le musée

Sa demande : « Premier lieu en bas à gauche, avant même l'école. Offert dès le départ, avec la ferme et l'école. […]
Le bouton « Badges » en haut disparaît. Les badges […] sont maintenant dans le musée. Des visiteurs (fictifs, pour
faire joli) viennent s'y promener et regarder. Chaque badge rapporte 1 € par minute […] Une vitrine complète obtient un
bonus de ×1000 aux gains. » J'ai calculé : 386 badges à 1 €/min, c'est 6 €/s (6 400 €/s avec toutes les vitrines
complètes), rien dès la crèmerie ; elle a choisi le pourcentage : « ok pour le pourcentage, rien à acheter, hors ligne oui ».

- sim/musee.go : le lieu (rangée du bas, MapOrder juste après la ferme ; Owned dès NewGame et forcé au chargement :
  les vieilles sauvegardes l'ont aussi). Rien à acheter, pas de clients (sells, hasStaff, NoRep : non).
- Le bonus : chaque badge +2 % aux gains de son lieu ; vitrine complète : bonus doublé. Les badges des lieux qui ne
  gagnent rien (EarnsMoney faux : école, bibliothèque, police, prison, pompiers, hôpital, ferme d'élevage, huilerie,
  musée) et ceux de Clairbourg : +0,5 % à toute la ville (doublé aussi). Il passe par earn (museeMult, en cache, recalculé
  quand un badge arrive) : il compte aussi hors ligne. MusOff (cmd/balance -sansmusee) l'éteint pour comparer.
- Simulation (balance -humain 3, 9 h 30 de jeu) : 1,10 M€ sans le musée, 1,53 M€ avec (+39 %) ; le supermarché
  après 1 h 30 de jeu au lieu de 2 h. En fin de partie, un lieu tout badgé gagne environ +36 % (9 badges) et la ville
  jusqu'à +30 % (60 badges « ville »).
- Les vitrines (MusVitrines : l'ordre de la carte, puis Clairbourg) : 6 par rangée, 8 médailles par rangée de vitrine ;
  un badge gagné = une médaille sur son socle, un badge manquant = un socle vide (« ? ») ; vitrine complète : cadre doré
  et étincelles ; la plaque dit le nom, le compte et le bonus. S'arrêter sur le tapis devant une vitrine ouvre la page
  de ses badges (avec la ligne du bonus) ; la case du guichet, tous les badges. Un nouveau lieu a sa vitrine tout seul
  (dès qu'il a des badges et sa place dans MapOrder).
- Des visiteurs (6, +1 tous les 10 badges, 40 au plus) entrent, regardent 3 à 6 vitrines (le plus souvent la voisine)
  par les allées, puis s'en vont.
- Le bouton « Badges » du haut et celui de la carte ont disparu ; elle a demandé de garder une lettre : B (M coupe le
  son), écrite dans le hall du musée. U : aller au musée.
- Le tutoriel : une étape « Allons voir le musée » après la page des points (tutoMusee, ajoutée en fin de liste pour ne
  pas décaler les étapes d'une partie sauvegardée en plein tutoriel ; tutoNext, tutoStep).
- 4 badges : Visite guidée, Pièce de collection (1 vitrine complète), Commissaire d'exposition (10), Conservateur
  (200 badges).
- Sa question : « Y a-t-il un bonus du genre "Tous les objets du perso au max" ? Ça pourrait aller dans la vitrine
  "Mairie" ». Il n'y en avait pas : une vitrine « La mairie » (après le musée… dans MusVitrines, avant Clairbourg ; elle
  compte pour toute la ville, +0,5 % par badge) reçoit le veilleur de nuit (g_veilleur, venu de Clairbourg : même ID,
  rien ne se perd) et 6 badges du personnage : chaussures, sac, toque au maximum ; arrosoir + sifflet + mégaphone ;
  les quatre pièces du diplômé ; « Garde-robe de légende » : tous les objets au maximum.

## 29/12 — Le Grand Restaurant (38e lieu, après l'hôtel)
Demande : « Restaurant classique. Sel et poivre à chaque table. Vin rouge. Entrée, plat, desserts. Compliqué car tout
se fait sur place. Les chefs sont débloqués trois par trois. Grand restaurant. Vol. Incendie. Pourboire. » Puis ses
douze plats. Discussion avant de coder : « tout se fait sur place » = la cuisine fait tout (les produits bruts arrivent
en camion, rien de tout prêt : frites, mayonnaise, meringue, sorbet, feuilletage faits par les chefs) ; le homard avec
des pommes vapeur ; la dorade (qui n'existe pas) remplacée par le cabillaud du port ; le nom : « Le Grand Restaurant ».
- sim/grand.go : bâti comme le restaurant de la mer (setupResto), sans terrasse, la salle élargie (GrandDX = 2000) :
  douze postes (deux rangées : en haut les entrées puis deux desserts, en bas les plats puis les deux autres), 36
  palettes plus étroites, 21 tables (9 de 2 puis 12 de 4, +15 % chacune). Les postes s'achètent par trois (une entrée,
  un plat, un dessert) : bundleUnlocks, sorti de newMer (la mer : par deux).
- Trois services : restoCourse (creperie.go) généralise la mer : le service suivant n'arrive (MerMainDelay après) qu'une
  fois le précédent mangé ; le chef le prépare pendant ce temps. Le test vérifie qu'aucun plat n'arrive trop tôt.
- La desserte : sel et poivre (un de chaque par table), vin rouge (un pour deux), payés ×3 et ×6. Le poivre sert aussi
  au foie gras : deux palettes (la réserve et « desserte_poivre ») ; les camions remplissent la moins pleine
  (grandPallet), les commis ne se servent jamais dans un frigo de la salle (pickJob : crepFridgeSt), les serveurs
  prennent celle de la desserte (crepFridge). Les tables : rondes, nappe blanche, sel, poivre et bougie dessinés.
- Fournisseurs : un quai de plus à ma ferme (le premier du nord, x 4550 : FarmNDocksX0), à la ferme exotique, au port
  (tout en haut, au-dessus du supermarché : en bas il n'y avait plus de place ; la voie de livraison monte d'autant), à
  la boucherie, à l'huilerie, à la crèmerie, au domaine (encore au-dessus) et à la boulangerie (élargie à 3850).
- Prix : coefficient 1,937e9 (TestPaliers) ; GrandBase 1,6e11 (+12 % par plat) : tout équipé, 1,3e11 €/s, contre
  8e10 pour l'hôtel (TestGrand, TestHotel). Points d'école : chefs des entrées (suc), des plats (sal), des desserts (nat).
- Incendies : les plats chauds, la friteuse, les fours de la meringue et du feuilletage. Voleurs comme à la mer.
  Commandes des particuliers (dès trois plats), du commissariat, de la prison, de la caserne et de l'hôpital.
- Badges : Table réservée, La carte complète, Toute la brigade, Le premier couvert, Salle comble, Frites maison, Roi du
  homard, Mille feuilles mille couches. Dessin (grand_draw.go) : parquet en point de Hongrie, tapis rouge bordé d'or,
  lustres, murs crème à moulures dorées, jardin à la française avec fontaine ; serveurs en noir et blanc, chefs à toque.

## 29/12 — Aide : les commandes des restaurants et de la pharmacie
Demande : « corrige l'erreur que tu as repéré dans l'aide ». L'erreur annoncée (des paragraphes de la pharmacie dans
l'aide du restaurant de la mer) n'existait pas : mauvaise lecture de ma part. En vérifiant les commandes des
restaurants, trois textes de l'aide (place_help.go) étaient vraiment dépassés : la crêperie (il manquait le stand du
zoo, le commissariat, la prison, la caserne et l'hôpital), la pizzeria (le stand de pizzas du zoo et l'hôpital), la
pharmacie (« Plus tard, l'hôpital aura besoin des remèdes » : il existe, et il prend dans les armoires une boîte de
chaque remède qui lui manque toutes les 8 s, et la paie). en.txt suit.

## 29/12 — Plus de commandes aux restaurants, sauf la crêperie et la pizzeria
Demande : « Retire les commandes aux restaurants autres que la crêperie et la pizzeria ». Au restaurant japonais,
à celui de la mer et au Grand Restaurant : plus de commandes de particuliers (japOrder, merOrder, grandOrder
supprimés), ni de la cantine (le japonais), ni du commissariat, de la prison, de la caserne et de l'hôpital ; plus
de caisse des commandes (japon.go, atelier.go). Leurs points d'école sur les commandes (logistique, cadeaux ; au
japonais « Réclame ») disparaissent : au chargement, ceux déjà placés sont rendus (save.go), et une commande en
cours dans l'un d'eux est annulée. La crêperie (crêpes nature) et la pizzeria gardent toutes les leurs. Aide et
en.txt suivent.

## 29/12 — Bibliothèque : le directeur n'écrit qu'à une table
Remarque : « Quand il n'y a aucun auteur à une table de la bibliothèque, on peut quand même créer un livre. C'est
bizarre. » (le directeur écrivait seul à toutes les tables à la fois). Sa décision : le directeur à une seule table.
- sim/biblio.go : BibDirectorTable (la première table achetée sans auteur) et BibWrites (des auteurs, ou le
  directeur) ; aux autres tables sans auteur, le livre attend (stepBiblio, BibLeft). Rien à changer à la sauvegarde.
- biblio_draw.go : au menu, « Le directeur, seul » ou « Personne » et « En attente : il faut un auteur à cette
  table. » ; sur la table, « Personne n'écrit : il faut un auteur » (sans plume). Aide et en.txt suivent ; TestBiblio
  le vérifie.

## 29/12 — Badge « Tout le troupeau » : on garde la règle
Remarque : « je n'ai pas le badge "Tout le troupeau" ». Sur sa sauvegarde du 22/12, il ne manquait que les trois
réserves de peaux (achetées, pas offertes), cachées tant que la Maison de la Mode (ou la papeterie) n'est pas achetée.
J'avais fait que les déblocages qui attendent un autre lieu ne comptent plus ; sa décision : « Non. Le badge doit se
débloquer quand le joueur a acheté tout ce qu'il peut (ou pourra) acheter. » Changement annulé : allUnlocked compte
tout, même ce qui n'est pas encore visible.

## 29/12 — « Se débloquera avec … » : le joueur ne doit pas douter
Demande : « le joueur ne doit pas douter. Il faut faire apparaître, partout où ça se produit, un truc du genre "Cet
endroit se débloquera avec [lieu concerné]" (par exemple à la ferme pour la grange à foin ou pour le silo à blé, à
la ferme exotique pour l'hévéa...) », « ça se produit aussi à la crèmerie, avec les milk shake », et « un joueur qui
ouvrirait la boulangerie avant la ferme exotique verrait une case grisée sous les brioches, les croissants et le pain
au chocolat lui disant qu'il faut d'abord ouvrir la ferme exotique ».
- Les déblocages cachés qui attendent un autre lieu (Secret) sont montrés verrouillés tant qu'aucun de leurs lieux
  n'est acheté : Unlock.Avec / AvecText, waitFor (place.go), ShowLocked. Concernés : grenier à foin, silo, réserves de
  cire et de feuilles (ma ferme) ; réserve de canne, sève, hévéas (ferme exotique) ; brou (huilerie) ; peaux (élevage) ;
  surplus de la filature, du fleuriste, du sylviculteur, de la teinturerie ; milk-shakes de la crèmerie (ferme
  exotique, port, huilerie). Une fois le lieu acheté, on revient à l'ancien comportement (caché tant qu'il manque
  un achat sur place) ; les hévéas restent montrés : « Se débloquera avec la semellerie de la Maison de la Mode ».
- Les déblocages qui demandent les produits d'un autre lieu (needsMet, Unlock.Need) : tant que ce lieu n'est pas
  acheté, leur case dit « Se débloquera avec la ferme exotique » (MissingPlaces ; plusieurs : « … la crèmerie et la
  ferme exotique »), puis, le lieu acheté, ce qu'il y manque (« Il faut la chocolaterie (ferme exotique) »).
- La raison s'écrit sur deux lignes si besoin (sayWrap). placeName connaît maintenant le port (« le port »).
- Badges « tout débloquer » : inchangés (tout compte, même ce qui attend un autre lieu).
- Question : « Tu appliques bien ça à tous les lieux ? » Vérifié par un test (jetable) : dans chaque lieu, chaque
  déblocage qui attend un autre lieu est montré, avec « Se débloquera avec … » (ou le produit qui manque). Restaient
  les espaces fermés du supermarché (« FERMÉ — Il faut la crèmerie ») : maintenant « Se débloquera avec la crèmerie »,
  la Poissonnerie (qui n'avait aucun texte) « … avec le port », les Boissons « … avec le domaine ou les milk-shakes de
  la crèmerie ». Les rayons d'un espace ouvert gardent « Depuis la boucherie » (le produit doit d'abord y être fait).

## 30/12 — La fabrique de pâtes

- Demande : « La fabrique de pâtes : du coup, on peut la mettre après la pâtisserie […] Pour la semoule, je la verrais bien
  prendre le blé dans le silo à blé et le transformer elle-même en semoule. […] Les pâtes seraient vendues au supermarché. »
  Puis : « Avec boutique, avec les œufs, et oui aux raviolis. […] des points spécifiques pour le moulin qui fait la semoule et
  toutes les autres avec d'autres points "machines" » et « on met bien après la pâtisserie et tous les prix suivants changent.
  Rien n'est offert à l'ouverture du lieu ».
- sim/pates.go : un atelier générique (workshopSpec) de 13 machines. Le moulin à semoule (blé → 8 semoules par mouture,
  attend le silo de la ferme) puis 12 presses : spaghetti, coquillettes, penne, macaronis, fusilli, farfalle, linguine,
  rigatoni (semoule seule), tagliatelles et lasagnes (+ œufs), raviolis (+ œufs + steak haché de la boucherie), tortellinis
  (+ œufs + fromage de la crèmerie). Rien n'est offert : même le moulin s'achète. Un pastier par machine.
- Le silo à blé s'achète maintenant dès qu'on a le domaine OU la fabrique de pâtes ; son drone emporte aussi le blé à un
  nouveau quai du nord de la ferme (FarmNDocksXP) ; la crèmerie et la boucherie ont un quai vers la fabrique.
- Prix : placée juste après la pâtisserie, tous les lieux suivants coûtent deux fois plus (accepté) ; TestPaliers mis à jour.
- Supermarché : un espace « Pâtes » (13 produits), avant les huiles. Commandes : parfois des pâtes (même pas encore ouvertes).
- École : « Meuniers » (moulin : vitesse, rentabilité) et « Mécaniciens » (presses : vitesse, rentabilité).
- Badges : les 4 du lieu + « Un kilomètre de spaghetti », « Le plat des enfants » (coquillettes), « Petits coussins farcis » (raviolis).
- Dessin (pates_draw.go) : 13 icônes, un moulin de pierre à meules, des presses vertes-blanches-rouges à filière de bronze ;
  pastiers en tablier vert. Captures : CAPPATES=1 (toute équipée), 2 (tout juste achetée).
- Glacier (demande) : la palette de mûres est juste après celle des fraises, près de la machine à glace à la mûre (avant,
  tout au fond à droite : les ouvriers traversaient tout l'entrepôt).

## 30/12 — Point « Arbres fruitiers » de la ferme exotique

- Remarque : le texte citait les arbres « jusqu'à orangers » sans la sapotille. Le sapotillier profitait déjà du point
  (toutes les colonnes de la ferme exotique) : seul le texte est corrigé (FR et EN).

## 30/12 — Bibliothèque : un macaron « livre » sur la carte

- Demande : « Le ! indique qu'on peut acheter quelque chose. Il faut un autre symbole pour dire "Il y a des livres
  disponibles à l'échange" (ça peut être un livre) ». Sur la carte, la tuile de la bibliothèque porte une pastille bleue
  avec un livre ouvert dès qu'un livre rangé attend l'échange au guichet (bookBadge, ui.go)  ; il se met en haut à gauche de la tuile
  (précision : « il faut les deux. ! si on peut acheter quelque chose et le livre (en haut à gauche, par exemple) ») : le « ! »
  reste en haut à droite.

## 30/12 — Aide de l'école : la bibliothèque à l'université

- Remarque : « L'aide ? de l'école ne parle pas, dans l'onglet université, de la bibliothèque ». Une ligne ajoutée
  (place_help.go, schoolPointUses) : offerte avec le premier point d'université, directeur 20 points, auteurs et autrices
  10, 20, 30… points (20 au plus), ses livres rapportent des points d'école au guichet. Traduite (en.txt).

## 30/12 — Le restaurant italien

- Discussion : « Je n'aime pas l'idée de mettre deux restaurants à la suite », puis « on va le mettre après le centre
  aquatique. Pas de pain. Ca fait trop avec les pâtes. L'eau est sous-entendue partout. On va mettre de la bière » ; la carte
  de 12 plats proposée : « La carte me va, tu peux y aller ».
- sim/italien.go : le troisième restaurant (le japonais, la mer et le Grand Restaurant deviennent 4e, 5e, 6e), bâti comme
  le restaurant de la mer (setupResto, sans terrasse). Chaque client prend une assiette de pâtes et une bière (frigo des
  bières en salle, ×5 le prix du domaine). 12 chefs achetés un par un (rien n'est offert) : spaghetti bolognaise et
  carbonara, penne all'arrabbiata, macaronis au fromage gratinés, farfalle jambon-crème, rigatoni aux courgettes, fusilli
  au pesto, tagliatelles crème-saumon, linguine aux palourdes, raviolis sauce tomate, tortellinis crème-fromage, lasagnes
  bolognaises. Les pâtes sèches viennent de la fabrique de pâtes, les sauces des produits bruts : 28 palettes (étroites,
  comme au Grand Restaurant), 15 tables (6 de 2, 9 de 4). Pas de commandes (comme les restaurants depuis le 29/12).
- Quais vers l'italien : fabrique de pâtes, boucherie, crèmerie, ferme (nord, FarmNDocksXI ; les arbres reculent), ferme
  exotique (poivre), huilerie, herboristerie (basilic), port (saumon, palourdes), domaine (vin blanc, bière).
- Prix : tous les lieux suivants coûtent deux fois plus (TestPaliers) ; une voiture de police de plus (10).
- École : un seul groupe « Chefs » (vitesse, rentabilité), les commis et les serveurs comme ailleurs.
- Badges : les 3 du lieu + « La première assiette », « La trattoria du quartier », « Comme à Bologne » (500 bolognaises),
  « Le vert du basilic » (200 pestos), « Couche après couche » (des lasagnes).
- Dessin (italien_draw.go) : sol en tomettes, murs ocre au liseré vert-blanc-rouge, carrelage vert d'eau en cuisine,
  marmite et poêle de sauce à chaque poste, nappes à carreaux verts, une Vespa et un tonneau dans la salle, l'enseigne
  TRATTORIA, et derrière le mur de droite une petite place pavée avec sa fontaine et deux citronniers. Captures : CAPITAL=1.

## 30/12 — Ferme exotique : vanille et cannelle agrandies

- Demande : « doubler (vers le haut) la taille du champ de vanille. Même avec des points école, on en manque tout le
  temps ». Au-dessus, les quais de la rivière : seulement deux rangées de plus (7 rangées, 21 plants au lieu de 15) ;
  pour doubler quand même la récolte, la vanille pousse plus vite (12 s → 8,4 s). Elle a accepté (« Soit »).
- « Mets le champ de canelle de la même taille » : les cannelliers ont aussi 7 rangées (21 plants), même vitesse
  qu'avant. Les nouvelles cases viennent après les anciennes : les sauvegardes gardent leurs plants.

## 30/12 — L'aéroport

Demande : « J'aimerais bien l'aéroport. Un lieu comme le parc aquatique qui ne demande rien. Par contre, incendie et
voleurs. » Puis : « Drugstore fourni et super les passagers qui tentent de passer des trucs mais pas des terrorristes
non plus. Cela doit rester un jeu bon enfant. Super les cars. »

- Dernier lieu de la rangée du haut (après le Grand Restaurant). Ne demande rien aux autres lieux ; ouvert seulement
  quand elle joue (comme le parc aquatique). Pas de commandes. EarnsMoney : oui (billets, amendes, drugstore).
- Parcours d'un passager (sim/aeroport.go) : la navette le dépose → un des six comptoirs d'enregistrement (le billet
  s'y paie, la valise part sur le tapis) → un des cinq portiques de sûreté → parfois le drugstore (huit rayons, une
  caisse) → les sièges de sa porte → l'embarquement quand son avion est garé. Les avions (un par porte, 20 places, puis
  « avion plus grand » jusqu'à 100) : en vol, atterrissage, débarquement, embarquement, décollage ; décalés, pour ne
  pas tous partir ensemble.
- Les passagers qui débarquent sont des touristes : si l'hôtel est ouvert, un quart d'entre eux y part en taxi
  (Hotel.Tourists, compté au départ du taxi).
- Sûreté « bon enfant » : 6 % des passagers tentent de passer quelque chose de drôle (une meule de fromage, un pot de
  miel géant, quarante croissants…). C'est saisi, une bulle le montre, ils paient une amende et repartent.
- Drugstore fourni : magazines, chewing-gums, bonbons, jouets, truffes, parfum, livres reliés, whisky ; la camionnette
  de l'aéroport les achète aux commerces de la ville (qui sont payés), comme celle de l'hôtel.
- Un employé par ressource (comptoir, portique, porte, caisse du drugstore) ; au premier de chaque, elle peut tenir le
  poste elle-même. Points d'école : Enregistrement, Sûreté, Embarquement, Comptables.
- Voleurs : les deux caisses. Incendie : une zone par porte (le kérosène).
- Badges : Bienvenue à bord, Tout l'aéroport, Équipage au complet ; Premier décollage, Plaque tournante (500 vols),
  Rien à déclarer ? (100 saisies), Bienvenue à Clairbourg (100 touristes à l'hôtel), Gros porteur (un avion de 100 places).
- Gains d'un aéroport tout équipé : ≈ 2,5 × 10¹¹ €/s (deux fois le Grand Restaurant). Mesuré par TestAeroport, qui
  sépare les gains de l'hôtel.
- CAPAIR=1 (tout équipé), 2 (tout juste acheté), 3 (le premier de chaque) pour les captures.

## 31/12 — L'aéroport : les pannes

Demande : « Ajouter les pannes » (comme au centre aquatique).

- sim/aeroport_fix.go : un comptoir (avec une file), un portique (avec une file) ou une passerelle (pendant
  l'embarquement) peut tomber en panne, en moyenne toutes les 40 minutes chacun. Un comptoir ou un portique en panne
  ne sert plus et sa file part vers un autre qui marche (s'il y en a un) ; une passerelle en panne arrête
  l'embarquement de sa porte (l'avion attend). On ne le choisit plus tant qu'il est en panne.
- Réparateurs (5 au plus) : embauchés dans l'atelier de maintenance, en bas à droite du hall. 5 minutes par
  réparation, plus vite avec les points d'école « Réparateurs » (pts_repar, comme au centre aquatique), deux fois
  plus vite quand elle se tient à côté. Sans réparateur, la panne reste (l'aide le dit).
- Badge « Clé à molette » : 100 réparations. « Équipage au complet » demande aussi les 5 réparateurs.
- TestAeroportPannes : 2 h, des pannes des trois sortes, des réparations, les avions partent toujours.

## 31/12 — L'aéroport figé jeu fermé

Demande : « L'aéroport, est-ce que c'est possible que ça soit comme le centre aquatique, le zoo, le parc
d'attraction : rien hors ligne. On revient et c'est comme c'était quand on était parti ».

- Il ne gagnait déjà rien hors ligne ; maintenant il est aussi gardé tel quel (sim/aeroport_save.go,
  PlaceSave.Aeroport) : chaque passager (où il est, son état, sa file, son siège, sa valise, ses achats, sa saisie),
  les avions (en vol, garés, combien à bord), la navette, les valises sur le tapis, les pannes et les réparateurs.
  Au retour, tout reprend là où c'était (aucun vol, aucun billet de plus).
- Une sauvegarde abîmée ne bloque personne : un passager sans sa file repart, un réparateur sans panne rentre.
- TestAeroportSauvegarde : JSON aller-retour, une heure d'absence, même passagers aux mêmes places, mêmes files,
  mêmes avions, même panne ; puis les avions repartent.
- AirShowcase marque ses achats payés (sinon la sauvegarde les oubliait).

## 31/12 — Route du nord de ma ferme : les camions roulent à droite

Demande : « A la ferme, sur la route au nord, les camions roulent à gauche au lieu d'à droite. Change le sens de
circulation des camions (de gauche à droite au lieu de droite à gauche). »

- drawNorthTruck (world.go) : sur la voie du bas de la route du nord, le camion arrive maintenant par la gauche et
  repart vers la droite, cabine vers la droite (avant : de droite à gauche, sur la voie de gauche). Les quais du bas
  ne changent pas (ils roulaient déjà à droite).

## 31/12 — Fabrique de pâtes : les quais près de l'entrée

Demande : « à la fabrique de pâte, rapprocher les quais de camion de l'entrée. Ils n'ont rien à faire tout au bout. »

- Comme à la crèmerie : le bâtiment monte de 150 (lift) et ses quais passent sous les vitrines, le premier (vers le
  supermarché) juste à droite de la porte des clients (dockX0 1340), celui du restaurant italien juste après.
  Avant : tout au bout à droite, après la dernière vitrine (dockNear).

## 31/12 — Supermarché : pas d'attente devant un rayon au cadenas

Demande : « au supermarché, quand un étal a un cadenas dessus (objet qui n'est plus fabriqué), le client n'attend pas
devant. Il se rend devant, lit la pancarte indiquant objet non fabriqué puis s'en va. Aucune raison qu'il attende. »

- ai.go (cShop) : devant un rayon vide dont plus aucun lieu acheté ne fabrique le produit (rayonLocked, rayons.go),
  le client reste 1,2 s (il lit la pancarte) puis passe à l'article suivant, sans s'impatienter et sans compter un
  « raté ». S'il ne repart avec rien du tout, c'est comme avant (il s'en va mécontent).
- TestRayonCadenas.

## 31/12 — Fabrique de pâtes : les palettes au-dessus de leurs machines

Demande : « décaler vers la droite le stock d'oeuf, de viande et de fromage pour qu'ils soient au dessus des machines
qui en ont besoin afin de limiter les mouvements des employés ».

- Option `palNear` des ateliers (atelier.go, palNearX) : chaque palette se pose au-dessus de la première machine qui
  l'utilise (sans chevaucher celle d'avant). Pâtes : le blé reste au-dessus du moulin, les œufs vont au-dessus de la
  presse à tagliatelles, le steak haché au-dessus des raviolis, le fromage au-dessus des tortellinis.

## 31/12 — Bibliothèque : on voit le directeur écrire

Demande : « on ne voit toujours pas physiquement le directeur écrire un livre. Il peut l'écrire dans son bureau mais
dans ce cas, rajouter une bulle au dessus de lui avec le livre de la couleur en question ».

- biblio_draw.go (bibWritingBubble) : quand le directeur écrit seul (BibDirectorTable, table sans auteur, genre
  choisi), une bulle de pensée au-dessus de lui à son bureau : un livre ouvert dont la couverture a la couleur du
  genre, des lignes qui se remplissent avec l'avancement, une plume qui bouge, et une petite barre d'avancement.

## 31/12 — Les quais des ateliers centrés sous les vitrines

Demande : « à la patisserie, rapprocher les quais de livraison de l'entrée afin de les centrer à peu près sous les
étals, afin d'équilibrer les déplacements des drones. Vérifie les autres lieux. »

- Option `dockMid` des ateliers (atelier.go, centerDocks / dockMidXs) : les quais, un tous les 300, centrés sous la
  rangée des vitrines ; un quai qui toucherait la porte des clients (x = 1250) passe à sa droite, aucun ne va sous
  la file de la caisse.
- Appliquée à la pâtisserie, au glacier et à la boulangerie (avant : tous les quais après la dernière vitrine), à la
  boucherie (avant : ceux du supermarché et de la crêperie au milieu, les cinq autres au bout à droite) et à la
  fabrique de pâtes (ses deux quais, rapprochés de l'entrée hier, sont maintenant au milieu de ses vitrines).
- Vérifiés sans changement : la crèmerie (ses douze quais sont déjà centrés), la ferme exotique, la ferme d'élevage
  et l'huilerie (à peu près centrés) ; le fleuriste, la teinturerie, la filature (et l'herboristerie) : leurs drones
  ne portent que les réserves destinées aux autres lieux, et leurs quais sont juste sous ces réserves.

## 31/12 — L'animalerie (après l'aéroport)

Demande : « J'aimerais bien l'animalerie ». Ses réponses : « Des accessoires et des animaux, mais qui ne sont ni
nourris, ni reproduits (ce ne sont pas des éleveurs. Juste des vendeurs). Les animaux apparaissent "par miracle" » ;
« Ceux qui n'existent pas sont produits sur place. Ceux qui existent (comme les selles de cheval, les colliers et les
laisses) sont livrés par camion » ; après l'aéroport ; des commandes des habitants ; « Très bien pour l'animalerie ».

- sim/animalerie.go, animalerie_draw.go. Trois parties :
  - à gauche, le hall des animaux : neuf enclos (poisson rouge, hamster, cochon d'Inde, lapin nain, perruche, canari,
    tortue, chaton, chiot : aquarium, cages, parcs, volière, terrarium), achetés un par un ; un pensionnaire arrive
    tout seul toutes les 12 s (plus vite avec « Enclos plus grands », qui en accueillent aussi plus) ; un vendeur par
    enclos (les vendeurs prennent les enclos achetés, dans l'ordre) attrape l'animal (2 s) et le tend au client ; sans
    vendeur, l'enclos ne vend rien (NoSale) ; un client n'emporte qu'un animal de chaque sorte ;
  - à droite, l'atelier : douze machines (croquettes chien et chat, pâtée, friandises, graines, granulés, paillettes,
    litière, balles, cages, paniers, arbres à chat), un ouvrier par machine ; leurs palettes au-dessus de la colonne
    de la première machine qui s'en sert (comme à la fabrique de pâtes) ;
  - au bout des vitrines, huit rayons d'accessoires qui existent déjà (laisse, collier, muselière, cravache, harnais,
    selle de la Maison de la Mode ; bol et jouet en bois du sylviculteur), revendus trois fois leur prix.
- Le camion de l'animalerie (toutes les 20 s, « Camion plus grand », point « Camion : vitesse ») achète en ville
  les ingrédients et les accessoires, comme le drugstore de l'aéroport (airBuy) : le fournisseur est payé.
- Prix : toute équipée, elle rapporte à peu près deux fois l'aéroport (TestAnimalerie : ≈ 4 × 10¹¹ /s) ;
  coefficient des paliers 2,523 × 10¹⁰ (TestPaliers).
- Commandes : des habitants ; une fois sur trois, « un papa pour l'anniversaire de sa fille » : un animal et ce qui
  va avec (un chiot, son panier et ses croquettes…).
- Badges : Bonjour les bêtes, Toute l'animalerie, Vendeurs au complet, Premier client, Bonne adresse, Animalerie de
  confiance ; Ami des bêtes (500 animaux vendus), Croquette d'or (1 000 sacs de croquettes), Le roi du perchoir
  (100 arbres à chat). Incendie : le four à friandises. Pas de « Sélection génétique » (les animaux ne mangent pas).
- Captures : CAPANIM=1 (toute équipée), 2 (tout juste achetée).

## 31/12 — L'animalerie en deux zones (comme la coiffure)

Demande : « séparer l'animalerie en deux zones : animalerie et accessoires. Les clients se rendent dans la zone de
leur choix. Un animal coûte très cher et la vitesse d'arrivée d'un animal est lente (à moins de mettre des points
marketing). Chaque zone a son propre parking et sa propre caissière. » Ses réponses : les produits de l'atelier vont
dans la zone des accessoires ; un animal vaut environ 20 produits ; un animal toutes les 2 minutes, +2 % par point.
- Zone 1, les animaux (le hall, porte à x 1250, caisse « caisse » à gauche) ; zone 2, les accessoires (porte à
  x 7150, caisse « caisse_acc » entre les vitrines de l'atelier et les huit rayons, décalés à x 7400). L'animalerie
  s'élargit à 9 800.
- Le client choisit sa zone en arrivant (animShelves, au prorata des rayons de chaque zone), arrive devant sa porte,
  se gare sur le parking de sa zone (ParkBlocks : un parking centré devant chaque porte, chacun avec ses deux-roues),
  paie à sa caisse et repart par sa porte (c.zone, comme à la Maison de la Mode).
- Deux caissières : « caissiere » (les animaux, clé gardée pour les sauvegardes) et « caissiere_acc » (nouvelle).
- Arrivées : 120 s par enclos (AnimArriveT), +2 % de vitesse par point du collège « Arrivées des animaux »
  (pts_arrivee) ; « Enclos plus grands » n'accélère plus, il agrandit seulement les enclos.
- Prix : un animal = 20 fois un produit de l'atelier (AnimPetBase = 20 × AnimBase, ×1,15 d'un animal au suivant) ;
  AnimBase recalé à 8,5e10 : environ 4e11/s dans TestAnimalerie, toujours ≈ 2× l'aéroport. TestPaliers inchangé.

## 31/12 — La clinique vétérinaire (sim/veto.go, veto_draw.go)

Ses choix : un commerce de la rangée du haut, après l'animalerie ; des animaux de compagnie ; consultation et
vaccins, radio/échographie/bloc, toilettage, remèdes ; des clients au hasard, en continu ; « un parcours selon le
mal » ; le toilettage dans une zone à part ; les remèdes faits sur place ; pas de commandes. Et : « Pour toiletter,
il faut du savon et une serviette, qui seront livrés par camion. »
- Deux zones (comme l'animalerie) : la clinique (porte à x 1250, accueil « caisse », secrétaire) et le toilettage
  (porte à x 6900, « caisse_toil », caissière du toilettage), chacune avec son parking (vetParkBlocks), sa salle
  d'attente (chaises) et sa caisse. Les clients génériques sont coupés ; les siens (VetClient) sont pas à pas dans
  stepVeto, comme les patients de la pharmacie.
- Clinique : 14 salles en haut (consultation ×6, radio ×2, échographie ×2, bloc ×2, chenil de réveil ×2, 3 cages),
  un employé par salle (vétérinaires, manipulateurs radio, échographistes, chirurgiens, soigneurs) ; le joueur peut
  aussi tenir une salle. Les maux : vaccin, puces, vers, maladie de peau → consultation ; mal au ventre → + écho ;
  patte cassée, objet avalé → + radio, bloc, chenil ; dents → bloc, chenil. Une salle pas encore achetée est sautée
  (et pas payée). Chaque client repart avec son remède (armoires de l'accueil) et paie à la secrétaire.
- Laboratoire : six remèdes (VetFirst, en fin de liste des marchandises) : vaccin (Givrex), antipuces (huiles de
  lavande et d'eucalyptus), vermifuge (thym + miel), pommade (crème au souci + cire), pansement digestif (Ambrazol +
  camomille), antidouleur (Cimalgine + baume à l'arnica). Le camion (20 s, comme l'animalerie : airBuy) achète
  ingrédients, savons (herboristerie) et serviettes (filature).
- Toilettage : 12 postes (bain, séchage, tonte, griffes ×3), une toiletteuse par poste ; 1 à 3 soins par client
  (chiots, chatons, lapins nains) ; le bain prend un savon, le séchage une serviette (sinon le soin est sauté).
- 32 achats à l'unité (salles, postes, machines), patience 240 s, points d'école : soins, machines, camion, marche,
  encaissement, patience, fidélité, comptable. Pas de « Sélection génétique » (on n'y nourrit pas les animaux).
  Incendie : la marmite des pommades.
- Prix : toute équipée ≈ 7 × 10¹¹ /s (TestVeto), environ deux fois l'animalerie ; coefficient des paliers
  4,595 × 10¹⁰ (TestPaliers).
- Badges : placeBadges (Docteur des bêtes, Toute la clinique, Clinique au complet, Clinique de confiance…) ; Bien
  soignés (500 animaux), Mains de chirurgien (200 opérations), Poils soyeux (500 toilettages).
- Captures : CAPVET=1 (toute équipée), 2 (tout juste achetée).

## 31/12 — L'huilerie : quais centrés ; la crèmerie : palettes au plus près des machines

- Huilerie : « centre les quais dans le lieu ». Ses onze quais (un tous les 300) étaient du milieu des six espaces
  jusqu'au bout à droite ; ils sont maintenant centrés sur ce milieu (x 1625 à 4855). Et « le carré coloré neutre
  sous L'HUILERIE est bizarre » : le carré de chemin sous l'enseigne (un reste du portail des clients, alors qu'elle
  n'en a pas) est enlevé.
- Crèmerie : « place l'entrepôt de manière à rentabiliser au maximum les mouvements des employés (par exemple :
  mettre à droite, au-dessus du milk-shake à la noisette, les noisettes) ». Option palBest des ateliers
  (palBestXs) : chaque palette vise le milieu des zones de dépôt des machines qui l'utilisent (noisettes au-dessus
  du milk-shake à la noisette, mûres au-dessus du milk-shake à la mûre, laits de chèvre et de brebis entre leurs
  yaourts et leurs fromages) ; le lait de vache reste à gauche (« ce lieu est un lieu de départ et le joueur
  a peu de points école à dépenser. Je veux aider son démarrage » : il est au-dessus des premières machines) ; rangées dans cet ordre, une tous les 220 au moins, écartées
  le moins possible de leur place idéale (régression isotone). Les palettes s'étalent sur toute la largeur.

## 31/12 — Tous les lieux : palettes au-dessus de leurs machines, quais au plus près des drones

- Demande : « regarde tous les autres lieux pour trouver ce qui pourrait être maximisé (j'aime ce qui est
  structuré : centre quand tu peux, ou pile au-dessus de la machine) », puis « Oui, garder à gauche » (les
  ingrédients de base des lieux de départ restent à gauche, comme le lait de la crèmerie).
- Ateliers (crèmerie, boulangerie, glacier, pâtisserie, pâtes) : la règle de la crèmerie devient celle de tous
  (alignPallets, atelier.go) : chaque palette au-dessus du milieu des machines qui l'utilisent, une tous les 220
  au moins, écartées le moins possible (régression isotone, spreadXs). Option palLeft : un ingrédient de base reste
  au-dessus de sa première machine (lait à la crèmerie, farine à la boulangerie, crème et œufs au glacier) ;
  palOrder garde l'ancien rangement (dans l'ordre de la liste).
- Restaurants (crêperie, pizzeria, mer, Grand Restaurant, italien) : les palettes de la cuisine aussi (pas les
  frigos ni les dessertes).
- Palais des Douceurs : dans chaque espace, ses palettes au-dessus de ses machines.
- Lieux à rangée du milieu (teinturerie, parfumerie, filature, papeterie) : les palettes changent de place dans
  la rangée (reorderMid, midOrder) ; les cuves et les palettes qui les nourrissent gardent leur ordre et leur place
  à peu près (programmation dynamique, slotDP). Maison de la Mode : la rangée du haut est rangée de même
  (reorderModeSupplies ; l'atelier du cuir garde ses places). Bricolage et meubles : déjà dans le bon ordre (une
  grille régulière, dont dépendent les arrêts du train), inchangés.
- Écart total palette ↔ machines (avant → après) : boulangerie 5390 → 2078, glacier 10547 → 3338, pâtisserie
  10726 → 2243, pizzeria 10252 → 2273, italien 31028 → 6459, Grand Restaurant 40697 → 12499, papeterie 11448 → 3212,
  Palais 68252 → 50782, Mode 44717 → 19420…
- Quais : « regarde également les quais de chargement dans tous les lieux pour rentabiliser le déplacement des
  drones ». arrangeDocks (quais.go, appelé par NewGame) : les quais gardent leurs emplacements (les rangées restent
  telles qu'elles ont été dessinées), mais chacun prend celui où les drones des étals qu'il sert volent le moins
  (étal → quai → base ; méthode hongroise). À la ferme, un quai peut passer de la route du sud à celle du nord
  (et inversement). Trajet total des drones : ferme −32 %, crèmerie −30 %, huilerie −33 %, port −25 %,
  ferme exotique −18 %, boucherie −14 %… La sauvegarde ne connaît que les noms des quais : rien ne change pour elle.
- TestModeCamions : les drones de l'élevage, maintenant tout près du quai de la Mode, vident les réserves de peaux ;
  le test compte aussi les peaux déjà sur le quai ou dans un drone.

## 31/12 — Le cirque (en cours) et le frigo de passiflore

- Le cirque (après la clinique vétérinaire, sim/cirque.go, cirque_draw.go) : sans animaux, des séances à heure fixe
  (portes ouvertes 90 s, puis chaque famille recrutée passe en piste, puis la sortie). Huit familles recrutées en
  argent, chacune avec son numéro de base ; quatre figures par famille, en points d'école (primaire → université,
  15 + 5 × famille + 5 × figure). Billets + quatre stands de friandises du Palais des Douceurs. Le camion du cirque
  achète costumes (Mode), maquillage (parfumerie) et accessoires (bricolage, cinq seulement : la règle des prix) ;
  le maquillage sert à chaque séance, costumes et accessoires dix séances ; sans eux, le numéro rapporte moitié moins.
  Pas d'incendie (pas de machine ; une famille recrutée ne doit pas brûler). TestCirque : ≈ 2,2 × la clinique.
- Herboristerie (demande : « le frigo de passiflore apparaît avant que la passiflore n'ait été achetée ») : les
  réserves de passiflore et de verveine pour la pharmacie n'apparaissent plus qu'avec leur champ.
- Prix des figures (demande : « Tes prix (en point école) sont beaucoup trop faibles », puis « Est-ce possible
  d'adapter les tarifs au joueur ? Les tarifs sont fixés au moment de l'achat du cirque et dépendent de ses revenus en
  points école », « de 1 h à 3 h ») : à l'achat, cirqPrice calcule ce que l'école (tables × 3600 / durée de formation)
  et la bibliothèque (ses tables, leurs genres) rapportent en une heure, par sorte, et le garde dans
  « cirque.tarif_<sorte> » ; une figure vaut 1 h (clowns) à 3 h (aériens) de ces revenus, jamais moins que l'ancien
  prix (15 à 65). Pas de points hors ligne (école, bibliothèque) : rien à compter pour les absences. Son testeur
  (35 lieux) : clowns 22 700 primaire / 474 université, aériens 68 200 / 1 420.

## 31/12 — Herboristerie : les plantes redessinées, les soins rangés sous leurs champs

- Elle a envoyé une image par plante (laurier, thym, estragon, ciboulette, menthe, basilic, verveine, citronnelle,
  passiflore — « les pétales sont un peu trop ronds » —, camomille — « les pétales semblent plus pointus » —,
  eucalyptus) : herbo_leaves.go redessine ces onze plantes, l'icône (étals, mains des ouvriers) et la plante dans son
  champ, avec de vraies feuilles (herbLeaf : base, pointe, nervure, contour) ; les autres gardent leur dessin.
- Soins (demande : « L'emplacement de la machine créant la crème aux soucis n'a rien de logique. Il serait plus logique
  qu'elle se trouve sous le champ de soucis. De même pour celle créant le baume à l'arnica », puis « il faut centrer la
  machine à faire de l'huile d'argan au centre du champ d'argan ») : la machine de chaque champ au milieu de son champ,
  l'atelier qui la suit 530 plus à droite (savonnerie, crèmes de nuit, coffrets) ; l'espace s'allonge de 200.
- La savonnerie (que de l'huile d'argan) s'achète juste après la presse à argan (demande : « pourquoi ne pas la mettre
  à côté de l'huile d'argan permettre son achat juste après ? ») : herbUnlocks réordonné, chaque place garde son prix.
- Puis « Mets le pressoir à huile et la savonnerie sous le champ d'argan, bien centrés et achetables dans cet ordre » :
  la presse et la savonnerie forment une paire centrée sous le champ d'argan (530 d'écart).
- « Et adapte les prix en conséquence » : les prix de vente suivent l'ordre d'achat — savon 5 600, crème au souci
  6 200, baume 7 000, crème de nuit 7 500 (les mêmes valeurs, redistribuées).
- Le camion du miel (demande : « le camion n'est pas visible à l'herboristerie. Il faut rajouter une route en haut ») :
  route du nord (HerbTop -420), le camion de ma ferme s'arrête au-dessus de la palette du miel, un chemin y descend.
- Les crèmes de nuit sous le champ de lavande (demande, « grisée au départ : nécessite huile d'argan ») : le champ de
  lavande s'étend sur ses trois machines (dix colonnes espacées de 124) ; déblocage grisé « Nécessite l'huile d'argan »
  tant que la presse n'est pas achetée, puis juste après la savonnerie ; presse et crèmes de nuit partagées entre
  espaces ; coffrets entre les soucis et l'arnica ; prix de vente : savon 5 600, crème de nuit 6 200, crème au souci
  7 000, baume 7 500. Embauches : huiles 8 (360 000 en plus), soins 8. Lieu +520 de large.
- Quais (demande : « pourquoi le quai du camion vers le glacier est-il aussi loin de l'étal de menthe ? ») : chaque
  quai sous l'étal ou la réserve de ce qu'il emporte, l'entrée des clients laissée libre.
- Aide : la pharmacie (réserves de passiflore et verveine), l'italien, le Palais, la parfumerie.
- Drones de l'herboristerie (demande : « Pourquoi tous les étals ont-ils un drone associé si la marchandise qu'il
  contient n'ira jamais nulle part ? ») : la base de drone n'est proposée que si un quai du lieu pourra un jour emporter
  le produit (dockEver : une palette pour lui dans le lieu servi, acheté ou non, ou un rayon au supermarché). À
  l'herboristerie, il reste basilic, menthe, huile essentielle de lavande, passiflore et verveine. Un drone déjà acheté
  reste. Les lieux sans quai ne changent pas. (La clinique vétérinaire achète avec son propre camion : pas de drone.)
- Clinique vétérinaire (demande : « C'est dommage que les produits ne soient pas amenés à la clinique par la voie
  classique (drone et camion) ») : quai « quai_veto » de l'herboristerie, entre les huiles et les soins ; troisième
  réserve (camomille, pour la clinique) à côté de celles de la pharmacie ; le camion de la clinique n'achète plus ce
  qui vient de l'herboristerie (il achète toujours à la pharmacie et à ma ferme). L'herboristerie ne touche plus le
  prix de vente de ces produits (comme pour tous les quais).
- Carte de la ville (demande : « retire la forêt au sud de manière à pouvoir grossir les lieux ») : le nombre de
  colonnes est choisi pour les plus grandes tuiles possibles jusqu'aux boutons du bas (10 colonnes au lieu de 14
  aujourd'hui) ; plus aucun arbre sous les tuiles.
- Clinique vétérinaire, suite (« Oui pour les deux ») : la pharmacie a des drones (armoires de Givrex, Cimalgine,
  Ambrazol — les seules qu'un quai emportera ; bases en bas de la boutique, sous les comptoirs) et un quai
  « → clinique vétérinaire » à droite de l'entrée ; ma ferme, un quai nord (miel, cire). Le camion de la clinique
  n'achète plus que les serviettes de la filature. La pharmacie reçoit les points d'école des drones (Mécaniciens).
- Commandes (proposition : « quand une commande arrive, si on clique dessus, on est téléporté au lieu
  correspondant ») : la case de la commande, sous l'argent, est un bouton (éclairé sous la souris, petite flèche) qui
  emmène au lieu de la commande.
- Clinique vétérinaire, fin (« On ne peut pas mettre un drone et un camion ? ») : les serviettes aussi, par le drone
  de leur vitrine à la filature et un quai juste dessous. Le camion de la clinique n'achète plus rien : sa case
  « Camion + » disparaît ; ses points « Camion : vitesse » deviennent « Livraisons : vitesse » (les camions des
  fournisseurs livrent la clinique plus souvent, +3 % par point) ; son camion se montre à chaque livraison.

## 25/12 — La règle des gains (sim/gains.go)

Demande : « Faire en sorte que les prix (les coûts et les gains) soient tous basés sur une formule et plus sur des
prix fixés un peu aléatoire… pouvoir facilement rajouter ou déplacer des lieux… proposer un mode facile (tous les
gains x 10) ou difficile (tous les prix x 10)… il faut le moins possible d'exception. » Puis « Oui, crèmerie à
500 000 € et sans le supermarché » et « seule l'huilerie est obligée de se baser sur le supermarché ».

- Échelle : tout × 20 (pas de centimes) : ma ferme fictive 125 000 €, supermarché 250 000 €, crèmerie 500 000 €,
  × 2 par lieu. Les prix écrits à la main de l'école, du supermarché, de la caserne, de la prison et de la
  bibliothèque suivent la même échelle (handScale).
- Chaque lieu regagne son prix en 1 h (ma ferme, par le blé et le maïs), 2 h (crèmerie), +1 h par lieu, 15 h au
  plus ; mesuré (TestMesureGains, MESURE=1) avec ses marchandises du départ, tous leurs employés, vitrines et drones,
  sans points d'école, commandes ni événements, et ses seules ventes (le supermarché pour l'huilerie seulement).
- Prix de vente : une marchandise du départ vaut son temps de fabrication × le coefficient de son lieu (gainK, mesuré
  automatiquement tour après tour) ; une marchandise qui arrive plus tard vaut ses ingrédients × 1,5 (+10 % par
  ingrédient au-delà de deux) et au moins 10 % de plus que le dernier produit vendu du lieu ; une matière première
  tardive qui ne se vend pas (latex, bois, cire…) garde son temps × le coefficient. Lieux de service : tout ce qu'ils
  encaissent × leur coefficient (SellMult). Prix des machines : selon ce qu'elles rapportent (2,4 × le prix du lieu).
- Les ouvriers (priorités) et les clients (« produit cher ») jugent les prix par rapport au prix de leur lieu
  (priceRef) : un mode facile ou difficile ne changera pas leurs choix.
- Restent hors formule : le coût des champs, animaux et cases des lieux du bas (écrits à la main, mis à l'échelle),
  le temps d'un poisson (portFishT = 10 s), le supermarché et la ferme d'élevage (à part).
- 21 tours de mesure. Lieux plus rapides que prévu parce que leurs ingrédients les rendent déjà chers (baisser le
  coefficient n'y change rien) : crèmerie 1 h (2 h prévues), boulangerie 2 h 30 (4 h), glacier 3 h (5 h), Maison de
  la Mode 9 h (15 h), papeterie 11 h (15 h). Tous les autres à 5 % près (teinturerie 17 h).

## 25/12 (suite) — Le maïs pousse plus vite que le blé

Question : « Le maïs vient en premier. Pourquoi pousse-t-il moins vite que le blé ? » (5,5 s contre 5 : un hasard,
visible maintenant que le prix suit le temps de fabrication). Réponse : « Le maïs pousse plus vite, en 4,5 secondes ».
Coefficient de ma ferme re-mesuré (5,4 → 6,24) : elle se rembourse toujours en 1 h ; maïs 28 €, blé 31 €.
- Lieux plus rapides que prévu (crèmerie, boulangerie, glacier, Mode, papeterie, bloqués par le supplément des
  ingrédients) : « Garder comme ça ».

## 25–26/12 — La Saucière (sim/sauciere.go, sauciere_draw.go)

Demande : « un autre lieu, pour faire des sauces […] Moutarde (avec un champ de moutarde derrière) / Moutarde au miel /
Mayonnaise / Ketchup / Sauce béarnaise / Sauce cocktail », puis « La Saucière », « vente sur place oui + supermarché »,
oui au vinaigre fait sur place et au whisky dans la sauce cocktail, toutes les sauces proposées en plus, et « il la
faut après l'herboristerie et l'huilerie » (la ciboulette) : « les prix des autres lieux augmentent. C'est bien ce que
je veux. »

- Un atelier comme la fabrique de pâtes : boutique (vitrines, caisse, commandes) et espace « Sauces » du supermarché.
- Derrière le bâtiment, de l'autre côté de la route des camions : un champ de moutarde (36 pousses, achetées une à une).
- Vinaigrerie (vin blanc du domaine, 4 vinaigres par bouteille), moulin à moutarde (graines + vinaigre, 2 pots), puis
  douze sauces : moutarde au miel, mayonnaise, vinaigrette, ketchup, sauce tomate, pesto, sauce au poivre, hollandaise,
  béarnaise, tartare, barbecue, cocktail (un trait de whisky : grisée tant que le whisky du domaine manque).
  Fournisseurs : ma ferme, la crèmerie, la ferme exotique, le domaine, l'huilerie, l'herboristerie (leurs camions).
- Badges : ceux de chaque lieu + « Monter au nez » (1 000 moutardes), « Ça prend ! » (500 mayonnaises), « L'apéritif est
  servi » (200 sauces cocktail). École (vitesse des machines et du champ), commandes, carte, bus « Sauces », police,
  tableau des gains, aide, README.
- (26/12) Finitions : incendies (les sauces qui cuisent : ketchup, sauce tomate, au poivre, hollandaise, béarnaise,
  barbecue), camion « SAUCIÈRE » au supermarché (il s'arrête derrière l'espace Sauces, couleur moutarde pâle, texte
  « Se débloquera avec la Saucière »), test TestSauciere (chaque sauce faite et vendue, 266 clients en 30 min).

## 26/12 — « Le jeu a beaucoup changé » pour toutes les parties

Question : « Le message conseillant de remettre le jeu à zéro, je pense qu'il faut l'envoyer à tous les joueurs,
non ? » Oui : les prix ont tous changé (× 20), même pour qui n'a que ma ferme. La fenêtre s'ouvre une fois pour toute
partie commencée avant la règle des gains (avant : seulement dès la ferme exotique) ; jamais pour une nouvelle partie.
La sauvegarde n'est toujours pas remise à zéro d'office (TestAvisReequilibrage).

## 26/12 — Vêtements du personnage et veilleur de nuit à la nouvelle échelle

Signalé : « Les gains ont été augmentés mais pas les prix des vêtements du personnage, qui deviennent bradés ». Les
équipements (perso.*), la deuxième main (Ambidextre) et le veilleur de nuit (mairie.*) suivent maintenant l'échelle de
l'école (handScale, ≈ × 22,7 : sandales 11 400 €, Ambidextre 3,4 M€, veilleur 34 100 €).
Publication : le test de la simulation dépassait les 10 minutes permises par défaut (go test -timeout 30m).

## 26/12 — NOTES.md coupé en deux

Demande : « Le fichier notes.md est très long. Vérifie si toutes les infos dedans sont vraiment utiles », puis « fais
pour notes.md ». Le journal complet (4 600 lignes) devient NOTES-historique.md, sans rien supprimer ; NOTES.md ne
garde que les règles en vigueur et un index des entrées par lieu.

## 26/12 — Ouvriers de ma ferme : la moitié de ce qu'ils font tourner

Signalé : « Les prix des ouvriers du maïs sont surprenants. Très peu cher. Puis très peu cher. Puis super méga cher. »
(13, 87, 5 650 € : la règle des autres lieux, « au plus la moitié de la machine de même rang », s'appliquait à la
ferme depuis la règle des gains, rang par rang sur toute la ferme). Choix : « ok pour les ouvriers » (moitié de leur
bâtiment). Dans chaque équipe, le n-ième ouvrier coûte la moitié de la n-ième installation (champ, moulin,
poulailler…), de la moins chère à la plus chère ; le champ de maïs offert compte pour le prix de ses pousses.
Maïs 630, 726, 1 130, 1 130 € ; blé 87, 710, 710, 2 070, 2 370 ; serre 1 300 → 10 400 ; verger 1 960 → 9 750 ;
fleurs 10 600, 10 900.

## 26/12 — Bouton d'achat des vêtements

Signalé : « quand je clique sur le bouton pour acheter un vêtement pour mon personnage, il ne se passe rien ». Le
bouton montrait encore l'ancien prix (sans le coefficient) et restait vert alors que l'achat, au vrai prix, était
refusé : il montre maintenant le vrai prix.

## 26/12 — Paniers des clients : gardés plus remplis

Remarque : « j'ai l'impression qu'il y a plus de clients et qui prennent plus de choses ». Vérifié : autant de clients
qu'avant (mais les étals sont plus souvent pleins) ; le seuil « cher » (1 ou 2 objets au lieu de 1 à 4) était 60 € pour
tous les lieux, il suit maintenant le prix du lieu : produits « chers » à la crèmerie 16/22 → 1, boulangerie 3/7 → 0,
ferme 1/26 → 0. Choix : « Garder comme ça ».

## 26/12 — Événements du mois : les fèves de janvier (décisions)

Idée de la conceptrice : des événements ponctuels pour donner envie de revenir, utilisables dès le début du jeu
(« mon but est de finaliser les premiers, pas ceux qui ont déjà choisi de rester »). Janvier : la galette des rois.
- Un lieu sous la mairie et le personnage : l'album des fèves.
- Chaque jour, une fève. Un jour manqué est perdu (« Tant pis »).
- Dans l'album, une roue tire la fève du jour parmi celles qui manquent, **vrai hasard** (fèves en or comprises :
  « le joueur peut la désirer avant d'avoir une famille »). Relance contre de l'argent, 3 tirages au plus.
- La fève se cache dans un lieu ou une page déjà débloqués (lieu, aide, tableau des gains…) ; on clique dessus.
  Indices payants : 1) le nom du lieu ou de la page, 2) un indice plus précis. Prix : selon les gains du joueur.
- 4 familles de 7 fèves ; les jours en plus : fèves en or (3 en janvier ; 2 les mois de 30 jours ; 0 en février,
  1 les années bissextiles).
- Bonus pendant le mois seulement : +1 % des gains de la ville par fève, +5 % par fève en or.
- Une famille complète : une décoration au musée (fève géante, père Noël, citrouille…), pour toujours, +2 % des gains
  de la ville. Les fèves recommencent chaque année ; famille refaite : ×2, ×3, ×4, ×5 (bonus multiplié).
- La date vient d'Internet (le site du jeu) si possible, sinon de l'horloge.
- Ensuite : février (Saint-Valentin), Pâques, Halloween, Noël… un événement par mois à inventer.

## 26/12 — Fêtes du mois : la galette des rois (janvier)

Fait selon les décisions ci-dessus. Familles proposées : la cour du roi (roi, reine, prince, princesse, couronne,
trône, château), les animaux de la ferme (vache, cochon, poule, mouton, chèvre, lapin, canard), les douceurs
(croissant, macaron, éclair, chou à la crème, cupcake, sucette, part de galette), le ciel d'hiver (étoile, lune,
soleil, flocon, bonhomme de neige, sapin, comète) ; en or : la fève d'or, la galette d'or, la clé d'or.
- Carte : tuile « Fêtes du mois » sous le personnage (elle brille tant que la roue n'a pas tourné aujourd'hui).
- Album : la roue (premier tirage gratuit, relances 5 puis 10 minutes de gains), la fève du jour, les indices
  (10 puis 20 minutes de gains), l'album des 31 fèves, le bonus du mois. Hors du mois : les décorations gagnées.
- La fève se dessine par-dessus le lieu ou la page où elle se cache ; un clic (pas « en restant dessus ») la trouve.
- Musée : les fèves géantes sur leur socle, dans le hall, de part et d'autre du tapis rouge (avec leur « ×n »).
- Les gains passent par earn (hors ligne compris) : × (1 + bonus du mois + décorations).
- Remise à zéro : les fèves et décorations repartent de zéro comme le reste. Sauvegarde : champ Feves (rien à zéro
  dans une ancienne sauvegarde).
- Ses photos de vraies fèves (« C'est pour te donner des idées ») : les fèves sont devenues de petites figurines
  brillantes à la forme de l'objet (plus de médaillon rond) ; personnages et animaux sur un petit socle blanc,
  douceurs et ciel d'hiver sans socle. Idées pour d'autres mois : rois mages, cadeaux, bonshommes de neige, pères
  Noël, maisons, bougies (Noël) ; pastèque, ananas, homard, glace, cactus, pizza, bouées (l'été) ; bébés animaux ;
  pâtisseries (gaufre, flan, cannelé, opéra, fraisier…).
- Sa remarque : « Sur la page d'aide » n'aidait pas (chaque lieu a sa page d'aide). Indices précisés : « la page
  « Comment jouer » (le « ? » de la carte) » et « l'aide de la boulangerie (le « ? » dans le lieu) ».
- Sa remarque : les fèves géantes du musée étaient « beaucoup trop grandes » ; elle les voulait « plus discrètes, de ci,
  de là, dans un coin, au bout d'une vitrine, contre un mur. Un tableau sur le mur ». Désormais : une petite figurine
  sur une colonne de marbre au bout d'une vitrine, ou un tableau à cadre doré au mur du fond (en alternance) ; places
  mélangées une fois pour toutes (chaque famille garde la sienne), dispersées dans tout le musée ; « ×n » en macaron.
- Février (sa demande : « mettre les 3 fêtes, afin de plaire à un maximum de joueurs. On garde la roue. Pas le mot
  fève. On adapte chaque mois. Dans le musée, tous les objets sont à thème ») : « Crêpes, masques et cœurs » —
  la Chandeleur (crêpes, poêle, louche, chandelle), le carnaval (masques, clown, pirate, princesse, trompette,
  confettis), les amoureux (cygne, colombe, pingouin, chaton, ourson, panda, coccinelle), les mots doux (rose,
  lettre, chocolats, bague, ballon, flèche de Cupidon, cadenas) ; le cœur d'or les années bissextiles. On y cherche
  « la surprise du jour ». Décorations à thème, janvier compris : couronne sur son coussin, tableau de la ferme,
  galette sur son présentoir, bonhomme de neige près de l'entrée ; poêle à crêpes au mur, pirate à l'entrée (son
  idée), deux cygnes amoureux, vase de roses. « La prochaine fête » : la vraie suivante (FeveNext).
- Mars (sa réponse : « Le printemps et les deux thèmes, ok. La saint Patrick, très bien. La fête des grands-mère,
  non. La météo de mars, oui ») : « Le réveil du printemps », on y cherche « le trésor du jour » — le jardin (tulipe,
  jonquille, arrosoir, brouette, nichoir, pot de fleurs, escargot), les bébés du printemps (poussin, agneau,
  caneton, faon, lapereau, papillon, chenille), la Saint-Patrick (trèfle à quatre feuilles, lutin, chapeau vert,
  chaudron d'or, fer à cheval, harpe, pièce d'or), les giboulées (parapluie, bottes, nuage, arc-en-ciel, flaque,
  cerf-volant, girouette) ; en or : trèfle, arrosoir, soleil. Musée : brouette fleurie à l'entrée, nid et ses
  oisillons, tableau du chaudron d'or sous l'arc-en-ciel, bottes et parapluie.

## 26/12 — Supermarché : magasiniers des produits de la ferme à +10 %

Remarque : « Le prix du second magasinier du supermarché a augmenté. Et du coup, je suis obligée de travailler au
supermarché » (pas une plainte). Constat : dans les espaces Produits de la ferme, Légumes et Fruits, chaque
magasinier coûtait 3 fois le précédent (prix écrits à la main : 1 500, 4 500, 13 500… ; ×22,7 depuis la règle des
gains : 34 100, 102 000…), alors qu'ailleurs c'est +10 %, et le supermarché coûte 36 fois plus qu'avant (250 000 €
au lieu de 7 000). Sa réponse : « Je ne vois pas pourquoi ces espaces ne suivraient pas la même règle que les
autres ». Le premier garde son prix, les suivants +10 % chacun (Produits de la ferme : 34 100, 37 500, 40 900…).
- Mars, son oubli : « le 14 mars (en anglais 3/14), le jour de pi. Il faudrait un thème là-dessus (quitte à mettre
  des numéros 3 1 4 1 5 9 2 et les gens qui ne comprennent pas, tant pis et le thème en or, le symbole Pi) » ; « pi
  remplace la météo, aisément déplaçable à un autre mois ». Famille « Le jour de pi » : les chiffres 3 1 4 1 5 9 2
  en porcelaine de couleur ; le soleil d'or devient le pi d'or ; au musée, la tarte pi (« pi » se dit « pie », la
  tarte, en anglais — « excellent la tarte, avec grand plaisir »). Les giboulées : FeveGiboulees, pour un autre mois.
- Un seul mot pour tous les mois (« J'aimerais le même mot pour tous les mois mais l'objet en question change par
  thème » ; « Je préfère trésor ») : « le trésor du jour » partout, janvier compris ; les phrases propres à chaque
  mois (février : surprise) disparaissent. L'aide : « tire un trésor à la roue ».
- Avril : « seulement deux pour avril. Chocolat de Paques, Oeufs colorés, Poisson colorés. 10 de chaque. Trois
  famille. De 10. » Fête « Œufs, chocolats et poissons » : 3 familles de 10 (30 trésors pour 30 jours, donc pas
  d'or : l'or ne vient qu'après les jours pris par les familles, FeveGolds). L'album range 10 trésors par ligne
  (icônes un peu plus petites). Au musée : la grande poule en chocolat (vitrine), le grand œuf décoré (entrée), le
  poisson d'avril en papier scotché au mur. Le script des captures ne suppose plus 4 familles ni de l'or.
- Le deuxième indice des trésors (« L'aide dit quoi alors ? Près du moulin à farine de maïs ? » ; « ça peut être aussi
  une zone […] Et si c'est une page, ça peut être l'onglet concerné, ou "près du mot [...]" ce qui oblige à chercher
  le mot. L'objet acheté le plus proche (ou la zone) » ; « à la ferme, ça peut être "dans la zone légume" ») : dans un
  lieu, « près de « Moulin à maïs » » + la zone s'il y en a (salon, bijouterie, centre aquatique) + la case ; dans une
  page, « près du mot « … » » (le jeu dessine la page en cachette et garde le mot de 4 lettres ou plus le plus proche,
  pas celui sous le trésor) + l'onglet pour « Comment jouer » et l'aide de l'école, où le trésor n'est plus que sur
  un onglet (FeveSave.Onglet, nouveau champ : 0 pour les sauvegardes d'avant). La ferme nomme déjà ses zones
  (« Serre : carottes », « Verger : fraisiers »).
- Salon de coiffure (« Quand on a fait le cirque, le prix en point école des numéros dépendait des gains actuels du
  joueur. Peut-on faire la même chose au salon de coiffure (j'aime bien l'idée) ? » ; « Oui comme ça ») : les
  formations de coupes valent de 1 h (2e coupe) à 3 h (dernière) de ce que l'école et la bibliothèque rapportent,
  fixé à l'achat de chaque zone (« salon.tarif_<zone>_<sorte> », salPrice) ; jamais moins que l'ancien prix (20 à 50).
  Les parties d'avant : fixé au premier lancement pour les zones déjà ouvertes ; les coupes apprises le restent.
- Le premier point de chaque niveau (sa demande : « Quand un joueur gagne pour la première fois un point primaire, une
  page s'ouvre (où qu'il soit) et lui dit "Bravo ! Tu as gagné ton premier point primaire. Les points primaires
  permettent, entre autres, d'accélérer la caissière, les ouvriers, la vitesse de pousse des plantes, les drones, les
  camions..." Et en dessous, deux boutons […] Bien sûr, on fait la même chose avec le premier point collège, le
  premier point lycée et le premier point université » ; « Je veux le moment où le joueur gagne le premier point » ;
  « pour la première fois, pas à chaque fois ! ») : first_point.go. Le compteur passe de 0 à 1 pour la première fois →
  la page, notée « premier.<sorte> », ne revient jamais. Une partie neuve : NewGame note « premier.init ». Une partie
  d'avant : au chargement, on note ce qu'elle a sans doute déjà gagné (points en poche ; primaire : une 2e classe ou
  un 3e lieu ; les autres : une classe de ce niveau). Au passage, l'aide de l'école ne dit plus « de 20 à 50 points »
  pour les coupes du salon.
  Ses textes (« Le but n'est pas de submerger d'information. Si le joueur veut en savoir plus, il se rend sur la page
  d'aide ») : collège « faire venir davantage de clients », lycée « gagner davantage d'argent », université
  « accélérer la vitesse d'obtention des points école (tous…) » + « la bibliothèque vient de s'ouvrir. Elle te permet
  d'obtenir plus de points école ! ».
- 27/12, ferme : le quai de la crèmerie (sa demande : « Ce dont la crèmerie a le plus besoin, c'est de lait. Donc, il
  faut mettre ce quai sous le lait ») : arrangeDocks (31/12, les drones) l'avait envoyé au bout, près des fleurs, à
  cause des fruits des milk-shakes. Il est maintenant fixé sous l'étal du lait de vache (fixedDock : arrangeDocks ne
  le déplace plus) ; l'emplacement qu'il libère (sous le lait de chèvre) revient aux autres quais.
- 27/12, quais de tous les lieux (sa remarque : « certes, mais pondéré ! si un élément est utile pour 10 machines sur
  15, il doit compter plus qu'un élément utile dans seulement une seule ! ») : arrangeDocks compte chaque étal autant
  de fois que de machines du lieu d'arrivée s'en servent (dockWeight, au moins 1). Le quai de la crèmerie reste fixé
  sous le lait de vache (sinon il irait sous le lait de chèvre, au milieu de ses trois laits).
  Puis (« J'ai justement demandé le quai de la crèmerie sous le lait, pas spécifiquement celui de vache. Si le calcul
  donne celui de chèvre, ça me convient ») : plus de quai fixé, le calcul pondéré décide (crèmerie sous le lait de chèvre).
- 27/12, bibliothèque : sans aucune étagère, les genres du guichet étaient grisés sans explication (elle : « on ne
  peut pas sélectionner un type de livre » ; puis « j'avais oublié d'acheter une étagère » ; « Oui ajoute le ») : la
  table dit alors « Aucun livre : achète une étagère. ».
- 27/12, la fête de mai (sa réponse « Le 1 le 2 le 3 et le 5 » parmi muguet, fête des mères, abeilles, fruits de mai,
  pique-nique ; « Oui vas y » pour les listes) : « Muguet, mamans et pique-nique », 4 familles de 7 + 3 en or = 31.
  Musée : le grand pot de muguet (vitrine), le cadre « Bonne fête maman » (mur), la ruche sur son support (entrée),
  la nappe à carreaux et son panier (vitrine). Dessins : les blancs (clochettes, nappe) ont un contour gris, sinon
  invisibles sur le crème ; l'abeille d'or est toute en or. Nouvel outil : FEVEPLANCHE=1 (shots.go, cas 35 ;
  feves_planche.go) photographie les trésors du mois en grand et les décorations.
- 27/12, la fête de juin (sa réponse « Le 1, le 2, le 5 et le 6 » parmi fête des pères, fête de la musique, plage,
  kermesse, Saint-Jean, mariages, fruits rouges ; « Oui vas y » pour les listes) : « Papas, musique et mariages »,
  4 familles de 7 + 2 en or (la cravate, la note) = 30. Musée : le grand mug « Super papa » (vitrine), la guitare sur
  son support (entrée), la guirlande de lampions (mur : pas de vrai feu dans le musée), la pièce montée (vitrine).
- 27/12, la fête de juillet (sa réponse : les feux d'artifice « mais deux familles séparées, avec le drapeau du pays
  à chaque fois. En France, on fait un défilé militaire en plus d'un feu d'artifice » ; « Le tour de France,
  excellent » ; « La plage en 4ème thème (j'aime bien aussi le camping. On pourra le mettre en aout) » ; « Oui vas
  y ») : « Drapeaux, vélos et plage », 4 familles de 7 + 3 en or = 31. Musée : le drapeau français sur son mât
  (entrée), la petite statue de la Liberté (vitrine), le vélo accroché au mur, le parasol et sa serviette (vitrine).
  Le lampion étant en juin, le 14 juillet a une cocarde. Les parasols : un bord rouge foncé, sinon les bandes
  blanches disparaissaient sur le crème.
- 27/12, la fête d'août (son idée en juillet : le camping ; puis « Le 1, le 2, le 3, le 5 » ; « Oui vas y ») :
  « Tentes, étoiles et voyages », 4 familles de 7 + 3 en or = 31 : le camping, la nuit des étoiles, le voyage, le bord
  de mer et les bateaux ; or : la boussole, la lune, l'ancre. Musée : la petite tente (entrée), le télescope sur son
  trépied (vitrine), la pile de valises (vitrine), le tableau du phare (mur). Déjà pris en juillet : la gourde (d'où
  le réchaud et la caravane) et la bouée (d'où la longue-vue). Les lunes : un vrai croissant (crescent), pas un rond
  à moitié caché.
- 27/12, supermarché (elle : « Le badge "Parking géant" au supermarché demande 300 places de parking. Or le maximum
  est de 500 et aucun badge ne récompense ça » ; « pareil pour armée de caddies » ; « Ajouter deux badges ») : les
  deux badges à 300 restent (étape, le maximum était 300 avant le 29/11) ; deux nouveaux au maximum (SuperMaxPark,
  500) : « Parking sans fin » et « Marée de caddies ». Ils font monter les gains du supermarché comme les autres.
- 27/12, sa sauvegarde (« avec les nouveaux paramètres gain/coût, pour aider ton simulateur » ; « je suis en
  vacances, donc, je joue moins en fractionné ») : 11 h 36 de jeu, ferme + supermarché + crèmerie + ferme exotique,
  81 badges, école complète, 193 000 € en poche, environ 49 000 €/s. Le bot humain parti d'elle (séances de 90 min,
  pauses d'1 h : `-depart fichier -seance 90 -pause 60`) achète la boulangerie, le glacier et le port dans les
  20 premières minutes, l'élevage en 1 h, la boucherie en 3 h, le domaine en 5 h 30, la crêperie au réveil : ses
  gains (badges, école, musée) dépassent de loin les prix des lieux suivants, jusqu'au domaine environ. Rien changé.
- 28/12, page des badges (elle : « la crèmerie vient après la boulangerie alors qu'on l'achète avant. Il faudrait
  vérifier tous les lieux pour les mettre dans l'ordre ») : les sections suivent l'ordre d'achat (sim.TopRow, ordre de
  la carte), sauf le musée, l'école et la bibliothèque (offerts), en bas avec les services, la mairie et Clairbourg.
  Un nouveau lieu s'y range tout seul.
- 28/12, files aux caisses (elle : « de plus grosses queues aux caisses… comme si les gens venaient tous en même temps
  et repartaient tous en même temps, puis plus rien. Ça ne fait pas très réaliste » ; « je m'explique mal qu'ils
  arrivent en caisse en même temps alors qu'ils prennent des objets aléatoires » ; « à la ferme, mes clients
  n'attendent jamais ») : la cause, dans les petits magasins (pas le supermarché) : le plafond de clients ne comptait
  pas ceux encore en voiture. Quand un client arrive toutes les secondes (marketing, réputation, beaucoup d'étals) et
  qu'une voiture met une vingtaine de secondes à se garer, une vingtaine partaient d'un coup : courses ensemble, caisse
  ensemble (file de 13), départ ensemble, puis le vide ; un cycle d'1 min 30. Maintenant ceux qui arrivent comptent
  (seuls ceux qui ont fini et retournent à leur voiture ne comptent plus) et le plafond est × 1,4 : mesuré dans sa
  partie, autant de clients servis en 10 min (ferme 98 au lieu de 102, crèmerie 99 au lieu de 97, exotique 79 au lieu
  de 73), mais 15 à 18 clients en permanence et 2 à 9 dans la file, sans vagues.
  Au passage, sa remarque sur les ruptures du supermarché (elle attend des points d'école pour la ferme exotique) :
  mesuré, ce sont les milk-shakes vanille (vide 46 % du temps) et café (32 %), la crème (29 %) et le fromage de vache
  (25 %) ; la vanille et le café viennent de la ferme exotique.
- 28/12, la fête de septembre (« Le 1, Le2, Le 3 et Le 5 » ; « Oui vas y ») : « Cartables, vendanges et brocante »,
  4 familles de 7 + 2 en or = 30 : la rentrée des classes, les vendanges, les champignons et la forêt, la brocante ;
  or : le crayon, la grappe. Musée : le pupitre d'écolier (vitrine), le tonneau (entrée), le panier de champignons
  (vitrine), la vieille horloge (mur). Évités, déjà pris : l'escargot (mars), la lanterne et la trompette (juin).
  (Au passage : TestAeroportSauvegarde a échoué une fois avec 9 vols pour un seuil de 10 ; il en donne 10 à 12
  d'habitude, avec ou sans ces changements : le tirage était juste sous le seuil. La série complète, relancée, passe.)
- 28/12, retours de ses testeurs :
  - « la maison de la mode est ravitaillée en lingots d'argent mais pas en lingots de cuivre !! » : les drones de la
    mine ne mettaient le cuivre dans le train des bijoux (qui va jusqu'à la Mode) que si le train de la ville n'en
    prenait pas ; il en prend presque toujours. Maintenant la Mode d'abord (tant que sa palette n'est pas pleine), la
    ville ensuite (bijtrain.go).
  - « le restaurant de la mer ne reçoit pas de sardines !! » : pas reproduit (port et restaurant tout achetés : les
    sardines arrivent comme le saumon et le thon) ; il faudra la sauvegarde du testeur.
  - « La page d'aide de l'hôpital (contenu très utile) nécessiterait un scroll : elle est trop longue et sa fin n'est
    pas lisible » : une aide de lieu trop longue rapetisse jusqu'à 21 (28 sur petit écran) au lieu de 17, puis défile :
    molette, ascenseur à droite qu'on fait glisser, flèche ▼ tant qu'il reste du texte en bas (drawPlaceHelp).
- 28/12 (suite), autres retours de ses testeurs :
  - « le jeu commence à avoir des "lags" qui font que parfois le temps affiché s'écoule moitié moins vite que le
    réel » (compteur d'argent qui monte moins vite que les gains annoncés, + 1,0 × 10⁸ par seconde). Le jeu fait au
    plus 10 pas de simulation par image : sur un ordinateur où un pas coûte trop, le temps du jeu ralentit. Mesure
    (tout acheté) : 2,7 ms par pas, dont 15 % pour recompter les lieux surveillés par la police à chaque pas.
    Maintenant : ce compte est fait une fois ; les lieux qu'on ne regarde pas avancent 30 fois par seconde au lieu de
    60 (un pas sur deux, d'un pas double, la moitié des lieux à chaque pas : le rythme de tous les tests) ; le joueur
    immobile ne recalcule plus toutes les cases d'achat du lieu, seulement la sienne ; les clés des niveaux des
    machines ne sont plus recollées à chaque appel. Résultat : 1,7 ms par pas (− 39 %). Ses deux pistes (calcul
    séparé de l'affichage, ne pas dessiner ce qui n'est pas à l'écran) étaient déjà en place (sim/ à part ; world.go
    ne dessine que la partie visible) ; l'option « Image légère » aide aussi les ordinateurs peu puissants.
  - « les sauces n'ont pas de logo sur les comptoirs de la saucerie ou du supermarché » : le dessin des objets du
    cirque s'appropriait tous les produits jusqu'au dernier, donc les sauces ajoutées après lui, sans rien dessiner.
    Il s'arrête maintenant à ses propres objets (cirque_draw.go).
- 28/12 (suite) — La fête d'octobre : « On prépare la fête d'octobre ? » ; parmi six idées, « La 1 Le 2 La 3 La 6 »,
  puis « Oui vas y ». « Citrouilles, fantômes et éprouvettes » : les citrouilles et les bonbons (vitrine : la
  citrouille éclairée), les monstres (hall : le grand fantôme), la fête de la science (vitrine : le microscope, le
  télescope étant déjà celui d'août), la fête de la bière (mur : les fanions bleus et blancs) ; 3 fèves d'or : la
  citrouille, la fusée, le bretzel (31 trésors). Le fantôme et les fanions blancs ont un contour gris (sinon perdus
  sur le fond crème).
- 28/12 (suite) — Sa demande « au parc d'attraction, le zoom arrière est plus important que dans les lieux classiques.
  Faire la même chose à l'hotel » : l'hôtel a déjà ce recul (zoom 0,2 comme le parc, depuis le 23/12, main.go).
  Puis : « Elle me dit qu'il n'y a que 2 niveaux de zoom […] la molette ne lui offrait aussi que 2 niveaux de zoom
  (seules les touches + et - permettaient d'atteindre les niveaux intermédiaires) ». Certaines souris et les
  navigateurs envoient une grosse valeur pour un seul cran : le zoom sautait d'un bout à l'autre. Un cran de molette
  compte maintenant pour un seul pas (× 1,1), comme les touches (main.go) ; le pincement n'est pas touché.
- 28/12 (suite) — La fête de novembre : « On prépare la fête de novembre ? » ; parmi six idées, « Le 1 Le 5 », plus
  « la fête des morts en France (couronne de fleurs, pierre tombale, cimetière, chrysanthème...) » et « le thème
  "anniversaire" (car mon anniversaire est en novembre) » ; « Oui vas y ». « Souvenirs, lumières et gâteaux » :
  Thanksgiving (vitrine : la corne d'abondance), Diwali (hall : le grand rangoli et ses lampes), la Toussaint (vitrine :
  le pot de chrysanthèmes ; tout en douceur : fleurs, pierre, petite lumière), l'anniversaire (mur : la grappe de
  ballons). Novembre a 30 jours : 2 fèves d'or seulement (le gâteau, la dinde ; la lampe d'or annoncée n'a pas de
  place). « La couronne de fleurs » (déjà traduite « flower crown ») devient « La gerbe de fleurs ».
- 28/12 (suite) — Les sardines du restaurant de la mer (sauvegarde de son testeur) : le dernier poste (rillettes de
  sardines et pavé de saumon) attendait « port:sardine », qui n'existe pas (les sardines du port sont là dès le départ,
  sans achat) : il ne s'ouvrait jamais, et sans lui personne ne demande de sardines. Il attend maintenant
  « port:panier_sardine » (mer.go). Nouveau test : tout ce qu'un achat attend d'un autre lieu y existe
  (needs_test.go) ; c'était le seul cas.
- 28/12 (suite) — Papeterie : « l'entrepôt se remplit mais pas de camions de livraison visibles -> rajouter la route
  avec les camions de livraison ». Une route au nord, au-dessus de la réserve (comme l'herboristerie), un chemin qui
  y descend ; le camion de livraison y arrive, décharge et repart, avec « Prochaine livraison » (papeterie_draw.go,
  backTruck).
- 28/12 (suite) — La fête de décembre : « On prépare la fête de décembre ? (par contre, vu qu'on est en décembre, il
  faudra faire en sorte que n'apparaisse maintenant. Les évènements commenceront le 1er janvier. Décembre, ça sera pour
  2027) » ; « Le 1 Le 2 Le 6 Le 5 » ; « Oui vas y ». « Sapins, chandelles et douze coups de minuit » : Noël (vitrine :
  le petit sapin décoré), la Saint-Nicolas (hall : son âne et ses paniers), Hanoukka (vitrine : le grand chandelier),
  le réveillon (mur : l'horloge de minuit) ; 3 fèves d'or (l'étoile, la clochette, le flocon). Nouveau champ
  FeveEvent.From = 2027 : en décembre 2026, aucune fête, la prochaine est la galette des rois (testé).
- 28/12 (suite) — La fenêtre du début du mois : « Le 1er jour du mois, quand le joueur se connecte, il faudrait
  qu'une fenêtre fasse la pub pour l'évènement. En janvier, ça commence par "Bonne année" puis un petit texte sympa et
  un bouton "Aller à la page évènement" ou "Jouer" si le joueur s'en fiche. » Une fois par mois, à la première
  connexion du mois (le 1er, ou plus tard si on n'a pas joué ce jour-là ; FeveSave.Annonce, vide dans les anciennes
  sauvegardes) ; pas pendant le tutoriel ni par-dessus une autre fenêtre. Un mot et une phrase par fête (feveHello),
  cinq de ses trésors, la phrase de la roue ; en janvier « Toute la ville te souhaite une belle année 2027 ! ».
- 28/12 (suite) — La réputation du supermarché : « quel est l'effet d'une mauvaise réputation au supermarché ? » ;
  « je n'ai qu'une étoile sur 5 et j'ai quand même 400/400 clients ». Elle ne jouait que sur la vitesse d'arrivée, et
  le magasin se remplissait quand même. « Moins de clients » : sous 3 étoiles, moins de clients à la fois (1 étoile :
  60 %, 2 : 80 % ; 3 et plus : toutes les places, donc rien ne change au départ ; SuperRepCap, superpark.go). Une
  phrase dans l'aide du supermarché.
  (Le test de l'aéroport échouait parfois au hasard : de 9 à 12 vols après le chargement, il en voulait 10 ; il en
  veut maintenant 6, il vérifie seulement que l'aéroport repart.)
- 28/12, le platine (son testeur : « après l'or à la mine, rajouter le platine, et donc une zone de plus à la
  bijouterie » ; elle : « Je mettrai bien la platine après l'or à la mine (et ça demande de tout décaler). Les bijoux
  sont d'abord en platine seul, puis en diamant et platine (le joueur doit attendre d'avoir les diamants pour les
  faire) » ; « Oui vas y » pour 5 bijoux en platine seul et 5 avec diamant) :
  - Mine : une 6e grotte (platine, après l'or ; MinePlat = 5, MineGem0 = 6), sa fonderie (« D'abord la fonderie
    d'or » ; le topaze attend maintenant la fonderie de platine), minerai et lingot de platine (items après les
    sauces : la vérification de sauciere.go compare avec MineraiPlatine). La mine s'allonge (MineW 14 200), la ligne du
    charbon passe sous les voies de l'or et finit avant celles du platine (MineCoalEnd 6600), l'arrêt du train des
    bijoux recule d'une grotte ; le train des bijoux emporte aussi les lingots de platine.
  - Bijouterie : une zone « Platine » juste après l'or (le topaze attend la zone du platine). Bague, boucles
    d'oreilles, pendentif, bracelet, chaîne de cheville en platine ; broche, collier, montre, diadème, parure en
    platine et diamant. Ces cinq-là restent visibles mais verrouillés (« Il te faut les diamants de la mine ») tant
    que la laverie des diamants n'est pas achetée (Unlock.ShowIf : un déblocage secret montré verrouillé). Réserve :
    une palette de lingots de platine et un plateau de diamants.
  - Prix : extension["mine"] et extension["bijouterie"] montées pour que les anciens prix ne bougent pas (TestPaliers).
  - Badges : « Disque de platine » (300 lingots), « Alliance de platine » (100 bagues), « Digne d'une reine » (un
    diadème en platine et diamant) ; « Six écrins » devient « Tous les écrins ». Aide, README et en.txt à jour.
  - La sauvegarde ne change pas (tout se retrouve par les noms : grottes, zones, déblocages).
- 28/12, port (elle : « au port, pourquoi le quai vers la crèmerie est-il totalement en bas alors que le sel est
  totalement en haut ? » ; puis « qu'il fasse d'autres quais, je comprends. Mais qu'il se retrouve tout en bas ? A
  l'opposé du sel ? » ; « Oui vas y ») : la rangée des quais descendait bien plus bas que les étals ; elle remonte
  (PortDocksUp 7 : 7 quais au-dessus de la passerelle, 5 dessous ; plus de place fixée pour le Grand Restaurant et
  l'italien, arrangeDocks décide). Et un départage (dockTie, quais.go) : les quais d'un seul produit coûtaient presque
  autant partout ; un long vol compte maintenant un peu plus que deux courts, donc à égalité le quai dont le produit
  est le plus loin passe devant. Port : crèmerie 3e en partant du haut (avant : 3e en partant du bas). Ailleurs, seuls
  quelques quais à égalité ont échangé leur place (crèmerie, domaine, ferme exotique ; à la ferme, boulangerie et
  glacier) ; le quai de la crèmerie de la ferme reste sous le lait.
- 28/12, train des bijoux (elle : « vu le nombre de zones à la bijouterie, faudrait-il proposer l'achat d'un wagon
  supplémentaire au train pour tout transporter ? » ; « oui ») : 6 wagons au plus (BijTrainWagonsMax ; les deux
  autres trains restent à 5).
- 28/12, la règle des temps (elle : à la crèmerie, « les machines à fromage de chèvre et de brebis avancent beaucoup
  moins vite que les autres » ; « Comment détermines-tu la vitesse d'une machine ? Il serait bon, là aussi, d'avoir une
  formule » ; « ça me paraîtrait normal […] que la vitesse de production dépende du nombre d'ingrédients » ; puis son
  exemple : le poulet, « un ingrédient transformé une fois », « pourrait "valoir" plus que le maïs ») : sim/temps.go.
  La cause : chaque machine avait un temps écrit à la main (3 s le fromage blanc, 6 s le fromage de brebis), et le prix
  de ces produits suit le lait (×1,5), pas le temps : les fromages rapportaient 40 % de moins par seconde.
  Maintenant : chaque lieu garde son rythme T (la moyenne de ses machines d'avant) ; une recette vaut la somme de ses
  ingrédients, chacun 1 plus ⅓ par transformation déjà subie ; temps = T × (1 + (somme − 1)/3). À part : les rangements
  (« Si ce sont des rangements […], ce ne sont pas des machines ! » : casiers, tas de grumes, réserves), les
  laboratoires de la pharmacie, la sève, le brou et les feuilles. Crèmerie : tous les yaourts et fromages 3,3 s, les
  milk-shakes de 4,3 s (fraise) à 8 s (caramel au beurre salé). Élevage : poulailler 3,8 s, abattoir des poulets 4,2 s.
  Gains remesurés (trois passes) : nouveaux gainK pour 21 lieux. TestRegleTemps vérifie la règle. TestMode : 20 min au
  lieu de 15 (la tannerie du veau un peu plus lente : les gants et le sac, servis en dernier, attendaient leur cuir).
- 29/12, mine : la case grise d'une fonderie ou d'une laverie dit « Achète d'abord la source, en haut » (avant :
  « D'abord la source »). Un testeur ne trouvait pas comment ouvrir le platine : il essayait d'acheter la fonderie
  avant la source. Elle : « la case grise de la forge devrait indiquer clairement […] pour aider le joueur perdu ».
- 29/12, commissariat, vidéosurveillance : avec beaucoup de lieux, les boutons des lieux (deux colonnes serrées sur la
  hauteur) devenaient plus fins qu'un trait et on ne pouvait plus les cliquer (capture d'un testeur : « Impossible de
  sélectionner un endroit à surveiller »). Maintenant trois colonnes de taille fixe et un ascenseur avec ses boutons
  Haut et Bas (elle : « tu peux aussi rajouter un ascenseur avec des boutons haut bas »), comme pour les patrouilles.
  Capture : CAPPOL=4 photographie aussi la vidéosurveillance (video, video_bas).
- 29/12, herboristerie → Palais des Douceurs : l'eucalyptus des chewing-gums n'arrivait jamais (une testeuse : « pour
  ceux à l'eucalyptus il n'y a pas de drone de prévu »). Il part tout entier à l'alambic : ni étal ni réserve, donc pas
  de drone. Maintenant une réserve « Eucalyptus (Palais des Douceurs) » juste après l'étal de son huile, avec son drone
  et son quai du Palais dessous (le quai de la menthe est à l'autre bout de l'herboristerie : plus de quatre minutes
  aller-retour pour un drone). Nouveau : un quai peut n'emporter que certains produits (Station.Only) ; le quai de la
  menthe n'emporte que la menthe, le nouveau que l'eucalyptus. Les autres plantes vendues ailleurs ont déjà leur réserve.
- 29/12, commissariat, vidéosurveillance : dans le menu des bureaux, au bout de la ligne de chaque bureau qui a son
  capitaine, sa chance d'arrêter les voleurs (« à côté des lieux à gauche, au bout de la ligne, indique le % de chance
  d'attraper les voleurs »).
- 30/12, commissariat : la case « Patrouilles » passe à gauche du parking (une testeuse : à droite, « elle ne sert à
  rien là-bas »), le distributeur de boissons à droite. Dans les deux onglets (patrouilles, vidéosurveillance), les
  lieux sur deux colonnes, et dans chaque bouton, après le nom du lieu, ses logos (placeBtn) : une petite voiture de
  police s'il est protégé par une patrouille, une caméra s'il est surveillé par un capitaine (d'abord à côté du bouton :
  « ça ne me plait pas », elle les voulait dedans).
- 30/12, commissariat : les lieutenants (points du collège) et le second lieu de chaque voiture (points du primaire,
  100 fois plus) montent de ×2 d'une voiture à la suivante, au lieu de ×5 (sa remarque : « le second lieu voiture 5 =
  625 000 points primaire, plus de 78 h de jeu actif 24/24 » ; il en coûte maintenant 16 000). Comme les capitaines.
- 30/12, ma ferme : le quai du nord le plus à droite (près des ruches) dépassait à moitié du bord de la ferme
  (une testeuse) : la ferme s'allonge de 110 (FarmW). Les quais gardent leurs emplacements, que les drones se
  répartissent au mieux (arrangeDocks) : les déplacer tous vers la gauche aurait éloigné des ruches celui qui en a besoin.
- 30/12, salon de coiffure : les clients contournent le comptoir de la caisse par la gauche (sa remarque : « les
  client(e)s traversent les comptoirs au lieu de les contourner ») : la file de la caisse est sous le comptoir, ils y
  descendaient tout droit depuis le couloir (salRoute ; TestSalonComptoir). Commissariat : plus de « voiture n° x » ni
  « bureau n° x » sous les boutons des lieux (les logos le disent) ; « attaque en cours » reste.
- 30/12, commissariat : la zone du joueur descend assez bas pour couvrir toutes les cases déplacement (fitYardTele :
  la carte et tous les lieux, six rangées de dix) ; à droite des cases, une colonne aérée : le kiosque à journaux,
  sa case, le vestiaire, sa case (« le journal au-dessus du vestiaire et aère un peu, là c'est tout collé »).
- 30/12, navigateur : le navigateur arrête le jeu quand sa page est cachée (autre onglet, écran éteint, autre
  application ; une testeuse : « dès qu'on quitte la page, le jeu ne continue pas toujours ses activités »). Au
  retour, après plus de 2 minutes, ce temps compte comme une absence (Game.Resume, même calcul qu'au lancement :
  awayGains, sorti de Restore ; fenêtre « Pendant ton absence ») ; un vol en cours reste figé. Vaut aussi pour
  l'exe (ordinateur en veille). L'aide « Comment jouer » de la version navigateur le dit.

### 30/12 — Mine : plus de commandes de la ville
- Demande : « Je préfère qu'elle n'existe pas. […] Le train de la ville suffit largement. » La commande spéciale de lingots
  (livrée par le train, pas par le joueur) n'est plus tirée au sort : à la mine, le seul évènement reste l'incendie.
  Le train de la ville achète toujours le fer et le cuivre comme avant.
- Une commande de la ville d'une ancienne sauvegarde se termine encore normalement (le code de livraison reste).
- Badge « Au service de la ville » : désormais « Vendre 1 000 lingots au train de la ville » (compteur mine.vendus) ;
  ceux qui avaient déjà livré 10 commandes le gardent.
- Aide de la mine, README (FR et EN) et en.txt mis à jour.

### 30/12 — Centre aquatique : un évènement par car
- Demande : « que le jeu le considère comme ça, avec un poids de 50 chacun ». Avant : un seul évènement « car de
  nageurs » (50), puis le lieu d'origine tiré au hasard. Maintenant : un évènement de poids 50 par lieu acheté (école,
  caserne, commissariat, prison), comme les commandes spéciales ailleurs. Au centre aquatique, ça ne change pas les
  chances (il n'a que ces évènements) ; c'est pour harmoniser.

### 30/12 — Aéroport : le fret (idée d'un testeur)
- Zone du fret à droite du terminal (sim/aeroport_fret.go, fret_draw.go) : l'aéroport passe de 5 400 à 9 300 de large
  (AirFullW ; AirW reste la largeur du terminal). Dix avions de fret et un manutentionnaire par avion (améliorations,
  comme les avions plus grands : en déblocages, la règle des paliers les aurait fait sortir de la norme — tout
  débloquer coûtait 5,4 fois le lieu suivant). Les avions s'achètent dès la première porte d'embarquement.
- Ses règles (demande) : le joueur choisit son client, une ville du monde + une marchandise (685 clients : une par
  marchandise des lieux, la ville tirée d'une liste cohérente avec le lieu, fretCityList) ; il coûte des points du
  collège selon le prix de la marchandise (FretClientCost : 10 × 2^log10(prix), de ~30 pour le maïs à ~41 000 pour le
  foie gras). Un client négocié le reste (« Il est toujours disponible s'il veut le reprendre »).
- L'avion emporte le surplus : un rayon plein, ou la réserve pleine d'une machine (fretTake) — jamais ce que le lieu
  vendrait lui-même. Plein (20, +1 % par point), il décolle et la marchandise est payée à son lieu, au prix normal
  (sans majoration) ; l'argent compte donc pour ce lieu, et pour les gains pendant l'absence. Retour au bout de 5 min.
- Client d'une marchandise que la ville ne fait pas : l'avion attend (« c'est son problème »). Changer de client :
  la cargaison est perdue, après une question (« L'avion contient déjà… : ce chargement sera perdu »).
- Points du primaire : « Chargement » (capacité +1 %) et « Rotations » (chargement et retour +1 %).
- Badges : « Fret aérien » (100 avions de fret) et « Tour du monde » (20 clients). Aide, README, en.txt (villes).
- Captures : CAPAIR=1 CAPFRET=1.

### 30/12 — Aéroport : le tapis des bagages
- Remarque d'un testeur (« 2 zones d'enregistrement des bagages, mais pas de zone de retrait ») ; choix : « Offert et
  décoratif ». Un tapis rond dans le hall, sous la sortie des arrivées (AirClaim), des valises qui tournent dessus.
  Les passagers qui arrivent descendent sans valise, vont au tapis, attendent 2 à 5 s, prennent la leur, contournent
  le tapis et sortent. Nouvel état apClaim, numéroté après apGone (les sauvegardes d'avant gardent leurs numéros).
  Rien à acheter, rien de plus gagné.

### 30/12 — Hôpital : chacun tient sa droite dans les couloirs
- Demande : « le couloir est large mais les gens marchent au milieu, si bien que deux personnes marchant en sens
  inverse se chevauchent ». hopRoute passe par hopLanes : un tronçon le long du milieu du grand couloir est décalé de
  ±48 (22 % de sa hauteur), celui du couloir de l'aile des chambres de ±34 ; vers la droite de l'écran, côté bas ;
  vers la gauche, côté haut. La destination ne bouge pas.

### 30/12 — Pharmacie : pharmaciens, joueur au comptoir, explorateurs, compost ; cases d'achat plus lisibles
- Le pharmacien allait aux armoires dans l'ordre de la liste du patient (des allers-retours de gauche à droite) et même
  devant les armoires pas construites ou vides : il range la liste dans l'ordre du chemin (pharSortWants) et saute les
  armoires où il n'y a rien (pharHas).
- Demande : « quand le joueur remplace un pharmacien, il n'a même pas besoin d'aller chercher le produit ». Derrière
  le comptoir, le joueur prend la commande (Pha.Taken, le patient ne s'impatiente plus) ; les cases « Prendre »
  apparaissent sous les armoires de ce qu'il demande (PickWanted compte aussi Pha.Taken) ; de retour au comptoir, il
  donne ce qu'il porte, tout ou en partie, et le patient paie ce qu'il a eu (s'il ne reste rien à aller chercher, il
  paie tout de suite). Une commande à la fois. Aide mise à jour.
- Explorateurs : une bulle de pensée au camp quand ils attendent (« J'attends qu'une paillasse ait besoin d'une plante
  rare… » : aucune paillasse à plante rare achetée ; « Les réserves de plantes sont pleines… ») et le tableau
  « Voyages » (retour dans … / au camp). La case « Voyages plus courts » écartée de « Explorateur » (prix qui se
  chevauchaient).
- Le compost dans l'herbe, entre la zone du joueur et le bâtiment.
- Toutes les cases d'achat (drawSpot) : le nom sur une ou deux lignes en 22 (au lieu d'une ligne rétrécie), le niveau
  « niv. n/m » en jaune sur sa propre ligne ; à trois lignes, la petite image laisse la place au texte.
- Question : « à quel moment la fleur que l'explorateur ramène est-elle déterminée ? » À son arrivée au camp : la plante
  dont la réserve est la moins remplie (pharDeliver). Sur le chemin du retour, il portait jusqu'ici une plante au
  hasard (PharPlant(1+i%9), parfois une plante d'une paillasse pas achetée) : il porte maintenant celle qu'il va
  déposer (PharExplPlant).
- « Une animation montrait un nouvel explorateur » après l'achat de voyages plus courts : un explorateur en voyage dont
  il restait plus que la nouvelle durée était ramené à « tout juste parti », donc dessiné au camp, puis repartait (on
  aurait dit un nouveau). Maintenant, chacun garde où il en est de son voyage, à la même proportion (Pha.trip0).

### 30/12 — Pharmacie : les explorateurs rangent leur plante ; le laborantin derrière sa paillasse
- Demande : « aucune animation ne les a montrés mettant les plantes dans l'entrepôt… avec une petite phrase « J'ai
  ramené […] » ». Au retour, l'explorateur va du camp à la réserve qui manque le plus (pharExplGo : un chemin de terre,
  une porte dans le mur de gauche du laboratoire, PharExplDoor, l'allée entre les paillasses), y dépose sa plante (la
  plante compte à ce moment-là ; pleine entre-temps : une autre réserve), dit « J'ai ramené une orchidée des brumes ! »
  (une phrase par plante, pour l'article) pendant 4 s, puis revient au camp et repart. Le tableau « Voyages » dit
  « range sa plante » / « revient au camp ». Rien de sauvegardé de nouveau (au chargement : il repart du camp).
- Demande : « le laborantin derrière sa paillasse pour créer le médicament, pas devant à siffloter ». Son point de
  repos est derrière la paillasse (RestY = haut de la paillasse) ; pendant qu'elle fabrique (Timer > 0, Agent.labWork),
  il mélange (bras levés de temps en temps, des bulles montent) au lieu de siffloter.
- Hôpital (demande) : « l'infirmier d'accueil se rend dans la réserve et traverse le mur pour parler avec le patient le
  plus à droite ». Il se place à droite du patient (chaise + 45) : la dernière chaise était à 20 du mur. Le hall passe de
  1300 à 1450 de large (hopBotW) ; tout ce qui est à sa droite se décale (le bâtiment s'élargit de 150).
- Hôpital (demande) : « la radio est à moitié cachée et le Scanner disparaît entièrement ». Le panneau du nom était peint
  au sol, sous l'appareil (bras de la radio, anneau du scanner, tunnel de l'IRM) : pour les salles d'examen du haut, il
  est redessiné juste au-dessus de l'appareil (hopital_draw.go). Vérifié en capture : radio, échographie, scanner, IRM ;
  radiothérapie, blocs, maternité (nom en bas) n'étaient pas touchés.

### 31/12 — Animalerie : les graines de tournesol et de lin ; caserne : « tout acheté » à l'herboristerie
- Testeur : « L'animalerie ne reçoit ni graine de tournesol ni graine de lin ». À l'huilerie, ces graines vont du champ
  droit à la presse : aucune réserve ni vitrine ne les garde, et le camion (airBuy) ne prenait que dans une vitrine, une
  réserve ou une sortie de machine. Il cueille maintenant, en dernier recours, une plante mûre d'un champ du fournisseur
  (TestAnimGraines : 0 → environ 80 graines en 20 minutes).
- Elle (sa sauvegarde) : la page des camions de pompiers disait l'herboristerie à 75/85. Les 10 manquants : des drones
  d'étals dont aucun quai n'emportera jamais le produit (laurier, tisanes…), dont la case n'apparaît donc pas.
  FireElemsMax ne les compte plus (75/75). Ses autres lieux étaient déjà complets.
- Animalerie (demande, après la remarque du testeur « pas de vitrines pour vendre les animaux ») : les animaux se
  vendent dans leur enclos, par son vendeur. Un enclos sans vendeur avait une petite étiquette « Sans vendeur » peu
  visible : à la place, une bulle « Il faut un vendeur » (en rouge, qui flotte, par-dessus tout) à côté de l'enclos.
- Cirque (testeur : « Pourquoi ne puis-je pas acheter les stands de douceurs ? ») : chaque stand demande sa machine
  au Palais des Douceurs (barbe à papa, pommes d'amour, sucettes à la cerise, nougat), mais la case disait seulement
  « Il faut le Palais des Douceurs » (needsText ne connaissait pas ces machines). Elle nomme maintenant la machine.
- Commissariat (demande : « le supermarché subit une épidémie ; sous Supermarché, il est écrit Attaque en cours ») :
  UnderAttack ne compte plus les épidémies (ni les incendies, déjà) ; la page dit « épidémie en cours » (en vert) et
  on peut y placer un capitaine (pas de voleurs). La carte du haut et la tuile du lieu le disaient déjà.

### 01/01 — Aide du zoo : les points d'université
- Demande : « L'aide du zoo ne parle pas des points universités ». Une phrase ajoutée (et sa traduction) : un
  vétérinaire par enclos, qui fait baisser le nombre de repas avant l'envie d'un petit (jusqu'à −90 %).
- Commande du zoo (demande : « commande de carcasse de bœuf pour le zoo, mais aucune case Prendre sous le frigo ») :
  PickWanted refusait les étals qui ne vendent pas aux clients (NoSale : les frigos de l'élevage, la grange à foin de
  ma ferme). Il les accepte : la case PRENDRE apparaît sous le frigo (et sous la grange, pour le foin du zoo).
- Maison de la Mode (testeuse : « tout ce qui se trouve au-dessus du tapis roulant ne possède pas d'amélioration de
  stock ») : Stockable excluait tout ce qui est en haut (Body.Y < 400) à la Mode, comme à la teinturerie (les cuves).
  Mais à la Mode, la rangée du haut des ateliers et l'atelier du cuir ont la place : la Mode n'est plus exclue.
- Salon de coiffure (demande : « le panneau de commande se retrouve sur les cases de téléportation ») : le panneau des
  commandes va à droite des cases déplacement (au-dessus du vestiaire), et la zone du joueur remonte de trois rangées
  (salYardY) et s'allonge (fitYardTele, comme au commissariat) : les cases de tous les lieux tiennent sans déborder
  sur les bandeaux FEMMES / GARÇONS.
- Carte du vol en cours (question : « D'habitude, j'ai les deux, non ? ») : quand la vidéosurveillance a repéré les
  voleurs, la carte ne montrait que « Repérés… » à la place de la somme volée. Elle s'allonge maintenant d'une ligne
  et montre les deux (theft_draw.go).
