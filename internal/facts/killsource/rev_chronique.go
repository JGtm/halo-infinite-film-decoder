package killsource

// rev_chronique.go — LA CHRONIQUE DE LA REVISION DES FAITS, ET RIEN D AUTRE.
//
// SORTIE DE `rev.go` PAR DEPLACEMENT PUR le 2026-09-21 (lot 5.7) : le fichier passait 500
// lignes au moment ou l entree `.3` s y ajoutait, et le ratchet de taille
// (`archlint/film_file_size_test.go`) refuse de grandir. AUCUN OCTET DE CODE N EST TOUCHE — le
// fichier ne porte que des commentaires, exactement comme `grammar/rev_chronique.go`, dont ce
// decoupage reprend la forme. La regle de la chronique est INCHANGEE : une entree par rang,
// jamais reecrite, et la revision se decide AVANT le golden.

// # LA CHRONIQUE — UNE ENTREE PAR RANG, ET RIEN QU UNE
//
// Les rangs `killsource-2026-09-16.2` a `.6` vivent dans `rev_chronique_archive.go`, les rangs
// `killsource-2026-09-21.2` a `killsource-2026-09-26` dans `rev_chronique_archive_2.go` (rotation
// du 2026-10-08) ; le rang `killsource-2026-09-27` et son complement du 2026-10-07 y sont aussi, depuis la
// rotation du 2026-12-09 (le fichier touchait 500 lignes quand l entree `killsource-2026-12-09` s y est ajoutee).

// ENTREE `killsource-2026-10-07` (2026-10-07, lots 2.7.c2 a 2.7.c4 de la representation
// intermediaire) : KILLSOURCE EST UN CANAL DE LA MARCHE DES TRAMES.
//
// Ce qui change, contre `killsource-2026-09-27` :
//   - les dead-states viennent de la marche des trames ([grammar.LireLaMarcheDeKillsource]) : son
//     monde, ses debuts de vue B, et les listes qu elle ne localise pas, recuperees par le canal des
//     morts. La timeline et le filtre de la bande bipede sont retires (l archetype que la marche lie
//     au slot les remplace ; `repli_deadstate_hors_bande_bipede` sort du registre) ;
//   - le critere de la calibration se compte sous le monde des preliminaires de la marche : les
//     scores publies changent, la decision du mot de poignee reste l invariant ;
//   - 2.7.c3 : le decoupage du bloc MPP est celui que la grammaire resout pour le film (8/3 sur les
//     formats anciens), comme la cuisson ; un decoupage non resolu se dit
//     (`killsource.decoupage_mpp_non_resolu`) ;
//   - 2.7.c4 : les kill-events viennent de la vue A lue (le message de kill sans sa queue,
//     `grammar.Rev` `grammar-2026-10-07.2`), et la recherche bit a bit descend dans la grammaire en
//     rattrapage compte, borne aux trames dont la lecture de la vue A n est pas etablie, avant la vue
//     B (`repli_kill_rattrape_hors_vue_a`). killsource ne lit plus aucun octet : l origine des
//     instants est le plus petit horodatage des paquets de replication (`chunks.go`).
// PREUVE (2026-10-07) : 2.7.c2-c3, contre `killsource-2026-09-27` : sur les 19 temoins, contenu des
// 2 747 morts publiees identique, 411 changent de voie technique ; sur les 20 films d equivalence,
// seules `killsource`, `killRefs` et la couverture de l artefact bougent. 2.7.c4, contre c2-c3 :
// contenu identique sauf deux morts qui gagnent un kill-event ; 56 morts passent du balayage a la
// marche, 20 l inverse. Les lignes de `match_kill_events` deviennent candidates au redecodage :
// backlog sur signal de l utilisateur (D6).
//
// ENTREE `killsource-2026-10-07.2` (2026-10-07, fusion de `feat/v75` dans le lot des arrets de la
// vue B, `grammar` `.3` a `.8`) : aucune source de la couche ne change. Les cinq composants que la
// marche des trames lit desormais (`ti=43`, `ti=12` `i16` et `i18`, `ti=45` `i0`, `ti=10` `i2` a
// `i17`) prolongent la vue B de paquets ou killsource cherche ses dead-states : trois morts des 19
// temoins (`e5adf7b2` 05:29, `1c4c63c2` 08:15 et 13:38) passent du balayage a la marche
// (`read_path` `scan` -> `marche`), contenu publie identique ; les 17 autres temoins ne changent que
// par le diagnostic `calibration`. `read_path` est persiste : la revision monte (D23), backlog sur
// signal de l utilisateur (D6).
//
// COMPLEMENT DU 2026-10-08 (lot 2.7.d de la representation intermediaire, REVISION CONSTANTE) :
// `grammar.Rev` monte a `grammar-2026-10-08` (positions et objets du monde derriere la marche).
// `cmd/killsource json` sur les 19 temoins, binaire de `acfe4851a` contre binaire du lot :
// sorties identiques a l octet. Golden regenere a revision constante.

