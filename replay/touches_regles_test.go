package replay

import (
	"math"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Effets de la table (precisionrules/data/regles.tsv) et du catalogue, par ce qu'ils sont pour le compte des touches.
const (
	effetPlombs           = 0x2f9b7b5f
	effetRayonZone        = 0x17d6bd23
	effetRayonObjet       = 0x8b1f83ee
	effetCalcineur        = 0x13ff7bdf
	effetNeedle           = 0x0000d580
	effetNeedleClassique  = 0xec919da5
	effetNeedleExplosion  = 0x0000d57f
	effetNeedleExplosionB = 0x4a555df8
	effetDOT              = 0x7e6a7461
	effetMarteau          = 0x3e61899d
	effetEpee             = 0x594095ac
	effetMelee            = 0x000027cc
	effetRoquette         = 0x0c64b43f
	effetZoneCrem         = 0x0e7eac6d
	effetFlaque           = 0x1ed34604
)

// touchesPour compte les touches du message `degats` d'un joueur A (index 0) sur un film de 100 frames : la victime D (unite 5) est un
// joueur, l'unite 6 un bot, l'unite 40 un vehicule, toute autre un objet ; A tient l'unite 8.
func touchesPour(t *testing.T, degats []grammar.DegatLu, fiesta bool) (ShotStat, HitCoverage) {
	t.Helper()
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(5, xuidD, 0, finDesActions-1), pisteDeLaTouche(6, "", 0, finDesActions-1), pisteDeLaTouche(8, xuidA, 0, finDesActions-1),
		pisteDeLaTouche(30, xuidD, 80, 90)} // l'unite 30 n'a de piste qu'a la frame 80 a 90
	in := HitInput{Read: true, Messages: degats, Stats: grammar.StatsDegats{Trames: 1000, Terminees: 1000}, RandomStarts: fiesta,
		Vehicles: []VehicleTrack{{Slot: 40 + 512, Gen: 0, T0: 0, T1Max: finDesActions}}}
	_, _, stats, _, cov := buildHits(in, nil, rosterDesActions(), pistes, axe)
	for _, s := range stats {
		if s.XUID == xuidA {
			return s, cov
		}
	}
	return ShotStat{}, cov
}

func touches(s ShotStat) (hits, approx float64) {
	for _, w := range s.Weapons {
		hits += w.Hits
		approx += w.HitsApprox
	}
	return
}

func egal(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// TestRegleDesTouchesPhysique : une touche par message sur un bipede, hors Fiesta ; chaque ligne dit ce qui compte et ce qui ne compte pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : dedupliquer les coups directs ; ne pas dedupliquer les plombs, les zones ou les groupes ; compter la
// melee, les grenades, l'epee, le degat continu, l'impact direct de roquette, un degat sur soi ou apres la fin ; ne pas compter un bot ou un
// corps hors de sa vie.
func TestRegleDesTouchesPhysique(t *testing.T) {
	ts := instantDeLaFrame(10)
	d := func(ts uint64, tag uint32, victime uint16) grammar.DegatLu { return degatDeTest(ts, tag, 0, victime) }
	cas := []struct {
		nom    string
		degats []grammar.DegatLu
		want   float64
	}{
		{"un coup direct", []grammar.DegatLu{d(ts, effetArme, 5)}, 1},
		{"un coup direct ecrit deux fois compte deux fois", []grammar.DegatLu{d(ts, effetArme, 5), d(ts, effetArme, 5)}, 2},
		{"des plombs : une par victime et par instant", []grammar.DegatLu{d(ts, effetPlombs, 5), d(ts, effetPlombs, 5), d(ts, effetPlombs, 5)}, 1},
		{"des plombs a deux instants", []grammar.DegatLu{d(ts, effetPlombs, 5), d(ts+1, effetPlombs, 5)}, 2},
		{"une zone ecrite deux fois", []grammar.DegatLu{d(ts, effetZoneCrem, 5), d(ts, effetZoneCrem, 5)}, 1},
		{"un bot est un bipede", []grammar.DegatLu{d(ts, effetArme, 6)}, 1},
		{"un corps hors de sa vie publiee compte", []grammar.DegatLu{d(ts, effetArme, 30)}, 1},
		{"la melee ne compte pas", []grammar.DegatLu{d(ts, effetMelee, 5)}, 0},
		{"l'epee ne compte pas", []grammar.DegatLu{d(ts, effetEpee, 5)}, 0},
		{"une grenade ne compte pas", []grammar.DegatLu{d(ts, effetGrenade, 5)}, 0},
		{"le degat continu ne compte pas", []grammar.DegatLu{d(ts, effetDOT, 5)}, 0},
		{"l'impact direct de roquette ne compte pas", []grammar.DegatLu{d(ts, effetRoquette, 5)}, 0},
		{"un degat sur soi ne compte pas", []grammar.DegatLu{d(ts, effetArme, 8)}, 0},
		{"le Marteau compte une fois sur un bipede", []grammar.DegatLu{d(ts, effetMarteau, 5), d(ts, effetMarteau, 5)}, 1},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			s, _ := touchesPour(t, c.degats, false)
			hits, approx := touches(s)
			if !egal(hits, c.want) || approx != 0 {
				t.Errorf("%v touche(s) dont %v approximative(s), attendu %v et 0", hits, approx, c.want)
			}
			if s.Hits != int(math.Round(c.want)) {
				t.Errorf("Hits %d, attendu %d (la somme arrondie)", s.Hits, int(math.Round(c.want)))
			}
		})
	}
}

