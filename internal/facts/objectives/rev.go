package objectives

// rev.go — LA REVISION DE LA SORTIE DES OBJECTIFS, ET SA CHRONIQUE.
//
// # POURQUOI ELLE NAIT
//
// Jusqu au lot J3.3 (2026-09-26, PLAN_SUITE_AUDIT_DECODEUR_FILM_2026-09-25, decision DU-2 (c)) une
// seule revision datait tout l arbre `facts/` : `facts.Rev`, celle que chaque ligne de kill porte
// en base. Une correction de ce paquet — le statborg, les actions d objectif, les manches, le
// drapeau — la faisait monter, donc rouvrait le backlog killsource pour une sortie que
// `killsource` ne produit pas (il n importe pas ce paquet ; mesure de l audit du 2026-09-24).
// Il y a desormais UNE REVISION PAR CONSOMMATEUR DE FAITS : [killsource.Rev] pour le kill-feed,
// celle-ci pour les objectifs.
//
// # CE QU ELLE DATE, ET CE QU UNE MONTEE COMMANDE
//
// Les calques du document qui sortent de ce paquet (`identity`, `objectives`, `scoreTimeline`, le
// drapeau, la couronne, le crane, l armement de la bombe — table `couchesDesCalques` de
// `film/replay/layers.go`) et les faits persistes, dont l en-tete la porte. Une montee les rend
// PERIMES : le verdict de recuisson dit `redecoder`, et les faits sont refuses a la relecture. Elle
// n ouvre AUCUN backlog killsource — c est tout l objet de sa naissance.
//
// # CE QUE L EMPREINTE HACHE
//
// La fermeture des imports de production du paquet (lot J3.2), figee par
// `testdata/objectives_perimetre.golden`, et la VALEUR de `source.Rev`, la seule couche revisee
// qu il importe. Ce fichier est EXCLU : il DECRIT la couche.
//
// # LA FORME, ET LA CHRONIQUE
//
// `objectives-AAAA-MM-JJ[.N]`, `N >= 2` ; le premier rang du jour s ecrit sans suffixe.
//
// ENTREE `objectives-2026-09-26` (2026-09-26, lot J3.3) : NAISSANCE DE LA REVISION DES OBJECTIFS.
// AUCUNE SORTIE NE CHANGE : ce rang pose la constante, son golden et son gate. Les calques qu elle
// date portaient jusqu ici la valeur de `facts.Rev` (`killsource-2026-09-24`) dans `layers` : ils
// portent desormais la sienne, et c est ce que la montee de schema du meme lot publie.
//
// ENTREE `objectives-2026-09-27` (2026-09-27, lot J8.5 du plan de suite d audit, constat FO-3) :
// LE PONT PAR INSTANTS DE MORT DEROULE LA SERIE PUBLIEE DU COMPTEUR DE MORTS. `deathProgressions`
// et sa version par manche appliquaient leurs propres gardes (slot de joueur, valeur dans
// [0, 1000]) ; ils deroulent desormais `SeriesTotal` / `SeriesByRound` de `DeathsComponent` — la
// manche confrontee au temps, les manches fantomes ecartees, la plus longue sous-suite non
// decroissante, la borne par pas. LA SORTIE CHANGE : l identite statborg par instants de mort
// (donc `identity.statborgSlots`, les calques d objectif, `scoreTimeline.players`) cesse de se
// taire sur un slot qu une emission aberrante noyait, et le pont PLAT d un film multi-manche (hors
// production : outils `statnames-sweep`, `zone-attribution`) voit toutes ses manches. Les faits
// persistes de la couche deviennent `redecoder` ; aucun backlog killsource ne s ouvre. Le MEME
// rang porte le lot J8.6 (constat FO-4), neutre : les deux gardes `len(kept) == 0` de
// `cumulateRounds` et de `SeriesByRound`, inatteignables, sont retirees.
//
// COMPLEMENT DU 2026-09-27 (lot J10.1, REVISION CONSTANTE : serie nee sur cette branche, jamais
// publiee) : le tri du pied de film (`scanTh10Events`) devient TOTAL (instant, puis position du
// XUID dans le chunk, DT-9). Deux evenements th=10 de la meme milliseconde ordonnent les actions
// publiees (numero `Seq` dense) et `captureScorer` garde le premier du plus grand instant : leur
// rang tenait au tri. Ecrit sur J10 sous `objectives-2026-09-26`, il rejoint ce rang a la fusion
// de J10 dans la branche de suite d audit (J8 l avait deja monte) ; golden regenere a revision
// constante. A la meme fusion, le tri de `roundStartsOfCompte` (ne de J8) s ecrit en `cmp.Or` :
// son comparateur etait deja total, aucune sortie ne change.
//
// COMPLEMENT DU 2026-09-28 (lot J8.7-bis, REVISION CONSTANTE) : les deux replis qui se declenchent a
// la LECTURE (`repli_emission_hors_domaine_jetee`, `repli_instant_sur_la_premiere_manche`) se notent
// dans un enregistreur par document ([ReplisALaConsultation]) passe aux lectures publiques ; le filtre
// des deux marches des series devient une fonction ([emissionHorsDomaine]). Aucune serie, aucune
// identite, aucune action ne change (`replay-equiv` sur les 20 films de reference : seul
// `coverage.fallbacks` bouge, et il est publie par `replay`) ; golden regenere a revision constante.
//
// COMPLEMENT DU 2026-09-28 (lot R1 du plan de suite d audit, constat C1 du rapport G-corpus J11,
// REVISION CONSTANTE : rang ne sur cette branche, jamais publie) : LE SIEGE RECYCLE PORTE UN LIEN PAR
// OCCUPATION (slotidentity_occupations.go). Un slot statborg dont les compteurs de base retombent a
// zero puis reprennent (un joueur part, un autre prend son siege) est decoupe en occupations, chacune
// nommee par les instants de mort de SON segment (meme regle que le pont plat) ou, pour la derniere,
// par le triplet de son segment ; une occupation que rien ne prouve reste vide et le pont s y
// abstient. LA SORTIE CHANGE, sur les seuls films a siege recycle (68 changements de siege sur 128
// films du parc) : `RoundIdentity.At` rend l occupant de l INSTANT — donc les actions d objectif et
// les portages de drapeau —, `identity.statborgSlots` publie une ligne bornee par occupation (non
// resolue quand elle n est pas nommee). `AtRound` et la courbe de score ne bougent pas, sauf
// qu aucune completion de manche entiere (triplet, elimination, residu) ne donne plus un occupant de
// siege recycle a un second slot. Mesure : 7 temoins objectifs + 11de8353 + 4f77afc1, seuls les films
// a siege recycle bougent, et seulement sur ces deux sorties. `bcb6d393` : le frag de 70 706 ms revient a son auteur (2701236422544437) au lieu du
// remplacant arrive 2 min 30 plus tard.
//
// COMPLEMENT DU 2026-10-02 (retrait des replis nuls, decision DU-7, REVISION CONSTANTE) : deux replis
// a compte NUL sur le parc sortent de la couche (1 227
// artefacts de la vague J11.4). `repli_instant_sur_la_premiere_manche` : un instant anterieur a toute
// manche connue n est plus range dans la premiere — [RoundIdentity.RoundAt] rend faux et
// [RoundIdentity.At] ne nomme personne ; `repli_mort_sans_xuid_ignoree` : la mort sans xuid reste hors
// du fil, son compte disparait. Les deux champs de [ComptesDesReplis] et la note d instant de
// [ReplisALaConsultation] partent avec eux. LA SORTIE NE CHANGE SUR AUCUN FILM DU PARC (les deux
// conditions y comptent zero) : les faits persistes et les calques dates `objectives-2026-09-27`
// restent frais, aucune recuisson. Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-03 (lot 2.6 de la representation intermediaire, REVISION CONSTANTE) : LA
// LECTURE DU STATBORG, DU PIED DE FILM ET DES RAFALES DE CAPTURE DESCEND DANS LA GRAMMAIRE
// (`grammar/signaux`, ADR 0037 : D-2 amende). Ce paquet ne lit plus d octet : ses points d entree
// passent le film a la grammaire et portent ce qu elle rend (enregistrements, comptes des deux
// replis du statborg, constats). LE PERIMETRE CHANGE DE FORME : la couche entre desormais `grammar`
// par sa VALEUR (`amont grammar`), et une montee de `grammar.Rev` demande la decision de ce gate —
// golden regenere a revision constante quand la lecture des signaux ne change pas, montee sinon.
// AUCUNE SORTIE NE CHANGE (`replay-equiv` sur les 20 films de reference, faits et killsource
// identiques a l octet) ; golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-04 (vague 2 de la campagne de grammaire apres sa revue adverse : lots LU et
// LT, REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-03.5` (la chaine de tete d une
// liste d evenements refuse un masque ou un ordre que l ecrivain n ecrit pas ; largeur de la
// signature du localisateur derivee du cadre). `grammar/signaux` ne change pas, et l etape
// `objectives` de `replay-equiv` est IDENTIQUE sur les 20 films de reference (binaire de `6fa631df0`
// contre binaire de la tete) : la lecture des signaux ne change pas. Golden regenere a revision
// constante. Mesures : `campagne_grammaire_2026-10-01/vague2_tsv/revue/`.
//
// COMPLEMENT DU 2026-10-05 (lot VA de la campagne de grammaire, etape V1 : la vue A lue message par
// message par une seule lecture ; REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-06`.
// `grammar/signaux` ne change pas, et l etape `objectives` de `replay-equiv` est IDENTIQUE sur les 20
// films de reference (binaire de `87cdfa761` contre binaire du lot ; seule l etape `artifact`
// diverge, par sa chaine de revision). Golden regenere a revision constante. Mesures :
// `campagne_grammaire_2026-10-01/LOT_VA_V1.md`.
//
// COMPLEMENT DU 2026-10-06 (lot VA de la campagne de grammaire, etapes V2 et V3 : la fin de la vue A
// fixe le debut de la vue B, la variante de partie du film decide les genres 85 et 116 ; fusion de
// `feat/v75` a `fed1efed2` et corrections de la revue ; REVISION CONSTANTE) : `grammar.Rev` monte a
// `grammar-2026-10-06.4` (les rangs `.2` a `.4` que le lot portait sur sa seule branche, jamais
// fusionnes, y sont reunis). `grammar/signaux` ne change pas, et l etape `objectives` de
// `replay-equiv` est IDENTIQUE sur les 20 films de reference (binaire de `fed1efed2` contre binaire du
// lot). Golden regenere a revision constante. Mesures : `campagne_grammaire_2026-10-01/LOT_VA_V2.md`,
// `LOT_VA_V3.md` (§15).
//
// COMPLEMENT DU 2026-10-07 (branche `feat/zones-etat-initial`, REVISION CONSTANTE) : `grammar.Rev`
// monte a `grammar-2026-10-06.6` (voie image-cle de `grammar.ScanManagedProperties`, ti=13).
// `grammar/signaux` ne change pas et n appelle pas ce balayage : la lecture des signaux ne change
// pas. Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-07 (branche `feat/zones-proprietaire`, REVISION CONSTANTE) : `grammar.Rev`
// monte a `grammar-2026-10-07` (nom `i0` des proprietes ti=13 lu aux images-cles).
// `grammar/signaux` ne change pas et n appelle pas ce balayage : la lecture des signaux ne change
// pas. Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-07 (lot 2.7.c4 de la representation intermediaire, REVISION CONSTANTE) :
// `grammar.Rev` monte a `grammar-2026-10-07.2` (la vue A lit le message de kill sans sa queue ; la
// recherche des kill-events de killsource descend dans la grammaire en rattrapage). `grammar/signaux`
// ne change pas ; l etape `objectives` de `replay-equiv` est IDENTIQUE sur les 20 films de reference
// (binaires de `e9a64d87b` contre ceux du lot). Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-08 (lot 2.7.d de la representation intermediaire, REVISION CONSTANTE) :
// `grammar.Rev` monte a `grammar-2026-10-08` (positions bipedes, pistes et creations des objets du
// monde lues par la marche des trames d abord) et le registre des replis gagne deux entrees.
// `grammar/signaux` ne change pas ; l etape `objectives` de `replay-equiv` est IDENTIQUE sur les 20
// films de reference (binaires de `acfe4851a` contre ceux du lot). Golden regenere a revision
// constante.
//
// COMPLEMENT DU 2026-10-09 (lot `assist-film`, REVISION CONSTANTE) : `grammar.Rev` monte a
// `grammar-2026-10-09` (le fil des evenements de la vue A se garde ; aucun bit n est lu autrement).
// `grammar/signaux` ne change pas et les objectifs ne lisent pas le fil : sortie inchangee par
// construction. Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-09 (jalon LK,
// REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-09.2` (records d image-cle lus sous la
// portee de l etat complet). `grammar/signaux` ne change pas ; l etape `objectives` de `replay-equiv`
// est IDENTIQUE sur les 20 films de reference (binaires de `d429dc517` contre ceux du lot). Golden
// regenere a revision constante.
//
// COMPLEMENT DU 2026-10-09 (lot 2.7.d1,
// REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-09.3` (etat complet du bipede aux
// images-cles lu par la grammaire, fenetres de bits derriere la lecture ; la marque de portage, lue
// par la grammaire sur les records admis, reste la configuration de la fenetre, U-2 (b)).
// `grammar/signaux` ne change pas ; les etapes `objectives` et `carrierMarks` de `replay-equiv` sont
// IDENTIQUES sur les 20 films de reference (binaires de `3aa885e37` contre ceux du lot). Golden
// regenere a revision constante. Les deux rangs (`.2`, `.3`) sont renumerotes a la fusion de `feat/v75`
// `54b47a2b8` (chronique de `grammar`) ; l etape `objectives` rejouee contre `54b47a2b8` est identique.
//
// COMPLEMENT DU 2026-10-14 (lot F, branche `feat/aj14-f`,
// REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-14` — elle entre PAR VALEUR dans l amont
// de cette couche — : la lecture de la vue A range ses messages de poussee (genres 104 et 105) et
// `film/types` gagne `Knockback` et `KnockbackStats`. Les objectifs ne lisent pas les poussees.
// PREUVE : `replay-equiv` sur les 20 films du corpus, binaires de `feat/v75` `d33f21227` contre ceux du
// lot : etapes `objectives` et `killsource` IDENTIQUES sur les 20, comme toutes les autres etapes hors
// l etape neuve `knockbacks` et l artefact. Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-15 (lot « equipement porte », REVISION CONSTANTE) : `grammar.Rev` monte a
// `grammar-2026-10-15` (la pile i28 rend ses handles, le canal date la suppression des objets que
// l equipement engendre). Les objectifs ne lisent pas l equipement porte. PREUVE : `replay-equiv` sur
// les 20 films du corpus, binaires de `027a5bcaf` contre ceux du lot : etapes `objectives` et
// `killsource` IDENTIQUES sur les 20 ; seules `carriedEquipment` (14 films) et l artefact bougent.
// Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-15 (branche
// `feat/ri-ecart-108`, REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-15.2` (table
// d entrees d image-cle, bloc malleable d i53 sans drapeau final pour la majeure 0x25, world-object i0
// et rigid-body i18 sous la garde) et `killsource.Rev` a `killsource-2026-10-15`. PREUVE :
// `replay-equiv` sur les 20 films du corpus, binaires de `feat/v75` `46bfa5fad` contre ceux de la
// branche fusionnee : etape `objectives` IDENTIQUE sur les 20. Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-16 (integration groupee des lots film du 15/10, branche `feat/integ-film`,
// REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-16` (lecteur des temps forts deduplique
// par marqueur de fin, equipe des bots lue a la position du build, creation des objets engendres lue
// avec sa position) et `killsource.Rev` a `killsource-2026-10-16`. Les objectifs ne lisent ni les temps
// forts, ni BOT_METADATA, ni l equipement porte. Sur leurs branches, K-B et « faille a la pose » avaient
// chacun ecrit ce complement pour `grammar-2026-10-15.3` (preuve `replay-equiv`, 20 films, etape
// `objectives` identique sur les 20 pour chacun). PREUVE de l integration : `replay-equiv` sur les 20
// films du corpus, binaires de `feat/v75` `15e2e2a04` contre ceux de `feat/integ-film` `3881e58ad`, un
// film par processus : etape `objectives` IDENTIQUE sur les 20 ; seules `killsource`, `carriedEquipment`
// et l artefact bougent. Golden regenere a revision constante.
//
// ENTREE `objectives-2026-10-17` (2026-10-17, branche
// `feat/backlog-2026-10-16`) : LE CANAL B D'UN SLOT D'EQUIPE N'EST PAS UN SCORE. [emissionHorsDomaine]
// jette desormais l'emission du score de mode d'un slot d'EQUIPE dont le canal B est non nul. Avant,
// une emission `A=0 B=5` PASSAIT la borne de domaine et, plus tardive que le dernier point reel,
// GAGNAIT le departage de [longestRun] : `26602661` (registre 3-1) rendait 0 pour le camp qui avait
// marque un point, `7de0b91d` (registre 1-2) rendait 0 pour le camp a un point. LA SORTIE CHANGE :
// `scoreTimeline.teams[]` (courbes par manche et cumulee), donc les intervalles et le seuil de la barre
// de garde (`scoreTimeline.holdTicksPerPoint`). Mesure sur les 237 films du cache de faits du poste
// (section statborg, aucun film decode) : 21 042 emissions d'equipe du composant 0, 20 997 a B = 0, 45
// a B != 0 dans 35 films (`(0, 5)` seize fois, le reste aberrant) ; seuls 6 films changent de serie
// (`03ccbe42`, `21ece4d8`, `26602661`, `4577fcc4`, `7de0b91d`, `7fce3219`), les 231 autres sont
// identiques ; les deux scores finaux faux rejoignent le registre. Les faits persistes et les calques
// dates `objectives-2026-09-27` deviennent `redecoder`. Aucun backlog killsource ne s'ouvre.
// A REVISION CONSTANTE, MEME LOT FILM (E8.1, 2026-10-18, serie non publiee) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-10-18` (occupation rendue a killsource) ; aucune source de cette
// couche ne change, l empreinte du golden est recopiee au meme rang.
// A REVISION CONSTANTE (controle n° 24 des controles de la v8, 2026-10-21) : la VALEUR de `grammar.Rev`
// monte a `grammar-2026-10-21` (pistes de projectile lues par la marche hors bande) ; aucune source de
// cette couche ne change et aucune de ses lectures n appelle les pistes des objets du monde, l empreinte
// du golden est recopiee au meme rang.
// A REVISION CONSTANTE (images-cles sans vehicule du match 4898d586, 2026-10-25) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-10-25` (ancre d image-cle prouvee par les entrees libres qui la
// precedent) ; aucune source de cette couche ne change, l empreinte du golden est recopiee au meme rang.
// Le parc n a pas ete re-mesure pour les objectifs lus aux images-cles.
// A REVISION CONSTANTE (plan des durees d effets, 2026-10-28) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-10-28` (le canal de l equipement porte rend l objet d effet) ; aucune source de cette couche ne
// change et aucune de ses lectures n appelle ce canal, l empreinte du golden est recopiee au meme rang.
//
// COMPLEMENT DU 2026-10-29 (decouplage du decodeur en module `libs/film`, ADR 0041,
// REVISION CONSTANTE) : empreinte regeneree, revision inchangee. Le paquet des evenements d objectif que
// cette couche importe est deplace sous `film/` (`film/objectiveevent`, il vivait dans
// `domain/objectiveevent`) : son chemin d import et sa ligne de perimetre changent, donc l empreinte, sans
// qu aucun bit soit lu autrement. SORTIE IDENTIQUE, prouvee par les digests `replay-equiv` des 20 films de
// reference (egaux au temoin d avant le lot) et par la liste des tests (memes noms, memes verdicts). Golden
// de revision et golden de perimetre regeneres une seule fois.
// A REVISION CONSTANTE (equipement porte, identite lue sur l objet, 2026-11-08) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-11-08` (le canal de l equipement porte rend le GlobalID de chaque objet attache) et `film/types` gagne deux
// champs de la lecture de l equipement porte ; aucune source de cette couche ne change et aucune de ses lectures n appelle
// ce canal, l empreinte du golden est recopiee au meme rang.

