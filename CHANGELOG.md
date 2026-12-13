# Changelog

Versions are tagged `vX.Y.Z`; the exported API follows semantic versioning. This file starts at
v1.3.0; earlier versions are described by their tags and commit messages.

## v1.5.2

Patch: two hostile or damaged inputs now return an error instead of crashing the process. One exported name added
(`himodule.ErrTruncated`, `mapvar.MaxDepth`); no existing signature changes and valid input decodes as before.

### Fixed

- **`himodule`: a truncated module is refused.** `Open` checked nothing of the header counts, so a `.module` that
  announces more entries, blocks or resources than the file holds (a copy cut short, a game update in progress)
  panicked with a slice out of range. `Open` now returns an error wrapping the new `ErrTruncated`. `Extract` also
  refuses a block range or a table entry outside the module, and negative sizes, with an error.
- **`mapvar`: a too deeply nested `map.mvar` is refused.** `readValue` and `readStruct` recursed without a limit: a 4 MB
  document with a million structs inside one another ended in `fatal error: stack overflow`, which no `recover` can
  catch. Nesting deeper than `MaxDepth` (64 levels; the real variants measured reach 15) now returns an error wrapping
  `ErrCompteHorsBornes`.

## v1.5.1

Patch: one entry added to a data table, no change to the exported API.

### Changed output

- **`mapvar`: a gate named in the plural is a closer.** `Object.Closer` and `Variant.ClosersIn` now recognise the
  object type `2019687498` ("Gates Commercial District B MP") as a gate; it was ignored because the rule only matched
  the singular "Gate". The rule reads "Gate" or "Gates", like "Door" or "Doors". No other type changes.

## v1.5.0

Addition to the exported API only. No change in the output of the existing packages.

### Added

- `hiweapon`: `ReadBarrels` reads the barrels of a `weap` tag (rate of fire, shots per pull, rounds and projectiles per
  shot, fire recovery, error angle, projectile), with the typed errors `ErrNotATag`, `ErrLayout` and
  `ErrUnexpectedGroup`. Field offsets measured by llampwall (hindsight / infinite-theater-3d project). Replayed on the
  194 `weap` tags of the local installation by a `gamefiles` test.

## v1.4.0

Additions to the exported API only: no symbol is removed or renamed, `Object.Flags` keeps its
type and value, no signature changes.

### Changed output

- **`mapvar`: more label hashes resolve to a name.** `LabelName`, `Objective.Labels`,
  `Objective.Unresolved` and `Variant.UnresolvedLabels` now name 18 more hashes (`bastion_zone`,
  `bastion_plate`, `assault_site`, and
  `btb`, `firefight`, `ctf_multi`, `totalcontrol`, `strongholds`, `slayer`, `oddball`, `ctf_neutral`,
  `landgrab`, `extraction`, `minigame`, `forge`, `tutorial` filters). A hash that was listed as unresolved is now listed
  with the names. Roles are unchanged: on the 94 Forge variants of the LevelUp catalogue, the
  objectives (role, position, shape, object index) are identical before and after; only the name
  lists and the unresolved counts change. The King of the Hill filter (2133978317) stays unnamed, and so do three plate-like hashes with no
  written source: -941529218 (24 maps), -1246645531 (53 maps) and 732028173 (18 maps), seen on the
  point markers that accompany Land Grab, Strongholds and Firefight zones. They stay in the unresolved list.

### Added

- `mapvar`: `ObjectType` (the game's object type, field #7, named: `ObjectTypeSpawnPoint`,
  `ObjectTypeKillVolume`, ...) and `Object.Type()`, next to `Object.Flags`, which stays.
- `mapvar`: the mode appearance rule, `Object.SpawnsIn(mode)`, `Variant.ObjectsIn(mode)` and
  `Object.ModeFilters()`: an object exists in a mode when it does not carry `<mode>_exclude` and,
  once it carries any `*_include` label, when it carries `<mode>_include`.
- `mapvar`: the closers (player, universal and team blockers, doors, gates, barriers) by Forge type:
  `CloserKind`, `Closer`, `Object.Closer()` and `Variant.ClosersIn(mode)`.
