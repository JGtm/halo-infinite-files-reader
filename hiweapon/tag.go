package hiweapon

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// En-tête d'un fichier-tag `ucsh` : les seuls champs lus, leurs positions et les pas des tables.
const (
	tagMagic       = 0x68736375 // « ucsh », little-endian
	tagHdrSize     = 0x50
	tagDepStride   = 0x18
	tagBlockStride = 0x10
	tagStructSize  = 0x20

	hdrDepCount    = 0x18
	hdrBlockCount  = 0x1c
	hdrStructCount = 0x20
	hdrHeaderSize  = 0x38

	// Table des structures : genre (0 racine, 1 champ-bloc), bloc cible, bloc parent, décalage du champ.
	structKind   = 0x10
	structTarget = 0x14
	structParent = 0x18
	structField  = 0x1c
	kindMain     = 0
	kindTagBlock = 1

	// Référence de tag (champ de 28 octets) : identifiant global à +8, groupe (FourCC) à +0x14.
	refIDOff    = 8
	refGroupOff = 0x14
)

// structEntry est une ligne de la table des structures du tag.
type structEntry struct {
	kind, target, parent, field int
}

// tagFile est un tag `ucsh` dont les tables de blocs et de structures sont indexées.
type tagFile struct {
	b          []byte
	headerSize int
	blockTab   int
	blocks     int
	structs    []structEntry
}

func le32(b []byte, o int) int { return int(int32(binary.LittleEndian.Uint32(b[o:]))) }

// openTag indexe les tables d'un tag ; ErrNotATag si l'en-tête ou les tables ne tiennent pas.
func openTag(b []byte) (*tagFile, error) {
	if len(b) < tagHdrSize || binary.LittleEndian.Uint32(b) != tagMagic {
		return nil, fmt.Errorf("%w: en-tête absent ou autre que ucsh", ErrNotATag)
	}
	deps, blocks, structs := le32(b, hdrDepCount), le32(b, hdrBlockCount), le32(b, hdrStructCount)
	if deps < 0 || blocks < 0 || structs < 0 {
		return nil, fmt.Errorf("%w: comptes négatifs", ErrNotATag)
	}
	t := &tagFile{b: b, headerSize: le32(b, hdrHeaderSize), blocks: blocks}
	t.blockTab = tagHdrSize + deps*tagDepStride
	structTab := t.blockTab + blocks*tagBlockStride
	if structTab+structs*tagStructSize > len(b) {
		return nil, fmt.Errorf("%w: tables hors du fichier", ErrNotATag)
	}
	t.structs = make([]structEntry, structs)
	for i := range t.structs {
		o := structTab + i*tagStructSize
		t.structs[i] = structEntry{
			kind:   int(binary.LittleEndian.Uint16(b[o+structKind:])),
			target: le32(b, o+structTarget),
			parent: le32(b, o+structParent),
			field:  le32(b, o+structField),
		}
	}
	return t, nil
}

// blockAbs rend la position absolue et la taille du bloc idx (abs < 0 : bloc inconnu ou hors fichier).
func (t *tagFile) blockAbs(idx int) (abs, size int) {
	o := t.blockTab + idx*tagBlockStride
	if idx < 0 || idx >= t.blocks || o+tagBlockStride > len(t.b) {
		return -1, 0
	}
	size = int(binary.LittleEndian.Uint32(t.b[o:]))
	abs = int(binary.LittleEndian.Uint64(t.b[o+8:]))
	if binary.LittleEndian.Uint16(t.b[o+6:]) != 0 {
		abs += t.headerSize
	}
	if abs < 0 || size < 0 || abs+size > len(t.b) {
		return -1, 0
	}
	return abs, size
}

// root rend le bloc de la structure principale.
func (t *tagFile) root() (int, error) {
	for _, s := range t.structs {
		if s.kind == kindMain {
			return s.target, nil
		}
	}
	return 0, fmt.Errorf("%w: structure principale absente", ErrNotATag)
}

// blockFields rend, triés et sans doublon, les décalages des champs-blocs du bloc parent.
func (t *tagFile) blockFields(parent int) []int {
	seen := map[int]bool{}
	var offs []int
	for _, s := range t.structs {
		if s.kind == kindTagBlock && s.parent == parent && !seen[s.field] {
			seen[s.field] = true
			offs = append(offs, s.field)
		}
	}
	sort.Ints(offs)
	return offs
}

// child rend le bloc que le champ-bloc de décalage field du bloc parent désigne (-1 : aucun).
func (t *tagFile) child(parent, field int) int {
	for _, s := range t.structs {
		if s.kind == kindTagBlock && s.parent == parent && s.field == field {
			return s.target
		}
	}
	return -1
}

// hasBlockField dit si la table nomme un champ-bloc à ce décalage, vide ou non (child rend -1 pour
// un bloc vide comme pour un champ absent).
func (t *tagFile) hasBlockField(parent, field int) bool {
	for _, s := range t.structs {
		if s.kind == kindTagBlock && s.parent == parent && s.field == field {
			return true
		}
	}
	return false
}

// refOfGroup lit l'identifiant de la référence à abs quand elle désigne un tag du groupe donné ;
// 0 pour une référence nulle ; ErrUnexpectedGroup pour un autre groupe.
func (t *tagFile) refOfGroup(abs int, group string) (uint32, error) {
	if abs < 0 || abs+refGroupOff+4 > len(t.b) {
		return 0, fmt.Errorf("%w: référence en %d hors du fichier", ErrLayout, abs)
	}
	id := binary.LittleEndian.Uint32(t.b[abs+refIDOff:])
	if id == 0 || id == 0xffffffff {
		return 0, nil
	}
	g := t.b[abs+refGroupOff : abs+refGroupOff+4]
	// Le FourCC est un mot little-endian : un groupe de quatre lettres distinctes se lit à l'envers.
	if string([]byte{g[3], g[2], g[1], g[0]}) != group && string(g) != group {
		return 0, fmt.Errorf("%w: la référence en %d désigne %q, %q attendu", ErrUnexpectedGroup, abs, g, group)
	}
	return id, nil
}