// A REVISION CONSTANTE (lecture des positions par index de region, 2026-11-10) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-11-10` ; aucune source de cette couche ne change. Sur les 20 films de reference (`replay-equiv`), aucune
// etape d objectifs ne differe (statborg, actions d objectif, manches, drapeau, couronne, crane, bombe) ; l empreinte du
// golden est recopiee au meme rang.

// A REVISION CONSTANTE (type d une entite lie a son eid complet, 2026-11-10) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-11-10.2` ; aucune source de cette couche ne change. Sur les dix temoins du banc de verite du
// `replay-corpus-gate` les mesures d objectifs (statborg, score personnel, equipes) sont identiques a celles d avant ce
// changement ; l empreinte du golden est recopiee au meme rang.

// A REVISION CONSTANTE (`biped-spartan-ability`, tag 3, 2026-11-10) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-11-10.3` ; aucune source de cette couche ne change. Sur les 18 temoins du banc de verite du
// `replay-corpus-gate`, les mesures d objectifs (O-K, O-S, O-T) et de vies (O-V, V-) sont identiques a celles d avant ce
// changement ; l empreinte du golden est recopiee au meme rang.

// A REVISION CONSTANTE (classe de la vue A lue sur la seule table des genres, trois charges de la vue A, 2026-11-12) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-11-12` ; aucune source de cette couche ne change. Les tests de la couche et ses fixtures
// sont ceux d avant ; les mesures du banc de verite du `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur ;
// l empreinte du golden est recopiee au meme rang.

