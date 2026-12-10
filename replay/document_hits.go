package replay

// document_hits.go — LES TOUCHES ET LE BILAN DE TIRS PAR JOUEUR, LUS DANS LE FILM : UNE ESTIMATION.
//
// CE QUE C'EST. Une touche est un message `damage_aftermath` (genre 0 de la vue A) dont l'effet de dégât est un
// effet d'arme ([damageeffects.EstUneTouche]), compté une fois par (auteur, unité blessée, trame) : une rafale de
// plomb d'un fusil à pompe qui touche la même unité dans la même trame est une touche. Les projectiles sont
// compris : leur effet est un effet d'arme comme un autre. L'arme (`w`) est celle que l'effet nomme, ou à défaut celle de son
// propriétaire, ou à défaut celle du dernier tir de l'auteur dans les deux secondes qui précèdent (document_hits_arme.go) ; l'effet de
// dégât, lui, est toujours publié (`effect`). L'auteur d'un tir et celui
// d'une touche ou d'un dégât se résolvent pareil, à l'instant de chacun : le joueur que l'index nomme alors, ou l'index
// seul quand aucun humain ne le porte (un bot). Un remplaçant sur le même index ne hérite donc jamais de l'arme du partant.
//
// C'EST UNE ESTIMATION, ET LE DOCUMENT LE DIT : `coverage.hits.estimated` vaut toujours vrai. Le film n'écrit pas
// le nombre de touches que l'API compte (`shots_hit`) ; il écrit des dégâts, et la mesure les compare à elle
// (chronique v125, annexe du seuil). Un joueur dont les données ne suffisent pas porte `sufficient` faux : le
// consommateur n'affiche alors que « données insuffisantes », jamais le chiffre.
//
// LE BILAN PAR JOUEUR (`shotStats[]`). Le jeu numérote les tirs de chaque joueur modulo 256 à CHAQUE tir, écrit ou
// non : la somme des sauts de ce numéro est le nombre de tirs ([ShotStat.Shots]), alors que les événements de tir
// du film n'en écrivent qu'une part ([ShotStat.ShotEvents]). Trois critères, mesurés, disent si les données d'un
// joueur suffisent :
//   - la couverture, tirs écrits sur tirs comptés des seules armes ordinaires (un projectile par tir, tous écrits ; hors Rayon, Épée,
//     Calcineur et armes à projectiles créés), au moins [minCouvertureDesTirs] : sous elle, l'arme et les tirs continus manquent trop
//     pour que les touches se comparent aux tirs. Un joueur sans arme ordinaire n'est pas suffisant ;
//   - les doublons, `messages / hits`, sous [maxDoublonsDeTouches] : un joueur dont les touches s'écrivent en plusieurs messages par
//     trame (fusil à pompe, rafale de plusieurs effets) se compte moins bien ;
//   - la lecture : la vue A ne s'arrête sur un message non lu, et les records de vie des bipèdes ne restent illisibles, que sur au plus
//     [maxPartDeTramesArretees] des trames du film (ensemble) ; au-delà, les
//     messages de dégât perdus derrière l'arrêt rendent les touches incomparables à celles de l'API.
//
// Les deux rapports et les seuils sont publiés avec le bilan : le consommateur peut les afficher, la décision ne lui
// appartient pas. Un film dont les messages de dégât ne se lisent pas du tout n'a aucune touche : tous ses
// joueurs sont insuffisants.
//
// LES TIRS SONT CEUX DU RESTE DE L'ASSEMBLAGE ([assemblage.tirsDuCombat]) : sur un film dont l'index de tireur n'est pas la place
// (`coverage.seats.tirsIndexNonPlace`), aucun tir ne s'attribue par l'index : ni tir écrit, ni numérotation, ni arme, et aucun joueur n'est suffisant.
// La numérotation se suit par joueur résolu, pas par index : un remplaçant sur le même index a la sienne.
//
// L'IDENTITÉ. L'auteur est le joueur de l'unité que le message nomme comme responsable, ou à défaut l'index de joueur
// que le message écrit, résolu à la frame du message parmi les humains du roster présents (cf. [auteurDuMessage],
// [xuidALaFrame]) ; la victime est l'unité blessée, dont la piste (slot = index d'unité
// + 512) porte le xuid à cette frame. UNE TOUCHE SUR SOI (la victime est l'auteur : une arme à zone) n'est pas une touche : elle
// est comptée à part (`coverage.hits.selfHits`), comme le dégât qu'un joueur se fait à lui-même (`selfDamages`) n'est pas du dégât
// infligé. Une touche dont l'un des deux ne se résout pas est comptée au bilan de
// l'auteur et à la couverture, pas publiée.

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/damageeffects"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/objectives"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Seuils de suffisance des données d'un joueur, mesurés (annexe du seuil, chronique v125).
const (
	minCouvertureDesTirs    = 0.9
	maxDoublonsDeTouches    = 1.2
	maxPartDeTramesArretees = 0.005
)

