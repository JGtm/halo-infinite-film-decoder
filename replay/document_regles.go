package replay

// document_regles.go — LES REGLES DE LA VARIANTE QUI CONCERNENT LES REAPPARITIONS, LES TIRS ALLIES ET LE
// RETOUR DU DRAPEAU.
//
// `rules` : ce que la variante de partie du film ecrit du delai de reapparition, des penalites ajoutees a la
// reapparition apres un suicide et apres une trahison, du drapeau des tirs allies et du delai de retour d un
// drapeau tombe. Un champ que le film n ecrit pas est absent : sa valeur par defaut n est pas devinee.

import (
	"fmt"

	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
	"github.com/JGtm/halo-infinite-film-decoder/internal/variantoption"
)

// hachageDelaiDeRetourDuDrapeau est le hachage de l option de la variante qui donne le delai, en secondes, au bout
// duquel un drapeau tombe revient tout seul (`CTFOptions_FlagReturnTime`).
const hachageDelaiDeRetourDuDrapeau uint32 = 0x2b16b76f

// MatchRules est ce que la variante de partie du film ecrit des reapparitions et des tirs allies. Un
// champ absent n est pas ecrit par le film : sa valeur par defaut n est pas devinee.
type MatchRules struct {
	// MinRespawnS est le delai minimal entre la mort et la reapparition, en secondes.
	MinRespawnS *int64 `json:"minRespawnS,omitempty"`
	// SuicidePenaltyS, BetrayalPenaltyS sont les secondes que la variante ajoute a la reapparition apres un
	// suicide, apres une trahison.
	SuicidePenaltyS  *int64 `json:"suicidePenaltyS,omitempty"`
	BetrayalPenaltyS *int64 `json:"betrayalPenaltyS,omitempty"`
	// FlagReturnS est le delai, en secondes, au bout duquel un drapeau tombe revient tout seul : la jauge de
	// retour se remplit d une unite sur ce delai quand personne n est dans sa zone.
	FlagReturnS *float64 `json:"flagReturnS,omitempty"`
	// FriendlyFire est le drapeau des tirs allies de la variante.
	FriendlyFire *bool `json:"friendlyFire,omitempty"`
	// Options est chaque option que la variante pose, dans l ordre du film, nommee quand la table de
	// `internal/variantoption` la nomme. Un POINTEUR sur la tranche, nil sans option : une tranche rendrait la structure
	// non comparable (`==`, cle de table), ce que la promesse de la v1 interdit ; la forme JSON `options` est celle de la tranche.
	Options *[]RuleOption `json:"options,omitempty"`
}

// Genres de la valeur d une option publiee ([RuleOption.Kind]).
const (
	RuleOptionBool   = "bool"
	RuleOptionNumber = "number"
)

// RuleOption est une option de la variante de partie : le hachage que le film ecrit, le genre et la valeur de l option, et
// son nom quand il est prouve. Le film ne porte que le hachage ; le nom vient de la table `internal/variantoption`, dont
// chaque ligne se rejoue par son hachage (table de libfilmshell, OpenSpartan, licence MIT : cf. NOTICE.md). Une option sans
// nom prouve se publie avec son seul hachage.
type RuleOption struct {
	// Hash est le hachage du nom de l option (murmur3 32 bits du nom en minuscules), en hexadecimal `0x` et huit chiffres.
	Hash string `json:"hash"`
	// Kind est [RuleOptionBool] ou [RuleOptionNumber].
	Kind string `json:"kind"`
	// Value est 0 ou 1 pour une option booleenne, le nombre sinon.
	Value float64 `json:"value"`
	// Name est le nom de l option ; absent quand la table ne le prouve pas.
	Name string `json:"name,omitempty"`
}

// RuleOptionsCoverage compte les options de la variante lues dans le film : `Read` = `Named` + `Unnamed`.
type RuleOptionsCoverage struct {
	// Read est le nombre d options lues, Named celles dont la table prouve le nom, Unnamed celles qui restent un hachage.
	Read    int `json:"read"`
	Named   int `json:"named"`
	Unnamed int `json:"unnamed"`
}

// RulesCoverage dit ce que la lecture de la variante a rencontre. Absent quand le film n a pas d identite ou que sa
// variante n a pas ete lue.
type RulesCoverage struct {
	Options RuleOptionsCoverage `json:"options"`
}

// vide dit que la variante n a donne aucune de ces regles.
func (r MatchRules) vide() bool {
	return r.MinRespawnS == nil && r.SuicidePenaltyS == nil && r.BetrayalPenaltyS == nil && r.FlagReturnS == nil &&
		r.FriendlyFire == nil && len(r.lesOptions()) == 0
}

// lesOptions rend les options publiees, nil quand la variante n en pose aucune.
func (r MatchRules) lesOptions() []RuleOption {
	if r.Options == nil {
		return nil
	}
	return *r.Options
}

// rulesOf rend les regles que la variante du film ecrit, ou le zero quand le film n a pas d identite ou que
// sa variante n a pas ete lue.
func rulesOf(id *profile.FilmIdentity) MatchRules {
	if id == nil || !id.InfosDeMatch.VarianteLue {
		return MatchRules{}
	}
	i := id.InfosDeMatch
	retour := optionNombre(i, hachageDelaiDeRetourDuDrapeau)
	return MatchRules{
		MinRespawnS:      i.DelaiDeReapparitionSecondes,
		SuicidePenaltyS:  i.PenaliteDeSuicideSecondes,
		BetrayalPenaltyS: i.PenaliteDeTrahisonSecondes,
		FlagReturnS:      retour,
		FriendlyFire:     i.TirsAllies,
		Options:          ruleOptionsOf(i.Options),
	}
}

// ruleOptionsOf rend les options de la variante telles que le document les publie, dans l ordre du film : le genre et la
// valeur lus, et le nom quand la table le prouve. Nil sans option.
func ruleOptionsOf(lues []profile.OptionDeVariante) *[]RuleOption {
	if len(lues) == 0 {
		return nil
	}
	out := make([]RuleOption, 0, len(lues))
	for _, o := range lues {
		kind := RuleOptionNumber
		if o.Genre == profile.OptionBooleenne {
			kind = RuleOptionBool
		}
		nom, _ := variantoption.Name(o.Hachage)
		out = append(out, RuleOption{Hash: fmt.Sprintf("0x%08x", o.Hachage), Kind: kind, Value: o.Valeur, Name: nom})
	}
	return &out
}

// rulesCoverageOf rend ce que la lecture de la variante a rencontre, et nil quand le film n a pas d identite ou que sa
// variante n a pas ete lue.
func rulesCoverageOf(id *profile.FilmIdentity, r MatchRules) *RulesCoverage {
	if id == nil || !id.InfosDeMatch.VarianteLue {
		return nil
	}
	c := RuleOptionsCoverage{Read: len(r.lesOptions())}
	for _, o := range r.lesOptions() {
		if o.Name != "" {
			c.Named++
		}
	}
	c.Unnamed = c.Read - c.Named
	return &RulesCoverage{Options: c}
}

// optionNombre rend la valeur de l option numerique de hachage `hachage` que la variante pose, et nil quand elle ne la pose
// pas ou qu elle n est pas numerique. Une option n est posee qu une fois ; la premiere l emporte.
func optionNombre(i profile.InfosDeMatch, hachage uint32) *float64 {
	for _, o := range i.Options {
		if o.Hachage == hachage && o.Genre == profile.OptionNombre {
			return &o.Valeur
		}
	}
	return nil
}
