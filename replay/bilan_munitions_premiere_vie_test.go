package replay

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// rayonDuTest est le tag `weap` du Rayon de Sentinelle ; autreArmeDuTest une arme ordinaire.
const (
	rayonDuTest     uint32 = 0xa0955e9e
	autreArmeDuTest uint32 = 0x48c19d2d
)

// assemblageSansNaissance : un joueur dont la premiere vie n'a pas de dotation de naissance lue. Les images-cles admises nomment l'arme
// de ses emplacements ; l'axe des frames a un pas de 1000 us depuis l'origine 0.
func assemblageSansNaissance(imagesCles []types.KeyframeLoadout, creations []grammar.BipedCreation, reads []AmmoRead) *assemblage {
	a := &assemblage{origin: 0, step: 1000}
	a.opt.ProjectileCreations.Stats.Scanned = true
	a.opt.Loadouts, a.opt.BipedCreations = imagesCles, creations
	a.doc.FrameCount = 1000
	a.doc.Tracks = []Track{{Slot: 600, XUID: xuidA}}
	a.doc.AmmoReads = reads
	a.doc.Coverage = &Coverage{Hits: &HitCoverage{Frames: 1000}}
	a.doc.ShotStats = []ShotStat{{XUID: xuidA, Shots: 7, ShotEvents: 7, Hits: 5, Messages: 5,
		Weapons: []WeaponStat{{Weapon: "0xA0955E9E42C9679F", Shots: 7, ShotsApprox: 7}}}}
	return a
}

func lectureDelta(t, valeur uint32) AmmoRead {
	return AmmoRead{T: int(t), Ms: int(t) * 10, Slot: 600, W: 0, Mag: mag(valeur), Src: GrenadeSrcDelta}
}

// TestLaPremiereVieSansNaissanceLitLArmeDeLImageCle : sans dotation de naissance, l'image-cle admise nomme l'arme de l'emplacement ; les
// baisses du chargeur qui la suivent sont des tirs du Rayon. Une image-cle qui redit le Rayon entre deux lectures ne coupe pas la baisse ;
// une image-cle sans emplacements (releve de la fenetre de bits) n'en dit rien ; la creation d'un nouveau corps remet l'emplacement a
// « aucune arme connue », et les baisses de l'arme de la vie suivante ne comptent pas au Rayon.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : ignorer les images-cles ; ouvrir un etat a chaque image-cle qui redit l'arme ; lire une
// image-cle sans emplacements ; oublier la remise a la creation.
func TestLaPremiereVieSansNaissanceLitLArmeDeLImageCle(t *testing.T) {
	image := func(us uint64, familles ...uint32) types.KeyframeLoadout {
		l := types.KeyframeLoadout{Slot: 600, TimestampUS: us, Families: familles}
		for i := range familles {
			l.Emplacements = append(l.Emplacements, i)
		}
		return l
	}
	images := []types.KeyframeLoadout{
		image(5_000, rayonDuTest, autreArmeDuTest),
		image(25_000, rayonDuTest, autreArmeDuTest),                          // redit le Rayon entre les lectures 20 et 30
		{Slot: 600, TimestampUS: 2_000, Families: []uint32{autreArmeDuTest}}, // fenetre : aucun emplacement
	}
	creations := []grammar.BipedCreation{{Slot: 600, TimestampUS: 50_000}}
	reads := []AmmoRead{
		lectureDelta(10, 250), lectureDelta(20, 240), lectureDelta(30, 228), // 22 tirs, dont 12 de part et d'autre de l'image-cle 25
		lectureDelta(60, 100), lectureDelta(70, 80), // vie suivante, arme inconnue : aucun tir du Rayon
	}
	a := assemblageSansNaissance(images, creations, reads)
	a.ajusterLesTirsParLesMunitions()
	s := a.doc.ShotStats[0]
	if len(s.Weapons) != 1 || s.Weapons[0].Shots != 22 || s.Weapons[0].ShotsApprox != 0 {
		t.Errorf("bilan %+v : 22 tirs exacts du Rayon attendus (250 -> 240 -> 228)", s.Weapons)
	}
}
