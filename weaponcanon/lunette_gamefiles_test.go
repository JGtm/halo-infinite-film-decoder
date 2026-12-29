//go:build gamefiles

package weaponcanon

// lunette_gamefiles_test.go — les deux reglages du jeu que la regle du coup lit, controles sur l installation locale
// (`HALO_INFINITE_DEPLOY`) : le bit 5 du mot `+0x8a8` de la racine de chaque tag `weap`, et le bit 15 du mot `+0x4c`
// de la racine de chaque tag `jpt!`.

import (
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-files-reader/himodule"
)

const (
	motDesReglagesDeLArme = 0x8a8
	bitSortDeLaLunette    = 1 << 5
	tailleDeLaRacineWeap  = 4504
	motDesReglagesDuDegat = 0x4c
	bitLaisseLaLunette    = 1 << 15
)

// racineDuTag rend les octets de la structure principale d un tag `ucsh` (en-tete de 0x50 octets, dependances de 0x18,
// blocs de 0x10, structures de 0x20).
func racineDuTag(t *testing.T, b []byte) []byte {
	t.Helper()
	le := binary.LittleEndian
	if len(b) < 0x50 || string(b[:4]) != "ucsh" {
		t.Fatal("pas un tag ucsh")
	}
	deps, blocs, structs := int(le.Uint32(b[0x18:])), int(le.Uint32(b[0x1c:])), int(le.Uint32(b[0x20:]))
	tableDesBlocs := 0x50 + deps*0x18
	tableDesStructs := tableDesBlocs + blocs*0x10
	for i := range structs {
		s := b[tableDesStructs+i*0x20:]
		if le.Uint16(s[0x10:]) != 0 {
			continue // un champ-bloc, pas la racine
		}
		e := b[tableDesBlocs+int(le.Uint32(s[0x14:]))*0x10:]
		taille, debut := int(le.Uint32(e)), int(le.Uint64(e[8:]))
		if le.Uint16(e[6:]) != 0 {
			debut += int(le.Uint32(b[0x38:]))
		}
		return b[debut : debut+taille]
	}
	t.Fatal("structure principale absente")
	return nil
}

// chaqueTagInstalle appelle `voir` une fois par tag du groupe, sur tous les modules de l installation.
func chaqueTagInstalle(t *testing.T, groupe string, voir func(id uint32, octets []byte)) {
	t.Helper()
	racine := os.Getenv("HALO_INFINITE_DEPLOY")
	if racine == "" {
		t.Skip("HALO_INFINITE_DEPLOY non posee : la definir sur le dossier `deploy` de Halo Infinite")
	}
	vus := map[uint32]bool{}
	_ = filepath.WalkDir(racine, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".module") {
			return nil
		}
		m, err := himodule.Open(p)
		if err != nil {
			t.Fatalf("ouvrir %s : %v", filepath.Base(p), err)
		}
		defer func() { _ = m.Close() }()
		for _, f := range m.Files(groupe) {
			if vus[f.GlobalID] {
				continue
			}
			vus[f.GlobalID] = true
			octets, err := m.Extract(f)
			if err != nil {
				t.Fatalf("extraire %s %08x : %v", groupe, f.GlobalID, err)
			}
			voir(f.GlobalID, octets)
		}
		return nil
	})
	if len(vus) == 0 {
		t.Skipf("aucun tag %s sous %s", groupe, racine)
	}
	t.Logf("%d tags %s lus", len(vus), groupe)
}

func TestLaTableDesArmesQuiSortentDeLaLunetteEstCelleDuJeu(t *testing.T) {
	var duJeu []uint32
	chaqueTagInstalle(t, "weap", func(id uint32, b []byte) {
		r := racineDuTag(t, b)
		if len(r) != tailleDeLaRacineWeap {
			t.Fatalf("weap %08x : racine de %d octets, %d attendus", id, len(r), tailleDeLaRacineWeap)
		}
		if binary.LittleEndian.Uint32(r[motDesReglagesDeLArme:])&bitSortDeLaLunette != 0 {
			duJeu = append(duJeu, id)
		}
	})
	slices.Sort(duJeu)
	table := ArmesQuUnCoupSortDeLaLunette()
	if !slices.Equal(duJeu, table) {
		t.Errorf("table differente du jeu installe\n jeu   (%d) %08x\n table (%d) %08x", len(duJeu), duJeu, len(table), table)
	}
}

func TestUnSeulDegatInstalleLaisseLaLunette(t *testing.T) {
	var laissent []uint32
	chaqueTagInstalle(t, "jpt!", func(id uint32, b []byte) {
		r := racineDuTag(t, b)
		if len(r) >= motDesReglagesDuDegat+4 && binary.LittleEndian.Uint32(r[motDesReglagesDuDegat:])&bitLaisseLaLunette != 0 {
			laissent = append(laissent, id)
		}
	})
	if !slices.Equal(laissent, []uint32{DegatQuiLaisseLaLunette}) {
		t.Errorf("degats du jeu qui laissent la lunette : %08x, attendu %08x", laissent, DegatQuiLaisseLaLunette)
	}
}
