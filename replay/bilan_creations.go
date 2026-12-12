package replay

// bilan_creations.go — LES TIRS QUE LES PROJECTILES CREES DONNENT : UN TIR PAR PROJECTILE CREE.
//
// L'API compte un tir par projectile sorti du canon. Quand le film ecrit les projectiles crees d'une arme ([ProjectileCreation]), le
// compte de ses tirs se lit sur eux, pas sur les tirs ecrits (regle generale de bilan_tirs.go) :
//
//   - Marteau : un tir par projectile SECONDAIRE cree (les tetes ne sont pas comptees). Un secondaire dont la creation ne nomme personne
//     se rattache a la tete que le meme porteur vient de lancer : quand une seule tete vit encore a cet instant (sa fin lue, ou deux
//     secondes sans fin lue) et que son createur est un humain nomme, le secondaire est celui de ce createur ; sinon il n'est a personne.
//     Une tete d'un bot ou d'un lanceur inconnu compte parmi les tetes en vol : elle rend le rattachement ambigu ;
//   - Cremateur : un tir par projectile cree, primaire ou secondaire (la creation rattachee par la cadence compte comme lue) ;
//   - Dechiqueteur : un tir par projectile cree ;
//   - Pistolet a plasma : un tir isole cree plusieurs projectiles, un tir en rafale n'en cree aucun ; chaque tir ecrit compte un tir au
//     moins, et un tir ecrit qui a cree des projectiles en compte autant. Un projectile cree qu'aucun tir ecrit ne precede compte un tir.
//
// Une creation dont le createur n'est pas un humain du roster n'entre dans le compte de personne. Une creation a partir du debut de la
// queue du film n'est pas comptee (bilan_tirs.go).

import (
	"cmp"
	"slices"

	"github.com/JGtm/halo-infinite-film-decoder/internal/facts/fallback"
	"github.com/JGtm/halo-infinite-film-decoder/precisionrules"
	"github.com/JGtm/halo-infinite-film-decoder/weaponcanon"
)

// fenetreDeLaTeteDuMarteauUS est la duree, en microsecondes, pendant laquelle une tete du Marteau dont la fin n'est pas lue peut encore
// lacher un secondaire.
const fenetreDeLaTeteDuMarteauUS = 2_000_000

// fenetreDuPlasmaUS s'ajoute au pas de l'axe : l'ecart maximal entre un tir de plasma ecrit et les projectiles qu'il cree, la creation
// ne se datant qu'a la frame.
const fenetreDuPlasmaUS = 60_000

// creationsDuJoueur sont les creations d'un joueur.
type creationsDuJoueur struct {
	// parRole sont les instants (microsecondes du film) des creations de chaque role, dans l'ordre de lecture.
	parRole map[precisionrules.Role][]uint64
	// cremateurSecondaires est le nombre de projectiles secondaires du Cremateur crees ; cremateurFiesta dit que le joueur a lance le primaire
	// de la variante des modes a armes aleatoires (c'est ce type qui distingue la variante, le film ne donne pas le mode).
	cremateurSecondaires int
	cremateurFiesta      bool
	// plasma sont les instants (microsecondes) des projectiles du Pistolet a plasma.
	plasma []uint64
}

// creationsDuFilm sont les creations de tout le film, par joueur.
type creationsDuFilm struct {
	// lues dit que la couche des creations a ete lue : faux, aucune regle de creation ne s'applique.
	lues      bool
	parJoueur map[string]*creationsDuJoueur
	// rattachees compte les secondaires du Marteau sans createur que la tete precedente a rattaches.
	rattachees int
	// replis compte les parts approximatives que ces regles posent, sous leur nom de registre ; nil ne compte rien.
	replis *fallback.Compteur
}

func (c creationsDuFilm) de(cle string) *creationsDuJoueur {
	if c.parJoueur[cle] == nil {
		c.parJoueur[cle] = &creationsDuJoueur{parRole: map[precisionrules.Role][]uint64{}}
	}
	return c.parJoueur[cle]
}

// teteDuMarteau est une tete lancee : son createur, son instant et sa fin.
type teteDuMarteau struct {
	cle     string
	us, fin uint64
	aFin    bool
}

