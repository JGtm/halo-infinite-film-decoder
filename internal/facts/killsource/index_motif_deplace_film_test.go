package killsource

// index_motif_deplace_film_test.go — temoin de comportement de la regle du joueur deplace (1a), sur
// un film synthetique : des chunks de replication ou le motif du xuid porte un index de joueur.
//
// Mutation qui doit le faire rougir : retirer `out.deplaces = garderLIndexFinalDesDeplaces(&film{src: f}, vus)`
// de [lireIndexParMotif] (le joueur deplace redevient un desaccord, le motif du film est refuse, le
// compteur reste a 0).

import (
	"encoding/binary"
	"testing"

	"github.com/JGtm/halo-infinite-film-decoder/internal/source"
	"github.com/JGtm/halo-infinite-film-decoder/types"
)

// chunkAvecMotifs : un chunk dont chaque xuid de `pi` est ecrit sur 8 octets petit-boutistes, a un
// octet aligne, precede des cinq bits de son index de joueur. Les xuids sont espaces de 16 octets.
func chunkAvecMotifs(pi map[uint64]int, ordre []uint64) []byte {
	b := make([]byte, 16*(len(ordre)+1))
	for k, x := range ordre {
		off := 16 * (k + 1)
		b[off-1] = byte(pi[x]) // les cinq bits qui precedent le motif (poids faibles de l octet)
		binary.LittleEndian.PutUint64(b[off:], x)
	}
	return b
}

func TestUnJoueurDeplaceGardeSonIndexFinalDansLeMotif(t *testing.T) {
	const deplace, fixe uint64 = 0x0009000000000001, 0x0009000000000002
	ordre := []uint64{deplace, fixe}
	// registre, quatre chunks de replication, chunk des temps forts : le premier et le dernier sont
	// exclus de la lecture du motif.
	lecture := func(d int) []byte { return chunkAvecMotifs(map[uint64]int{deplace: d, fixe: 9}, ordre) }
	chunks := source.MemoryChunks{lecture(1), lecture(4), lecture(4), lecture(27), lecture(27), lecture(1)}
	f, err := source.Load(chunks, nil)
	if err != nil {
		t.Fatalf("film synthetique : %v", err)
	}
	kf := &killFeed{names: []string{"Deplace", "Fixe"}, xuidDe: map[string]uint64{"Deplace": deplace, "Fixe": fixe}}
	slots := []types.PlayerSlot{}

	m := lireIndexParMotif(&film{src: f}, slots, kf)
	if m.lectures != 4 {
		t.Fatalf("temoin sans valeur : %d chunks lus, attendu 4", m.lectures)
	}
	if m.deplaces != 1 {
		t.Errorf("deplaces = %d, attendu 1", m.deplaces)
	}
	if m.desaccords != 0 {
		t.Errorf("desaccords = %d, attendu 0 : un joueur deplace n est pas un desaccord", m.desaccords)
	}
	if m.nomParIndex[27] != "Deplace" || m.nomParIndex[9] != "Fixe" {
		t.Errorf("index retenus = %v, attendu 27 -> Deplace et 9 -> Fixe", m.nomParIndex)
	}
	if _, reste := m.nomParIndex[4]; reste {
		t.Errorf("l ancien index 4 du joueur deplace est encore retenu : %v", m.nomParIndex)
	}
}

func TestGarderLIndexFinalReecritLesLectures(t *testing.T) {
	const deplace, fixe uint64 = 0x0009000000000001, 0x0009000000000002
	ordre := []uint64{deplace, fixe}
	lecture := func(d int) []byte { return chunkAvecMotifs(map[uint64]int{deplace: d, fixe: 9}, ordre) }
	f, err := source.Load(source.MemoryChunks{lecture(1), lecture(4), lecture(27), lecture(27), lecture(1)}, nil)
	if err != nil {
		t.Fatalf("film synthetique : %v", err)
	}
	vus := map[uint64]map[int]int{deplace: {4: 1, 27: 2}, fixe: {9: 3}}
	if n := garderLIndexFinalDesDeplaces(&film{src: f}, vus); n != 1 {
		t.Errorf("deplaces = %d, attendu 1", n)
	}
	if got := vus[deplace]; len(got) != 1 || got[27] != 2 {
		t.Errorf("lectures du joueur deplace = %v, attendu {27: 2} (son index final et son compte)", got)
	}
	if got := vus[fixe]; len(got) != 1 || got[9] != 3 {
		t.Errorf("lectures du joueur fixe = %v, attendu inchangees", got)
	}
}

func TestUnIndexQuiRevientResteUnDesaccord(t *testing.T) {
	const x uint64 = 0x0009000000000001
	lecture := func(d int) []byte { return chunkAvecMotifs(map[uint64]int{x: d}, []uint64{x}) }
	f, err := source.Load(source.MemoryChunks{lecture(1), lecture(4), lecture(27), lecture(4), lecture(1)}, nil)
	if err != nil {
		t.Fatalf("film synthetique : %v", err)
	}
	vus := map[uint64]map[int]int{x: {4: 2, 27: 1}}
	if n := garderLIndexFinalDesDeplaces(&film{src: f}, vus); n != 0 || len(vus[x]) != 2 {
		t.Errorf("deplaces = %d, lectures = %v ; attendu 0 et les deux index gardes", n, vus[x])
	}
}
