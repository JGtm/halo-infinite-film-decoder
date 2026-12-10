package replay

// contract_fixtures_budget_test.go — CE QUE LE DOSSIER DE FIXTURES PESE, ET CE QU'IL CONTIENT.
//
// Sorti de `contract_fixtures_test.go` le 2026-09-13 (lot 0.B.7) quand celui-ci a depasse les
// 500 lignes (CLAUDE.md, seuil n° 5). La coupure suit une responsabilite, pas un compte de
// lignes : ici vivent le PLAFOND du jeu et l'INVENTAIRE du dossier — ce qui pese et ce qui
// traine —, la ou l'autre fichier tient la CUISSON et la comparaison. Les deux regles que ce
// fichier fait respecter viennent de l'arbitrage du pilote du 2026-09-13 :
//
//	1. le jeu entier tient sous son plafond, 3 Mio puis 4,75 Mio au pas de 33 ms, puis releve jusqu'a 12,5 Mio avec la
//	   pleine cadence et abaisse a 8,5 Mio par la coupe de celle-ci (voir contractFixturesBudget) ;
//	2. UN SEUL JEU VIVANT — le dossier ne porte que la version courante, la regeneration
//	   supprime la precedente.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// contractFixturesBudget : LE PLAFOND DE TAILLE DU JEU ENTIER, en octets compresses.
//
// POURQUOI UN PLAFOND ET PAS SEULEMENT UNE MESURE. Ces fichiers sont VERSIONNES : chaque
// montee de schema en depose un jeu complet de plus dans l'historique du depot. Une taille
// qu'on se contente de mesurer derive d'un build a l'autre sans que personne ne le decide ; un
// plafond force la decision (publier moins de calques, moins de builds) le jour ou il est
// atteint. 3 Mio est la borne du plan (lot 0.B.7), TENUE : les documents pleins pesaient
// 5,86 Mio, la coupe des points de piste (arbitrage du pilote) les ramene a 2,01 Mio. Le detail
// par fixture se lit dans TestContractFixturesTiennentDansLeBudget.
//
// RELEVE A 4,75 MIO LE 2026-11-12 (schema 111) : le pas du document passe de 100 ms a 33 ms, les calques
// qui suivent la grille (echantillons de vehicule, visee, projectiles, jauges de zone) pesent trois fois plus
// et la coupe des points de piste, tenue a 500 ms, ne les touche pas. Deux mesures, jeu de huit fixtures :
// 4,54 Mio a un point toutes les 500 ms (dont 1,00 Mio pour la reference intacte `000d5950`, 0,41 Mio a
// 100 ms), 4,00 Mio a un point par seconde (1,00 Mio au-dessus de 3 Mio : la reference intacte pese a elle
// seule 1,00 Mio). 500 ms est garde ; le plafond serre la mesure (4,75 Mio, 0,21 Mio de marge) pour que la
// montee suivante pose la question. Rien d'autre n'a ete coupe : ni calque, ni build.
//
// RELEVE A 5 111 808 OCTETS LE 2026-11-22 (schema 126) : les entrees figees des goldens portent
// desormais les lectures d'horloge (`roundClock`, `respawnCountdowns`, `coverage.clocks` et deux
// entrees de `layers` gagnent chaque fixture), et le jeu de huit passe de 4 936 939 a 4 992 442 octets,
// au-dela de l'ancien plafond (4 980 736). Le plafond se releve de 131 072 octets (4<<20 + 7<<17) ; rien n'est coupe, ni calque ni build.
//
// RELEVE A 5 242 880 OCTETS LE 2026-11-23 (schema 127) : le jeu de huit passe de 5 111 808 a 5 226 571 octets mesures avec les calques de la 1.6.0 (les repliques et les annonces, les
// gestes, les commandes d'accroupi et de saut, les degats a zero point et le decalage des tirs, l'arme tiree et les munitions portees, les candidats de socle) : trois premiers apports a 5 073 607 octets, les trois derniers
// ajoutent 152 964 octets. Le plafond se releve a 5 Mio pile (5<<20) ; rien n'est coupe, ni calque ni build. Ce relevement est confirme par le mainteneur ; le plafond en vigueur est celui du paragraphe suivant.
//
// RELEVE A 11 Mio LE 2026-11-23 (schema 127) : la pleine cadence est toujours publiee (`tracks[].fullRate`, `projectiles[].fullRate` et `projectiles[].z`) et la coupe des points de piste, tenue a 500 ms, ne la touche pas : le jeu de huit
// passe de 5 226 571 a 11 354 146 octets mesures (10,83 Mio), les vitalites (`vitals[]`) et leurs compteurs s'y ajoutant. Le plafond se releve de 5 a 11 Mio (valeur mesuree arrondie au demi-mebioctet superieur) ; rien n'est coupe, ni calque ni build.
// Le poids d'un rejeu complet augmente de 24 a 39 % (compresse) : le jeu de fixtures, lui, plus du double, parce que les points de grille y sont coupes mais pas la pleine cadence.
//
// RELEVE A 11,5 Mio LE 2026-11-29 (schema 127, sous-piste outils de la 1.7.0) : les cinq canaux du complement des entrees
// (repliques et annonces, gestes, vitalites, projectiles colles, apparence) entrent dans les fixtures d entrees
// (golden_canaux_test.go) et donc dans les documents de contrat : le jeu de huit passe de 11 461 967 a 11 747 969 octets
// mesures (+286 002, dont les vitalites : 2 600 a 7 642 lectures par film). Le plafond se releve de 11 a 11,5 Mio (valeur
// mesuree arrondie au demi-mebioctet superieur, marge 310 655 octets) ; rien n est coupe, ni calque ni build. Decision a
// confirmer par le pilote, qui regenere les fixtures de contrat.
//
// MESURE A L INTEGRATION DE LA 1.7.0 (2026-11-29, schema 128) : le jeu de huit regenere apres la fusion des six sous-pistes pese
// 11 759 705 octets (11,21 Mio ; marge 298 919 sous le plafond de 11,5 Mio) : les compteurs par famille et les champs de la 1.7.0
// s y ajoutent (+11 736 octets) ; le plafond de 11,5 Mio est tenu.
//
// RELEVE A 12,5 Mio LE 2026-12-09 (schema 151, lot A.6) : le jeu de huit passe de 11 915 759 (schema 130, marge
// 142 865 sous 11,5 Mio) a 13 087 780 octets mesures (12,48 Mio, +1 172 021 soit +9,8 %). Les apports viennent des calques
// de la 1.10.0 : tout enregistrement de tir est un tir (de 3 a 114 tirs de plus par film), les degats portent leur
// categorie, les grenades de distributeur, les vols d'armes au sol, les pings, les poussees d'objets et les causes de
// kills s'ajoutent, et le bouclier et la sante changent sur plus de 14 000 points du film de reference. Le plafond se
// releve de 11,5 a 12,5 Mio (valeur mesuree arrondie au demi-mebioctet superieur, marge 19 420 octets) ; rien n'est
// coupe, ni calque ni build. Decision a confirmer par le pilote.
//
// ABAISSE A 8,5 MIO LE 2026-12-10 (schema 152) : le jeu de huit passe de 13 103 108 octets (12,50 Mio, a 4 092 octets du
// plafond de 12,5 Mio) a 8 352 860 octets (7,97 Mio, -4 750 248 soit -36 %). La pleine cadence (`tracks[].fullRate`,
// `projectiles[].fullRate`, `groundWeapons[].flight.fullRate`), que la coupe des points ne touchait pas, subit desormais la
// meme coupe de 500 ms sur les sept fixtures par build : un echantillon toutes les 500 ms, le premier, le dernier et les
// lacunes toujours gardes, le pas declare dans le manifeste (`fullRateStrideMS`). La reference `000d5950` reste intacte. La coupe
// vit dans la cuisson des fixtures (contract_fixtures_pleine_cadence_test.go), jamais dans le producteur : la sortie publiee du
// decodeur et les goldens d'assemblage ne bougent pas. Le plafond se pose a la valeur mesuree arrondie au demi-mebioctet
// superieur (8 Mio) plus 0,5 Mio (8,5 Mio, marge 560036 octets). Decision de l'utilisateur du 2026-12-10.
const contractFixturesBudget = 8<<20 + 1<<19