// compterLesCreations compte, par joueur et par role, les creations de `in` avant l'instant `fin`.
func compterLesCreations(in HitInput, r resolveurDeTouches, fin uint64) creationsDuFilm {
	out := creationsDuFilm{lues: in.CreationsLues, parJoueur: map[string]*creationsDuJoueur{}, replis: in.replis}
	if !in.CreationsLues {
		return out
	}
	lues := slices.Clone(in.Creations)
	slices.SortStableFunc(lues, func(a, b ProjectileCreation) int { return cmp.Compare(a.T, b.T) })
	var tetes []teteDuMarteau
	for _, c := range lues {
		tag, ok := parseHex32(c.Tag)
		p, connu := precisionrules.ProjectileDe(tag)
		us := r.axe.origin + uint64(c.T)*r.axe.step //nolint:gosec // frame positive
		if !ok || !connu || us >= fin {
			continue
		}
		cle := c.Attacker
		if p.Role == precisionrules.RoleMarteau {
			cle = out.leMarteau(c, p, cle, us, &tetes, r)
		}
		if cle == "" {
			continue
		}
		switch {
		case p.Role == precisionrules.RolePlasma:
			j := out.de(cle)
			j.plasma = append(j.plasma, us)
		case p.Role == precisionrules.RoleMarteau && p.Nature != precisionrules.NatureSecondaire:
		default:
			j := out.de(cle)
			j.parRole[p.Role] = append(j.parRole[p.Role], us)
			if p.Role == precisionrules.RoleCremateur {
				j.cremateurSecondaires += unSiVrai(p.Nature == precisionrules.NatureSecondaire)
				j.cremateurFiesta = j.cremateurFiesta || tag == precisionrules.Tag("cremateur_primaire_fiesta")
			}
		}
	}
	return out
}

// leMarteau tient la liste des tetes du Marteau et rend le createur d'une creation du Marteau : celui que le film nomme, ou, pour un
// secondaire sans createur, celui de l'unique tete encore en vol quand elle est d'un humain nomme ; une tete en vol d'un bot ou d'un lanceur inconnu rend le
// rattachement ambigu.
func (c *creationsDuFilm) leMarteau(cr ProjectileCreation, p precisionrules.Projectile, cle string, us uint64, tetes *[]teteDuMarteau,
	r resolveurDeTouches) string {
	if p.Nature == precisionrules.NatureTete {
		// Une tete sans xuid (un bot, un lanceur inconnu) est rangee aussi, sous la cle vide : encore en vol, elle rend le rattachement ambigu.
		t := teteDuMarteau{cle: cle, us: us}
		if cr.End != nil {
			t.fin, t.aFin = r.axe.origin+uint64(*cr.End)*r.axe.step, true //nolint:gosec // frame positive
		}
		*tetes = append(*tetes, t)
		return cle
	}
	if cle != "" || p.Nature != precisionrules.NatureSecondaire {
		return cle
	}
	vivantes := map[string]bool{}
	for _, t := range *tetes {
		if t.us <= us && (t.aFin && us <= t.fin || !t.aFin && us-t.us <= fenetreDeLaTeteDuMarteauUS) {
			vivantes[t.cle] = true
		}
	}
	if len(vivantes) != 1 || vivantes[""] {
		return ""
	}
	c.rattachees++
	for k := range vivantes {
		return k
	}
	return ""
}

// ajouterLesTouchesDuCremateur ajoute, dans les modes a armes aleatoires, la touche que chaque projectile secondaire du Cremateur de la
// variante de ces modes donne en plus de sa zone : une valeur ajustee, donc approximative.
func (c creationsDuFilm) ajouterLesTouchesDuCremateur(armes armesDuBilan) {
	coeff := precisionrules.Constante("cremateur_secondaire_fiesta")
	tags := precisionrules.ArmesDuRole(precisionrules.RoleCremateur)
	for cle, j := range c.parJoueur {
		if !j.cremateurFiesta || j.cremateurSecondaires == 0 || len(tags) == 0 {
			continue
		}
		a := armes.arme(cle, weaponcanon.IDCatalogue(tags[0]))
		a.compterTouche(coeff*float64(j.cremateurSecondaires), "")
		a.hitsApprox += coeff * float64(j.cremateurSecondaires)
		c.replis.Declenche(fallback.NomTouchesDuCremateurParSesSecondaires)
	}
}

// instants rend les instants des creations du role `role` du joueur `cle`.
func (c creationsDuFilm) instants(cle string, role precisionrules.Role) []uint64 {
	if j := c.parJoueur[cle]; j != nil {
		return j.parRole[role]
	}
	return nil
}

