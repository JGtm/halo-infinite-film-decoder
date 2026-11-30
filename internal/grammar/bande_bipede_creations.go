package grammar

// bande_bipede_creations.go : LA BANDE DES SLOTS BIPEDES, PROLONGEE PAR LES CREATIONS QUE LE FILM ECRIT.
//
// # LE DEFAUT, MESURE
//
// [bipedSlotBand] releve la bande aux images-cles. Les slots des corps se donnent dans l'ordre : un
// corps prend le slot qui suit le dernier alloue. Un corps cree en cours de morceau, apres la derniere
// image-cle relevee, porte donc un slot au-dela du plus grand slot vu, hors de la bande : ni son
// record de creation ni ses positions ne se lisent, et sa vie n'existe pas dans le document, ni la fin
// du film quand il est le dernier a bouger. Mesure sur le rejeu `220c00a6` : la bande va de 512 a 609 ;
// le dernier corps d'un joueur, cree 230 trames avant la fin du film, a un slot au-dela, et le joueur
// compte 8 morts pour 7 vies. Sur `233e34b9`, six vies manquent et l'axe de frames s'arrete 226 trames
// avant la fin du film. Au parc de 1 457 rejeux, 16 morts de 16 films sont dans ce cas (leur film a
// autant de corps que de vies publiees).
//
// # LA REGLE
//
// Le film ecrit le record de creation de chaque corps ; sa signature (43 bits determines) est celle
// d'un corps ; le temoin fantome de biped_creation.go mesure zero lecture sur une bande de slots qu'aucun
// bipede n'occupe. Les creations se cherchent donc
// sur la bande prolongee de [bipedBandeFenetreCreations] slots au-dela du plus grand slot vu, et la
// bande ne s'etend que jusqu'au plus grand slot dont une creation est ACCEPTEE : la fenetre dit ou
// chercher, elle ne decide rien. Sans creation lue au-dela (films dont aucune creation ne se lit compris),
// la bande est celle des images-cles, inchangee.

// bipedBandeFenetreCreations est le nombre de slots, au-dela du plus grand slot releve aux
// images-cles, ou une creation de corps se cherche. C'est une borne de recherche : seuls les slots
// dont une creation est acceptee entrent dans la bande.
const bipedBandeFenetreCreations = 64

// bandeBipedeEtendue prolonge `band` jusqu'au plus grand slot dont le film ecrit une creation de bipede
// au-dela de son maximum. Les slots intermediaires entrent aussi : la bande est contigue.
func bandeBipedeEtendue(fc *FilmContext, band SlotBand) SlotBand {
	return prolongerLaBande(band, func(large SlotBand) ([]BipedCreation, error) {
		creations, _, err := ScanBipedCreationsForBand(fc, large)
		return creations, err
	})
}

// prolongerLaBande est [bandeBipedeEtendue] sur un balayage donne : `balayer` rend les creations
// acceptees sur la bande qu'on lui passe (la bande de depart et sa fenetre de recherche).
func prolongerLaBande(band SlotBand, balayer func(SlotBand) ([]BipedCreation, error)) SlotBand {
	slots := band.Slots()
	if len(slots) == 0 {
		return band
	}
	maxi := slots[len(slots)-1]
	large := make(map[uint32]bool, len(slots)+bipedBandeFenetreCreations)
	for _, s := range slots {
		large[s] = true
	}
	for i := uint32(1); i <= bipedBandeFenetreCreations; i++ {
		large[maxi+i] = true
	}
	creations, err := balayer(NewSlotBand(large))
	if err != nil {
		return band
	}
	haut := maxi
	for _, c := range creations {
		haut = max(haut, c.Slot)
	}
	if haut == maxi {
		return band
	}
	for s := maxi + 1; s <= haut; s++ {
		large[s] = true
	}
	for s := haut + 1; s <= maxi+bipedBandeFenetreCreations; s++ {
		delete(large, s)
	}
	return NewSlotBand(large)
}
