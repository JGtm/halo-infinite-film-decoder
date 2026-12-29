# github.com/JGtm/halo-infinite-film-decoder

Decoder for Halo Infinite Theater films: it reads the chunks of a film (the recording the game keeps
of a match), recovers the facts they carry (players, kill feed, weapons, objectives, positions) and
assembles them into a 2D replay document.

## Status

Used in production by LevelUp since October 2026. From v1.0.0 the exported API follows semantic
versioning (a breaking change means a new major version). Published as a Go module in its own
repository; versions are tagged `vX.Y.Z`.

## What it is

One module, five layers, each one reading only the layer below (ADR 0034):

| Layer | Role |
|---|---|
| `source` | the only door to a film's bytes: loads the chunks of a directory, or of a `Source` you provide, and inflates them |
| `profile` | the immutable decoding profile: one table keyed by what the film writes (format version, build, major version), each line carrying its proof |
| `grammar` | the reading of the film's bit stream: records, entities, key frames, players, kill feed, weapon use |
| `facts` | what the grammar says about a match: kill sources, objectives, scores, and the documented fallbacks with their counters |
| `replay` | the publication layer: the `ReplayDocument` (tracks, events, scores, vehicles, equipment); its schema version is `replay.SchemaVersion` |

The four lower layers live under `internal/`, so the compiler closes them. What a caller imports:

- `decfilm`, the facade: it re-exports what callers compile (`LoadDir`, `ScanDeaths`, `Decode`,
  `NamedEvents`, `StatRecords`, `LoadMapQuantCatalog`, `ReadMatchInfo`, ...) and decodes nothing itself.
- `replay`: `BuildFromFilm` and `BuildFromFacts` turn a loaded film, or facts decoded earlier, into a
  `ReplayDocument`. The document is the public output. Its time axis is a grid of `frameIntervalMs`
  (`replay.DefaultFrameIntervalMS`: 33 ms, 30.3 images per second, since schema 111; 100 ms before). The
  time thresholds of the build are written as durations (ms) or speeds and converted with the step of the
  document, so the grid is a setting; the few quantities that stay counts of images (`AttributeOptions.MaxGapFrames`,
  the sampling stride of the vehicle tracks) say so. A function that converts a duration with a document's
  step reads an absent step as `replay.HistoricalFrameIntervalMS` (100 ms, the step of every document
  published without the field); a build that is given no step uses `replay.DefaultFrameIntervalMS`.
- the shared vocabulary: `types`, `highlightevent`, `objectiveevent`, `playerposition`, `identity`.
- the embedded name tables, offline and with no game file: `damagetag` (damage source of a death),
  `killicon` (kill-feed icon of a source), `medalname` (medal identity), `bonename` (name of the Spartan bone a damage message hits), `chattername` (short name of a Spartan's spoken line), `filmshell` (weapons as the film
  names them), `equipenergy` (equipment energy), `weaponcanon` (what a weapon's barrel fires: shots per trigger pull, projectiles per shot, rate of fire, number of barrels), `precisionrules` (the dated rules that bring shots and hits to the API's count: weapon roles, coefficients, provenance).
