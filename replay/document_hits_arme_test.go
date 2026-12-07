package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
)

// Les effets et armes des tests (damageeffects/data/effects.tsv, damagetag/data/labels.tsv, filmshell/catalogue.go).
const (
	effetMA40        = 0x0000b238 // MA40 AR par son nom ; propriétaire : l'arme 00008595 et sa variante 48c19d2d
	effetMA5K        = 0x35e75533 // MA5K Avenger par son nom
	effetBandit      = 0xf3c1f9a8 // « Bandit Evo / M392 Bandit » : partagé
	effetNeedlerSeul = 0x240af52e // pas nommé par la table du décodeur ; propriétaire libfilmshell : le Needler
	effetAmbigu      = 0xb12fa3df // pas nommé ; propriétaire : deux armes (Cindershot et Heatwave) du catalogue
	effetPartage3    = 0xffebe84e // « Disruptor / Shock Rifle / Shock Rifle (Ranked) » : trois noms, pas une famille
	effetVehicule    = 0x0000563f // arme de véhicule : ni nom d'arme ni propriétaire

	armeMA40     = 0x48c19d2d42c9679f
	armeBR75     = 0x2b1824d542c9679f
	armeMA5KCat  = 0xf5c335dfe7232c0f // identifiant du catalogue
	armeMA5KFilm = 0xf5c335dfe7232c0b // identifiant que les films écrivent
	armeM392     = 0x2fb21c8742c9679f
	armeBanditEv = 0x6acdc44d42c9679f
	armeNeedler  = 0xb533957e42c9679f
	armeDisrupt  = 0x0000000042c9679f // sans importance : seul sa présence compte
)

// TestLArmeDUneTouche : l'ordre de D-6. Le nom de l'effet dans la table du décodeur d'abord, puis le propriétaire de
// libfilmshell, puis le dernier tir de l'auteur dans les deux secondes ; la comparaison se fait sur les 32 bits hauts de
// l'identifiant (le MA5K du catalogue et celui des films ne diffèrent que dessous), et l'identifiant publié est celui du
// tir quand l'arme du tir est la bonne (la forme que les films écrivent).
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : prendre le dernier tir avant l'effet ; comparer les 64 bits ; départager le
// Bandit par la famille avant l'arme du tir, ou par une arme du tir étrangère aux deux ; nommer une arme sur un effet à
// trois noms qui ne sont pas une famille ; publier l'identifiant du catalogue quand le tir porte celui des films ;
// choisir au hasard entre deux armes d'un propriétaire ambigu.
func TestLArmeDUneTouche(t *testing.T) {
	cas := []struct {
		nom     string
		tag     uint32
		tir     uint64 // 0 : aucun tir
		want    uint64
		source  sourceDeLArme
		desaccC bool // le tir et l'arme de l'effet divergent
	}{
		{"l'effet nomme l'arme, sans tir", effetMA40, 0, armeMA40, armeParEffet, false},
		{"l'effet l'emporte sur le dernier tir", effetMA40, armeBR75, armeMA40, armeParEffet, true},
		{"le tir de la même arme se publie tel que le film l'écrit", effetMA5K, armeMA5KFilm, armeMA5KFilm, armeParEffet, false},
		{"sans tir, l'identifiant du catalogue", effetMA5K, 0, armeMA5KCat, armeParEffet, false},
		{"Bandit : l'arme du tir départage (M392)", effetBandit, armeM392, armeM392, armeParEffet, false},
		{"Bandit : l'arme du tir départage (Evo)", effetBandit, armeBanditEv, armeBanditEv, armeParEffet, false},
		{"Bandit sans tir : la famille", effetBandit, 0, armeBanditEv, armeParEffet, false},
		{"Bandit, tir d'une arme étrangère : la famille", effetBandit, armeMA40, armeBanditEv, armeParEffet, true},
		{"le propriétaire, sans nom d'arme", effetNeedlerSeul, 0, armeNeedler, armeParProprietaire, false},
		{"le propriétaire l'emporte sur le dernier tir", effetNeedlerSeul, armeMA40, armeNeedler, armeParProprietaire, true},
		{"propriétaire ambigu, un tir : le tir", effetAmbigu, armeMA40, armeMA40, armeParDernierTir, false},
		{"propriétaire ambigu, aucun tir : rien", effetAmbigu, 0, 0, armeAucune, false},
		{"trois noms qui ne sont pas une famille : le tir", effetPartage3, armeDisrupt, armeDisrupt, armeParDernierTir, false},
		{"trois noms, aucun tir : rien", effetPartage3, 0, 0, armeAucune, false},
		{"arme de véhicule : le tir", effetVehicule, armeBR75, armeBR75, armeParDernierTir, false},
		{"effet inconnu, aucun tir : rien", 0x12345678, 0, 0, armeAucune, false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			got, src := armeDeLaTouche(c.tag, c.tir, c.tir != 0)
			if got != c.want || src != c.source {
				t.Errorf("arme %016x par %v, attendu %016x par %v", got, src, c.want, c.source)
			}
			if d := desaccordDuTir(got, src, c.tir, c.tir != 0); d != c.desaccC {
				t.Errorf("désaccord avec le tir = %v, attendu %v", d, c.desaccC)
			}
		})
	}
}