// fenetreDeLArmeUS est la durée, en microsecondes, avant une touche dans laquelle le dernier tir de l'auteur
// nomme l'arme.
const fenetreDeLArmeUS = 2_000_000

// decalageDesSlotsDUnite est l'écart entre l'index d'unité d'un message de dégât et le slot de sa piste.
const decalageDesSlotsDUnite = 512

// Hit est UNE touche estimée : quand, qui tire, qui est touché, par quel effet et avec quelle arme.
type Hit struct {
	// T est l'index de frame, sur le même axe que Point.T.
	T int `json:"t"`
	// Shooter et Victim sont les joueurs, en décimal — même forme que Track.XUID.
	Shooter string `json:"shooter"`
	Victim  string `json:"victim"`
	// VictimSlot est le slot de la piste de la victime quand c'est un bot (Victim est alors vide) : une touche sur un bot est publiee.
	VictimSlot uint32 `json:"victimSlot,omitempty"`
	// Effect est l'identifiant de l'effet de dégât (le tag `jpt!`), en hexadécimal sur huit chiffres.
	Effect string `json:"effect"`
	// Weapon est l identifiant global de l arme de la touche, même forme que Shot.Weapon (clé de metadata.weapon_labels.weapon_id) :
	// celle que le nom de l effet désigne, à défaut celle de son propriétaire, à défaut celle du dernier tir de l auteur dans les deux
	// secondes qui précèdent (document_hits_arme.go). Absent quand aucune des trois n existe. `coverage.hits` compte les touches par source.
	Weapon string `json:"w,omitempty"`
	// Category est le modificateur de rapport de dégât du message de la touche sous son nom moteur, comme [Damage.Category] ; absent
	// quand il vaut `None`, est hors de l'enum ou n'a pas été lu.
	Category string `json:"category,omitempty"`
}

// ShotStat est le bilan de tirs d'un joueur sur tout le film, et le verdict de suffisance de ses données.
type ShotStat struct {
	XUID string `json:"xuid"`
	// Shots est le nombre de tirs estimé par la numérotation des tirs ; ShotEvents, celui des événements de tir
	// que le film écrit.
	Shots      int `json:"shots"`
	ShotEvents int `json:"shotEvents"`
	// Messages est le nombre de messages de dégât d'arme de l'auteur ; Hits, celui des touches (un par auteur,
	// unité blessée et trame).
	Messages int `json:"messages"`
	Hits     int `json:"hits"`
	// Coverage vaut les tirs écrits des armes ordinaires sur leurs tirs comptés, et non ShotEvents / Shots : une arme ordinaire est une arme
	// à un projectile par tir, tous écrits ; le Rayon, l'Épée, le Calcineur et les armes à projectiles créés n'y sont pas, leur compte ne se
	// comparant pas aux tirs écrits. Duplicates vaut Messages / Hits. Zéro quand leur dénominateur l'est : un joueur sans arme ordinaire a
	// une couverture de 0.
	// DamageDealt et DamageTaken sont les points de dégât infligés à d autres joueurs ou à des bots (hors soi-même) et subis, au dixième près
	// (cf. document_damage.go) ; ils couvrent TOUT le film, alors que `damage[]` ne porte que l instant tenant dans l axe ; Sufficient les couvre aussi.
	DamageDealt float64 `json:"damageDealt"`
	DamageTaken float64 `json:"damageTaken"`
	Coverage    float64 `json:"coverage"`
	Duplicates  float64 `json:"duplicates"`
	// Sufficient : les données du joueur suffisent (cf. l'en-tête du fichier). Faux, le consommateur n'affiche
	// aucun chiffre de tir ni de touche.
	Sufficient bool `json:"sufficient"`
	// Weapons est le bilan du joueur arme par arme (bilan_tirs.go) : ses tirs, ses touches et la part de chacun qui est approximative.
	// Shots est la somme de leurs tirs.
	Weapons []WeaponStat `json:"weapons,omitempty"`
	// Bot dit que la fiche est celle d'un bot du roster (XUID est alors vide, Bid son identifiant stable) : tout son compte est
	// approximatif, et il n'est jamais suffisant.
	Bot bool   `json:"bot,omitempty"`
	Bid string `json:"bid,omitempty"`

	// ecritsOrdinaires et tirsOrdinaires sont les tirs écrits et les tirs comptés des armes ordinaires du joueur : le numérateur et le
	// dénominateur de Coverage. Hors du document ; les munitions ne corrigent que des armes à rôle, ils restent justes au recalcul.
	ecritsOrdinaires, tirsOrdinaires int
}