- `filmcache` (read side of an on-disk film cache), `filmobs` (counters), `memguard` (a memory ceiling
  for one decode, with the caller's callback), `revision` (layer fingerprints), `finalise`.

## What it is not

- No download: it does not fetch films. The bytes come from your own storage; a client for the Halo web
  services is a separate module (`github.com/JGtm/halo-api`).
- No application storage: it decides neither where a film, a decoded fact or a document is kept, nor in
  what database.
- No rendering: the replay document is data (tracks, events, bounds); drawing it is the caller's job.
- No scheduling and no priority: the module does not decide when a film is decoded, how many at once, in
  what order or at what process priority. `memguard` measures the heap and calls your callback; what to do
  at the ceiling is yours.
- No game data: the film bytes are yours. The module ships none of the game's files, only the small name
  tables listed in `NOTICE.md`.

## How it reads a film

A film is a header chunk, replay chunks and a highlights chunk. The decoder reads the header's component registry, versions
and build identity to learn how to read the rest, walks the packets of each replay chunk, and reads every delta packet (one
tick) in three views, events, entities and control, with the widths that the profile and the map catalogue give. Where the film
writes no length or count, the decoder does not guess silently: it uses a fallback or a recovery that is named, counted and
published with the replay document. `decfilm.ReadMatchInfo` reads, from the header chunk alone, what chunk 0 says of the match
(game variant fields, map-variant ids, start time).

[`FORMAT.md`](FORMAT.md) describes the format level by level and says, for each part, what is read, what is recovered and what
is not read. [`GLOSSARY.md`](GLOSSARY.md) maps the French vocabulary of the sources to English and to the names used by
libfilmshell (OpenSpartan, MIT), a Rust decoder of the same format. Four tables are taken from libfilmshell, each with its credit header and its licence text: the score responses that name
the game-event messages (`reponsesdejeu/data/reponses.tsv`), the medals of the game (`medalname/data/medals.tsv`), the damage effects (`damageeffects/data/effects.tsv`) and the names of the variant options (`internal/variantoption/data/noms.tsv`); see
[`NOTICE.md`](NOTICE.md). Two methods are also libfilmshell's, and no code is copied: how a life ends (the controller gives the body up at a death; the game deletes it still controlled when a round ends) and how a hit is applied to a unit's real life.

A delta packet is *closed* when the reading ends on its last terminator with at most seven zero bits left. The share of packets
read to the end, measured on 2026-11-12 on 38 films:

| Build | HI_1_13_0 | HI_1_12_0 | HI_1_11_0 | HI_1_10_0 | HI_1_9_0 | HI_1_8_0 |
|---|---|---|---|---|---|---|
| Closed packets | 99.85 % | 99.95 % | 99.85 % | 96.56 % | 98.81 % | 73.43 % |

Closure says that packet widths are right, not that every field is decoded; see `FORMAT.md` section 9.

## Speed

`replay.Options.Vitesse` (`OptionsVitesse.Fils`) is the number of threads the decoder may use; the zero value is one thread, which is the behaviour of earlier versions. The real number is the least of the option, `GOMAXPROCS` and `replay.MaxFils` (8), and the number of goroutines that compute at the same time is at most `Fils` (none at one thread). The document and the facts file do not depend on it: they are identical, byte for byte, at 1, 2, 4 and 8 threads. Decoding the 13 films of `bench/films.tsv` with the minimal options of the bench (the decoder alone, not a full replay generation):

| Version | Threads | 13 films, total (s) |
|---|---|---|
| v1.5.0 | 1 | 71.6 |
| v1.6.0 | 1 | 35.8 |
| v1.6.0 | 2 | 30.1 |
| v1.6.0 | 4 | 27.8 |
| v1.6.0 | 8 | 26.7 |

The readings are in `bench/releves/v1.5.0.tsv` and `bench/releves/v1.6.0.tsv` (protocol in `bench/README.md`). The method of reading the chunks of a film on several threads owes to nuzzles' parser `halo_api`; see [`NOTICE.md`](NOTICE.md).

## Install

```
go get github.com/JGtm/halo-infinite-film-decoder@v1.13.0
```

Works from any Go module; no `replace` directive is needed. The module requires
`github.com/JGtm/halo-infinite-files-reader` and `github.com/JGtm/halo-infinite-map-images`; `go get`
brings them in.

## Example

From `decfilm/example_test.go`, compiled and run by `go test` (its output is checked):

```go
film, err := decfilm.LoadDir("../replay/testdata/minifilm_000d5950", nil)
if err != nil {
	log.Fatal(err)
}
deaths, err := decfilm.ScanDeaths(film)
if err != nil {
	log.Fatal(err)
}
victims := map[uint64]bool{}
for _, d := range deaths {
	victims[d.XUID] = true
}
fmt.Printf("%d deaths, %d distinct victims\n", len(deaths), len(victims))
// Output: 93 deaths, 8 distinct victims
```

The directory is a minimal film that ships with the module's tests: a few chunks of a real match, in which
every player identifier is fictitious (see `NOTICE.md`). A full film is a directory of chunk files; pass the
manifest's `[]decfilm.ChunkMeta` instead of `nil` when you have it.

To go from a film to a replay document, pass the loaded film to
`replay.BuildFromFilm(ctx, matchID, titleSlug, film, replay.Options{MapQuant: &entry})`, where `entry` is the
map's line of the map-bounds catalogue read with `decfilm.LoadMapQuantCatalog(path)`. That catalogue (the
world bounds and quantisation of each map) is yours: the module does not embed it, and a map it does not
list is refused with `decfilm.ErrUnknownMapBounds`. The optional map props and structural footprints of the document
(`replay.Options.Geometry` and `Structure`) also come from your own map data (see `github.com/JGtm/halo-infinite-map-images`).