// TestContractFixturesTiennentDansLeBudget : le jeu entier tient-il sous le plafond, et
// combien pese chaque fixture ?
//
// LA MESURE EST LA POUR ETRE LUE (`go test -run ContractFixturesTiennent -v`) : c'est elle que
// le plan consigne. Le plafond, lui, est la pour que la question se pose le jour ou un build de
// plus le ferait sauter, au lieu d'etre decouverte dans un `git clone` de plus en plus long.
func TestContractFixturesTiennentDansLeBudget(t *testing.T) {
	dir := contractFixturesDir(t)
	fixtures := contractFixtures()
	total := 0
	for _, f := range fixtures {
		n := contractFixtureTaille(t, filepath.Join(dir, f.file()))
		total += n
		t.Logf("%-10s %-10s %9d octets", f.build, f.film, n)
	}
	t.Logf("TOTAL %d fixtures : %d octets (%.2f Mio), plafond %d octets (%.2f Mio)",
		len(fixtures), total, float64(total)/(1<<20),
		contractFixturesBudget, float64(contractFixturesBudget)/(1<<20))
	if total > contractFixturesBudget {
		t.Errorf("le jeu de fixtures pese %d octets (%.2f Mio), au-dela du plafond de %d octets "+
			"(%.2f Mio) : couper (moins de calques publies, moins de builds) ou relever le "+
			"plafond par decision ecrite, jamais par reflexe",
			total, float64(total)/(1<<20), contractFixturesBudget,
			float64(contractFixturesBudget)/(1<<20))
	}
}

