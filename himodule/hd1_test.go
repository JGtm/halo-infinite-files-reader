package himodule

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Archive synthetique des tests du compagnon `.module_hd1` : deux entrees, l'une dans la section
// de donnees de l'archive (un blob brut), l'autre dans le compagnon (un bloc brut), avec les
// champs d'en-tete que lit le lecteur. Les blocs bruts evitent toute donnee Kraken : le test
// ne contient aucun octet du jeu.
const (
	testDelta     = 0x2000 // hd1Delta de l'archive synthetique
	testHd1Skip   = 0x20   // offset de l'entree hd1 dans le compagnon
	testDataStart = 0x1000 // debut de la section de donnees de l'archive
)

var (
	testMainPayload = []byte("archive payload!")                 // 16 octets
	testHd1Payload  = []byte("companion payload, 32 bytes long") // 32 octets
)

// ecritModuleTest ecrit l'archive synthetique sous dir et, si hd1 n'est pas nil, son
// compagnon ; il rend le chemin de l'archive.
func ecritModuleTest(t *testing.T, dir string, hd1 []byte) string {
	t.Helper()
	le := binary.LittleEndian
	buf := make([]byte, testDataStart+len(testMainPayload))
	copy(buf, "mohd")
	le.PutUint32(buf[4:], 53)
	le.PutUint32(buf[0x10:], 2)           // fileCount
	le.PutUint32(buf[0x2C:], 1)           // blockCount
	le.PutUint32(buf[offHdrResCount:], 1) // resourceCount : la seule ressource est l'entree 1
	le.PutUint64(buf[offHdrHd1Delta:], testDelta)
	le.PutUint64(buf[offHdrDataSize:], uint64(len(testMainPayload)))

	e0 := headerSize // dans l'archive : pas de bloc, un blob brut a l'offset 0 des donnees
	copy(buf[e0+offGroup:], "mtib")
	le.PutUint64(buf[e0+offDataOffset:], 0)
	le.PutUint32(buf[e0+offCompSize:], uint32(len(testMainPayload)))
	le.PutUint32(buf[e0+offUncompSize:], uint32(len(testMainPayload)))
	le.PutUint32(buf[e0+offGlobalID:], 0x11111111)
	le.PutUint32(buf[e0+offResourceIndex:], 0)
	le.PutUint32(buf[e0+offHeaderSize:], 4)  // en-tete de tag de 4 octets
	le.PutUint32(buf[e0+offTagDataSize:], 2) // puis 2 octets de donnees de tag

	e1 := headerSize + entryStride // dans le compagnon : un bloc brut
	copy(buf[e1+offGroup:], "mtib")
	le.PutUint16(buf[e1+offBlockCount:], 1)
	le.PutUint32(buf[e1+offFirstBlock:], 0)
	le.PutUint64(buf[e1+offDataOffset:], 1<<48|(testDelta+testHd1Skip))
	le.PutUint32(buf[e1+offCompSize:], uint32(len(testHd1Payload)))
	le.PutUint32(buf[e1+offUncompSize:], uint32(len(testHd1Payload)))
	le.PutUint32(buf[e1+offGlobalID:], 0x22222222)
	le.PutUint32(buf[e1+offResourceIndex:], 1)

	b := testDataStart - blockEntrySize // la table des blocs finit ou commence la section de donnees
	le.PutUint32(buf[b-4:], 1)          // table des ressources : la ressource 0 est portee par l'entree 1
	le.PutUint32(buf[b+4:], uint32(len(testHd1Payload)))
	le.PutUint32(buf[b+12:], uint32(len(testHd1Payload)))
	copy(buf[testDataStart:], testMainPayload)

	path := filepath.Join(dir, "synthetic.module")
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		t.Fatal(err)
	}
	if hd1 != nil {
		if err := os.WriteFile(path+"_hd1", hd1, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// compagnonTest est un compagnon qui tient l'entree hd1 a testHd1Skip et finit avec elle.
func compagnonTest() []byte {
	return append(bytes.Repeat([]byte{0xEE}, testHd1Skip), testHd1Payload...)
}

func ouvreModuleTest(t *testing.T, hd1 []byte) (*Module, []File) {
	t.Helper()
	m, err := Open(ecritModuleTest(t, t.TempDir(), hd1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	files := m.Files("")
	if len(files) != 2 || files[0].UseHd1() || !files[1].UseHd1() {
		t.Fatalf("entrees %+v : attendu une entree d'archive, puis une entree hd1", files)
	}
	return m, files
}

// TestHd1LitADataOffsetMoinsDelta : une entree hd1 se lit a `data_offset - hd1Delta` dans le
// compagnon, et l'entree de l'archive reste lue dans l'archive.
func TestHd1LitADataOffsetMoinsDelta(t *testing.T) {
	m, files := ouvreModuleTest(t, compagnonTest())
	got, err := m.Extract(files[1])
	if err != nil || !bytes.Equal(got, testHd1Payload) {
		t.Fatalf("entree hd1 : %q, %v ; attendu %q", got, err, testHd1Payload)
	}
	got, err = m.Extract(files[0])
	if err != nil || !bytes.Equal(got, testMainPayload) {
		t.Fatalf("entree d'archive : %q, %v ; attendu %q", got, err, testMainPayload)
	}
}

// TestHd1CompagnonRefuseOuAbsent : un compagnon absent, vide ou trop court rend une erreur
// nommant hd1 pour ses entrees, sans toucher aux entrees de l'archive.
func TestHd1CompagnonRefuseOuAbsent(t *testing.T) {
	for nom, hd1 := range map[string][]byte{
		"absent":  nil,
		"tronque": compagnonTest()[:testHd1Skip+len(testHd1Payload)-1],
		"vide":    {},
	} {
		t.Run(nom, func(t *testing.T) {
			m, files := ouvreModuleTest(t, hd1)
			if _, err := m.Extract(files[1]); err == nil || !strings.Contains(err.Error(), "hd1") {
				t.Fatalf("entree hd1 avec un compagnon %s : erreur %v, attendu une erreur hd1", nom, err)
			}
			if got, err := m.Extract(files[0]); err != nil || !bytes.Equal(got, testMainPayload) {
				t.Fatalf("entree d'archive : %q, %v", got, err)
			}
		})
	}
}

// TestHd1Base : la base vaut -hd1Delta quand chaque entree hd1 tient dans le compagnon, et le
// compagnon est refuse des qu'une seule entree en sort.
func TestHd1Base(t *testing.T) {
	entree := func(off int64, taille int) File { return File{DataOffset: off, CompSize: taille, Flags: 1} }
	cas := []struct {
		nom    string
		delta  uint64
		hd1Len int64
		ents   []File
		ok     bool
	}{
		{"premiere entree a l'offset 0, derniere a la fin", 0x1000, 0x30, []File{entree(0x1000, 0x10), entree(0x1010, 0x20)}, true},
		{"entree dans le fichier", 0x1000, 0x100, []File{entree(0x1040, 0x10)}, true},
		{"entree d'un octet apres la fin", 0x1000, 0x30, []File{entree(0x1000, 0x10), entree(0x1010, 0x21)}, false},
		{"entree avant le compagnon", 0x1000, 0x100, []File{entree(0xFFF, 0x10)}, false},
		{"pas de delta", 0, 0x100, []File{entree(0x10, 0x10)}, false},
		{"delta au-dela de 48 bits", 1 << 48, 0x100, []File{entree(0x10, 0x10)}, false},
		{"compagnon vide", 0x1000, 0, []File{entree(0x1000, 0)}, false},
	}
	for _, c := range cas {
		base, err := hd1Base(c.delta, c.hd1Len, c.ents)
		if c.ok && (err != nil || base != -int(c.delta)) {
			t.Errorf("%s : base %d, %v ; attendu %d", c.nom, base, err, -int(c.delta))
		}
		if !c.ok && err == nil {
			t.Errorf("%s : base %d acceptee, un refus etait attendu", c.nom, base)
		}
	}
}
