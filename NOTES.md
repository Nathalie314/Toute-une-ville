# Toute une Ville — notes de conception

Ce fichier dit **ce qui est vrai aujourd'hui** : les règles du jeu en vigueur et les décisions de la conceptrice
qu'il faut respecter. L'histoire complète (chaque demande, chaque essai, avec ses mots) est dans
**NOTES-historique.md**, rangée par date ; l'index en bas de ce fichier dit où y chercher pour chaque lieu.

- Une nouvelle décision : une entrée datée à la fin de NOTES-historique.md (avec la demande entre « »), et, si elle
  change une règle ci-dessous, la règle mise à jour ici.
- Les détails techniques de chaque lieu sont aussi dans le commentaire en tête de son fichier (sim/<lieu>.go).

## Le jeu

Jeu « idle » pour Windows et navigateur (iPad), en français et en anglais : on construit Clairbourg lieu après lieu.
On récolte, fabrique et vend soi-même, puis on embauche ; employés, drones et camions travaillent aussi jeu fermé
(veilleur de nuit de la mairie). Tout s'achète sur des cases au sol, en restant dessus. L'école donne des points qui
améliorent les lieux ; les badges font monter les gains de leur lieu (vitrines du musée) ; des commandes arrivent
(elles peuvent demander des produits pas encore ouverts : voulu).

## Règles en vigueur

**Sauvegarde**
- Jamais remise à zéro d'office, `SaveVersion` jamais augmentée (14) ; un nouveau champ à zéro = valeur par défaut.
- Fenêtre « Le jeu a beaucoup changé » (26/12) : une fois pour toute partie commencée avant la règle des gains ; elle
  conseille de recommencer sans l'imposer.

**Prix d'achat — la règle des paliers** (sim/prices.go)
- Prix des lieux : × 2 d'un lieu au suivant ; crèmerie 500 000 €, ma ferme fictive 125 000 €, supermarché 250 000 €.
- Tout débloquer dans un lieu coûte 1,2 fois le prix du lieu suivant ; marchandises ajoutées : plus chères que les
  précédentes (extension). Machines : leur budget (2,4 × le prix du lieu) réparti selon ce que chacune rapporte ; un
  employé coûte au plus la moitié de la machine de même rang.
- Supermarché : rayons d'un lieu = ¼ de son prix, magasiniers ½ ; un magasinier par rayon ; dans chaque espace,
  +10 % d'un magasinier au suivant (ceux des produits de ma ferme aussi : le premier garde son prix écrit à la main).
- Prix écrits à la main restants, mis à l'échelle (handScale) : école, supermarché, caserne, prison, bibliothèque,
  équipements du personnage, veilleur de nuit ; champs et bâtiments d'animaux.

