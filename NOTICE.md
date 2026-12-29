# NOTICE — origin of the data files of `libs/film`

This module is licensed AGPL-3.0 (see `README.md`). It contains two kinds of data files that are not source
code: five small tables embedded in the binary, and test fixtures made of film bytes. This page says where
each comes from. Nothing here is Microsoft, 343 Industries or Halo Studios software; the module is not
affiliated with them.

## Embedded tables (`go:embed`)

All five are identifiers, labels and points, not content of the game: no mesh, texture, sound or script.

| File | What it is | Origin |
|---|---|---|
| `damagetag/data/jpt_ids.txt` | 468 identifiers (32-bit, hexadecimal) of the `jpt!` damage-effect tags that a film can name as the source of a death | Listed on 2026-07-26 by the maintainer's own tool from the headers of the 126 `.module` archives of his Halo Infinite installation (fourCC group at offset `+0x14`, identifier at `+0x28`). The file keeps the identifiers only; the header says how it was produced |
| `damagetag/data/labels.tsv` | 468 lines, one per identifier: class (`ARME`, `MELEE`, `VEHICULE`, `GRENADE`, `OBJET_EXPLOSIF`, `DEGAT_GLOBAL`, `INCONNU`), status (`VALIDE`, `SOUS_RESERVE`, `AMBIGU`, `INCONNU`), name, detail | Precomputed by the maintainer from the same listing and from measurements on his own films. The names are the display names the game gives its weapons and vehicles; the classes and statuses are the maintainer's, each with the reason in the `detail` column. A line marked `AMBIGU` is never published by the decoder |
| `killicon/data/rules.tsv` | 58 rules that bridge a damage source to the name of a kill-feed icon sprite | Written by the maintainer; each rule carries its justification. The file names sprites, it does not contain them |
| `reponsesdejeu/data/reponses.tsv` | 4,804 lines: for each of the 11 groups of mode-script event files, every rank of its event tree (the response's name in the script, its kind, and for the 423 personal-score responses the points and English label; text ids; whether the rank is unsure) that a game-event message of a film can name | **Taken from libfilmshell** (Dend, OpenSpartan, MIT licence, `src/game/events_data.rs`, commit `ad17521`), with its credit header kept in the file and its licence text in `reponsesdejeu/data/LICENSE-libfilmshell`. Kept: every rank of the trees, with the name and the kind of each response and the points of those that give score (the medal and vehicle enumerations and the announcer text of the source are not kept). Transformed: one tab-separated line per rank, text ids as hexadecimal, the group named by its script files. The ranks were checked against the maintainer's own films and against the API's personal score (see the replay chronicle, v119) |
| `medalname/data/medals.tsv` | 157 lines, one per medal of the game: the sorting weight and the medal index that a highlight event of a film carries (bytes 47 and 59), and the medal's English name | **Taken from libfilmshell** (Dend, OpenSpartan, MIT licence, `src/game/medals_data.rs`, last commit on that file `291f85e`), with its credit header kept in the file and its licence text in `medalname/data/LICENSE-libfilmshell`. Kept: for each medal, the game's index (the discriminant of the source's `Medal` enum), the sorting weight and the English name (the kind, the difficulty and the personal score of the source are not kept). Transformed: one tab-separated line per medal, ordered by weight then index. Checked against the 124 pairs measured on the maintainer's own films (all 124 found, same weight, index and name) and against the `sortingWeight` of the official Waypoint medal catalogue (151 medals, all equal) |
| `internal/variantoption/data/noms.tsv` | 148 lines, one per variant option of the game: the 32-bit hash that a film writes for the option (the murmur3 of its lowercase name) and its name | **Taken from libfilmshell** (Dend, OpenSpartan, MIT licence, `src/game/options_data.rs`, constant `OPTION_NAMES`, and the option keys of its `MODES` table), with its credit header kept in the file and its licence text in `internal/variantoption/data/LICENSE-libfilmshell`. Kept: the hash and the name of each of the 98 lines of `OPTION_NAMES`, and 50 names of the `MODES` table (options of the Extraction, Gun Game and VIP modes) whose hash a film of the maintainer's park writes (the per-mode defaults of `MODES` are not kept). Transformed: one tab-separated line per option, the hash as eight hexadecimal digits. Checked: the hash of every name was replayed here (murmur3 x86 32-bit, seed 0, lowercase name) and equals the hash of the line (148 of 148); a test refuses a line that does not replay. Measured on 41 films of the maintainer's park with the 98 names of v1.7.0: 365 of the 409 option hashes read are named; with the 148 names, the distinct hashes left without a name on the park's replays fall from 64 to 14 |
| `damageeffects/data/effects.tsv` | 468 lines, one per damage effect of the game: its tag id and what it belongs to (a weapon, a melee strike, a grenade, the world...) | **Taken from libfilmshell** (Dend, OpenSpartan, MIT licence, `src/game/damage_data.rs`, commit `ad17521`), with its credit header kept in the file and its licence text in `damageeffects/data/LICENSE-libfilmshell`. Kept: the tag, the cause and, for the effects that deal damage, the amounts (bounds, shield and body multipliers, flags, radius). The weapon owner of 126 effects is kept too (`weapon` column of `damage_data.rs`), with the other weapon tags of the same weapon read from `src/game/items_data.rs` of the same commit (same weapon name, or `parent` chain). Transformed: one tab-separated line per effect, the cause in lowercase, the flags in hexadecimal; the projectile lists of the source are not kept. The set of weapon effects was checked against the API's hit counts (see the replay chronicle, v124) |
| `chattername/data/names.tsv` | 291 lines: the index of an entry of the game's vocalization tables (the 12-bit `line` of a film's chatter message), the 32-bit hash the game records for it, and its short name | Found by the maintainer by dictionary search and kept only when the hash of the name (MurmurHash3 x86 32-bit, seed 0) equals the recorded hash, which the maintainer read from the game's dialogue tags on the local installation; the test recomputes every hash. No game file and no spoken text is reproduced. Not taken from libfilmshell, which names no vocalization. Valid for the builds HI_1_12_0 and HI_1_13_0 only |
| `weaponcanon/data/canons.tsv` | 194 lines, one per `weap` tag of the game: the weapon identifier (the tag in the high 32 bits, the catalogue variant `42c9679f` in the low 32 bits), the number of barrels and, for the first barrel, the bounds of the shots per trigger pull, the projectiles per shot and the bounds of the rate of fire | Computed by the maintainer from the `barrels` block of each `weap` tag of his own installation, read with the `hiweapon` package of `halo-infinite-files-reader`; the offsets of that block were measured by llampwall (hindsight / infinite-theater-3d project), who is credited in that package and in the header of the file. The file keeps numbers only: no game file, no name, no tag content. Regenerated and checked against the installation by `go test -tags gamefiles ./weaponcanon` (`TestRegenerer`, `TestFraicheur`) |
| `precisionrules/data/regles.tsv` | The rules that bring the film to the count of the Halo API: weapon roles, projectile types that count as a shot, damage-effect groups with physical and adjusted hit coefficients, per-target-category coefficients | Constants measured by the maintainer on 2026-12-06 against the API's own per-player figures (regression on half of the matches, check on the other half). Tag identifiers and numbers only; no game file and no name |

## Test fixtures

- **Film chunks** (`replay/testdata/minifilm_*`, `internal/facts/killsource/testdata/minibobine_*`,
  `internal/grammar/signaux/testdata/pied_bloc_*`, `internal/grammar/testdata/v41_chunk_he.bin`, `internal/grammar/testdata/vue_a_*.bin`): byte
  ranges of the Theater films of matches played on the maintainer's account, matches that are public in the
  game's match history. Each directory has a `PROVENANCE.txt` saying which bytes of which film it keeps and
  how to regenerate it. They are the only bytes of the game's own recordings in the module, and they are
  small cuts, not whole films.
- **Player identifiers are fictitious.** The Xbox identifiers (XUIDs) and the gamertags that a film carries
  were replaced, in the chunk bytes, in the decoded facts, in the golden files and in the tests, by invented
  ones. The rule is deterministic: the invented identifier of a real one is `0x0009000000000000` plus the
  first eight bytes of SHA-256 of a public seed (`levelup/identifiants-de-test-fictifs/v1`) followed by the
  real identifier on eight big-endian bytes, read big-endian and masked to 48 bits. The range is the one the
  decoder requires to locate a film's player table. `testdata/IDENTITES.tsv` lists every invented identifier
  of the module (and the seven made-up identifiers some tests use, which belong to nobody); a test
  refuses any identifier of that range that is not in the list. The real identifiers are not in the
  repository. The replacement keeps every length and every position, so the decoded values (indexes, times,
  counts) are unchanged.
- **Derived fixtures** (`*.golden`, `facts.json`, `inputs_*.bin.gz`, `equivalence/*`, the JSON fixtures):
  outputs of this decoder on the films above, regenerated by the tests that read them; they are data, not
  recordings.
- **Map bounds catalogue** (`internal/grammar/testdata/map_quant_bounds.json`): for each map, the minimum and
  maximum of the world bounds on the three axes and the axis widths, as numbers measured by the maintainer's
  own tool on the game's maps; no mesh, no geometry. It is a byte-for-byte copy of the catalogue the
  maintainer's application ships, kept equal by `TestLesBornesDeTestSontLeCatalogueLivre` (which runs when the
  module is tested inside that application's repository).
- **Mini reels of `testdata/corpus_objectifs`**: prefixes of two matches of the maintainer, kept byte for
  byte as taken; see that folder's `README.md`. Each chunk is cut before the first session-population packet
  (type 8), the packet that carries player identifiers in a replication chunk: they hold no XUID and no
  gamertag, and no test of this module reads them.
- **Notes on the game's binary** (`internal/grammar/testdata/ecs_table.tsv`, and the `Preuve` / source comments of the
  profile tables): component names, offsets and function addresses that the maintainer read from the game's
  executable with a disassembler, so that a decoder line can say where it comes from. They are
  observations, not code of the game.