// HitInput est ce que l'assemblage reçoit des dégâts : les messages `damage_aftermath` lus dans le film et le
// témoin qui dit qu'ils l'ont été. Faux, les calques ne sont pas produits.
type HitInput struct {
	Read     bool
	Messages []grammar.DegatLu
	Stats    grammar.StatsDegats
	// Points : ce que chaque message retire a son unite blessee, dans le meme ordre ([PointsDeDegat]) ; plus court que Messages, les
	// messages au-dela ne retirent rien.
	Points []PointsDeDegat
	// Vehicles : les vies de véhicule déjà publiées, que l'assemblage pose avant d'appeler [buildHits] ; elles typent les cibles de
	// `offUnitDamage[]`.
	Vehicles []VehicleTrack
	// Creations : les creations de projectile deja publiees, que l'assemblage pose avant d'appeler [buildHits] ; CreationsLues dit que leur
	// couche a ete lue (faux : aucune regle de creation ne s'applique, bilan_creations.go). Bursts : les rafales publiees, qui situent les
	// coups du Rayon de Sentinelle (bilan_rayon.go).
	Creations     []ProjectileCreation
	CreationsLues bool
	Bursts        []FireBurst
	// RandomStarts dit que le mode donne des armes aleatoires au depart (Fiesta, Castle Wars, Husky Raid) : les coefficients ajustes de
	// precisionrules s'y appliquent, chaque touche qu'ils comptent est approximative. Le film ne dit pas le mode, l'appelant le pose
	// ([Options.RandomStarts]) ; faux, seules les regles physiques s'appliquent.
	RandomStarts bool
	// Objects et ObjectStats : les creations d objet du monde et ce que leur canal a vu ; elles donnent leur nature aux cibles `object` de
	// `offUnitDamage[]`.
	Objects     []types.ObjectCreation
	ObjectStats types.ObjectCreationStats
	// TirsDuTableau : par xuid, les ecritures du compteur de tirs du tableau des scores ([objectives.EntryResolver.ShotsFiredWrites]),
	// que l'assemblage pose quand le statborg est lu et que ses entrees nomment les lignes ; nil sinon. Elles disent les tours de la
	// numerotation que les rafales du Ghost, de la Banshee et du Chopper ont perdus (bilan_vehicules.go).
	TirsDuTableau map[string][]objectives.ShotsFiredWrite
	// munitions : par xuid, depuis quand la passe des munitions lit le Rayon et le Marteau ([assemblage.munitionsTenuesParJoueur]) ; ces
	// tirs ne sont pas encore au bilan quand la regle des vehicules lit le compteur (bilan_vehicules.go).
	munitions map[string]munitionsTenues
	// replis compte les parts approximatives du bilan (le compteur de la cuisson, [Options.Fallbacks]) ; nil ne compte rien.
	replis *fallback.Compteur
}