// TestLesTouchesPortentLArmeDeLEffetEtSesCompteurs : de bout en bout par [buildHits]. Une touche d'un effet nommé porte l'arme
// de l'effet même si le dernier tir est d'une autre arme (et le désaccord se compte) ; un effet partagé (Bandit) prend l'arme du
// tir quand elle est l'une des deux ; sans nom ni propriétaire, le dernier tir ; sans rien, pas d'arme. Les quatre sources
// partagent `published`.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer la source dans le compteur ; ne pas compter le désaccord ; publier l'arme du
// dernier tir quand l'effet nomme la sienne.
func TestLesTouchesPortentLArmeDeLEffetEtSesCompteurs(t *testing.T) {
	axe := axeDeFrames{origin: origineDesActions, step: pasDesActions, frames: finDesActions}
	roster := rosterDesActions()
	pistes := []Track{pisteDeLaTouche(5, xuidB, 0, finDesActions-1)}
	fire := []grammar.FireEvent{tirDeTest(0, 1, origineDesActions-1_000_000, armeBR75)}
	degats := []grammar.DegatLu{
		degatDeTest(instantDeLaFrame(2), effetMA40, 0, 5),        // l'effet nomme le MA40, le tir est un BR75
		degatDeTest(instantDeLaFrame(3), effetBandit, 0, 5),      // partagé, tir d'une arme étrangère : la famille
		degatDeTest(instantDeLaFrame(4), effetNeedlerSeul, 0, 5), // le propriétaire
		degatDeTest(instantDeLaFrame(5), effetVehicule, 0, 5),    // ni nom ni propriétaire : le dernier tir
		degatDeTest(instantDeLaFrame(90), effetVehicule, 0, 5),   // plus de deux secondes après le tir : rien
	}
	hits, _, _, _, cov := buildHits(HitInput{Read: true, Messages: degats}, fire, roster, pistes, axe)
	want := []string{"0x48C19D2D42C9679F", "0x6ACDC44D42C9679F", "0xB533957E42C9679F", "0x2B1824D542C9679F", ""}
	if len(hits) != len(want) {
		t.Fatalf("%d touche(s), attendu %d : %+v", len(hits), len(want), hits)
	}
	for i, w := range want {
		if hits[i].Weapon != w {
			t.Errorf("touche %d (effet %s) : arme %q, attendu %q", i, hits[i].Effect, hits[i].Weapon, w)
		}
	}
	got := [5]int{cov.WeaponByEffect, cov.WeaponByOwner, cov.WeaponByLastShot, cov.WeaponNone, cov.WeaponShotDisagrees}
	if got != [5]int{2, 1, 1, 1, 3} {
		t.Errorf("sources effet/propriétaire/dernier tir/aucune/désaccords = %v, attendu [2 1 1 1 3]", got)
	}
	if cov.WeaponByEffect+cov.WeaponByOwner+cov.WeaponByLastShot+cov.WeaponNone != cov.Published {
		t.Errorf("les quatre sources ne partagent pas les %d touches posées : %+v", cov.Published, cov)
	}
}
