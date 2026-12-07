# github.com/JGtm/halo-infinite-files-reader

Readers for the files of a local Halo Infinite installation: the `.module` archives, the Kraken
block decoder they need, the Forge map variants (`.mvar`) and the navigation meshes.

## Status

Used in production by LevelUp since October 2026. From v1.0.0 the exported API follows semantic
versioning (a breaking change means a new major version). Published as a Go module in its own
repository; versions are tagged `vX.Y.Z`.

## What it is

- `himodule`: opens a `.module` archive (header `mohd`, version 53) memory-mapped, lists its
  entries by tag group (`Files`), returns a tag's decompressed bytes (`Extract`) and its resource
  blob (`ResourceBlob`); follows the `_hd1` companion file. `Ressources` lists the entries that
  carry a tag's resources without reading them, and `File.Donnees` keeps the resource part of
  the bytes `Extract` returns (the header, tag data and resource sizes are fields of `File`).
- `ooz`: `Decompress`, the Oodle-compatible decoder for Kraken, Mermaid, Selkie and Leviathan
  blocks, vendored from the clean-room `ooz` project (C++ through cgo).
- `mapvar`: `Parse` decodes a Forge map variant (`.mvar`) into placed objects, positions, team
  indexes, label hashes and shapes, plus (v1.3.0) each object's scale, Forge mode, representation
  and style, the variant's Forge styles and grime (`Styles`, `StyleGrimes`) and its sun and
  lighting options (`Lighting`); `PadSpot` carries the axes of its representative object and
  `Object.HasLabel` tests a label by name; `DecodeRoot` reads the underlying Bond CompactBinary v2
  container; `NewVolume` gives a `Contains` test for an object's shape. Unreleased additions: the game's object
  type by name (`ObjectType`, `Object.Type`), the mode appearance rule (`Object.SpawnsIn`,
  `Variant.ObjectsIn`) and the closers by Forge type (`Object.Closer`, `Variant.ClosersIn`).
- `hinavmesh`: `Decode` turns the `navmesh.blob` that ships with a Forge map, and `DecodeNatif` the mesh resource of a native map module, into a polygon mesh
  in world coordinates. Pure Go.
- `hiweapon`: `ReadBarrels` reads the barrels of a `weap` tag (the bytes `himodule` extracts): per barrel the rate of
  fire and its bounds, shots per trigger pull, rounds and projectiles per shot, fire recovery time, error angle and
  the `proj` tag fired. A weapon without a barrel (Gravity Hammer, Energy Sword) answers an empty list; a layout
  that is not the measured one is a typed error (`ErrNotATag`, `ErrLayout`, `ErrUnexpectedGroup`), never a guessed
  value. The field offsets were measured by llampwall (see `NOTICE.md`). Pure Go.

### The `_hd1` companion

Next to a `.module`, the game installs a `.module_hd1` file: the highest mip levels of the bitmaps,
up to 5.4 GB. It has no header; it continues the archive's data section. An entry whose `UseHd1`
flag is set lives at `data_offset - hd1Delta` in that file (`hd1Delta` is at +0x38 of the archive
header). The reader opens the companion only when every `UseHd1` entry fits in it, and reads one
entry's compressed bytes at a time instead of mapping the whole file. Without the companion, or
when it is refused, the `UseHd1` entries return an error and the rest of the archive stays
readable. Versions 1.0 to 1.2 searched four candidate bases and rejected every negative one, so
the right base was never a candidate and no `UseHd1` entry could be read; see `CHANGELOG.md`.

### Native maps

Native maps ship no `navmesh.blob`; their navigation mesh is baked into the map's module
(`deploy/any/levels/multi/<map>/<map>-rtx-new.module`) as a resource without a tag group.
`(*himodule.Module).RessourcesNavmesh(ctx)` finds it by scanning the ungrouped entries of at
least 10 KB for the `ucsh` signature and the `hkaiNavMesh` class name (the link from the `pfnd` tag to its resource is
not decoded), and returns them largest first: the first is the map's main mesh, any further one
is a secondary mesh. The list is usable even when the returned `illisibles` count is above zero: it only
counts the candidates that could not be extracted (12 of the 31 maps have some; their bytes are missing from the module file); `err` is for fatal failures only. Then
`hinavmesh.DecodeNatif(resource)` turns the extracted bytes (a `ucsh` envelope followed by
contiguous Havok tag files) into the same `Maillage` that `Decode` gives for a Forge map. It
refuses a resource without the `ucsh` signature (`ErrSignatureNative`), without a tag file
(`ErrSansRegion`), without a mesh (`ErrSansMaillage`) or with several (`ErrMaillagesMultiples`).
Measured on the 31 modules of `any/levels/multi`: 29 carry a mesh; `sgh_interlock` and
`academy_tutorial` do not. See `himodule/example_navmesh_test.go`.

### Connected components

