//go:build gamefiles

package himodule

// hd1_gamefiles_test.go — la règle de lecture du compagnon `.module_hd1` (base `-hd1Delta`) rejouée
// sur les compagnons de l'installation locale de Halo Infinite. Lecture seule ; Skip propre si le
// jeu n'est pas installé.
//
//	GOMAXPROCS=4 go test -tags gamefiles ./himodule -run '^TestCompagnonsHd1Installation$' -count=1 -v
//
// Racine du jeu : variable d'environnement LEVELUP_HALO_DEPLOY (le dossier `deploy` de
// l'installation), comme pour les autres tests `gamefiles` du dépôt.
//
// Ce que le test établit, pour CHAQUE compagnon trouvé sous la racine :
//  1. le compagnon est ouvert (aucun refus de la règle) ;
//  2. la première entrée hd1 est à l'offset 0 du compagnon (data_offset == hd1Delta), toutes les
//     entrées tiennent dans le fichier, et la dernière finit EXACTEMENT à la fin du fichier ;
//  3. le CONTENU est cohérent : trois entrées par compagnon (la première, la médiane, la
//     dernière) se décompressent à leur taille déclarée (le décodeur Kraken refuse un bloc qui
//     ne rend pas exactement cette taille, donc une base décalée échoue ici), et le blob de
//     ressources d'un bitmap qui en porte est la concaténation de ses entrées.
//
// Le test ne lit que les tables des archives et quelques entrées de moins de 32 Mo : il ne balaie
// aucun corpus.

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// plafondEntreeHd1 : les entrées plus grosses ne sont pas décompressées (le test reste court).
const plafondEntreeHd1 = 32 << 20

func TestCompagnonsHd1Installation(t *testing.T) {
	racine := os.Getenv("LEVELUP_HALO_DEPLOY")
	if racine == "" {
		t.Skip("LEVELUP_HALO_DEPLOY non posee : la definir sur le dossier `deploy` de Halo Infinite")
	}
	var compagnons []string
	err := filepath.WalkDir(racine, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(chemin, ".module_hd1") {
			compagnons = append(compagnons, chemin)
		}
		return nil
	})
	if err != nil {
		t.Skipf("Halo Infinite introuvable sous %s : %v", racine, err)
	}
	if len(compagnons) == 0 {
		t.Skipf("aucun compagnon .module_hd1 sous %s", racine)
	}
	sort.Strings(compagnons)

	var nEntrees, nDecompressees, nBlobs int
	for _, chemin := range compagnons {
		e, d, b := verifieCompagnon(t, chemin)
		nEntrees, nDecompressees, nBlobs = nEntrees+e, nDecompressees+d, nBlobs+b
	}
	t.Logf("%d compagnons, %d entrees hd1, %d decompressees, %d blobs de bitmaps verifies",
		len(compagnons), nEntrees, nDecompressees, nBlobs)
}

// verifieCompagnon rejoue la règle sur un compagnon et rend le nombre d'entrées hd1 de son
// archive, d'entrées décompressées et de blobs de ressources vérifiés.
func verifieCompagnon(t *testing.T, chemin string) (entrees, decompressees, blobs int) {
	t.Helper()
	nom := filepath.Base(chemin)
	archive := strings.TrimSuffix(chemin, "_hd1")
	if _, err := os.Stat(archive); err != nil {
		t.Errorf("%s : archive absente a cote du compagnon : %v", nom, err)
		return 0, 0, 0
	}
	m, err := Open(archive)
	if err != nil {
		t.Errorf("%s : ouverture de l'archive : %v", nom, err)
		return 0, 0, 0
	}
	defer m.Close()
	if m.hd1 == nil {
		t.Errorf("%s : compagnon non ouvert (la regle -hd1Delta l'a refuse)", nom)
		return 0, 0, 0
	}
	st, err := m.hd1.Stat()
	if err != nil {
		t.Errorf("%s : %v", nom, err)
		return 0, 0, 0
	}
	taille, delta := st.Size(), int64(u64(m.data, offHdrHd1Delta))
	ents := m.hd1Entries()
	if len(ents) == 0 {
		t.Errorf("%s : compagnon present, aucune entree hd1 dans l'archive", nom)
		return 0, 0, 0
	}

	// Étage 2 : la première entrée est à l'offset 0, toutes tiennent, la dernière finit à la fin.
	premier, fin := ents[0].DataOffset-delta, int64(0)
	for _, f := range ents {
		off := f.DataOffset - delta
		if off < premier {
			premier = off
		}
		if off < 0 || off+int64(f.CompSize) > taille {
			t.Errorf("%s : entree %d hors du compagnon (offset %d, %d octets, fichier de %d)",
				nom, f.Index, off, f.CompSize, taille)
		}
		if e := off + int64(f.CompSize); e > fin {
			fin = e
		}
	}
	if premier != 0 {
		t.Errorf("%s : premiere entree hd1 a l'offset %d du compagnon, attendu 0", nom, premier)
	}
	if fin != taille {
		t.Errorf("%s : derniere entree hd1 finit a l'octet %d, le fichier en fait %d", nom, fin, taille)
	}

	// Étage 3a : trois entrées se décompressent à leur taille déclarée.
	for _, f := range temoinsHd1(ents) {
		octets, err := m.Extract(f)
		if err != nil {
			t.Errorf("%s : entree %d : %v", nom, f.Index, err)
			continue
		}
		if len(octets) != f.UncompSize {
			t.Errorf("%s : entree %d : %d octets, %d declares", nom, f.Index, len(octets), f.UncompSize)
		}
		decompressees++
	}

	// Étage 3b : le blob de ressources d'un bitmap qui porte une entrée hd1 est la concaténation
	// de ses entrées (un seul bitmap par compagnon, le premier dont les ressources tiennent).
	for _, f := range m.Files("bitm") {
		res, err := m.Ressources(f)
		if err != nil || !contientHd1(res) || sommeTailles(res) > plafondEntreeHd1 {
			continue
		}
		blob, err := m.ResourceBlob(f)
		if err != nil {
			t.Errorf("%s : ResourceBlob du bitmap %08x : %v", nom, f.GlobalID, err)
		} else if len(blob) != sommeTailles(res) {
			t.Errorf("%s : ResourceBlob du bitmap %08x : %d octets, %d attendus", nom, f.GlobalID, len(blob), sommeTailles(res))
		}
		blobs++
		break
	}
	return len(ents), decompressees, blobs
}

// temoinsHd1 rend la première, la médiane et la dernière entrée hd1 (par offset) dont la taille
// décompressée reste sous le plafond.
func temoinsHd1(ents []File) []File {
	tries := append([]File(nil), ents...)
	sort.Slice(tries, func(i, j int) bool { return tries[i].DataOffset < tries[j].DataOffset })
	var out []File
	for _, i := range []int{0, len(tries) / 2, len(tries) - 1} {
		if tries[i].UncompSize <= plafondEntreeHd1 {
			out = append(out, tries[i])
		}
	}
	return out
}

func contientHd1(res []File) bool {
	for _, r := range res {
		if r.UseHd1() {
			return true
		}
	}
	return false
}

func sommeTailles(res []File) int {
	n := 0
	for _, r := range res {
		n += r.UncompSize
	}
	return n
}
