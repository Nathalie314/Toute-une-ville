package main

// placeHelp : la page « ? » d'un lieu : ce qu'il fait, ce qu'il reçoit, où partent
// ses produits, ses commandes, et un conseil (quand il y en a un). Un paragraphe par ligne.
func placeHelp(id string) []string {
	cmd := "Des habitants lui passent des commandes."
	cantine := "Des habitants et la cantine de l'école lui passent des commandes."
	switch id {
	case "ferme":
		return []string{
			"Lieu de départ. La ferme est le lieu de production de base : champs, vergers, animaux et moulins.",
			"Tous les produits de ses étals partent au supermarché.",
			"Ses trois laits (vache, chèvre, brebis) partent à la crèmerie.",
			"Ses deux farines (blé et maïs), ses œufs et son lait de vache partent à la boulangerie.",
			"Ses fraises, ses poires et ses œufs partent chez le glacier.",
			"Son foin, son maïs et ses pommes de terre partent à la ferme d'élevage.",
			"Son blé, ses pommes, ses poires et ses pommes de terre partent au domaine.",
			"Ses pommes, ses cerises, ses fraises, sa farine de blé, son lait et ses œufs partent à la pâtisserie.",
			"Le blé de son silo et ses œufs partent à la fabrique de pâtes (le silo s'achète dès que tu as le domaine ou la fabrique de pâtes).",
			"Le mûrier (le 7e arbre du verger, acheté juste après le figuier) donne des mûres : elles se vendent sur son étal et partent à la crèmerie, au glacier, à la pâtisserie et au Palais des Douceurs. Quand tu as la filature, le panier de feuilles (à côté) recueille ses feuilles pour les vers à soie : il s'achète avec sa réserve, et un quai les envoie en camion.",
			"Des habitants et le parc d'attractions lui passent des commandes.",
			"Conseil : maximiser la production. Commencer par la vitesse des champs, puis la vitesse des animaux (pour les machines, attendre d'avoir débloqué la boulangerie). Augmenter ce que portent les ouvriers et leur vitesse. Dès le supermarché débloqué, améliorer les drones et les camions. Ne pas améliorer les gains liés à la ferme : cela ne sert à rien, ils sont minimes de toute façon.",
		}
	case "super":
		return []string{
			"L'immense supermarché vend les produits de tous tes lieux, espace par espace.",
			"Il reçoit en camion les produits de la ferme, de la crèmerie, de la ferme exotique, de la boulangerie, du glacier, du port, de la boucherie, du domaine et de la pâtisserie (1 objet livré = 3 en réserve).",
			"Conseil : penser à agrandir le parking et le nombre de caddies. Ne JAMAIS laisser une caisse sans caissière. Compter au départ un magasinier pour deux rayons.",
		}
	case "cremerie":
		return []string{
			"La crèmerie transforme les laits de la ferme en crème, beurre, fromages et yaourts.",
			"Elle reçoit les trois laits (vache, chèvre, brebis) de la ferme.",
			"Tous ses produits partent au supermarché.",
			"Son beurre part aussi à la boulangerie et à la pâtisserie, sa crème chez le glacier.",
			"Les milk-shakes (treize parfums) : chaque machine apparaît quand le lieu de son parfum est acheté (ma ferme dès le début, puis la ferme exotique, le port, l'huilerie). Ils partent au supermarché, au rayon « Boissons ».",
			cantine,
			"Conseil : la crème et le beurre seront très demandés. Augmenter la vitesse de production des machines mais aussi leur rentabilité est nécessaire. Augmenter le temps pour réaliser les commandes, car les commandes de l'école sont énormes.",
		}
	case "exotique":
		return []string{
			"La ferme exotique fait pousser ananas, bananes, noix de coco, mangues, avocats, citrons, oranges, canne à sucre, cacao, café, riz, vanille, thé, cannelle et poivre, et en fait du sucre, du chocolat, du café, du thé et du poivre séché.",
			"Tous ses produits partent au supermarché.",
			"Son sucre en poudre et son chocolat partent à la boulangerie ; sa canne à sucre part au domaine (le rhum), depuis sa réserve de canne.",
			"Ses mangues, ses ananas, ses noix de coco, sa vanille, son café moulu et son chocolat partent chez le glacier.",
			"Son riz, sa vanille, son chocolat et son café moulu partent à la pâtisserie.",
			"Le sapotillier (après l'oranger) donne des sapotilles ; dès le Palais des Douceurs, il donne aussi de la sève : les ouvriers des fruits la rangent dans la réserve de sève, un drone la porte au bateau du palais (les chewing-gums). Les sapotilles partent aussi à la crèmerie, à la pâtisserie et chez le glacier.",
			"Les hévéas (au bout des épices) : dès que tu as la Maison de la Mode, ils s'achètent ; on les saigne, leur latex est rangé dans sa réserve, et un drone le porte au bateau de la Mode (les semelles en caoutchouc).",
			"Des habitants et le parc d'attractions lui passent des commandes.",
			"Conseil : augmenter à la fois les champs et la vitesse des machines, car le sucre sera très demandé. Augmenter le temps pour réaliser les commandes, car les commandes du parc d'attractions sont énormes.",
		}
	case "boulangerie":
		return []string{
			"La boulangerie fait du pain et des viennoiseries : baguettes, pain de mie, pain blé-maïs, brioches, croissants et pains au chocolat.",
			"Elle reçoit les farines, les œufs et le lait de la ferme, le beurre de la crèmerie, le sucre et le chocolat de la ferme exotique.",
			"Tous ses produits partent au supermarché.",
			cantine,
			"Conseil : augmenter la vitesse des machines, mais aussi le temps pour réaliser les commandes, car les commandes de l'école sont énormes.",
		}
	case "glacier":
		return []string{
			"Le glacier fait des sorbets (fraise, mangue, ananas) et des glaces (vanille, café, noix de coco, chocolat, poire-chocolat, menthe).",
			"Il reçoit les fraises, les poires et les œufs de la ferme, la crème de la crèmerie, les fruits, la vanille, le café et le chocolat de la ferme exotique, et la menthe de l'herboristerie.",
			"La glace à la sapotille arrive avec le sapotillier de la ferme exotique.",
			"La glace à la mûre arrive avec le mûrier de ma ferme.",
			"Tous ses produits partent au supermarché.",
			"Des habitants, la cantine de l'école et le parc d'attractions lui passent des commandes.",
			"Conseil : les sorbets sont faciles à réaliser, mais les glaces demandent de la crème : il faut donc augmenter la crèmerie, ainsi que ses drones et ses camions, pour assurer l'approvisionnement. Augmenter le temps pour réaliser les commandes, car les commandes du parc d'attractions sont énormes.",
		}
	case "port":
		return []string{
			"Le port pêche des poissons (sardines, cabillaud, thon, saumon) avec ses bateaux, et ramasse des coquillages et des crustacés (huîtres, moules, saint-jacques, gambas) avec ses dragues.",
			"Le second ponton, plus au sud, a huit bassins : bigorneaux, palourdes, algues, tourteaux, araignées de mer, langoustines, homards et langoustes, chacun avec sa drague. Les algues fraîches ne se vendent pas : le séchoir à algues (dans la criée, à acheter à part) en fait de la nori.",
			"Au nord de la criée, le marais salant : dans ses bassins, l'eau de mer s'évapore jusqu'à ce qu'ils soient tout blancs ; le râteau mécanique ramasse le sel. On achète les bassins depuis le bord.",
			"Le sel part aussi, en camion, à la crèmerie (le milk-shake caramel) et à la Maison de la Mode (la tannerie).",
			"Tous ses produits partent au supermarché.",
			cmd,
			"Conseil : impossible d'aller pêcher soi-même, alors mieux vaut augmenter la capacité de pêche des bateaux et des dragues !",
		}
	case "elevage":
		return []string{
			"La ferme d'élevage élève volailles, bovins, ovins et porcs, puis les abat. Elle ne reçoit pas de clients.",
			"Elle reçoit le maïs, le foin et les pommes de terre de la ferme.",
			"Toute sa viande part en camion frigorifique à la boucherie.",
			"La Maison de la Mode : quand tu l'as achetée, les abattoirs des bœufs, des veaux et des moutons donnent aussi une peau (leur deuxième sortie, à droite). Achète la réserve de chaque peau (à côté de son frigo) : les éleveurs l'y rangent, et un drone la porte au camion de la Mode (la tannerie).",
			"Conseil : améliorer les drones et les camions pour que les livraisons à la boucherie soient régulières.",
		}
	case "boucherie":
		return []string{
			"La boucherie-charcuterie découpe la viande de la ferme d'élevage : poulet, canard, bœuf, veau, mouton, agneau, porc. Ses clients sont rares mais achètent cher.",
			"Elle reçoit les volailles et les carcasses de la ferme d'élevage.",
			"Tous ses produits partent au supermarché.",
			"Chaque espace a ses bouchers.",
		}
	case "domaine":
		return []string{
			"Le domaine cultive la vigne et le houblon, et fait des jus, des vins, de la bière, du cidre, du sirop de canne et des alcools (dont le rhum).",
			"Il reçoit le blé, les pommes, les poires et les pommes de terre de la ferme, et la canne à sucre de la ferme exotique (en bateau).",
			"Son raisin, ses jus et son sirop de canne partent au supermarché ; ses vins, sa bière, son cidre et ses alcools se vendent sur place et partent aussi au supermarché.",
			"Chaque espace a ses ouvriers.",
			cmd,
			"L'alcool est dangereux pour la santé : à consommer avec modération.",
		}
	case "creperie":
		return []string{
			"La crêperie est un restaurant : en haut la cuisine, en bas la salle (puis la terrasse, dehors). Toi seul passes de l'une à l'autre.",
			"Les clients arrivent en voiture et s'assoient seuls à une table propre ; sans table, ils attendent devant la porte, puis repartent fâchés.",
			"Chacun commande une crêpe salée, une crêpe sucrée et une salade ; une table de 2 boit une bouteille de cidre, une table de 4 deux. Il n'y a pas de caisse : la table paie ce qu'elle a reçu en partant.",
			"Un serveur (ou toi, arrêté près de la table) prend la commande : elle part en cuisine. Il apporte les crêpes du comptoir, le cidre et les salades de leurs frigos, puis nettoie la table.",
			"En cuisine, le chef des crêpes nature en fait sans arrêt. Les autres chefs ne cuisinent que ce qui est commandé, et attendent qu'un commis emporte leur plat au comptoir.",
			"Pas d'étoiles ici : une table contente laisse un pourboire à côté de la table (des pièces qui brillent), et toi seul peux le ramasser en passant.",
			"La crêperie n'est ouverte que quand tu joues : en ton absence, elle ne rapporte rien, et ses clients attablés t'attendent.",
			"Les ingrédients arrivent de la ferme, de la crèmerie, de la ferme exotique, du glacier, du port, de la boucherie et du domaine.",
			"Commandes : seulement des crêpes nature, pour la cantine de l'école (une par élève du primaire, deux pour les autres), le stand de crêpes du parc d'attractions et celui du zoo, et pour le commissariat, la prison, la caserne de pompiers et l'hôpital (deux crêpes par employé, une par voleur, détenu ou patient).",
		}
	case "mer":
		return []string{
			"Le restaurant de la mer est un restaurant, comme la crêperie : en haut la cuisine, en bas la salle (sans terrasse : la plage est de l'autre côté du mur). Toi seul passes de l'une à l'autre.",
			"Chaque client commande une entrée et un plat, sans dessert. Chaque table reçoit une bouteille de vin blanc, une baguette et du beurre pour deux (deux de chaque pour une table de 4) : les serveurs les prennent à la desserte, à droite du comptoir.",
			"L'entrée d'abord : le plat n'arrive qu'une fois toutes les entrées de la table servies (et mangées). Le chef le prépare pendant ce temps, il attend au comptoir.",
			"Les entrées : plateau d'huîtres (et citron), Saint-Jacques sur un lit de mangue, salade de gambas (tomate, orange), rillettes de sardines (fromage blanc). Les plats : brandade de morue (cabillaud, pommes de terre, huile d'olive), moules frites (huile de tournesol), tartare saumon-thon (citron), pavé de saumon rôti au miel (riz, salade).",
			"Les postes s'achètent par deux : une entrée et un plat ensemble (deux fois plus cher). Rien n'est offert.",
			"En cuisine, un chef par poste : les entrées sur la glace pilée (en haut), les plats sur le feu (en dessous). Les commis leur portent les ingrédients de la réserve, puis les plats finis au comptoir.",
			"Les ingrédients arrivent en camion : poissons et coquillages du port, citrons, mangues, oranges et riz de la ferme exotique, pommes de terre, tomates, salade et miel de ma ferme, les huiles de l'huilerie, le fromage blanc et le beurre de la crèmerie, les baguettes de la boulangerie, le vin blanc du domaine.",
			"Il n'y a pas de caisse : la table paie ce qu'elle a reçu en partant ; contente, elle laisse un pourboire que toi seul peux ramasser. Il n'est ouvert que quand tu joues.",
			"Pas de commandes. Les voleurs le visent ; les plats chauds (brandade, Saint-Jacques, moules, pavé) peuvent prendre feu (voir la caserne de pompiers).",
		}
	case "pizzeria":
		return []string{
			"La pizzeria est un restaurant, comme la crêperie : en haut la cuisine, en bas la salle (puis la terrasse, dehors). Toi seul passes de l'une à l'autre.",
			"Chaque client commande une pizza salée et un dessert, sans boisson. Il n'y a pas de caisse : la table paie ce qu'elle a reçu en partant ; contente, elle laisse un pourboire que toi seul peux ramasser.",
			"Un serveur (ou toi, arrêté près de la table) prend la commande : elle part en cuisine. Il apporte les pizzas du comptoir et les desserts de leurs frigos, puis nettoie la table.",
			"En cuisine, le pizzaïolo fait de la pâte sans arrêt (farine et huile d'olive). Les chefs ne garnissent que ce qui est commandé ; les commis leur portent les ingrédients. Chaque pizza demande du basilic (herboristerie).",
			"Un seul four, à droite de la cuisine : les commis (ou toi) y enfournent les pizzas crues des chefs ; elles cuisent 20 secondes, puis un commis les emporte au comptoir. Sa taille s'achète (« Four plus grand ») : 4 pizzas à la fois au départ, 2 de plus par niveau.",
			"Le four est la zone chaude de la pizzeria : elle peut prendre feu (voir la caserne de pompiers).",
			"Les scooters s'achètent sur le trottoir, devant la pizzeria, chacun avec son livreur. Un livreur libre reçoit un appel 1 à 3 minutes après son retour : 1 à 10 pizzas (sa bulle). Les serveurs (ou toi, arrêté près du scooter) lui apportent les pizzas du comptoir ; chargé, il part livrer (5 minutes aller-retour).",
			"Le client paie toute sa commande si elle arrive au plus 8 minutes après son appel (le chrono de la bulle reste vert), de moins en moins ensuite (orange), et plus rien après 20 minutes (rouge). Les scooters ne brûlent pas : ils sont dehors.",
			"Les desserts viennent de la pâtisserie, en camion : un gâteau donne 8 parts dans son frigo.",
			"Les ingrédients arrivent de la ferme, de la crèmerie, de la ferme exotique, du port, de la boucherie et de l'huilerie.",
			"La pizzeria n'est ouverte que quand tu joues : en ton absence, elle ne rapporte rien, et ses clients attablés t'attendent.",
			"Commandes : le food truck du parc d'attractions et le stand de pizzas du zoo demandent 10 pizzas de chaque sorte, même celles que tu ne fais pas encore. Le commissariat, la prison, la caserne de pompiers et l'hôpital commandent une pizza par personne présente, selon son rang.",
			"Points d'école : primaire pour les commis, les serveurs, le pizzaïolo, les chefs, le four (cuisson) et les scooters (vitesse) ; collège pour la réclame et le bonheur des clients ; lycée pour les pourboires, les gains, les commandes et l'assurance incendie.",
		}
	case "zoo":
		return []string{
			"Le zoo a 14 enclos, dans 7 milieux : savane, prairie, montagne, désert, grand froid, Amazonie et deux bassins (dauphins, orques). Chaque enclos s'achète, et arrive avec un couple de sa première espèce et une auge pleine.",
			"Les animaux s'achètent un par un, jusqu'à 6 par espèce ; chacun coûte un quart de plus que le précédent. L'animal acheté est du sexe qui manque (à égalité, l'inverse du dernier arrivé). Au-delà, jusqu'à 10 par espèce (bébés compris), ils doivent naître au zoo.",
			"Les herbivores mangent du foin (la ferme), les carnivores de la viande (l'élevage : une carcasse de bœuf donne 50 morceaux à l'entrepôt), les manchots et les cétacés des sardines (le port). Tout arrive en camion à l'entrepôt, en bas à gauche.",
			"Chaque animal mange une fois par minute, à une auge libre (un seul animal à la fois). Un bébé devient adulte après 10 repas. Après 50 repas, la jauge de joie d'un adulte est pleine : deux adultes joyeux de même espèce et de sexe opposé qui se croisent font un bébé.",
			"Si toutes les auges de l'enclos sont vides, l'animal manque son repas et perd 5 minutes de vie (il vit environ 4 heures, à 10 minutes près : chacun a la sienne). Le zoo se met en pause quand tu ne joues pas.",
			"Arrête-toi devant le pupitre d'un enclos : ses dernières nouvelles (naissances, arrivées, morts) et la fiche de chaque animal (sexe, âge, faim, bonheur, petits).",
			"Les soigneurs (pas plus que d'auges dans leur enclos) vont à l'entrepôt en voiturette électrique, chargent la nourriture et remplissent les auges. Toi, tu roules en voiturette de golf : prends de la nourriture à l'entrepôt et approche-toi d'une auge pour la remplir.",
			"Les visiteurs : il en vient autant qu'il y a d'animaux, en voiture (le parking s'agrandit) ou en autocar. Ils paient l'entrée aux caisses (une caissière, ou toi derrière la cabine) ; son prix monte avec le nombre d'enclos, d'espèces et d'animaux.",
			"Un visiteur note les animaux présents à son arrivée et va voir le plus proche, puis le suivant… Il repart quand il les a tous vus (sauf ceux qui sont morts entre-temps).",
			"Tous les 10 animaux, il a faim ou soif : il va à la zone de restauration la plus proche (une à gauche, une à droite, jamais le même produit dans les deux), achète un article (payé tout de suite) et s'assoit à une table de pique-nique. Sans place, il mange debout, mécontent, et saute les 5 animaux suivants.",
			"Chaque stand vend un produit : pains et viennoiseries (la boulangerie), laits (la ferme), café et thé (la ferme exotique), jus (le domaine). Les camions livrent sa palette, à la réserve de la zone ; son employé (ou toi) remplit le stand.",
			"Aux quatre coins du grand tour, des stands de crêpes, de pizzas, de glaces et de pâtisseries : plus chers, mais tout près. Ils ont toujours à manger. Un visiteur affamé y va s'il est plus près que la zone de restauration, et repart en mangeant, sans s'asseoir.",
			"Le long des allées, 12 bâtiments uniques (grotte aux chauves-souris, insectarium, musée des fossiles…), chers, achetés dans l'ordre que tu veux : chacun fait venir 10 visiteurs de plus, qui y entrent un moment pendant leur visite.",
			"Le zoo ne reçoit pas de commandes, il en passe : du foin à la ferme, des carcasses à l'élevage, des sardines au port (livrées, la joie des animaux de ce régime monte), ou de quoi nourrir ses visiteurs (livrée, un autocar de visiteurs arrive ; deux en express). Ratée : les stands correspondants ferment 5 minutes, ou les animaux perdent un peu de joie.",
			"Points d'école : primaire pour la faim apaisée (un enclos chacun), les soigneurs, les voiturettes et les caisses ; collège pour les stands et la réclame ; lycée pour les gains.",
			"Les voleurs peuvent vider les caisses du zoo. Les incendies, non : un zoo, ça ne brûle pas.",
		}
	case "palais":
		return []string{
			"Le Palais des Douceurs fabrique tout ce qu'il vend, dans cinq espaces : confitures et marmelades, bonbons, chocolats, pâtes de fruits, chewing-gums. Comme au supermarché : en haut les entrepôts, puis les machines (interdits aux clients), puis les vitrines, et en bas, une rangée de caisses près de l'entrée.",
			"Presque tout demande du sucre en poudre, du citron ou du chocolat (ferme exotique), avec des fruits de ma ferme et de la ferme exotique, du beurre et de la crème (crèmerie), du sel (port), des noisettes, des noix et de l'huile de tournesol (huilerie), des alcools (domaine). Les camions de ces lieux livrent les palettes des espaces qui en ont besoin.",
			"Les pâtes de fruits demandent de la pectine : le chaudron à pectine en fait sans arrêt avec des pommes, et les confiseurs la portent aux autres chaudrons.",
			"La confiture de mûres arrive avec le mûrier de ma ferme.",
			"Les chewing-gums demandent du chiclé : le four à chiclé cuit la sève du sapotillier (ferme exotique), et les confiseurs le portent aux autres machines, qui y ajoutent du sucre et un parfum (menthe et eucalyptus de l'herboristerie, fruits, cannelle, café).",
			"Les confiseurs ne travaillent que dans leur espace (un par machine) : ils portent les ingrédients aux machines et garnissent les vitrines.",
			"Pour embaucher : les confiseurs, sur la ligne du haut de ta zone (sous la route, une case par espace) ; la caissière de chaque caisse, sur la case à droite de sa caisse, dès que la caisse est achetée.",
			"Les clients se garent sur le parking (à droite), prennent un caddie dans sa colonne et remplissent leur liste comme au supermarché (plus il y a d'étals, plus elle est longue), dans un espace puis ses voisins ; ils passent à une des huit caisses et rendent leur caddie. Plus d'étals ouverts : plus de clients à la fois. Sans caddie libre ou sans place sur le parking, ils repartent mécontents : achète-en (cases dans la colonne des caddies et au-dessus du parking).",
			"Commandes (leur caisse est dans la colonne des caddies) : des habitants, la fête de l'école (une douceur par personne, selon sa classe), le commissariat, la caserne et la prison (chacun selon son rang), et le stand de barbe à papa du parc d'attractions.",
			"Toutes les machines peuvent prendre feu : un incendie au palais peut tout détruire. Les voleurs peuvent vider ses caisses.",
			"Points d'école : au primaire, la vitesse et la rentabilité des machines, espace par espace (confitures, bonbons, chocolats, pâtes de fruits, chewing-gums), et celles du chaudron à pectine et du four à chiclé.",
		}
	case "mine":
		return []string{
			"La mine n'a aucun être humain : ni employé, ni client. Tout y est automatique.",
			"En haut, douze grottes : charbon, fer, cuivre, argent, or, platine, topaze, saphir, émeraude, rubis, obsidienne, diamant. Chacune a trois sources ; la première source de charbon est offerte, tout le reste s'achète. Sur chaque source, achète une foreuse (même la première), puis un wagonnet : la foreuse remplit son tas, le wagonnet s'y charge.",
			"Les voies sont doubles (on descend à gauche, on remonte à droite) ; les voies des trois sources d'une grotte se rejoignent aux aiguillages, et les wagonnets se suivent sans se rentrer dedans. Les voies du fer et du cuivre passent sur des ponts, au-dessus de la ligne du charbon.",
			"Fonderies : un minerai et un charbon donnent un lingot. Le wagonnet de charbon longe les cinq fonderies et donne à chacune sa part à l'aller ; ce qui reste se vide au retour. Une fonderie sans charbon s'arrête. Sa case « Stock » (à droite) lui fait garder plus de minerai et de charbon.",
			"Laverie : une machine par pierre lave et tamise les pierres brutes. Il en faut 2 de topaze, 3 de saphir, 4 d'émeraude, 6 de rubis, 8 d'obsidienne et 10 de diamant pour une pierre pure (moins avec les points de rentabilité de chaque machine : 0,1 de moins tous les 10 points, jusqu'à 1 pour 1).",
			"Un tapis roulant porte lingots et pierres à l'entrepôt (une case par produit, à agrandir). Le train de la ville passe à la gare et achète les lingots de fer et de cuivre, que les drones de leurs cases de l'entrepôt chargent dans ses wagons tant qu'il est à quai (achète-les, sous les cases ; il attend au moins 20 secondes) : d'abord un wagon, cinq au plus (case « Train de la ville : wagon +1 » ; juste en dessous, celle du train des bijoux).",
			"L'argent, l'or et les pierres vont à la bijouterie par le train des bijoux, sur la seconde voie (en bas, à la place de la route). Sous chacune de ces cases de l'entrepôt, achète son drone (il faut la bijouterie) : tant que le train est à quai, il y charge ce dont les réserves de la bijouterie ont besoin.",
			"La Maison de la Mode : le train des bijoux pousse jusqu'à elle (après la bijouterie) et décharge du cuivre et de l'argent sur ses palettes. Quand la Mode attend du cuivre et que le train de la ville n'en prend pas, le drone du cuivre en charge aussi dans le train des bijoux.",
			"Le bricolage a son train à lui, sur une troisième voie (tout en bas, sous le chemin des pompiers) : il vient chercher les lingots de fer dont sa palette a besoin, et le drone du fer le charge avant le train de la ville. Ses wagons s'achètent ici (case « Train du bricolage : wagon +1 », sous celle du train des bijoux), ses points du primaire aussi. Avec le magasin de meubles, il pousse jusqu'à lui et y décharge du fer, du cuivre et de l'or : le drone de l'or le charge quand la bijouterie n'en attend pas.",
			"Pas de vol à la mine (il n'y a personne à voler) et rien ne part au supermarché.",
			"Les fonderies peuvent prendre feu : la caserne sauve ce qu'elle peut, les sources (la roche) ne brûlent jamais.",
			"Points d'école (tout au primaire) : pour chaque grotte, la vitesse des foreuses, celle des wagonnets et leur charge ; la vitesse et la rentabilité de la fonte ; la vitesse du lavage (toutes les machines) et la rentabilité de chaque machine de la laverie ; la vitesse des trois trains (celui de la ville, celui des bijoux, celui du bricolage) et la contenance de leurs wagons ; la vitesse et la charge des drones de l'entrepôt. Au lycée : le prix payé par la ville et l'assurance incendie.",
		}
	case "bijouterie":
		return []string{
			"La bijouterie a dix zones côte à côte : l'argent, l'or, le platine (ses cinq plus beaux bijoux prennent aussi un diamant : ils attendent la laverie des diamants de la mine), le topaze, le saphir, l'émeraude, le rubis, l'obsidienne, le diamant et la perle. Seule celle de l'argent est ouverte au départ ; chaque zone ouvre la suivante. Chacune a sa porte, sa caisse et son parking, avec sa propre entrée et sa propre sortie ; au milieu du parking, une double voie : on arrive par celle du bas, on repart par celle du haut.",
			"Dix bijoux par zone : bague, boucles d'oreilles, pendentif, bracelet, chaîne de cheville, broche, collier, montre, diadème et parure. Un bijoutier par bijou : l'acheter installe son établi (dans l'arrière-boutique) et sa vitrine (dans la boutique).",
			"Le bijoutier ne quitte pas son établi. Les ouvriers de l'arrière-boutique (case « Ouvrier +1 », 5 par zone) lui apportent de la réserve l'argent ou l'or de sa zone (et, dans les zones de pierres, la pierre de la zone), puis portent le bijou fini dans sa vitrine (5 au plus). Sans ouvrier, rien n'est fabriqué. Les cinq plus beaux bijoux des pierres (broche, collier, montre, diadème, parure) mêlent l'or, l'argent et la pierre.",
			"Le train des bijoux arrive de la mine par la voie de derrière : il s'arrête devant la trappe de chaque zone et remplit sa réserve. D'abord un wagon, cinq au plus (case « Train des bijoux : wagon +1 », à la mine, sous celle du train de la ville). À la mine, il faut un drone sous chaque case de l'entrepôt pour le charger.",
			"Les clients s'assoient dans la salle d'attente. Un vendeur (5 par zone) les accompagne de vitrine en vitrine et leur présente chaque bijou : 10 % de chances qu'il plaise (plus avec les points du lycée), jusqu'à 10 bijoux. Puis il les encaisse à la caisse de la zone.",
			"Étoiles de chaque zone (0 à 5) : un client qui achète en fait gagner une ; un client qui repart sans rien, ou qui attend trop longtemps (3 min) un vendeur, en fait perdre une. Plus d'étoiles, plus de clients à la fois (1 à 6).",
			"Pas d'incendie, pas de commande, rien au supermarché. Mais une bijouterie attire les voleurs : 50 de plus en ville. Ils vident les caisses et raflent les bijoux des vitrines. Pour l'éviter, comme pour les autres lieux : au commissariat, envoie une voiture de police patrouiller à la bijouterie (menu des patrouilles) ; tant qu'elle y patrouille, les voleurs n'y viennent plus.",
			"Points d'école : au primaire, la caisse de chaque zone et la marche (toute la bijouterie) ; ceux du train des bijoux sont à la mine (Trains) ; au collège, la vitesse et la rentabilité des bijoutiers de chaque zone ; au lycée, les vendeurs de chaque zone.",
		}
	case "pharma":
		return []string{
			"La pharmacie a deux parties : en haut, les laboratoires (deux rangées de cinq paillasses) ; en bas, la boutique, ses dix armoires (une par remède) et ses deux comptoirs. Les armoires sont dans le mur : on les remplit par derrière, depuis les laboratoires, et on s'y sert depuis la boutique.",
			"La première paillasse et son laborantin sont offerts : elle fait le Sérénix (comprimés calmants) avec la passiflore et la verveine de l'herboristerie, qui les garde dans deux réserves et les envoie par son quai « → pharmacie » (un camion, par la route du nord).",
			"Les neuf autres paillasses s'achètent avec de l'argent, et leur laborantin se forme avec des points d'université (10, 20… 90). Chacune transforme une plante rare : orchidée des brumes (Brumaline, sirop contre la toux), mousse d'argent (Argentol, pommade cicatrisante), racine de dragon (Dragonine, fortifiant), fleur de givre (Givrex, contre la fièvre), lys des cimes (Cimalgine, contre le mal de tête), fougère solaire (Solaris, vitamines), champignon d'ambre (Ambrazol, digestion), lotus azur (Azurol, collyre), baie de nacre (Nacrelle, contre les allergies). Une plante : 5 minutes de travail, 10 boîtes.",
			"Les plantes rares, ce sont les explorateurs qui les rapportent, depuis leur camp (à gauche). Ils s'achètent avec des points du collège : 500 le premier, 500 de plus pour chacun, 10 au plus. Un voyage dure 10 minutes ; 100 points du collège le raccourcissent de 30 secondes (1 minute au moins). Chacun rapporte la plante qui manque le plus aux paillasses achetées ; ils voyagent aussi pendant ton absence.",
			"Les patients arrivent en voiture et font la queue à l'un des deux comptoirs. Chacun demande 1 à 5 remèdes dont il a besoin, parmi les dix, que la pharmacie les fasse ou non. Derrière un comptoir (la case verte), tu prends sa commande ; va chercher ses remèdes sous les armoires (les cases « Prendre »), puis rapporte-les au comptoir : il paie ce que tu lui donnes. Le pharmacien (10 points d'université) tient le premier comptoir, la pharmacienne (20 points) le second.",
			"Une armoire vide : le patient paie ce qu'il a eu, mais repart mécontent, et la réputation baisse ; tout eu : elle monte. Il repart fâché aussi s'il attend trop dans la file. La réputation fixe le nombre de patients (2 + 2 par étoile, 12 au plus).",
			"Commandes des particuliers : pose les remèdes demandés dans la caisse des commandes. L'hôpital a aussi besoin des remèdes : toutes les 8 secondes, il prend dans les armoires une boîte de chacun de ceux qui lui manquent, et il la paie. Pas d'incendie, mais des voleurs : ils vident les deux comptoirs et raflent les boîtes des armoires ; une voiture de police qui patrouille à la pharmacie les en empêche.",
			"Points d'école : au primaire, la vitesse et la rentabilité des paillasses, la marche, les mains et le service aux comptoirs ; au collège, la patience des patients, les absences et les cadeaux ; au lycée, les gains et les commandes.",
		}
	case "animalerie":
		return []string{
			"L'animalerie (après l'aéroport) a deux zones, chacune avec sa porte, son parking et sa caisse : chaque client sait s'il vient pour un animal ou pour un accessoire. À gauche, le hall des animaux : neuf enclos (poissons rouges, hamsters, cochons d'Inde, lapins nains, perruches, canaris, tortues, chatons, chiots), achetés un par un. Les animaux ne sont ni nourris ni élevés : un nouveau pensionnaire arrive tout seul dans chaque enclos toutes les 2 minutes (plus vite avec les points de réclame du collège). Un animal coûte très cher.",
			"Il faut un vendeur par enclos : il attrape l'animal et le tend au client dans sa boîte. Sans vendeur, l'enclos ne vend rien. Un client n'emporte qu'un animal.",
			"À droite, la zone des accessoires et son atelier : douze machines (croquettes, pâtée, friandises, graines, granulés, paillettes, litière, balles, cages, paniers, arbres à chat), un ouvrier par machine, et leurs vitrines. Leurs ingrédients viennent des autres lieux (boucherie, port, ma ferme, huilerie, sylviculteur, ferme exotique, mine, filature) : le camion de l'animalerie va les acheter en ville toutes les 20 secondes.",
			"Au bout des vitrines, huit rayons d'accessoires qui existent déjà en ville (laisse, collier, muselière, cravache, harnais et selle de la Maison de la Mode ; bol et jouet en bois du sylviculteur) : le même camion les achète et ils se revendent ici trois fois leur prix.",
			"Commandes des particuliers : pose ce qui est demandé dans la caisse des commandes ; parfois, pour un anniversaire, un animal et ce qui va avec. Points d'école : la vitesse et la rentabilité des machines, la tournée du camion, et ce qu'on trouve dans tous les lieux.",
		}
	case "cirque":
		return []string{
			"Le cirque (après la clinique vétérinaire) n'a pas d'animaux. Il donne des séances à heure fixe : les portes ouvrent, le public arrive en voiture, prend son billet à la billetterie et va s'asseoir dans les gradins ; puis le chapiteau ferme, et chaque famille d'artistes recrutée passe à son tour en piste. À la fin, tout le monde sort et les portes rouvrent.",
			"Les familles d'artistes se recrutent avec de l'argent (clowns, jongleurs, équilibriste, acrobates, trapézistes, magicien et son assistante, cracheurs de feu, aériens). Chacune arrive avec son numéro de base. Ensuite, on lui apprend de nouvelles figures avec des points d'école (primaire, collège, lycée puis université), sur les cases sous sa roulotte : chaque figure rend son numéro plus long, plus beau, et le billet plus cher. Leur prix est fixé à l'achat du cirque, d'après ce que ton école et ta bibliothèque te rapportent en une heure de jeu : une figure des clowns vaut une heure de ces points, une figure des aériens trois heures.",
			"Chaque famille use un costume (Maison de la Mode) et du maquillage (parfumerie), et parfois un accessoire (bricolage). Le maquillage sert à chaque séance ; un costume ou un accessoire dure dix séances. Le camion du cirque va les acheter en ville. Une famille à qui il manque quelque chose joue quand même, mais son numéro rapporte moitié moins.",
			"Avec de l'argent, on achète aussi les gradins (douze sièges chacun ; les six derniers une fois le chapiteau agrandi), le deuxième guichet et les quatre stands de friandises, qui vendent les douceurs du Palais des Douceurs (livrées toutes faites par le même camion) : il faut un vendeur par stand. Points d'école : la billetterie, les vendeurs, le camion, la patience du public et les gains.",
		}
	case "veto":
		return []string{
			"La clinique vétérinaire (après l'animalerie) a deux zones, chacune avec sa porte, son parking, sa salle d'attente et sa caisse : la clinique à gauche, le toilettage à droite. Chaque client sait pourquoi il vient.",
			"La clinique : quatorze salles, achetées une par une (six consultations, deux radios, deux échographies, deux blocs opératoires, deux chenils de réveil), un employé par salle. Tu peux aussi te tenir à sa place, à droite dans la salle. Chaque animal a un mal et suit son parcours : un vaccin, des puces, des vers ou une maladie de peau, juste une consultation ; un mal au ventre passe aussi à l'échographie ; une patte cassée ou un objet avalé passent à la radio, au bloc puis au chenil ; les dents, au bloc puis au chenil. Une salle que tu n'as pas encore est sautée (et pas payée).",
			"Le laboratoire fait six remèdes (vaccin, antipuces, vermifuge, pommade, pansement digestif, antidouleur), un ouvrier par machine, avec des produits de l'herboristerie, de la pharmacie et de ma ferme : ils arrivent comme partout : les drones de l'herboristerie, de la pharmacie (ses armoires de Givrex, de Cimalgine et d'Ambrazol) et de ma ferme (le miel, la cire) les portent à leur quai « → clinique vétérinaire », puis le camion les livre. Les serviettes du toilettage aussi : le drone de leur vitrine, à la filature, les porte au quai, et le camion les livre. Les ouvriers rangent les remèdes dans les armoires de l'accueil ; chaque client repart avec le sien et le paie à la secrétaire, avec ses soins.",
			"Le toilettage : douze postes (trois bains, trois séchages, trois tontes, trois coupes de griffes), une toiletteuse par poste. Chaque client choisit 1 à 3 soins. Un bain prend un savon de l'herboristerie, un séchage une serviette de la filature : le camion les apporte aussi.",
			"Un client qui attend trop longtemps son tour (ou la caisse) repart fâché. Points d'école : la vitesse des soins, des machines et de l'encaissement, la tournée du camion, la patience des clients et les gains.",
		}
	case "aeroport":
		return []string{
			"L'aéroport (le dernier lieu de la rangée du haut) ne demande rien aux autres lieux. La navette dépose les passagers devant la porte ; chacun achète son billet à un comptoir d'enregistrement et y laisse sa valise, passe un portique de sûreté, fait parfois un tour au drugstore, puis attend son avion près de sa porte.",
			"À acheter : six comptoirs, cinq portiques, six portes (chacune avec son avion), huit rayons et la caisse du drugstore. Un employé par comptoir, portique et porte ; au premier de chaque, tu peux remplacer l'employé (derrière le comptoir, à côté du portique). Un avion plus grand (à côté de chaque porte) : de 20 à 100 places.",
			"À la sûreté, certains passagers tentent de passer quelque chose d'amusant (une meule de fromage, un pot de miel géant…) : c'est saisi, ils paient une amende et repartent. Le drugstore vend des produits de la ville (magazines, chewing-gums, bonbons, jouets, chocolats, parfum, livres, whisky) : la camionnette de l'aéroport les achète aux commerces, qui sont payés.",
			"Chaque avion atterrit, débarque ses passagers (des touristes : si l'hôtel est ouvert, une partie y va en taxi), embarque les siens, puis redécolle. Les voleurs (les caisses) et l'incendie (le kérosène des avions) : oui. Pas de commandes. Il n'est ouvert que quand tu joues : jeu fermé, tout s'arrête, et à ton retour tout est comme tu l'as laissé.",
			"Un comptoir, un portique ou une passerelle qui sert peut tomber en panne : il ne marche plus jusqu'à sa réparation (la file part vers un autre ; une passerelle en panne arrête l'embarquement). Un réparateur (embauché dans l'atelier de maintenance, en bas à droite du hall, 5 au plus) part le réparer : 5 minutes, deux fois moins si tu te tiens à côté de lui. Sans réparateur, la panne reste.",
			"Le fret, à droite du terminal : dix avions de fret (case « Avion de fret +1 », près du bureau du fret), un manutentionnaire par avion. Au bureau du fret, négocie avec des clients du monde entier : chacun est une ville qui veut une marchandise de Clairbourg (Tokyo du saké, Milan des sacs…), et coûte des points du collège, d'autant plus que la marchandise rapporte. Un client négocié le reste pour toujours.",
			"Relie ensuite un client à un avion : l'avion emporte le surplus de sa marchandise, ce qui ne trouve pas preneur (un rayon plein, la réserve pleine d'une machine) ; quand il est plein, il décolle et la marchandise est payée à son lieu, au prix normal. Il revient 5 minutes plus tard. Si la ville ne fait pas encore la marchandise, l'avion attend. Tu peux changer de client quand tu veux, mais ce qui est déjà chargé est perdu. Points du primaire : les avions de fret emportent plus, chargent plus vite et reviennent plus tôt.",
		}
	case "italien":
		return []string{
			"Le restaurant italien (le troisième restaurant) ne sert que des pâtes : ni entrée, ni dessert. Chaque client prend une assiette de pâtes et une bière (du domaine). Comme au restaurant de la mer : la cuisine en haut, la salle en bas, des serveurs et des commis ; pas de terrasse, mais une petite place avec sa fontaine.",
			"Douze plats, un chef chacun, achetés un par un : spaghetti bolognaise, spaghetti carbonara, penne all'arrabbiata, macaronis au fromage gratinés, farfalle jambon-crème, rigatoni aux courgettes, fusilli au pesto, tagliatelles crème-saumon, linguine aux palourdes, raviolis sauce tomate, tortellinis crème-fromage, lasagnes bolognaises.",
			"Les pâtes sèches arrivent de la fabrique de pâtes ; les sauces se font sur place : steak haché et jambon (boucherie), tomates, œufs, courgettes et lait (ma ferme), fromages et crème (crèmerie), poivre (ferme exotique), huile d'olive et noix (huilerie), basilic (herboristerie), saumon et palourdes (port), vin blanc et bière (domaine).",
			"Pas de commandes. Points d'école : les chefs (vitesse, rentabilité), les commis, les serveurs, comme dans les autres restaurants. Il n'est ouvert que quand tu joues.",
		}
	case "grand":
		return []string{
			"Le Grand Restaurant est un restaurant, comme la crêperie, en bien plus grand : douze chefs, vingt et une tables. En haut la cuisine, en bas la salle (sans terrasse : le jardin est de l'autre côté du mur). Toi seul passes de l'une à l'autre.",
			"Chaque client commande une entrée, un plat et un dessert. Le plat n'arrive qu'une fois les entrées de la table mangées, le dessert une fois les plats mangés (le chef prépare le service suivant pendant ce temps).",
			"Chaque table reçoit du sel et du poivre (un de chaque) et du vin rouge (une bouteille pour deux) : les serveurs les prennent à la desserte, à droite du comptoir. Le poivre de la desserte n'est pas celui de la réserve (qui sert au foie gras) : les camions remplissent le moins plein des deux.",
			"Tout se fait sur place : la cuisine reçoit les produits bruts (rien de tout prêt). Les frites, la mayonnaise, la meringue, le sorbet, le feuilletage sont faits par les chefs, d'où des plats plus longs à préparer. Les ingrédients arrivent en camion de ma ferme, de la ferme exotique, du port, de la boucherie, de l'huilerie, de la crèmerie, du domaine et de la boulangerie.",
			"Les chefs s'achètent trois par trois : œufs mimosa, steak frites, salade de fruits ; carpaccio de Saint-Jacques, cabillaud au riz et aux huîtres chaudes, poire Conférence au chocolat ; tartare de langoustines royales, homard et pommes vapeur, meringue et sorbet coco ; pressé de foie gras mi-cuit, filet de bœuf Aubrac au beurre noisette, mille-feuille.",
			"Les fourneaux peuvent prendre feu (les plats chauds, la friteuse, les fours de la meringue et du feuilletage) et des voleurs peuvent venir. Une table contente laisse un pourboire, que toi seul ramasses.",
			"Points d'école : au primaire, les commis, les serveurs, et les chefs des entrées, des plats et des desserts (vitesse, rentabilité) ; au collège, les clients et le bonheur ; au lycée, les pourboires et les gains.",
		}
	case "hotel":
		return []string{
			"L'hôtel : à gauche, le rez-de-chaussée (en haut le restaurant du petit-déjeuner ; au milieu la réserve et la salle de pause ; en bas l'accueil et ses quatre guichets) ; à droite, ses quatre étages de dix chambres (chacune avec sa salle de bain : douche, lavabo, toilettes), reliés par l'ascenseur. Les couloirs ont deux voies : on y tient sa droite et on se croise.",
			"Les chambres s'achètent une à une, vides. L'homme ou la femme à tout faire de l'étage va chercher les meubles à la réserve (lit, table de chevet, armoire, chaise, table, du magasin de meubles) et les monte. Sans lit, la chambre reste fermée.",
			"Chaque meuble s'use : le lit survit à 5 clients, la table de chevet à 7, l'armoire à 3, la table à 10, la chaise à 20. Ensuite il perd un niveau, ou disparaît s'il était au niveau 1 (on le remplace). Formé dans la salle de pause (10 puis 20 points du collège, 10 puis 20 points du lycée), l'employé passe aux niveaux 2 à 5 : après chaque client, il monte un meuble de plus pour améliorer le plus bas, jusqu'à son niveau.",
			"Le personnel de ménage (un par étage) se sert à son chariot, au milieu du couloir, que l'homme ou la femme à tout faire de l'étage remplit à la réserve quand il n'a pas de meuble à monter (tout de suite s'il n'y a plus de draps) : les draps (obligatoires : sans eux, la chambre n'ouvre pas), la serviette de bain (de la filature), le savon à la rose (de la parfumerie), une feuille et un crayon (de la papeterie) et une truffe (du Palais des Douceurs). Il porte un objet à la fois, un de plus tous les 5 points du primaire.",
			"Le panneau de la porte : rouge, occupée ; orange, à faire (le ménage, et peut-être les meubles) ; vert, prête ; gris, fermée. Seule une chambre prête reçoit un client.",
			"Les clients arrivent en taxi, prennent leur clé à l'accueil, montent dormir, puis descendent au petit-déjeuner : chacun veut 3 choses parmi les 19 buffets possibles (même ceux qui ne sont pas encore achetés). Il prend celles qu'il trouve, mange à une table, puis paie à l'accueil selon les niveaux des meubles de sa chambre. Sans agent d'accueil, va derrière le premier guichet.",
			"Sur 8 (la serviette, le savon, la feuille, le crayon, la truffe et ses 3 envies) : 0 à 3, il est mécontent et la réputation baisse ; 4 à 7, elle monte ; 8, elle monte et il laisse un pourboire. Chaque étoile ouvre un étage ; à 5 étoiles, les clients se succèdent plus vite.",
			"La camionnette de l'hôtel achète tout aux commerces de la ville (les meubles, le linge, le savon, le papier, les crayons, les truffes, le petit-déjeuner), qui sont payés. Pas d'incendie, mais des voleurs : les clients du rez-de-chaussée s'en vont sans payer.",
			"Points d'école : au primaire, la marche et le montage des hommes et femmes à tout faire, la vitesse du ménage, l'accueil, la charge du ménage ; au lycée, les gains.",
		}
	case "meubles":
		return []string{
			"Le magasin de meubles a trois parties. En haut, la réserve (ses palettes) et, derrière, la voie du train du bricolage ; au milieu, l'atelier (l'ébénisterie et, à droite, les bois rares) ; en bas, la salle d'exposition, ses cinq pièces (salle à manger, chambre, salon, bureau, galerie des bois rares) et sa caisse ; à droite, le quai de livraison.",
			"La réserve : le fer, le cuivre et l'or arrivent de la mine par le train du bricolage, qui pousse jusqu'ici après le bricolage et décharge chaque métal par sa trappe. Le hêtre, le chêne, le frêne, le pin et le châtaignier arrivent du sylviculteur en camion (ses réserves du bricolage), comme le teck, l'acajou et l'ébène (ses bois rares) ; l'huile de lin de l'huilerie, la toile de lin de la filature.",
			"L'atelier : seize établis, un par meuble. Chaises, tables, buffets ; tables de chevet, lits, commodes, armoires ; étagères, fauteuils, canapés ; bureaux, coffres, horloges ; et, aux bois rares, la table en teck, la commode en acajou et le cabinet en ébène. Chaque meuble va dans sa pièce de la salle d'exposition.",
			"La salle d'exposition : les clients se promènent de pièce en pièce, choisissent, puis paient à la caisse. Mais ils repartent les mains vides : on leur livre leurs meubles. Chaque commande attend au quai qu'un camion la charge ; le camion part, et l'argent arrive à son retour. Sans camion, rien n'est livré, rien n'est gagné, et quand trop de commandes attendent, les clients ne viennent plus.",
			"Les camions : chaque achat (case « Camion + », au quai) est un camion et son livreur, six au plus. Points du primaire : la vitesse des livraisons et la charge d'un camion (4 meubles, un de plus tous les 2 points).",
			"Deux espaces, chacun avec ses employés : l'ébénisterie (un ébéniste par établi) et les bois rares (un par établi).",
			"Ce qu'il faut ailleurs : à la mine, les fonderies de fer, de cuivre et d'or ; au sylviculteur, son bois d'œuvre et ses bois rares ; à l'huilerie, la presse à lin ; à la filature, la réserve de tissus de la Mode. Rien n'est offert avec le magasin.",
			"Commandes des particuliers (parfois un jeune couple qui s'installe et veut toute une pièce), des nouvelles classes de l'école (chaises, bureaux, étagères), de l'hôpital, du commissariat et de la prison. Les voleurs vident sa caisse ; l'atelier peut prendre feu (voir la caserne de pompiers).",
			"Points d'école : les établis (vitesse et rentabilité), les livraisons (vitesse, charge), la caisse, les gains et les commandes ; à la mine, le train du bricolage.",
		}
	case "bricolage":
		return []string{
			"Le magasin de bricolage a deux parties. En haut, la réserve (ses palettes) et, derrière, la voie de son train ; au milieu, l'atelier et la scierie ; en bas, à gauche, le magasin (ses vitrines, sa caisse et sa caissière), à droite, derrière la clôture, la cour des matériaux.",
			"La réserve : le fer arrive de la mine par le train du bricolage, qui le décharge par une trappe sur sa palette ; ses wagons et ses points du primaire (vitesse, wagons) s'achètent à la mine. Le pin, le châtaignier, le chêne, le frêne et le hêtre arrivent du sylviculteur en camion, l'huile de lin et le brou de noix de l'huilerie, le pigment jaune de la teinturerie.",
			"L'atelier : la forge (clous, vis, boulons, avec du fer), les outils (marteaux, tournevis, scies, pelles et haches : une tête en fer et un manche en frêne ou en hêtre) et les finitions (la lasure : huile de lin et brou de noix ; la peinture pour la maison : huile de lin et pigment jaune). Chaque produit va dans sa vitrine du magasin.",
			"La scierie : les planches et les tasseaux (en pin), les lames de terrasse et les piquets de clôture (en châtaignier), les linteaux (en chêne). Chaque produit va dans son rack de la cour des matériaux.",
			"La cour des matériaux : les clients y entrent en voiture par la voie du bas, font demi-tour, puis s'arrêtent devant chaque rack qui a ce qu'ils veulent et chargent leur coffre. À la guérite, ils paient : tiens-toi dans sa case pour encaisser, ou embauche son gardien. Un rack vide les fait attendre, puis repartir mécontents ; personne pour encaisser : ils repartent fâchés, sans payer.",
			"Deux espaces, chacun avec ses employés : l'atelier (un par machine de la forge, des outils et des finitions) et la scierie (un scieur par machine).",
			"Ce qu'il faut ailleurs : à la mine, la fonderie de fer ; au sylviculteur, son bois d'œuvre (les pins et les réserves du bricolage) ; à l'huilerie, la presse à lin et la réserve de brou ; à la teinturerie, la réserve de jaune. Rien n'est offert avec le magasin.",
			"Commandes des particuliers (parfois quelqu'un qui fait sa terrasse : des lames, des vis, de la lasure), de la caserne de pompiers (des haches, des pelles) et de la prison (l'atelier des détenus). Les voleurs vident sa caisse ; la forge peut prendre feu (voir la caserne de pompiers).",
			"Points d'école : les machines (vitesse et rentabilité), la caisse, les gains et les commandes ; à la mine, son train.",
		}
	case "papeterie":
		return []string{
			"La papeterie vend un peu de tout, en deux étages : en haut la réserve, en bas l'atelier, puis la boutique (ses vitrines, son rayon en vrac, sa caisse et sa caissière).",
			"La réserve : les palettes de ce qui arrive en camion (la pâte à papier, les bols, les jouets et les crayons du sylviculteur, les pigments rouge, bleu et jaune de la teinturerie, les peaux de vache de la ferme d'élevage, le bois d'épicéa du sylviculteur) et la tannerie, qui tanne les peaux à l'écorce d'épicéa, à l'ancienne : leur cuir sert aux trousses et aux livres.",
			"L'atelier : une machine par produit. Les moulins à feuilles (papier blanc, feuilles rouges, bleues et jaunes, papier à dessin à grain), la presse à bristol, la reliure (cahiers d'écriture, cahiers de dessin, livres vides reliés en cuir), la maroquinerie (trousses en cuir) et l'imprimerie (magazines, jeux à gratter).",
			"Le rayon en vrac : les bols, les jouets en bois et les crayons à papier du sylviculteur se vendent tels quels.",
			"Deux espaces, chacun avec ses employés : les magasiniers (un pour la tannerie, un par rayon en vrac) à la réserve, les papetiers (un par machine) à l'atelier.",
			"Ce qu'il faut ailleurs : au sylviculteur, sa forêt à papier, son tour à bols, ses jouets et ses crayons ; à la teinturerie, ses réserves de rouge, de bleu et de jaune ; à la ferme d'élevage, sa réserve de peaux de vache (et leurs drones). Rien n'est offert avec la boutique.",
			"Commandes des particuliers (parfois des grands-parents qui gâtent leurs petits-enfants), de l'école (la rentrée des classes : une fourniture par élève), du commissariat, de la prison et de l'hôpital. Les voleurs vident sa caisse ; le papier brûle : l'imprimerie et la tannerie peuvent prendre feu (voir la caserne de pompiers).",
			"Points d'école : les machines (vitesse et rentabilité), la caisse, les gains et les commandes.",
		}
	case "parfumerie":
		return []string{
			"La parfumerie fait des parfums avec des fleurs, en trois étages : en haut le jardin des parfums, au milieu les alambics, en bas l'atelier, puis la boutique (ses vitrines, leurs testeurs, sa caisse et sa caissière).",
			"Le jardin : violettes, mimosas, orangers (la fleur d'oranger), tubéreuses, ylang-ylang, patchouli et vétiver. Les fleurs ne se vendent pas : elles partent à leur alambic.",
			"Les alambics : chaque fleur y devient une essence (la fleur d'oranger : le néroli). Les roses, le jasmin, les lys et les iris arrivent du fleuriste, en camion ; les gousses de vanille de la ferme exotique infusent dans leur cuve. L'alambic des roses et celui de la fleur d'oranger donnent aussi de l'eau de rose et de l'eau de fleur d'oranger, qui se vendent telles quelles. Les distillateurs portent eux-mêmes les essences à l'atelier.",
			"Les bases : l'eau de toilette et le parfum à la vodka (du domaine), le savon à l'huile d'olive (de l'huilerie), la bougie à la cire d'abeille (de ma ferme) ; l'eau de toilette à la lavande, à l'huile essentielle de l'herboristerie. Les flacons arrivent tout seuls.",
			"L'atelier : six eaux de toilette, quatre parfums (« Clairbourg », « Soir d'été », « Oriental », « Boisé », chacun de trois essences), trois savons, deux bougies, et le coffret parfumé (un parfum « Clairbourg », un savon à la rose, une bougie à la vanille).",
			"Deux espaces, chacun avec ses employés : les distillateurs (un par champ et par alambic) au jardin et aux alambics, les parfumeurs (un par machine) à l'atelier.",
			"Le tapis roulant : il court entre les alambics et l'atelier. Le tapis de chaque machine s'achète à part (la case au-dessus d'elle) ; une machine branchée se sert toute seule au passage : les alambics, les palettes et l'atelier y posent ce qu'elle attend, et plus personne n'a à lui apporter ses ingrédients. Les parfumeurs n'ont plus qu'à remplir les vitrines. Points du primaire : la vitesse du tapis.",
			"Ce qu'il faut ailleurs : au fleuriste, ses réserves de roses, de jasmin, de lys et d'iris (et leurs drones) ; au domaine, la vodka ; à l'herboristerie, l'alambic à lavande ; à l'huilerie, le moulin à huile d'olive ; à la ferme exotique, la vanille ; à ma ferme, la réserve de cire (et leurs drones). Rien n'est offert avec la boutique.",
			"Onze machines de l'atelier boivent de la vodka : pense à tes points d'école au domaine (la vitesse de ses machines) et aux drones de son étal de vodka, sinon la palette se vide.",
			"Commandes des particuliers (parfois un cadeau de mariage), de l'hôpital (des savons, de l'eau de rose pour les patients) et de l'école (la fête des mères : un cadeau par élève). Les voleurs vident sa caisse ; les alambics chauffent : elle peut brûler (voir la caserne de pompiers). Rien ne part au supermarché.",
		}
	case "mode":
		return []string{
			"La Maison de la Mode est immense : quatre maisons côte à côte (les vêtements, les chaussures, la maroquinerie, la haute couture), chacune avec sa porte, sa caisse et sa caissière, ses vitrines, et ses employés : couturières, cordonniers, maroquiniers, modélistes. Rien n'est offert : la première maison s'achète produit par produit, puis les suivantes.",
			"En haut, les arrivages : une palette par marchandise qui vient d'ailleurs. De la filature, les tissus, les pelotes, le fil de soie et la corde ; de la ferme d'élevage, les peaux de vache, de veau et de mouton ; du port, le sel ; de la ferme exotique, le latex des hévéas ; de la mine, le cuivre et l'argent, que le train des bijoux apporte par la voie de derrière (le cuivre pour les premiers articles, l'argent pour les plus beaux).",
			"L'atelier du cuir, entre les palettes : la tannerie (peau de vache et sel : du cuir), celle du veau (un cuir fin), la mégisserie (peau de mouton : la peau lainée qui fourre les bottes et les vestes) et la semellerie (latex : des semelles). Une peau donne plusieurs pièces. Les tanneurs ont leur embauche à gauche.",
			"Au milieu, les ateliers des quatre maisons : une machine par article, en deux rangées, au-dessus et au-dessous d'un très long tapis roulant. Le tapis de chaque machine s'achète à part (la case au-dessus de la machine du haut, au-dessous de celle du bas) ; une machine branchée se sert toute seule au passage. Points du primaire : la vitesse du tapis.",
			"71 articles : tee-shirts, shorts, pyjamas, pantalons, chemises, robes, pulls, bonnet, écharpe, gants, pantalons et vestes en cuir (homme, femme, garçon, fille) ; sandalettes, bottes, bottines, chaussures de ville, mocassins ; porte-clés, porte-monnaie, ceinture, laisse, collier et muselière de chien, trousses, gants de jardinage, de forgeron, de soirée, tablier de forgeron, cravache, bracelet, harnais, sac à main, selle ; foulard, cravate, manteaux, costume, robe de soirée, robe de mariée.",
			"En bas, les boutiques : un client sur deux essaie avant de payer : la cabine puis le miroir aux vêtements et à la haute couture, le banc aux chaussures, le miroir à la maroquinerie.",
			"Les défilés : de temps en temps, un défilé a lieu sur le podium de la haute couture ; pendant une minute et demie, trois fois plus de monde vient, surtout pour la haute couture.",
			"Commandes des particuliers (parfois un mariage : la robe de mariée, le costume, des cravates, des robes de soirée), de l'hôpital (des pyjamas pour les patients), du commissariat, de la prison et de la caserne (leurs uniformes) et de l'école (le spectacle de fin d'année). Les voleurs vident ses caisses ; la tannerie chauffe et le tissu brûle vite : elle peut prendre feu (voir la caserne de pompiers). Rien ne part au supermarché.",
			"Points d'école : au primaire, la vitesse et la rentabilité des machines, et la vitesse du tapis ; au collège et au lycée, comme ailleurs.",
		}
	case "filature":
		return []string{
			"La filature fait du tissu, en trois étages : en haut l'élevage et les champs, au milieu le filage, en bas l'atelier, puis la mercerie (ses vitrines, sa caisse et sa caissière).",
			"Les champs : le coton, le lin textile (une autre variété que celui de l'huilerie) et le chanvre. Les plantes ne se vendent pas : elles partent au filage.",
			"Les animaux, élevés pour leur fibre (jamais pour leur viande) : les moutons mérinos de la bergerie (la laine) et les chèvres cachemire de la chèvrerie mangent le foin de ma ferme, les lapins angora du clapier ses carottes ; les vers à soie de la magnanerie, les feuilles de son mûrier (achète le panier de feuilles et sa réserve, près du mûrier).",
			"Le filage : l'égreneuse, les teilleuses (lin, chanvre), les rouets (laine, angora, cachemire) et le dévidoir à cocons. Les bobines et les pelotes se vendent telles quelles, et servent à l'atelier ; le fil de chanvre, lui, ne sert qu'à la corde, à la toile et au tapis de chanvre.",
			"L'atelier : seize machines (toiles, drap de laine, corde, pelotes teintes, rideaux, tapis, soie, kit de tricot, et le tapis d'Orient). Les pigments rouge, bleu et jaune arrivent de la teinturerie, en camion.",
			"Deux espaces, chacun avec ses employés : les éleveurs (un par champ, par bâtiment d'animaux et par machine du filage), les tisserands (un par machine) à l'atelier.",
			"Le tapis roulant : il court entre le filage et l'atelier. Le tapis de chaque machine s'achète à part (la case au-dessus d'elle) ; une machine branchée se sert toute seule au passage. Points du primaire : la vitesse du tapis.",
			"Ce qu'il faut ailleurs : à ma ferme, le grenier (le foin), les carottes et le panier de feuilles de mûrier ; à la teinturerie, les réserves de rouge, de bleu et de jaune (et leurs drones). Rien n'est offert avec la boutique. Le magasin de meubles reçoit sa toile de lin de la réserve de tissus (son quai, juste à côté).",
			"La Maison de la Mode : quand tu l'as achetée, trois achats s'ouvrent à droite du filage : les réserves de tissus, de pelotes et de fils. Le surplus y est rangé (les vitrines d'abord), et un quai l'envoie en camion à la Mode ; un drone par réserve aide à la remplir.",
			"Commandes des particuliers (l'hiver : des pelotes et des kits de tricot), de l'hôpital (des draps), du marin du port (des cordes) et de la caserne (des cordes). Les voleurs vident sa caisse ; la poussière de fibre des machines du filage peut prendre feu (voir la caserne de pompiers). Rien ne part au supermarché.",
			"Points d'école : au primaire, la vitesse et la rentabilité des animaux (soins, « Sélection génétique »), des champs et des machines, et la vitesse du tapis ; au collège et au lycée, comme ailleurs.",
		}
	case "teinturerie":
		return []string{
			"La teinturerie fait des couleurs avec des plantes, comme autrefois, en trois étages : en haut le jardin des teintures, au milieu les cuves, en bas l'atelier, puis la boutique (ses vitrines, sa caisse et sa caissière).",
			"Le jardin : garance, pastel, gaude, acacias, coquelicots, indigotiers, sureaux et safran. Les plantes ne se vendent pas : elles partent à leur cuve. Les acacias donnent la gomme arabique, rangée dans sa réserve.",
			"Les cuves : chaque plante y bout et devient un pigment, une poudre de couleur (rouge, bleu, jaune, rose, orange, vert, indigo, violet, brun, or). Le mélangeur fait le noir avec l'indigo, la garance et le brun de noix. Les dahlias et les iris arrivent du fleuriste, le brou de noix de l'huilerie, en camion.",
			"Les bases, comme les vrais peintres : la peinture à l'huile de lin (de l'huilerie), l'encre et l'aquarelle à la gomme arabique (l'aquarelle avec un peu de miel de ma ferme), le pastel à la cire d'abeille (de ma ferme : les ruches en donnent dès que la teinturerie est achetée). Leurs palettes sont à gauche des cuves.",
			"L'atelier : une machine par produit (peintures, encres, aquarelles, pastels), puis les boîtes (de peinture, de pastels) et le coffret de l'artiste, qui réunissent d'autres produits de l'atelier.",
			"Deux espaces, chacun avec ses employés : les teinturiers (un par champ et par cuve) au jardin et aux cuves, les artisans (un par machine) à l'atelier.",
			"Le tapis roulant : il court entre les cuves et l'atelier. Le tapis de chaque machine s'achète à part (la case au-dessus d'elle) ; une machine branchée se sert toute seule au passage : les cuves, les palettes et l'atelier y posent ce qu'elle attend, et plus personne n'a à lui apporter ses ingrédients. Les artisans n'ont plus qu'à remplir les vitrines. Points du primaire : la vitesse du tapis.",
			"Ce qu'il faut ailleurs : au fleuriste, ses réserves de dahlias et d'iris (et leurs drones) ; à l'huilerie, la presse à lin et la réserve de brou ; à ma ferme, les ruches et la réserve de cire (et leurs drones).",
			"Commandes des particuliers (parfois un élève des beaux-arts : un coffret, des encres, des pastels). Les voleurs vident sa caisse ; les cuves chauffent : elle peut brûler (voir la caserne de pompiers). Rien ne part au supermarché.",
			"La filature : quand tu l'as achetée et que la cuve de garance, d'indigo ou de gaude est construite, une réserve de ce pigment s'achète (à gauche, sous les cuves) : le surplus y est rangé, et un quai l'envoie en camion à la filature (l'atelier se sert d'abord). Un drone par réserve aide à la remplir.",
		}
	case "sylvi":
		return []string{
			"Le sylviculteur fait tout sur place, en trois étages : en haut la forêt, au milieu le parc à grumes, en bas l'atelier, puis la boutique (ses vitrines, sa caisse et sa caissière).",
			"La forêt : cinq essences (châtaigniers, hêtres, charmes, chênes et frênes), une parcelle chacune. Les bûcherons abattent les arbres mûrs, rangent les troncs au parc à grumes (un tas par essence) et replantent.",
			"L'atelier : une machine par produit. L'artisan de la machine va chercher son bois au parc à grumes, le travaille, puis pose le produit dans sa vitrine. Fendeuses (bûches de châtaignier, de hêtre, de chêne, de frêne), scie à petit bois, broyeur à granulés, presse à briquettes, meule à charbon et paniers de bûches mêlées.",
			"Deux espaces, chacun avec ses employés (un par parcelle, un par machine) : les bûcherons ne quittent pas la forêt, les artisans ne quittent pas l'atelier.",
			"Le bois de chauffage se vend sur place. Plus tard, d'autres essences s'ajouteront à la forêt pour les lieux qui en auront besoin (planches, meubles).",
			"Avec la papeterie, à droite : une seconde forêt et la tournerie, avec leurs propres employés (« Papier et tournerie » : un par parcelle, un par machine). Quatre achats : la forêt à papier (peupliers, épicéas et le moulin à papier), le tour à bols (en hêtre), les jouets (des tilleuls et leur atelier), les crayons (des cèdres et la fabrique : une mine de charbon de bois). Rien ne s'y vend : la pâte à papier, les bols, les jouets, les crayons et du bois d'épicéa (le tan de sa tannerie) partent en camion à la papeterie ; chaque réserve a son drone.",
			"Avec le magasin de bricolage, encore à droite : le bois d'œuvre, avec ses employés (un bûcheron pour les pins, un porteur par réserve). Un achat : les pins et les cinq réserves du bricolage (pin, châtaignier, chêne, frêne, hêtre), remplies aux tas du parc à grumes ; tout part en camion à sa scierie et à ses outils, chaque réserve a son drone.",
			"Avec le magasin de meubles, tout à droite : les bois rares, avec leurs employés. Trois achats, l'un après l'autre : les tecks, les acajous et les ébéniers, chacun avec sa réserve des meubles (remplie au tas du parc à grumes) ; tout part en camion au magasin de meubles, avec le hêtre, le chêne, le frêne, le pin et le châtaignier des réserves du bricolage.",
			"Commandes des particuliers (parfois un gîte qui fait le plein : paniers de bûches, charbon, petit bois), du commissariat, de la prison et de l'hôpital (pour se chauffer). Les voleurs vident sa caisse ; la meule à charbon chauffe : il peut brûler (voir la caserne de pompiers).",
			"Points d'école : les bûcherons, la forêt, les machines (vitesse et rentabilité), la caisse, les gains et les commandes.",
		}
	case "fleuriste":
		return []string{
			"Le fleuriste fait tout sur place, en trois étages : en haut le jardin, au milieu la chambre froide, en bas l'atelier, puis la boutique (ses vitrines, sa caisse et sa caissière).",
			"Le jardin : douze fleurs (tulipes, jonquilles, marguerites, jacinthes, œillets, iris, pivoines, dahlias, lys, rosiers, jasmin et orchidées, ces dernières dans une serre chauffée). Les fleurs ne se vendent pas seules : les jardiniers les cueillent et les rangent dans la chambre froide, un casier par fleur.",
			"L'atelier : une table de composition par bouquet. Le fleuriste de la table va chercher ses fleurs dans les casiers, compose, puis pose le bouquet dans sa vitrine. Bouquets d'une seule fleur (tulipes, jonquilles, roses…), bouquets mélangés (printanier, d'été, romantique, de mariée) et compositions (centre de table, couronne de fleurs, orchidée en pot).",
			"Deux espaces, chacun avec ses employés (un par champ, un par table) : les jardiniers ne quittent pas le jardin, les fleuristes ne quittent pas l'atelier.",
			"Les fleurs de ma ferme ne servent qu'aux ruches : le fleuriste ne reçoit rien en camion, et rien de chez lui ne part au supermarché.",
			"Commandes des particuliers (parfois un mariage : un bouquet de mariée, des couronnes et des centres de table). Les voleurs vident sa caisse ; il ne peut pas brûler.",
			"Points d'école : les jardiniers, les champs, les tables (vitesse et rentabilité), la caisse, les gains et les commandes.",
		}
	case "japon":
		return []string{
			"Le restaurant japonais n'a ni entrée ni dessert, ni serveur ni commis. En haut, la cuisine : la réserve, le cuiseur à riz, les plans de travail des chefs. Le tapis roulant en fait le tour et plonge dans la salle en cinq comptoirs, bordés de tabourets (6 au départ, case « Tabouret +1 », 30 au plus).",
			"Quinze plats, un chef par plat (avec son plan de travail) : d'abord les sashimis et la brochette de poulet ; le cuiseur à riz ouvre les sushis ; puis la brochette de bœuf, le canard laqué, les makis et les nems. Chaque chef va chercher ses ingrédients à la réserve (le riz cuit : au cuiseur) et pose son plat sur le tapis : d'abord ce qu'attendent les clients assis, sinon deux de ses plats. Un plat qui a fait trois tours est jeté.",
			"Le cuiseur à riz et le distilleur à saké, branchés sur la palette de riz, travaillent tout le temps (le distilleur s'achète dès le début) ; le saké part tout seul sur le tapis. La théière (elle aussi s'achète dès le début), branchée sur la palette de thé, pose des tasses de thé vert sur le tapis : chaque client en boit une, en plus de ses plats et de son saké. Jamais plus d'un même plat (ni de saké) sur le tapis que de clients possibles. Les ingrédients arrivent en camion, par la route du nord : le riz, les avocats et le thé de la ferme exotique ; le saumon, le thon, les gambas et la nori du port ; le poulet, le magret, le steak et le jambon de la boucherie ; le fromage de la crèmerie ; les œufs, les carottes, la salade, le concombre et le miel de ma ferme.",
			"Un client prend autant de plats que le restaurant a d'étoiles (1 à 5). En entrant, il classe au hasard tous les plats proposés. Au comptoir, il attend les premiers de sa liste (au-dessus de sa tête) et prend celui qui passe : sa jauge de bonheur monte. S'il attend trop, il passe au suivant de sa liste : la jauge baisse. Il boit aussi un saké s'il en passe un. Moins de plats proposés que de plats à manger : il prend deux fois le même.",
			"Puis il paie à la caisse de la sortie : la caissière, ou toi derrière la caisse. Sans personne, il finit par partir fâché, sans payer. Sa jauge de bonheur fait monter ou baisser la réputation, qui fixe aussi le nombre de clients : 5 + 5 par étoile (30 au plus, sans dépasser les tabourets).",
			"Le restaurant japonais n'est ouvert que quand tu joues : en ton absence, il ne rapporte rien.",
			"Pas de commandes. Le restaurant peut brûler (le cuiseur, le distilleur, les grillades) et les voleurs vident sa caisse.",
			"Points d'école : au primaire, la marche et la cuisine des chefs, le tapis roulant, le cuiseur, le distilleur, la théière et la caisse ; au collège, la rentabilité des chefs et la patience des clients ; au lycée, les gains et l'assurance incendie.",
		}
	case "aqua":
		return []string{
			"Le centre aquatique a 13 zones, toutes achetables dès le départ : fosse de plongée, plongeoir, grand bassin, toboggan intérieur, parcours gonflable, petit bassin, sauna, hammam, jacuzzi, salon de massage, et dehors le toboggan extérieur, le bassin extérieur et les transats. Il faut d'abord une cabine de vestiaire (dans le hall) pour que quelqu'un entre.",
			"Chaque zone s'agrandit : voies du grand bassin (deux nageurs chacune, un dans chaque sens), cabines du sauna et du hammam, bassins du jacuzzi, cabines et masseurs, éléments gonflables, jeux d'eau, glissades, plongeoir plus haut (de 1 à 10 m), moniteurs de plongée, bassin extérieur, transats. Les bassins avec un maître nageur restent fermés sans lui.",
			"Les visiteurs (un tiers d'enfants) paient l'entrée à l'accueil (l'hôtesse, ou toi derrière le comptoir ; à côté d'elle, tu l'aides : deux fois plus vite). Son prix monte avec le nombre de zones ouvertes ; les enfants paient moitié.",
			"Chacun se change dans une cabine du vestiaire, pose ses affaires au casier, puis tire 10 activités parmi les zones ouvertes de son âge (le petit bassin pour les enfants ; sauna, hammam, jacuzzi, massage, grand bassin, plongeoir, plongée et transats pour les adultes ; le reste pour tous). Il va à la zone la plus proche qui a de la place, sinon attend là où il y a le moins de monde.",
			"Jamais plus de visiteurs que de places : la sécurité d'abord. Pas de marchandise, ni vol, ni incendie, ni réputation ; le centre aquatique ne rapporte rien en ton absence : il est figé, et tu retrouves tes baigneurs là où ils étaient.",
			"Une zone où il y a du monde peut tomber en panne : elle ferme jusqu'à sa réparation. Un réparateur (embauché dans le local du personnel, 5 au plus) part la réparer : 10 minutes, deux fois moins si tu te tiens à côté de lui. Sans réparateur, elle reste fermée.",
			"Des cars viennent parfois (un événement, comme une commande) : les élèves de l'école avec leurs professeurs, les pompiers, les policiers ou les surveillants de la prison, si tu as ce lieu. Vingt nageurs pour le grand bassin seul, qui passent devant les autres, ne comptent pas dans le maximum et paient l'entrée. Grand bassin fermé : pas de car.",
			"Points d'école : primaire pour les réparations et l'accueil ; lycée pour les gains.",
		}
	case "salon":
		return []string{
			"Le salon de coiffure a quatre zones, de gauche à droite : hommes, femmes, garçons et filles. Seule la zone des hommes est ouverte à l'achat du salon, et vide : les autres s'achètent, vides elles aussi. Les enfants viennent avec un parent qui les suit, debout.",
			"Chaque zone a jusqu'à 5 bacs à shampoing et 5 postes de coiffure (achetés un par un), une caisse et une salle d'attente. Ses coiffeurs font tout : caisse, shampoing, coupe et ménage ; on peut en embaucher un de plus que de bacs et de postes réunis, 5 au plus par zone.",
			"Au bac, le shampoing se fait en étapes de 30 secondes : mouiller, shampoing, rincer, démêler (cheveux longs, avec l'après-shampoing), rincer, masser (sérum). Une étape dont l'objet manque est sautée.",
			"Au poste, la coupe : une discussion, les gestes de la coupe (un à trois objets), une discussion, puis le poste doit être nettoyé avant le client suivant.",
			"Chaque client veut une coupe (sa bulle ; en rouge si elle n'est pas apprise) : on fait la plus proche parmi celles apprises. Réussie, la zone gagne une étoile ; ratée, elle en perd une. Les étoiles (0 à 5) décident du nombre de clients à la fois : 1, 2, 3, 5, 7 ou 10.",
			"Les étagères (deux rangées, entre les postes et les bacs) s'achètent une par une, dans l'ordre que tu veux : leur objet y apparaît tout seul, 6 au plus (plus vite avec les meilleurs fournisseurs, points du lycée). Avant un shampoing ou une coupe, le coiffeur passe prendre ce qu'il lui faut ; chaque action use ses objets.",
			"Réussite : 10 %, plus les objets utilisés (90 points en tout : 90 pour un seul objet, 45 chacun pour deux, 30 chacun pour trois). Un objet manque : son étape est sautée, et la chance baisse d'autant.",
			"Les formations, au-dessus de chaque zone : 10 coupes, apprises dans l'ordre que tu veux avec des points d'école (collège, lycée puis université). Leur prix est fixé à l'achat de chaque zone, d'après ce que ton école et ta bibliothèque te rapportent en une heure de jeu : la deuxième coupe vaut une heure de ces points, la dernière trois heures. La première est offerte avec la zone, mais son objet demande son étagère. Au-dessus de chaque case : les objets de la coupe.",
			"Le client paie à la caisse selon le niveau de sa coupe, réussie ou non (un shampoing seul rapporte un peu). S'il a eu la coupe voulue et qu'elle est réussie, il laisse un pourboire au poste, que toi seul peux ramasser. Les enfants paient moins mais donnent plus.",
			"Qui attend trop longtemps (sa barre de patience) repart sans rien payer, sans toucher aux étoiles.",
			"Le salon n'est ouvert que quand tu joues : en ton absence, il ne rapporte rien.",
			"Le robot de nettoyage (un par zone, sa base à droite des postes) nettoie les postes après chaque coupe : les coiffeurs de sa zone ne font plus du tout le ménage.",
			"Commandes, chacune son tour : la photo de classe (des élèves de l'école, chez les garçons et les filles) et le mariage (le marié et ses témoins chez les hommes, la mariée et ses demoiselles d'honneur chez les femmes). Leurs clients ont une bulle dorée ; chacun compte s'il a la coupe voulue, réussie. Ratée : une étoile de moins dans chaque zone (la photo de classe : la pénalité de l'école).",
			"Points d'école : primaire, zone par zone, pour la marche et les gestes des coiffeurs, les bacs, les postes et le robot ; collège pour les cadeaux des commandes ; lycée pour les fournisseurs, les pourboires et les ventes.",
		}
	case "patisserie":
		return []string{
			"La pâtisserie fait des tartes aux pommes, du riz au lait, des clafoutis, des gâteaux au chocolat, des tartes au citron meringuées, des donuts, des éclairs au café, des fraisiers et des cannelés (ses machines vont du dessert qui a le moins d'ingrédients à celui qui en a le plus).",
			"Elle reçoit les pommes, les cerises, les fraises, la farine de blé, le lait et les œufs de la ferme, le beurre de la crèmerie, le riz, la vanille, le chocolat, le café et le sucre de la ferme exotique, et le rhum du domaine.",
			"La tarte à la sapotille arrive avec le sapotillier de la ferme exotique.",
			"La tarte aux mûres arrive avec le mûrier de ma ferme.",
			"Tous ses produits partent au supermarché.",
			cmd,
		}
	case "pates":
		return []string{
			"La fabrique de pâtes moud le blé en semoule, puis la presse en pâtes : spaghetti, coquillettes, penne, macaronis, fusilli, farfalle, linguine, rigatoni, tagliatelles, lasagnes, raviolis et tortellinis.",
			"Rien n'est offert : même le moulin à semoule s'achète. Il attend le silo à blé de ma ferme, d'où un drone envoie le blé au quai du camion ; chaque mouture donne 8 semoules.",
			"Chaque presse a sa filière en bronze et fait une forme de pâtes avec la semoule. Les tagliatelles et les lasagnes demandent aussi les œufs de ma ferme ; les raviolis, des œufs et le steak haché de la boucherie ; les tortellinis, des œufs et le fromage de la crèmerie.",
			"Un pastier par machine. Points d'école : les meuniers pour le moulin, les mécaniciens pour les presses.",
			"La semoule et toutes les pâtes se vendent à la boutique et partent au supermarché (espace « Pâtes »).",
			cmd,
		}
	case "sauciere":
		return []string{
			"La Saucière fait du vinaigre, de la moutarde et douze sauces : moutarde au miel, mayonnaise, vinaigrette, ketchup, sauce tomate, pesto, sauce au poivre, hollandaise, béarnaise, tartare, barbecue et cocktail.",
			"Derrière le bâtiment, de l'autre côté de la route des camions, pousse le champ de moutarde. La vinaigrerie fait le vinaigre avec le vin blanc du domaine (4 vinaigres par bouteille) ; le moulin à moutarde broie les graines du champ avec du vinaigre.",
			"Les ingrédients arrivent en camion : œufs, tomates et miel de ma ferme ; huiles de tournesol et d'olive de l'huilerie ; beurre et crème de la crèmerie ; sucre, poivre et citrons de la ferme exotique ; basilic, ciboulette et estragon de l'herboristerie ; vin blanc et whisky du domaine.",
			"Certaines sauces en utilisent d'autres : la mayonnaise et le ketchup servent aussi aux sauces tartare, barbecue et cocktail.",
			"Un saucier par machine et un pour le champ. Points d'école : les agronomes pour le champ, les sauciers pour les machines.",
			"Le vinaigre et toutes les sauces se vendent à la boutique et partent au supermarché (espace « Sauces »).",
			cmd,
		}
	case "commissariat":
		return []string{
			"Le commissariat protège la ville des voleurs. Il est offert avec le supermarché, mais rien n'y fonctionne sans le commissaire : il coûte 10 points d'université (sa case est dans son bureau).",
			"La première voiture de police est offerte avec le commissaire ; les suivantes s'achètent au parking (la 2e coûte le prix du 4e lieu de la carte, la 3e celui du 8e, la 4e celui du 12e…). Une nouvelle voiture arrive tous les quatre lieux de la rangée du haut.",
			"Chaque voiture a besoin de son lieutenant, formé avec des points du collège sur la case sous la voiture (10, puis 50, puis 250…).",
			"La case « Patrouilles » du parking (ou un clic sur le parking) ouvre le menu des voitures : une voiture qui patrouille dans un lieu le protège, les voleurs n'y viennent plus. On l'y voit passer de temps en temps.",
			"Des mécaniciens (points du primaire : 100 fois les points de son lieutenant) permettent à une voiture de protéger un deuxième lieu.",
			"Commandes du commissariat, selon les rangs : à la boulangerie (brioche du commissaire, pains au chocolat des capitaines, croissants des lieutenants, baguettes des voleurs en garde à vue), à la pâtisserie (fraisier, tartes au citron meringuées, donuts), à la ferme exotique (un café moulu par policier) et à la crêperie (deux crêpes nature par policier, une par voleur en garde à vue). Livrée : les policiers coûtent 2 fois moins de points d'école ; ratée : 2 fois plus.",
			"À gauche du bâtiment, les bureaux des capitaines : chacun coûte le prix d'un lieu de la carte (le 3e, puis le 6e, le 7e, le 10e…). Le capitaine se forme sur la case de son bureau, avec des points du lycée (50, puis 100, 200, 400… : deux fois plus à chaque bureau).",
			"La case « Vidéosurveillance » du hall ouvre le menu des capitaines : chacun surveille un lieu. Quand des voleurs y attaquent, il a une chance de les repérer (1 %, puis +1 % tous les 10 points du primaire placés dans son bureau) : ils volent quand même, mais sont arrêtés en partant.",
			"Les voleurs arrêtés vont en garde à vue (à droite du bâtiment ; un par cellule, 10 cellules au plus) pendant 30 minutes de jeu : pendant ce temps, ils n'attaquent plus. Sans cellule libre, ils restent libres. Un par un, chacun passe dans le bureau du commissaire pour son interrogatoire (environ 2 minutes, aller et retour compris), puis revient dans sa cellule.",
		}
	case "musee":
		return []string{
			"Le musée est offert dès le départ, comme la ferme et l'école ; il n'y a rien à y acheter. Tes badges y sont exposés, une vitrine par lieu (et une pour Clairbourg) : chaque badge gagné y devient une médaille ; un badge qui manque, un socle vide. Des visiteurs viennent les admirer.",
			"Chaque badge fait monter les gains de son lieu de 2 %. Une vitrine complète (tous les badges du lieu) double ce bonus : la vitrine de la boulangerie, complète, rapporte +28 %. Le bonus compte aussi quand le jeu est fermé.",
			"Les badges des lieux qui ne gagnent rien (l'école, la bibliothèque, la police, la prison, les pompiers, l'hôpital, la ferme d'élevage, l'huilerie, le musée), ceux de la mairie (le veilleur, les objets du personnage) et ceux de Clairbourg font monter les gains de toute la ville : +0,5 % chacun, doublé aussi pour une vitrine complète.",
			"Arrête-toi devant une vitrine pour voir ses badges et comment les gagner ; la case du guichet, dans le hall, montre tous les badges. De partout, la touche B ouvre la page des badges, et la touche U t'emmène au musée.",
		}
	case "biblio":
		return []string{
			"La bibliothèque s'ouvre (offerte) avec ton premier point d'université. Rien n'y fonctionne sans son directeur : 20 points d'université (sa case est dans son bureau, en haut à gauche). Comme les autres lieux du bas, elle ne tourne que pendant que tu joues.",
			"Achète des tables d'écriture (un livre en cours par table) et les étagères (une par genre : il faut l'étagère d'un genre pour en écrire, et les livres finis s'y rangent). Au guichet (la case du hall, ou la touche L de partout), choisis le genre du livre de chaque table ; un livre fini, le suivant du même genre commence tout de suite.",
			"Le directeur écrit seul au temps de base (contes 4 h, romans 8 h, sciences 16 h, histoire 32 h), mais à une seule table : la première qui n'a pas d'auteur ; aux autres tables sans auteur, le livre attend. Les auteurs et autrices (points d'université : 10, puis 20, 30… ; 20 au plus) s'assoient 5 par table : chacun divise par deux le temps du livre de sa table (5 auteurs : 32 fois plus vite).",
			"Au guichet, échange les livres rangés contre des points d'école : un conte vaut 1 000 points du primaire, un roman 500 du collège, un livre de sciences 200 du lycée, un livre d'histoire 100 de l'université. Tu peux garder des livres pour plus tard.",
		}
	case "caserne":
		return []string{
			"La caserne s'ouvre (offerte) avec la boulangerie, en même temps que les incendies. Rien n'y fonctionne sans le commandant : 50 points d'université (sa case est dans son bureau). Comme le commissariat, elle ne tourne que pendant que tu joues.",
			"Un lieu qui a des zones chaudes (fours, plaques de cuisson) peut prendre feu : la boulangerie, la pâtisserie, la crêperie, la boucherie (rôtisserie, foie gras, jambons, pâtés) et le domaine (distilleries, alambic). Plus il en a, plus le risque est grand.",
			"Un incendie dure 10 secondes par zone chaude, 1 minute au moins : tout le monde fuit, toi aussi. À la fin, tout ce que les pompiers n'ont pas sauvé est détruit : machines, tables, stocks, drones, employés. Le lieu revient à son point de départ (il reste à toi, ses points d'école aussi).",
			"La prévention (à gauche) : des bureaux, leurs chargés de prévention (points du lycée). Chacun rapporte 1 point de prévention incendie (PPI) toutes les 2 heures, plus vite avec des points d'université placés sur la caserne. La case « Prévention » du hall répartit les PPI : chaque lieu part de 100 % de risque, −1 % par PPI, 10 % au moins (90 PPI).",
			"Commandes de la caserne, selon les rangs (commandant, chargés de prévention, conducteurs des camions) : à la boulangerie (brioche, pains au chocolat, croissants), à la crèmerie (fromage de brebis, fromages de chèvre, yaourts), à la pâtisserie (fraisier, tartes au citron meringuées, gâteaux au chocolat) et à la crêperie (deux crêpes nature par pompier). Livrée : les PPI arrivent 2 fois plus vite ; ratée : 2 fois moins vite.",
			"L'assurance incendie (points du lycée, dans chaque lieu qui peut brûler) : racheter ce qui a brûlé coûte 1 % de moins par point, jusqu'à −90 %. Elle compte même si tu places les points après l'incendie.",
			"L'action (à droite) : jusqu'à 5 camions, chacun avec son pompier (points du collège). Pendant un incendie, chaque camion sauve 1 élément (+1 tous les 1 000 points du primaire, case « Camions » du hall) : la caissière, puis les employés, puis le reste du plus cher au moins cher, améliorations comprises : machines, les drones de chaque étal, la vitrine, l'entrepôt (sauvés, ils gardent tous leurs niveaux).",
		}
	case "hopital":
		return []string{
			"L'hôpital s'ouvre (offert) avec le parc d'attractions : la ville est devenue grande, et une grande ville a des problèmes de santé. Rien n'y fonctionne sans son directeur : 100 points d'université (sa case est dans la direction, en bas à gauche). Il ne tourne que pendant que tu joues.",
			"Les épidémies : dès le parc d'attractions, une épidémie peut se déclarer dans chaque lieu (sauf la mine, où personne ne travaille, et le centre aquatique, le petit miracle de la ville). Son risque : les personnes présentes dans le lieu (employés et clients) × le facteur épidémiologique ÷ 10. Le lieu ferme alors 5 minutes : tout le monde rentre chez soi.",
			"Le facteur épidémiologique (affiché devant l'hôpital et sur la carte) : au départ, le nombre de lieux ouverts en haut de la carte ; +1 à chaque nouveau lieu ; −0,1 à chaque patient qui sort guéri ; jamais moins de 0,1. Un patient qui n'est pas guéri ne change rien.",
			"Les patients arrivent en ambulance : autant par heure que la ville a d'employés, tant qu'il reste une chaise dans la salle d'attente (20). Les infirmiers (points du lycée, 10 au plus) les interrogent : un besoin apparaît (dent, main, pied, œil, estomac, poumon, foie, grossesse, cœur, cerveau, ventre, reins, intestin, tumeur). Sans infirmier, ou si son médecin n'est pas là, le patient repart au bout de 5 minutes.",
			"En haut, les bureaux des spécialistes, un par besoin (de plus en plus chers), puis leur médecin (100 points d'université). Seul, le médecin n'a que 10 % de chances de guérir son patient. Chacune de ses demandes remplie en ajoute : 90 % partagés entre ses demandes (le dentiste en a 3 : 30 % chacune ; le cardiologue 7 : un peu moins de 13 % chacune). Tout rempli, c'est 100 %.",
			"Les demandes : des examens (radio, échographie, scanner, IRM, prise de sang, chirurgie, accouchement, radiothérapie), des médicaments, et pour une tumeur une chimiothérapie : un infirmier apporte la poche (le 10e médicament de la pharmacie) au lit du patient, et elle coule une minute. Une demande impossible est ratée : pas de salle, pas d'employé, ou plus de boîte dans la réserve.",
			"Les salles coûtent très cher (de plus en plus : on peut en avoir plusieurs de chaque sorte, pour soigner plusieurs patients à la fois), puis leur employé : manipulateurs et préleveurs (points du lycée), chirurgiens, anesthésistes (un par bloc : sans lui, pas d'opération) et gynécologues (points d'université). La prise de sang a besoin de son laborantin (points du lycée) : 40 secondes d'analyse par patient. Les points du primaire accélèrent la radio, l'échographie, le scanner et l'IRM.",
			"Les médicaments viennent de la pharmacie : elle livre la réserve de l'hôpital (10 boîtes de chaque), puisés dans ses armoires, et l'hôpital les lui paie comme une vente. Elle doit suivre le rythme de ses clients et de l'hôpital ! Les infirmiers apportent les boîtes au médecin.",
			"Le ménage (points du collège, 10 au plus) nettoie chaque salle après son patient en quelques secondes ; sans lui, c'est l'employé de la salle, 5 fois plus lentement, et la salle attend. Entre deux salles, il retourne s'asseoir dans la sienne, autour de sa machine à café. Les infirmiers et le personnel des salles sans patient vont, au bout de 20 secondes, en salle de pause ; les médecins dans la leur, à côté de leurs bureaux. Un patient qui arrive les rappelle : l'examen commence quand ils sont revenus.",
			"Les chambres (en haut, par le passage entre la pause des médecins et la radio ; 50 au plus, à acheter une par une, les 10 premières à petit prix) : quand le médecin a demandé des examens et qu'au moins un est possible, le patient quitte sa chaise pour une chambre. Il y attend qu'un de ses examens se libère, y va, revient, et ainsi de suite ; puis il retourne voir son médecin et repart. Sa chaise se libère : d'autres patients peuvent arriver. Sans chambre libre, il reste sur sa chaise (et moins de patients arrivent). Le ménage nettoie la chambre après lui.",
			"Les repas : un patient qui va attendre longtemps dans sa chambre reçoit un plateau repas. Un infirmier libre le prend au chariot du poste de soins et le lui apporte ; le ménage remporte le plateau vide. Ça ne coûte ni ne rapporte rien.",
			"Commandes de l'hôpital (directeur, médecins, personnel, patients) : à la boulangerie, à la crèmerie, à la pâtisserie, à la crêperie, à la pizzeria et à la pharmacie (la trousse de secours du personnel). Livrée : les médecins guérissent 2 fois plus souvent pendant 5 minutes ; ratée : 2 fois moins.",
		}
	case "prison":
		return []string{
			"La prison s'ouvre (offerte) dès qu'un premier groupe de voleurs est mis en garde à vue. Rien n'y fonctionne sans son directeur : 100 points d'université. Comme le commissariat, elle ne tourne que pendant que tu joues.",
			"Commandes de la prison (détenus, personnel, directeur) : à la boulangerie (baguettes, croissants, pain au chocolat), à la crèmerie (yaourts, fromages de vache, fromage de brebis), à la crêperie (deux crêpes nature par employé, une par détenu) ; avec la cantine, à la boucherie (steaks hachés, rôtis de bœuf, foie gras) et à la ferme (pommes de terre, salades, fraises). Livrée : chaque besoin rempli retire 2 fois plus de points de récidive ; ratée : 2 fois moins.",
			"Un fourgon (au garage, sous la route ; 5 au plus) va chercher un voleur en garde à vue dès qu'une cellule est libre, seulement s'il a été interrogé par le commissaire : 1 minute à l'aller, 1 minute au retour.",
			"Un prisonnier par cellule (20 au plus). Un surveillant (points du lycée) garde deux cellules : pas de cellule sans son surveillant.",
			"Un prisonnier reste 1 h 30 et arrive avec 100 points de récidive. Aux minutes 10, 20… 80, il essaie de remplir un de ses besoins, du plus rare au plus facile : la psy, l'assistant social, sa famille, le travail, le sport, se laver, manger, dormir (sa cellule).",
			"S'il y a une place, il y va 5 minutes et perd autant de points que le niveau de la pièce ; sinon, il en gagne 10 et va se promener dans la cour en attendant, sans perdre ce besoin : il le retentera 10 minutes plus tard (la psy occupée, il y retournera). À sa sortie, un tirage de 1 à 100 : au-dessus de ses points, il est réinséré et la ville compte un voleur de moins pour toujours ; sinon, il retourne voler.",
			"La case « Améliorations » du grand couloir ouvre le menu des niveaux (10 au plus) : chaque cellule et chaque cabine (primaire), la cantine et la salle de sport (collège), chaque salle des familles et la salle de travail (lycée). La psy et l'assistant social (200 points d'université chacun) comptent au niveau 10.",
		}
	case "herbo":
		return []string{
			"L'herboristerie vend ses herbes et ses remèdes : une boutique avec une caisse et sa caissière, les champs derrière. Quatre espaces, chacun avec ses ouvriers : aromates, tisanes, huiles essentielles et soins.",
			"Aromates (vendus frais) : basilic (offert avec la boutique), menthe, ciboulette, estragon, thym et laurier.",
			"Tisanes : la verveine, la citronnelle, la passiflore et la camomille ne se vendent pas ; elles partent au séchoir et aux mélangeurs (tisane de verveine, verveine-citronnelle, « Nuit calme », camomille au miel). Le miel n'est pas fait ici : le camion de ma ferme l'apporte par la route du nord, sur sa palette.",
			"Huiles essentielles : les alambics distillent la lavande, l'eucalyptus et le romarin ; l'ensacheuse met la lavande en sachets. Sous le grand champ de lavande, les crèmes de nuit (lavande et huile d'argan) attendent la presse à argan des soins.",
			"Soins : la presse fait l'huile d'argan (trois flacons par noix), qui sert au savon, aux crèmes de nuit (avec la lavande), aux crèmes au souci et aux baumes à l'arnica. L'atelier des coffrets réunit une crème de nuit, un savon et une huile essentielle de lavande.",
			"Ses produits se vendent sur place (pas au supermarché). Certains partent aussi en camion : le basilic à la pizzeria et au restaurant italien, la menthe chez le glacier et au Palais des Douceurs (avec l'eucalyptus), l'huile essentielle de lavande à la parfumerie, le thym, la camomille (dans sa réserve), les huiles de lavande et d'eucalyptus, le savon, la crème au souci et le baume à l'arnica à la clinique vétérinaire, la passiflore et la verveine à la pharmacie : leurs deux réserves, près de la palette du miel, se remplissent dès que ces plantes sont achetées, et les drones les portent au quai de la pharmacie une fois la pharmacie achetée.",
			"Les alambics chauffent : l'herboristerie peut prendre feu (voir la caserne de pompiers).",
			cmd,
		}
	case "huilerie":
		return []string{
			"L'huilerie ne reçoit pas de clients et ne prend pas de commandes : tout part en camion.",
			"Six cultures, chacune dans son espace avec ses ouvriers : tournesol, colza et lin (des champs), oliviers, noisetiers et noyers (trois colonnes d'arbres chacun).",
			"Sous chaque culture, sa presse (le moulin pour les olives) fait l'huile ; les graines ne se vendent pas.",
			"Les six huiles partent au supermarché (espace « Huiles »), les olives au rayon Fruits, les noisettes et les noix à l'Épicerie. L'huile d'olive ira aussi à la future pizzeria.",
			"Rien n'est offert : même le premier champ s'achète.",
			"Au bord de la route, un quai par lieu qui s'y fournit : le supermarché, la pizzeria, le Palais des Douceurs, la crèmerie, la teinturerie, la parfumerie, le restaurant de la mer, le bricolage et le magasin de meubles (l'huile de lin qui vernit ses meubles).",
		}
	case "parc":
		return []string{
			"Le parc d'attractions ne consomme rien et ne livre rien : les visiteurs paient l'entrée (plus chère à chaque nouvelle attraction) et viennent pour les attractions, qui grandissent avec leur taille.",
			"Un employé (ou toi) fait monter et descendre les visiteurs ; l'attente fait baisser leur bonheur.",
			"Les stands (ballons, glaces, pop-corn…) n'ont besoin de personne : les visiteurs heureux qui passent devant y dépensent un peu.",
			"Il passe des commandes pour les stands qu'il a : à la ferme (maïs, pour le pop-corn), à la ferme exotique (sucre en poudre, pour la barbe à papa), au glacier (glaces, pour le marchand de glaces) et à la crêperie (crêpes nature, pour le stand de crêpes) : livrées, ses gains sont multipliés ; ratées, ils sont divisés par deux pendant 5 minutes.",
			"Au parc, tu roules en trottinette.",
			"Le parc n'est ouvert que quand tu joues : en ton absence, il ne rapporte rien, et ses visiteurs reprennent leur visite à ton retour.",
		}
	}
	return []string{placeDesc(id)}
}

