# The Halo Infinite Theater film format, and how this decoder reads it

A Theater film is the recording the game keeps of a match: a set of numbered files (chunks) that the Halo web services serve
for each match. This document describes how a film is built, level by level, and says for each level what this decoder
**reads** from the structure the film writes, what it **recovers** by a named search (a fallback, or a counted recovery), and
what it does **not read**. It is written for a developer who has not opened this repository. The Go sources are in French;
[`GLOSSARY.md`](GLOSSARY.md) maps their vocabulary to English and to that of libfilmshell (OpenSpartan, MIT), a Rust decoder of
the same format, which this document compares with where the two differ.

The format is not documented by the game's authors; it was recovered from the executable and by measuring films. Each section
ends with the files its statements come from.

## Conventions

- Bits are read most-significant first. `R(n)` reads n bits as an unsigned number. A read past the end of a buffer returns zero
  bits; the game's reader also rejects a packet that consumes more bits than it holds, and the decoder keeps both facts.
- Container headers are little-endian. A packet payload is a bit stream with no alignment.
- `FUN_xxxxxxxx` and `DAT_xxxxxxxx` are Ghidra auto-names of functions and globals of `HaloInfinite.exe` (image base
  `0x140000000`). The executable is not distributed here; the names let a reader with a copy find where a width comes from.
- In a *Sources* line, a bare file name is in the directory named just before it; libfilmshell files are in its `src/`.
- A width in the decoder's profile has one of three provenances: **read** (the executable's function is cited), **measured**
  (the executable of that build is not available; the value was measured on witness films against an oracle internal to the
  film) or **presumed** (neither; a test lists them).
- A delta packet is **closed** when the reading ends on the terminator of its last view with 0 to 7 zero bits left (section 4);
  closure is the decoder's measure of whether widths are right.

## Overview

```
film
 |-- chunk 0          manifest type 1   header: component registry, versions, build identity, game variant, player table
 |-- chunks 1 .. n-1  manifest type 2   replay chunks: a stream of packets (types 1, 2, 0, 8, 12, ... and 7 at the end)
 `-- chunk n          manifest type 3   highlights: kills, deaths and medals of the Theater timeline (the last chunk)
```

The header says how to read the replay chunks, which carry the match tick by tick as bit-packed replication data. The
highlights chunk is an independent timeline.

## 1. The container

The services give a manifest with each chunk's `{index, chunk type, start time in ms}`. This module fetches nothing: the caller
supplies the chunk bytes and, when it has it, the manifest. Only types 1, 2 and 3 occur in the manifests the authors
measured; a chunk present but absent from the manifest gets type 0, a convention of the decoder and not a value of the format.
A Big Team Battle film has up to 63 chunks, so its highlights chunk is `chunk_62` and the loader has no upper bound.

Chunks are indexed by the number in the file name, not by rank in the set supplied: a partial film that starts at `chunk_01` has
a data chunk at rank 0, which must not be taken for the header. At a numbering gap the decoder reads up to the gap and counts the
chunks it abandons.

**Compression.** The services deliver each chunk as zlib (first byte `0x78`). The decoder also reads a chunk stored raw or with
zstd (magic `28 b5 2f fd`), as its cache may keep it; the form is told from the first bytes, never from the file name. Inflated
chunks are kept for the life of a loaded film (a compressed chunk can weigh 89 MiB) and a packet payload is a slice of them.

**Packets.** An inflated replay chunk is a sequence of packets, a 16-byte header then the payload:

```
 | u16 type | 2 bytes | u32 size | u64 time (us) | payload ... |       little-endian header; the last packet of a data
                                                                        chunk is type 7 (CHUNK_END), size 0