// listeCourte : « : a, b » ou rien du tout. Un message qui annonce « 0 supprimee() : » pour
// dire qu'il n'a rien fait se lit comme un defaut.
func listeCourte(noms []string) string {
	if len(noms) == 0 {
		return ""
	}
	return " : " + strings.Join(noms, ", ")
}

// fixturesDuDossier : les documents de contrat PRESENTS, quelle que soit leur version.
func fixturesDuDossier(t *testing.T, dir string) []string {
	t.Helper()
	trouves, err := filepath.Glob(filepath.Join(dir, "replay_schema_*.json.gz"))
	if err != nil {
		t.Fatalf("lecture de %s : %v", dir, err)
	}
	noms := make([]string, 0, len(trouves))
	for _, p := range trouves {
		noms = append(noms, filepath.Base(p))
	}
	return noms
}

// purgerJeuxPerimes efface les documents qui ne sont pas du jeu qu'on vient d'ecrire.
//
// UN SEUL JEU VIVANT (cf. en-tete) : le nom porte la version de schema, donc sans cette purge
// une montee de version DEPOSERAIT un jeu complet de plus a cote de l'ancien, et l'arbre
// grossirait de 2 Mio a chaque fois. L'historique git, lui, garde ce qui a existe : rien n'est
// perdu, seule la copie de travail ne garde que le present.
func purgerJeuxPerimes(t *testing.T, dir string, vivants []string) []string {
	t.Helper()
	garde := make(map[string]bool, len(vivants))
	for _, n := range vivants {
		garde[n] = true
	}
	var supprimes []string
	for _, nom := range fixturesDuDossier(t, dir) {
		if garde[nom] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, nom)); err != nil {
			t.Fatalf("suppression de la fixture perimee %s : %v", nom, err)
		}
		supprimes = append(supprimes, nom)
	}
	return supprimes
}

// TestContractFixturesUnSeulJeuVivant : le dossier ne porte-t-il QUE le jeu de la version
// courante ?
//
// CE QUE CE TEST TIENT, ET QUE LA PURGE NE TIENT PAS. La purge ne s'execute qu'a la
// regeneration ; ce test s'execute a CHAQUE `go test`. Sans lui, une fixture d'une version
// anterieure recopiee a la main (ou ressuscitee par une fusion) vivrait dans l'arbre sans que
// rien ne le dise : le manifeste ne la liste pas, donc le web ne la lit pas — elle ne serait
// qu'un poids mort que personne ne voit grossir.
func TestContractFixturesUnSeulJeuVivant(t *testing.T) {
	dir := contractFixturesDir(t)
	publies := make(map[string]bool)
	for _, f := range contractFixtures() {
		publies[f.file()] = true
	}
	var intrus []string
	for _, nom := range fixturesDuDossier(t, dir) {
		if !publies[nom] {
			intrus = append(intrus, nom)
		}
	}
	if len(intrus) > 0 {
		t.Errorf("le dossier porte %d fixture(s) hors du jeu courant (schema %d)%s : le web ne "+
			"les lit pas (le manifeste ne les liste pas) et elles pesent pour rien — regenerer "+
			"avec %s=1 go test -run ContractFixtures -update, ce qui les supprime",
			len(intrus), SchemaVersion, listeCourte(intrus), contractFixturesEnv)
	}
}