// HitCoverage dit ce que le calque a lu, publié et écarté.
type HitCoverage struct {
	// Estimated vaut toujours vrai : les touches sont une estimation.
	Estimated bool `json:"estimated"`
	// MinCoverage et MaxDuplicates sont les seuils de suffisance appliqués aux joueurs.
	MinCoverage   float64 `json:"minCoverage"`
	MaxDuplicates float64 `json:"maxDuplicates"`
	// Frames, StoppedFrames et MaxStoppedShare : les trames delta du film, celles dont la lecture de la vue A s arrete sur un message non lu (les
	// messages de degat derriere l arret sont perdus), et la part d arret au-dela de laquelle aucun joueur n a de donnees suffisantes.
	Frames        int `json:"frames"`
	StoppedFrames int `json:"stoppedFrames"`
	// VitalsUnread : les trames dont les records de vie des bipedes restent illisibles sans que la vue A s y arrete ; elles comptent avec les trames
	// arretees dans la part de lecture (leurs points de degat se chiffrent sur une vie incomplete).
	VitalsUnread    int     `json:"vitalsUnread"`
	MaxStoppedShare float64 `json:"maxStoppedShare"`
	// Messages est le nombre de messages de dégât lus ; WeaponMessages, ceux dont l'effet est un effet d'arme et
	// qui nomment un auteur ; Hits, les touches qu'ils font (un par auteur, unité blessée et trame).
	Messages       int `json:"messages"`
	WeaponMessages int `json:"weaponMessages"`
	Hits           int `json:"hits"`
	// Published est le nombre de touches posées sur l'axe ; les quatre suivants, celles qui ne le sont pas :
	// auteur sans humain présent au roster, victime sans piste à cette frame, avant la frame 0, après la dernière.
	Published int `json:"published"`
	// BotVictims est la part des touches posees dont la victime est un bot (`victimSlot`, sans `victim`).
	BotVictims   int `json:"botVictims"`
	NoShooter    int `json:"noShooter"`
	NoVictim     int `json:"noVictim"`
	BeforeOrigin int `json:"beforeOrigin"`
	AfterEnd     int `json:"afterEnd"`
	// Sufficient est le nombre de joueurs dont les données suffisent, sur Players joueurs au bilan.
	Sufficient int `json:"sufficient"`
	// Damages est le nombre de lignes de `damage[]` posées QUI RETIRENT DES POINTS, DamagesMeasured celles dont les points viennent de la vie lue autour du coup, DamagesOffUnit les
	// messages dont l unite blessee n a pas de piste a cette frame (un vehicule, un objet) : pas des lignes de `damage[]` (ils sont ceux de `offUnitDamage[]`, document_off_unit.go).
	Damages         int `json:"damages"`
	DamagesMeasured int `json:"damagesMeasured"`
	DamagesOffUnit  int `json:"damagesOffUnit"`
	// Les messages à zéro point ont leurs compteurs, hors de ceux qui précèdent (qui ne comptent que des dégâts) : DamagesZero les lignes de
	// `damage[]` dont `shield` et `body` sont nuls (len(damage[]) = Damages + DamagesZero), DamagesZeroOffUnit les messages dont l'unité blessée
	// n'a pas de piste, DamagesZeroOutOfAxis ceux dont l'instant tombe avant la frame 0 ou après la dernière.
	DamagesZero          int `json:"damagesZero"`
	DamagesZeroOffUnit   int `json:"damagesZeroOffUnit"`
	DamagesZeroOutOfAxis int `json:"damagesZeroOutOfAxis"`
	// Le responsable d un dégât (`damage[].by`, `offUnitDamage[].by`) se publie quand son slot a porté une vie publiée commencée avant le dégât, même finie.
	// DamagesByEnded : lignes de `damage[]` au responsable sans piste à cette frame (dégât posthume) dont `by` est posé quand même ; DamagesByNoLife : celles
	// dont le slot nommé n a porté aucune vie publiée avant le dégât (`by` absent). OffUnitByEnded et OffUnitByNoLife : les mêmes comptes sur `offUnitDamage[]`.
	DamagesByEnded  int `json:"damagesByEnded,omitempty"`
	DamagesByNoLife int `json:"damagesByNoLife,omitempty"`
	OffUnitByEnded  int `json:"offUnitByEnded,omitempty"`
	OffUnitByNoLife int `json:"offUnitByNoLife,omitempty"`
	// SelfHits est le nombre de touches d une arme sur son propre tireur (une arme a zone), SelfDamages celui des lignes de degat qu un joueur se fait a
	// lui-meme : ni les unes ni les autres ne sont des touches ni du degat inflige, elles se comptent a part.
	SelfHits    int `json:"selfHits"`
	SelfDamages int `json:"selfDamages"`
	Players     int `json:"players"`
	// WeaponByEffect, WeaponByOwner, WeaponByLastShot et WeaponNone partagent les touches posées (`published`) selon la source de leur
	// arme `w` : le nom de l effet, son propriétaire, le dernier tir de l auteur, aucune. WeaponShotDisagrees compte, parmi les deux
	// premières, les touches dont l arme n est pas celle du dernier tir de l auteur dans les deux secondes (quand il y en a un).
	WeaponByEffect      int `json:"weaponByEffect"`
	WeaponByOwner       int `json:"weaponByOwner"`
	WeaponByLastShot    int `json:"weaponByLastShot"`
	WeaponNone          int `json:"weaponNone"`
	WeaponShotDisagrees int `json:"weaponShotDisagrees"`
	// OffUnitVehicle et OffUnitObject partagent les messages de dégât dont l unité blessée n a ni piste de joueur ni piste de bot, selon le
	// type de leur cible ; OffUnitPublished sont ceux posés dans `offUnitDamage[]`, OffUnitOutOfAxis ceux dont l instant tombe avant la
	// frame 0 ou après la dernière (sans ligne) : OffUnitVehicle + OffUnitObject = OffUnitPublished + OffUnitOutOfAxis.
	OffUnitVehicle   int `json:"offUnitVehicle"`
	OffUnitObject    int `json:"offUnitObject"`
	OffUnitPublished int `json:"offUnitPublished"`
	OffUnitOutOfAxis int `json:"offUnitOutOfAxis"`
	// Parmi les cibles `object` posees : OffUnitObjectNoCreation, celles dont aucune creation de la cle n est lue avant le message ; OffUnitObjectKinded, celles
	// dont la famille est publiee ; OffUnitObjectTagged, celles dont le type l est aussi ; OffUnitObjectNamed, celles dont le nom d arme l est. Les cibles
	// hors de l axe sont comptees aussi (la nature se lit avant la pose).
	OffUnitObjectNoCreation int `json:"offUnitObjectNoCreation"`
	OffUnitObjectKinded     int `json:"offUnitObjectKinded"`
	OffUnitObjectTagged     int `json:"offUnitObjectTagged"`
	OffUnitObjectNamed      int `json:"offUnitObjectNamed"`
	// ObjectCreations et ObjectCreationsDesynced : les creations d objet que le canal a lues, et les records de creation desalignes qu il a ecartes.
	ObjectCreations         int `json:"objectCreations"`
	ObjectCreationsDesynced int `json:"objectCreationsDesynced"`
}