```

The two bytes after the type are skipped; what they hold is not established. The packet walk, in order: (1) stop if
`offset + 16 + size` exceeds the chunk; (2) emit the packet, size 0 included; (3) stop after a type-7 packet; (4) stop, without
emitting, on a size-0 packet that is not type 7. On the measured films a size-0 packet in a data chunk is always CHUNK_END, last
in its chunk; degenerate size-0 headers occur only in chunk 0, which is never walked as packets. libfilmshell is stricter: it
accepts a chunk only if its walk ends exactly on the last byte, and otherwise splits the whole film on the marker `A0 7B 42`.

**Status.** Read: packet headers, the walk, chunk indexing, the three storage forms. Recovered: nothing. Not read: the two
header bytes; the payload of any type other than 0, 1, 2, 7, 8, 12. libfilmshell calls type 6 chunk bookkeeping and type 10 a
per-tick companion of type 0; no file here says what they hold (unverified).

*Sources: `internal/source/doc.go`, `film.go`, `zstd.go`, `source.go`; `internal/grammar/signaux/statborg_film.go`; libfilmshell
`container.rs`, `chunk.rs`.*

## 2. Chunk 0: the header

Chunk 0 is the game's film structure serialised field by field; it is not a packet stream. The offsets below are those of the
in-memory structure on `HI_1_12_0` and `HI_1_13_0`; the stream carries the fields contiguously, and everything after `0x0CB45C`
is one bit off byte alignment. Earlier builds have a shorter registry and version table, so every later offset moves: the decoder
keeps no absolute offset and derives positions from the end of the registry and from the build string.

```
offset    width                content
0x000000  32 bits              u32 film major version  (41 on HI_1_13_0, 40 on HI_1_12_0)
0x000004  32 bits              u32 format version      (27 on HI_1_12_0 and HI_1_13_0)
0x000008  0x659000 bits        component registry: 50 blocks of 0x4100 bytes (49 blocks before HI_1_12_0)
0x0CB208  0xF60 bits           version table: 123 u32, one per message kind of the event view (fewer on older builds)
0x0CB3F4  32 bytes             version string, e.g. "6.10026.19225.0"
0x0CB414  32 bytes             build string, e.g. "HI_1_13_0"                  <- the profile's build key
0x0CB434  32 bytes             flavour string, "release"
0x0CB454  32 bits              build id           0x0CB458  32 bits   changelist
0x0CB45C  1 bit                corruption-check flag; shifts everything after it by one bit
0x0CB460  2 x 256 bytes        two name fields (measured empty)
0x0CB660  32 bits              match start time (Unix seconds, the recorder's clock)
0x0CB664  3 x 32 bits          measured zero
0x0CB670  3 x 4096 bytes       three blocks, not interpreted
0x0CE670  2 x 16 bytes         map variant: asset id and version id (two GUIDs)
0x0CE690  ...                  body: game options, game variant, then 32 player records
```

**Versions and the profile.** The two leading `u32` are not interchangeable. The **format version** chooses the width of the
registry and of the version table (the game keeps one lookup table for each, keyed by it); the **major version** chooses the
layout of an event block of the highlights chunk (section 8); the **build** string chooses the width of structures the format
version does not separate. The decoder's *profile* is a table keyed by these three values, each line carrying its provenance. A
key absent from the table is never read as the nearest one: the decoder returns `ErrUnknownBuild` or `ErrUnknownFormat`, counts
it, and sets the film aside. Measured on 1,351 header chunks, (major, format) occurs as (41, 27) x 1123 `HI_1_13_0`; (40, 27) x
146 `HI_1_12_0`; (40, 25) x 39 `HI_1_11_0`; (39, 24) x 26 `HI_1_10_0`; (37, 24) x 10 `HI_1_8_0`; (38, 24) x 1 `HI_1_9_0`;
(33, 21) x 1 `HI_1_4_1`; (34, 23) x 1 `HI_1_5_1`; and five films of format 20, which have no identity section. Major 40 occurs on two builds. Three rows of
the game's own format table (formats 21, 23 and 25) disagree with the measurement, and the decoder follows the measurement (format 23: the film `58e6f72a`, the only one
of that format and build, holds 119 table entries per type where the game's table predicts 118).

**Registry.** A table of component names per entity type. An entity type is an *archetype*, identified by its block number `ti`
(0 to 49). A block is 64 entries of 260 bytes: a NUL-padded ASCII component name (`0x100` bytes) then a little-endian `u32`.
The named entries come first; an entry's position in its block is the *component index* `i`, the bit that an entity record's
presence mask addresses. The `HI_1_13_0` registry names 1,067 entries. It is identical between films of one build, so an FNV-1a
hash of the named entries identifies a build's component grammar; the hash is shared by `HI_1_8_0`/`HI_1_9_0`,
`HI_1_12_0`/`HI_1_13_0`, and `HI_1_4_1` with the major-33 films that have no identity. The `u32` after a name is passed by the game
to the component's reader: this decoder calls it the precision level, libfilmshell the row version, and whether it is a level, a
version or a mixture is not established. It is not the source of an absolute biped position's width (section 6).

**Identity.** The build string is found by searching for the prefix `HI_` in a 4,096-byte window after the registry, because the
registry's size varies. Five films of the authors' cache have no identity section; they are set aside and never read under a
neighbouring build's profile.

**Corruption-check flag.** The bit at `0x0CB45C`. When set, each present component of a record is followed by one guard bit and,
if that is 1, a 32-bit sentinel (`0x0bcddcba`); the same flag adds a guard bit and sentinel after each message of view A. The
game copies it into its run-time state only for films of major version `0x29`. It is 0 on all 1,605 films of the authors'
cache, so the guard path has never been exercised on a real film.

**Body.** The game reads the body (`FUN_1407ee138`, writer `FUN_1407ec560`) in this order: `R(3) R(3) R(2) R(7) R(64) R(32) R(3)
R(32) R(32) R(32)` (the first two are `game_mode` and `game_simulation`); a Bond message; a string of at most `0x80` bytes; two
`R(32)`; `R(1)` then, if set, `R(0x700)`; seven short fields; `R(1)` then, if set, the **game variant**; two strings of at most
`0x100` bytes; `R(32)`; `R(0x6C0)`; then the 32 player records. The variant is a Microsoft Bond CompactBinary (version 2) message
written byte by byte into the bit stream: a structure starts with its length, integers are 7-bit varints, a field header packs
`type | id << 5`. The decoder walks the whole body to the player table, skipping each Bond structure by its length, and reads
from the variant, by field path:

- the engine type and the playback flags `killcamEnabled` and `playOfTheGameEnabled`, which steer a few readers of view A;
- the match information that `decfilm.ReadMatchInfo` returns: name and description (first language of the variant's string
  table), score to win, time limit, minimum respawn delay, the seconds the variant adds to a respawn after a suicide and after a
  betrayal, the friendly-fire flag (the flag numbered 3 of the set of rule flags), overtime and last-chance durations, starting
  weapons and equipment, and the option hashes with their values (the flag return delay is the option `0x2b16b76f`); with the start time and the two map-variant GUIDs of the table above.
- the **definitions of the scoreboard slots** (the statborg): the list at path `3.21.0.i` of the variant, each element a struct: `0` the stat's id
  (murmur3 of its name in lower case), `1` the entry kind (2 a best-of, 3 computed), `3` how rounds aggregate, `12` the sort direction (-1: lower is
  better), `13` the display (0 a number, 1 a time, 2 a percentage), `15` the name, `17` the decimal precision of the stored value (a field at its default
  is not written: it reads 0). The reader is `film_emplacements_du_tableau.go`; the list is `profile.InfosDeMatch.Emplacements` (persisted with the
  identity, not published in the document). It equals libfilmshell's list on 47 films of `HI_1_12_0` and `HI_1_13_0`, and it is also found,
  self-consistent (every id is the murmur3 of its name), on the 10 films of `HI_1_8_0` to `HI_1_11_0` where libfilmshell finds none. A film without
  identification section has none. A definition's rank is **not** the component index of the statborg: definition 21 is `Spawns` on every film
  measured, while component 21 side A reads `zone_secures` in zones modes.

A field the film does not write is absent from the result, never zero (the writer omits an optional field equal to its
default). If the walk cannot cross the variant (a type it cannot skip, a length that does not land on its end byte, a depth over
32), `VarianteLue` is false and no field is returned. The field paths were measured against libfilmshell, which reads the same
message, and were not re-read in the executable.

**Variant options.** `rules.options[]` publishes every option the game variant of the film sets, in the film's order: `{hash, kind, value, name?}`.
`hash` is `0x` and eight lowercase hexadecimal digits, the murmur3 x86 32-bit hash (seed 0) of the option's name in lowercase,
which is all the film writes of it. `kind` is `bool` (value 0 or 1) or `number` (value a 32-bit float; a variant option of any
other kind is not read). `name` is present only when the table of option names proves it: the hash of the name equals the hash of
the film (`internal/variantoption/data/noms.tsv`, 148 names taken from libfilmshell, the 98 of its `OPTION_NAMES` table and 50 more
from its `MODES` table, each replayed by its hash). An option the table
does not name stays published with its hash alone. A film whose variant sets no option publishes no `options`; a film whose
variant is not read publishes no `rules` at all. The block `rules` exists as soon as the film sets an option, even when it
sets none of the other rules. `coverage.rules.options` is `{read, named, unnamed}`: the options read, those the table names, those that stay a hash
(`read = named + unnamed`). `coverage.rules` is present whenever the variant is read, even with no option (`read` 0), and absent
when the film has no identity or its variant is not read. Measured with the 98 names of v1.7.0 on 41 films of the park: 409 hashes
read, 365 named (89.2 %); the 44 left are 9 distinct hashes, one of them (`0x8d9d0ac5`) on 36 films. With the 148 names of v1.8.0,
the distinct hashes left without a name on the replays of the maintainer's park (2,979 files) fall from 64 to 14; `0x8d9d0ac5` is
still one of them (no source for its name was found).

**Player table.** The body ends with 32 player records, one per slot of the match (the writer's bound, `0x28A00 / 0x1450`),
occupied or vacant:

**Appearance block.** The personalisation block of each record (1852, 1492, 1312, 2052 or 1868 bytes by build) is all zeros in the chunk 0 table and filled in the type 8 roster packets (same record body; the block ends 352 bits before the end of the entry). Read in stream byte order: a 32-bit count n (22 on every measured build), a zero word, n pairs of two little-endian 32-bit words (key, value), then the rest. The keys are the same for every player of a build; the values are per player. They are opaque codes: they are not tag ids, not fields of the module entries, and not found in the tags of the `any/globals` modules; their meaning (names) is unknown to the decoder, and a table of names is outside it. The last non-zero block of a player is the one published; a zero block never replaces a read one, and a player whose blocks are all zero has no object. The document publishes `roster[].appearance` (`size` the block width, `pairs` the n pairs as `[key, value]`, `rest` the remaining bytes in base64 without their trailing zeros, found again by completing with zeros up to `size`; every byte is published once, and when the head does not read, with a count of 0 or above 256, a non-zero word or pairs outside the block, `pairs` is absent and `rest` carries the whole block) with `coverage.appearance`: `pairs`, `raw`, `unloaded` (players read in pairs, as a whole block, or never loaded), `changed` (players whose non-zero block differs between two packets), `unknownBuild` (a build outside the profile reads nothing, with no error), `packets`, `distinct`, `refused`, `noXUID` and `unmatched` (appearances read for a player with no roster entry). A bot has no appearance. The reference decoder read nothing of it; libfilmshell skips the block. *Sources: `internal/grammar/roster_apparences.go`, `replay/document_apparence.go`.*

```
 85 bits    header: 3 booleans (1/0/0 when occupied), u32, signed 2-bit value, 48-bit token
 64 bits    XUID (Xbox user id, 0x0009... to 0x000A..., read most-significant first)
 11 bits + N    presence mask, prefixed by the rank of its high bit      12 bits + N    length, then N bytes
 8 bits + M     length, then M words of 32 bits                          832 bits       104 raw bytes
 <= 16 UTF-16 units   gamertag, ending after the NUL unit                128 bits       16 raw bytes
 32 bits    desired-representation      64 bits    a key     46 bits    six short fields (10 + 14 + 6 + 8 + 7 + 1)
 per build  personalisation block: 1852 bytes (HI_1_12_0, HI_1_13_0), 1492 (HI_1_10_0, HI_1_11_0), 1312 (HI_1_8_0, HI_1_9_0),
            2052 (HI_1_4_1), 1868 (HI_1_5_1)
 352 bits   44 raw bytes (a second copy of the name; a bot's team sits here, section 3)       32 bits    tail
```

A vacant record (header `0/0/0`, null XUID) has a length computed from the same grammar. The personalisation width is read from
the executable on `HI_1_13_0` and measured elsewhere; neither the cause of the +200 bytes on `HI_1_4_1` nor that of the +16 bytes on `HI_1_5_1` is established. The 32-slot
bound holds on all 1,351 measured films. Players who join later appear in type 8 packets.

**Seat of a table row.** The rank of a row is the participant index of its occupant on most films, not on all: on 31 of 1,606
films with a readable table, one to six rows are listed by the type-8 packets under another seat. On the 28 of them that were
fully decoded, the chunk replication reading names the listed seat on 46 of the 48 rows (the other two have no reading), never
the rank, and the team table has no player at the rank on 33 of the 46. When the first type-8 packet lists every occupant of the
table under a seat nobody else holds, that seat replaces the rank (`SiegesParLesListages`); the table then lists who is there at the start, and has no interleaved
vacant row left to settle.

**Status.** Read: both versions, the registry, the version table, the three strings, the corruption flag, the start time, the
body up to the player table, the variant fields listed above, the two GUIDs, the player records. Recovered: the build string, by
prefix search; the start of the player table, by a search (`chercherDepart`) that accepts a start only if the walk closes at 32
slots and visits every record the scan found. The code says the body holds serialisers that are not decoded; it also computes
the table's start by walking the body, and does not use that value for the table. Whether the two agree is unverified. Not read:
every variant field off the listed paths (the film holds option hashes, not names), the two name fields, the three 4,096-byte
blocks, the values measured zero. libfilmshell also reads a map `levl` tag id from a fixed bit of the body; this decoder does not.

*Sources: `internal/grammar/film_identity.go`, `film_format_version.go`, `film_major_version.go`, `film_variante_de_partie.go`,
`film_variante_bond.go`, `film_infos_de_match.go`, `player_table.go`, `registry.go`, `profil_balayage.go`;
`internal/profile/profile_table.go`, `build_profile.go`, `infos_de_match.go`, `registre_empreintes.go`; `NOTICE.md`; libfilmshell
`header.rs`, `registry.rs`, `variant.rs`.*

## 3. Roster and bot packets

Two packet types repeat the player record of chunk 0.

**Type 8, the roster** (the match's players). The payload is `R(32)` entries; each is, from format version `0x15`, a gate
`R(1)` and, if the gate is 0, `R(5)` (the controller index); then the XUID as 64 bits; then a player-record body, the same as in
chunk 0. Differences with chunk 0: no 85-bit header, no 32-bit tail, and the XUID bytes are in stream order, so the value read
most-significant-first is byte-reversed. The game rejects the packet only when it reads more bits than the payload holds; the
decoder reports both the overflow and the bits left over.

The packet is sent when the population changes, not on a cadence: the first packet that names a player dates their arrival, the first
packet that no longer names them dates their departure, and a player named by the first packet is there at the start. The decoder
reads the packets the source has already cut (no bit scan), skips a packet identical to the previous one, and keeps per human the
runs during which an XUID is listed under one engine seat (the `R(5)` index): a player who leaves and returns has two runs, and a
joiner who takes a leaver's seat opens a run of their own. On 1,455 films: 49,625 packets, 7,641 distinct, none refused; every human of the
published roster is listed; the 154,247 lives of listed humans fall inside the runs but 36 (a body still moves 2 to 10 s after its
player left). libfilmshell reads the same packets with the same method (first listing, first listing without the player).

**Type 12, bot metadata** (a state, written again at the head of each chunk and at each change of bots). `R(32)` entry count; per
bot three `R(32)` (absolute index, slot, bot id) and a player-record body. A bot's team is a signed byte of the 44-byte block, at
a position that differs between `HI_1_12_0` and `HI_1_13_0`. Two readers coexist: a scan for names (a UTF-16 big-endian run of
printable ASCII closed by `0x0000`) and the writer's grammar. A team is kept only if the writer's walk closes the packet.

**Status.** Read: type 8 in full; type 12 by the writer's grammar. Recovered: bot names and slots by the bit scan, which fixes the
kill-source layer's roster; in a packet that closes, a scanned name that is the strict suffix of a name the walk reads is dropped
as a fragment and counted. Not read: a bot's team when the walk does not close or the build's team position is unknown.

*Sources: `internal/grammar/roster_type8.go`, `roster_listages.go`, `bot_metadata.go`; `internal/profile/equipe_bot.go`.*

## 4. A delta packet (type 0)

A delta packet is one tick of the simulation. Its payload is one bit stream of fixed structure: a configuration bit, then three
*views* in rank order, which this decoder calls view A (rank 0, events), view B (rank 1, entities) and view C (rank 2, control).

```
 bit 0    config:1     1 on every one of the 30,418 payloads of one measured film
 view A   { 1 | genre:7 | 3 x ( present:1 [ref] ) | payload(genre) | [guard:1 [32]] }*   then 0
 view B   { record }*   then record type 0 (the three bits 000)
 view C   { 1 | kind:2 | entry }*   then 0
 padding  0 to 7 bits, all zero when the packet is well formed
```

**Configuration bit.** The game keeps it in a global (`DAT_144706104`). When 1, the variable-width integers of view A take their
range from a per-category table; when 0, all use one default range. The decoder implements only the per-category table, so a
packet whose bit is 0 is read as far as its head. The first bit of a keyframe (section 7) is the same bit.

**View A, the event view.** A list of messages (weapon fire, damage, kills, pickups, effects...). A message is a continuation bit
`1`, a **genre** (`R(7)`, the message kind, 0 to 122; a value from 123 refuses the message), three optional references, a payload
read by the genre's reader, and the corruption guard. A reference is a presence bit and, if set, a **handle**: `W` bits of value
and two tail bits (a generation). `W` depends on a category (0 to 8) that the genre's descriptor gives each reference: 13 bits for
categories 0, 1, 7 and 8, 8 bits for 2, 3 and 5, 9 bits for 4 and 6; category 1 first reads a probe bit and, if it is 1, reads as
category 4. The stream carries no message length, so view A can be read to its terminator only if every payload on the way is
read. Of the 123 genres, 13 have no payload, 52 have a ported payload reader, and the other 58 stop the view after their genre.
Three of the 52 (genres 12, 14 and 106) have a layout measured against another decoder and not read in the game; they are read only
on builds `HI_1_11_0`, `HI_1_12_0` and `HI_1_13_0` (the profile's per-build table, `internal/profile/ecriture.go`), and on any other build the view stops after
the genre like the 58.

The 123 genres are a static table of the game (`FUN_140e453b4`), held here as a string. Whether the film's writer is the reader
the decoder was ported from is decided by the film's own version table (section 2), compared genre by genre with the
executable's native versions, with no build name and no major version:

- **equal**: all 123 genres at their native versions. The end of view A is the start of view B, a reading and not a search;
- **prefix**: fewer genres, or a genre at an older version than the native one (an older writer). The end of view A is trusted
  only if reading view B from it closes the packet. Genre numbering beyond 107 is presumed, not read. A genre declared at an older
  version stops the view on its message, and on it alone; one older form is read, the fire message (genre 36) at version 2;
- **unreadable**: no identity section, an empty or longer table, or a version above the native one. View A is read as far as its head.

**Older writers.** The fire message (genre 36) of an older film lacks fields that the game reader expects. The final position (its
gate included) is absent at version 2, which the film declares (`HI_1_8_0` and before). The 3-bit hit kind of each component is absent on
`HI_1_10_0` and before, and the 8-bit shot number on `HI_1_5_1` and `HI_1_4_1`; no version says so, the profile's per-build table does
(`internal/profile/ecriture.go`). `HI_1_5_1` and `HI_1_4_1` also precede genres inserted in the middle of the table: genres 0 to 48 keep
their number, film genres from 59 (`HI_1_5_1`) are one below the game's and from 58 (`HI_1_4_1`) two below, and the genres in between are
not established and stop the view. Share of the event lists read to their terminator, and of the packets that close, before and after these
rules (films whose map is in the catalogue, except the `HI_1_5_1` film):

| Build (films) | Lists before | Lists after | Closed before | Closed after |
|---|---|---|---|---|
| HI_1_10_0 (32) | 95.38 % | 99.80 % | 96.23 % | 99.52 % |
| HI_1_9_0 (3) | 95.50 % | 99.96 % | 98.68 % | 99.97 % |
| HI_1_8_0 (13) | 0 % | 99.86 % | 90.46 % | 98.99 % |
| HI_1_5_1 (1) | 0 % | 90.59 % | 2.72 % | 2.74 % |
| HI_1_4_1 (1) | 0 % | 95.28 % | 6.93 % | 6.99 % |

On `HI_1_5_1` and `HI_1_4_1` view B rarely closes, so the messages of view A are not proven by closure there: the proof is the
message that follows each shot, of a common genre in every case.

The game writes the event list, a `0` bit, then view B, with no length prefix (`FUN_142f2c3b0`).

**Game events (genre 82, `PlayerGameEventSmall`).** The mode script's reply to a player: a kill, an assist, a flag capture, a personal
score. The payload is `R(32)` **rank**, `R(8)` sequence number, a property bag (`R(3)` entries, each a name `R(32)` and a typed value),
a text bag (`R(1)`; if set a `R(32)` text word, `R(3)` slots, each a 3-bit type then its value: type 1 is a participant, `R(1)` absent or
`R(5)` index), and a 32-bit mask of the recipients (the first bit is participant 0). The message names no response and carries no
points: the rank is a position in the event tree of the film's mode scripts, so the same rank is another response in another mode. The
scripts are named in chunk 0: strings ending in `.lua`, written byte by byte 3 bits after a byte boundary
(`internal/grammar/film_scripts.go`); `slayerevents.lua`, or `arenaflagevents.lua` with `flageventstubs.lua`, fix the tree. The game sends
one copy per recipient, and may send a copy again 10 to 25 ticks later with the same sequence number: the decoder keeps the first copy
of an identical (rank, sequence, text word, mask) seen in the previous second. A participant slot is the film's player index, the same
index space as the recipient mask. On 11 films it reads exactly the messages libfilmshell reads (2,085 of them carry personal score);
a view A that stops at an unread message loses the ones behind it. The films of versions 38 and 39 lost many this way because their fire message lacks the hit kind (section 4, "Older writers").

**Score responses.** A message names its response only through a table: for each group of event scripts, every rank of its event tree, with
the response's script name (`killPersonalScore`), its kind and, for a personal-score response, its points, taken from libfilmshell
(`reponsesdejeu/data/reponses.tsv`, see `NOTICE.md`). The group is the table group whose script files are exactly those of the table that the
film's chunk 0 lists (libfilmshell's rule); a film that lists the files of no group names no response. The tree lists the events that are
responses: a rank outside it is an event that is not one (most of a film's messages), or a response the table does not hold. A response that
has a text of its own is attributed only if the message carries that text word (or none), and a rank the tree does not place for certain
needs the text word; a rank the message does not confirm is counted apart. The recipient mask gives one action per recipient, and an index
is resolved to the xuid of the roster human who holds it and is present (`presence`) at the frame of the message: a human who left keeps
the index while a bot declared on it is not in the roster, so a message after the departure is counted, not given to the departed.
A `%pe` (the enemy killed) or `%pa` (the player betrayed) in the response's label is the first participant of the text bag, so for
`betrayalPersonalScore` the recipient is the betrayer and the first participant the betrayed player. The replay document publishes these as
`scoreActions[]`, on the frame `(TS - origin) / step` of the positions, with `coverage.scoreActions` counting what was read, published and
left out: messages that are not score (announcements, medals, kill-feed lines), score responses the game pays zero, ranks outside the tree,
ranks the message does not confirm, and the actions not placed. A bot has no identifier: an action whose recipient (or target) is a bot of the film is published with `place`
(`targetPlace`), the player index of the film, the same index space as `reloads[].place` and `roster[].filmIndex` (not `roster[].seat`, the displayed
sheet), and without `xuid`; `coverage.scoreActions.botRecipient` and `botTarget` count them. `coverage.scoreActions.complete` says the reading is whole (no stopped
frame, a readable view A, a known script group, no unconfirmed rank, every action with points placed, no player whose scoreboard score is above the sum of their published positive points). It is necessary, not sufficient, for
a player's sum of points to equal the personal score: the points come from the response table, which can differ from the game (vehicle
actions on older builds) or know nothing of a mode written outside the tree. False, the consumer shows "insufficient data"; a consumer
that holds the official score compares the sum to it. A mode written without a point scale (Assault, a custom mode) has no response that
gives points: nothing is invented. `coverage.scoreActions.scoreboardCompared` counts the players compared with the scoreboard (one with a
published action or a line in `scoreTimeline.players`); `scoreboardMissing` those whose last scoreboard `score` is above the sum of their
published actions with POSITIVE points (the scoreboard shows points the layer does not publish), and `scoreboardBehind` those for whom it is
below (the scoreboard lags the published points). The game removes a penalty from the score (a suicide or a betrayal, 100 points): the published scoreboard curve drops by it at the instant of the reading that carries it, when the matching counter (suicides, component 4 A; betrayals, 4 B) rises in the same reading and the drop is exactly its units times 100, so a total can be negative; any other drop (a row emptied when a player leaves, a change of occupant of a seat) is never published. Its readings stay within the sum of the positive points; a player
with no total counts zero; the three are zero when the film publishes no scoreboard player, and nothing is compared. `complete` is false when
`scoreboardMissing` is above zero; `scoreboardBehind` does not change it.

On some builds the game's response tree is shifted from the table's: the rank a message carries designates the response the table places a few ranks further. A shift is declared per build, per script group and per interval of ranks (on `HI_1_11_0`, in the Big Team Battle Slayer group, ranks 179 to 263 are shifted by one and ranks 447 to 460 by two); outside the declared intervals, and for any other build or group, a rank is read as it stands and none is guessed. `coverage.scoreActions.treeShift` counts the messages whose rank was translated, whatever their outcome; it is zero when no shift applies.

**Reloads.** A genre-38 message (`weapon_reload`, reader `FUN_1407f0ff8`) of view A is three entity references (the header's gated
`R(1)` then a domain reference each), four `R(1)` booleans, then the author's player index (`R(1)`; if 0, `R(5)`). Only reference 0 is
ever present on the films measured: it is the unit that reloads (its index changes with each life of the player), and no field names the
weapon. The meaning of the four booleans is not established (the values 2, 3 and 11 make nearly all of them, bit 1 always set); they are
read and not published. The game writes the same message twice in the same frame for about three in ten: 26 to 32 % of the messages read on the 16 films
of the 20-film equivalence set that carry any. The decoder
keeps one reload per (frame, author, references) and counts the others as copies; two messages of one frame that differ only by their
booleans are one reload, since nothing in the film says which copy to trust. The same message in two neighbouring frames (one tick
apart) is kept: nothing marks it as a repeat. The replay document publishes `reloads[]` (`t` frame of the packet that writes the
message, `place` the author's `roster[].filmIndex` (schema 152): the player whose human track carries the unit of reference 0 of the header at that frame, as for the gestures below; without a readable unit, without a human track or on a bot's track, the player index the message writes is kept, and `coverage.reloads.reassigned` counts the reloads whose author the unit changed; measured on two films, 201 of 1,087 and 57 of 815 reloads change player, and a shot of the player precedes the reload 171 times with the unit against 14 with the message's index), with
`coverage.reloads`: `frames`, `closedFrames` and `stoppedFrames` (the delta frames of the film, and what the
reading of their event list did: read to its terminator, or stopped at an unread message, which loses the messages behind it, so that on
a film with stopped frames the count is a floor), `read`, `copies`, `withoutPlayer` (no player index in the message), `beforeOrigin` and
`afterEnd` (outside the frame axis), `published`, `reassigned` (absent at zero); `read` = `copies` + `withoutPlayer` + `beforeOrigin` + `afterEnd` + `published`. On
films whose view A is unreadable (the film versions 31 and 33 of the 20-film set) no message is read and
`reloads` is empty: the coverage says why. Each line also carries `ms` (the instant of the packet in milliseconds since frame 0) and `copies` (how many copies of the message the game
wrote in the same frame and the decoder removed; absent when the message is written once). The decoder publishes the count, not what a copy
means: the sum of `copies` over the film is `coverage.reloads.copies`, less the copies of the reloads the coverage drops (`withoutPlayer`,
`beforeOrigin`, `afterEnd`).

**Gestures.** Two messages of view A say that a player starts a gesture: `biped_melee_initiate` (genre 40: the melee strike leaves) and
`biped_throw_initiate` (genre 39: the throw is started). Each ends with the author's player index, as the reload message does. The message
gives the instant the gesture starts, never its result: a strike leaves whether it hits or not (the document says that a blow was given, not that it landed), and a started throw is not yet a grenade (the
projectile is born later and stays in `grenades[]`; the started throw and the release are two facts). The replay document publishes
`gestures[]` (`t` frame of the packet that writes the message, `ms` the instant in milliseconds since frame 0, `place` the author's
`roster[].filmIndex`, `kind` `melee` or `throwStart`), with
`coverage.gestures`: `frames`, `closedFrames` and `stoppedFrames` (as for the reloads), `read`, `copies` (messages that copy a message of the
same frame, same genre, author and references), `gated`, `withoutPlayer`, `beforeOrigin`, `afterEnd`, `published`, `reassigned`; `read` = `copies` + `gated` +
`withoutPlayer` + `beforeOrigin` + `afterEnd` + `published`. The author is the player whose human track carries the unit of reference 0 of the
header at that frame (the same route as the wounded unit of a damage message); `reassigned` counts the published gestures whose author differs
from the player index the message writes. That index is a numbering of its own on some films (players who joined late, vacant seats), not
always `roster[].filmIndex` nor the seat: on 74 films measured, the killer of a kill within one second of a melee whose two readings disagree is
the track's player 277 times and the message's index once. Without a reference, a human track at that frame or a roster entry, the
message's index is kept. `gated` is deprecated and always 0 (it counted the gestures held back by a cadence gate that v1.7.0 lifted): gestures are published on every film, the two messages being written at each gesture whatever the cadence of the recorded commands. Measured on the
eliminations whose damage tag is the melee, for players present from the start: 1,219 of 1,229 (99.2 %) are preceded by a melee gesture of the same
player within 2 s on 120 `HI_1_13_0` films at 60 Hz, against 228 of 229 (99.6 %) on six films at 30 Hz (`HI_1_10_0` to `HI_1_13_0`); a thrown grenade is
preceded by a started throw in 99.8 % of cases at 60 Hz and 99.4 % at 30 Hz. Held commands (`crouchCommand`, `jumpCommand`) keep the cadence gate. The players who arrive
during the match have no melee gesture read on the film measured (places 24 and above of `b81f6415`: 12 of its 51 melee eliminations have none); this is not the cadence (96.1 % of all players are preceded at 60 Hz, against 99.2 % of those present from the start). Measured on five

recent films (about 15 to 81 strikes and 28 to 186 started throws each): the game wrote no copy of either message, and every view A was read to
its terminator. Every one of the 508 started throws is followed by a grenade of the same player (median and
90th percentile 0.30 s, extremes 0.07 and 0.45 s), and 3 of the 510 grenades have no started throw before them. A strike is followed by a
melee damage message of the same player within 2 s for 60 to 78 % of the strikes (the others leave without touching, or touch something that is
not a player).

**Spartan chatter and announcements.** A genre-75 message (`AIDialog`) of view A is a line spoken by a unit: a 5-bit priority, a gated 32-bit sound id, a gated 12-bit line index, a gated 5-bit player index and 1 or 2 opaque tail bits; the speaker is reference 0 of the header. A genre-76 message (`Dialogue2D`) is an announcement: a gated 32-bit sound id, a gated opaque 32-bit value, a gated 5-bit player index and a 32-bit recipient mask. The film does not say which audio variant played, and the document does not either. The speaker of a line is the player whose track carries the unit of reference 0 at that frame (the same route as the wounded unit of a damage message): on the film measured, the unit resolves to a player for all 365 lines, over all eight players, and one sound only comes from the players of one voice group, whereas the player index of the payload (present on 199 lines, values 0 to 5) names the same player as the unit in 35 cases of 199, which is chance; it is not published. The document publishes `chatter[]` (`t` frame, `player` the speaker's xuid, absent when the unit has no human track at that frame, `sound` as eight hexadecimal digits, `priority`, `line`, `name`) with `coverage.chatter`: `frames`, `closedFrames` and `stoppedFrames` (as for reloads), `read`, `beforeOrigin` and `afterEnd` (outside the frame axis), `published`, `bySpeaker`, `withoutPlayer` (no reference, no track at that frame, or a bot's track), `bots`, `named` and `unnamed`; `read` = `beforeOrigin` + `afterEnd` + `published`, `published` = `bySpeaker` + `withoutPlayer` = `named` + `unnamed`. `name` is the line's short name (lowercase, no separator), read from the line index in the game's vocalization tables, which name each entry by a hash: it is published only for films of the builds HI_1_11_0, HI_1_12_0 and HI_1_13_0, whose table layout is measured (`HI_1_11_0` inserted a block of 205 entries before the fourth table, so the index of that table reads 205 more there and the first table does not move: the same sound is read at line L on the 57 films of `HI_1_11_0` and at line L - 205 on the films of `HI_1_12_0` and `HI_1_13_0`, for 294 couples of sound and line out of 294; the 27 films of `HI_1_10_0` recorded at 30 Hz follow the `HI_1_11_0` layout and its four films at 60 Hz the recent one, so `HI_1_10_0` and `HI_1_9_0` stay unnamed), and only for an entry whose name hashes to the recorded value (`chattername`); it is absent otherwise and the line is counted in `unnamed`. The game writes an announcement once per recipient in the same frame (one mask bit each, bits 24 to 31, bit 25 never set on the film measured); the document publishes `announcements[]` (`t`, `sound`, `mask`), one line per sound and frame whose mask is the union of the masks of the messages merged into it, with `coverage.announcements` (`merged` counts the messages folded into an earlier line; `read` = `beforeOrigin` + `afterEnd` + `merged` + `published`). No mask bit is tied to a player: the bit sets of team sounds fit both teams of the roster whichever way the bits are numbered.

**Eliminations, headshots and perfect kills.** The scoreboard writes a player's elimination counter and headshot counter in the same entity
record: on the 1,455 films of the corpus, 36,839 of the 36,847 rises of the headshot counter (99.98 %) fall on the same frame as exactly one
step of the same player's elimination counter. The replay document publishes `eliminations[]`, one line per unit of each rise of
`scoreTimeline.players[].kills.total` (frame `t`, killer `xuid`; a bot killer is published as `place`, a bot victim as `victimPlace`, without `xuid`, counted by
`coverage.eliminations.botEliminations` and `victimPlaces`), so a step of n units gives n lines on one frame. Two marks, each with three
states (true, false, absent for unknown), come from the game's own counters, never from an estimate:
`headshot` is true when the same player's `stats.headshots` rises on that frame by as many units as the step, false when the player has a
published headshot counter that does not rise there, and unknown otherwise: no headshot counter for the player (an absent series is not a
counter left at zero: it is also the series of a counter whose emissions were all dropped, and the walk does not close every frame), a step
with more or fewer rises than eliminations (which lines are headshots is not written), or a film where the counter guard dropped headshot
emissions (`coverage.score.statsGuarded`; a kept rise still proves a true). `perfect` is true when the player's `Perfect` medal
(`Perfection` is another medal) attaches to the step: the one step of the player within two frames of the medal, carrying as many medals as
eliminations; it is never false, since a missing medal does not prove that the highlights list them all. `victim` comes from the player's
`killPersonalScore` action within one frame of the step (same frame first, then the neighbour frame, each action used once); the game does
not write it for every elimination (86 % of the corpus, none on several builds 1.8 to 1.10), and it is then absent. Measured on the 1,449
films of the corpus (143,639 eliminations): 36,845 headshots, 75,265 not, 31,529 unknown (31,522 for lack of a counter, 7 ambiguous steps);
1,897 perfect kills of the 1,897 `Perfect` medals, each with a single candidate step; 45 rises of the counter carried by no elimination.
For a player with a headshot counter, the lines marked headshot equal the counter's final value on 9,570 of 9,585 players.
`coverage.eliminations` counts the lines, the three states, why a headshot is unknown, the orphan rises and the medals left unattached.
A consumer that holds its own eliminations joins on the killer, the victim and the frame (one frame of tolerance), or on the killer and
the frame when the victim is absent.

**Damage messages (genre 0, `damage_aftermath`).** One effect of damage that lands on a unit. The header names the unit hit (reference 0)
and the unit that caused the damage (reference 1, the same domain as reference 0 of a weapon-fire message); the payload names the damage
effect by its tag id (`R(1)` gate, then `R(32)`), the attacker's player index (`R(1)` gate that reads `R(5)` when it is *clear*, the inverse of
the effect's gate: a fall or the map writes no index), a 19-bit direction and, after three small fields (5, 5 and 6 bits), the scale: 15 on a
full direct hit. The effect belongs to a weapon, a melee strike, a grenade, the world...: the table `damageeffects/data/effects.tsv`, taken from
libfilmshell (see `NOTICE.md`), says which. The replay document publishes an **estimate** of the hits from them: a hit is a weapon effect
counted once per (attacker, unit hit, packet), projectiles included, on the frame of the packet; the attacker is the player of the unit the message
names as responsible, else the player that the written index names at that frame (the index itself for a bot); the weapon (`w`) is the one the effect names, else the one of the effect's single owner, else the one of the same
attacker's last shot in the two seconds before. The effect's name is the weapon name of its label in `damagetag` (`damagetag.Lookup`), turned into an id by the
weapon catalogue; a label that lists several names (an effect that several weapons share, such as the Bandit projectile, `f3c1f9a8`) is settled by the last shot
when its weapon is one of the names, else by the family when all the names are one (the M392 Bandit is a Bandit Evo), else it names nothing. The owner is the
weapon that libfilmshell gives the effect when exactly one deals it (`damageeffects.Effet.Proprietaire`, with the other tags of that weapon); it is settled the
same way. Weapons are compared on the high 32 bits of the id (the tag of the weapon): the low bits differ between the catalogue and the films (the MA5K is
`...e7232c0f` in the catalogue, `...e7232c0b` in the films); when the weapon an effect names is the one of the last shot, the id published is the shot's, as the film writes it,
else the catalogue's. A shot's author and a hit's author are resolved the same way, at the instant of each, so a replacement on
the same index never inherits the leaver's weapon. `coverage.hits` counts the published hits by the source of their weapon: `weaponByEffect`, `weaponByOwner`,
`weaponByLastShot`, `weaponNone` (their sum is `published`), and `weaponShotDisagrees`, the hits of the first two whose weapon is not the one of the last shot in the two
seconds before (when there is one). The victim is the player whose track holds the unit (slot = unit index + 512) at that frame.
A shot event is any weapon-fire message (genre 36) of view A, at any rank of a packet's event list: the one at the head carries the aim record, the
ones behind it do not (no aim). Per player, `shotStats[]` gives the shots (the sum of the jumps of the game's per-player shot numbering, modulo 256, which counts the

`shotStats[].weapons[]` (precision, 2026-12-06): per player and per weapon, `shots` and `hits` (hits to the hundredth, coefficients included), with `shotsApprox` and `hitsApprox`, the part that comes from a fallback or an adjusted rule. `shots` follows one rule: a written shot is one shot under its weapon, a numbering gap goes to the held weapon, nothing written from (film end minus 229 images) on counts, in every mode. Per-weapon rules: Energy Sword none; Heatwave written shots times the projectiles per shot of `weaponcanon`; Cindershot, Mangler and Gravity Hammer (secondary projectiles only) one shot per projectile created (`projectileCreations[]`), falling back on written shots (or, for the Hammer, on battery rises: one 0.10 rise is one blow of 21 shots) marked approximate; plasma pistol one shot per created projectile, at least one per written shot; Sentinel Beam the drops of the magazine read on delta frames, else the numbering jumps its bursts cover, marked approximate; vehicle weapons and turrets write no shot (Ghost, Banshee and Chopper; the turrets of the Warthog, Wasp, Wraith, Scorpion and Falcon, roles in `regles.tsv`), and the numbering, which counts from zero at match start, loses whole turns of 256 during their bursts. Their own line gets, in order: the number of the first written shot, when exactly one of these weapons fires shots before it and no other weapon that writes no shot can explain it (two weapons, or a published burst of zero shots: nothing); then the part read on the scoreboard shots counter (component 6, value B, written with each headshot kill): its readable writes (at or after the first written shot, before the last one, outside a numbering gap where one of their bursts has already fired, never lower than an earlier write) cut the match into segments, and a segment whose bursts all belong to one of these weapons is read, unless a burst of another weapon that writes no shot overlaps it or the player already held the Sentinel Beam (a magazine read) or, without the created-projectiles layer, the Gravity Hammer (a battery read): the difference between what the counter and the per-weapon count (every other rule included, plus the first written shot's number) gained over the segment, in whole turns of 256, or the whole difference for the Warthog, Scorpion and Falcon, whose period between two shots is not a whole number of 1/60 s ticks (their numbering advances slower than the counter); exact. Then, marked approximate: each numbering gap no read segment covers, for the Ghost, Banshee and Chopper at the tag rate (the rounded difference with the numbering jump, in turns), for the Warthog, Wasp and Wraith turrets at the tag model (rate ramp, regime kept from one burst to the next and decaying in between, period rounded up to the 1/60 s tick, plus the difference to the nominal model) only when the numbering jump agrees with that model, modulo 256, within `garde_tourelle_part` of its shots or `garde_tourelle_tirs` shots; and the bursts fired after the last written shot up to the cut-off, at the nominal model. The Scorpion and Falcon turrets get the read part only, and a gap or tail where one of them also fires is not estimated at all. A shot message without a unit is not a shot: it enters neither the numbering nor the bill. Neither is a shot message whose weapon is not a game weapon (the `weap` tag in the high half of the id is absent from the decoder's barrel catalogue, `weaponcanon.Lookup`; the high half is zero when the film does not write the weapon), even when it names a unit. A step back of the numbering that the highest rate of the engine (60 shots per second) could not have turned into a full turn in the elapsed time is not a turn: it counts nothing and does not move the numbering. Every approximate part (the Sentinel Beam bursts, the Hammer battery, written shots standing for created projectiles, the vehicle and turret estimates, adjusted hit coefficients, the Cindershot's secondary hits, a bot's whole bill) is a named fallback of the `replay/precision` slice of the registry, counted per film in `coverage.fallbacks`. `hits` follow the physical rules in every mode (one per damage message on a biped, a bot or a body outside its published life; pellets and explosions once per victim and instant; the Needler one per needle message on a biped, none on an object or a vehicle, its explosion none; the Disruptor, the Shock Rifle (ranked variant included) and the Ravager, by the weapon the hit is credited to whatever the effect, one per damage message on a biped (no deduplication), one per (shooter, exact timestamp, unit) on a vehicle, none on another object, coefficient 1 and never approximate; not counted: self, melee, sword, grenades, collisions, the Disruptor's damage over time, rocket and Hydra direct impacts, anything after the cut-off), the adjusted coefficients of `Options.RandomStarts` modes (Fiesta, Castle Wars, Husky Raid: the caller sets it, the document does not know the mode; coefficients were fitted on Fiesta only), and the per-category coefficients of hits on objects and vehicles (by `objectKind` when the creation is read). Every value of those rules lives in `precisionrules/data/regles.tsv`, with its provenance (measurement of 2026-12-06 against the API). A hit on a bot is published in `hits[]` with `victimSlot` (no `victim`); a bot has its own `shotStats[]` entry (`bot`, `bid`), wholly approximate and never sufficient. `shotStats[].hits` is the rounded sum of the per-weapon hits.
shots the film does not write; a number that arrives LATE, behind the head by less than half a turn in a gap that the same unit's jump has already skipped,
adds nothing and does not move the head: counted as a jump it would add 252 shots that do not exist), the weapon-fire events written, the damage messages and the hits, and two ratios: the *coverage* (events written over shots, counted on the ordinary weapons only: one projectile per shot, every shot written, so not the Sentinel Beam, the Energy Sword, the Heatwave nor the weapons whose shots are read on the projectiles created) and the
*duplicates* (messages over hits). A player's data are `sufficient` when the coverage is at least 0.9 and the duplicates below 1.2 (a player with no ordinary weapon is never sufficient: coverage 0): measured
against the API's `shots_hit`, the hits of those players are within 10 % for about four players in five, and the shots within 10 % for more than
four in five (chronicle v125). When they are not sufficient the consumer shows "insufficient data", never a count. A film whose messages the view
A cannot read to the end has no hit: all its players are insufficient.

**Damage in points.** Each damage message that lands on a unit with a track becomes a `damage[]` row (frame, attacker, victim, effect,
weapon, points taken from the shield and from the body, tenths of a point, and `slot` / `by`, the track slots of the victim and of the responsible unit).
A message that removes no points is a row whose `shield` and `body` are zero: the film writes them for damage a unit does to itself, for a duplicate
of a message with points in the same frame, for a victim already dead. They are neither damage nor hits: no total of `shotStats[]` and no
`coverage.hits` damage count sees them (they have their own counters `damagesZero`, `damagesZeroOffUnit`, `damagesZeroOutOfAxis`), and a
reader that counts damage from `damage[]` skips the rows whose two values are zero. `slot` is the slot of the victim's track (a bot has no
`victim` xuid but has a `slot`); `by` is the slot of the unit the message names as responsible, its life possibly over (schema 152): it is published when a published life of that slot began at or before the frame of the damage, so a posthumous damage (a grenade or a projectile in flight after its thrower died) keeps its responsible; it is absent when the message names none or when the slot carried no published life before the damage. `coverage.hits` counts the two cases: `damagesByEnded` (the responsible has no track at that frame) and `damagesByNoLife` (the slot never carried a life), and `offUnitByEnded` / `offUnitByNoLife` for `offUnitDamage[]`; absent at zero. The points come from the amounts table of libfilmshell
(`damageeffects`, MIT, credited in `NOTICE.md`) applied to the unit's real life, which the film writes in the biped's two vitality components
(`object-body-vitality`, health from -1 to 1; `object-shield-vitality`, shield from 0 to 4, 1 being full): the messages of one unit at one instant are
computed together from the life read just before that instant; a direct hit of a fixed-amount effect at full scale (15) removes its amount from the
shield, then the body (multipliers and flags of the table); a known effect that removes nothing removes zero; any other hit (area, reduced scale,
unknown effect) is *measured* from what the life loses, shared between the measured hits and never beyond what remains. A shield rises only when
the film writes it, never by an assumed delay. A Spartan has 90 body points and 140 shield points. `shotStats[]` adds `damageDealt` and `damageTaken`
(a player's damage to himself is not counted as dealt; taken counts players only), under the same `sufficient` verdict as the hits. A message whose
unit has no track (a vehicle, an object) is not a `damage[]` row (a zero-point message on such a unit is counted in `damagesZeroOffUnit`); `offUnitDamage[]` publishes it (next paragraph). Estimates: against the API's `damage_dealt` and `damage_taken`, for the `sufficient` players the median
ratio is 1.01 and 1.02 and about three players in four are within 10 % (chronicle v125).

**The two amounts of the message.** `damage[].amt` is `[health, shield]`, the two amounts the `damage_aftermath` message itself writes, five bits each, then one sign bit that applies to both. They follow the three bits after the flags of the message (`FUN_1424cd17c`, `FUN_1424cd150`), just before the body zone. Each is a signed code from -31 to 31: health spans 0 to 16, shield 0 to 3; code 0 is exactly zero, 31 exactly the maximum, any other value is `(|code| - 0.5) / 30` of the maximum, and a negative code gives back instead of taking. The film's amounts stand next to the estimate (`shield`, `body`), which they do not change: no total and no count reads them.

**Damage on a target that is neither a player nor a bot.** `offUnitDamage[]` has one row per damage message whose unit hit has no player or bot track at that
instant, every effect included (a grenade, a melee strike, a collision), without deduplication: the rule that counts them belongs to the reader, per target type. A row:
`t` (frame), `attacker` (the player, absent for the world, a bot or an author the roster does not resolve), `by` (the slot of the responsible unit, its life possibly over, as `damage[].by`),
`effect`, `w` (the weapon, for a weapon effect only, by the rule of the hits above), `target`, `slot` and `gen` (the unit hit: its slot is the unit index + 512, its generation the
message's), `vehicle`, `part`, and for an object its nature (`objectKind`, `objectTag`, `objectName`). `target` is `vehicle` when a published life of `vehicles[]` holds the unit at that frame (same slot and generation, between its `t0` and
`t1max`; a life fused into another by the relay merge resolves to the life that absorbed it): `vehicle` then holds that life (`slot`, `gen`) and `part` its mounted part (`turret`)
when it is one; `object` otherwise: a weapon on the ground, a protection wall, scenery, or a vehicle that nothing publishes. **The nature of an object** is read where the film writes it: the creation record of a world object whose default state carries the multiplayer-properties block (equipment, ground weapon, vehicle and the other object archetypes) writes the 32-bit tag word of that block, the object's TYPE, and the full-state record of an image-key shows the same word for an object the frame deltas never create (present at the first image-key). The row takes the LAST creation of its key (`slot`, `gen`) at or before its message. `objectKind` is the family of the creation's archetype: `equipment`, `groundWeapon`, `vehicle` or `other` (the archetypes with no known name; the placed props and Forge objects are there); `objectTag` is the type word, eight hexadecimal digits, absent when the block is not read; `objectName` is set only for a ground weapon whose tag is that of a weapon of the repository table. All three are absent when no creation of the key is read before the message (the key is reused after four lives, and the decoder does not know when a life ends); the decoder names nothing else, a consumer maps a tag to a name with the game tables. `slot` and `gen` also group the messages of one object. A message whose
instant is before frame 0 or after the last is counted, without a row. A message with no unit hit is not read here. `coverage.hits`: `offUnitVehicle` and `offUnitObject` (the messages
by target type), `offUnitPublished` (rows) and `offUnitOutOfAxis`, with `offUnitVehicle + offUnitObject = offUnitPublished + offUnitOutOfAxis`. Among the object targets: `offUnitObjectNoCreation` (no creation of the key before the message), `offUnitObjectKinded`, `offUnitObjectTagged` and `offUnitObjectNamed` (rows carrying each attribute; the out-of-axis messages count here too), `objectCreations` and `objectCreationsDesynced` (the creation records the channel read and the desynchronised ones it dropped). The layer is produced when the damage messages are read
(guard shared with `hits`, `damage` and `shotStats`).

**Shot offset.** `shots[].o` is the offset of the shot inside its frame, in whole milliseconds (the remainder of the shot's time, counted from the axis
origin, by the grid step); absent at zero, and absent when the shot's frame is clamped to the last of the axis. `t` and `o` together date a shot to the
millisecond. It is a pure reading of the film's timestamp: the order of `shots[]` does not change. 97 to 98 % of the shots of three recent films carry an `o`.

**Damage category (schema 151).** The last field of a `damage_aftermath` message is a four-bit integer, the damage-reporting modifier: the ten-value enum that the dead-state of a kill also carries (headshot, headshot multiplier, silent melee, collision, attached damage, weak point, chained projectile, heat, vehicle transfer). It is read with the message, which does not change the width of any bit consumed, and published as `damage[].category` and `hits[].category` under the engine name of the value; the field is absent for the null value and for a value outside the enum (10 to 15), which is not kept. A line of `damage[]` keeps the category of its own message; a hit of `hits[]` groups the messages of one author on one victim at one instant and takes the first non-null category of the group, in the film's order.

**Every fire record of a body is a shot (schema 151).** A fire record of the view A that names a unit which is a body is published as a `shots[]` row whatever the means of placing it. A record that names no unit is not a shot (same rule as the weapon summary): it is not in `shots[]` and counts under `coverage.shots.position.noUnit`. A record whose unit has no track in the film (an object of the vehicle or turret class with no published body, or a unit outside the table) and that the vehicle gate did not place is not a player's shot either: it is not in `shots[]` and counts under `coverage.shots.position.notABody`. Both stay in `available` and under a rejection cause (`noSlot`, `outOfWindow`); the sum of the position sources is `available` minus these two counts. A unit whose track exists, even outside its life, stays a shot. A record that a frame sample within 120 ms places keeps the row as before. The others are placed by the fill: `ps` = `held` (a player standing still: the samples that bracket the shot carry the same quanta, so the held position is used), `interp` (between two samples of the same life), `nearest` (the nearest sample of that life), `last` (the shooter's last known position), or `none`. **A shot with `ps` = `none` has no position**: `x` and `y` are 0, the shot counts in every total and is not drawn on a map. An ambiguous shot (two candidate slots, including two published lives of the shooter that cover a turret shot's frame) takes the nearest slot and is marked; a shot whose track is not published is kept. A fire record whose header runs past the packet (a film cut by a partial download) keeps its instant, with neither shooter nor weapon, and is attached by its unit. `coverage.shots.position` counts the sources (`sample`, `held`, `vehicle`, `interp`, `nearest`, `last`, `none`; their sum is `available`), `ambiguous` and `noTrack`; `coverage.shots.aim.lastKnown` counts the aims taken from the slot's last reading. `shots[].charged` marks the release of a held charge: the battery gauge of the weapon (the ammunition read of the film) shows a run of one-quantum drains on the shooter's slot that ends in a jump of more than one quantum, within a tolerance of the shot (the Plasma Pistol's charged bolt); absent for a weapon that has no gauge and for a shot that is not a release. A throw of a grenade that neither the birth of a projectile in the 200 ms window nor the thrower's body places is read by the handle of its projectile: `grenades[].s` is `projectile_handle` (the first point of the projectile track whose key, slot and generation, is the handle written by the throw message; `proj` is set) and `coverage.grenades.byHandle` counts those throws. A throw with neither handle nor another reading stays unplaced and counts under `noSlot`. The shield of a track point (`tracks[].points[].sh`) is the last vitality record of the frame, not the first: a recharge that ends on the frame's second record now ends at its last quantum.

**Estimated shot sources are named fallbacks (schema 151).** Every estimate of a shot is a fallback of the registry, counted once per published shot (a shot that leaves `shots[]` is never counted), in `coverage.fallbacks[]`: `repli_position_du_tir_tenue_par_l_immobilite` (`ps` = `held`), `repli_position_du_tir_interpolee_dans_la_vie` (`interp`), `repli_position_du_tir_sur_l_echantillon_voisin` (`nearest`), `repli_position_du_tir_a_la_derniere_connue` (`last`), `repli_tir_ambigu_attribue_au_slot_le_plus_proche` (`position.ambiguous`, counted once per shot) and `repli_visee_du_tir_a_la_derniere_lecture_du_slot` (`aim.lastKnown`). Each equals the coverage counter of the same name, which stays published.

**Which body a shot belongs to (schema 151).** A unit counts as a body when its generation has a life: a body creation record of that generation, and at least one published position of the slot before the next creation of the slot (without any creation record for the slot, a track of the slot is enough). A shot whose unit names no body but whose shooter index names a player whose PUBLISHED life (`startFrame` to `endFrame`) covers the frame goes to that body (a turret piece fired by a rider); the internal lives, which stop at the last position, no longer decide. A shot whose unit is the last body creation of its slot before the shot belongs to that body, dead or alive, not to the next body of the slot.

**A shot of the same body contradicts a cut life (schema 151).** When the film writes no death for a player, a gap of more than 5 s in the positions of a slot used to cut the life (the named fallback). A shot written inside the gap by the same unit (slot and generation) as the stays on both sides now keeps the gap as a lapse of the same life; `coverage.bridge.livesCutContradicted` counts those cuts (absent at zero). After the last stay, a shot of the same body lengthens `endFrame` up to that shot, within the margin of a written death (inside the film and before the next life of the player or the slot opens); no point is added in the gap. The reading applies only to a film whose body generations carry information: at least one slot, among the body creations and the units of the shots, has two distinct generations. On a film where every generation is 1 the shot proves nothing and nothing changes. An end of life is also never later than the frame before the first point of the next track of the same slot, whatever the opening the identity registry gives that life: `coverage.tracks.endsBounded` counts the ends brought back to it, `coverage.tracks.overlaps` the pairs of tracks of one slot that still overlap afterwards (absent at zero; invariant 0).

**A thrown grenade takes the track born at or after the throw (schema 151).** The handle written by a throw is a key (slot, generation) that the game reuses: a throw is placed on the FIRST projectile track of that key born at or after the instant of the throw, never on an earlier one, and never on the track the next throw of the same key creates: the search stops at that next throw. A throw with no such track is not placed by the handle and follows the other rules, counted as before. A throw that writes its handle is never placed on the birth of a projectile of another key, in the 200 ms window or by the shooter's body: that birth is another throw's object.

**The barrel of a shot.** `shots[].secondBarrel` is true when the fire message says that the shot leaves the second barrel of the weapon, absent otherwise: the vertical spread of the
Heatwave, the locked shot of the Hydra, the second fire of the Mutilator, the charged shot of the Plasma Pistol and of the Ravager, and the second weapon of some vehicles. It is read in the message;
`shots[].charged` stays what it was, the release of a held charge deduced from the battery gauge.

**Body zone and bone of a hit (schema 156).** The `damage_aftermath` message carries two fields that older readings skipped: the 4-bit value that follows the scale bit (the body zone that was hit) and a gated 10-bit index (the bone, a node of the Spartan render model skeleton; gate bit 0 means the 10 bits follow, bit 1 means no bone). They are kept with the message, which changes no width read, and published as `damage[].zone`, `damage[].bone`, `hits[].zone` and `hits[].bone`. The zone is one of `head`, `chest`, `pelvis`, `leftArm`, `rightArm`, `leftLeg`, `rightLeg` (film values 3, 2, 1, 5, 9, 7, 11); the value 0 and any other value name no zone, and the key is absent. The bone is the bone's name (`b_helmet`, `b_neck0`, `b_spine3`, `b_torso`, `b_backarmor`...), read from the table of the `bonename` package, whose indices belong to the current Spartan model; the key is absent when the message has no bone or its index is outside the table. About 7% of the hits on a Spartan carry neither a zone nor a bone, for a reason not known. A line of `damage[]` keeps the zone and the bone of its own message. A hit of `hits[]` groups the messages of one author on one victim at one instant and takes the zone of the message that gives it its category when that zone is named, else the first message of the group whose zone is named, in the film's order, with the bone of the same message (a hit with no named zone has no bone). `shotStats[].weapons[].zones` is an object zone name to hits of that weapon in that zone, counted by the rules, weights and rounding of `hits`: each counted hit adds its weight to the zone of its message; `zoneUnknown` is the same for the hits without a zone (the Cindershot's secondary hits included); a bot, as target or shooter, keeps the zone the film writes. `zones` is absent when empty, `zoneUnknown` when zero, and the sum of `zones` and `zoneUnknown` equals `hits` to the hundredth of each term.

**Head-multiplier hits are measured (schema 156).** A message of the `HeadshotMultiplier` category on a fixed-amount effect used to be computed from the body amount of the effects table, which the multiplier changes: a Shock Rifle head hit on a holding shield was published as 23 points instead of 57 to 60, a Pulse Carbine one as 7.5 on health instead of 22.4. Such a message is now classed as measured: its points come from the life read around the hit (`damage[].measured` is true).

**Kill causes (schema 151).** `killCauses[]` has one row per kill whose killer has a published track: `feedMs` (the instant on the kill feed's clock), `killer` and `victim` (xuids; a bot killer is its `bid`), `class` (the nature of the source: `weapon`, `melee`, `grenade`, `vehicle`, `explosive`, `environment`, `unknown`) `category` (the damage modifier of the dead-state, as above) and `source` (where the caller read the kill when it is not the kill feed, for example the kills and deaths counters of a film without a feed; absent: the feed). The pair (`killer`, `feedMs`) joins a row of the feed. The decoder does not decide the causes: the caller resolves them from the kills of the `killsource` layer and passes them in `Options.KillCauses`; without them the layer is absent.

**Kill lines (schema 151).** The kill-source layer gains lines and names. A kill whose damage tag is the spike grenade's carries the weapon key `hinf_spike_grenade`; the two damage tags of the Scrap Cannon are named (weapon, reserve) and the two tags of the boarding and ejection melee of the Spartan are a valid melee instead of unknown. A player that the replication moves from one index to another keeps its final index instead of cancelling every reading of the film's motif, and a player that the film's table seats and the motif reads at another free index receives that second index. A death whose damage state names as source a player other than the feed's killer (without reading a team) is published with the feed's credit and marked divergent (`OriginOtherSource`). A self-inflicted death at the packet of the feed line passes with a catalogue tag even below 0x10000, and the weak tags (below 0x10000) of the victim's source at the packet are limited to `0000005f` and the weapon and grenade classes of the catalogue. The player table of the film (`ScanFilmPlayerTable`) is also read when the feed has no death, if the caller's roster names players. Measured against v1.9.4 on 1,462 films of the archive, with the API's kills per player as oracle: no published line disappears or changes killer; 94 films gain 123 lines.

**Player pings (schema 151).** `pings[]` publishes the player callout of the view A (genre 120) raw, and the pings that the game writes as two small player events of the same packet. A row: `t` (frame), `r5` (the raw 5-bit field), `x`, `y`, `z` when the payload carries a position, `ref0`, `ref1`, `ref2` (the three message references, `index` and `gen`), `list1` and `list2` (two counted lists of references), and, for a ping read from the events, `event`, `pinger` (the participant index, `roster[].filmIndex`), `enemy`, `kind`, `location` (the id of the place's string) and `text`. **Which reference is the author is not established**: the fields are published as read, and what `r5` encodes is open. The `text` of an event ping is one of three lines, named by the game's string table: `fa73402f` (one enemy at a place), `34078605` (several enemies at a place, their number in `kind`) and `5752b16e` (a place). `enemy` is true on the two enemy lines, and `Ping.EnemyCount()` gives the number of enemies from `text` and `kind` (0 for a place; 2 when the number of a several-enemy line is not read). Up to v1.12.0 `enemy` marked the several-enemy line only and the place line was not read: `text` tells the lines apart in a document of any version. `coverage.pings`: `read`, `published`, `beforeOrigin`, `withPosition`, `withRef0` to `withRef2`, `fromEvents`.

**Dispenser grenades (schema 151).** `grenadeItems[]` publishes the grenades that a dispenser carries, from creation to end: `t0`, `t1` (absent when the film gives no end), `x`, `y`, `z` (position at creation), `r` (rank in `grenadeLabels`, -1 outside them), `family`, `holder` (the slot of the dispenser object, shared by its grenades) and, for a grenade that was shot, `deto` (the detonation, whose frame is `t1`). The link between a detonation and a grenade is the place and the life, never a time window alone. `coverage.grenadeItems`: `read`, `unpositioned`, `beforeOrigin`, `published`, `endsRead`, `detonated`, `detonatedEndUnread`, `open`, `unlinked` (detonations that no throw, flight or dispenser grenade owns). Since schema 154 a detonation is linked to a grenade whose deletion is read up to 250 ms after it (66 ms before): a matchmaking film writes that deletion 117 to 168 ms after the detonation, a custom game in the same packet; a shot grenade ends at its detonation, so `t1` is the frame of `deto`.

**Pushes of objects and grapples on objects (schema 151).** `objectKnockbacks[]` publishes every push of an object by an equipment (message 105) that has no player push (message 104) of the same reference in its list: `t`, `object` (the unit index + 512), `gen`, `by`, `effect`; `coverage.knockbacks` gains `objects` and `objectsBeforeOrigin`, and `knockbacks[]` does not change. `grappleLines[].item` marks a hook that held an object and pulled it to the carrier's hand: `obj` (the object's slot), `w` (its catalogue id) and `ta` (the frame the hook holds it); the line's anchor is the object's position when taken and `t1` the carrier's pick-up. `coverage.grapple` gains `itemFires`, `itemAttaches`, `itemPulls`, `itemUnresolved`, `itemNoPickup`.

**Ground weapons at rest, their flight and the pads' candidates (schema 151).** A weapon of a pad stays on its pad until its first movement, and the pad empties at that instant (`weaponPads[].presence`, `groundWeapons[].t0`); a weapon that was moved carries `groundWeapons[].flight`: `t0`, `p` (one grid point per frame), `z`, and `fullRate` (every film-rate sample up to the first impossible step), while `x`, `y`, `z` stay the resting place. `padCandidatePicks[]` publishes the completed occupations of `padCandidates[]` in the shape of `padPickups` (the `pad` field indexes the list of candidates, weapons first), dated by the native pick-ups that remain after the pads; `padPickups` and `coverage.padDating` do not change.

**Objective zones and equipment pads of the map (schema 151).** A zone of `mapObjectives` carries `typeId` (the type id of its object) and its vertical extent `upZ` and `downZ`, which the caller supplies. The query layer `mapWeaponPads` gains `equipmentPads[]` (the equipment pads of the map: `index`, `forgeType`, `x`, `y`, `z`, `class`, `item`, `glow`, `container`, `hologram`, `modeApplied`, `inFilm`) and `equipClass` and `equipGlow` on a weapon pad; this layer is resolved at the request and is not part of the baked fingerprint.

**Drawn weapon.** `drawnWeapons[]` is the weapon slot the player holds, at each change. `d` is the weapon slot desired in the main hand (0 and 1 carry a
weapon, 2 is bare hands or an objective item), `d2` the one of the second hand (absent outside dual wielding). The film writes it in component `i42` of the
biped's delta frames; it is the same quantity as `inventory[].d`, which is only read at keyframes. `d` precedes the weapon actually in hand. A client takes,
for a slot, the last row whose `t` is at most the frame, and falls back on `inventory[].d` before the first. To name the weapon: `loadouts[].k` and
`weaponChanges[].k` give the weapon of each slot. `coverage.drawnWeapons`: `read` = `noTrack` + `beforeOrigin` + `afterEnd` + `published` (`componentAbsent`,
`slotUnbound` and `duplicates` say what the reading dropped).

**Ammunition carried.** `ammoReads[]` are the ammunition values the film writes, at keyframes (about every 20 s) and in delta frames (at each change): `w`
is the slot rank (0 or 1, as `inventory[].am[]`), not a weapon family; `mag` and `res` the magazine and the reserve; `gauge` the fraction CONSUMED (from 0 to 1,
the quantum over 4095: the complement of a remaining charge); `src` is `kf` or `delta`. A row carries only the fields the film writes: an absent field is "not
transmitted", never zero. A client takes, for a life and a slot, the last value of each field up to the frame; the two channels can differ, the most recent
reading is the one to trust. `coverage.ammoReads`: `read` = `beforeOrigin` + `afterEnd` + `noTrack` + `unchanged` + `fromKeyframe` + `fromDelta`; `empty` counts the keyframe slots that carry no value at all (a charge weapon at full writes none); it is outside the identity, as is `deltaRefused`: a film whose
scanner refuses the ammunition channel publishes no delta reading and reads none in `read`.

**Pad candidates and equipment pads.** A ground-weapon pad is a recurrence: a spawn point that the film shows more than once at rest. `padCandidates[]` publishes the
clusters seen a single time at rest, which that rule keeps out of `weaponPads[]` (weapons first, then equipment): the same shape as a pad (one line in `spawns` and
in `presence`), never a `cycle`, and not a pad; absent when there are none, counted by `coverage.groundWeapons.candidates` and `powerupCandidates`. The `ti=37` way of the pads keeps
every equipment family of the manifest except `grenade_*` and the deployed forms the host names (`LabelCatalog.DeployedEquipment`): `weaponPads[]`, and through it `padPickups[]` and the
shared counters, include equipment pads. The translocator beacon is not left out: the film shows that these are real pad objects. The equipment pads come after the weapon pads, in the order of the manifest's chain: on a film that already published power-up pads, their rank in `weaponPads[]` (and so `padPickups[].pad`) moved by the number of equipment pads that precede them, while the ranks of the weapon pads did not; a client must not keep the rank of a power-up pad from an older artifact (the stable key is `weapon` plus the position).

**Datation counters by pad family.** `coverage.padDating.families` splits the five datation counters of `coverage.padDating` (`occupations`, `dated`, `named`, `ambiguous`,
`uncovered`) by pad family: `weapons` (a weapon family written in hexadecimal), `powerups` (a manifest family prefixed `powerup_`) and
`equipment` (any other named family: repulsor, sensor, wall, grappling hook...). For each counter the sum over the three families is the
total, except for an occupation whose pad is outside the pad table (counted in `uncovered` only; none measured). `firstOfCycle` is not split.
`powerupOccupations` keeps its meaning (power-ups and equipment together). Always present.

`coverage.groundWeapons.families` splits the published pads and their occupation outcomes by pad family (`weapons`, `powerups`, `equipment`, same
families as `coverage.padDating.families`): `pads`, `occupancies`, `dated`, `unknown`, `never`. In each family `dated + unknown + never ==
occupancies`; the sum over the families of each counter is the total (`pads` sums to `pads + powerupPads`). Always present.
*Sources: `replay/pad_familles.go`, `replay/pad_pickup_dating.go`, `replay/ground_weapon_pads.go`.*

**Detonation of a throw.** `grenades[].deto` (`t`, `x`, `y`, `z`) is the explosion (the genre-5 message `projectile_detonate`) of the projectile of a throw that has no `proj`, tied by
the projectile handle (the message's reference + 0x400, same generation) within 8 s after the throw (the window is validated on the film). The record that creates the throw writes the
handle at its header (`GrenadeThrow.HasLife`, `Life`), and the facts file keeps it. Absent when the throw has a `proj`.

**Bodies born after the last keyframe, and bodies with no position.** The biped slot band is read at the keyframes and extended, past its largest slot, up to the largest slot whose creation record the film writes (search
window of 64 slots, creation signature unchanged). A body born after the last keyframe of the band takes a slot beyond it: its creation and its positions
were never read, its life was missing from `tracks[]`, and the frame axis stopped at the last position read. Measured: `220c00a6` (band 512 to 609, one
life of a player born 230 frames before the end, now `tracks[]` slot 610), `233e34b9` (6 lives, frame axis from 13,608 to 13,834 frames).

Counter: `coverage.tracks.bodiesWithoutPosition` counts the bodies (slots) whose creation record the film writes and for which no position remains after the
position gate: such a body has no published life. A body that never moves writes no position record (its starting position is in the creation
state, which the decoder does not read), only aim records or nothing. Measured on the 1,457 published replays: 253 films carry at least one such
body (330 bodies); on the two films examined the body had zero position records in the film (`fb1a1a72`: one body, 150 aim records;
`1629c1b2`: four bodies of one player who never moved). Always present, 0 when no creation record is read.
*Sources: `internal/grammar/bande_bipede_creations.go`, `replay/positions_porte.go`, `replay/tracks_publication.go`.*

**Grenade selections (schema 177).** `grenadeSwaps[]` publishes the selections the film sends alone: a player who carries two grenade types switches the selected one without any counter changing. One row per such record of a published life: `t` (frame), `ms` (milliseconds from frame 0), `slot` (track slot) and `gs`, the rank now selected, an index of `grenadeLabels` (always written: 0 is a type). Absent when the film sends none.

**Dated stances (schema 177).** `stances[]` rows of kind `sprint` and `clamber` carry `ms0` and `ms1`, the instants of the packets that opened and closed the interval, in milliseconds from frame 0. A bound is absent when it was clamped to the published life or precedes frame 0, and `ms1` is absent when the end of the life closed the interval. `crouch` and `slide` stay at frame precision.

**Overshield value (schema 177).** `equipmentEpisodes[].q` lists `[frame, quantum]` pairs for an overshield episode: one at `t0`, then one at each frame where the quantum changes. The quantum is the raw shield value of the biped; divided by 64 (the full shield) it is the fraction of a normal shield. Absent for camouflage.

**Body velocities (schema 177, on request).** With the caller option `Options.VitessesDesCorps`, `tracks[].fullRate` also carries `velT`, `vx`, `vy`, `vz`: the velocity the body replicates, at the instant of each position record that carries it, in thousandths of a world unit per second, written as differences like `x`, `y`, `z` (`velT` has its own instants). Without the option the four columns are absent and the rest of the document does not change.

**Pad previews (schema 177).** The placement script creates a hologram of the weapon 30 s before the weapon itself. `weaponPads[].previews[]` (`t0`, `t1`, frames) is the interval during which the pad showed that preview; it is no occupation and no pick-up. Rule: a creation followed on the same pad by another 30.0 to 30.45 s later, with no disappearance proven by a keyframe and no pick-up made at the pad between the two, and the next one not created by a round reset (within 1 s). Deduced rule, counted as `repli_apercu_de_socle`.

**Lives across a silence (schema 177).** A silence in the positions of a named player with no death written in the film no longer ends the life when the film writes the creation of the body before the gap and none inside it (`repli_vie_gardee_meme_corps_sans_mort`).

**Flag actions and counters (schema 177).** The record that empties the entity of a player who leaves is read as a departure, not as zero values (a seat taken over by another player keeps its zero). A player's flag counter (components 20 to 24) that no team row carries at the same instant is dropped (`repli_compteur_de_drapeau_sans_equipe`). Flag actions are named by the player identifier the scoreboard entity of each entry carries; that reading comes before the identity bridge the caller gives, and the actions it names are published even when the roster is too large for the bridge. The others stay without a player and are counted.

**Shot of a projectile (schema 177).** The creator the film writes at the creation of a projectile restricts the candidate shots when that unit holds a biped track (a vehicle or turret projectile names the machine, and is left to the estimate). No link is published for the projectile type `0x572976be`, which no shot launches, or when the only candidate shot's aim differs from the departure by more than 105 degrees. `coverage.projectiles`: `shotByCreator` (links made among the creator's shots, part of `shotLinked`), `shotRejectedByCreator`, `shotRejectedByType` and `shotRejectedByAim`; each is absent at zero. The creator is read on builds `HI_1_8_0` to `HI_1_13_0`, not on `HI_1_4_1`.

**Full rate.** `tracks[].fullRate` keeps every position and aim record that the film replicates for the life, each at its own instant. `points[]` keeps one sample per frame
of the grid (the first of the frame); `fullRate` keeps everything, with no resampling (60 or 30 per second, depending on the film). The columns are integer differences:
the first value is absolute, each following one is the step from the previous; the client rebuilds by cumulative sum, without loss. `t` is milliseconds from the grid origin
(truncated), so `floor(t * 1000 / (frameIntervalMs * 1000))` is the frame index of the matching point. `x`, `y`, `z` are hundredths of a world unit. `gaps` are the indices
(in `t`, `x`, `y`, `z`) of the samples that a gap precedes; the client holds the position until them. `aimT`, `h`, `p` are the aim, at its own instant (the aim is not replicated
with each position record): `h` is the 12-bit heading quantum (degrees = (h + 0.5) * 360 / 4096) and `p` the 11-bit elevation quantum (degrees = (p + 0.5) * 360 / 2048 - 180);
the heading is not wrapped to the turn (a pass from 4095 to 0 is written -4095). Each point of `points[]` is the first sample of its frame: same position to the hundredth, same
instant to the millisecond, and `points[].h` / `points[].p` are the degrees of its quanta rounded to the tenth. Two records can carry the same millisecond: the aim then attaches to
its position by order only. On old builds the film already replicates at the grid's cadence: `fullRate` has as many samples as `points`. The aim the film replicates in records WITHOUT a position (component `i21` of the biped travels alone) is in it too: each such aim is placed on the life of its slot whose bounds cover its instant, the two series are merged in time order (the aim of the position record first at the same millisecond), and an aim that no published life covers is dropped and counted. `coverage.tracks`: `fullRateSamples`, `fullRateAimSamples` (of which `fullRateAimOnlySamples` are the aims without a position), `aimOnlyBeforeOrigin` (dropped: instant before the grid origin), `aimOnlyNoLife` (dropped: no published life of the slot covers the instant) and `noWorld` (positions with no map bounds, which no representation publishes), always present. For a projectile,
`z` is the height of each point of `p`, at the same index; `fullRate` is the flight at the film's rate, `t`, `x`, `y`, `z` as for a track, up to the same first impossible step as `p`
(`p` and `z` stay the grid's view); `coverage.projectiles.fullRateSamples` is present with the block. The compressed weight of every replay grows by 24 to 39 % on the five films measured. The
sync's internal document (the one that only feeds the carrier layers, never published) does not compute the full rate.

**Stuck projectiles.** A projectile that stuck to another entity is published once, in one of two places. `projectiles[].attach` ends a PUBLISHED flight: `fromFrame` (same axis as `points[].t`),
`parentSlot`, `node` and `pose`. `attachments[]` holds every other stuck projectile (born stuck, or whose flight is too short to be published): `t`, `parentSlot`, `node`, `pose`, plus `target`
(`player` or `vehicle`, when a published track or vehicle holds `parentSlot` at `t`; absent otherwise), `victim` (the target player's xuid, absent for a bot), `tag`, `by` and `attacker`, `born`.
`parentSlot` is the slot of the object it stuck to (a player's `tracks[].slot`, a `vehicles[].slot`, a weapon, an object). `node` is an index of the parent's render model, raw. `pose` is THREE RAW
16-BIT INTEGERS, in the film's order: the film gives neither their range nor their unit (they cover 0 to 65,535 and do not form a unit vector), so none is published. `tag` is the projectile's
type: the 32-bit word of its creation (the `proj` tag id, eight hexadecimal digits; the host names it). `by` and `attacker` are the creator of the projectile (the track slot and the xuid of the unit
its creation state names, resolved as the author of a damage line); absent when the creation names none or its unit holds no track at `t`. No shot and no weapon is published for a stuck projectile.
Published once means: the first « attach » record of the projectile's life. A life ends when its slot is deleted or another entity is created under it; later « attach » records of the same life are counted in `coverage.projectiles.attach.repeats` and not published (measured: none repeats the first one exactly, 42 % name another parent). A stuck projectile whose creation was not read is published without `tag`, `by` and `attacker`. With no projectile track read, every stuck projectile is listed in `attachments[]` and counted in `coverage.projectiles.attach.noTracks`.
`coverage.projectiles.attach` counts what the channel read and where it went. `records`: projectile records whose parent state was read to the end (stuck or not); `read`: those that open the « attach » door, which are the readings (a projectile read twice counts twice, once published, the repeats counted apart); `created`: among the readings, those of a projectile born stuck; `wideLocations`: record lists the walk had not located and that the channel recovered at a free width. Where the readings went: `outOfMatch` (before the axis origin or after its last frame), `onFlight` (put on a published flight), `listed` (published in `attachments[]`); `outOfMatch + onFlight + listed = read`. The targets: `player`, `vehicle`, `unresolved` (`player + vehicle + unresolved = onFlight + listed`). For `listed`, the types and creators read: `tagged`, `authored`, `authorNoTrack`, `authorNone`. What the channel discarded: `desynced` (records whose parent state was read before a desynchronisation) and `unreadFrames` (frames whose record list is announced and stays unreadable); `repeats` (later « attach » records of a life already read stuck) and `noTracks` (stuck projectiles published in `attachments[]` because no projectile track was read).

**Created projectiles.** `projectileCreations[]` publishes the creation of EVERY projectile the film writes (an entity of the projectile archetype), stuck or not, flight published or not: one line per creation inside the match, in time order. `t` is the frame of the creation (same axis as `points[].t`); `tag` is the projectile's type, the 32-bit word of its creation (the `proj` tag id, eight hexadecimal digits; the host names it), absent when not read; `by` and `attacker` are the creator, as for `attachments[]` (the track slot and the xuid of the unit the creation state names, resolved as the author of a damage line), absent when the creation names none or its unit holds no track at `t`; `end` is the frame where the life ends (the slot is deleted or another entity is created under it), absent when the stream shows none inside the match. The film writes the creation of the projectiles of the weapons with several projectiles and of the launchers; it does NOT write the projectiles of the bullet weapons nor of the Calcineur: an absent creation is not "zero shot". No shot and no weapon is published.
A secondary projectile of the Cremateur (type `95c04ef6`) whose creation names no creator is attached to the chain of the unit whose primary (`218acc87`, or `83314c19` outside Fiesta) still flies: the chain is the primary, then each secondary of that unit read or already attached, one secondary every 0.25 s. The rule is fixed: the secondary follows the last link of the chain by at least 0.2 s; the primary's end (when read) is not passed (without a read end, or for a chain born of a read secondary, the gap to the last link is at most 0.3 s); and exactly one chain qualifies (two or more: no creator, counted in `ambiguous`). Such a creator carries `via: "cadence"`; a creator read from the film never does. The layer is declared in `layers` and is absent when the walk of the frames did not run.
`coverage.projectiles.creations` counts what the channel read and where it went: `read` (creations read to the end), `desynced` (creation records misaligned before their end, dropped), `unreadFrames`, `wideLocations`; `outOfMatch` (before the axis origin or after its last frame, not published) and `published` (`outOfMatch + published = read`); the creators, each read creation in ONE class: `authored` (the film names the creator), `byCadence` (attached as above), `noCreator` (neither; `ambiguous` of them had several chains), so `authored + byCadence + noCreator = read`; among the published ones, `authorNoTrack` (the creator, read or attached, holds no track at `t`), `tagged` (type read) and `ended` (end read inside the match).

**Handles of merged vehicle lives, and stickings left without target.** `coverage.projectiles.attach.vehicleUnpublished` is the part of `unresolved` whose parent is a vehicle whose creation record is read and which no
published life holds at the frame of the reading (a vehicle born and destroyed between two keyframes, or without a position). It is a subset of
`unresolved`: `player + vehicle + unresolved == onFlight + listed` still holds. No published value changes: the `target` of such a sticking stays absent.

A vehicle life merged into another by the relay fusion (`coverage.vehicles.merged`: same chassis, same point, born in the unobserved interval of the
first) is still designated by its own `(slot, gen)` handle: a handle of a merged life resolves to the vehicle that absorbed it, for the carrier of a
mounted part (`vehicles[].carrier`, `coverage.vehicles.turretsByRead`) and for the target of a projectile sticking (`attach`, `attachments[].target`
`vehicle`, `coverage.projectiles.attach.vehicle`). Measured on three films: `084a804d` 15 to 178 stickings on a vehicle (333 to 170 unresolved), `a808c389`
121 to 143, `d22a5577` 20 to 58; two mounted parts of `a808c389` gain their carrier, born at 0.0 m and inside the carrier's window.
*Sources: `replay/vehicle_relays.go`, `replay/vehicle_turrets.go`, `replay/projectiles_colles.go`.*

**VIP counters.** On a VIP match (the host passes the family, `Options.Vip.Scanned`) the score table publishes three more per-player counters under `scoreTimeline.players[].stats`: `timeAsVip` (component 23 B, cumulative, in tenths of a second),
`longestTimeAsVip` (23 A) and `maxSpreeAsVip` (22 B), maxima: per-round curves only, no total (the spree is bounded by the eliminations of the round). Their meaning depends on the mode, which is why they are read only on the host's word.
Against the API on the three VIP films of the corpus (24 players): time as VIP 24 of 24 exact, best spree 24 of 24, longest time 22 of 24 exact and the two others within 0.1 s. The compressed weight of these replays grows by 3.1 to 4.1 %.

**Ambiguous victim.** A `killPersonalScore` action is given to an elimination only if no other frame claims it and the candidate actions of the window (the same frame, then the neighbouring one) do not exceed the rows of the frame, unless they all name the same victim;
otherwise the elimination has no `victim` and `coverage.eliminations.victimAmbiguous` counts the row (the victim is never matched to the nearest one); the candidates are set aside so that no other elimination receives them silently. On 27 films the ambiguity is zero.

**Victim from the kill feed.** An elimination that no `killPersonalScore` action names (the modes whose score responses carry
no kill action: Big Team Battle flag, Total Control, Extraction, VIP) takes its victim from the film's kill feed, the (killer,
victim) couples the host passes (`Options.MatchKills`), placed on the frame axis by `originMs`: when the feed names exactly one
kill of the same killer within 33 ms, that kill's victim is published (added in v1.8.0). A score action keeps priority, and
a row the actions leave ambiguous is never resolved by the feed. Several feed kills with different victims leave the row without
a victim. `coverage.eliminations` gains `feedRead` (the feed was read and the document's origin is established), `victimFeed`
(the part of `withVictim` the feed named) and `victimFeedAmbiguous` (rows the feed leaves without a victim). On 9 films of the
park: 534 to 1,089 rows with a victim out of 1,144, none lost or changed; for each of the 555 victims added the victim's deaths
counter rises on the scoreboard within 3 frames of the elimination. A film whose kill feed the host does not pass line by line
keeps its rows without a victim.

**Health and shield.** `vitals[]` publishes the health and the shield of each life at every change, one row per (instant, slot): `t` the frame, `ms` the instant in milliseconds
from frame 0, `slot` the track slot, `sh` the shield as a fraction of a full shield (1 is full, up to 4; to the thousandth), `hp` the health as a fraction (0 to 1; to the thousandth) and
`dead` on the first row of a life whose health is zero, written after the end of the track. They are the same fractions as `tracks[].points[].sh` and `.hp`, but `sh` is not capped at 1
(an overshield reads); in points, `sh` times 140 and `hp` times 90 (the full shield and body of a Spartan). A life is born full, so no row is written at its birth. The film writes the recharge
at every frame, one notch (1/64) at a time: a *ramp* row, whose shield rises, health being equal, between two rows whose right-hand one recovers it to
one notch, is dropped, except at the instant of a hit, just before it, at the death and as the last row of the life. `coverage.vitals`: `read` (health or shield readings of the channel), `unchanged` (readings equal to the state the life already had), `beforeOrigin` and `afterEnd` (readings outside the frame axis), `noTrack` (slot without a published track), `afterDeath` (readings of a life later than the row of its death), `ramp` (changes dropped because a recharge ramp carries them), `published` (rows), and `read = unchanged + beforeOrigin + afterEnd + noTrack + afterDeath + ramp + published`; outside that identity, `births` (life births read; a birth is not a value reading) and `deaths` (among the published rows, the `dead` ones). A client takes, for a life, the last row up to the frame.

**Aim without a position.** The film also replicates the aim (`i21`) of a biped in records that carry no position (a vehicle occupant, or a biped on foot whose position stays silent). It is read on every film, vehicles or not;
it serves the direction of the shots (`shots[].h` and `p` take the last aim of the shooter, including one from a record without a position) and the aim columns of the full rate. `fullRateAimOnlySamples` + `aimOnlyBeforeOrigin` + `aimOnlyNoLife` =
`coverage.vehicles.aimReads`, which is now filled on every film; `coverage.shots.aim.sansPosition` counts, among the shots whose direction comes from a held aim, those whose aim comes from a record without a position.

**Shooter by control place.** A shot record writes a control place (an index the game reassigns when a player leaves and another arrives, not the roster index) and the unit that fires. When that unit is a biped whose occupant the registry knows,
the record binds the place to that player at that frame. The place a player holds runs between two consecutive bindings of that player, extended to his presence when he read a single place; a frame where two players share a place belongs to
nobody. The player a shot, a burst, a hit or a shot tally is given to is the one the place read designates, not the occupant of the roster seat; the seat stays the fallback, named `repli_tireur_par_le_siege_de_la_place` and counted, and the
place itself the last resort. `coverage.controlPlaces`: `read` (the reading took place: the shooter index is the place on this film, otherwise nothing is read, `repli_index_de_tireur_hors_place`), `bindings` (distinct bindings of a place to a player, one per (place, frame, player): two shots of the same player at the same place in the same frame make ONE binding, so this is not a shot count; the contested ones are apart),
`players` and `multiPlace` (players bound, players read at several places), `handovers` and `returns` (hand-overs read on a place, and hand-overs where a player takes back a place another held meanwhile), `contested` (bindings dropped because two
players share a place at the same frame), `unitContradicted` (shot records whose unit is not the body the registry reads on that slot at that instant, a later generation of a reused slot: they bind nothing and are counted), `shotsByPlace` and `burstsByPlace` (shooter is the one the place read designates), `shotsBySeat` and `burstsBySeat` (the reading holds the place for nobody and the roster seat gives the shooter: the named
fallback), `shotsUnheld` and `burstsUnheld` (neither the reading nor the seat holds it: the record's index stays); the three shot counts and the three burst counts partition the shots and bursts whose shooter was decided. Measured on 28 films
(90,160 shots): 99.94 % of the shots are given by the place read, 53 by the seat, 3 to nobody. `shotStats[].shots` estimates a player's shots from the game's per-player numbering (modulo 256): a number the SAME unit already wrote, behind the head by less
than half a turn, that the time since the head does not allow as a full turn at the titles's maximum fire rate (`256 - lag` rounds at the fastest weapon's cadence, 60 rounds per second), is a re-read of an event already written; it adds nothing and
does not move the head. The film republishes its last events in the following packets, with the same place, unit, weapon and number.
The totals of `shotStats[]` cover the whole film, while `damage[]` holds only the messages whose instant falls inside the frame axis (before frame 0
or after the last frame a message counts in the totals and has no row). A weapon hit on the shooter himself (an area weapon) is neither a hit nor
damage dealt: it is counted apart (`coverage.hits.selfHits`, `selfDamages`). The biped's vitality records are re-read on the lists the walk does not
locate, as the death channel does; the frames that stay unreadable without the view A stopping there are counted (`coverage.hits.vitalsUnread`) and enter,
with the stopped frames, the share of frames above which no player is `sufficient`. LIMIT: that share is per film; lost messages may concern a
single player.

**View B, the entity view** is a list of records ended by record type 0 (section 5). **View C, the control view** loops on
`{ R(1); 0 ends; kind = R(2); handler(kind) }`; a source path in the game's code calls it `replication_control_view`, and its
entries are per-player control messages, not entities.

```
kind 0 (a participant): R(1) [R(7)]   R(5) control index (0..31)
    a:R(1) [block of 0x68 bytes: R(1)[R(2)]  R(6) R(6)  R(1)[R(5)]  R(1)[R(6)]  R(1)[R(5)]  action block]
    b:R(1) [block of 0xbc bytes]
kinds 1 and 2: a body that depends on run-time state        kind 3: no handler, zero bits read, the loop goes on
```

**Held commands.** A kind-0 entry with its block of 0x68 bytes carries, besides the action block, the analog pair of the movement command
(`R(6) R(6)`: two scalars, code `0x1f` is the exact zero, `0` and `0x3e` the bounds) and an optional 5-bit field (the `+0x14` flags). The game
copies the entry into the player's case: a state persists until the player's next entry read, as for a trigger. The decoder folds the
movement command like a continuous-fire burst: held from the first entry read with a scalar off zero to the first entry read with both at
zero (an entry without the block says nothing), a packet whose view C is not read being a hole that is carried, never filled; a command
held before and after a hole carries the hole, and one released after it ends at the hole's start. The replay document publishes three held commands as `stances[]` (never the series of values), each cut at the limits of each published life of the player
who holds the seat at that frame and silent over the frames a hole covers entirely: `moveCommand` (the movement command), `crouchCommand` (the crouch button) and
`jumpCommand` (the jump button). The 5-bit field is the `+0x14` flags: the bit of value 1 is the crouch button (the game has one button for crouching and sliding,
so the interval covers both; the slide is not published, the film holds no fact that tells it from a crouch), the bit of value 4 the jump button (libfilmshell
calls the field `stance` and names its bit `0x10` the jump button; the bit that agrees here is the one of value 4). A field absent from the stream holds no button.
The jump button is a button pressed, not a jump performed: the derived jump (`jumpDerived`, the integral of the vertical speed) is another fact and both are published.
`crouchCommand` and `jumpCommand` carry `ms0` and `ms1`, the interval to the millisecond from frame 0, within the interval read and the frames `t0` to `t1`; the instant of a jump is `ms0`.

*Cadence gate.* A film records the control entries at every 60 Hz tick or at every other one; neither the build nor the film version tells which (two films of the same build and format
have both). The decoder measures the step of the entries: the most frequent gap between two entries read of the same seat, with no unread packet between them. `coverage.stances.control.stepUs`
is that step (16,640 to 16,679 us at 60 Hz, 33,364 to 33,380 us at 30 Hz on the 22 films of the reference corpus) and `fullCadence` says it is measurable (at least 1,000 gaps carry it) and
no larger than 25,000 us. `jumpCommand` is published only on a film with `fullCadence`: a press of one tick is seen once in two at 30 Hz. `crouchCommand` is published on a film whose step is
measurable and at most 50,000 us (schema 152), so at 60 Hz and at 30 Hz: a held crouch lasts more than one tick in 96 % of the cases (121 holds of one tick out of 2,822, on 15 films at 60 Hz), so the
reading at 30 Hz loses about one hold in fifty and dates its bounds to one step (33 ms). On the 15 films at 60 Hz,
the ground departures (vertical speed from at most 0.6 to 2.5 to 3.5, with a continuous run of entries over 100 ms) are found within 100 ms of a published `jumpCommand` in 97.8 % of cases
(5,302 of 5,422; the raw bit: 98.0 %), against 53.6 % at 30 Hz; the crouch bit is set at a speed that fits a crouch or a slide in 95.3 % of the stable instants and clear at a normal standing speed in 99.8 %
(the reference is the physics read in the film, not a state the game writes). The crouch at 30 Hz was checked the same way on the builds `HI_1_9_0`, `HI_1_10_0` and `HI_1_11_0` (seven films): the median
ground speed of a life inside its published `crouchCommand` is 1.1 to 1.5 world units per second against 2.4 to 2.6 outside, as on the films at 60 Hz of `HI_1_13_0` (1.3 to 1.6 against 2.3).

Beyond the gate, a command is not published during a vehicle ride of the occupant (`inVehicle`), and a jump whose start follows a hole is not published (`afterHole`: its start is unknown).
`coverage.stances.control` counts the movement command with `holds` read (`withHole`, `innerHoles`), the `entries` read, those `published` (`intervals` published), and those that no published life covers
(`noTrack`) or that no life of the seat's occupant covers (`noPlayer`); `holds` = `published` + `noTrack` + `noPlayer`. `crouchCommand` and `jumpCommand` count each kind
the same way, with `inVehicle`, `afterHole` and `gated` (film under the cadence gate of the kind); `holds` = `published` + `noTrack` + `noPlayer` + `inVehicle` + `afterHole` + `gated`.

The crouch (`i29`) and slide (`i62`) states are published only where the film announces them: films of version 37 and later do not announce those two components in the biped's deltas, so `stances[]` carries no `crouch` or `slide` interval for them, and zero published does not say that nobody crouched or slid; `crouchCommand` says what the player asked, on the films recorded at 60 Hz or 30 Hz.

**Weapon commands held on foot.** `controlSpans[]` publishes two weapon commands as intervals, placed on the published lives like the held commands above (cut at each life of the
occupant of the seat, silent over an unread passage and during a vehicle ride). A row is `kind`, `slot` (the track), `t0` and `t1` (first and last frame), `ms0` and `ms1` (the bounds in
milliseconds from frame 0). `altMode` is the bit of value 8 of the 5-bit field: the alternate mode of the weapon (the vertical spread of the Heatwave, the lock of the Hydra, the second
fire of the Mutilator). It keeps its value when the weapon changes, so it means something only with a weapon that has two modes in hand. `trigger` is the held trigger of a charge
weapon (Plasma Pistol, Ravager): holding it charges the shot that the release fires. The trigger of a continuous weapon is in `bursts[]`, never here. Measured on 63 films: 1,015 of the
1,016 shots of the Hydra, the Heatwave and the Mutilator fired inside an `altMode` interval leave the second barrel, and 131 of the 136 second-barrel shots of the two charge weapons
end a `trigger` interval. `coverage.controlSpans` gives, by kind, the commands `recorded` (for `trigger`, the main trigger of every weapon) and the intervals `published`.

**Scope.** `tracks[].points[].s` is the scope level in force (absent: not scoped). A period ends at the exit the film writes,
at the death the film writes (health down to zero), at the next birth of the slot, at the next scope-in, or at a 3.5 s hold
bound. The film writes no exit for two cases, deduced from the game's rule and counted as fallbacks: a hit that takes
something off a holder of one of 26 weapons (the Disruptor's damage over time excepted), and a change of the weapon in
hand. `coverage.scope` counts the periods `published` and what ended each one (`byExit`, `byDeath`, `byLifeEnd`,
`byNextScopeIn`, `byHoldCap`, `byHit`, `byWeaponChange`). Measured on 63 films: 1 of 985 checkable hits on a scoped holder
of those weapons is followed by a written exit (the scope was still up), against 1,066 of 1,098 for the other weapons.

**Limits of the held commands.** At 30 Hz a one-tick press is seen about once in two: on the same metric (a derived jump found within 100 ms of a published jump command),
91.9 % on 120 films at 60 Hz, 50.9 % on two films at 30 Hz (`HI_1_11_0`, `HI_1_13_0`). The gate is a limit of the recording, not of the decoder.
The crouch (`i29`) and slide (`i62`) states are announced by 6 of the 1,457 films of the park (version 31 and 33: three films with slides only, three with both) and,
for versions 37 and later, by 5 films with one interval each of 3 to 459 s (`3274c610`, `6d07c363`, `7ef0affe`, `89f86fe4`, `b01d920b`): the states are not a reliable
source of crouches or slides for those versions, and the slide is still not told from the crouch by any fact of the film.

**Closure.** View C is the last rank, so a correct reading ends on its terminator with 0 to 7 zero bits left. A packet is *closed*
when it ends so and no rule of the game's writer is contradicted; a reading that reaches a terminator without closing the packet
has used a wrong width upstream, and its records are not trusted. The zero-bit requirement is this decoder's; the game rejects a
packet only on overflow, and libfilmshell accepts a view C ending within 0 to 7 bits of the payload's end without checking them.
Every delta packet ends in one of three states: **closed**; **closure refused** (the views were read to their terminators but the
packet does not close, so a width is wrong at an unknown place); **opaque tail** (the reading stopped at a known place for a typed
cause: an unported component, a view A message with no reader, a start of view B not found, a payload that ends inside a view, a
view C kind or block not read).

**Tick message.** Measured on the films, the first record of view B of a packet with events is an update of entity slot 123
(archetype `ti=4`, "high-frequency") naming one component, component 0, an 8-bit tick counter. Its width at the default frame is
35 bits: `1` (update), 13 of slot, 2 of generation, baseline `0`, sparse mask `0`, count `001`, index `000000`, then the counter.
libfilmshell's pattern fixes the generation at 1; this decoder's strict signature accepts any generation.

**Status.** Read: the head of every packet; view A message by message on equal films, and on prefix films when the packet closes;
view B records of ported components; view C kind 0 entries (the continuous-fire state of a player's triggers comes from them).
Recovered: the start of view B when view A cannot decide, tried in order by the tick-message signature, a chain of leading NEW
records of the event list, and the first start from which the walk closes (`repli_debut_de_liste_ferme_au_bit`); the kill-source
layer adds a free-width signature search (`repli_localisation_largeur_libre`) and a chained reading of kill messages before view B
(`kills_rattrapes.go`). Not read: view A past the first message with no ported reader, or when the configuration bit is 0; view C
kinds 1 and 2 and the `0xbc` block (each stops the view and is counted as a typed stop).

*Sources: `internal/grammar/marche_trames_rangs.go`, `vue_a_lecture.go`, `vue_a_versions.go`, `vue_a_genres.go`, `vue_a_charges.go`,
`varwidth.go`, `localisateur.go`, `frame_vue_controle.go`, `frame_records.go`, `ecrivain_invariants.go`,
`internal/grammar/lecture/paquet.go`; libfilmshell `payload.rs`, `control.rs`.*

## 5. An entity record (view B)

Each record starts with a record type, then an entity id.

```
record type   1                 -> DELTA (update)
              0 + R(2):  0 end   1 NEW (create)   2 DEL (delete)   3 DELTA
entity id     low: R(13)        slot (entity index)            [width presumed, see below]
              tag: R(2)         generation (the two high bits of the 32-bit id)
```

The 32-bit **entity id** is `generation << 30 | slot`. The **slot** (low 30 bits) indexes a table of up to `0x1fff` entries; the
**generation** is incremented by the game when a slot is reused, so two ids with one slot and different generations are different
entities, and the game's guard compares all 32 bits. The 13-bit width is the value of the game's static image
(`DAT_144706100 = 0x1FFF`); two writers of the game rewrite that global at run time, so the decoder takes 13 as presumed and uses
it on every film. Older source comments say the width differs between films (11 and 14 are cited); that is not established.
libfilmshell also uses 13.

- **NEW**: `1 | id | ti:6 | creation state | gate:1 | mask | component data`. `ti` of 50 or more is a misread. The creation state
  is the archetype's default state, read by a per-archetype deserialiser; there is no size word. A NEW is the only place where a
  delta packet states an entity's archetype. On builds `HI_1_11_0` to `HI_1_13_0` the gate is read only for an archetype whose creation mask is
  not empty (it is absent for archetypes 7, 13, 14, 20, 23, 28, 29, 46, 47 and 49), and a gate of 0 ends the record: the mask and
  the component data are absent. On any other build the gate and the mask are always read. Archetype 13 (`managed-object-property-name`)
  carries the payload of each of its tags in its creation state on those same builds, and only the tags elsewhere.
- **DELTA**: `3 | id | baseline:1 [7 bits] | mask | component data`; no type, no creation state. The baseline bit is 0 in every
  measured film.
- **DEL**: `2 | id | 32 bits`; the decoder skips the 32 bits, whose meaning is not established.

**Component mask.** `R(1)`: when 0, `R(3)` gives a count and that many `R(6)` component indices follow, strictly increasing
(sparse, up to 7); when 1, `R(64)` is a dense bitmask (the writer uses it only above 7 components). Present components are read in
ascending order. The decoder checks the writer's rules for masks and counts a packet that breaks one.

**Component data.** The width is not in the stream. It comes from the component's deserialiser, found by (archetype, component
name) through the registry, and may depend on the build, the format version and run-time tables (the multiplayer-properties
block of objects, the map's position widths). This is where the port of the game's readers lives. The status of the 1,067
registry entries of the reference build is in `internal/grammar/testdata/ecs_table.tsv`: 606 ported, 79 partly ported, 350 not
ported, 32 with a written grammar and no caller, plus 14 spelling aliases. The statborg archetype (scoreboard counters) has no
parser: its bits are consumed to keep the chain aligned and its values are found by anchoring on record headers, because an
earlier port read 841 records out of 841 wrongly.

**Scoreboard rows.** The statborg holds one entity per team and one per player, in contiguous datum indexes from 3 (two teams, then
a row per seat); a record's slot is twice that index. Every such entity raises component 57 in its datum bitmap, so the last seat of
a match is read from the datum tables of the film (`internal/grammar/signaux/statborg_bande.go`) and records are anchored up to that
slot, 58 on a 25-seat match. A row is a list of components of two values (A, B): component `c` side A or B is libfilmshell's
slot `2c` or `2c+1`. Named and measured: 0A mode score, 1B personal score, 2A kills, 2B deaths, 3A assists, 4A suicides, 4B
betrayals, 5B longest kill spree, 6A headshot kills, 8A melee kills, 8B grenade kills, 9A power weapon kills, 10B spawns. A row
is cleared to zero when its player leaves. Components 0 to 27 (current-round values) are the ones the reader of the decoder
reproduces (`FUN_140C18794`): an emission always decodes all of them in its packet, so an anchored record on which one of them does
not decode is not an emission and is dropped whole, the components read before it included. Components 28 to 55 are read too, by their
own reader (below), under the same rule. A stop on a component of another reader (outcomes 56, entry 57) keeps what was read before it;
those two are not read by the record reader. A record that carries no current-round value has no round number (it is read in the
headers of the first counter) and is not kept, even when it carries frozen values.

**Frozen round values.** Component 28 + k (`statborg-finalized-rounds-values-stat-component`, the game's reader `FUN_142ed3c50`) holds,
for each round that has ended, the value pair of component k at the end of that round:

```
[32 bits: mask of ended rounds, bit r = round r]
then, for each set bit in round order:
[1 bit default][if 0: value A, variable width][1 bit default][if 0: value B, variable width]
```

The variable width is the counters' (2-bit selector, 8 << selector bits, signed; a 64-bit selector is refused). A default value is 0
(no zero is ever written as a value: 12,236 frozen components on 9 films of several rounds). A component that does not decode, a value
out of the counters' domain or a mask bit beyond round 7 drops the record, as for a counter. What was measured (9 films of 2 or 3
rounds, 4 films of one round): after components 28 to 55 and the 64 bits of 56, component 57 reads a valid player entry or a cleared
entry in 280 records out of 280; the pairs come round by round (A then B for round 0, then round 1): on films of three rounds the
round-0 pairs read at the start of round 2 equal those read at the start of round 1, which the other order does not give. The values
of round r are written about 50 ms after round r + 1 starts, on the line of each player (after a reset of every line with all values
default), and written again at later round starts and at the end of the film; the mask of a record of round r holds rounds 0 to
r - 1, so the last round of a match is never frozen and a match of one round has none. Frozen values follow the player, not the slot:
when rows are reassigned at a round start, a player carries his ended rounds to his new row. No frozen value changes from one
emission to the next. Against the live values of the same player and round, the frozen kills, deaths, assists, personal score,
headshots, melee, grenade and power weapon kills, longest spree, suicides and betrayals agree 131 times out of 131; spawns 130 out of
131 (a player with no death whose round has no live spawn emission: frozen 1). Inside a round, accuracy (7B) is the hits (7A) over
the shots fired (6B), in hundredths of a percent, truncated (131 out of 131), and KDA (3B) is kills - deaths + assists / 3, in
hundredths, truncated (131 out of 131); the average life (5A) is in tenths of a second (precision 1 of the slot's definition; against
the API's match average, median ratio 1.03).

The replay document publishes the frozen values per player and ended round, `scoreTimeline.players[].frozenRounds[]` = `{round,
values}`, `values` a table name -> value in the film's unit: `modeScore` (0A), `roundsWon` (0B, 1 to the round's winners),
`personalScore` (1B), `kills`, `deaths` (2A, 2B), `assists` (3A), `kda` (3B, hundredths), `suicides`, `betrayals` (4A, 4B),
`averageLifeDuration` (5A, tenths of a second), `maxSpree` (5B), `headshots`, `shotsFired` (6A, 6B), `shotsHit`, `accuracy` (7A, 7B,
hundredths of a percent), `meleeKills`, `grenadeKills` (8A, 8B), `powerWeaponKills`, `damageDealt` (9A, 9B), `damageTaken`, `spawns`
(10A, 10B). The mode slots (20 to 27), the duplicates (`Spartan*`, loadout experience) and the slots never written are not published.
A player's value for a round is the last non-zero emission; a round whose values are all zero (the reset of a line, a player absent
from the round) is not a frozen round; a round that is not a kept round followed by another kept round is not published and is
counted. The values are published only when the scoreboard entries name the rows (the identity bridge does not reach the level of a
round). `coverage.score.frozenRounds` (absent on a match of one round) gives `read` (ended rounds with at least one published player),
`expected` (kept rounds minus one), `playersWithout` (published players with no frozen round) and `discarded`. The live curves and
their totals are unchanged: on the 9 films, the published totals of kills, deaths, assists, personal score, headshots, melee,
grenade and power weapon kills already equal the API for 94 players out of 94, and frozen rounds plus the live last round give the
same values for the 82 players whose ended rounds are all frozen.

**Mode counters (components 20 to 25).** The meaning of a slot in this band depends on the mode family: the film declares the name of each
slot in its slot definitions (libfilmshell reads them on builds 1.12 and later), and the decoder keeps one table per family
(`internal/facts/objectives/named.go`), so `22 A` is `flag_grabs` in capture the flag and a defensive kill in Strongholds and Total Control.
A counter that moves one unit per event is published as one named action per unit (`objectives[].stat`), the same way as the capture
counters. Written, live (rewritten at every event) and in agreement with the API per player, on films split in two disjoint halves (even and
odd rank): capture the flag `22 B` `flag_returners_killed` (the victims were returning the flag) and `25 A` `flag_kills_as_returner` (kills made
while returning it), and (name taken from the slot definition of the game variant, one player of the corpus with a non-zero value, so no two-halves check) `24 B` `flag_kills_as_carrier` (kills made while carrying the flag); Strongholds and Total Control `21 B` `zone_offensive_kills` and `22 A` `zone_defensive_kills`, which together never exceed a
player's kills; VIP `20 B` `vip_kills`, `21 A` `vip_assists` and `21 B` `vip_kills_as_vip`. A VIP film has no family of its own in
`ObjectiveTypeOf`: its named actions are read only when the caller asks for the `vip` family. Read but not published as actions, because they
are not one event per unit: `TimeAsVip` and `LongestTimeAsVip` (VIP `23 B` and `23 A`, tenths of a second, rewritten every 100 ms),
`BestKillingSpreeAsVip` (`22 B`, a maximum), and the Strongholds scoring ticks (`23 A`, always zero in Strongholds and Total Control; in
King of the Hill the same slot is the hold ticks read by the hill reader). Not proven and not published: the Extraction counters (no mode family in the decoder, two films of build 1.11 whose slot
definitions are unreadable). Slots that the film writes only when their twin moves (shots fired, damage dealt and taken, KDA, average life,
flag carry time), that it never writes live (shots hit, accuracy, rounds won), or that duplicate another slot (loadout experience, the
`Spartan` row) are not mode counters and are not read.

**Emissions with two named counters.** The two channels of a component come out of the same emission. When the table of the mode family (`internal/facts/objectives/named.go`) names both the channel read and its sibling as counters (the redundant slots `12 A` and `12 B` count as named), a negative sibling value or one above the bound of a counter (250) proves that the emission is misaligned, and the value read is worth nothing either: the emission is dropped whole (`repli_emission_hors_domaine_jetee`), on both slots. In capture the flag `24 A` and `24 B` are both named, so a lone record `c24 = 12 / 7034` (twelve steals and 7034 kills as carrier) is dropped, where it used to open a carry of 94 seconds for a player who never touched the flag. A component whose table names a single channel (`2 A`, `22 A` in Strongholds and Total Control, `20 B`) is judged on a negative value of the channel read only, and a channel that the table does not name is never judged: in Strongholds and Total Control `22 B` is a duration (470, 555, up to 3670 in the film measured), so `22 A` (`zone_defensive_kills`) stays intact, and in VIP `23 B` is not named. A read outside any mode family (kills, deaths and assists of the identity bridge and of the scoreboard curves) names no sibling: only a negative value of the channel read is dropped, as before. The flag table is read on every film, because it gives the mode verdict: it judges the channels of an emission, and counts what it drops, only on a film that it recognises as a flag film. On a film of another mode the verdict is read again without that judgement (only negative values are dropped, as before) and adds nothing to the count, so a sound emission of the film's own mode (`22 B` of a Strongholds film is a duration) is never reported as a fallback.

**Whose row it is.** Each statborg entity carries its own entry, component 57 (`statborg-entry-index-and-type`): a 32-bit value and an
8-bit kind, written at creation and read at the keyframes (`internal/grammar/statborg_entries.go`, one record per entity and keyframe).
Kind 0 is a player's row, and the top 16 bits of the value are the player's engine id, the seat that the type-8 session listings give
(`RosterListing.Slot`); kind 1 is a team's row, and the low 16 bits are its number; any other kind is a vacant entity. The player of a
record is the one the listings show under that id at the record's time, taking the entry of the last keyframe that does not follow the
record and does not precede its round (`internal/facts/objectives/entry_identity.go`). Nothing is paired by time or by counters, and a
match of several rounds is named like any other. The entries are trusted only when they prove the layout of the scoreboard: the table
opens on its two team rows, so two distinct team numbers must be read in kind 1. A film whose reading does not land on component 57 (builds
whose scoreboard layout the film does not carry) reads every entry as zero, which would give one engine id to every player row and name
a single player on all of them; such a film is named by the identity bridge instead, and its rows that the bridge does not pair publish
nothing. When the rows are named by the entries, the kills, deaths and assists components are read with their counter channels in
domain: a record whose kills or deaths (2A, 2B) or assists (3A) channel is negative, or whose assists record carries a negative
channel C, is misaligned and dropped; the signed points of the assists component (3B, 3D) are legitimate negatives. The identity
bridge does not apply this rule: a film named by the bridge reads those components as they are.

**Camp of a team score curve.** `scoreTimeline.teams[].teamId` names the camp behind each team row of the scoreboard;
`coverage.score.teamIdentity` says which proof decided it, tried in this order: `a` (each row's final score equals one
of the two registry scores, which differ), `a0` (one row only carries a score, the registry says X-0 and the row ends at
exactly X), `b` (each row's frag total equals the frag sum of the identified players of one camp), `entry` (added in v1.8.0:
the row's entry, component 57 above, is a team row and carries its team number; the entries must prove the scoreboard layout,
each row must carry a single number and two rows two different numbers), `unresolved` (no proof: the curves are published
without `teamId`). `entry` is read in the film and borrows nothing from the registry; it is tried last, so a document that `a`,
`a0` or `b` resolves does not change. Before v1.8.0, a tied score with a bot or an unidentified player in a camp left the
curves without a camp (`b` falls short of the camp's total): on the maintainer's park, 28 replays out of 1,457 had team curves
without a camp, 22 of them Big Team Battle; `entry` gives a camp to 20 of the 28. The 8 left are 6 films of old builds whose
entries do not prove the layout and 2 free-for-all matches.

**Rounds played.** Component 56 of the same archetype (`statborg-round-outcomes`) is 64 bits, 32 two-bit round outcomes, zero until the
round is played. The reader keeps the mask of rounds that ever show a non-zero outcome at a keyframe (`StatborgEntryStats.DecidedRounds`).
A round is played when its number is at most the last decided round plus one (the round in progress). Records of a round beyond that
are anchored noise (a single component, value 32, carrying a valid round designator) and do not make a scoreboard round; the rounds
dropped are listed in `coverage.score.roundsUnplayed`. The round clock cannot tell them apart: 18 of 51 films of several rounds have
a silent clock. The rounds kept by one criterion alone are counted: `coverage.score.roundsAdmittedByShare` lists those that only the matter criterion admits (floor of records and share of the fullest round), `coverage.score.roundsAdmittedByReset` those that only the simultaneous reset of the scores admits (a one-second window, two players at least, half of the slots), with no coherent run of the mode score; the published value of a round does not change. Both are absent when empty. A row that is cleared when its player leaves does not retract the player's last value: a zero after a positive value of
a base counter (kills, deaths, assists, personal score) is dropped.

**Entity table and guard.** The reader keeps a table slot -> (full id, archetype, provenance of the binding). The game's guard on an
update requires the id to be in its datum table (slot in range, stored id equal to the record's) and otherwise reads no bit of the
body; the decoder reproduces this, and an update not in the table ends view B as a *rejection*. A binding comes from a NEW the
decoder read, from the chunk's keyframe (record chain or header search), by anticipation, or by inference (section 7).

**Archetypes named in the reference table.** 0 game engine; 4 high-frequency; 5 player (the participant); 6 statborg; 9 managed
player; 14 crew; 21 flock; 35 biped (a player's body); 37 equipment or item; 38 generic rigid body; 40 vehicle (presumed); 41
projectile; 42 ground weapon; 43 device. libfilmshell also names 36 (item) and 39 (rigid body), which this table leaves unnamed.

**Who controls a body.** A biped's `unit-control` component (`i18`) opens with a gate and, when it is set, a 5-bit player index, then an
optional second gate and 6-bit index, then an optional 32-bit word. A biped is created with the index of the player who controls it
and the component is written again, gate closed, when that player gives the body up, which a death does: on 21 films the closing
read falls within 0.1 s of the end of the published life for 2,816 of 3,075 lives that have one (3,036 within 0.5 s). The index is the one the player table, the kill feed and the type-8
seats use; it names a player only through the seat the type-8 packets give it at that instant (a joiner can take a leaver's seat), and
an index no human holds is a bot (bot metadata gives its seat). The record that creates the body is read before its slot is bound to
the biped archetype, so the decoder keeps each read until the end of the packet and keeps it if the entity table then binds the slot to a
biped. On 21 films, 3,230 lives are named by their controller as they are by the published tracks and none by a different human; the
film `4f77afc1` shows lives of a bot (seat 1 from 1,101 s) published under the human who left that seat at 86 s.

**How a body ends.** The same component tells how a life ends, and a second record tells the other way. A player who dies gives the body up (the closing read above); the game deletes the body some seconds later. A body that a round's end or a reset removes is deleted while a player still controls it, with no closing read. The decoder reads both, and does not judge them: the replay document publishes `tracks[].endReason`, `released` when the controller gives the body up (with `releaseFrame`, the frame of that read, on the document's axis), `deleted` when the body is deleted still controlled or when another player's read takes the slot with no deletion read in between, and nothing when no read says it, or when the body ends at the film's last frame or past it (the film stops writing and lets its lives go: not a life end, counted in `coverage.tracks.lifeEnds.filmEnd`). An end on the very frame where the slot's next track opens belongs to the track before. A DEL record is kept only when the walk saw its slot carry a biped of the record's generation (the two top bits of the id) and the packet's list start is proven; a DEL of a walk that starts at an unproven point does not unbind the world and is only counted (`coverage.tracks.lifeEnds.deletionsUnproven`). A body opens at the first read that puts a player in control and closes at the first release, deletion of the slot or read of another player; a track belongs to the last body opened at its first point, so the first `unit-control` read of the body bounds its birth with no time window. Measured on 99 films (18,006 tracks): 15,905 released, 546 deleted (37 of them by a taken slot), 906 with no controlled read (bots and old builds, mostly), 120 controlled with no end before the slot's next track, 529 ending at the film's last frame or past it, 96 unproven DELs. Of the 15,290 closed lives a kill claims, 15,113 end in a release from 2 frames before to 6 frames after the track's end and none beyond; of 653 closed lives with neither kill nor respawn countdown whose body is controlled to the end of the reads, 495 are deleted (16 by a taken slot), 158 have no published end (film end, no end read before the slot's next track, or no controlled read) and none is released. A release is not a death by itself: a release also follows the end of a round or of the match. The replay document decides each life's cause of end, `tracks[].endCause` (added in v1.8.0), with libfilmshell's rule: a life ends in a death only where the scoreboard counts one. The player's deaths counter must rise within 165 ms of the life's read end (`releaseFrame`, else `endFrame`); the life is then `killed` when an elimination names the player victim within 33 ms of the rise, `died` otherwise. With no counted death, the life is `filmEnd` when it ends on the last frame, or when it is the player's last life and its body is still controlled when the film stops; `left` when its body is deleted still controlled, it is the player's last life and the player is no longer listed; `roundEnd` when its body is released or deleted while the round clock is stopped; `unknown` otherwise. A counter rise goes to one life only, the nearest, and an elimination names one death only. `coverage.tracks.endCauses` counts each cause (the six counts sum to the published tracks), `unknownNoCounter` (unknown lives whose player has no scoreboard line: bots, unnamed lives), `deathsWithoutLife` (counter rises no life takes) and `deathsRead` (the scoreboard publishes a player). Measured on 15 films of the park (3,353 lives): 2,697 `killed`, 221 `died`, 134 `filmEnd`, 35 `left`, 187 `roundEnd`, 79 `unknown` (18 of them with no scoreboard line), no counter rise without a life.

**Death and parenting.** An entity that dies writes its own dead-state component (`object-dead-state`, `i11` on archetypes 35 and 40) in the packet where it dies: a vehicle's carries the killer's player index and the damage effect, a biped's also the victim's player index. A biped inside a vehicle is not linked to it from the vehicle side; the biped's own parent-state component (`object-parent-state`, `i10`) is a transition, attached to a parent entity or free, and the last one before the biped's death says what it was in. A player killed with a destroyed vehicle is therefore read from two facts, with no time window: the biped's dead-state is written in the vehicle's death packet (or in a later packet that also writes the biped's free read), and the biped's last parent state before it was attached to the vehicle or to a part mounted on it. A death whose damage effect is the end-of-round cleanup (4208020) is not counted.

**Mounted parts.** A part mounted on a vehicle (the turrets of the Warthog, the Falcon, the Wraith and the Scorpion) is created as an archetype 40 entity of its own, with no position sample: its chassis moves. When the film names the chassis, the part's creation record announces `object-parent-state` (`i10`, attached branch) and its handle (the variable-width integer of category 1, base `0x200`, the two tail bits being the generation) designates the chassis life: the carrier is then a reading, and the chassis may be created later than the part (up to 225 ms measured). On the 4 films that showed the gap, the 22 parts it left without a carrier get one; on the 20 films of the equivalence corpus (9 films carry parts), all 142 parts read a parent, the 139 that already had a carrier by the neighbour fallback read the same one, and 3 more gain one; the fallback fires on none. The oldest film format (31) does not attach its parts through `i10`: those parts keep the slot-neighbour fallback (`repli_tourelle_porteur_voisin_de_slot`), whose birth witness (same instant within 100 ms, same point) still counts the neighbours it refuses (`coverage.vehicles.turretCarrierBirthMismatch`). `turretsByRead` counts the parts whose carrier is read, `turretParentUnknown` those whose handle designates no known chassis (no carrier, and the fallback does not take over).

**Match clock and respawn countdown.** Two components of the engine entities are kept, in the order of the stream.
The game engine entity (`ti=0`, `game-engine-round-timer-component`, `i5`) writes the round's limit and the timer's time as two 16-bit
quanta over 0 to 36,000 s, then a 5-bit state; it writes them every second while the clock runs. The state is the index of a
table of timer rates: on the 1,345 films measured, 1 (stopped), 6 (counting down one second per second) and 19 (counting up one
second per second) make 99.9 % of the reads, and each other value under 0.02 %. The limit is the variant's time limit to the nearest
quantum (300 s is written as 300.21 s, 240 s as 239.78 s); the timer is reset to the limit when a round starts. A player entity of the engine (`ti=5`,
`player-respawn-timer-component`, `i1`) writes a flag, the seconds left and the seconds in all of its player's countdown, one write
per second while it runs; the flag is 0 in 99.3 % of the reads and its meaning is not established (the decoder does not use it); the seconds in all equal the
variant's minimum respawn delay on 3,729 of 3,931 countdowns of 25 measured films, and exceed it by one second on 202.
The index of the player that an engine player entity belongs to is the `R(6)` of its creation state, after the version prefix: it is
read from a NEW record in a delta packet, or, for an entity that is there when the film starts, from the keyframe record. That index
names the seat the entity was created for, not the occupant at a given instant: a player who arrives and takes over a seat reads the
index of the one who left, so a countdown is only attributed when the index has had a single occupant.

**Overtime clock.** The next component of the same entity (`game-engine-sudden-death-time-left-component`, `i6`) writes a second timer of the same shape: limit, time, state.
`overtimeClock[]` publishes it as `roundClock[]` publishes the round's: `t` (frame, negative before frame 0), `left` and `limit` (seconds), `state` (1 stopped, 6 counting down), a repeated reading not
published again and an impossible one set aside and counted (`coverage.clocks.overtimeReads`, `overtimePublished`, `overtimeImpossible`, `overtimeUnmeasuredState`). A variant that has an overtime writes
its length once at the start of the film, stopped: a stopped reading alone says that overtime exists, not that it was played, and the overtime starts at the first reading in state 6. On 63 films, 34 carry
the timer and it runs in nine of them; in each of the nine it starts once the round clock has reached zero. `roundClock[]` does not change.

**Kickoff.** The kickoff `t0FilmMs` is the instant the first round's clock starts, read on the round clock (`roundClock[]`): the first retained reading
that runs is brought back to the instant the timer had its start value (`reading instant - elapsed time read`). When the reading before it
is a stopped one (`coverage.t0Film.startRead` true) or when it has no elapsed time, that instant IS the start. When the first running reading
already has elapsed time, the game writes the elapsed time in whole quanta of 36000/65534 s (0.55 s) rounded up, so each reading gives a start that falls
before the real one by up to one quantum: the kickoff is then the latest of the starts deduced from the readings of the same run (same limit,
elapsed time increasing, a deduced start no more than one quantum after the previous latest, at most 32 readings: the film's timer drifts from the
game clock by about 1 ms per reading, and without that bound 138 of 148 films whose start is read, with their first readings masked, fall more than 33 ms after the start
they read). On the 12 films of the reference park whose first reading already has elapsed time (five without a build,
one `HI_1_4_1`, six `HI_1_8_0`), the kickoff moves 0.29 to 0.44 s later; the first movement of the tracks follows it by 0.5 s instead of 0.8 to 0.9 s
(0.23 to 0.33 s on films whose start is read). About 0.2 s of advance remains: the floor of the rounding. A film's timer that drifts is a property of the film,
not of the decoder: a reader that compares two readings far apart must know it.

**Return gauge of a dropped flag.** The managed objects of a mode (`ti=13`, "managed-object property") carry named network
properties; a delta packet writes one only when it changes. A dropped flag's return gauge is the scalar value (`i1`, a variant of tag 3,
24 bits quantised over -100..+100, read as a fraction of 0 to 1) of the property of one such object. The decoder reads it from the
records of view B that the walk already reads (`internal/grammar/canal_des_proprietes_gerees_trames.go`): each component of the
archetype's two value kinds, `i1` (one value) and `i2..i33` (one value per player, indexed by the component's rank), is kept with its slot,
its packet's clock and its tag. The gauge fills at one unit over the variant's flag return delay, `CTFOptions_FlagReturnTime` (option hash
`0x2b16b76f`, in seconds, a number): on 41 films the median increment of a gauge is 0.9985 to 1.0010 times the reciprocal of the delay on 37,
the lower quartile on the four others, which are 60 s games with many defenders. All 46 measured films of the flag modes write the option (15 s
on 2, 24 s on 29, 40 s on 10, 60 s on 5) and none of the 33 of other modes. The anchoring pass (`ScanManagedProperties`, which finds the records of the same archetype bit by bit in the delta packets) reads the same
property too: on 1,039 dropped flags of 30 films, the walk alone lacks the series of 37 that the pass reads (11 of them returns to base
at 0.95 or more) and has 35 that the pass lacks, so the publication takes, for each dropped interval, the walk's series when it has
one and the pass's otherwise. The values of a zone's state (owner, capture gauge) are read by the pass and not by the walk: on 9
Strongholds films the pass finds all of the 335 captures that the statborg names, within three frames, the walk 333.

The gauge is one per TEAM, not one per flag: the property carries no flag identifier nor position. A slot is matched to a team by the share of its samples that fall in a drop of ANY flag of that team (0.80 minimum, 8 samples minimum), then each sample is placed on the flag of the team that is on the ground at its instant; when two flags of the team are on the ground at once the sample belongs to neither and is counted (`gaugeReadsAmbiguous`). Every series read and not published is counted under its reason, over the two readings (the pass and the walk, each matched on its own): `gaugeSlotsFewReads` (slot under the sample floor), `gaugeSlotsOffDrops` (no team holds the share), `gaugeSlotsTeamTaken` (holds the share for a team whose slot is another one, or for another team), with their samples in `gaugeReadsUnpublished`; `gaugeReadsOffDrops` counts the samples of a matched slot that fall outside every drop of its team. `gaugePaired` counts the flags whose team has a matched slot. For each reading, the samples of its slots are exactly those unpublished, off drops, ambiguous, and those placed on a flag (of which the published points are a thinned subset).

**Fall of a dropped flag and height of a loose objective object (schema 155).** A `dropped` flag span carries `path`, the samples of the free life that explains the drop (the object replicates its position, with its height, in its delta track while it is loose), one point per frame, each `{t, x, y, z}`, from the drop to its rest or its re-grab; the last point is the rest point `x`, `y` of the span. The key is absent when no free life explains the drop and on a flag that returns to its base. Every point of an objective object's free life (`objectiveObjects[].pts[]`, the Oddball) carries `z` the same way, omitted when zero. Neither carries an orientation: the free track holds a position only.

**Bounds of a skull carry (schema 155).** `skullCarries[]` starts at the carrier's take of the ball weapon and ends at his drop of it, as the held-weapon channel dates them (family `0x0017592c`; a take is a change to the family, a drop a change from it). The start is his latest take less than one closing gap (3 s) before the first scoring tick of the train and after the end of his previous carry; the end is his earliest drop in `[max(first tick, last tick - 3 s), start of his next carry)` that no take of his follows up to the last tick: a drop he takes back from (drop, take less than 3 s later, scoring goes on) does not end the carry, the drop that nothing follows does. Where the film dates no take or no drop in that window, the estimate of the scoring ticks (first tick minus half a tick, last tick plus half a tick) stays. Measured on one Oddball film: the estimate trailed the take by a constant 429 ms and the drop by 66 to 231 ms.

**Flag film verdict.** `coverage.flagCarries.flagFilm` says the film is a capture-the-flag match, and `flagScript` says why: the
film declares a flag event script (`arenaflagevents.lua`, `btbflagevents.lua`; any script whose name ends with `flagevents.lua`)
in its chunk 0 (`internal/grammar/film_scripts.go`). The scripts are a fact of the film that assumes nothing of the counters:
a flag match declares one, and no other mode does (236 films of the park declare one, 179 arena and 57 big battle; none of the other 1,221). When the scripts are not read (no readable chunk 0), the verdict falls back on
the three counters published with it (`bursts`, `captures`, `steals`: a capture burst, a capture and a steal read, captures
not above bursts), and `flagScript` is false.

**Who holds a pick-up.** A pick-up of the flag is named by the identity bridge of the scoreboard slots (death instants, then the
match sheet). The ones the bridge leaves without a player are named by the entry of their entity and the listing ranges of the
players (`namedByEntry`), the reading that names the players of the score timeline; a pick-up the bridge names keeps its name.
The listing ranges list humans only. When the entry designates a seat that no range covers at the instant of the
pick-up, the pick-up is named by the bot that `BOT_METADATA` declares under the same index at that instant, when it is
the only one and its identifier is read (`bid(N.0)`); two bots declared on the seat at once name none. These pick-ups
are counted in `namedByEntry` and, among them, in `namedByBotEntry` (added in v1.8.0).
`noBridge` counts what stays unnamed. A bot is named `bid(N.0)` by the bridge; its published lives carry the name of the bot
(`tracks[].bot`), and the carry is placed on them when that name is unique in the roster (two bots of the same name place none). The team the film writes for a bot enters the flag layer's team table under its `bid`.

**Counters of the flag layer.** `flagNotNamedByTeam` counts the carries whose carrier's team does not designate one flag (team not read, no team, no base kept,
or several enemy flags on the map). The rules that name the flag taken by the team (hand-over, credited return, credited
fall) abstain on them; it is their denominator. It does not say the team is unknown: on a map with three flags per team the
team is read for every player and the counter equals the number of carries. `carrierTeamUnknown` is its former name: deprecated, and written with the same value as
`flagNotNamedByTeam` during the whole v1.x, so that a reader that ignores the new name does not read 0. `gaugeReads` counts the samples of the pass only; `gaugeWalkReads` those of the walk of the frames. `gaugeReadsPlaced` counts
the samples placed on a flag (before thinning; `gaugePoints` is the published, thinned count). For the two readings:
`gaugeReads + gaugeWalkReads = gaugeReadsUnpublished + gaugeReadsOffDrops + gaugeReadsAmbiguous + gaugeReadsPlaced`.

**Screen markers of the zones.** Each zone of a held-zones mode (Strongholds) has a navpoint on screen: an entity of the
archetype `managed-navpoint` (ti=12). A film replicates its **visual state groups**, components `i20` to `i27`
(`managed-navpoint-visual-state-groups-component-0` to `-7`), one reader for the eight (the game's `FUN_140dbe1bc`): `R(1)`
presence, `R(32)` the group's name (a string id), the filter block (`consumeFilterSet`), `R(32)` the group's **state** (a
string id), one `R(32)` per filter present and one 3-bit order entry per filter present. The group's **team** is the first
non-negated clause of kind 3 in its filter block: the written value is the team index plus one, 0 meaning none.

The groups read by name (`i21` and `i22` swap from one marker to another, so a group is never read by its place) are the ones
libfilmshell reads (`src/navpoint.rs`, `src/zones.rs`):

| Group | Name (murmur3, lower case) | What its team and state say |
|---|---|---|
| the first group (`i20`), read by its place | any | its team holds the zone |
| `has_progress` | `0x0b556074` | its team is the team capturing; its state `contested` (`0x63e8e53f`) says the zone is contested |
| `control_point` | `0x29460f42` | its state is the **letter** of the zone: the string id of `a`, `b`, `c`... |

A marker writes its letter once, in the record that creates it (a delta packet); the owner and capture groups are rewritten at
each change. The keyframe walk of ti=12 stops at the component `i19` (`managed-navpoint-visual-states-component`, not ported):
no marker is read from a keyframe, and 11,530 keyframe records of markers are not walked on the parc (width not proven; the
control does not need them, a change reads in the deltas).

The walk of the frames returns every set group with its slot and generation, the packet's clock, the group's index, name,
state and team (`grammar.MarqueursLus`); the facts carry them (section 1, file schema 32) under the zones guard. The document
publishes them as `zoneMarkers[]`, one entry per marker that carries a capture group or a letter: its `letter` (0 = A) when it
has one, and its `states[]`, one state per frame where what the marker shows changes (`t`, `owner`, `capturing`, `contested`;
`null` = no team). A marker is **not tied to a zone**: the film writes no identifier of the link (the marker's property
references are empty). The only link is a concordance: a marker changes owner at the instants the zone it designates does.

**Control of the letter rank.** `zoneStates[].letterRank` stays the published value; it is *checked* against the letters of the
markers. The control (`replay/zone_lettres_controle.go`) takes, per film, the single clock shift between the markers and the
zones (the mode of the gaps between a marker's owner changes and a zone's, same team, in 1.5 s bins, ties broken by the
smallest absolute gap), ties a marker to a zone only when that zone is its single best score (strictly above all others and
non-zero) and no other marker has the same best zone, and counts. `coverage.zones` gains `lettersRead` (distinct letters the
markers carry), `lettersAgreed` (markers tied to a zone whose published rank is their letter), `lettersUnmatched` (markers
with a letter and no unambiguous tie) and `markers` (markers published). The control never changes a value: a disagreement
shows in the counts.

On the 24 Strongholds films measured for v1.7.0 (23 maps): `lettersRead` 3, `lettersAgreed` 3, `lettersUnmatched` 0, that is 72
letters of 72 equal to the published rank (231 of 231 on the 77 films of the 2026-11-22 measure, same rule). Films without
zones (flag, slayer): no counter, the document is byte-identical to v1.6.1. King of the Hill: markers published, letters 0.


**Status.** Read: record type, id, mask, and the components with a ported reader, in NEW and DELTA records. Recovered: the
archetype of a slot with no NEW in view, from the bindings above; records anchored by header patterns where a body cannot be
read: biped records, world-object tracks and creations (bit passes after the walk), scoreboard records, and kills of a view A that
did not close. Not read: a component with no reader (the traversal stops at its start with zero bits consumed and the rest of the
view is an opaque tail); the 32 bits of a DEL; the creation records of entities born between two keyframes (bound by anticipation
instead). An entity present at the start of a chunk but absent from its keyframe table, and designated by an update before any
NEW, is a measured gap.

*Sources: `internal/grammar/frame_records.go`, `canal_des_proprietes_gerees_trames.go`, `unit_control.go`, `unit_control_scan.go`, `entete.go`, `traverse.go`, `ecrivain_invariants.go`, `world.go`, `frame_infer.go`,
`canal_des_horloges.go`, `capture.go`, `default_state_arch.go`, `doc.go`, `testdata/ecs_table.tsv`, `testdata/ecs_table.README.md`; libfilmshell `payload.rs`, `events.rs`.*

## 6. Positions

Positions are quantised: a gate, an optional region index and three quantised axes.

```
position   gate:1    0 -> region index: indexW bits (a row of the map's region table)
                     1 -> default row (bounds +/-20000 on each axis), index = -1
           x: w_x bits   y: w_y bits   z: w_z bits          (widths from the row for (region, level))
value      min + step * (q + 0.5),    step = (max - min) / 2^w            per axis
```

**Region.** A map is divided into compression regions, one per structure BSP of its level, each with a world bounding box. The
film carries only quantum indices; the boxes come from the map's data in the game files. The decoder reads them from a JSON
catalogue supplied by the caller and refuses a map with no entry rather than read it with another map's widths (the catalogue
used by the module's tests lists 101 maps and 196 regions). `indexW` is 1 when the map declares one region, otherwise
`ceilLog2` of the raw region count. The index selects the row, so an axis's width is that of the row the stream designates, not
that of the region the match is played in.

**Precision level.** The level only chooses a row. It is an immediate at each reader's call site, never a value of the stream or
the registry: 16 for the position components of bipeds, objects, flocks and vehicles, 15 for a projectile-detonation message, 12
for a projectile-impact message.

**Width law**, from the game's map-load routine (`FUN_140be9a14` calling `FUN_140be9b88`):

```
step(L) = 2^(16-L) / 120   for L <= 16        step(L) = (1/120) / 2^(L-16)   for L > 16     (1/120: constant of the executable)
w(axis) = min( 26, ceilLog2( min( ceil( extent / (2 * step(L)) ), 2^22 ) ) )                  w = 26 on all axes if step(L) < 1e-4
```

At level 16 the default row (extent 40,000) gives 22 bits per axis; the test catalogue gives 11 to 20. The law matches the 79 maps
of an earlier catalogue to the bit.

**Other forms.** When the game's full-precision guard is true (`FUN_14076f91c`, the scope of a keyframe entry's full-state read),
a position is 96 raw bits (three floats). The object position component (world-object component 0) reads a precision bit first;
if it is 1, three axes over +/-100 (14 bits each at level 16) follow with no gate or index. When the index designates a region with
no row in the map's table, the game reads zero bits per axis, raises no error and does not fall back to the played region; the
decoder does the same and counts it (`IndexSansLigne`). libfilmshell reads such a box with the played region's widths.

**Status.** Read: gate, index, axes, width law, each call site's level. Recovered: nothing by search. Not read: a handful of call
sites keep an older reader because reading them as the game does lowered closure on the witness films; the source counts eleven,
each a dated exception in `lecteur_position_exceptions.go` (the precision-bit-set branch of the world-object and biped absolute
positions, a few tactical-map components, the crew order, two vectors of the unit actor state). A catalogue entry with no
per-index table reads only the played region's index, and the reading stops after any other index.

*Sources: `internal/grammar/lecteur_position.go`, `lecteur_position_exceptions.go`, `components_position_monde.go`, `quantize.go`,
`testdata/map_quant_bounds.json`; `internal/profile/loi_largeurs.go`, `map_bounds.go`.*

## 7. The keyframe (type 2) and the datum block (type 1)

At the head of each replay chunk the game writes what a player needs to seek to it: a datum block (type 1), then the keyframe
(type 2). A *datum* is the game's name for one entry of its entity table.

**Type 1.** 343,019 bytes on the reference films (27 of 27 chunks of one film, 5 of 5 of another). Its grammar is the writer's
(`FUN_1429883ec`) and its size closes by arithmetic:

```
for slot in 0 .. 8190 (8,191 slots):  flags:6  generation:8  generation counter:32  view mask:33    = 79 bits
for slot in 0 .. 8190:                component presence bitmap: 256 bits
5 x R(32)                             tail            total 8,191 x 335 + 160 = 2,744,145 bits -> 343,019 bytes + 7 padding bits
```

On the witness films the flags are `0x5` (live), `0x0` with a generation (freed) or `0x0` without (never allocated), and the counter
is always the generation plus 1 (measured on 221,157 entries of one film). The bitmap is the presence mask of the archetype the
keyframe gives the slot, and is constant per archetype. 8,191 (`0x1fff`) is the table size on the two witness films; the reader
derives it from the block's size.

**Type 2.** The game's reader (`FUN_142e2bfd0`) reads the whole entity table: a first bit (the configuration bit, when the format
version is above 7), then one entry per slot, in slot order 0 to `0x1ffe`, empty slots included, with no index or count:

```
entry header, 108 bits:  id:32  type:32  handle:32  flags:4  byte:8
  id      generation in the two high bits, slot below       type    0xffffffff = empty slot: nothing follows the header
  handle  0xffffffff = none
if type is set:  n:32 [creation state of the type, if n > 0] [R(32) control word, with the corruption flag]
                 m:32 [state: each component of the archetype in registry order, no mask, no length]
```

`n` and `m` are the sizes of the game's structures, not lengths in the stream. An entry keeps its id and type after its entity is
deleted, until the slot is reused, so a delta carrying the old id still passes the game's guard. The flags are 3 on nearly every
entity (also 0 and 1); their meaning is not traced.

Creation and state carry no length, so reading the table as the game does would need every type's creation and state readers.
The decoder instead rebuilds the table by two mechanisms, the second a recovery:

1. *The record chain.* A header is accepted where its guards hold (generation non-zero, slot above the previous and below `0x2000`,
   archetype word below 50); its body is read by the full-state loop, and the record is proved when its components end exactly on
   the next accepted header. When the chain breaks, an anchor may be elected by a named fallback
   (`repli_ancre_d_image_cle_par_election`).
2. *The header search.* Entry headers are found at any bit by their invariants: slot below the table size, type below 64, the 17
   id bits above the slot zero, no high bit set in the byte, flags 0 (no handle, creation or state), 1 or 3 (`n` at most 256; 212 is
   the largest measured), slots strictly increasing. A first pass keeps generation-non-zero entries only, because generation 0 is
   also what the allocator writes on a slot's fourth allocation and admitting it everywhere lets bit coincidences in other entries'
   data in; a second keeps generation-0 entries only between two recognised entries. Against libfilmshell's table on five films it
   found 102,155 of 102,157 entries, none false. Its binding carries the full id and replaces a chain or NEW binding that disagrees.

An update whose slot neither mechanism binds, and that no NEW named, is bound by **anticipation**: the reader consults the table
built from the keyframes of all chunks and takes the first later declaration of that (slot, generation). On one dense film 74.7 %
of the rejected slots were declared by the next chunk's keyframe. The creation record is still not read. libfilmshell also finds
each live entry by its header (the index climbs and fixed bits rule out chance).

**Status.** Read: the type-1 grammar and its arithmetic (an exported reader used by measurement tools, not by the production walk);
the 108-bit header; the record chain with the entry bodies of ported archetypes, by the full-state loop. Recovered (each binding
is marked with its provenance and counted): elected anchors, the header search (`DatumBindings`, `DatumAmbiguous`), anticipation,
and an archetype inferred from the records that follow. Not read: creation and state of entries found only by the header search;
the flags; entry bodies past the first component without a ported reader.

*Sources: `internal/grammar/type1_datums.go`, `keyframe_entrees.go`, `keyframe_datums.go`, `keyframe_world.go`,
`keyframe_fullstate_loop.go`, `keyframe_liaison.go`, `keyframe_anticipe.go`, `lecture/record.go`; libfilmshell `snapshot.rs`.*

## 8. The highlights chunk

The last chunk (manifest type 3) is the Theater timeline: kills, deaths, medals and mode events, each with a time in milliseconds.
This decoder does not cut it into packets. It scans a bit-packed sequence of event records that begin at any bit offset, so a scan
aligned on bytes misses most of them (XUIDs spread uniformly over the eight alignments). The layout follows the SPNKr project's
Python reader, as libfilmshell's does.

```
event record, anchored on its XUID:   64 bits XUID (little-endian, in 2e15 .. 3e15) | 0x2d or 0x25 | 0xc0 | ...
event block: the 60 bytes that immediately precede the end marker 00 00 2e e0
```

The decoder tries every bit position for `0xc0` preceded by `0x2d` or `0x25` and a plausible XUID, searches the next 20,000 bits
for the end marker, reads the 60 bytes before it, and keeps the closest XUID when several claim one marker. The block decodes by
the film's major version. For versions up to 38 and from 41: gamertag UTF-16LE `[0:32]`, padding, type hint `[47]`, time in ms
(u32 big-endian) `[48:52]`, padding, is-medal `[55]`, padding, medal type `[59]`. For versions 39 and 40 the gamertag is at
`[12:44]` and `[0:12]` is padding; the rest is as above.

The type is a medal when is-medal is 1 and the hint is a medal sorting weight (50, 51, 52, 100, 101, 150, 200, 205, 210, 220, 225,
230, 235, 240, 245, 250); otherwise 10 is a mode event, 20 a death, 50 a kill; any other hint is ignored. libfilmshell reads the
same records and layout, counts an unknown hint as a kill, reads the player's team at byte 38, and expects the end marker at a
fixed 15,406 bits from the XUID where this decoder searches. It also reports that the chunk starts with a packet of type 9; whether
a 16-byte packet header precedes the events here, and whether the scan crosses it without effect, is unverified.

**Clock and medals.** An event time counts from the film's first packet: the zero of the highlights clock sits within a tick (16.7 ms) of it. On the 11 films libfilmshell reads, its zero, placed by pairing each death record with its kill event, falls between -11.3 and +2.4 ms of the first packet. A medal is identified by its two bytes: the medal type byte `[59]` is the game's medal index (unique among the 157 of the game's table), the hint byte `[47]` its sorting weight; per player and per medal, this decoder and libfilmshell count the same on those 11 films (351 keys, names included). The replay document places a medal on its frame by `(ms - originMs) / frameIntervalMs`, with no death-feed offset. The document also declares a `medalLabels` table (name, description, image and rarity per medal, keyed by the medal's English name): like `vehicleLabels` it is a layer the host fills when it serves the document, never written by the decoder.

**Status.** Read: the event block, by major version. Recovered: every record, by bit scan and marker search. Not read: the team
byte, the chunk's packet structure, records with an unknown hint.

*Sources: `internal/grammar/highlight_events.go`; libfilmshell `highlights.rs`, `chunk.rs`.*

## 9. Closure by build, and what is open

**Closure by build.** The share of delta packets the reading closes (section 4), measured on 2026-11-12 on 38 films, each with its
map in the catalogue:

| Build | HI_1_13_0 | HI_1_12_0 | HI_1_11_0 | HI_1_10_0 | HI_1_9_0 | HI_1_8_0 |
|---|---|---|---|---|---|---|
| Closed packets | 99.85 % | 99.95 % | 99.85 % | 96.56 % | 98.81 % | 73.43 % |

Closure says whether packet widths are right, not whether every field is decoded to a fact: a closed packet may hold components
skipped by width. The profile holds values read from the executable only for `HI_1_12_0` and `HI_1_13_0`; for the other builds
they are measured on witness films. Fallbacks and recoveries still fire on films of every build. The fallback registry
(`internal/facts/fallback/`) holds about 130 entries across all layers (128 declarations at the time of writing); each fallback
that fired is counted in the replay document.

**View A payloads opened build by build.** Four short payloads of view A are read only on the builds where their closure at the bit is proven (at least five occurrences, all in a frame that closes): genre 13 (`motor_system_interruption`) on `HI_1_10_0` and `HI_1_11_0` (an action key above 99, which the game does not have, stops the view); genre 27 (`controlToggleResponse`) on `HI_1_10_0`, `HI_1_11_0` and `HI_1_13_0`; genre 93 (`activate_spartan_ability`, the inhibited payload only: no film shows another form) on `HI_1_10_0`, `HI_1_11_0`, `HI_1_12_0` and `HI_1_13_0`; genre 117 (`EquipmentTranslocatorTeleportEffects`) on `HI_1_10_0`, `HI_1_11_0` (since v1.7.0: charge closed, the 37 frames of 12 films that stopped on it all close at the bit and no frame of those films stays stopped), `HI_1_12_0` and `HI_1_13_0`. On any other build, and for a genre not open on its build, the first message of the genre stops the frame (`stoppedFrames`) and the messages after it are lost. The payloads of genres 12 (`biped_melee_clang`), 14 (`PlayEffectOnObject`) and 106 (`ObjectCollisionDamage`), whose layout is measured, are read on `HI_1_11_0` to `HI_1_13_0` and, since the shots of the older builds are read without their hit kind, on `HI_1_10_0` (89 messages), `HI_1_9_0` (14) and `HI_1_8_0` (29), every one in a frame that closes at the bit. Genre 27 on `HI_1_12_0` stays shut (three frames over 145 films, under the rule of five). On `HI_1_8_0`, genre 117 closes on 34 messages of 35 and genre 27 on 56 of 85: both stay shut. Genre 30 (`biped_equipment_activation`) stays shut on every build: with the hit kind rule above, no message of this genre is left on the 94 films of `HI_1_8_0` to `HI_1_13_0` measured with their map, so its payload has no film to be proven on (the messages counted earlier on `HI_1_9_0` and `HI_1_10_0` came from misread shots). The widths of genres 13, 27 and 117 are those of libfilmshell (Den, MIT), the witness of the reading.


**Open questions**, as the code leaves them:
- the width of the entity id's low part is presumed 13 on every film (section 5); the meaning of the `u32` after each registry
  name, of the two packet-header bytes, of the keyframe flags and of the 32 bits of a DEL record;
- the frame configuration carries an off-by-default hypothesis of a 32-bit prefix per record, gated by the same game predicate
  as the corruption flag; that flag being 0 on every measured film, the hypothesis cannot be tested on them;
- the view C short form (the game derives two field widths from the engine type) is kept and arbitrated by closure, not read per film;
- the payload widths of three view A genres (12, 14, 106) were measured against an independent decoder, not read in the executable.

## 10. Where this decoder and libfilmshell differ

| Subject | This decoder | libfilmshell |
|---|---|---|
| Packet walk | stops at the first incoherent header | refuses a chunk whose walk does not end on its last byte, then splits on a byte marker |
| Closure | the last 0 to 7 bits must be zero | fewer than 8 bits left |
| View C kind 3 | zero bits read, loop continues | stops |
| Region index with no row | zero bits per axis, counted | the played region's widths |
| Highlights | unknown hint ignored; end marker searched | unknown hint counted as a kill; end marker at a fixed distance |
| Registry first `u32` | the film major version | a header count (41), not the number of blocks |
| Game variant | engine type, playback flags, match information by path | the same message; the two agree on every compared field of the films both read (`NOTICE.md`); the respawn delay, the two penalties, the friendly-fire flag and the time limit agree on 1,345 films of 1,345 |
| Match clock | every read of the clock component, 1 per second | a change of limit or state only |