// schoolPointUses (21/12, demande d'une nouvelle testeuse : « on ne sait pas à quoi vont servir les points ») :
// l'onglet de chaque niveau dans le « ? » de l'école, avec les usages de ses points, même ceux des lieux pas encore
// achetés. À COMPLÉTER à chaque nouveau lieu qui utilise des points (PointKinds, ou un achat payé en points).
func schoolPointUses(level int) []string {
	// (21/12, demande : une ligne par lieu ; à l'université, le prix en points de chaque embauche)
	switch level {
	case 0:
		return []string{
			"Les points Ouvrier (primaire) améliorent le travail, dans presque tous les lieux :",
			"• Partout : entraînement des employés (vitesse de marche, mains expertes, charge portée), caisses, drones, camions.",
			"• Ateliers (boulangerie, crèmerie, glacier, pâtisserie, huilerie, Palais…) : machines plus rapides, rentabilité (des fabrications gratuites).",
			"• Fermes : champs, serre, vergers et arbres poussent plus vite ; soigneurs plus rapides, sélection génétique.",
			"• Supermarché : caddies, tapis roulants.",
			"• Crêperie, pizzeria, restaurant japonais : commis, serveurs, chefs, four, scooters, cuiseur à riz, théière.",
			"• Restaurant de la mer : commis, serveurs, chefs des entrées, chefs des plats.",
			"• Grand Restaurant : commis, serveurs, chefs des entrées, des plats et des desserts.",
			"• Sylviculteur : la forêt pousse plus vite ; machines de l'atelier (vitesse, rentabilité).",
			"• Papeterie : la tannerie et les machines de l'atelier (vitesse, rentabilité).",
			"• Bricolage : la forge, les outils, les finitions et la scierie (vitesse, rentabilité) ; à la mine, son train (vitesse, wagons).",
			"• Magasin de meubles : les établis (vitesse, rentabilité), les livraisons (vitesse des camions, charge).",
			"• Port : bateaux, dragues, râteau à sel.",
			"• Mine : foreuses, wagonnets, trains, fonderies, laverie.",
			"• Pharmacie : laborantins.",
			"• Parc d'attractions : embarquement, trottinettes.",
			"• Salon de coiffure : gestes, robots, bacs, postes.",
			"• Zoo : soigneurs, faim apaisée.",
			"• Centre aquatique : réparations, accueil.",
			"• Hôpital : imagerie.",
			"• Commissariat : voitures en double, vidéosurveillance.",
			"• Caserne : camions de pompiers.",
			"• Prison : cellules, cabines.",
		}
	case 1:
		return []string{
			"Les points Marketing (collège) font venir les clients et les rendent heureux :",
			"• Partout : clients fidèles (ils reviennent plus vite), panier moyen (ils achètent davantage), réclame (plus de cadeaux, plus de clients).",
			"• Crêperie, pizzeria, restaurant de la mer, Grand Restaurant, parc d'attractions : bonheur des clients.",
			"• Restaurant japonais : patience des clients, rentabilité des chefs.",
			"• Pharmacie : patience des patients, explorateurs (embauche et vitesse).",
			"• Bijouterie : bijoutiers plus rapides.",
			"• Salon de coiffure : les premières formations de coupes.",
			"• Hôpital : ménage.",
			"• Commissariat : lieutenants.",
			"• Prison : cantine, salle de sport.",
		}
	case 2:
		return []string{
			"Les points Comptable (lycée) font gagner plus d'argent :",
			"• Partout : comptables (chaque vente rapporte davantage), logistique (plus de temps pour les commandes), assurance incendie.",
			"• Crêperie, pizzeria, restaurant de la mer, Grand Restaurant : pourboires.",
			"• Salon de coiffure : pourboires, meilleurs fournisseurs, formations de coupes.",
			"• Bijouterie : vendeurs.",
			"• Mine : vente à la ville.",
			"• Hôpital : infirmiers, laborantins, manipulateurs (radio, scanner, échographie, radiothérapie).",
			"• Commissariat : capitaines.",
			"• Prison : salles des familles, salle de travail.",
		}
	}
	return []string{
		"Les points Formation (université), les plus rares, servent aux métiers les plus qualifiés :",
		"• École : formation plus rapide de toutes les classes, pédagogie (moins d'échecs) ; chaque point placé compte.",
		"• Pharmacie : pharmacien 10 points, pharmacienne 20 points ; laborantins de 10 à 90 points.",
		"• Salon de coiffure : les dernières formations de coupes (leur prix est fixé à l'achat de chaque zone).",
		"• Zoo : vétérinaires, enclos par enclos ; chaque point placé compte.",
		"• Commissariat : commissaire 10 points (sans lui, le commissariat ne fonctionne pas).",
		"• Caserne : commandant 50 points (sans lui, la caserne ne fonctionne pas) ; chargés de prévention, chaque point placé compte.",
		"• Prison : directeur 100 points (sans lui, la prison ne fonctionne pas) ; psychologue 200 points ; assistant social 200 points.",
		"• Hôpital : directeur 100 points (sans lui, l'hôpital ne fonctionne pas) ; chaque médecin spécialiste, chirurgien, gynécologue ou anesthésiste 100 points.",
		"• Bibliothèque (offerte avec ton premier point d'université) : directeur 20 points (sans lui, la bibliothèque ne fonctionne pas) ; auteurs et autrices 10, puis 20, 30… points (20 au plus). Ses livres rapportent ensuite des points d'école au guichet.",
	}
}
