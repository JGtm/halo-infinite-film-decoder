package grammar

import (
	"slices"
	"testing"
)

// vue_a_charge_activation_test.go — la charge du genre 30 (`biped_equipment_activation`) de la vue A, ecrite avec ses largeurs en
// litteraux. Chaque message est suivi d un genre 22 (dix bits) puis du terminateur : une charge lue a une autre largeur decale ces
// dix bits et la lecture ne s arrete plus au bit attendu.

// activationEnBits ecrit une charge du genre 30 dans l ordre du lecteur : poignee gardee, nom de variante (32 bits), mode (2 bits),
// quatorze bits, un drapeau puis ses trois bits s il est a zero, deux champs de quatre bits ; pour le mode 3, le drapeau de cible puis la
// cible (genre a deux bits, poignee, vecteur) ; enfin le drapeau de position et ses trois fois seize bits.
type activationEnBits struct {
	poignee, drapeau16, position bool
	mode                         uint64
	cible                        *cibleDActivation
}

// cibleDActivation est la cible d un mode 3 : genre 1 (poignee de categorie 1, sonde ou non, noeud ou non), genre 2 (poignee de
// categorie 2), vecteur nul ou quantifie.
type cibleDActivation struct {
	genre        uint64
	sonde, noeud bool
	vecteurNul   bool
}

func (a activationEnBits) ecrire(w *bitWriter) {
	w.bit(boolBit(a.poignee))
	if a.poignee {
		w.bits(0xdeadbeef, 32)
	}
	w.bits(0x734ac9f4, 32)
	w.bits(a.mode, 2)
	w.bits(0x3fff, 14)
	w.bit(boolBit(a.drapeau16))
	if !a.drapeau16 {
		w.bits(5, 3)
	}
	w.bits(9, 4)
	w.bits(3, 4)
	if a.mode == activationModeAvecLancer {
		w.bit(boolBit(a.cible != nil))
		if a.cible != nil {
			a.cible.ecrire(w)
		}
	}
	w.bit(boolBit(a.position))
	if a.position {
		w.bits(0x1234, 16)
		w.bits(0x5678, 16)
		w.bits(0x9abc, 16)
	}
}

func (c cibleDActivation) ecrire(w *bitWriter) {
	w.bits(c.genre, 2)
	switch c.genre {
	case genreCibleCategorie1:
		if c.sonde {
			w.bit(1)
			w.bits(0x1ab, 9)
		} else {
			w.bit(0)
			w.bits(0x1abc, 13)
		}
		w.bits(2, 2)
		w.bit(boolBit(c.noeud))
		if c.noeud {
			w.bits(0x2d, 6)
		}
	case genreCibleCategorie2:
		w.bits(0xab, int(varWidthBits(genreCibleCategorie2)))
		w.bits(1, 2)
	}
	if c.vecteurNul {
		w.bit(1)
	} else {
		w.bit(0)
		w.bits(0xabcde, 20)
		w.bits(0x2abc, 14)
	}
}

func boolBit(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// TestLaChargeDActivationDEquipementSeTraverseSurToutesSesBranches : la vue A s arrete sur le genre 30 d un build qui ne l etablit pas ;
// sur un build qui l etablit, la lecture traverse la charge sur chacune de ses branches et va jusqu au terminateur.
//
// MUTATIONS QUI DOIVENT LE FAIRE ROUGIR : la garde du profil retiree ; la poignee lue sans sa garde ; le nom de variante lu sur 31
// bits ; le drapeau de cible lu hors du mode 3 ; la cible de genre 1 lue sans sa sonde ; le vecteur nul lu comme quantifie ; la position
// lue sur deux fois seize bits.
func TestLaChargeDActivationDEquipementSeTraverseSurToutesSesBranches(t *testing.T) {
	cas := []struct {
		nom    string
		charge activationEnBits
	}{
		{"mode 0, sans poignee ni position", activationEnBits{mode: 0, drapeau16: true}},
		{"mode 1, poignee, drapeau a zero", activationEnBits{poignee: true, mode: 1}},
		{"mode 2, position", activationEnBits{mode: 2, drapeau16: true, position: true}},
		{"mode 3 sans cible", activationEnBits{mode: 3, drapeau16: true}},
		{"mode 3, cible de genre 1 large avec noeud", activationEnBits{mode: 3, cible: &cibleDActivation{genre: 1, noeud: true}}},
		{"mode 3, cible de genre 1 sondee sans noeud, vecteur nul", activationEnBits{mode: 3, cible: &cibleDActivation{genre: 1, sonde: true, vecteurNul: true}}},
		{"mode 3, cible de genre 2", activationEnBits{mode: 3, poignee: true, position: true, cible: &cibleDActivation{genre: 2}}},
		{"mode 3, cible de genre 0", activationEnBits{mode: 3, cible: &cibleDActivation{genre: 0, vecteurNul: true}}},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			var w bitWriter
			w.bit(1)
			w.ecrireEnTeteDeMessage(30)
			c.charge.ecrire(&w)
			fin := w.ecrireUnSuivant()
			if a := lireSous(w.buf, grammaireRecente()); a.Porte || !slices.Equal(a.Genres, []int{30}) {
				t.Errorf("build qui ne l etablit pas : vue A %+v, attendu un arret sur le genre 30", a)
			}
			g := grammaireRecente()
			g.activationDEquipement = true
			if a := lireSous(w.buf, g); !a.Porte || a.Fin != fin || !slices.Equal(a.Genres, []int{30, 22}) {
				t.Errorf("build qui l etablit : vue A %+v, attendu portee jusqu au bit %d avec les genres [30 22]", a, fin)
			}
		})
	}
}