// auteurDArme désigne celui dont on cherche le dernier tir : le joueur que l'index résout à l'instant (xuid), ou, quand aucun humain ne le résout
// (un bot, dont l'identifiant est vide), l'index lui-même. Une seule des deux formes est posée : deux humains successifs sur un même index
// sont deux auteurs, un bot n'est que son index.
type auteurDArme struct {
	xuid  string
	index int
}

// armesDesTirs range les tirs de chaque auteur par instant, pour retrouver l arme du dernier avant une touche. L'auteur d'un tir et celui
// d'une touche se résolvent de la même façon, à l'instant de chacun ([resolveurDeTouches.auteur]) : l'arme d'une touche n'est jamais celle
// du joueur qui tenait l'index avant celui qui touche.
type armesDesTirs struct {
	tirs map[auteurDArme][]grammar.FireEvent
	r    resolveurDeTouches
}

func rangerLesTirs(fire []grammar.FireEvent, r resolveurDeTouches) armesDesTirs {
	out := armesDesTirs{tirs: map[auteurDArme][]grammar.FireEvent{}, r: r}
	for _, e := range fire {
		if e.HasShooter {
			k := r.auteur(e.FilmIndex, e.TimestampUS)
			out.tirs[k] = append(out.tirs[k], e)
		}
	}
	for _, s := range out.tirs {
		slices.SortStableFunc(s, func(a, b grammar.FireEvent) int { return cmp.Compare(a.TimestampUS, b.TimestampUS) })
	}
	return out
}