- **Maps, weapons and medal names** that appear in fixtures and tables are the names the game itself shows
  for them.
- **Stat definitions of the reference reader** (`internal/grammar/testdata/emplacements_temoin.tsv`, licence text in
  `internal/grammar/testdata/LICENSE-libfilmshell`): for 47 films of the builds HI_1_12_0 and HI_1_13_0, the list of the
  scoreboard slot definitions (rank, name, kind, aggregation, sort, display, precision, id) that libfilmshell (Dend, OpenSpartan,
  MIT licence, `src/variant_stats.rs`) reads in chunk 0, as the maintainer's probe printed them; and the ids of 12 films that
  libfilmshell reads no list in. No player identifier. The test compares this decoder's reading of the same chunk 0 with it.

## Prior art consulted

- **libfilmshell** (Dend, MIT licence, https://github.com/OpenSpartan/libfilmshell, tree published on 2026-11-09;
  the exact commit read was not recorded). Its reader showed that a position names its quantization region (an
  index, then three axes at the widths of THAT region), where this decoder applied the widths of the played
  region to every index. The reading was then checked against the game's executable (`FUN_14076e524`, the
  per-region table filled by `FUN_140be9a14`) and measured on the maintainer's own films. No line of libfilmshell
  code is copied or translated into this module; the region tables of the map catalogue are produced from the
  game's files by `cmd/mapquant-build`, not taken from libfilmshell's own tables.