// A REVISION CONSTANTE (table d entites d une image-cle retrouvee par les invariants de ses en-tetes, 2026-11-12) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-11-12.2` ; aucune source de cette couche ne change. Les tests de la couche et ses fixtures
// sont ceux d avant ; les mesures du banc de verite du `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur ;
// l empreinte du golden est recopiee au meme rang.

// A REVISION CONSTANTE (infos de match lues dans `chunk_00`, 2026-11-12) : les VALEURS de `profile.Rev` (`profile-2026-11-12`) et de
// `grammar.Rev` (`grammar-2026-11-12.3`) montent ; aucune source de cette couche ne change. Les tests de la couche et ses fixtures
// sont ceux d avant ; les mesures du banc de verite du `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur ;
// l empreinte du golden est recopiee au meme rang.

// A REVISION CONSTANTE (creation des records NEW et charges de la vue A selon le build, 2026-11-12) : les VALEURS de `profile.Rev`
// (`profile-2026-11-12.2`) et de `grammar.Rev` (`grammar-2026-11-12.4`) montent ; aucune source de cette couche ne change. Les tests de
// la couche et ses fixtures sont ceux d avant ; les mesures du banc de verite du `replay-corpus-gate` ne se lancent pas depuis le depot
// dedie du decodeur ; l empreinte du golden est recopiee au meme rang.