## Requirements

- Go 1.26.11 (`go.mod`).
- No cgo to build or to use it: `CGO_ENABLED=0 go build ./...` and `go vet ./...` pass, no production
  package links C code. A few tests import `github.com/JGtm/halo-infinite-map-images`, which reaches the cgo `ooz` decoder through
  `github.com/JGtm/halo-infinite-files-reader`; running them needs `CGO_ENABLED=1` and a C++ compiler (see the `github.com/JGtm/halo-infinite-files-reader`
  README).
- Catalogues are provided by the caller: the map-bounds catalogue above, and the map data of the options.
  A film whose map has no entry is set aside, never decoded with another map's widths: `decfilm.Decode`
  returns `decfilm.ErrCarteAbsente`, and the position scans return `decfilm.ErrUnknownMapBounds`. The kill
  feed alone (`ScanDeaths`, as in the example) needs no catalogue.
- The `research/` packages and the files tagged `research` are the maintainer's instruments. They read a
  local corpus of films that is not in this repository and build only with `-tags research`. They are not
  an API.

## Layer revisions and unknown builds

Each of the five layers has a revision constant, the fingerprint of its production sources (comments and
tests do not count): `source-...`, `profile-...`, `grammar-...`, `killsource-...`, `objectives-...`. A
change to a layer's behaviour changes its revision, committed golden files pin them, and a consumer that
stores decoded facts can compare the revision it stored with the current one (`decfilm.Rev` is the
kill-feed revision) to know what to decode again. `revision` is the mechanism; `go test ./revision/` plays
it.

`decfilm.GrammarRev` and `decfilm.ProfileRev` give the revisions of the grammar and profile layers. A
consumer that keeps decoded facts should compare them as well as `decfilm.Rev`: a grammar or profile
change can alter the facts without moving the kill-feed revision.

A film of a build, or of a chunk format, that the profile table does not list is never read as the nearest
build: the decoder returns an error that names the build (`ErrUnknownBuild`, wrapped with it), counts it
(`decfilm.UnknownBuildExpvarPairs`) and leaves the film aside. Supporting a new build means adding a
measured line to the profile table, with its proof.

Both typed errors are exported by the facade, `decfilm.ErrUnknownBuild` and `decfilm.ErrUnknownFormat`
(a chunk format the table does not list), so a caller tests them with `errors.Is`. `replay.CleDuFilm` (or
`replay.CleDeChunk0`, from the bytes of `chunk_00`) returns the key a film writes and, in its `Err` field,
the error the table opposes to it; `decfilm/erreurs_typees_test.go` plays it on a build and a format that
the table does not know.

## Credits

