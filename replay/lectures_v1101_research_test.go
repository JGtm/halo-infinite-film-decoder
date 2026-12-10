//go:build research

package replay

// lectures_v1101_research_test.go : SONDES DU PARC SUR LES ETATS DE POSTURE DU BIPEDE (accroupi, glissade), un film a la fois.
// Un film n y figure que par son identifiant court ; aucun joueur n y est nomme.
//
//	composants  le build et les composants de posture que l archetype du bipede declare ;
//	masques     combien de records de bipede annoncent chacun d eux (un composant jamais annonce ne se lit pas) ;
//	enrichis    les composants annonces au moins trois fois plus souvent pendant une tenue de la commande d accroupi
//	            (`crouchCommand`), et pendant celles qui suivent un sprint (la glissade), que hors tenue : un composant
//	            qui porterait la posture le serait.
//
// Variables : V101_CHUNKS (dossier qui porte `<id>/chunk_*`), V101_FILMS (identifiants courts separes par des virgules),
// V101_SONDES (les sondes a jouer) ; pour `masques` et `enrichis` aussi V101_CATALOGUE (catalogue des bornes de carte) et
// V101_MODULES (fichier de lignes « identifiant court, module de carte »).
//
//	V101_CHUNKS=<dossier des films> V101_FILMS=<id8>,<id8> V101_SONDES=composants CGO_ENABLED=0 //	  go test -tags research -count=1 -v -run '^TestLecturesV1101$' ./replay/

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	lect "github.com/JGtm/halo-infinite-film-decoder/internal/grammar/lecture"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
)

// filmsDeLaSonde rend les dossiers de films demandes par V101_FILMS (prefixes), dans l'ordre demande.
func filmsDeLaSonde(t *testing.T) []string {
	t.Helper()
	racine := os.Getenv("V101_CHUNKS")
	if racine == "" {
		t.Skip("V101_CHUNKS absente")
	}
	var out []string
	for _, id := range strings.FieldsFunc(os.Getenv("V101_FILMS"), func(r rune) bool { return r == ',' || r == ' ' }) {
		m, _ := filepath.Glob(filepath.Join(racine, id+"*"))
		if len(m) != 1 {
			t.Fatalf("film %s : %d dossiers", id, len(m))
		}
		out = append(out, m[0])
	}
	return out
}

func TestLecturesV1101(t *testing.T) {
	sondes := os.Getenv("V101_SONDES")
	for _, dir := range filmsDeLaSonde(t) {
		id := filepath.Base(dir)[:8]
		film, err := source.LoadDir(dir, nil)
		if err != nil {
			t.Logf("film %s : illisible", id)
			continue
		}
		if strings.Contains(sondes, "composants") {
			sondeComposants(t, id, film)
		}
		if strings.Contains(sondes, "masques") {
			sondeMasques(t, id, film)
		}
		if strings.Contains(sondes, "enrichis") {
			sondeEnrichis(t, id, filepath.Base(dir), film)
		}
	}
}

// sondeComposants liste, par film, le build et les composants du bipede dont le nom parle de posture ou de mouvement.
func sondeComposants(t *testing.T, id string, film *source.Film) {
	reg, ok := grammar.FilmRegistryChunk(film)
	if !ok {
		t.Logf("film %s : sans registre", id)
		return
	}
	ident, _ := grammar.ReadFilmIdentity(reg)
	r, err := grammar.ParseRegistryChunk(reg)
	if err != nil {
		t.Logf("film %s : registre illisible", id)
		return
	}
	arch, ok := r.Archetype(grammar.BipedTypeIndex)
	if !ok {
		t.Logf("film %s : sans archetype bipede", id)
		return
	}
	var noms []string
	if os.Getenv("V101_TOUS") != "" {
		t.Logf("film %s : %s", id, strings.Join(arch.Components, " "))
	}
	for i, c := range arch.Components {
		l := strings.ToLower(c)
		if strings.Contains(l, "crouch") || strings.Contains(l, "slide") || strings.Contains(l, "mobil") || strings.Contains(l, "ability") ||
			strings.Contains(l, "posture") || strings.Contains(l, "action") || strings.Contains(l, "jump") {
			noms = append(noms, fmt.Sprintf("i%d=%s", i, c))
		}
	}
	t.Logf("film %s build %s : %d composants ; %s", id, ident.Build, len(arch.Components), strings.Join(noms, " "))
}