// ENTREE `objectives-2026-11-14` (2026-11-14, tableau des scores sur tous les sieges) : LA SORTIE CHANGE. Le statborg se lit
// jusqu'au dernier siege que la table de datums du film declare (jusqu'au slot 58 sur un BTB de 25 entites ; la lecture
// s'arretait au slot 24, les huit premiers joueurs), et les compteurs nommes du tableau des scores (`ScoreboardStats` :
// suicides, trahisons, serie maximale, tirs a la tete, tirs, corps a corps, grenades, armes lourdes, degats subis,
// reapparitions) se lisent par joueur, avec le retour a zero d'une ligne videe et les emissions mal alignees ecartes. Les
// enregistrements des slots 26 et au-dela de chaque film, les identites qu'ils nomment et `scoreTimeline.players` changent ;
// les faits persistes de la couche et les calques dates `objectives-2026-10-17` deviennent `redecoder`. Aucun backlog
// killsource ne s'ouvre.
// A REVISION CONSTANTE (presence et joueur aux commandes, 2026-11-14) : la VALEUR de `grammar.Rev` monte a `grammar-2026-11-14.3` ;
// aucune source de cette couche ne change. Les tests de la couche et ses fixtures sont ceux d avant ; les mesures du banc de verite du
// `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur ; l empreinte du golden est recopiee au meme rang.
// A REVISION CONSTANTE (horloge de manche, comptes a rebours, regles de la variante, 2026-11-14) : les VALEURS de `profile.Rev`
// (`profile-2026-11-14`) et de `grammar.Rev` (`grammar-2026-11-14.4`) montent ; aucune source de cette couche ne change. Les tests de la
// couche et ses fixtures sont ceux d avant ; l empreinte du golden est recopiee au meme rang.

