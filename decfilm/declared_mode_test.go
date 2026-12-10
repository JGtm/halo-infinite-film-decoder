package decfilm_test

import (
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
)

// TestDeclaredModeOfLitLaVarianteDeLaBobine : la bobine du module porte une variante de drapeau ; sans categorie le
// mode vient des options du film, avec une categorie qui nomme un autre mode la categorie gagne et le conflit se dit.
// MUTATIONS — options non lues : mode vide, ROUGE ; categorie ignoree : ROUGE ; conflit tu : ROUGE.
func TestDeclaredModeOfLitLaVarianteDeLaBobine(t *testing.T) {
	d0 := chunk0DeLaBobine(t, "fb1a1a72")
	if len(decfilm.VariantOptionHashes(d0)) == 0 {
		t.Fatal("la bobine ne porte aucune option de variante")
	}
	m := decfilm.DeclaredModeOf(0, d0)
	t.Logf("mode de la bobine sans categorie : %+v", m)
	if m.Mode != decfilm.ModeCTF || m.Source != "variant_options" || m.Conflict {
		t.Errorf("sans categorie : %+v, attendu le drapeau par les options", m)
	}
	if c := decfilm.DeclaredModeOf(18, d0); c.Mode != decfilm.ModeOddball || c.Source != "category" || !c.Conflict || c.VariantMode != decfilm.ModeCTF {
		t.Errorf("categorie du crane : %+v", c)
	}
}

// TestDeclaredModeOfSansChunkLisible : un chunk 0 vide ou coupe ne donne que la categorie.
func TestDeclaredModeOfSansChunkLisible(t *testing.T) {
	if got := decfilm.VariantOptionHashes(nil); got != nil {
		t.Errorf("chunk vide : %v", got)
	}
	if m := decfilm.DeclaredModeOf(12, nil); m.Mode != decfilm.ModeKOTH || m.Source != "category" {
		t.Errorf("categorie seule : %+v", m)
	}
	if m := decfilm.DeclaredModeOf(0, chunk0DeLaBobine(t, "fb1a1a72")[:100]); m.Mode != "" || m.Source != "undeclared" {
		t.Errorf("chunk coupe sans categorie : %+v", m)
	}
}

// TestDeclaredMatchInfoRendLesInfosAvecUnBooleen : memes infos que ReadMatchInfo.
func TestDeclaredMatchInfoRendLesInfosAvecUnBooleen(t *testing.T) {
	d0 := chunk0DeLaBobine(t, "fb1a1a72")
	infos, ok := decfilm.DeclaredMatchInfo(d0)
	if !ok || infos.ScoreDeVictoire == nil || *infos.ScoreDeVictoire != 3 {
		t.Errorf("infos : %v %+v", ok, infos)
	}
	if _, ok := decfilm.DeclaredMatchInfo(d0[:100]); ok {
		t.Error("chunk coupe : infos rendues")
	}
	var _ *decfilm.DotationDeDepart = infos.Dotation
}