// derniereArme rend l'arme du dernier tir du tireur PUBLIE entre `ts - fenetreDeLArmeUS` et `ts`, ou "". `tireur` est le xuid que la touche
// ou la ligne de dégât publie ; vide (aucun humain résolu), le tireur est l'index `joueur` du message, résolu à l'instant `ts`. C'est le même
// auteur que celui des tirs rangés ([rangerLesTirs]) : un tir réattribué par la place lue se retrouve sous le joueur qu'il publie, pas sous
// l'index que le message de dégât porte.
func (a armesDesTirs) derniereArme(tireur string, joueur int, ts uint64) string {
	if id, ok := a.dernierTir(tireur, joueur, ts); ok {
		return formatWeaponID(id)
	}
	return ""
}

// dernierTir rend l'identifiant de l'arme du dernier tir cherché par [armesDesTirs.derniereArme], et s'il existe.
func (a armesDesTirs) dernierTir(tireur string, joueur int, ts uint64) (uint64, bool) {
	cle := auteurDArme{xuid: tireur}
	if tireur == "" {
		cle = a.r.auteur(joueur, ts)
	}
	s := a.tirs[cle]
	i, _ := slices.BinarySearchFunc(s, ts, func(e grammar.FireEvent, ts uint64) int { return cmp.Compare(e.TimestampUS, ts+1) })
	if i == 0 || ts-s[i-1].TimestampUS > fenetreDeLArmeUS {
		return 0, false
	}
	return s[i-1].WeaponID, true
}

// resolveurDeTouches résout les index de joueur et les unités d'un film en xuid, à une frame.
type resolveurDeTouches struct {
	humains map[int][]RosterEntry
	tracks  []Track
	axe     axeDeFrames
	// vehicles sont les vies de véhicule publiées : elles typent une cible hors piste ([resolveurDeTouches.vehiculeDeLUnite]).
	vehicles []VehicleTrack
	// bots sont les bots du roster par index de joueur du film : un index sans humain que tient un bot est un tireur du bilan.
	bots map[int]botDuRoster
	// objets sont les creations d objet du monde par cle : elles donnent leur nature aux cibles `object` ([poserLaNature]).
	objets objetsParCle
}

// frameBornee rend la frame de l'instant `ts`, ramenée dans l'axe pour la RESOLUTION d'un joueur (jamais pour la
// pose d'une touche) : un instant avant l'origine résout à la frame 0, après la fin à la dernière.
func (r resolveurDeTouches) frameBornee(ts uint64) int {
	t, refus := frameDeLAction(ts, r.axe)
	switch refus {
	case refusAvantOrigine:
		return 0
	case refusApresFin:
		return max(r.axe.frames-1, 0)
	}
	return t
}

// auteur rend l'auteur de l'instant `ts` pour l'index de joueur `i` : l'humain que l'index résout à cette frame, sinon l'index (cf. [auteurDArme]).
func (r resolveurDeTouches) auteur(i int, ts uint64) auteurDArme {
	if xuid, res := xuidALaFrame(r.humains, i, r.frameBornee(ts)); res == destinataireResolu {
		return auteurDArme{xuid: xuid}
	}
	return auteurDArme{index: i}
}

// victime rend le xuid du joueur dont la piste est l'unité `unite` à la frame `t` (vide pour un bot : une piste sans xuid),
// et si une piste tient cette unité à cette frame.
func (r resolveurDeTouches) victime(unite uint16, t int) (xuid string, piste bool) {
	for _, tr := range r.tracks {
		if tr.Slot == uint32(unite)+decalageDesSlotsDUnite && t >= tr.StartFrame && (tr.EndFrame == 0 || t <= tr.EndFrame+1) {
			if tr.XUID != "" {
				return tr.XUID, true
			}
			piste = true
		}
	}
	return "", piste
}

