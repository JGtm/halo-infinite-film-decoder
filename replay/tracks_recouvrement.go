package replay

// tracks_recouvrement.go — DEUX PISTES D'UN MEME SLOT NE SE RECOUVRENT JAMAIS.
//
// Une fin de vie qui suit le dernier point (mort écrite, présence à la fin, tir du même corps) se
// borne par l'OUVERTURE que le registre donne à la vie suivante. Or la piste suivante commence à
// son PREMIER POINT publié, qui peut précéder cette ouverture : le corps se réplique avant que le
// film l'ouvre. Une fin allongée jusqu'à l'ouverture passerait alors sur la piste suivante.
// Le bornage ci-dessous se fait donc sur les pistes publiées, la seule chose que le client voit.

// publierEtBorner publie les vies, ramène chaque fin de vie avant la piste suivante du même slot et
// rend la couverture complétée de ce bornage.
func (in decoupeDesTraces) publierEtBorner(order []uint32, accs map[uint32]*accDeSlot,
	bornes map[uint32][]lifeSpan, cov TrackCoverage) ([]Track, TrackCoverage) {
	tracks := in.publierLesVies(order, accs, bornes, &cov)
	cov.EndsBounded, cov.Overlaps = bornerLesFins(tracks)
	return tracks, cov
}

// bornerLesFins ramène la fin de chaque piste à la frame qui précède le premier point de la piste
// suivante du même slot, sans jamais la ramener avant son propre dernier point. Les pistes d'un slot
// se suivent dans l'ordre chronologique. Rend le nombre de fins ramenées et le nombre de paires qui
// se recouvrent encore (le dernier point d'une piste n'est pas avant le début de la suivante).
func bornerLesFins(tracks []Track) (bornees, recouvrements int) {
	for i := 0; i+1 < len(tracks); i++ {
		a, b := &tracks[i], tracks[i+1]
		if a.Slot != b.Slot || a.EndFrame < b.StartFrame {
			continue
		}
		fin := max(a.Points[len(a.Points)-1].T, b.StartFrame-1)
		if fin < a.EndFrame {
			a.EndFrame = fin
			bornees++
		}
		if a.EndFrame >= b.StartFrame {
			recouvrements++
		}
	}
	return bornees, recouvrements
}