- **Den** (libfilmshell, OpenSpartan, MIT): the tables of the score responses, of the medals, of the damage effects (with the weapon that owns each effect) and of the variant option names, the width of several view A messages, the reading of the zone markers and of the stat definitions as a witness, and two methods (how a life ends, how a hit is applied). The credit header and the licence text sit next to each table; see [`NOTICE.md`](NOTICE.md).
- **llampwall** (GitHub, repository `llampwall/installation-08`): the readings of the player's gestures and of the crouch and jump commands, of the shooter by control place, of the aims without a position, of the weapon in hand, of the ammunition carried, of the positions and aim at full rate, of the projectiles that stick to another entity, of the pad candidates and equipment pads, of the offset of a shot in its frame, of the slots on a damage line and of the offsets of the barrels block of a weapon tag (`weaponcanon`, read with `hiweapon`), all written again under this module's rules, the 3D replay reader built on this decoder, the English wording of most error and log messages (translations of the contributor's copy, see [`NOTICE.md`](NOTICE.md)), and the values of the `jpt!`, `proj` and `scbd` tags of the Disruptor, the Shock Rifle and the Ravager, read from the game data, which replaced adjusted coefficients with physical rules in the hit count (`precisionrules/data/regles.tsv`).
  - Version v1.13.0 adds, from the same copy (project Hindsight, commits `c63876f2`, `347ec3c9`, `26e8ee5e`, `93eb6c72`) and written again here: the message lists of the films of version 1.10 and before, whose fire messages lack the hit kind and, in 1.8 and before, the final position; and the two amounts of a damage message (`damage[].amt`), the barrel of a shot (`shots[].secondBarrel`), the weapon commands held on foot (`controlSpans[]`), the overtime clock (`overtimeClock[]`), the scope and teleport messages behind another message, the scope exits the film does not write, the names of the ping lines, the refusal of a projectile link the aim contradicts, the flag actions of leaving players and late rounds, the lives kept through a silence, the pad previews, the overshield value, the body velocity, the millisecond bounds of sprint and clamber and the grenade selections (see [`NOTICE.md`](NOTICE.md)).
  - Version v1.12.0 adds, from the same copy (project Hindsight, commits `96b2a4cd`, `aebe990c`, `91865563`) and written again here: the fall of a dropped flag and the height of a loose Oddball (`flagCarries[].spans[].path`, `objectiveObjects[].pts[].z`), and the bounds of a skull carry dated by the take and the drop of the ball weapon, with their measurements.
  - Version v1.11.1 adds, from the same copy (project Hindsight, commit `aad49ba3`) and written again here: the 250 ms window that links a dispenser grenade to its detonation on a matchmaking film, with its measurement.
  - Version v1.10.0 adds, from the same copy and adapted here: the damage category, the shots of every fire record with the source of their position, the charged shot, the pings, the dispenser grenades, the pushes of objects, the grapple on an object, the flight of ground weapons, the candidates of a pad, the zone type and height, the equipment pads, the declared mode, the score curve laid after the fact, the kill-line rules and the player table (see [`NOTICE.md`](NOTICE.md)).
- **nuzzles** (the Rust parser `halo_api`): the method of reading a film's chunks on several threads, behind the parallelism of `replay.Options.Vitesse`; no code taken.

## License

AGPL-3.0, the repository license (`LICENSE`, `NOTICE` at the repository root). The module itself imports
no GPL code. Its tests reach `ooz` of `github.com/JGtm/halo-infinite-files-reader` (GPL-3.0) through `github.com/JGtm/halo-infinite-map-images`, so a binary that links
those test dependencies is GPL-3.0-compatible only; see `ooz/NOTICE.md` of `github.com/JGtm/halo-infinite-files-reader`. The origin of the
embedded tables and of the test films is in [`NOTICE.md`](NOTICE.md). This is a summary, not legal advice.

## Contributing

Issues and pull requests on this repository. From the module directory: `go vet ./... && go test ./...`. The repository convention is French-language
code comments and many French identifiers, so expect them in the source. Regenerating a fixture or a golden
file needs the maintainer's local film cache and is described in the `PROVENANCE.txt` next to each
fixture; a layer's revision golden is rewritten by its gate (`LEVELUP_UPDATE_<NAME>=1 go test ...`, the
exact command is in the failure message). Design: [ADR 0034](../../docs/adr/0034-film-decoder-profile-and-layers.md)
(the decoder), [ADR 0037](../../docs/adr/0037-film-intermediate-representation.md) (the intermediate
representation), [ADR 0041](../../docs/adr/0041-go-modules-under-libs.md) (modules under `libs/`).

## Not affiliated

Not affiliated with Microsoft, 343 Industries or Halo Studios; use it within the game's terms of service,
on films from your own matches.
