package replay

// document_responsable.go — LE RESPONSABLE D UN DEGAT, avec ce que les pistes en disent : `damage[].by` et `offUnitDamage[].by`.

import "github.com/JGtm/halo-infinite-film-decoder/internal/grammar"

// issueDuResponsable dit ce que le message de dégât nomme comme responsable et ce que les pistes en savent à la frame du dégât.
type issueDuResponsable int

const (
	// responsableAucun : le message ne nomme pas de responsable.
	responsableAucun issueDuResponsable = iota
	// responsableVivant : une piste tient l unité responsable à cette frame.
	responsableVivant
	// responsableFini : aucune piste ne tient l unité à cette frame, mais une vie publiée de ce slot a commencé avant le dégât (le
	// lanceur est mort, son projectile ou son explosion frappe encore).
	responsableFini
	// responsableSansVie : le slot n a porté aucune vie publiée avant le dégât ; le slot n est pas publié.
	responsableSansVie
)

// responsableDuDegat rend le slot de piste que le message de dégât `d` nomme comme responsable à la frame `t`, et ce que les pistes en
// savent. Le slot se publie quand une vie publiée de ce slot a commencé au plus tard à `t`, même finie : un dégât posthume (grenade,
// projectile en vol) garde son responsable. Un slot qui n a jamais porté de vie publiée avant `t` ne se publie pas (0).
func (r resolveurDeTouches) responsableDuDegat(d grammar.DegatLu, t int) (uint32, issueDuResponsable) {
	if !d.AResponsable {
		return 0, responsableAucun
	}
	slot := uint32(d.Responsable) + decalageDesSlotsDUnite
	if _, piste := r.victime(d.Responsable, t); piste {
		return slot, responsableVivant
	}
	for _, tr := range r.tracks {
		if tr.Slot == slot && tr.StartFrame <= t {
			return slot, responsableFini
		}
	}
	return 0, responsableSansVie
}