// TestCoefficientsAjustesDesModesAArmesAleatoires : en mode a armes aleatoires, la touche d'un groupe vaut son coefficient et est approximative ;
// hors de ce mode, elle vaut la physique ; un groupe que la mesure n'ajuste pas reste physique meme en Fiesta.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : appliquer les coefficients hors Fiesta ; oublier de marquer l'approximation ; marquer une touche
// physique.
func TestCoefficientsAjustesDesModesAArmesAleatoires(t *testing.T) {
	ts := instantDeLaFrame(10)
	cas := []struct {
		nom          string
		tag          uint32
		fiesta, base float64
	}{
		{"Rayon", effetRayonZone, 1.08, 1}, {"flaque du Ravageur", effetFlaque, 0.4, 0}, {"Marteau", effetMarteau, 0.8, 1},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			s, _ := touchesPour(t, []grammar.DegatLu{degatDeTest(ts, c.tag, 0, 5)}, true)
			if h, ap := touches(s); !egal(h, c.fiesta) || !egal(ap, c.fiesta) {
				t.Errorf("Fiesta : %v dont %v approximative(s), attendu %v partout", h, ap, c.fiesta)
			}
			s, _ = touchesPour(t, []grammar.DegatLu{degatDeTest(ts, c.tag, 0, 5)}, false)
			if h, ap := touches(s); !egal(h, c.base) || ap != 0 {
				t.Errorf("hors Fiesta : %v dont %v approximative(s), attendu %v et 0", h, ap, c.base)
			}
		})
	}
	s, _ := touchesPour(t, []grammar.DegatLu{degatDeTest(ts, effetZoneCrem, 0, 5)}, true)
	if h, ap := touches(s); !egal(h, 1) || ap != 0 {
		t.Errorf("zone du Cremateur en Fiesta : %v dont %v approximative(s), attendu 1 et 0 : la mesure ne l'ajuste pas", h, ap)
	}
}

// TestTouchesSurObjetEtVehicule : un coup direct sur un objet ou un vehicule compte le coefficient de sa categorie, approximatif, tous modes ;
// une zone, des plombs ou le Marteau sur un objet ne comptent pas.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter une zone sur un objet ; oublier le marquage ; confondre les categories.
func TestTouchesSurObjetEtVehicule(t *testing.T) {
	ts := instantDeLaFrame(10)
	cas := []struct {
		nom    string
		tag    uint32
		unite  uint16
		want   float64
		compte bool
	}{
		{"arme tenue sur un objet", effetBandit, 90, 0.7, true},
		{"arme tenue sur un vehicule", effetBandit, 40, 0.9, true},
		{"Rayon sur un objet", effetRayonObjet, 90, 0.9, true},
		{"Calcineur sur un vehicule", effetCalcineur, 40, 0, true},
		{"arme de vehicule sur un objet", effetVehicule, 90, 0.5, true},
		{"zone sur un objet", effetZoneCrem, 90, 0, false},
		{"plombs sur un vehicule", effetPlombs, 40, 0, false},
		{"Marteau sur un objet", effetMarteau, 90, 0, false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			s, _ := touchesPour(t, []grammar.DegatLu{degatDeTest(ts, c.tag, 0, c.unite)}, false)
			h, ap := touches(s)
			if !egal(h, c.want) || !egal(ap, c.want) {
				t.Errorf("%v touche(s) dont %v approximative(s), attendu %v partout", h, ap, c.want)
			}
		})
	}
}