// ENTREE `objectives-2026-11-15` (2026-11-15, le joueur d'une ligne du tableau des scores se lit) : LA SORTIE CHANGE. Un enregistrement
// du tableau des scores se nomme par l'entree de son entite et les plages de listage des joueurs ([EntryResolver]) au lieu du pont
// d'identite des slots, pour le tableau des scores des joueurs ; les compteurs nommes unitaires se lisent avec la borne par pas. Les
// faits persistes de la couche et les calques dates `objectives-2026-11-14` deviennent `redecoder`. Aucun backlog killsource ne s'ouvre.

// ENTREE `objectives-2026-11-15.2` (2026-11-15, les assistances mal alignees se jettent) : LA SORTIE CHANGE. Une emission du composant des
// assistances dont le canal A ou le canal C est negatif est ecartee des series du tableau des scores, comme celle des frags et des morts
// l'etait ; les canaux B et D des assistances (des points signes) restent des valeurs. `scoreTimeline.players[].assists` d'un film dont une
// telle emission prolongeait la serie (8 assistances pour 4 a l'API sur 084a804d) change ; sur les 27 films mesures, aucune autre valeur
// publiee ne bouge. Les enregistrements, les entrees et les plages ne changent pas. Les faits persistes de la couche et les calques dates
// `objectives-2026-11-15` deviennent `redecoder`. Aucun backlog killsource ne s'ouvre. Le meme rang porte [EntriesProveLayout] : les
// entrees du tableau ne nomment ses lignes que si deux numeros d'equipe distincts se lisent (la lecture, qui ne change pas, rend zero partout
// quand elle ne tombe pas sur le composant d'entree).

