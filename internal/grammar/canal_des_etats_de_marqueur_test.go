package grammar

import (
	"reflect"
	"testing"
)

// ecrireGroupeDEtats ecrit un groupe d etats visuels tel que le jeu le lit : presence, nom, bloc de filtres
// (masque, drapeau, une clause par entree), etat, un mot par filtre present, trois bits d ordre par filtre.
// `clauses` : le tag de chaque clause, sa negation et sa valeur (4 bits pour une equipe, 32 pour un masque de joueurs).
type clauseEcrite struct {
	tag  uint64
	nie  bool
	vale uint64
}

func ecrireGroupeDEtats(w *bitw, nom, etat uint32, clauses []clauseEcrite) {
	w.put(1, 1)
	w.put(uint64(nom), 32)
	var masque uint64
	for i := range clauses {
		masque |= 1 << uint(i)
	}
	w.put(masque, navpointFilterMaskBits)
	w.put(0, 1)
	for _, c := range clauses {
		w.put(c.tag, navpointFilterTagBits)
		w.put(b2u(c.nie), 1)
		switch c.tag {
		case navpointFilterTagEnumA:
			w.put(c.vale, navpointFilterTagEnumBits)
		case navpointFilterTagMask:
			w.put(c.vale, navpointFilterTagMaskBits)
		}
	}
	w.put(uint64(etat), 32)
	for range clauses {
		w.put(0, 32) // un mot par filtre present
	}
	for range clauses {
		w.put(0, 3) // une entree d ordre par filtre present
	}
}