// TestLesTouchesSurUnBotSontPubliees : une touche sur un bot se publie avec le slot de sa piste et sans xuid de victime ; une touche d'un bot
// n'est pas publiee mais entre au bilan de sa fiche, entierement approximative.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : refuser la victime sans xuid ; perdre le slot ; ne pas ouvrir de fiche au bot qui touche.
func TestLesTouchesSurUnBotSontPubliees(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(6, "", 0, finDesActions-1), pisteDeLaTouche(5, xuidD, 0, finDesActions-1)}
	degats := []grammar.DegatLu{degatDeTest(instantDeLaFrame(10), effetArme, 0, 6), degatDeTest(instantDeLaFrame(11), effetArme, 3, 5)}
	in := HitInput{Read: true, Messages: degats, Stats: grammar.StatsDegats{Trames: 1000, Terminees: 1000}}
	hits, _, stats, _, cov := buildHits(in, nil, rosterDesActions(), pistes, axe)
	if len(hits) != 1 || hits[0].Victim != "" || hits[0].VictimSlot != 6+512 || hits[0].Shooter != xuidA || cov.BotVictims != 1 {
		t.Errorf("touches %+v (victimes bot %d), attendu une touche de A sur le slot 518", hits, cov.BotVictims)
	}
	var bot *ShotStat
	for i := range stats {
		if stats[i].Bot {
			bot = &stats[i]
		}
	}
	if bot == nil || bot.Hits != 1 || bot.Sufficient || len(bot.Weapons) != 1 || bot.Weapons[0].HitsApprox != 1 {
		t.Errorf("fiche du bot %+v : une touche approximative attendue", bot)
	}
}

// TestLeCrematorDeFiestaCompteSesSecondaires : dans un mode a armes aleatoires, un joueur dont le primaire du Cremateur est celui de la
// variante compte 0,55 touche par secondaire cree, approximative ; hors de ces modes, ou avec le primaire des autres modes, aucune.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : compter hors Fiesta ; ne pas lire la variante ; ne pas marquer l'approximation.
func TestLeCrematorDeFiestaCompteSesSecondaires(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	cas := []struct {
		nom      string
		primaire string
		fiesta   bool
		want     float64
	}{{"Fiesta", "218acc87", true, 1.1}, {"hors Fiesta", "218acc87", false, 0}, {"autre variante", "83314c19", true, 0}}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			in := HitInput{Read: true, RandomStarts: c.fiesta, CreationsLues: true, Creations: []ProjectileCreation{
				creationDocDeTest(1, c.primaire, xuidA), creationDocDeTest(5, "95c04ef6", xuidA), creationDocDeTest(6, "95c04ef6", xuidA)}}
			_, _, stats, _, _ := buildHits(in, nil, rosterDesActions(), nil, axe)
			var h, ap float64
			for _, s := range stats {
				if s.XUID == xuidA {
					h, ap = touches(s)
				}
			}
			if !egal(h, c.want) || !egal(ap, c.want) {
				t.Errorf("%v touche(s) dont %v approximative(s), attendu %v partout", h, ap, c.want)
			}
		})
	}
}