// auteurDuMessage rend le joueur auteur du message de dégât `d` à la frame `t` : le joueur de l'unité que le message nomme
// comme responsable (sa piste, comme la victime), et, quand cette unité n'a pas de piste à cette frame ou celle d'un
// bot, le joueur que l'index du corps nomme parmi les humains présents ([xuidALaFrame]). L'unité survit à la présence
// publiée d'un joueur (une présence close avant la fin de son jeu) que l'index ne résout plus ; les deux désignent le
// même humain chaque fois qu'ils résolvent tous deux.
func (r resolveurDeTouches) auteurDuMessage(d grammar.DegatLu, t int) (string, issueDuDestinataire) {
	if d.AResponsable {
		if xuid, _ := r.victime(d.Responsable, t); xuid != "" {
			return xuid, destinataireResolu
		}
	}
	return xuidALaFrame(r.humains, int(d.Joueur), t)
}

// cleDeTouche identifie une touche : l'auteur, l'unité blessée, la trame.
type cleDeTouche struct {
	joueur int
	unite  uint16
	ts     uint64
}

// buildHits pose les touches du film sur l'axe de frames et dresse le bilan de tirs de chaque joueur. Les touches
// rendues sont triées par frame, auteur, victime et effet ; le bilan, par xuid.
func buildHits(in HitInput, fire []grammar.FireEvent, roster []RosterEntry, tracks []Track, axe axeDeFrames) ([]Hit, []Damage, []ShotStat, []OffUnitDamage, HitCoverage) {
	cov := HitCoverage{Estimated: true, MinCoverage: minCouvertureDesTirs, MaxDuplicates: maxDoublonsDeTouches, MaxStoppedShare: maxPartDeTramesArretees,
		Messages: len(in.Messages), Frames: in.Stats.Trames, StoppedFrames: in.Stats.Arretees, VitalsUnread: in.Stats.VitalesNonLues}
	r := resolveurDeTouches{humains: humainsParIndex(roster), bots: botsDuRoster(roster), tracks: tracks, axe: axe, vehicles: in.Vehicles, objets: rangerLesObjets(in.Objects)}
	cov.ObjectCreations, cov.ObjectCreationsDesynced = in.ObjectStats.Read, in.ObjectStats.Desynced
	bilan, armesBilan := bilanDesTirs{}, armesDuBilan{}
	compterLesTirs(fire, r, in, bilan, armesBilan)
	armes := rangerLesTirs(fire, r)
	msgs := messagesParInstant(in)
	compterLesTouches(msgs, r, in, armes, bilan, armesBilan)
	vues := map[cleDeTouche]bool{}
	categories := categoriesDesTouches(msgs)
	var hits []Hit
	for _, m := range msgs {
		d := m.d
		if d.Joueur < 0 || !d.ATag || !d.AVictime || !damageeffects.EstUneTouche(d.Tag) {
			continue
		}
		cov.WeaponMessages++
		t := r.frameBornee(d.TS)
		tireur, res := r.auteurDuMessage(d, t)
		cle := cleDeTouche{int(d.Joueur), d.Victime, d.TS}
		if victime, _ := r.victime(d.Victime, t); res == destinataireResolu && victime == tireur {
			if !vues[cle] {
				vues[cle] = true
				cov.SelfHits++
			}
			continue
		}
		if res == destinataireResolu {
			bilan.de(tireur).Messages++
		}
		if vues[cle] {
			continue
		}
		vues[cle] = true
		cov.Hits++
		if h, ok := poserUneTouche(d, tireur, res, r, armes, &cov); ok {
			h.Category = categories[cle]
			hits = append(hits, h)
		}
	}
	cov.Published = len(hits)
	slices.SortStableFunc(hits, func(a, b Hit) int {
		return cmp.Or(cmp.Compare(a.T, b.T), cmp.Compare(a.Shooter, b.Shooter), cmp.Compare(a.Victim, b.Victim), cmp.Compare(a.VictimSlot, b.VictimSlot), cmp.Compare(a.Effect, b.Effect))
	})
	lecturePleine := cov.Frames > 0 && float64(cov.StoppedFrames+cov.VitalsUnread) <= maxPartDeTramesArretees*float64(cov.Frames)
	damages := poserLesDegats(msgs, r, armes, bilan, &cov)
	horsPiste := poserLesDegatsHorsPiste(msgs, r, armes, &cov)
	stats := arreterLesBilans(bilan, armesBilan, lecturePleine, &cov, in.replis)
	return hits, damages, stats, horsPiste, cov
}