- **libfilmshell again, for the match information of `chunk_00`** (same author, licence and tree). The paths of
  the game variant's Bond fields that this decoder reads (score to win, time limit, respawn time, overtime,
  starting loadout, options, string block), the two 16-byte blocks that hold the map variant's asset and version
  identifiers, and the start time were taken from its description of the format, then checked on the
  maintainer's own films: the decoder agrees with libfilmshell on every field of the 1,791 films that library
  reads, and differs on the name and description of one film, whose string table says otherwise. The Bond reader
  of this module is its own code (a reader by field paths over the bit stream, the strings found through the
  variant's offset table); no line of libfilmshell code is copied or translated.
- **libfilmshell, a third time, for the score responses of the game-event messages** (same author and licence, commit
  `ad17521`). Unlike the two entries above, a DATA file is taken here: `reponsesdejeu/data/reponses.tsv` reproduces,
  in this module's own format, the event trees of `src/game/events_data.rs` (names, kinds and personal-score points), because
  that table comes from the game's mode scripts, which this decoder does not read. The file keeps the credit header,
  the licence text sits next to it (`reponsesdejeu/data/LICENSE-libfilmshell`) and the README names libfilmshell
  in its credits. The reading of the messages themselves (the bit layout, the script group, the recipients) is this
  module's own code; no line of libfilmshell code is copied or translated.
- **libfilmshell, a fourth time, for the medals of the game** (same author and licence, last commit on the file
  `291f85e`). `medalname/data/medals.tsv` reproduces, in this module's own format, the medal list of
  `src/game/medals_data.rs` (index, sorting weight, English name), because that list comes from the game's files, which
  this decoder does not read. The file keeps the credit header, the licence text sits next to it
  (`medalname/data/LICENSE-libfilmshell`) and the README names libfilmshell in its credits. The reading of the highlight
  events is this module's own code; no line of libfilmshell code is copied or translated.
- **libfilmshell, a fifth time, for the end of a life** (same author and licence). The method of `src/owners.rs`,
  `src/motion.rs` and `src/lives.rs` is taken: a life's biped is created with the player who controls it, the player gives it up when he
  dies (a death) and the game deletes it still controlled when a round ends, so the two ends are read apart. The
  replay document publishes them as `tracks[].endReason` and `releaseFrame`, and decides each life's cause of end,
  `tracks[].endCause`, with libfilmshell's rule for a death: a life ends in a death only where the scoreboard counts one
  (`died_at` of `src/lives.rs`), so a release that the end of a match causes is not a death. The reading of the
  `unit-control` component and of the DEL records, the body-by-body bookkeeping of the assembly
  (`replay/tracks_fin_par_commande.go`) and the decision of the cause (`replay/tracks_cause_de_fin.go`) are this module's
  own code; no line of libfilmshell code is copied or translated.
- **libfilmshell, a sixth time, for the damage effects** (same author, licence and commit): `damageeffects/data/effects.tsv` reproduces, in this module's own format, the cause, the damage amounts and the weapon owner of each damage effect of `src/game/damage_data.rs`, because that table comes from the game's damage tags, which this decoder does not read. Same credit header, same licence file; the README names libfilmshell in its credits. The **method** of `src/game/hit_damage.rs` is also taken: a hit of a fixed-amount effect is applied to the unit's real life (shield first, then body, with the tag's flags), the hits that the table cannot size are measured on what the life loses, and a headshot that finishes the unit takes what remains. The reading of the damage messages, of the two vitality components of the biped, and the code that applies the method (`damageeffects/effects.go`, `replay/degats_en_points.go`, `replay/vie_des_bipedes.go`) are this module's own code; no line of libfilmshell code is copied or translated.
- **libfilmshell, a seventh time, for the frozen round values of the scoreboard** (same author and licence, tree published
  on 2026-11-09). Its reader of the statborg components (`src/components.rs`, `StatFinalizedRounds`) gave the layout of
  components 28 to 55: a 32-bit mask of ended rounds, then two values per set bit, each behind a "default" flag; its
  snapshot reader (`src/gamestate.rs`) reads the 28 current-round rows only. The layout matches the game's reader
  (`FUN_142ed3c50`, already ported for the walk as `grammar.consumeStatborgFinalized`), and the order of the values, the
  meaning of the default flag, the rounds a record carries and the player the values belong to were measured on the
  maintainer's own films (see `FORMAT.md`, section 5). The reader of the record components (`internal/grammar/signaux/statborg_figees.go`)
  and the publication per player and round (`internal/facts/objectives/frozen_rounds.go`, `replay/score_timeline_figees.go`)
  are this module's own code; no line of libfilmshell code is copied or translated.