- Tests on synthetic objects (no game byte), including a pinned list of the new label hashes.

### Credits

Label names `bastion_zone`, `bastion_plate` and `assault_site`, the object-type names and the Forge
object names behind the closers table come from libfilmshell (OpenSpartan, Den, MIT). The appearance
rule is the one of Cartographer (OpenSpartan, Den, MIT, `limits.rs`).

## v1.3.0

Additions to the exported API only: no symbol is removed, no signature changes, no existing field
changes meaning. Struct fields are added at the end of their struct.

### Changed output

- **`himodule`: the `_hd1` companion is read.** In v1.0.0 to v1.2.0 the companion was never opened
  on any archive: its base was searched among four candidates (0, `hd1Delta`, size - `hd1Delta`,
  `hd1Delta` aligned to 4 KiB) and every negative base was discarded, while the right base is
  `-hd1Delta`. An entry whose `UseHd1` flag is set therefore always returned the error
  "entree en hd1 mais compagnon absent ou non calibre". From v1.3.0 `Extract` returns its bytes, and
  `ResourceBlob` of a tag with a resource in the companion (bitmaps: their larger mip levels)
  returns the concatenation instead of an error. For the bitmaps concerned the blob is larger.
  Measured on the local installation: 38 companions, 6,962 entries, all inside their file, the first
  at offset 0, the last ending at the end of the file; sampled entries decompress to their declared
  size. Nothing else changes: on the three archives of the fingerprint harness of
  `halo-infinite-map-images` (`academy_weapon_drills`, `fo05_desert`, `chasm`), every entry and
  every resource blob is byte-identical except the 25 `UseHd1` entries and the 25 blobs that
  contain one. That harness hashes the error text of an unreadable entry, so its frozen values
  change for the archives whose first entries or first 32 blobs include one (two of the three).
- **`himodule`: the companion is no longer mapped in memory.** It is opened as a file and each
  entry reads its own compressed bytes (`ReadAt`); a companion can reach 5.4 GB. The archive itself
  is still mapped.
- **`himodule`: the companion is refused when one `UseHd1` entry lies outside it.** The `UseHd1`
  entries then return an error ("entree en hd1 mais compagnon absent ou refuse"; the text differs
  from v1.2.0's in its ending), and the rest of the archive stays readable. The previous
  calibration, which could succeed by chance and serve wrong bytes, is removed.
- `mapvar.Parse` fills new fields (below); the values of the existing fields are unchanged.

### Added

- `himodule`: `(*Module).Ressources(f)`, the entries that carry a tag's resources, without reading
  them (`ResourceBlob` keeps its output and its error texts); `File.HeaderSize`, `File.TagDataSize`
  and `File.ActualResourceSize` (the split of an entry's decompressed bytes); `File.Donnees(octets)`,
  the resource part of the bytes `Extract` returned.
- `mapvar`: `Object.Scale` (per-axis scale, `#8/23[0]/0`), `Object.ModeForge` and the constant
  `ModeForgeTelescopique`, `Object.RepresentationID`, `Object.StyleID`; `Variant.Styles`
  (`StyleLayer`), `Variant.StyleGrimes` (`StyleGrime`) and `Variant.Lighting` (`Lighting`,
  `SunDirection`, `SunColorOverrideOn`); `PadSpot.Forward` and `PadSpot.Up`; `Object.HasLabel` and
  the constant `LabelInfectionInclude`. `Variant.Styles` and `Variant.StyleGrimes` are never nil
  after `Parse`.
- Tests: synthetic archives for the companion rule and for `Ressources` (no game byte), synthetic
  trees for the new `mapvar` reads, and `TestCompagnonsHd1Installation` (tag `gamefiles`) which
  replays the companion rule on a local installation.

### Not taken

- The error messages translated to English in the source copy: messages keep their language.

### Credits

The `mapvar` and `himodule` additions and the companion rule come from the modified copy of this
module kept by llampwall (installation-08), AGPL-3.0. The rule is also the one infinite-rs
(Surasia) applies to modules above version 52.