// poserUneTouche pose la touche du message `d` sur l'axe, ou compte pourquoi elle n'y est pas.
func poserUneTouche(d grammar.DegatLu, tireur string, res issueDuDestinataire, r resolveurDeTouches, armes armesDesTirs, cov *HitCoverage) (Hit, bool) {
	t, refus := frameDeLAction(d.TS, r.axe)
	switch {
	case refus == refusAvantOrigine:
		cov.BeforeOrigin++
	case refus == refusApresFin:
		cov.AfterEnd++
	case refus == refusSansOrigine || res != destinataireResolu:
		cov.NoShooter++
	default:
		victime, piste := r.victime(d.Victime, t)
		if victime == "" && !piste {
			cov.NoVictim++
			return Hit{}, false
		}
		dernier, aTir := armes.dernierTir(tireur, int(d.Joueur), d.TS)
		id, src := armeDeLaTouche(d.Tag, dernier, aTir)
		cov.compterLArme(id, src, dernier, aTir)
		h := Hit{T: t, Shooter: tireur, Victim: victime, Effect: formaterLEffet(d.Tag)}
		if victime == "" {
			h.VictimSlot = uint32(d.Victime) + decalageDesSlotsDUnite
			cov.BotVictims++
		}
		if src != armeAucune {
			h.Weapon = formatWeaponID(id)
		}
		return h, true
	}
	return Hit{}, false
}

// compterLArme compte une touche posée selon la source de son arme.
func (cov *HitCoverage) compterLArme(id uint64, src sourceDeLArme, dernier uint64, aTir bool) {
	switch src {
	case armeParEffet:
		cov.WeaponByEffect++
	case armeParProprietaire:
		cov.WeaponByOwner++
	case armeParDernierTir:
		cov.WeaponByLastShot++
	default:
		cov.WeaponNone++
	}
	if desaccordDuTir(id, src, dernier, aTir) {
		cov.WeaponShotDisagrees++
	}
}

// poserLesTouches publie les calques : seulement quand les messages de dégât ont été lus, et APRES le roster et ses
// présences, les pistes dont il tire les xuids, et la couverture qu'il complète.
func (a *assemblage) poserLesTouches() {
	if !a.opt.Damages.Read {
		return
	}
	in := a.opt.Damages
	in.Vehicles = a.doc.Vehicles
	in.Creations, in.CreationsLues, in.Bursts = a.doc.ProjectileCreations, a.opt.ProjectileCreations.Stats.Scanned, a.doc.Bursts
	in.RandomStarts, in.replis = a.opt.RandomStarts, a.opt.Fallbacks
	if res := entryResolverOf(a.opt); res != nil && a.opt.Score != nil {
		in.TirsDuTableau = res.ShotsFiredWrites(a.opt.Score.Records)
	}
	axe := axeDeFrames{a.origin, a.step, a.doc.FrameCount}
	if in.TirsDuTableau != nil {
		in.munitions = a.munitionsTenuesParJoueur(axe)
	}
	hits, damages, stats, horsPiste, cov := buildHits(in, a.tirsDuCombat(), a.doc.Roster, a.doc.Tracks, axe)
	a.doc.Hits, a.doc.Damage, a.doc.ShotStats, a.doc.OffUnitDamage = hits, damages, stats, horsPiste
	a.doc.Coverage.Hits = &cov
}

// formaterLEffet écrit l'identifiant d'un effet de dégât : huit chiffres hexadécimaux.
func formaterLEffet(tag uint32) string { return fmt.Sprintf("%08x", tag) }
