package grammar

// rejet_objet_du_monde.go — LE REJET RAPIDE DES BALAYAGES D OBJETS DU MONDE : les bits fixes de
// l en-tete d un record DELTA ([worldObjectHeaderBits]) se jugent sur une seule fenetre, avant toute
// autre lecture. Il n ecarte QUE ce que [matchWorldObjectRecord] refuse : la reconnaissance, elle,
// reste la sienne.

// Les bits fixes d un en-tete d objet du monde, a leur place dans une fenetre dont le bit de tete est
// le prefixe : prefixe (1), slot, generation, porte de masque (nulle), nombre de composants.
const (
	objetPrefixe  = uint64(1) << 63
	objetNombre   = uint64(1<<worldObjectCountBits-1) << (64 - worldObjectHeaderBits)
	objetPorte    = uint64(1<<worldObjectGateBits-1) << (64 - worldObjectHeaderBits + worldObjectCountBits)
	objetSlotBits = 64 - prefixeDeltaBits - handleSlotBits // decalage du slot
)

// formeDEnTeteDObjet juge les [worldObjectHeaderBits] bits de tete de la fenetre `w` : prefixe DELTA,
// porte de masque nulle et nombre de composants non nul. Elle rend le slot lu.
func formeDEnTeteDObjet(w uint64) (slot uint32, ok bool) {
	slot = uint32(w>>objetSlotBits) & (1<<handleSlotBits - 1) //nolint:gosec // 13 bits
	return slot, w&(objetPrefixe|objetPorte) == objetPrefixe && w&objetNombre != 0
}

// bandeFigee est une bande de slots et sa forme en tableau dense, lue a chaque position de bit.
//
// LE TABLEAU EST UNE COPIE PRISE A LA CONSTRUCTION ([figerLaBande]) : la table ne doit plus changer
// ensuite. Les balayages la construisent une fois leur bande arretee et ne l ecrivent jamais.
type bandeFigee struct {
	slots map[uint32]bool
	dense [1 << handleSlotBits]bool
}

// figerLaBande prend la copie dense de `band`. Un slot plus large que le handle n est jamais lu.
func figerLaBande(band map[uint32]bool) *bandeFigee {
	b := &bandeFigee{slots: band}
	for slot, dedans := range band {
		if slot < uint32(len(b.dense)) {
			b.dense[slot] = dedans
		}
	}
	return b
}

// ecarte dit que la fenetre `w` ([source.Fenetre]) ne peut pas ouvrir un record de la bande. Il
// n ecarte que ce que [matchWorldObjectRecord] refuse ; la ou la fenetre n est pas lisible (fin de
// tampon), c est lui qui juge seul.
func (b *bandeFigee) ecarte(w uint64) bool {
	slot, forme := formeDEnTeteDObjet(w)
	return !forme || !b.dense[slot]
}
