package decfilm

// revisions.go - the revisions of the grammar and profile layers, readable by a consumer of the module.
//
// [Rev] only names the killsource output. A consumer that decides whether stored facts are still
// current (for instance a back-fill skip key) also needs the revision of the layers that decode the
// film: a grammar or profile change can alter the facts without moving [Rev]. Both values have the
// form `<family>-<date>[.<n>]`; see [replay.FamilleDeRevision] for the family.

import (
	"github.com/JGtm/halo-infinite-film-decoder/internal/grammar"
	"github.com/JGtm/halo-infinite-film-decoder/internal/profile"
)

// GrammarRev is the revision of the grammar layer (`grammar.Rev`).
const GrammarRev = grammar.Rev

// ProfileRev is the revision of the profile layer (`profile.Rev`).
const ProfileRev = profile.Rev