// TestApresLaQueueDuFilmAucuneTouche : un message a partir de la fin du film moins la queue (7,557 s) ne compte pas, quel que soit le mode.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ne pas couper ; couper une touche d'avant la queue.
func TestApresLaQueueDuFilmAucuneTouche(t *testing.T) {
	const frames, pas = 1000, 33_000
	axe := axeDeFrames{origin: origineDesActions, step: pas, frames: frames}
	roster := []RosterEntry{{XUID: xuidA, FilmIndex: 0, Presence: presenceDesActions(0, frames-1)}}
	pistes := []Track{pisteDeLaTouche(5, xuidD, 0, frames-1)}
	degats := []grammar.DegatLu{degatDeTest(origineDesActions+770*pas, effetArme, 0, 5), degatDeTest(origineDesActions+772*pas, effetArme, 0, 5)}
	_, _, stats, _, _ := buildHits(HitInput{Read: true, Messages: degats, Stats: grammar.StatsDegats{Trames: 1000, Terminees: 1000}}, nil, roster, pistes, axe)
	if len(stats) != 1 || stats[0].Hits != 1 {
		t.Errorf("bilan %+v, attendu une seule touche (celle d'avant la queue)", stats)
	}
}

// TestTouchesSurUnObjetSelonSaNature : un coup direct sur un objet dont le film ecrit la creation compte le coefficient de sa famille
// (table `cible`), approximatif ; sans creation lue, le coefficient general de l'objet.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer la creation ; prendre la derniere creation d'une autre cle.
func TestTouchesSurUnObjetSelonSaNature(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	pistes := []Track{pisteDeLaTouche(5, xuidD, 0, finDesActions-1)}
	objets := []types.ObjectCreation{{Life: types.LifeKey{Slot: 90 + 512}, TimestampUS: origineDesActions, Archetype: grammar.EquipmentTypeIndex}}
	cas := map[string]struct {
		unite uint16
		want  float64
	}{"equipement dont la creation est lue": {90, 1}, "objet sans creation lue": {91, 0.7}}
	for nom, c := range cas {
		in := HitInput{Read: true, Messages: []grammar.DegatLu{degatDeTest(instantDeLaFrame(10), effetBandit, 0, c.unite)}, Objects: objets,
			Stats: grammar.StatsDegats{Trames: 1000, Terminees: 1000}}
		_, _, stats, _, _ := buildHits(in, nil, rosterDesActions(), pistes, axe)
		var h, ap float64
		for _, s := range stats {
			if s.XUID == xuidA {
				h, ap = touches(s)
			}
		}
		if !egal(h, c.want) || !egal(ap, c.want) {
			t.Errorf("%s : %v touche(s) dont %v approximative(s), attendu %v partout", nom, h, ap, c.want)
		}
	}
}

// TestLesTouchesDuNeedler : une touche par message d'aiguille sur un joueur, dans tous les modes, sans coefficient ; l'explosion des
// aiguilles ne compte pas, une aiguille sur un objet ou un vehicule non plus.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : dedupliquer deux aiguilles du meme instant ; appliquer le coefficient de Fiesta ; compter une
// explosion ; compter une aiguille sur un objet ou un vehicule.
func TestLesTouchesDuNeedler(t *testing.T) {
	ts := instantDeLaFrame(10)
	d := func(tag uint32, victime uint16) grammar.DegatLu { return degatDeTest(ts, tag, 0, victime) }
	cas := []struct {
		nom    string
		degats []grammar.DegatLu
		want   float64
	}{
		{"deux aiguilles du meme instant sur un joueur", []grammar.DegatLu{d(effetNeedleClassique, 5), d(effetNeedleClassique, 5)}, 2},
		{"une aiguille de Fiesta sur un joueur", []grammar.DegatLu{d(effetNeedle, 5)}, 1},
		{"l'explosion des aiguilles", []grammar.DegatLu{d(effetNeedleExplosion, 5), d(effetNeedleExplosionB, 5)}, 0},
		{"une aiguille sur un objet", []grammar.DegatLu{d(effetNeedle, 20)}, 0},
		{"une aiguille sur un vehicule", []grammar.DegatLu{d(effetNeedleClassique, 40)}, 0},
	}
	for _, fiesta := range []bool{false, true} {
		for _, c := range cas {
			s, _ := touchesPour(t, c.degats, fiesta)
			if h, ap := touches(s); !egal(h, c.want) || ap != 0 {
				t.Errorf("Fiesta %v, %s : %v touche(s) dont %v approximative(s), attendu %v et 0", fiesta, c.nom, h, ap, c.want)
			}
		}
	}
}