- **libfilmshell, an eighth time, for view A** (same author and licence, tree published on 2026-11-09). The widths of the payloads of genres 13 (`motor_system_interruption`),
  27 (`controlToggleResponse`) and 117 (`EquipmentTranslocatorTeleportEffects`) of view A (`src/events.rs`, the `match` on the event type) are taken, as
  is the attribution of genres 75 (`AIDialog`) and 76 (`Dialogue2D`) to the spoken line and the announcement; the widths were then proved on the maintainer's own
  films (a frame read with these widths ends where its declared end is). The reading, the chatter and announcement channel and the publication
  (`internal/grammar/vue_a_charges_effets.go`, `internal/grammar/repliques.go`, `replay/document_repliques.go`) are this module's own code; no line of libfilmshell code is copied or translated.
- **libfilmshell, a ninth time, for the names of the variant options** (same author and
  licence). `internal/variantoption/data/noms.tsv` reproduces, in this module's own format, the `OPTION_NAMES` table of
  `src/game/options_data.rs` (hash and name), because those names come from the game's files, which this decoder does not read
  (a film carries only the hash of an option's name). The file keeps the credit header, the licence text sits next to it
  (`internal/variantoption/data/LICENSE-libfilmshell`) and the README names libfilmshell in its credits. Each name is proved by its
  hash before it enters the table. The names of 50 more variant options (modes Extraction, Gun Game and VIP) come from the
  `MODES` table of the same file (`src/game/options_data.rs`): each name is kept only because its hash (murmur3 x86 32, seed 0,
  lowercase) is the one a film writes. The reading of the options (the Bond path and the value layout) is this module's own code; no
  line of libfilmshell code is copied or translated.
- **libfilmshell, a tenth time, for the zone markers and the stat definitions** (same author and licence). The reading of the
  navpoint visual state groups (`src/navpoint.rs`, `src/zones.rs`: the first group's team is the owner, `has_progress` the capturing
  team and the `contested` state, `control_point` the letter) and of the stat definitions of the variant (`src/variant_stats.rs`: path
  3.21.0.i and field ids) showed where to look and what to check. No table is copied: the three string ids of the groups and the
  `contested` state are recomputed (murmur3 of the names) and a test compares them with the constants of libfilmshell. The readers
  (`internal/grammar/canal_des_etats_de_marqueur.go`, `internal/grammar/film_emplacements_du_tableau.go`, `replay/zone_lettres_lecture.go`)
  are this module's own code; no line of libfilmshell code is copied or translated.
- **llampwall, for the decoder additions of a 3D replay reader** (GitHub user `llampwall`, public repository `llampwall/installation-08`, a fork of this decoder, revision `a66b791`). The contributor found that the optional 5-bit
  field of a control entry carries the crouch button (bit of value 1) and the jump button (bit of value 4), proposed publishing the player's gestures
  read in view A (the melee strike and the started throw), and measured that the reloads written twice at the same instant are copies of the reload in progress. This module's
  readings (`internal/grammar/commandes_de_controle.go`, `internal/grammar/pas_des_commandes.go`, `internal/grammar/gestes.go`, `replay/document_stances_commandes.go`,
  `replay/document_gestes.go`) are written again under its own rules and measured again on the maintainer's films; no line of the fork is copied. The slide the fork deduces from the sprint and the
  speed is not taken. Four further additions are taken from the same work and written again: the film source by path (`filmcache/source_par_chemin.go`), the map catalogue read from bytes (`decfilm/catalogue_octets.go`), the three axes (`forward`, `up`, `scale`) of a weapon pad in the query layer (`replay/map_weapon_pads.go`), and the ammunition of each inventory delta kept in the facts file (`replay/filmfacts_munitions_delta.go`). The contributor also wrote, in that copy, the reading of the desired weapon set from the delta frames and the publication of the ammunition carried (`internal/grammar/canal_du_jeu_darmes.go`, `replay/document_arme_tiree.go`, `replay/ammo_reads.go`), and the ideas of publishing the pad candidates, of reading equipment pads and of tying the explosion of a throw to it (`replay/ground_weapon_pad_candidates.go`, `replay/powerup_pads.go`, `replay/grenades_detonation.go`); all are written again under this module's own rules, with their own coverage and a place in the facts file. The same copy also publishes the positions and the aim at full rate, and the height and the flight of the projectiles at the film's rate (`tracks[].fullRate`, `projectiles[].z` and `projectiles[].fullRate` here, in `replay/tracks_plein_debit.go` and `replay/projectiles_plein_debit.go`), written again with this module's shared rank index and its own counters, without the columns of the stick. The reading of the control place in the shots (the fact that a shot record binds its place to the unit that fires, and the idea of dating the hold of a place by these bindings; `replay/places_de_controle.go`) and the idea of reading the aims without a position on every film and pouring them into the aim columns of the full rate (`replay/tracks_visees_seules.go`) also come from the same copy; the code is written again under this module's own rules (rules named P1 to P4, holds bounded by the reading, a named and counted fallback, a coverage by source). The same copy also reads the projectiles that stick to another entity (the attached branch of the parent state of a projectile, `projectiles[].attach`); the reading is written again here (`internal/grammar/canal_des_projectiles_colles.go`, `replay/projectiles_colles.go`), with the pose published raw instead of dequantized over a range fitted on the contributor's own client, with the projectiles that are born stuck read as well, and the ones without a published flight published in their own layer (`attachments[]`). Two last readings come from the same copy and are written again here: the offset of a shot inside its frame (`shots[].o`, `replay/document_tracks.go`) and the slots of the victim and of the responsible unit on a damage line (`damage[].slot` and `damage[].by`, `replay/document_damage.go`). The contributor's 3D replay reader, built on this decoder as a library, and the measurements that came with these readings are credited to llampwall as well. No line of the fork is copied or translated.
- **llampwall, for the readings of version v1.10.0** (same contributor, repository since renamed `llampwall/hindsight`; that copy numbered its changes 131 to 150, which this module's schema 151 covers, see the chronicle entry `v151` in `replay/document_chronicle.go`). Taken from that copy and adapted to this module's rules, with their own coverage and a place in the facts file: the damage category of each damage message (`damage[].category`, `hits[].category`), every fire record published as a shot with the source of its position (`shots[].ps`) and the shot of a player standing still, the charged shot (`shots[].charged`), the placement of an unplaced grenade throw (read here from the handle of the projectile it creates rather than taken at the nearest sample), the pings (`pings[]`), the grenades of a dispenser (`grenadeItems[]`), the pushes of objects (`objectKnockbacks[]`), the grapple on an object (`grappleLines[].item`), the rest and flight of a ground weapon and the occupations of the pad candidates (`groundWeapons[].flight`, `padCandidatePicks[]`), the type and height of an objective zone, the equipment pads of the map, the declared mode and the score curve laid after the fact (`decfilm/declared_mode.go`, `replay.AttachScoreTimeline`), the kill-line rules (`internal/facts/killsource`, `killicon`, `damagetag`), the cause of each kill (`killCauses[]`), the player table of the film (`decfilm.ScanFilmPlayerTable`) and the shield of a track point taken from the frame's last record. That repository is under the GNU AGPL v3 with an additional term under section 7(b) (the contributor's copyright line and the author attributions of their `NOTICE.md` and `README.md` are preserved); this module is under the same license. The chunk cache, the score-target table and the English wording of messages of that copy are not taken.
- **llampwall, for the message lists of the older films** (same contributor, repository `llampwall/hindsight`, commits `c63876f2`,
  `347ec3c9`, `26e8ee5e` and `93eb6c72`). The contributor found that the films of version 1.10 and before do not write the
  three-bit hit kind of a fire message, that the fire message of a 1.8 film ends before its final position, that a film whose
  version table differs on one kind stays readable for all the others, and that the action key of a motor interruption never
  exceeds 99. The readings (`internal/grammar/vue_a_charges_tir.go`, `internal/grammar/vue_a_versions.go`,
  `internal/grammar/vue_a_charges_effets.go`) are written again under this module's rules: the missing hit kind is set by the
  profile of each build (`internal/profile/ecriture.go`) and measured on the maintainer's films.
- **llampwall, for the message fields of version v1.13.0** (same contributor and repository, commits `5c36691f`, `f646ab43`,
  `f3642424`, `4b1d3f9b`, `af6a83ab`, `7f5bbbe9`, `f40bc02d`, `d518b54b` and `c1f2b689`). The contributor found the two signed
  amounts of a damage message, the barrel bit of a shot, the alternate-mode bit of a control entry and the form of the
  `controlSpans[]` layer, the teleport and scope messages written behind another message, the three ping lines and their names
  in the game's string table, and the use of the overtime clock. The readings (`internal/grammar/vue_a_charges.go`,
  `internal/grammar/commandes_de_controle.go`, `internal/grammar/zoom_events.go`, `internal/grammar/transloc_events.go`,
  `internal/grammar/pings.go`, `internal/grammar/canal_des_horloges.go`, `replay/control_spans.go`) are written again in this
  module's single walk of the film and measured on the maintainer's films; the held trigger is limited to the weapons whose
  charge the measurement confirms, and the overtime clock is read by the walk, not by a vote over candidate positions.
  The scope exits the film does not write (commits `7f5bbbe9`, `6beca806`, `84fc0a6c` and `f5a17d7a`): the contributor found
  in the game's executable that a hit and a change of gun clear the zoom without a message, which two tag switches decide it,
  the 26 weapons that carry the weapon switch, the written exit at its own instant and the life that outlives its last
  position. The rules are written again (`replay/zoom_causes.go`, `replay/zoom_mains.go`, `replay/zoom_lives.go`,
  `weaponcanon/lunette.go`) as named and counted fallbacks; the weapon table and the single damage effect that leaves the
  scope up are checked against the maintainer's own installation (`weaponcanon/lunette_gamefiles_test.go`).
  The contributor also found that the launch direction of a projectile can contradict a shot (commit
  `14505caa`); `replay/projectiles_depart.go` is written again with its own measurement, threshold, named fallback and counter. Its speed test and speed table are not taken.
  The link first reads the creator that the film writes with each projectile (`replay/projectiles_createur.go`), which is
  this module's own reading and comes before these estimates.