// ENTREE `killsource-2026-10-08` (2026-10-08, lot des arrets de la vue B, suite, `grammar`
// `grammar-2026-10-08.2` a `.13`) : aucune source de la couche ne change. Les lecteurs de la vue B
// portes par le lot (groupes d etats visuels et barres de `ti=12`, filtres d interaction de `ti=10`
// et `ti=11`, corps de l ancre d `i59`, drapeaux et proprietes de `ti=10`, `ti=45 i1`), la porte
// posee de world-object i0 et la liaison des NEW prouves prolongent la marche des trames : sur les
// 20 films du kit, 81 morts passent du balayage a la marche (`read_path` `scan` -> `marche` :
// `1c4c63c2` 57, `60ae07c4` 20, `084a804d`, `11de8353`, `51ebbc0f` et `c75f33b8` une chacun), contenu
// publie identique (victime, tueur, instant, source, assistances) ; `0797ce72` lit un dead-state
// candidat de plus, non publie (compteurs de sante) ; treize films ne different que par le
// diagnostic `calibration`. `read_path` est persiste : la revision monte (D23), backlog sur signal
// de l utilisateur (D6).
//
// ENTREE `killsource-2026-10-08.2` (2026-10-08, lot `feat/aj-film`, point 18 des ajustements) : LES
// MORTS QUI TOUCHENT UN BOT.
//
// Ce qui change, contre `killsource-2026-10-08` :
//   - les morts DE bot et PAR un bot gardent leur premiere passe (premier candidat de la fenetre), puis
//     un COMPLEMENT reprend les seuls kills qu elle laisse sans ligne faute de dead-state libre, avec
//     les seuls dead-states qu aucun temps n a servis (`bot_affectation.go`) : il ajoute des lignes, il
//     n en retire aucune ;
//   - une mort de bot dont le dead-state designe le bot lui-meme (chute, source globale) se publie au
//     credit du feed, divergence levee — le temps 3 de l hybride, pour les bots ;
//   - le recollage d un kill ne prend que la PREMIERE mort voisine, et pas quand elle est deja
//     consommee, qu un kill-event 85 l ecrit d un autre tueur, ou que les dead-states la donnent a un
//     autre tueur ; il ne va jamais chercher la mort suivante (`repli_couple_recolle_sur_le_voisin`) ;
//   - le nom d un bot publie se lit a l instant de la ligne : sur un indice que plusieurs bots tiennent
//     l un apres l autre, celui que BOT_METADATA declare a cet instant (`hybrid_bots.go`).
// PREUVE (2026-10-08, `cmd/killsource json`, binaire de `2761162de` contre binaire du lot) : sur
// `0a08d2f2`, 119 -> 124 lignes, +4 morts de bot (trois du joueur A, une du joueur témoin, dont une par
// la source du bot) et +1 mort infligee par un bot (Joueur90002) ; `ca684191` 79 -> 80 (une mort
// infligee par un bot que le recollage prenait) ; `760fb768` une victime renommee a l instant
// (343 Cliffton -> 343 Chilies) ; `b1ad85eb`, `4f77afc1`, `50f16538` identiques. Aucune ligne
// existante ne change de tueur ni de source. Les lignes de `match_kill_events` deviennent candidates
// au redecodage : backlog sur signal de l utilisateur (D6).
//
// ENTREE `killsource-2026-10-09` (2026-10-09, lot `assist-film`) : L ASSISTANT D UNE MORT SANS
// KILL-EVENT SE LIT AU FIL DES EVENEMENTS (`assist_fil.go`, `grammar` `grammar-2026-10-09`).
//
// Ce qui change, contre `killsource-2026-10-08.2` :
//   - le kill-event (genre 85) ne s ecrit pas quand la victime est un bot (recherche bit a bit de
//     toutes les tetes de genre 85 sur `0a08d2f2` : au couple des 23 morts de bot, une coincidence
//     sans chaine ; la marche n en lit aucun a victime bot, trames de ces morts lues entieres) ; ces
//     morts restaient `Known = false` ;
//   - sur une mort sans kill-event attache, l assistant se lit au message `PlayerGameEventSmall` que le
//     jeu adresse, au couple (tueur, victime), a chaque assistant, dans la trame du dead-state ; le type
//     de ce message s apprend par film contre ses kill-events (unique, sans desaccord), repli
//     `repli_type_d_assistance_appris_par_film` au registre ; plusieurs destinataires : le premier
//     ecrit est nomme, les autres comptes a part (`Extra` et `assist_extra_count` gardent leur sens) ;
//     parts de degats non mesurees ; `Kill.AssistLuAuFil` le dit (non persiste).
//   - les comptes de la lecture (`AssistStats.Fil`) sortent dans `cmd/killsource json`
//     (`assistant_au_fil`) et dans les compteurs `killsource_assistant_fil_*` du collecteur.
// PREUVE (2026-10-09, `cmd/killsource json`, binaire de `fe1f3d954` contre binaire du lot, 8 films a
// bots de 2024-10 a 2026-10) : lignes, instants, tueurs, victimes, sources et assistances deja
// connues identiques ; morts de bot `Known` 4 -> 209 sur 285 (79 assistants nommes, dont un bot) ;
// deux films de 2024 sans fil lisible (0 -> 0) ; deux morts humaines sans kill-event gagnent leur
// assistance. Assistants nommes par joueur contre le total de l API : ecart absolu 135 -> 59 sur six
// films, aucun joueur au-dela de son total. Confrontation du type appris : 47 accords sur `0a08d2f2`,
// 43 sur `3abf0258` (trois kill-events sans assistant dont le fil en nomme un), zero desaccord. Les
// lignes de `match_kill_events` deviennent candidates au redecodage : backlog sur signal de
// l utilisateur (D6).
//
// COMPLEMENT DU 2026-10-09 (jalon LK et lot 2.7.d1,
// fusionnes apres le lot `assist-film`,
// REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-09.2` (records d image-cle lus sous la
// portee de l etat complet) puis a `grammar-2026-10-09.3` (etat complet du bipede aux images-cles lu
// par la grammaire, fenetres de bits derriere la lecture). Sur la branche, ces deux montees etaient
// ecrites `grammar-2026-10-09` et `grammar-2026-10-09.2`, en complements de `killsource-2026-10-08.2`
// (sorties identiques a l octet contre `d429dc517`, puis contre `3aa885e37`) ; elles sont renumerotees
// a la fusion de `feat/v75` `54b47a2b8`. `cmd/killsource json` sur les 19 temoins, binaire de
// `54b47a2b8` contre binaire de la tete fusionnee : sorties identiques a l octet. Golden regenere a
// revision constante.
//
// COMPLEMENT DU 2026-10-14 (lot F, branche `feat/aj14-f`,
// REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-14` — elle entre PAR VALEUR dans
// l amont de cette couche — : la lecture de la vue A range ses messages de poussee (genres 104 et
// 105) et `film/types` gagne `Knockback` et `KnockbackStats`. Aucun bit n est lu autrement et
// killsource ne lit pas les poussees. PREUVE : `cmd/killsource json` sur les 20 films du corpus
// d equivalence, binaire de `feat/v75` `d33f21227` contre binaire du lot : sorties identiques a
// l octet sur les 20. Golden regenere a revision constante.
//
// ENTREE `killsource-2026-10-14` (2026-10-14, lot « equipement porte »,
// branche `feat/equip-porte`) : `grammar.Rev` monte a
// `grammar-2026-10-14.2` — `ti=37 i28 equipment-tracked-object-handles-stack-component` lit n entrees
// et non n+1 (`FUN_140f72dec`), et les trames qui le portent ferment (0 sur 4 839 -> 4 726 sur 4 841
// au parc, contexte de la cuisson). PREUVE (`cmd/killsource json`, 20 films du corpus d equivalence,
// binaire a lecture n+1 contre binaire de la lecture juste) : 18 films identiques a l octet ; sur
// `084a804d` et `1c4c63c2`, lignes, instants, tueurs, victimes, sources et assistances identiques, et
// 4 et 19 morts passent du balayage a la marche (`read_path` persiste : `scan` -> `marche`). Les
// lignes de `match_kill_events` deviennent candidates au redecodage : backlog sur signal de
// l utilisateur (D6).
//
// COMPLEMENT DU 2026-10-14 (meme lot, REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-14.3`
// (la capture rend la valeur de quatre composants de ti=37 deja traverses, un canal neuf de la marche
// lit l equipement porte) ; aucun bit n est lu autrement, et `film/types` gagne
// `CarriedEquipmentRead` / `CarriedEquipmentStats`, hors de la sortie de killsource. Golden regenere a
// revision constante.
//
// COMPLEMENT DU 2026-10-15 (meme lot, REVISION CONSTANTE) : `grammar.Rev` monte a `grammar-2026-10-15`
// (la pile i28 rend ses handles, le canal date la suppression des objets que l equipement engendre) ;
// aucun bit n est lu autrement, et `CarriedEquipmentRead` gagne `Tracked`, hors de la sortie de
// killsource. `replay-equiv` (20 films, `027a5bcaf` contre le lot) : etape
// `killsource` identique sur les 20. Golden regenere a revision constante.
//
// ENTREE `killsource-2026-10-15` (2026-10-15, branche
// `feat/ri-ecart-108`) : `grammar.Rev` monte a `grammar-2026-10-15.2` (table d entrees d image-cle,
// bloc malleable d i53 sans drapeau final pour la version majeure declaree 0x25, world-object i0 et
// rigid-body i18 sous la garde) ; [GrammaireSousFilm] pose le nouveau champ du film. PREUVE
// (`cmd/killsource json`, 19 temoins, binaire de `feat/v75` `46bfa5fad` contre celui de la branche
// fusionnee) : 18 films identiques a l octet ; sur `60ae07c4` (HI_1_8_0), morts, instants, tueurs,
// victimes, sources et assistances identiques, la sante et la calibration changent (5 morts passent du
// balayage a la marche sequentielle, enregistrements lus par les deux voies 154 -> 159). Les lignes de
// `match_kill_events` deviennent candidates au redecodage : backlog sur signal de l utilisateur (D6).
//
// ENTREE `killsource-2026-10-16` (2026-10-16, integration groupee des lots film du 15/10, branche
// `feat/integ-film`) : QUATRE LOTS, UN RANG. LA SORTIE CHANGE. Sur leurs branches, « ks-a » avait pris
// `killsource-2026-10-15.2`, « ks-d » `killsource-2026-10-15.3` et K-B de nouveau
// `killsource-2026-10-15.2` ; « faille a la pose » restait a revision constante. Aucun de ces rangs n a
// ete fusionne seul : l integration les reunit au premier rang libre apres `killsource-2026-10-15`, et
// abandonne `.2` et `.3` (des contenus differents les ont portes). Valeurs amont : `grammar.Rev` ->
// `grammar-2026-10-16`, `profile.Rev` -> `profile-2026-10-16`. Les lignes de `match_kill_events`
// deviennent candidates au redecodage : backlog sur signal de l utilisateur (D6), precede du recalcul
// des couples (`repair-highlight-phantoms --couples`) et de la base credit. Une sous-entree par lot.
//
// LOT « ks-a » (doublons de morts). (1) Le lecteur des temps forts n emet plus un evenement deux fois
// sous deux xuid (fil des kills de killsource, `FilDesKills`) ; la fusion « tueur divergent » de
// 34db6b33@40500 en venait. (2) La fusion credit/film (`persist`, `MergeCreditAndFilm`) ne declare plus
// « autre mort » une ligne de film qu une mort de credit du meme instant contredit que si l API compte
// autant de kills que de morts a l instant (11 morts fantomes sur 12 groupes avant : un joueur servi
// 10 fois pour 7 morts officielles) ; sinon l instant est refuse et compte. (3) Controle : les morts
// servies de chaque joueur sont comparees a `match_participants.deaths` ; l exces se compte et se
// journalise (WARN), sans rien retirer.
//
// LOT « ks-d » (morts servies deux fois). (1) Un indice epingle par BOT_METADATA n est plus un bot
// apres la fin de sa derniere declaration ; la lecture du motif de xuid nomme alors son successeur
// (`roster_releve.go`, compteur `MotifReleve`) : les kills du successeur ne sortent plus « tueur-bot »
// au nom du bot parti (0762ae7c), et aucune ligne de bot ne se publie apres le depart du dernier bot.
// Parc local (2 676 films) : 49 films changent, 105 lignes de bot remplacees a 5 ms pres par celles du
// successeur, 703 lignes gagnees. (2) Une fiche de kill va au kill de son tueur dont la mort de la
// victime est voisine, puis au plus proche en temps (`feed_couples_fiches.go`, 23aff586). (3) Hors de
// la couche : l appariement credit (`analysis.ComputeKillerVictimPairs`) decide par ecart croissant sans
// paire tueur = victime, et la fusion (`persist`) adosse toute mort d humain servie a un evenement
// death de l API.
//
// LOT K-B (`fix/ks-b-equipe-bots`), pour les films a bots de HI_1_8_0 a HI_1_12_0. (1) `BotEntry.Team`
// se lit a la position du build (octet 4 sur HI_1_10_0 a HI_1_12_0, au lieu d un 0 lu dans la copie du
// nom) ; HI_1_8_0 n a pas de position etablie, ses bots sont sans equipe et comptes
// (`EquipesDesBots.PositionInconnue`). (2) Le fragment `43 X` (slot 0, `bid` 0) sort du roster et les
// paquets BOT_METADATA redeviennent complets ; un nom du balayage qu aucune entree d un paquet ferme
// n ecrit et qui n est pas un fragment sort aussi du roster (`EquipesDesBots.HorsGrammaire`), et une
// entree lue sans position de l equipe est refusee par le releve. (3) `EquipesDesBots` gagne
// `FragmentsEcartes` et `PositionInconnue` (`replay.SchemaDesFaits` 15 -> 16), et `HorsGrammaire` passe
// de l erreur `killsource.equipes_de_bots` a l avertissement `killsource.entrees_de_bots`. PREUVE (617
// films a bots, binaire de `feat/v75` `df51f37c0` contre celui du lot, un film par processus) : nombre
// de kills identique sur chaque film, bots de HI_1_13_0 identiques ; 64 films HI_1_10_0 a HI_1_12_0 :
// 64 fragments retires, 59 equipes corrigees (accord avec la feuille 66/123 -> 123/123), une
// declaration de bot de plus fermee (`3abf0258`) ; aucun nom hors grammaire sur 614 films a bots.
//
// LOT « faille a la pose » (aucun changement de sortie propre) : la grammaire lit la creation des
// objets engendres et sa position i0 ; le lecteur de position des objets du monde est scinde sans
// changement. `replay-equiv` (20 films, `a9a9ac78a` contre le lot) : etape `killsource` identique sur
// les 20.
//
// ENTREE `killsource-2026-10-18` (2026-10-18, decision
// utilisateur) : la VALEUR de `grammar.Rev` monte a `grammar-2026-10-18`
// ([grammar.LectureDeKillsource.Occupation]), et [Result.Occupation] rend au collecteur l occupation
// des vehicules que la marche a lue (hors serialisation, comme les diagnostics). AUCUNE ligne de kill
// ne change : la lecture d occupation sert la passe des positions (tenue hors embarquement, siege du
// vehicule occupe), pas le journal des morts. La porte [Result.LineByLinePublishable] passe dans
// `kill_publication.go` par deplacement pur (seuil de 500 lignes de kill.go).
//
// COMPLEMENT DU 2026-10-21 (controle n° 24 des controles de la v8, REVISION CONSTANTE) : `grammar.Rev`
// monte a `grammar-2026-10-21` (une piste de projectile que la marche a lue se garde hors de la bande
// des images-cles). Aucun bit n est lu autrement, et rien de ce qui change n est sur le chemin de
// killsource : les pistes des objets du monde (`pistesDerriereLaMarche`, `ScanWorldObjects`) ne sont
// appelees que par la cuisson du rejeu, jamais par ce paquet ni par `sync/killcollector`. Golden
// regenere a revision constante.
//
// A REVISION CONSTANTE (images-cles sans vehicule du match 4898d586, 2026-10-25) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-10-25` (ancre d image-cle prouvee par les entrees libres qui la
// precedent). Aucune source de cette couche ne change et ses lectures sont celles des trames delta
// (`marche_de_killsource.go` ne marche aucune image-cle) ; la bande des bipedes qu elle recoit
// ([grammar.FilmContext.BipedSlots]) se releve sur les images-cles : les minibobines du depot rendent
// des lignes identiques, le parc n a pas ete re-mesure. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (plan des durees d effets, 2026-10-28) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-10-28` (le canal de l equipement porte rend l objet d effet : lectures `effect-birth` et
// `effect-end`). Aucune source de cette couche ne change et rien de ce qui change n est sur le chemin de
// killsource (le canal ne lit que les records ti=37 attaches et les naissances ti=38, jamais par la marche
// de killsource ni par `sync/killcollector`). Golden regenere a revision constante.
//
// COMPLEMENT DU 2026-10-29 (decouplage du decodeur en module `libs/film`, ADR 0041,
// REVISION CONSTANTE) : empreinte regeneree, revision inchangee. Le type d evenement que cette couche lit
// et produit devient `film/highlightevent` (il vivait dans `domain/highlightevent`) : le chemin d import et
// la ligne de perimetre changent, donc l empreinte, sans qu aucun bit soit lu autrement. SORTIE IDENTIQUE,
// prouvee par les digests `replay-equiv` des 20 films de reference (egaux au temoin d avant le lot) et par
// la liste des tests (memes noms, memes verdicts). Aucune ligne `match_kill_events` ne devient candidate au
// redecodage. Golden de revision et golden de perimetre regeneres une seule fois.
//
// A REVISION CONSTANTE (equipement porte, identite lue sur l objet, 2026-11-08) : la VALEUR de `grammar.Rev` monte a
// `grammar-2026-11-08` (le canal de l equipement porte rend le GlobalID de chaque objet attache) et `film/types` gagne deux
// champs de la lecture de l equipement porte. Aucune source de cette couche ne change et aucune de ses lectures
// n appelle ce canal (il ne lit que les records ti=37 attaches, jamais par la marche de killsource ni par
// `sync/killcollector`). Golden regenere a revision constante : aucune ligne `match_kill_events` ne devient candidate
// au redecodage.
//
// ENTREE `killsource-2026-11-10` (2026-11-10, lecture des positions par index de region, plan de la marche
// complete, A2.P) : la VALEUR de `profile.Rev` monte a `profile-2026-11-10` et celle de `grammar.Rev` a
// `grammar-2026-11-10`, et `decode.go` pose la table par index de region de la carte sur le profil de depart
// (`PoserLesRegionsDeLaCarte`). La SORTIE de cette couche change : sur la mini-bobine de 000d5950, l attribution
// de deux kills passe de `scan` a `marche` (une position lue a ses propres largeurs ferme le paquet que la lecture
// d avant laissait ouvert). Les lignes de `match_kill_events` portant une revision anterieure deviennent candidates
// au redecodage ; le redecodage du parc reste un geste de PRODUCTION sur signal utilisateur (D6), jamais automatique.
//
// A REVISION CONSTANTE (type d une entite lie a son eid complet, 2026-11-10, plan de la marche complete, A2.T) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-11-10.2` ; aucune source de cette couche ne change. La garde de la vue B rejette un delta
// dont la generation ne vaut pas celle de la liaison lue, au lieu de le lire sous le type de l ancienne : sur la mini-bobine de
// 000d5950 (`minibobine.golden`), aucune attribution de kill ne change. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (`biped-spartan-ability`, tag 3, 2026-11-10, plan de la marche complete, A2.A) : la VALEUR de
// `grammar.Rev` monte a `grammar-2026-11-10.3` ; aucune source de cette couche ne change. Le corps du tag 3 d i57 se lit
// sous la porte que le flux donne : sur la mini-bobine de 000d5950 (`minibobine.golden`) aucune attribution de kill ne
// change, et sur les 18 temoins du banc de verite du `replay-corpus-gate` les mesures de kills (O-K) sont celles d avant. Golden
// regenere a revision constante.
//
// A REVISION CONSTANTE (classe de la vue A lue sur la seule table des genres, trois charges de la vue A, 2026-11-12, plan de la
// marche complete, A2.V) : la VALEUR de `grammar.Rev` monte a `grammar-2026-11-12` ; aucune source de cette couche ne change. Sur la
// mini-bobine de 000d5950 (`minibobine.golden`) aucune attribution de kill ne change. Les mesures de kills du banc de verite du
// `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (table d entites d une image-cle retrouvee par les invariants de ses en-tetes, 2026-11-12, plan de la marche
// complete, A2.H) : la VALEUR de `grammar.Rev` monte a `grammar-2026-11-12.2` ; aucune source de cette couche ne change. Sur la
// mini-bobine de 000d5950 (`minibobine.golden`) aucune attribution de kill ne change. Les mesures de kills du banc de verite du
// `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (infos de match lues dans `chunk_00`, 2026-11-12) : les VALEURS de `profile.Rev` (`profile-2026-11-12`) et de
// `grammar.Rev` (`grammar-2026-11-12.3`) montent ; aucune source de cette couche ne change. Sur la mini-bobine de 000d5950
// (`minibobine.golden`) aucune attribution de kill ne change. Les mesures de kills du banc de verite du `replay-corpus-gate` ne se
// lancent pas depuis le depot dedie du decodeur. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (creation des records NEW et charges de la vue A selon le build, 2026-11-12) : les VALEURS de `profile.Rev`
// (`profile-2026-11-12.2`) et de `grammar.Rev` (`grammar-2026-11-12.4`) montent ; aucune source de cette couche ne change. Sur la
// mini-bobine de 000d5950 (`minibobine.golden`) aucune attribution de kill ne change. Sur seize films du parc (HI_1_9_0 a HI_1_13_0, dont
// deux sans section d identification) decodes avant et apres, la liste des morts publiees (instant, victime, tueur du kill-feed,
// source de degat, assistant, parts de degats, ecart tueur / source, voie de lecture) est identique ligne a ligne. Les mesures de kills du banc de verite du `replay-corpus-gate` ne se lancent pas
// depuis le depot dedie du decodeur. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (passes derriere la marche et appariement exact indexe, 2026-11-13) : la VALEUR de `grammar.Rev`
// (`grammar-2026-11-13`) monte, et `matchExact` cherche parmi les couples de meme (victime, tueur), a rangs croissants
// ([killFeed.rangsDuCouple]) : le premier que l identite de paquet ou la fenetre retient est celui que le parcours de tout le feed
// rendait. Sur trois films de l equivalence (`1c4c63c2`, `a349fea8`, `084a804d`) l etape `killsource` garde son empreinte, et elle la garde
// sur les vingt films a la passe de reference. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (marche commune avec la cuisson, 2026-11-13) : `Options.Contexte` laisse l appelant donner le contexte de
// film qu il partage avec la cuisson ; la marche de ce decodage porte alors aussi les canaux de la cuisson
// ([grammar.LireLaMarcheCommune]). Sans contexte donne, rien ne change ; avec, le resultat est celui du decodage seul
// (`TestLaMarcheCommuneRendCeQueRendentLesDeuxMarches`, mini-bobine). Golden regenere a revision constante.
//
// A REVISION CONSTANTE (pose des largeurs de la carte sans rapport de replis, 2026-11-14) : `PoserLargeursObjetDuMondeDepuisDecoupage`
// ne rend plus de rapport ; ses deux replis, inatteignables depuis toute pose de production (largeurs non nulles et porte d un index
// exigees en amont), sont retires du registre. Le profil pose est le meme. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (medailles des temps forts rendues par la grammaire, 2026-11-14) : la VALEUR de `grammar.Rev` monte
// (`grammar-2026-11-14`) ; le morceau des temps forts se lit desormais pour ses morts et ses medailles, et le fil des kills que ce
// paquet en tire n en depend pas. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (statborg lu jusqu'au dernier siege, 2026-11-14) : la VALEUR de `grammar.Rev` monte (`grammar-2026-11-14.2`) ;
// la lecture du statborg (`grammar/signaux`) n'alimente que les objectifs et le fil des kills de ce paquet n'en depend pas. Golden
// regenere a revision constante.
// A REVISION CONSTANTE (presence et joueur aux commandes, 2026-11-14) : la VALEUR de `grammar.Rev` monte a `grammar-2026-11-14.3` ;
// aucune source de cette couche ne change. Sur la mini-bobine de 000d5950 (`minibobine.golden`) aucune attribution de kill ne
// change. Les mesures de kills du banc de verite du `replay-corpus-gate` ne se lancent pas depuis le depot dedie du decodeur.
// Golden regenere a revision constante.
// A REVISION CONSTANTE (horloge de manche, comptes a rebours, regles de la variante, 2026-11-14) : les VALEURS de `profile.Rev`
// (`profile-2026-11-14`) et de `grammar.Rev` (`grammar-2026-11-14.4`) montent ; aucune source de cette couche ne change. Sur la
// mini-bobine de 000d5950 (`minibobine.golden`) aucune attribution de kill ne change. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (messages de jeu et scripts lus par la grammaire, 2026-11-15) : la VALEUR de `grammar.Rev` monte
// (`grammar-2026-11-15`) ; le fil des couples et les kills que ce paquet en tire ne changent pas. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (entrees du tableau des scores lues aux images-cles, 2026-11-15) : la VALEUR de `grammar.Rev` monte
// (`grammar-2026-11-15.2`) ; la lecture neuve n'alimente que les objectifs et le fil des kills de ce paquet n'en depend pas. Golden
// regenere a revision constante.
//
// A REVISION CONSTANTE (suppression d un bipede lue par la grammaire, 2026-11-15) : la VALEUR de `grammar.Rev` monte
// (`grammar-2026-11-15.3`) ; aucune source de cette couche ne change, et les kills que ce paquet en tire non plus. Golden regenere a revision
// constante.
//
// A REVISION CONSTANTE (quatre lectures de la grammaire, 2026-11-15) : la VALEUR de `grammar.Rev` monte jusqu a `grammar-2026-11-15.4` (les valeurs des
// proprietes reseau lues par la marche, les messages de degat, la vie des bipedes, les vitalites relues sur les listes non localisees) ; le fil des
// couples et les kills que ce paquet en tire ne changent pas. Le siege d un occupant de la table du film se lit aux listes de la session (`grammar.ScanFilmPlayerTableAuxListages`,
// aussi pour `readFilmTable`) : les gamertags epingles aux index suivent les sieges de la liste. Golden regenere a revision constante.
//
// A REVISION CONSTANTE (rechargements, commande de deplacement, tirs a tout rang, parent des pieces montees, 2026-11-22) : la VALEUR de `grammar.Rev` monte (`grammar-2026-11-22.2`) ; le fil des couples et les kills
// que ce paquet en tire ne changent pas (`types.ControlHold`, `types.ReloadRead` et les champs neufs de `types.EquipmentCreation` entrent dans sa fermeture sans qu une ligne de kill change). Golden regenere a revision constante.
//
// A REVISION CONSTANTE (v1.7.0, 2026-11-29) : la VALEUR de `grammar.Rev` monte (`grammar-2026-11-29`) et celle de `profile.Rev` (`profile-2026-11-29`) ; le fil des couples et les kills que ce paquet en tire ne sont pas changes par les lectures de la version (bande des slots de bipedes, marqueurs de zones, definitions d emplacements, build `HI_1_5_1`). Une seule lecture touche la vue A que `assist_fil.go` parcourt : le genre 117 s ouvre sur HI_1_11_0, ce qui ferme 37 trames de 12 films qui s arretaient ; une mort sans kill-event dont la trame etait arretee restait `Known = false` et peut donc gagner son assistant sur ces 12 films. NON MESURE ici (aucun decodage de kill-feed dans cette integration) : DEDUIT ; le pilote le verifie par l etape `kill` de `replay-equiv` ou par `cmd/killsource` avant / apres sur un film HI_1_11_0 a trame arretee (`268337cf`) et monte `killsource.Rev` si une ligne change. Golden regenere a revision constante.
//
// ENTREE `killsource-2026-12-09` (2026-12-09, reprise des changements du fil des morts de la copie du decodeur d Installation 08,
// contributeur llampwall ; branche feat/reprises-hindsight, lot A.1) : quatre lignes de tables embarquees que la couche importe
// (`damagetag/data/labels.tsv`, `killicon/data/rules.tsv`) changent la sortie d un kill. (1) Un kill a la grenade a pointes (entree 3
// de la liste des grenades) porte la cle d arme `hinf_spike_grenade`. (2) Les deux tags de degat du Scrap Cannon (`4785ef5e`,
// `8cf1b446`), jusque-la INCONNU, deviennent ARME / SOUS_RESERVE nommes `Scrap Cannon` et servent la vignette 14. (3) Les trois tags du
// lance-grenades du Falcon (`246b03de`, `674a7d69`, `a859230a`) servent la vignette 87 par la regle PORTEUR `1a043c29`. (4) Les deux
// tags de degat de melee d abordage et d ejection du Spartan (`00002805`, `00002b4f`), jusque-la INCONNU, deviennent MELEE / VALIDE :
// un kill qui portait ces tags etait classe inconnu ou sans arme, il est maintenant publiable. Aucune source Go de la couche ne change.
// Mesure sur un parc de films : NON FAITE dans ce lot (DEDUIT) ; le pilote verifie par `cmd/killsource` avant / apres sur un film dont
// un kill porte l un de ces tags. Le redecodage du parc reste un geste de production sur signal de l utilisateur.
//
// COMPLEMENT DU 2026-12-09 (lot A.2, reprise des regles de kills de la meme copie ; meme revision, la branche n est pas publiee) : cinq
// regles Go entrent dans la couche. (1) `index_motif_deplace.go` : un xuid que la replication deplace d un index a un autre (une plage
// contigue par index) garde son index final au lieu d annuler toutes les lectures du motif du film (`FilmTablePinning.MotifMoved`).
// (2) `roster_second_indice.go` : un joueur que la table du film assoit et que le motif lit a un autre index, libre, recoit ce second index
// (`MotifSecondIndex`, compte a part de `MotifDuplicate`). (3) `hybrid_autre.go`, temps 3b : une mort dont l etat de mort, au paquet de la ligne
// du fil, nomme comme source un autre joueur que le tueur du fil (sans lire d equipe ; sur le parc, un coequipier de la victime) est publiee avec le credit du fil et `Diverges` (`OriginOtherSource`, `Stats.OtherSource`).
// (4) `match_paquet.go` : une mort auto-infligee au paquet de la ligne du fil passe avec un tag catalogue meme sous 0x10000. (5) `Result.FeedXUIDs` :
// la carte gamertag du fil vers xuid. Mesure sur 1 470 films de l archive (1 462 decodes dans les deux versions, 8 refuses dans les deux pour
// carte absente ou film illisible) contre la v1.9.4, oracle = kills par joueur de l API : aucune ligne publiee ne disparait ni ne change de
// tueur, 94 films gagnent 123 lignes (71 `source-autre-joueur`, 52 `source-victime`), 121 joueurs voient leur ecart a l API baisser, aucun ne
// s eloigne ; (1) s applique a 2 films et (2) a aucun, sans changement de ligne sur ces films. Le redecodage du parc reste un geste de production.
//
// COMPLEMENT DU 2026-12-09 (lot A.6, `killCauses[]` ; meme revision, la branche n est pas publiee) : le document de rejeu publie la
// cause de chaque kill (`replay.KillCause` : classe de la source, modificateur de rapport de degat), que l APPELANT fournit par
// `replay.Options.KillCauses` depuis `Result.Kills[].Source` ; aucune source Go de cette couche ne change, et un appelant qui ne fournit
// rien garde la sortie d avant. Le calque `killCauses` du document porte cette revision (`replay/layers.go`).
//
// COMPLEMENT DU 2026-12-09 (restriction des tags faibles ; meme revision, la branche n est pas publiee) : sous 0x10000, la source de la
// victime au paquet de la ligne du fil (`match_paquet.go`) et le temps 3b (`hybrid_autre.go`) n admettent plus que `0000005f` et les
// classes ARME et GRENADE du catalogue (`tagAdmisAuPaquet`, un seul point de decision) ; un tag faible DEGAT_GLOBAL ou INCONNU autre
// que `0000005f` est refuse. Mesure sur 1 462 films : les tags faibles retenus par ces chemins etaient `0000005f` (84 lignes), `0000d627`
// (13), `0000d57e` (10), `00000027` (2 lignes, 1 film) et `0000b2a5` (1 ligne) ; effet : au plus 3 lignes du parc perdent ce repli.

// ENTREE `killsource-2026-12-29` (2026-12-29, version v1.13.0 : les vieux films). La grammaire amont lit les listes de messages des films `HI_1_4_1` a `HI_1_10_0` (`grammar-2026-12-29`) : plus de kill-events y sont lus a la vue A, et le rattrapage lit la chaine sous la numerotation du build sur `HI_1_4_1` et `HI_1_5_1`. Les couples lus, les assistants et les parts de degats de ces films changent. Les kills restent ceux du kill-feed : un kill-event n en ajoute pas. Le code de cette couche ne change pas.
