package grammar

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// Un corps d'ancre qui porte une référence d'objet à la place d'une position est publié avec sa cible : le
// tir (corps léger) et l'accroche (étiquette 6) du crochet sur un objet. Le slot est la valeur de la
// référence plus la base 0x200 ; l'étiquette 1 (valeur interne inconnue) ne l'est pas.
func TestUnCorpsDAncreSurObjetEstPublieAvecSaCible(t *testing.T) {
	ref := AbilityAnchorRef{Present: true, Val: 893, Tail: 1}
	tir := AbilityNonPredictedState{Reference: true, Ref: ref, Inner: anchorInnerLight}
	var r types.GrappleRead
	if !corpsDeGrappin(tir, &r) || r.Heavy || !r.HasTarget || r.TargetSlot != 0x200+893 || r.TargetGen != 1 {
		t.Fatalf("tir sur objet : %+v", r)
	}
	r = types.GrappleRead{}
	acc := AbilityNonPredictedState{Reference: true, Ref: ref, Inner: anchorInnerObjectAttach}
	if !corpsDeGrappin(acc, &r) || !r.Heavy || r.TargetSlot != 1405 {
		t.Fatalf("accroche sur objet : %+v", r)
	}
	r = types.GrappleRead{}
	if corpsDeGrappin(AbilityNonPredictedState{Reference: true, Ref: ref, Inner: 0}, &r) {
		t.Errorf("l'étiquette 1 est publiée : %+v", r)
	}
	// Une position garde la voie historique, sans cible ; ni position ni référence : rien.
	r = types.GrappleRead{}
	pt := AbilityNonPredictedState{PosCarte: true, PosQ: [3]uint32{1, 2, 3}, Inner: anchorInnerHeavy}
	if !corpsDeGrappin(pt, &r) || r.HasTarget || !r.Heavy || r.PosQ != [3]uint32{1, 2, 3} {
		t.Errorf("point : %+v", r)
	}
	if corpsDeGrappin(AbilityNonPredictedState{}, &types.GrappleRead{}) {
		t.Error("un corps sans ancre est publié")
	}
}