// ENTREE `objectives-2026-11-15.3` (2026-11-15, les sieges au-dela de la bande sure se comptent) : LA SORTIE CHANGE PAR UN COMPTE. `SiegesAuDelaDeLaBandeSure` (retiree le 2026-11-23) rend le nombre de slots de
// joueur que le statborg porte au-dela de `RecordsDeLaBandeSure` : les sieges que le calque du drapeau ne lit pas, et que le document publie dans `coverage.flagCarries.seatsBeyondBand`.
// Les enregistrements, les entrees et les plages ne changent pas ; les faits persistes de la couche et les calques dates `objectives-2026-11-15.2` deviennent `redecoder`. Aucun backlog
// killsource ne s'ouvre.

// ENTREE `objectives-2026-11-22` (2026-11-22, un compteur nomme du tableau ne depasse pas les eliminations du joueur dans la manche ; huit compteurs de mode nommes ; les valeurs figees par manche) : LA SORTIE CHANGE. Quand le film porte
// deux emissions d un meme composant, une emission mal alignee pouvait gagner la selection de la suite avec une valeur impossible. Une emission dont un compteur d eliminations
// nomme (tete, corps a corps, grenades, armes lourdes) ou la plus longue serie depasse les eliminations du joueur dans la manche est ecartee avant la selection, comptee et publiee
// (`coverage.score.statsGuarded`, [named_kill_bound.go]) ; un compteur dont toutes les emissions sont ecartees est absent, jamais remis a zero. `scoreTimeline.players[].stats` des
// joueurs concernes change ; les entrees et les plages ne changent pas. Les faits persistes de la couche et les calques dates `objectives-2026-11-15.3`
// deviennent `redecoder`. Aucun backlog killsource ne s'ouvre.
// A LA MEME VALEUR (la version n est pas publiee) : (1) HUIT COMPTEURS DE MODE sont nommes ([namedStatSlots]) : `flag_returners_killed` (`22 B`), `flag_kills_as_returner` (`25 A`), `flag_kills_as_carrier` (`24 B`,
// prouve par la seule definition du film), `zone_offensive_kills` (`21 B`), `zone_defensive_kills` (`22 A`), `vip_kills` (`20 B`), `vip_assists` (`21 A`), `vip_kills_as_vip` (`21 B`) ; `objectives[]` gagne ces
// actions sur les films de Drapeau et de zones (un film VIP n en publie rien tant que l appelant ne passe pas la famille). (2) LES VALEURS FIGEES : [FrozenRoundsByOwner] rend, par joueur et par manche terminee,
// les valeurs que le film a figees (`frozen_rounds.go`, publiees par le document en `scoreTimeline.players[].frozenRounds[]`) ; `types.StatRecord` gagne `Frozen`. (3) Le calque `eliminations[]` du document
// derive du tableau des scores et se date par cette revision (`couchesDesCalques`). Les totaux publies du tableau ne changent pas.

// ENTREE `objectives-2026-11-22.2` (2026-11-22, une emission est jetee en entier quand la table du mode nomme ses deux canaux comme compteurs et qu un des deux sort du domaine d un compteur) : LA SORTIE CHANGE. Les deux canaux d un composant sortent de la
// meme emission : quand [namedStatSlots] (la table de la famille du mode) nomme l emplacement lu ET son frere (meme composant, autre cote, redondants compris), un canal negatif ou au-dela de [statMaxModeScore] sur l un des deux prouve que
// l emission est mal alignee, et la valeur de l autre ne vaut rien non plus : [emissionHorsDomaine] la jette en entier, sur les deux emplacements, dans les deux marches des series, par le meme enregistreur que le composant du score de mode.
// Avant, chaque canal n etait juge que seul : le canal lu d une emission dont le canal frere etait aberrant (`12` d un cote, `7034` de l autre en Drapeau, `24 A` et `24 B`) entrait dans la serie comme un saut de compteur, et le deroulage en
// faisait douze vols au meme instant. UN COMPOSANT DONT LA TABLE NE NOMME QU UN COTE (`2 A`, `22 A` en zones) N EST JUGE QUE SUR LA VALEUR NEGATIVE DU CANAL LU, ET UN CANAL QUE LA TABLE NE NOMME PAS N EST JAMAIS JUGE : en zones `22 B` est une duree (470, 555, ... 3670) et `22 A` (`zone_defensive_kills`) reste intact ; en VIP `23 B` n est pas nomme. Une lecture
// hors de toute famille (frags, morts et assistances du pont d identite et du tableau des scores, series des composants publies) ne nomme aucun frere : seule la valeur negative du canal lu est jugee, comme avant. Les enregistrements, les entrees et
// les plages ne changent pas : les faits persistes portent les enregistrements bruts, la regle s applique a la lecture des series, donc `replay.SchemaDesFaits` ne bouge pas ; les faits persistes de la couche et les calques dates
// `objectives-2026-11-22` deviennent `redecoder`. Aucun backlog killsource ne s ouvre. LA MESURE est a l entree de chronique de `replay.SchemaVersion` 126 (quinzieme apport).

