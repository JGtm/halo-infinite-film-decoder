package grammar

import (
	"math/bits"

	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

// en_tete_new_recherche.go : LA RECHERCHE DES EN-TETES DE CREATION CANDIDATS, PAR MOTS DE 64 BITS.
//
// Les balayages de creation (biped_creation.go) essaient un en-tete NEW a CHAQUE bit du payload ; la reconnaissance
// ([archetypeDeLEnTeteNEW]) ne laisse passer qu un bit sur 512 environ (le prefixe `001` puis le typeIndex a un decalage
// fixe). [prochaineEnTeteNEW] rend le meme ensemble de positions sans lire chaque bit : un mot de 64 bits couvre jusqu a 41
// positions, le prefixe et les six bits du typeIndex se testent sur toutes en parallele, et seuls les candidats restants
// passent par le reste de la reconnaissance. L ensemble des positions rendues est celui du balayage bit a bit
// (TestProchaineEnTeteNEWEgaleLeBalayageBitABit).

// prochaineEnTeteNEW rend la plus petite position q de [p, haut] dont [archetypeDeLEnTeteNEW] lit le typeIndex `ti`, et
// haut+1 quand il n y en a aucune. Toute position de l intervalle tient dans le payload (haut <= len(pay)*8 - woNewHeaderBits).
func prochaineEnTeteNEW(pay []byte, p, haut int, ti uint32) int {
	const decalageTI = woNewTypeBits + woNewSlotBits + woNewGenBits
	for p <= haut {
		i := p >> 3
		if i+8 > len(pay) {
			break
		}
		sh := uint(p & 7)
		w := source.U64BE(pay, i) << sh  // le bit p en tete ; 64-sh bits lisibles
		pos := 65 - woNewHeaderBits - sh // positions dont l en-tete tient dans le mot
		m := ^w & ^(w << 1) & (w << 2)   // prefixe `0`, `01` : bits s, s+1, s+2 = 0, 0, 1
		for k := range uint(woNewTIBits) {
			x := w << (decalageTI + k) // le bit du typeIndex a son rang k, pour chaque position s
			if ti>>(woNewTIBits-1-k)&1 == 1 {
				m &= x
			} else {
				m &^= x
			}
		}
		m &= ^uint64(0) << (64 - pos)
		if m != 0 {
			if q := p + bits.LeadingZeros64(m); q <= haut {
				return q
			}
			return haut + 1
		}
		p += int(pos)
	}
	for ; p <= haut; p++ { // queue du payload : moins de huit octets lisibles, la reconnaissance bit a bit
		if lu, ok := archetypeDeLEnTeteNEW(pay, p); ok && lu == ti {
			return p
		}
	}
	return haut + 1
}