**Temps de fabrication — la règle des temps** (sim/temps.go, 28/12/2026)
- Plus aucun temps de machine écrit à la main. Chaque lieu garde son rythme T (la moyenne de ses machines d'avant) ;
  une recette vaut la somme de ses ingrédients, chacun 1 plus ⅓ par transformation déjà subie (maïs 1, poulet 1⅓,
  chocolat 2 : canne, sucre en morceaux, sucre en poudre, chocolat) ; temps = T × (1 + (somme − 1) / 3).
- À part : les rangements (ce qui entre ressort tel quel : casiers, tas de grumes, réserves), les laboratoires de la
  pharmacie (au rythme des explorateurs), la sève, le brou et les feuilles (au rythme de leurs arbres).
- Nouveau lieu ou nouvelle machine : rien à écrire, la règle s'applique ; mesurer ensuite le gainK (TestRegleTemps vérifie).

**Prix de vente — la règle des gains** (sim/gains.go)
- Chaque lieu regagne son prix en 1 h (ma ferme), 2 h (crèmerie), +1 h par lieu, 15 h au plus, mesuré avec ses
  marchandises du départ et ses seules ventes (l'huilerie : par le supermarché).
- Marchandise du départ = temps de fabrication × coefficient du lieu (gainK, mesuré) ; plus tardive = ingrédients ×1,5
  (+10 % par ingrédient au-delà de deux) et +10 % sur le dernier produit vendu du lieu. Un produit a un seul prix
  (le même au supermarché). Lieux de service : tout ce qu'ils encaissent × leur coefficient.
- Crèmerie, boulangerie, glacier, Mode, papeterie vont plus vite que prévu (ingrédients déjà chers) : gardé. Depuis la
  règle des temps (28/12/2026) : sylviculteur 12,6 h et fleuriste 13,4 h au lieu de 15, teinturerie 16,3 h (les mesures
  bougent de ±10 % et le coefficient n’y change presque rien).
- Ouvriers et clients jugent un prix par rapport au prix de leur lieu (priceRef).
  Un produit « cher » (plus de 20 × priceRef) ne se prend que par 1 ou 2 au lieu de 1 à 4 : depuis la règle des gains,
  presque plus rien n'est « cher » à la crèmerie et à la boulangerie, les paniers y sont plus remplis : gardé (26/12).

**Lieux**
- Employés = ressources exploitables (champs, machines, bâtiments d'animaux, parcs).
- Jamais de machine derrière la caissière ; tout reste « aéré ». Palettes au-dessus de leurs machines ; quais au plus
  près des drones, sous les vitrines ; un drone n'est proposé que si un quai pourra emporter le produit.
- Une caisse sans caissière garde ses clients, qui attendent puis repartent fâchés : voulu.
- Supermarché : sous 3 étoiles de réputation, moins de clients à la fois (1 étoile : 60 %, 2 : 80 % ; SuperRepCap).
- Lieux où des animaux mangent : point d'école « Sélection génétique » (sauf le zoo : « Faim apaisée »).
- Beaucoup de marchandises = plus de points de mécaniciens (camions) : voulu.
- Chaque nouveau lieu : ses badges (+ 2 ou 3 propres), sa section de badges, son nom au tableau des gains (sauf s'il ne
  rapporte rien), carte, bus, police, aide, README FR/EN.
- Ma ferme : le maïs pousse en 4,5 s, plus vite que le blé (5 s), qui vient après.
- Ma ferme : chaque ouvrier coûte la moitié de ce qu'il fait tourner (dans son équipe, du moins cher au plus cher ;
  le champ offert compte pour ses pousses) : maïs 630, 726, 1 130, 1 130 € (farmStaffRule).
- Prix en points d'école adaptés à la joueuse : ce que l'école et la bibliothèque rapportent en 1 h, fixé une fois.
  Cirque : à son achat, une figure vaut 1 h (clowns) à 3 h (aériens). Salon de coiffure : à l'achat de chaque zone
  (Hommes avec le salon), la 2e coupe vaut 1 h, la dernière 3 h. Jamais moins que le prix plancher.
- Le premier point de chaque niveau (primaire, collège, lycée, université) ouvre, une seule fois par partie et où
  qu'on soit (tutoriel compris), la page « Bravo ! Tu as gagné ton premier point… » : « Aller sur la page d'aide des
  points … » (téléporte à l'école, son aide sur le bon onglet) ou « Continuer à jouer » (first_point.go,
  « premier.<sorte> » dans la sauvegarde ; les parties d'avant ne la voient pas pour ce qu'elles ont déjà gagné).

**Fêtes du mois** (sim/feves.go, feves_ui.go)
- Un seul mot pour tous les mois : « le trésor du jour » (« le même mot pour tous les mois mais l'objet en question
  change par thème » ; « Je préfère trésor ») ; seuls les objets changent avec le thème.
- Janvier : la galette des rois (des fèves). Février : « Crêpes, masques et cœurs » (Chandeleur, carnaval,
  Saint-Valentin : « afin de plaire à un maximum de joueurs »). Mars : « Le réveil du printemps » (le jardin, les
  bébés du printemps, la Saint-Patrick, le jour de pi — les chiffres 3 1 4 1 5 9 2, π en or, une tarte au musée ;
  pas la fête des grands-mères : « non »). Les giboulées (FeveGiboulees, dessins prêts) attendent un autre mois.
  Avril : « Œufs, chocolats et poissons » (« seulement deux pour avril » : Pâques et le poisson d'avril ; « Trois
  famille. De 10 » : les chocolats de Pâques, les œufs colorés, les poissons colorés ; 30 trésors, pas d'or).
  Mai : « Muguet, mamans et pique-nique » (le muguet du 1er mai, la fête des mères, les abeilles, le pique-nique ;
  4 de 7 et 3 en or : le muguet, le cœur de maman, l'abeille). Pas de fruits de mai (« Le 1 le 2 le 3 et le 5 »).
  Juin : « Papas, musique et mariages » (la fête des pères, la fête de la musique, les feux de la Saint-Jean, les
  mariages ; 4 de 7 et 2 en or : la cravate, la note ; « Le 1, le 2, le 5 et le 6 »).
  Juillet : « Drapeaux, vélos et plage » (le 14 juillet et le 4 juillet en deux familles, chacune avec le drapeau de
  son pays ; le Tour de France ; la plage ; 3 en or : le coq, l'étoile, le vélo). Août : « Tentes, étoiles et
  voyages » (le camping, la nuit des étoiles, le voyage, le bord de mer et les bateaux ; 3 en or : la boussole, la
  lune, l'ancre). Septembre : « Cartables, vendanges et brocante » (la rentrée, les vendanges, les champignons et la
  forêt, la brocante ; 2 en or : le crayon, la grappe). Octobre : « Citrouilles, fantômes et éprouvettes » (les
  citrouilles et les bonbons, les monstres, la fête de la science, la fête de la bière ; 3 en or : la citrouille, la
  fusée, le bretzel). Novembre : « Souvenirs, lumières et gâteaux » (Thanksgiving, Diwali, la Toussaint,
  l'anniversaire — le sien est en novembre ; 2 en or, 30 jours : le gâteau, la dinde). Décembre (dec) : « Sapins, chandelles et douze coups de minuit » (Noël, la Saint-Nicolas,
  Hanoukka, le réveillon ; 3 en or : l'étoile, la clochette, le flocon), seulement à partir de 2027 (FeveEvent.From :
  sa demande, « Les évènements commenceront le 1er janvier »). Tous les mois ont leur fête.
  Fenêtre d'annonce (feves_annonce.go) : à la première connexion de chaque mois qui a sa fête (FeveSave.Annonce),
  un mot (« Bonne année ! » en janvier), une petite phrase, « Aller à la page évènement » ou « Jouer ».
  Pour vérifier les dessins : FEVEPLANCHE=1 avec les captures (f10_planche : les trésors du mois en grand, les décorations).
- Album sur la carte, sous la mairie et le personnage. Un trésor par jour, tiré à la roue parmi ceux qui manquent
  (vrai hasard, or compris), relance en argent (3 tirages) ; un jour manqué est perdu.
- Il se cache dans un lieu à soi, son aide, ou une page (carte, Comment jouer, gains, badges, mairie, personnage,
  journal) ; deux indices payants (le nom, puis l'endroit). L'endroit : dans un lieu, ce qui est acheté le plus près
  (et sa zone : « Zone Femmes ») ; dans une page, « près du mot … » (la page dessinée en cachette, feves_probe.go)
  et son onglet (« Comment jouer », l'aide de l'école : le trésor n'est que sur un onglet) ; la case en plus. Prix : 5 à 20 minutes des gains du joueur.
- 4 familles de 7 (ou 3 de 10 en avril) + des trésors en or (les jours au-delà de ceux des familles). Bonus du mois : +1 % chacun, +5 % en or. Famille
  complète : sa décoration au musée, +2 % pour toujours, ×2… ×5 les années suivantes.
- Musée : décorations discrètes et à thème (« tous les objets sont à thème »), chaque famille dit sa place
  (FeveFam.Place) : « mur » (au mur du fond, 5 places : ferme, crêpes, Saint-Patrick), « vitrine » (sur une
  colonne au bout d'une vitrine), « entree » (dans le hall, près de la porte : bonhomme de neige, pirate, brouette
  fleurie). Places données une fois pour toutes.
- Date : le site du jeu (en-tête Date), sinon l'horloge ; FEVES_DATE=2028-02-05 pour essayer.
- Autres mois à inventer (Halloween, Noël…) : un FeveEvent de plus (familles,
  décorations), des dessins dans feveIcon et musDecoArt.

**Vitesse du jeu** (28/12)
- Le lieu qu'on regarde avance 60 fois par seconde ; les autres 30 fois (un pas sur deux, d'un pas double, la moitié
  des lieux à chaque fois : sim/game.go Step). Les tests avancent tous par pas de 1/30 s.
- Mesure : `go test` d'un jeu où tout est acheté, `g.Step(1.0/60)` chronométré (1,7 ms par pas le 28/12, pour un
  budget de 16,7). Au-delà de 10 pas par image, le temps du jeu ralentit.

**Textes**
- Tout texte affiché passe par say()/tr.T/tr.F et a sa traduction dans langues/en.txt (anglais américain, $,
  Clairbourg = ClearTown) ; jamais de morceaux de phrase collés.

## Index de l'historique, par lieu

(titres des entrées de NOTES-historique.md qui parlent de chaque lieu)

### Ma ferme
- Ferme : déblocages (dans l'ordre, 2 visibles à la fois)
- Version 4.0 — nouvelle ferme, crèmerie, immense supermarché (sauvegarde v10 : les parties d'avant repartent de zéro)
- 4.1 — étape 4a : la nouvelle ferme (sauvegarde v12)
- 4.1 — étape 6 : la ferme d'élevage et la boucherie-charcuterie (sauvegarde v13)
- 4.1 — la ferme exotique (sauvegarde v14)
- 4.1 — le domaine (11e lieu), drones en plus, silo à blé (13 novembre)
- Retours sur les autres lieux (domaine, ferme, aide)
- Ferme exotique : un pays chaud, des bateaux sur la rivière
- Ferme exotique : citronnier et oranger
- Ferme d'élevage : sans réputation, un conseil
- Lot du 7 décembre : ferme, murs, exotique, salon, rhum
- Ferme exotique : étals jusqu'à 100 produits (36 avant)
- Port : tuile « Séchoir : vitesse » ; étals jusqu'à 100 ; ferme exotique : tuile « Arbres fruitiers »
- 14/12 (suite) — Herboristerie aérée, miel de la ferme, thé du restaurant japonais
- 18/12 — Le sapotillier juste après l'oranger (ferme exotique)
- 18/12 — Ferme exotique : les pressoirs dans la tuile « Machines : vitesse »
- 18/12 — Le mûrier (7e arbre du verger) et ses recettes
- 19/12 (suite) — Ma ferme raccourcie, route du nord ; ordre des milk-shakes et des glaces ; compost du port
- 25/12 — « Depuis la ferme » sur le milk-shake à la noisette
- 30/12 — Point « Arbres fruitiers » de la ferme exotique
- 30/12 — Ferme exotique : vanille et cannelle agrandies
- 31/12 — Route du nord de ma ferme : les camions roulent à droite
- 25/12 (suite) — Le maïs pousse plus vite que le blé

### Le musée
- 28/12 — Le musée

### L'école
- Version 4.0 — l'école
- 4.1 — étape 2 : école et points (sauvegarde v11)
- 4.1 — l'école redessinée (d'après le plan)
- 4.1 — école, supermarché
- Rentabilité (points d'école) : nouvelle règle
- École : les tables de primaire restaient vides
- Le zoo, étape 3 : stands des coins, bâtiments uniques, commandes, école, badges — 5 décembre
- École : les enfants suivent le temps de formation — 5 décembre
- Lot du 7 décembre (suite) : portes du joueur, cartes des points d'école
- 9/12 — Zoo : le vétérinaire (points d'université, par enclos)
- La bijouterie, étape 3 : voleurs, école, badges, aide, README, équilibrage (13/12)
- 17/12 — École : le couloir deux fois plus large
- 26/12 — Points de l'école plus pratiques, nom des marchandises
- 30/12 — Aide de l'école : la bibliothèque à l'université

### La bibliothèque
- 27/12 — La bibliothèque
- 29/12 — Bibliothèque : le directeur n'écrit qu'à une table
- 30/12 — Bibliothèque : un macaron « livre » sur la carte
- 30/12 — Aide de l'école : la bibliothèque à l'université
- 31/12 — Bibliothèque : on voit le directeur écrire

### Le supermarché
- Version 2.0 — le supermarché
- Version 4.6 — moins de creux avant le supermarché
- Version 4.0 — nouvelle ferme, crèmerie, immense supermarché (sauvegarde v10 : les parties d'avant repartent de zéro)
- 4.1 — étape 5 : le nouveau supermarché (sauvegarde v12)
- 4.1 — école, supermarché
- Pressoirs exotiques, supermarché plus court, abattoirs à part
- 9/12 — Palais des Douceurs : le plan du supermarché, 8 caisses
- Palais des Douceurs : caddies et parking comme au supermarché (12/12, demande)
- 15/12 — Supermarché : des prix qui montent (rayons et magasiniers)
- 17/12 — Supermarché : l'espace Boissons juste après la crèmerie
- 25/12 (suite) — Plus de plantes de l'herboristerie au supermarché
- 31/12 — Supermarché : pas d'attente devant un rayon au cadenas

### La crèmerie
- Version 4.0 — nouvelle ferme, crèmerie, immense supermarché (sauvegarde v10 : les parties d'avant repartent de zéro)
- 4.1 — petites modifications (commandes crèmerie, formation express…)
- 17/12 — Le sapotillier, les chewing-gums, les milk-shakes
- 15/12 — La crèmerie ne livrait plus (le glacier sans crème)
- 17/12 — Supermarché : l'espace Boissons juste après la crèmerie
- 18/12 — Les machines à milk-shakes de la crèmerie : roses, nappées de chocolat
- 19/12 (suite) — Ma ferme raccourcie, route du nord ; ordre des milk-shakes et des glaces ; compost du port
- 25/12 — « Depuis la ferme » sur le milk-shake à la noisette
- 31/12 — L'huilerie : quais centrés ; la crèmerie : palettes au plus près des machines

### La ferme exotique
- 4.1 — la ferme exotique (sauvegarde v14)
- Ferme exotique : un pays chaud, des bateaux sur la rivière
- Ferme exotique : citronnier et oranger
- Pressoirs exotiques, supermarché plus court, abattoirs à part
- Lot du 7 décembre : ferme, murs, exotique, salon, rhum
- Ferme exotique : étals jusqu'à 100 produits (36 avant)
- Port : tuile « Séchoir : vitesse » ; étals jusqu'à 100 ; ferme exotique : tuile « Arbres fruitiers »
- 17/12 — Le sapotillier, les chewing-gums, les milk-shakes
- 18/12 — Le sapotillier juste après l'oranger (ferme exotique)
- 18/12 — Ferme exotique : les pressoirs dans la tuile « Machines : vitesse »
- 30/12 — Point « Arbres fruitiers » de la ferme exotique
- 30/12 — Ferme exotique : vanille et cannelle agrandies

### La boulangerie
- Boulangerie : vitrines jusqu'à 100 produits — 8 décembre

### Le glacier
- 15/12 — La crèmerie ne livrait plus (le glacier sans crème)
- 19/12 (suite) — Ma ferme raccourcie, route du nord ; ordre des milk-shakes et des glaces ; compost du port

### Le port
- Ferme exotique : un pays chaud, des bateaux sur la rivière
- Lot du 7 décembre (suite) : portes du joueur, cartes des points d'école
- Port : tuile « Séchoir : vitesse » ; étals jusqu'à 100 ; ferme exotique : tuile « Arbres fruitiers »
- Port : voie de livraison agrandie ; domaine : quai du Palais remonté
- 17/12 (suite) — Le port : une passerelle, des quais remontés
- 19/12 (suite) — Ma ferme raccourcie, route du nord ; ordre des milk-shakes et des glaces ; compost du port
- 19/12 (suite) — Les perles : le port, la bijouterie (9e zone) et la Maison de la Mode

### La ferme d'élevage
- 4.1 — étape 6 : la ferme d'élevage et la boucherie-charcuterie (sauvegarde v13)
- Ferme d'élevage : sans réputation, un conseil

### La boucherie
- 4.1 — étape 6 : la ferme d'élevage et la boucherie-charcuterie (sauvegarde v13)
- Boucherie : plus de préparation des poulets, des pilons, vitrines dans l'ordre
- Boucherie : des commandes de particuliers
- Boucherie : vitrines de volaille écartées, nouveau steak

### Le domaine
- 4.1 — le domaine (11e lieu), drones en plus, silo à blé (13 novembre)
- Retours sur les autres lieux (domaine, ferme, aide)
- La crêperie (12e lieu, après le domaine) : le premier restaurant
- Lot du 7 décembre : ferme, murs, exotique, salon, rhum
- Port : voie de livraison agrandie ; domaine : quai du Palais remonté

### La crêperie
- La crêperie (12e lieu, après le domaine) : le premier restaurant
- 29/12 — Plus de commandes aux restaurants, sauf la crêperie et la pizzeria

### La pâtisserie
- La pâtisserie (12e lieu)
- Lot du 7 décembre (suite) : donuts et cannelés à la pâtisserie
- 14/12 — L'herboristerie (14e lieu, entre la pâtisserie et le parc d'attractions)
- 25/12 (suite) — L'huilerie passe juste après la pâtisserie

### La fabrique de pâtes
- 30/12 — La fabrique de pâtes
- 31/12 — Fabrique de pâtes : les quais près de l'entrée
- 31/12 — Fabrique de pâtes : les palettes au-dessus de leurs machines

### L'huilerie
- L'huilerie (15e lieu, après le parc) — 20 novembre
- Retours : huilerie, chefs et commandes, commissariat, pizzeria — 5 décembre
- 25/12 (suite) — L'huilerie passe juste après la pâtisserie
- 31/12 — L'huilerie : quais centrés ; la crèmerie : palettes au plus près des machines

### L'herboristerie
- 14/12 — Projet (pas encore codé) : herboristerie, pharmacie, hôpital
- 14/12 — L'herboristerie (14e lieu, entre la pâtisserie et le parc d'attractions)
- 14/12 (suite) — Herboristerie aérée, miel de la ferme, thé du restaurant japonais
- 25/12 (suite) — Plus de plantes de l'herboristerie au supermarché
- 31/12 — Herboristerie : les plantes redessinées, les soins rangés sous leurs champs

### La Saucière
- 25–26/12 — La Saucière (sim/sauciere.go, sauciere_draw.go)

### Le parc d'attractions
- Le parc d'attractions (13e lieu) — étape 1
- Le parc d'attractions — étape 2 : les dessins des attractions (parc_rides.go)
- Le parc d'attractions — étape 3 : stands, badges, prix d'entrée
- Le parc : retours d'essai (3)
- Essai : vue isométrique du parc (version à part)
- L'huilerie (15e lieu, après le parc) — 20 novembre
- 14/12 — L'herboristerie (14e lieu, entre la pâtisserie et le parc d'attractions)

### La pharmacie
- 14/12 — Projet (pas encore codé) : herboristerie, pharmacie, hôpital
- 15/12 — La pharmacie
- 15/12 (suite) — Des voleurs à la pharmacie
- 29/12 — Aide : les commandes des restaurants et de la pharmacie

### La pizzeria
- Retours : huilerie, chefs et commandes, commissariat, pizzeria — 5 décembre
- Pizzeria : 12 serveurs au plus (20 avant)
- Pizzeria : le 8e commis (celui du four) n'était jamais proposé (signalé)
- 29/12 — Plus de commandes aux restaurants, sauf la crêperie et la pizzeria

### Le salon de coiffure
- Lot du 7 décembre : ferme, murs, exotique, salon, rhum
- 31/12 — L'animalerie en deux zones (comme la coiffure)

### Le zoo
- Le zoo, étape 1 : terrain, enclos, animaux, auges, soigneurs, entrepôt — 5 décembre
- Le zoo, étape 2 : visiteurs, caisses, autocars, zones de restauration — 5 décembre
- Le zoo, étape 3 : stands des coins, bâtiments uniques, commandes, école, badges — 5 décembre
- Zoo : arrivée, voiturette de face et de dos, achats dans le désordre — 8 décembre
- Zoo : animaux redessinés d'après ses images — 8 décembre
- 8 décembre — Zoo : bâtiments uniques dispersés, centre retiré, enclos ouverts au joueur
- 8 décembre — Zoo : le décor (d'après son image d'inspiration)
- 8 décembre — Zoo : un jardin à thème autour de chaque bâtiment unique
- 8 décembre — Zoo : dromadaire et chameau redessinés (ses images)
- 8 décembre — Zoo : plus de réputation ; panthère noire redessinée
- 8 décembre — Zoo : beaucoup moins d'auges et de soigneurs
- 8 décembre — Zoo : lion, lionne, orque et dauphin redessinés (ses images)
- 9/12 — Zoo : 6 animaux achetés au plus, vies différentes, le pupitre des enclos
- 9/12 — Zoo : 12 tables par zone, une aire de restauration décorée, des cartes de points lisibles
- 9/12 — Zoo : le vétérinaire (points d'université, par enclos)
- 9/12 — Zoo : les bébés naissent du sexe qui manque
- Fenêtre d'achat et décor du zoo
- Zoo : plus de « Sélection génétique »

### Le centre aquatique
- Le centre aquatique, étape 1 — 6 décembre
- Le centre aquatique, étape 2 : pannes et réparateurs — 6 décembre
- Le centre aquatique, étape 3 : cars, badges, aide — 6 décembre
- 9/12 — Centre aquatique : le toboggan intérieur et le grand bassin plus réalistes
- 9/12 — Centre aquatique figé hors ligne
- 9/12 — Le Palais des Douceurs, étape 1 (20e lieu, après le centre aquatique)
- 9/12 — Centre aquatique : plus de clients qui lévitent
- Centre aquatique : escaliers du toboggan extérieur, décor, files

### Le restaurant italien
- 30/12 — Le restaurant italien

### Le Palais des Douceurs
- 9/12 — Le Palais des Douceurs, étape 1 (20e lieu, après le centre aquatique)
- 9/12 — Palais des Douceurs : le plan du supermarché, 8 caisses
- 9/12 — Palais des Douceurs, étape 2 : les dessins pastel
- 9/12 — Palais des Douceurs, étape 3 : commandes, incendies, points, badges
- Palais : cases d'embauche (retour de son testeur)
- Palais : points du primaire pour la pectine
- Port : voie de livraison agrandie ; domaine : quai du Palais remonté
- Palais des Douceurs : tuile « Caddies » (points primaire, mécaniciens)
- La mine (21e lieu, après le Palais), étape 1 (demande : « tout automatique… pas d'humains »)
- Palais des Douceurs : caddies et parking comme au supermarché (12/12, demande)
- Palais des Douceurs : plus de clients avec les étals ; les files des caisses (13/12, demande)
- Caisses : le ticket de file partout ; pourquoi les points « Caisses » comptent peu au palais (13/12, question)

### La mine
- La mine (21e lieu, après le Palais), étape 1 (demande : « tout automatique… pas d'humains »)
- La mine, étape 2 : les dessins
- La mine, étape 3 : incendies, commandes de la ville, badges
- La mine : cadeau de la commande de la ville
- La bijouterie (22e lieu, après la mine), étape 1 (simulation et dessin simple)
- La mine d'argent, le train des bijoux, les trains à wagons (13/12)
- 28/12 — Le platine : 6e grotte de la mine, zone de la bijouterie après l'or (5 bijoux en platine, 5 en platine et diamant)
- 12/12 (suite) — Des drones chargent aussi le train de la ville
- 12/12 (suite) — Bijouterie : les ouvriers de l'arrière-boutique ; points des trains ; lisibilité
- 12/12 (suite) — Restaurant japonais (23e lieu) ; tapis de la mine ; cartes des points
- 12/12 (suite) — Case « wagon » du train des bijoux à la mine ; chemin des pompiers
- 12/12 (suite) — Le saphir remplace le jade (mine et bijouterie)
- 13/12 (suite) — Le cadeau du garagiste accélère aussi les trains et les drones de la mine
- 13/12 (suite) — Le journal en notation scientifique ; plus de réputation à la mine
- 24/12 — Le magasin de bricolage (son train, le bois d'œuvre du sylviculteur)

### La bijouterie
- La bijouterie (22e lieu, après la mine), étape 1 (simulation et dessin simple)
- La bijouterie, étape 2 : les dessins (13/12)
- La bijouterie, étape 3 : voleurs, école, badges, aide, README, équilibrage (13/12)
- La mine d'argent, le train des bijoux, les trains à wagons (13/12)
- 12/12 (suite) — Bijouterie : les ouvriers de l'arrière-boutique ; points des trains ; lisibilité
- 12/12 (suite) — Case « wagon » du train des bijoux à la mine ; chemin des pompiers
- 12/12 (suite) — Le saphir remplace le jade (mine et bijouterie)
- 13/12 — Topaze et obsidienne ; laveries ; japonais ; commissariat ; parking de la bijouterie
- 13/12 (suite) — Points de la bijouterie : chaque carte à la couleur de sa pierre
- 19/12 (suite) — Les perles : le port, la bijouterie (9e zone) et la Maison de la Mode

### Le restaurant japonais
- 12/12 (suite) — Restaurant japonais (23e lieu) ; tapis de la mine ; cartes des points
- 13/12 — Topaze et obsidienne ; laveries ; japonais ; commissariat ; parking de la bijouterie
- 13/12 (suite) — Le maneki-neko du restaurant japonais
- 13/12 (suite) — La salle du japonais remplie ; le japonais en pause jeu fermé
- 14/12 (suite) — Herboristerie aérée, miel de la ferme, thé du restaurant japonais

### Le fleuriste
- La fleuriste des commandes devient la jardinière — 5 décembre
- 18/12 — Le fleuriste

### La teinturerie
- 19/12 — La teinturerie

### La parfumerie
- 19/12 — La parfumerie

### La filature
- 19/12 — La filature

### La Maison de la Mode
- Mode fenêtre, maniabilité à grande vitesse
- 19/12 — La Maison de la Mode
- 19/12 (suite) — Les perles : le port, la bijouterie (9e zone) et la Maison de la Mode

### Le restaurant de la mer
- 21/12 (suite) — Le restaurant de la mer

### Le sylviculteur
- 22/12 (suite) — Le sylviculteur (1re étape : le bois de chauffage)
- 23/12 — La papeterie (et la forêt à papier du sylviculteur)
- 24/12 — Le magasin de bricolage (son train, le bois d'œuvre du sylviculteur)

### La papeterie
- 23/12 — La papeterie (et la forêt à papier du sylviculteur)

### Le magasin de bricolage
- 24/12 — Le magasin de bricolage (son train, le bois d'œuvre du sylviculteur)
- 25/12 — Le magasin de meubles (35e lieu, après le bricolage)

### Le magasin de meubles
- 25/12 — Le magasin de meubles (35e lieu, après le bricolage)

### L'hôtel
- 26/12 — L'hôtel
- 29/12 — Le Grand Restaurant (38e lieu, après l'hôtel)

### Le Grand Restaurant
- 29/12 — Le Grand Restaurant (38e lieu, après l'hôtel)

### L'aéroport
- 30/12 — L'aéroport
- 31/12 — L'aéroport : les pannes
- 31/12 — L'aéroport figé jeu fermé
- 31/12 — L'animalerie (après l'aéroport)

### L'animalerie
- 31/12 — L'animalerie (après l'aéroport)
- 31/12 — L'animalerie en deux zones (comme la coiffure)

### La clinique vétérinaire
- 9/12 — Zoo : le vétérinaire (points d'université, par enclos)
- 31/12 — La clinique vétérinaire (sim/veto.go, veto_draw.go)

### Le cirque
- 31/12 — Le cirque (en cours) et le frigo de passiflore

### Le commissariat
- Retours : huilerie, chefs et commandes, commissariat, pizzeria — 5 décembre
- Lot du 7 décembre (suite) : le fourgon vient chercher le voleur au commissariat
- Commissariat : menu des patrouilles plus lisible, avec ascenseur (13/12, demande)
- La bijouterie, étape 3 : voleurs, école, badges, aide, README, équilibrage (13/12)
- 13/12 — Topaze et obsidienne ; laveries ; japonais ; commissariat ; parking de la bijouterie
- 15/12 (suite) — Des voleurs à la pharmacie

### La prison
- La prison : salle de sport, salle de travail, cours — 5 décembre
- Bureaux vus de dessus, douches de la prison — 6 décembre
- Prison : la psy et l'assistant social moins chers — 6 décembre

### La caserne
- Lot du 7 décembre (fin) : salles de pause, un peu de vie, camions de pompiers
- 9/12 — Palais des Douceurs, étape 3 : commandes, incendies, points, badges
- Caserne : ascenseur de la prévention, textes des camions
- Incendie : « Rien n'est détruit » quand les camions sauvent tout (signalé)
- La mine, étape 3 : incendies, commandes de la ville, badges
- 12/12 (suite) — Case « wagon » du train des bijoux à la mine ; chemin des pompiers
- 12/12 (suite) — Incendie : la caissière d'une caisse brûlée puis rachetée

### L'hôpital
- 14/12 — Projet (pas encore codé) : herboristerie, pharmacie, hôpital
- 16-17/12 — Les épidémies et l'hôpital (en cours)
- 18/12 — Hôpital : les chambres (1re étape)
- 18/12 (suite) — Hôpital : échographie, quatre spécialités, anesthésistes, radiothérapie, chimiothérapie
- 18/12 — Hôpital : plateaux repas en chambre

### Toute la ville (carte, mairie, commandes, personnage, prix, sauvegarde)
- Version 1.1 — début plus rapide
- Version 1.2
- Version 1.3 — tout au sol
- Version 1.4 — réputation et badges
- Version 2.0 — le supermarché
- Version 2.1
- Version 2.2 — fromage
- Version 2.3 — porcherie
- Version 2.4
- Hors-ligne
- Version 3.0 — la grande réorganisation
- Version 3.1 — un ouvrier par zone
- Version 3.2 — les drones
- Version 4.0 — l'école
- Version 4.1 — champs plus lents
- Version 4.2 — le personnage
- Version 4.3 — le matériel scolaire
- Version 4.4 — passage en caisse
- Version 4.5 — l'arrêt de bus
- Version 4.6 — moins de creux avant le supermarché
- Version 4.7 — tout au clavier
- Version 4.8
- Version 4.0 — nouvelle ferme, crèmerie, immense supermarché (sauvegarde v10 : les parties d'avant repartent de zéro)
- 4.1 — étape 2 : école et points (sauvegarde v11)
- 4.1 — étape 3 : zones du joueur et personnage (sauvegarde v12)
- 4.1 — étape 4a : la nouvelle ferme (sauvegarde v12)
- 4.1 — étape 5 : le nouveau supermarché (sauvegarde v12)
- 4.1 — étape 6 : la ferme d'élevage et la boucherie-charcuterie (sauvegarde v13)
- 4.1 — petites modifications (commandes crèmerie, formation express…)
- 4.1 — la ferme exotique (sauvegarde v14)
- ⚠️ Règle : ne jamais remettre la sauvegarde à zéro
- 4.1 — prix selon la carte, ateliers aérés (12 novembre)
- 4.1 — le domaine (11e lieu), drones en plus, silo à blé (13 novembre)
- 4.1 — retouches (salade, quais, parking, aide…)
- Version navigateur (pour son iPad)
- Langues (français / anglais)
- Le parc d'attractions — étape 3 : stands, badges, prix d'entrée
- Essai : vue isométrique du parc (version à part)
- Reprendre des produits dans les étals pour une commande
- Commandes : « Réussite » et « Échec »
- Début de partie : bienvenue et tutoriel
- Boucherie : des commandes de particuliers
- Retours : huilerie, chefs et commandes, commissariat, pizzeria — 5 décembre
- La fleuriste des commandes devient la jardinière — 5 décembre
- Le zoo, étape 3 : stands des coins, bâtiments uniques, commandes, école, badges — 5 décembre
- Le centre aquatique, étape 3 : cars, badges, aide — 6 décembre
- Lot du 7 décembre (suite) : portes du joueur, cartes des points d'école
- Lot du 7 décembre (fin) : salles de pause, un peu de vie, camions de pompiers
- 9/12 — Zoo : 12 tables par zone, une aire de restauration décorée, des cartes de points lisibles
- 9/12 — Palais des Douceurs, étape 3 : commandes, incendies, points, badges
- Caserne : ascenseur de la prévention, textes des camions
- Incendie : « Rien n'est détruit » quand les camions sauvent tout (signalé)
- Port : voie de livraison agrandie ; domaine : quai du Palais remonté
- Tableau des gains : un ascenseur (demande : « ça dépasse maintenant »)
- La mine, étape 3 : incendies, commandes de la ville, badges
- La mine : cadeau de la commande de la ville
- La bijouterie, étape 3 : voleurs, école, badges, aide, README, équilibrage (13/12)
- 12/12 (suite) — Des drones chargent aussi le train de la ville
- 12/12 (suite) — Restaurant japonais (23e lieu) ; tapis de la mine ; cartes des points
- 13/12 (suite) — Le cadeau du garagiste accélère aussi les trains et les drones de la mine
- 13/12 (suite) — Points de la bijouterie : chaque carte à la couleur de sa pierre
- 17/12 (suite) — Le port : une passerelle, des quais remontés
- 14/12 — Tableau des gains : plus d'ascenseur inutile
- 15/12 — Supermarché : des prix qui montent (rayons et magasiniers)
- 18/12 — Drones toujours achetables, « P » sur le vestiaire, le cordonnier
- 22/12 — iPad : lenteur, image saccadée, personnage bloqué (retour d'une testeuse)
- 28/12 — Lenteurs : lieux non regardés à 30 pas par seconde ; cuivre de la Mode ; logos des sauces
- 29/12 — Aide : les commandes des restaurants et de la pharmacie
- 29/12 — Plus de commandes aux restaurants, sauf la crêperie et la pizzeria
- 29/12 — Badge « Tout le troupeau » : on garde la règle
- 30/12 — Bibliothèque : un macaron « livre » sur la carte
- 31/12 — Route du nord de ma ferme : les camions roulent à droite
- 31/12 — Fabrique de pâtes : les quais près de l'entrée
- 31/12 — Les quais des ateliers centrés sous les vitrines
- 31/12 — L'huilerie : quais centrés ; la crèmerie : palettes au plus près des machines
- 31/12 — Tous les lieux : palettes au-dessus de leurs machines, quais au plus près des drones
- 25/12 — La règle des gains (sim/gains.go)
- 26/12 — Vêtements du personnage et veilleur de nuit à la nouvelle échelle
- Quais : arrangeDocks place chaque quai là où les drones volent le moins, chaque étal pesant autant que de machines
  du lieu d'arrivée qui s'en servent (sim/quais.go).