- **llampwall, for the flag, life, pad and movement additions of version v1.13.0** (same contributor and repository, commits
  `c6a16bd2`, `462a0e98`, `19e072fd`, `d5a7e9f0`, `a5e1bc98`, `578f0538`, `9a5ff234`, `a441b934`, `3fec84ce`, `768ac9f8`, `71b2bc29`,
  `b2fd254e`, `6b8891f6`, `3f78c09b`, `330fedca`, `caeafe61`, `91380dd1`, `f546c835` and `8d918331`). The contributor found that the
  all-zero record of a leaving player is not a value, that a player's flag counter which no team counter carries is a misreading,
  that the scoreboard entry names the flag actions of a late round, that a player who never dies must not lose their life at each
  silence of the replication, that the game creates a holographic preview of a pad weapon thirty seconds before the weapon (and
  the publication of these previews), and proposed publishing the overshield value, the body velocity, the millisecond bounds of
  sprint and clamber and the grenade selections sent alone. The rules (`internal/facts/objectives/departures.go`,
  `internal/facts/objectives/flag_team_counter.go`, `replay/objectives_entries.go`, `replay/lives_decoupe.go`,
  `replay/ground_weapon_pads_apercus.go`, `replay/equipment_episodes.go`, `replay/tracks_plein_debit.go`,
  `replay/document_stances_ms.go`, `replay/grenade_swaps.go`) are written again under this module's rules, with named and counted
  fallbacks where a rule is deduced.