func b2u(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// La valeur d un groupe : son nom, son etat et l equipe de la PREMIERE clause d equipe non niee (la valeur ecrite est
// l indice plus un). Les bits consommes sont ceux de la traversee de production.
func TestDecodeNavpointStateGroup(t *testing.T) {
	const nom, etat = 0x29460f42, 0x3c2569b2
	cas := []struct {
		nom      string
		clauses  []clauseEcrite
		attendue EquipeDeFiltre
	}{
		{"une equipe", []clauseEcrite{{navpointFilterTagEnumA, false, 2}}, 1},
		{"equipe zero", []clauseEcrite{{navpointFilterTagEnumA, false, 1}}, 0},
		{"aucune clause", nil, AucuneEquipeDeFiltre},
		{"valeur ecrite zero : aucune equipe", []clauseEcrite{{navpointFilterTagEnumA, false, 0}}, AucuneEquipeDeFiltre},
		{"clause niee ignoree", []clauseEcrite{{navpointFilterTagEnumA, true, 2}}, AucuneEquipeDeFiltre},
		{"la premiere decide", []clauseEcrite{{navpointFilterTagEnumA, false, 0}, {navpointFilterTagEnumA, false, 2}},
			AucuneEquipeDeFiltre},
		{"apres un masque de joueurs", []clauseEcrite{{navpointFilterTagMask, false, 0x30}, {navpointFilterTagEnumA, false, 3}}, 2},
	}
	for _, c := range cas {
		var w bitw
		ecrireGroupeDEtats(&w, nom, etat, c.clauses)
		w.put(0b101, 3) // la suite du flux : rien n y est consomme
		br := LecteurSur(w.buf)
		g, ok := decodeNavpointStateGroup(br)
		if !ok {
			t.Fatalf("%s : lecture refusee", c.nom)
		}
		want := NavpointStateGroup{Set: true, Name: nom, State: etat, Team: c.attendue}
		if g != want {
			t.Errorf("%s : %+v, attendu %+v", c.nom, g, want)
		}
		if br.BitPos() != w.n-3 {
			t.Errorf("%s : %d bits lus, %d ecrits", c.nom, br.BitPos(), w.n-3)
		}
		// La traversee de production consomme exactement les memes bits.
		prod := LecteurSur(w.buf)
		if !consumeNavpointVisualStateGroup(prod) || prod.BitPos() != br.BitPos() {
			t.Errorf("%s : la traversee lit %d bits, la capture %d", c.nom, prod.BitPos(), br.BitPos())
		}
	}
}

// Un groupe absent n est qu un bit, et le champ vaut « pas de groupe ».
func TestDecodeNavpointStateGroupAbsent(t *testing.T) {
	br := LecteurSur([]byte{0b01000000})
	g, ok := decodeNavpointStateGroup(br)
	if !ok || g.Set || g.Team != AucuneEquipeDeFiltre || br.BitPos() != 1 {
		t.Fatalf("groupe absent : %+v ok=%v pos=%d", g, ok, br.BitPos())
	}
}

// Un tag de filtre hors de la table arrete la lecture : le groupe n est pas rendu comme lu.
func TestDecodeNavpointStateGroupTagInconnu(t *testing.T) {
	var w bitw
	w.put(1, 1)
	w.put(7, 32)
	w.put(1, navpointFilterMaskBits)
	w.put(0, 1)
	w.put(15, navpointFilterTagBits)
	w.put(0, 64)
	if _, ok := decodeNavpointStateGroup(LecteurSur(w.buf)); ok {
		t.Fatal("un tag 15 ne revient pas chez le jeu : la lecture doit s arreter")
	}
}

// Le canal verse les groupes poses des records de marqueur, avec leur indice de groupe, et ignore les autres types
// d archetype, les composants non portes et les groupes absents.
func TestCanalDesEtatsDeMarqueur_Ranger(t *testing.T) {
	groupe := func(nom, etat uint32, eq EquipeDeFiltre) NavpointStateGroup {
		return NavpointStateGroup{Set: true, Name: nom, State: etat, Team: eq}
	}
	rec := &FrameRecord{Slot: 1701, ID: 1<<30 | 1701, DesyncAt: -1, Trace: EntityTrace{Comps: []CompResult{
		{Index: 0, Name: compNavpointSubType, Ported: true},
		{Index: 20, Name: compNavpointVisualStateGroups0, Ported: true, Payload: groupe(11, 12, 1)},
		{Index: 21, Name: compNavpointVisualStateGroups1, Ported: true, Payload: NavpointStateGroup{Team: AucuneEquipeDeFiltre}},
		{Index: 23, Name: compNavpointVisualStateGroups3, Ported: true, Payload: groupe(21, 22, AucuneEquipeDeFiltre)},
		{Index: 24, Name: compNavpointVisualStateGroups4, Ported: false, Payload: groupe(31, 32, 0)},
	}}}
	c := nouveauCanalDesEtatsDeMarqueur()
	if !c.ranger(5000, rec) {
		t.Fatal("le record porte des groupes")
	}
	want := []EtatDeMarqueurLu{
		{Slot: 1701, Gen: 1, TimestampUS: 5000, Group: 0, Name: 11, State: 12, Team: 1, Chained: true},
		{Slot: 1701, Gen: 1, TimestampUS: 5000, Group: 3, Name: 21, State: 22, Team: AucuneEquipeDeFiltre, Chained: true},
	}
	if !reflect.DeepEqual(c.lu.Lectures, want) {
		t.Errorf("lectures %+v, attendu %+v", c.lu.Lectures, want)
	}
	if c.ranger(1, &FrameRecord{Slot: 2, DesyncAt: -1, Trace: EntityTrace{Comps: []CompResult{{Index: 0, Name: compNavpointSubType, Ported: true}}}}) {
		t.Error("un record sans groupe ne compte pas")
	}
}

func TestNavpointStateGroupIndex(t *testing.T) {
	for i, n := range navpointStateGroupNames {
		if got := navpointStateGroupIndex(n); got != i {
			t.Errorf("%s : indice %d, attendu %d", n, got, i)
		}
	}
	if navpointStateGroupIndex(compNavpointSubType) != -1 {
		t.Error("un autre composant n est aucun groupe")
	}
}

// Les huit noms du canal sont exactement ceux que la couche de capture rend : un groupe ajoute a l un sans l autre
// ne serait jamais lu.
func TestCanalDesEtatsDeMarqueur_InteretsEtCapture(t *testing.T) {
	vus := map[string]bool{}
	for _, n := range captureNames {
		vus[n] = true
	}
	for _, it := range nouveauCanalDesEtatsDeMarqueur().Interets() {
		if it.TI != navpointRadialArchIndex || it.Phase != PhaseTrames || !vus[it.Composant] {
			t.Errorf("interet %+v : pas un composant capture de ti=12 dans les trames", it)
		}
	}
	if len(nouveauCanalDesEtatsDeMarqueur().Interets()) != len(navpointStateGroupNames) {
		t.Error("un interet par groupe")
	}
}
