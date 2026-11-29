# Changelog

Versions are tagged `vX.Y.Z`; the exported API follows semantic versioning. This file starts at
v1.3.0; earlier versions are described by their tags and commit messages.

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