- **llampwall, for the English wording of the messages** (same repository, folder `third_party/film-decoder`, commits
  `6eb91d5e`, `845dd871`, `9783aa0d` and `b40ae893` of November 2026, marked `LOCAL-CHANGE`). The English wording of most error
  and log messages of the decoder starts from the contributor's translations. The messages the contributor's copy did not have
  (diagnostics and later code) were translated here, in the same style.
- **nuzzles, for the method of reading a film in parallel** (the Rust parser `halo_api`, version 0.6.1, read on 2026-11-22). Its way of reading the chunks of a film on several threads showed where the time of a decoding goes and what a thread budget can win. The parallelism of this decoder (`replay.Options.Vitesse`, `internal/grammar/fils.go`) is this module's own code, written for its own structures and measured on the maintainer's films (the output is identical at 1, 2, 4 and 8 threads); no line of that parser is copied or translated. The speed table of the release notes credits the same work.

## Third-party code

The module imports `github.com/klauspost/compress`, `github.com/pelletier/go-toml/v2` and `golang.org/x/sys`
(see `go.mod`), and `libs/gamefiles` and `libs/himap` of the same repository. Through `libs/himap` its tests
reach the vendored GPL-3.0 `ooz` decoder of `libs/gamefiles`; see `libs/gamefiles/ooz/NOTICE.md`.