// entreeDeCarte rend l'entree de catalogue de la carte du film `id`, lue dans V101_MODULES (fichier de lignes id8 puis module).
func entreeDeCarte(t *testing.T, id string) profile.MapQuantEntry {
	t.Helper()
	cat, err := profile.LoadMapQuantCatalog(os.Getenv("V101_CATALOGUE"))
	if err != nil {
		t.Fatalf("catalogue : %v", err)
	}
	blob, err := os.ReadFile(os.Getenv("V101_MODULES"))
	if err != nil {
		t.Fatalf("modules : %v", err)
	}
	for _, l := range strings.Split(string(blob), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && f[0] == id {
			for _, m := range cat.Maps {
				if m.Module == f[1] {
					return m
				}
			}
		}
	}
	t.Fatalf("film %s : carte inconnue", id)
	return profile.MapQuantEntry{}
}

// canalDesMasques compte, parmi les records de bipede, ceux dont le masque annonce chaque composant de posture.
type canalDesMasques struct {
	bits    map[string]int
	nom     map[string]int
	records int
}

func (c *canalDesMasques) Interets() []grammar.Interet                              { return nil }
func (c *canalDesMasques) Clore(grammar.BilanDeMarche)                              {}
func (c *canalDesMasques) Brancher(*grammar.Observation, *grammar.MarcheDistribuee) {}
func (c *canalDesMasques) Trame(p *lect.Paquet) {
	for _, r := range p.Records {
		if r.TI != int16(grammar.BipedTypeIndex) || r.Desync != lect.SansDesynchronisation {
			continue
		}
		c.records++
		for nom, i := range c.nom {
			if r.Masque&(1<<uint(i)) != 0 {
				c.bits[nom]++
			}
		}
	}
}

// sondeMasques compte, sur la marche des trames, les records de bipede qui annoncent i29, i62, i54 et i57.
func sondeMasques(t *testing.T, id string, film *source.Film) {
	entry := entreeDeCarte(t, id)
	opt := Options{MapQuant: &entry, Fallbacks: fallback.NouveauCompteur()}
	fc := grammar.NewFilmContextForMap(film, opt.MapQuant, decoupageForce(opt))
	poserLesFils(fc, opt.Vitesse)
	fc.PoserLeSuiviDuCalcul(suiviDuCalculDe(t.Context()))
	poserProfilPuisCarte(t.Context(), fc, id, opt)
	c := &canalDesMasques{bits: map[string]int{}, nom: map[string]int{"crouch29": 29, "slide62": 62, "mobility54": 54, "ability57": 57, "action63": 63, "posture55": 55}}
	if err := grammar.Distribuer(fc, c); err != nil {
		t.Logf("film %s : %v", id, err)
		return
	}
	t.Logf("film %s : %d records de bipede, masques %v", id, c.records, c.bits)
}

// enregistrementDeMasque est un record de bipede : son slot, son instant et son masque.
type enregistrementDeMasque struct {
	slot   uint32
	ts     uint64
	masque uint64
}

// canalDesEnregistrements garde le masque de chaque record de bipede lu jusqu'au bout.
type canalDesEnregistrements struct{ out []enregistrementDeMasque }

func (c *canalDesEnregistrements) Interets() []grammar.Interet { return nil }
func (c *canalDesEnregistrements) Clore(grammar.BilanDeMarche) {}
func (c *canalDesEnregistrements) Brancher(*grammar.Observation, *grammar.MarcheDistribuee) {
}
func (c *canalDesEnregistrements) Trame(p *lect.Paquet) {
	for _, r := range p.Records {
		if r.TI == int16(grammar.BipedTypeIndex) && r.Desync == lect.SansDesynchronisation {
			c.out = append(c.out, enregistrementDeMasque{slot: r.Vie.Slot, ts: p.TS, masque: r.Masque})
		}
	}
}