// remplacer pose sur l'arme `a` du joueur `cle` le compte de ses creations a la place de ses tirs ecrits. Sans couche lue, ou sans aucune
// creation alors que des tirs sont ecrits (la lecture a manque), les tirs ecrits restent et sont approximatifs.
func (c creationsDuFilm) remplacer(cle string, role precisionrules.Role, a *armeDuBilan) {
	instants := c.instants(cle, role)
	if !c.lues || len(instants) == 0 && a.shots > 0 {
		a.shotsApprox = a.shots
		if a.shots > 0 {
			c.replis.Declenche(fallback.NomTirsEcritsADefautDesProjectilesCrees)
		}
		return
	}
	a.poser(instants)
	a.shotsApprox = 0
}

// completerLePlasma ajoute aux tirs du Pistolet a plasma ceux que ses projectiles crees donnent de plus que ses tirs ecrits : chaque
// projectile se rattache au tir ecrit le plus proche dans la fenetre, et un tir en compte autant qu'il a de projectiles (un au moins) ;
// un projectile sans tir ecrit proche compte un tir.
func (c creationsDuFilm) completerLePlasma(cle string, a *armeDuBilan, axe axeDeFrames) {
	if !c.lues {
		a.shotsApprox = a.shots
		if a.shots > 0 {
			c.replis.Declenche(fallback.NomTirsEcritsADefautDesProjectilesCrees)
		}
		return
	}
	j := c.parJoueur[cle]
	if j == nil {
		return
	}
	ecrits := slices.Clone(a.instants)
	slices.Sort(ecrits)
	rattaches := make([]int, len(ecrits))
	var libres []uint64
	for _, us := range j.plasma {
		i := leTirLePlusProche(ecrits, us, fenetreDuPlasmaUS+axe.step)
		if i < 0 {
			libres = append(libres, us)
			continue
		}
		rattaches[i]++
	}
	for _, us := range libres {
		a.ajouter(us, 1)
	}
	for i, n := range rattaches {
		if n > 1 {
			a.ajouter(ecrits[i], n-1)
		}
	}
}

// leTirLePlusProche rend l'index, dans `instants` trie, de l'instant le plus proche de `us` a `fenetre` pres, ou -1.
func leTirLePlusProche(instants []uint64, us, fenetre uint64) int {
	i, _ := slices.BinarySearch(instants, us)
	meilleur, ecart := -1, fenetre+1
	for _, k := range []int{i - 1, i} {
		if k < 0 || k >= len(instants) {
			continue
		}
		e := us - instants[k]
		if instants[k] > us {
			e = instants[k] - us
		}
		if e < ecart {
			meilleur, ecart = k, e
		}
	}
	if ecart > fenetre {
		return -1
	}
	return meilleur
}

// ajouterLesArmesSansTir pose la ligne des armes dont le compte se lit sur les creations et dont aucun tir n'est ecrit (le Marteau ; une
// arme dont la lecture des tirs a manque ; le Pistolet a plasma, dont les projectiles sont ranges a part : un tir par projectile) : leur
// joueur est marque dans le bilan s'il ne l'etait pas.
func (c creationsDuFilm) ajouterLesArmesSansTir(armes armesDuBilan, bilan bilanDesTirs) {
	for cle, j := range c.parJoueur {
		for role, instants := range j.parRole {
			if len(instants) == 0 {
				continue
			}
			tags := precisionrules.ArmesDuRole(role)
			if len(tags) == 0 {
				continue
			}
			id := weaponcanon.IDCatalogue(tags[0])
			if _, a := armes[cle][tags[0]]; a {
				continue
			}
			armes.arme(cle, id).poser(instants)
			bilan.de(cle)
		}
		c.ajouterLePlasmaSansTir(cle, armes, bilan)
	}
}

// ajouterLePlasmaSansTir pose la ligne du Pistolet a plasma du joueur `cle` quand il n'a aucun tir de plasma ecrit : un tir par projectile cree.
func (c creationsDuFilm) ajouterLePlasmaSansTir(cle string, armes armesDuBilan, bilan bilanDesTirs) {
	tags := precisionrules.ArmesDuRole(precisionrules.RolePlasma)
	plasma := c.parJoueur[cle].plasma
	if len(plasma) == 0 || len(tags) == 0 {
		return
	}
	if _, a := armes[cle][tags[0]]; a {
		return
	}
	armes.arme(cle, weaponcanon.IDCatalogue(tags[0])).poser(plasma)
	bilan.de(cle)
}