// ENTREE `objectives-2026-11-23` (2026-11-23, le drapeau lit les prises de tous les sieges ; une base neutre est un seul drapeau ; les compteurs d un siege se coupent quand il change d occupant ; une manche courte est admise quand le film remet a zero tous les joueurs presents ; les eliminations d un bot se publient par place) : LA SORTIE CHANGE.
// (1) LES SIEGES AU DELA DE LA BANDE SURE : `SiegesAuDelaDeLaBandeSure` et `RecordsDeLaBandeSure`, n existent plus, et le compte qu ils alimentaient (`coverage.flagCarries.seatsBeyondBand`) n a plus d ecrivain : il reste au schema, deprecie, toujours a zero ; le calque du drapeau lit les prises de tous les sieges du film. (2) LA COUPURE PAR OCCUPANT (`seat_cuts.go`) : la suite des evenements nommes d un siege se lit
// separement pour chaque occupant, a la frontiere que le pont d identite lit deja (retombee de tous les compteurs du siege, confirmee par la reprise d un autre occupant), puis se met bout a bout ; un siege qui garde son occupant rend la meme suite. Les vols du partant ne sont plus perdus. (3) LA MANCHE COURTE (`round_reset.go`) : critere d admission
// ajoute aux criteres existants, sans toucher au seuil de part d enregistrements : le premier enregistrement de chaque joueur present dans la manche remet ses deux scores a zero, tous dans la meme seconde. (4) Les eliminations d un bot : les actions d objectif et le tableau n en changent pas ; le calque `eliminations` se date par cette revision. Les enregistrements,
// les entrees et les plages ne changent pas : les faits persistes portent les enregistrements bruts, les regles s appliquent a la lecture des series ; les faits persistes de la couche et les calques dates `objectives-2026-11-22.2` deviennent `redecoder`. Aucun backlog killsource ne s ouvre. LA MESURE est a l entree de chronique de `replay.SchemaVersion` 127 (cinquieme et sixieme apports).
// LA PENALITE DE SUICIDE OU DE TRAHISON ET LES STATISTIQUES DU VIP (meme rang, jamais publie) : (5) une baisse du score personnel est une penalite quand le compteur de suicides (composant 4 A) ou de trahisons (4 B) monte de k dans la meme emission et que la baisse vaut exactement k fois 100 ; la suite se choisit sur la valeur brute, la courbe recule de la penalite a
// l instant de l emission qui la porte, et une valeur negative ou un zero portes par une penalite confirmee ne sont plus jetes (`score_penalties.go`, `score.go`, `named_series.go`) ; (6) le tableau d un match VIP lit trois compteurs de mode, `timeAsVip` (23 B), `longestTimeAsVip` (23 A) et `maxSpreeAsVip` (22 B), en courbes par joueur (`scoreboard_stats.go`, `named_kill_bound.go`).
// LA SORTIE CHANGE : `scoreTimeline.players[].score` recule de la penalite et peut tomber sous zero ; `scoreTimeline.players[].stats` gagne trois courbes sur un film VIP que l hote reconnait. Les enregistrements, les entrees et les plages ne changent pas. Mesure a l entree de chronique de `replay.SchemaVersion` 127 (dix-huitieme et dix-neuvieme apports).

// ENTREE `objectives-2026-11-24` (2026-11-24, deux compteurs de manche admise) : LA SORTIE CHANGE PAR DEUX COMPTEURS, AUCUNE VALEUR DE MANCHE NE CHANGE.
//
// `RoundsDecision` gagne `AdmittedByShare` (manches retenues que seul le critere de la matiere admet : plancher d enregistrements et part de la manche la plus fournie, sans suite coherente du score de mode) et `AdmittedByReset` (manches que seule la remise a zero simultanee des scores admet : fenetre d une seconde, deux joueurs au moins, moitie des slots, ni suite coherente ni matiere), publies par la couche de publication sous `coverage.score.roundsAdmittedByShare` et `roundsAdmittedByReset`. Les deux criteres anterieurs n avaient aucun compteur. Les manches retenues, les series et les calques ne changent pas (les tests existants de la couche passent sans changement de valeur) : seule la couverture publiee gagne deux listes, d ou la montee.
//
// `grammar.Rev` monte derriere cette ligne (entree `grammar-2026-11-24`).

// ENTREE `objectives-2026-11-29` (2026-11-29, version v1.7.0 : le film de drapeau se reconnait au script de mode qu il declare) : LA SORTIE CHANGE.
//
// `flagfilm.go` : [FlagFilmSignals.WithScripts] pose les scripts de mode que le chunk 0 du film declare ([grammar.ScanScriptsDuFilm]) ; quand ils sont lus, [FlagFilmSignals.IsFlagFilm] devient le seul fait « un script d evenements de drapeau est charge » (`arenaflagevents.lua`, `btbflagevents.lua`), et plus la regle des trois comptes (rafales, captures, vols), que les rafales periodiques d une grande bataille mettaient en defaut. Sans scripts lus, la regle des trois comptes reste le repli.
// LA SORTIE CHANGE : parc de 1 457 films, 236 films declarent le script (179 arene, 57 grande bataille), 190 etaient reconnus et 236 le sont ; les 46 grandes batailles a drapeau que la regle des rafales ecartait gagnent un calque de portages ; aucun des 1 221 autres films ne le declare. Les enregistrements, les entrees et les plages ne changent pas : les faits persistes portent les enregistrements bruts ; les faits persistes de la couche et les calques dates `objectives-2026-11-24` deviennent `redecoder`. Aucun backlog killsource ne s ouvre. LA MESURE est a l entree de chronique de `replay.SchemaVersion` 128.
//
// `grammar.Rev` monte derriere cette ligne (entree `grammar-2026-11-29`).