// sondeEnrichis cherche un composant du bipede dont l'annonce se concentre dans les intervalles de la commande d'accroupi
// (`crouchCommand`), et, parmi eux, ceux qui suivent un sprint (la glissade). Un composant qui porterait la posture serait enrichi.
func sondeEnrichis(t *testing.T, id, dir string, film *source.Film) {
	entry := entreeDeCarte(t, id)
	rf, err := restesDecoder(t.Context(), dir, film, entry, nil)
	if err != nil {
		t.Logf("film %s : %v", id, err)
		return
	}
	opt := Options{MapQuant: &entry, Fallbacks: fallback.NouveauCompteur()}
	fc := grammar.NewFilmContextForMap(film, opt.MapQuant, decoupageForce(opt))
	poserLesFils(fc, opt.Vitesse)
	fc.PoserLeSuiviDuCalcul(suiviDuCalculDe(t.Context()))
	poserProfilPuisCarte(t.Context(), fc, dir, opt)
	c := &canalDesEnregistrements{}
	if err := grammar.Distribuer(fc, c); err != nil {
		t.Logf("film %s : %v", id, err)
		return
	}
	var origin uint64 = ^uint64(0)
	for _, p := range rf.in.Positions {
		origin = min(origin, p.TimestampUS)
	}
	step := uint64(rf.doc.FrameIntervalMS) * 1000
	type fen struct{ t0, t1 int }
	crouch, glisse := map[uint32][]fen{}, map[uint32][]fen{}
	sprints := map[uint32][]fen{}
	for _, s := range rf.doc.Stances {
		if s.Kind == "sprint" {
			sprints[s.Slot] = append(sprints[s.Slot], fen{s.T0, s.T1})
		}
	}
	for _, s := range rf.doc.Stances {
		if s.Kind != "crouchCommand" {
			continue
		}
		crouch[s.Slot] = append(crouch[s.Slot], fen{s.T0, s.T1})
		for _, sp := range sprints[s.Slot] {
			if sp.t0 <= s.T0 && s.T0 <= sp.t1+3 {
				glisse[s.Slot] = append(glisse[s.Slot], fen{s.T0, s.T1})
				break
			}
		}
	}
	dans := func(m map[uint32][]fen, slot uint32, f int) bool {
		for _, w := range m[slot] {
			if f >= w.t0 && f <= w.t1 {
				return true
			}
		}
		return false
	}
	var in, out, inG [64]int
	var nIn, nOut, nInG int
	for _, r := range c.out {
		if r.ts < origin {
			continue
		}
		f := int((r.ts - origin) / step)
		switch {
		case dans(glisse, r.slot, f):
			nInG++
			for b := range 64 {
				inG[b] += int(r.masque >> uint(b) & 1)
			}
			fallthrough
		case dans(crouch, r.slot, f):
			nIn++
			for b := range 64 {
				in[b] += int(r.masque >> uint(b) & 1)
			}
		default:
			nOut++
			for b := range 64 {
				out[b] += int(r.masque >> uint(b) & 1)
			}
		}
	}
	var lignes []string
	for b := range 64 {
		if in[b] == 0 && inG[b] == 0 {
			continue
		}
		tin, tout, tg := float64(in[b])/float64(max(nIn, 1)), float64(out[b])/float64(max(nOut, 1)), float64(inG[b])/float64(max(nInG, 1))
		if (tin > 3*tout && in[b] >= 5) || (tg > 3*tout && inG[b] >= 5) {
			lignes = append(lignes, fmt.Sprintf("i%d dans=%d/%d glisse=%d/%d hors=%d/%d", b, in[b], nIn, inG[b], nInG, out[b], nOut))
		}
	}
	t.Logf("film %s : intervalles accroupi %d, apres sprint %d ; composants enrichis : %v", id, len(rf.doc.Stances), len(glisse), lignes)
}