A mesh can hold polygons that are not part of the playable area: a Forge `navmesh.blob` includes slabs of the Forge canvas detached from the arena (on Isolation, a wide strip at the bottom), and native meshes sometimes have secondary islands or detached faces. `hinavmesh.Composantes(mesh)` groups faces that share at least one vertex and returns every group, largest ground area first (shoelace formula on the XY contour; ties go to the group holding the lowest face index). Each `Composante` carries a per-face `Garde` mask, its face count, its area and its XY/Z extent. Which groups form the arena is left to the caller: the largest group is not always the arena (on several Forge maps it is the canvas floor), so the choice needs objective anchors and the rendered material, which this package does not know. `hinavmesh.ComposantePrincipale(mesh)` is the shortcut for the largest group, with `Autres` / `AireAutres` counting the others; an arena made of two islands joined by a bridge missing from the mesh would lose its second island, which shows up there rather than silently. `(*Maillage).TrianglesDe(garde)` fans only the kept faces into triangles, ready for rasterisation. Measured: Isolation has 17 groups (largest 1427 m2, 772.6 m2 in the others), Bazaar has 17 (largest 980.7 m2, 52.9 m2 in the others).

## What it is not

- No map catalogue: nothing here knows which module, identifier or name belongs to which map.
- No installation discovery: you pass file paths to `himodule.Open`. (The sibling `github.com/JGtm/halo-infinite-map-images`
  has a `DeployRoot` helper if you want one.)
- Not a generic tag decoder: `himodule` hands you raw tag bytes; only the `.mvar` container and
  the navmesh are interpreted here, as far as they were measured.
- No installation file: the module ships code and small test fixtures, not the game's
  archives. You supply the installation. The fixtures are three Forge map variants and two
  navigation meshes, public files of the Halo UGC service, game content kept for the tests only; `NOTICE.md`
  says where each comes from and what rights it carries.

## Install

```
go get github.com/JGtm/halo-infinite-files-reader@v1.3.0
```

Works from any Go module; no `replace` directive is needed.

## Example

From `himodule/example_test.go`, compiled by `go vet` (it does not run without the game):

```go
path := filepath.Join("deploy", "pc", "levels", "multi", "ridgeline", "ridgeline-rtx-new.module")

m, err := himodule.Open(path)
if err != nil {
	log.Fatal(err)
}
defer m.Close()

for _, f := range m.Files("sbsp") { // "" lists every entry
	tag, err := m.Extract(f)
	if err != nil {
		log.Printf("tag %08x: %v", f.GlobalID, err)
		continue
	}
	fmt.Printf("%s %08x: %d bytes (%d compressed)\n", f.Group, f.GlobalID, len(tag), f.CompSize)
}
```

## Requirements

Go 1.26.11 (`go.mod`). `himodule` and `ooz` need cgo (`CGO_ENABLED=1`) and a C++ compiler
(developed with mingw-w64 g++; the build flags include `-msse4.1`). `mapvar`, `hinavmesh` and `hiweapon`
are pure Go. To use the module you need a local Halo Infinite installation; to build it you do
not.

## License

GPL-3.0-only, for the module as a whole. The vendored `ooz` decoder is GPLv3 (Powzix, see
[`ooz/NOTICE.md`](ooz/NOTICE.md)), so this module is a GPL chain: any binary that links `himodule`
or `ooz` must be distributed under GPL-3.0-compatible terms, and `ooz/NOTICE.md` recommends keeping
it to offline tooling. The upstream notice says "GPLv3", not "or later", hence GPL-3.0-only for the
whole module, including `mapvar` and `hinavmesh`, which do not import `ooz`. In the LevelUp monorepo,
the root `LICENSE` (AGPL-3.0) covers the other bricks and the application, not this module; the module
has no `LICENSE` file of its own here. This is a summary, not legal advice.

## Contributing

Issues and pull requests on this repository. From the module directory: `go vet ./... && go test ./...` (exploratory probes
sit behind the `research` build tag and are not run by default; tests that read a local Halo Infinite
installation sit behind the `gamefiles` tag, take the installation's `deploy` folder from the
`LEVELUP_HALO_DEPLOY` environment variable and skip without it. Run them one at a time:
`go test -tags gamefiles ./himodule -run '^TestCompagnonsHd1Installation$' -count=1`). The repository convention is French-language code
comments and many French identifiers, so expect them in the source. Design:
[ADR 0041](../../docs/adr/0041-go-modules-under-libs.md) (modules under `libs/`).

## Credits

- The v1.3.0 additions to `mapvar` and `himodule` (object scale, Forge mode, representation and
  style, Forge styles and grime, lighting, pad axes, `HasLabel`, `Ressources`, `File.Donnees`, the
  entry size fields) and the `_hd1` companion rule come from the modified copy of this module kept by
  llampwall (installation-08), AGPL-3.0, compatible with this module's GPL-3.0-only terms. The rule
  is the one infinite-rs (Surasia) uses for modules above version 52.
- The object-type names, the label names `bastion_zone`, `bastion_plate` and `assault_site`, the table of
  closers (Forge object names) and the mode appearance rule come from libfilmshell and Cartographer
  (OpenSpartan, Den, MIT).
- `ooz`: see [`ooz/NOTICE.md`](ooz/NOTICE.md).

## Not affiliated

Not affiliated with Microsoft, 343 Industries or Halo Studios; use it within the game's terms
of service, on files from your own installation.
