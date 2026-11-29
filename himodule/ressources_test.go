package himodule

import (
	"bytes"
	"testing"
)

// TestRessourcesEtResourceBlob : Ressources rend les entrees porteuses sans les lire, et
// ResourceBlob en rend les octets concatenes. L'archive synthetique donne a l'entree 0 une
// ressource, l'entree 1 (celle du compagnon hd1) ; l'entree 1 n'en a aucune.
func TestRessourcesEtResourceBlob(t *testing.T) {
	m, files := ouvreModuleTest(t, compagnonTest())
	res, err := m.Ressources(files[0])
	if err != nil || len(res) != 1 || res[0].GlobalID != files[1].GlobalID || res[0].Index != 1 {
		t.Fatalf("Ressources(entree 0) = %+v, %v ; attendu l'entree 1", res, err)
	}
	if res, err := m.Ressources(files[1]); err != nil || len(res) != 0 {
		t.Fatalf("Ressources(entree 1) = %+v, %v ; attendu aucune", res, err)
	}
	blob, err := m.ResourceBlob(files[0])
	if err != nil || !bytes.Equal(blob, testHd1Payload) {
		t.Fatalf("ResourceBlob(entree 0) = %q, %v ; attendu %q", blob, err, testHd1Payload)
	}
}

// TestRessourcesCompagnonRefuse : l'erreur d'une ressource en hd1 sans compagnon sort de
// ResourceBlob avec le numero de la ressource et celui de son entree, comme avant Ressources ;
// Ressources, qui ne lit rien, reste muette.
func TestRessourcesCompagnonRefuse(t *testing.T) {
	m, files := ouvreModuleTest(t, nil)
	if _, err := m.Ressources(files[0]); err != nil {
		t.Fatalf("Ressources ne lit aucun octet : %v", err)
	}
	_, err := m.ResourceBlob(files[0])
	if err == nil || err.Error() != "himodule: ressource 0 (entree 1): himodule: entree en hd1 mais compagnon absent ou refuse" {
		t.Fatalf("ResourceBlob : %v", err)
	}
}

// TestEntreeTaillesEtDonnees : les trois tailles se lisent dans l'entree, et Donnees ne garde
// que ce qui suit l'en-tete et les donnees de tag.
func TestEntreeTaillesEtDonnees(t *testing.T) {
	_, files := ouvreModuleTest(t, compagnonTest())
	if f := files[0]; f.HeaderSize != 4 || f.TagDataSize != 2 || f.ActualResourceSize != 0 {
		t.Fatalf("tailles de l'entree 0 : %d, %d, %d", f.HeaderSize, f.TagDataSize, f.ActualResourceSize)
	}
	octets := []byte("HHHHDDpixels")
	if got := files[0].Donnees(octets); string(got) != "pixels" {
		t.Fatalf("Donnees = %q, attendu %q", got, "pixels")
	}
	// Une ressource brute (tailles a zero) rend tous ses octets ; des tailles qui depassent
	// les octets lus aussi, plutot qu'une tranche hors bornes.
	if got := files[1].Donnees(octets); !bytes.Equal(got, octets) {
		t.Fatalf("ressource brute : %q", got)
	}
	trop := File{HeaderSize: 100}
	if got := trop.Donnees(octets); !bytes.Equal(got, octets) {
		t.Fatalf("tailles trop grandes : %q", got)
	}
}