// Rev est la revision de la sortie des objectifs.//
// A REVISION CONSTANTE (passes derriere la marche, 2026-11-13) : la VALEUR de `grammar.Rev` (`grammar-2026-11-13`) monte ; aucune
// source de cette couche ne change. L empreinte du golden est recopiee au meme rang.
//
// A REVISION CONSTANTE (medailles des temps forts lues par la grammaire, 2026-11-14) : la VALEUR de `grammar.Rev` (`grammar-2026-11-14`)
// monte ; aucune source de cette couche ne change. L empreinte du golden est recopiee au meme rang.
//
// A REVISION CONSTANTE (messages de jeu et scripts lus par la grammaire, 2026-11-14) : la VALEUR de `grammar.Rev` (`grammar-2026-11-14.3`)
// monte ; aucune source de cette couche ne change. L empreinte du golden est recopiee au meme rang.
//
// A REVISION CONSTANTE (quatre lectures de la grammaire, 2026-11-15) : la VALEUR de `grammar.Rev` monte quatre fois, jusqu a `grammar-2026-11-15.4` (la
// suppression d un bipede, les valeurs des proprietes reseau lues par la marche, les messages de degat, la vie des bipedes) ; sa seule source neuve est `SiegesAuDelaDeLaBandeSure` (retiree le 2026-11-23) ; les enregistrements qu elle rend ne changent pas. `SiegesAuDelaDeLaBandeSure` (retiree le 2026-11-23) compte les sieges que le calque du drapeau ne lit pas.
// L empreinte du golden est recopiee au meme rang.
//
// A REVISION CONSTANTE (rechargements, commande de deplacement, tirs a tout rang, parent des pieces montees, 2026-11-22) : la VALEUR de `grammar.Rev` monte (`grammar-2026-11-22.2`) ; aucune source de cette couche
// ne change, et ni les enregistrements, ni les entrees, ni les plages, ni les actions d objectif non plus (`types.ControlHold`, `types.ReloadRead` et les champs neufs de `types.EquipmentCreation` entrent dans sa
// fermeture). Les etapes `score`, `objectives`, `scoreTimeline` et `eliminations` de l equivalence ne changent sur aucun des 20 films. L empreinte du golden est recopiee au meme rang.
//
// A REVISION CONSTANTE (la table du Drapeau lue par le verdict de mode, 2026-11-22 ; serie nee sur cette branche, jamais publiee) : la lecture du verdict de mode applique la table du Drapeau a tout film, et la regle des deux canaux de `objectives-2026-11-22.2`
// jugeait aussi les emissions saines d'un film d'un autre mode (`22 B` d'un film de zones est une duree) : elles se comptaient comme jetees (`repli_emission_hors_domaine_jetee` : 0 -> 1 838 sur un film de crane, 0 -> 846 sur un film de colline). Une emission jetee par la table
// du Drapeau ne se compte plus que sur un film que cette table reconnait. [NamedEventsFromAutreFamille] lit les seuls emplacements que le verdict compte, sans jugement par la table, et [ReplisALaConsultation.Essai] ouvre l'enregistreur a part ; les lectures
// d'une famille par sa propre table ([NamedEventsFrom]) ne changent pas, aucune serie, aucun evenement, aucun calque ne change : la sortie qui bouge est le compte des replis de six films du corpus (`01e1f945` 515 -> 11, `d9781168` 1 838 -> 0, `60ae07c4` 1 952 -> 0,
// `696a9d7c` 38 -> 0, `7344d24f` 36 -> 0, `50247b26` 44 -> 4), et il revient en dessous ou au niveau de celui d'avant les deux canaux. Les faits persistes portent les enregistrements bruts : ils ne sont pas perimes. L empreinte du golden est recopiee au meme rang.
//
// A REVISION CONSTANTE (v1.8.0, 2026-12-07): no upstream value moves. The sources changed by their messages (in English) and by one
// accessor, [EntryResolver.SeatAt], which returns the seat of a record's row; [EntryResolver.Holder] now calls it and returns the same
// player as before. The flag pick-ups named by a bot seat and the drops read on the flag object of v1.8.0 are decided in the publication
// layer (`replay`), from facts this package already returned. The `score`, `objectives`, `scoreTimeline` and `flag` steps of
// `replay-equiv` are identical on the 20 films of the corpus. Golden regenerated at a constant revision.
//
// A REVISION CONSTANTE (2026-12-09, branche non publiee) : `declared_mode.go` ajoute le mode que le match declare ([DeclareMode], [ModeOfVariantOptions], [FamilyOfMode], [ModeOfCategory]). Aucune sortie de cette couche ne le lit : le verdict du film de drapeau reste celui des scripts du film ([FlagFilmSignals.IsFlagFilm]). Empreinte du golden regeneree.
// ENTREE `objectives-2026-12-29` (2026-12-29, version v1.13.0 : les actions du drapeau). Trois changements de sortie. (1) L enregistrement tout a zero qui vide l entite d un joueur parti, et dont personne ne reprend le siege, n est plus lu comme une valeur (`departures.go`). (2) Un compteur de drapeau de joueur (composants 20 a 24) qu aucun compteur d equipe ne porte au meme instant est ecarte et compte, `repli_compteur_de_drapeau_sans_equipe` (`flag_team_counter.go`). (3) La publication nomme les actions du drapeau par l entree de leur entite avant le pont d identite de l appelant (`replay/objectives_entries.go`).
const Rev = "objectives-2026-12-29"
