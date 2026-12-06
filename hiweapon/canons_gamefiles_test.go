//go:build gamefiles

package hiweapon_test

// canons_gamefiles_test.go — la lecture des canons rejouée sur tous les tags `weap` de l'installation
// locale de Halo Infinite, puis comparée à une table de référence. Lecture seule ; Skip propre si le
// jeu n'est pas installé.
//
//	LEVELUP_HALO_DEPLOY=<dossier deploy du jeu> HIWEAPON_REF_TSV=<table de référence> \
//	  go test -tags gamefiles ./hiweapon -run '^TestCanonsInstallation' -count=1 -v
//
// Racine du jeu : variable LEVELUP_HALO_DEPLOY (le dossier `deploy` de l'installation), comme pour les
// autres tests `gamefiles` du dépôt. La table de référence (HIWEAPON_REF_TSV) est un TSV d'une ligne
// par canon, colonnes tag, barrel, nbarrels, shots_min, shots_max, rps_min, rps_max, proj_per_shot,
// fire_recovery, error_min, error_max, projectile, status (`ok` ou `nobarrel`) ; les colonnes
// supplémentaires sont ignorées.

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/JGtm/halo-infinite-files-reader/himodule"
	"github.com/JGtm/halo-infinite-files-reader/hiweapon"
)

// weapTags rend les octets de chaque tag `weap` distinct des modules de l'installation (le jeu les répartit : globals, niveaux, menus).
func weapTags(t *testing.T) map[uint32][]byte {
	t.Helper()
	racine := os.Getenv("LEVELUP_HALO_DEPLOY")
	if racine == "" {
		t.Skip("LEVELUP_HALO_DEPLOY non posee : la definir sur le dossier `deploy` de Halo Infinite")
	}
	var modules []string
	_ = filepath.WalkDir(racine, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".module") {
			modules = append(modules, p)
		}
		return nil
	})
	if len(modules) == 0 {
		t.Skipf("aucun module sous %s", racine)
	}
	out := map[uint32][]byte{}
	for _, chemin := range modules {
		m, err := himodule.Open(chemin)
		if err != nil {
			t.Fatalf("ouvrir %s : %v", filepath.Base(chemin), err)
		}
		for _, f := range m.Files("weap") {
			if _, deja := out[f.GlobalID]; deja {
				continue
			}
			data, err := m.Extract(f)
			if err != nil {
				t.Fatalf("extraire weap %08x : %v", f.GlobalID, err)
			}
			out[f.GlobalID] = data
		}
		_ = m.Close()
	}
	return out
}

func TestCanonsInstallationRefTSV(t *testing.T) {
	tags := weapTags(t)
	chemin := os.Getenv("HIWEAPON_REF_TSV")
	if chemin == "" {
		t.Skip("HIWEAPON_REF_TSV non posee : la table de référence des canons")
	}
	ref := lireRef(t, chemin)
	t.Logf("%d tags weap lus dans le jeu, %d dans la table de référence", len(tags), len(ref))
	if len(tags) != len(ref) {
		t.Errorf("%d tags dans le jeu, %d dans la table", len(tags), len(ref))
	}
	for id := range ref {
		if _, ok := tags[id]; !ok {
			t.Errorf("weap %08x de la table absent des modules lus", id)
		}
	}
	ecarts := 0
	for id, data := range tags {
		want, ok := ref[id]
		if !ok {
			t.Errorf("weap %08x absent de la table", id)
			continue
		}
		got, err := hiweapon.ReadBarrels(data)
		if err != nil {
			t.Errorf("weap %08x : %v", id, err)
			continue
		}
		if len(got) != len(want) {
			t.Errorf("weap %08x : %d canon(s), table : %d", id, len(got), len(want))
			ecarts++
			continue
		}
		for i := range got {
			g := got[i]
			g.RoundsPerShot = 0 // la table de référence ne porte pas cette colonne
			if g != want[i] {
				t.Errorf("weap %08x canon %d : lu %+v, table %+v", id, i, got[i], want[i])
				ecarts++
			}
		}
	}
	t.Logf("écarts : %d", ecarts)
}

// lireRef charge la table : tag -> canons (liste vide pour `nobarrel`).
func lireRef(t *testing.T, chemin string) map[uint32][]hiweapon.Barrel {
	t.Helper()
	f, err := os.Open(chemin)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[uint32][]hiweapon.Barrel{}
	sc := bufio.NewScanner(f)
	sc.Scan() // en-tête
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if len(c) < 14 {
			t.Fatalf("ligne de %d colonnes : %q", len(c), sc.Text())
		}
		id64, err := strconv.ParseUint(c[0], 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		id := uint32(id64)
		if _, ok := out[id]; !ok {
			out[id] = nil
		}
		switch c[13] {
		case "nobarrel":
			continue
		case "ok":
		default:
			t.Fatalf("statut %q inattendu pour %s", c[13], c[0])
		}
		n := func(s string) int {
			v, e := strconv.Atoi(s)
			if e != nil {
				t.Fatal(e)
			}
			return v
		}
		fl := func(s string) float32 {
			v, e := strconv.ParseFloat(s, 32)
			if e != nil {
				t.Fatal(e)
			}
			return float32(v)
		}
		proj, err := strconv.ParseUint(c[12], 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		out[id] = append(out[id], hiweapon.Barrel{
			RoundsPerSecond:    [2]float32{fl(c[6]), fl(c[7])},
			ShotsPerFire:       [2]int{n(c[4]), n(c[5])},
			ProjectilesPerShot: n(c[8]),
			FireRecovery:       fl(c[9]),
			ErrorAngle:         [2]float32{fl(c[10]), fl(c[11])},
			Projectile:         uint32(proj),
		})
	}
	return out
}

// TestCanonsInstallationIntegres : contrôles sans fichier externe, rejoués dès que le jeu est installé.
func TestCanonsInstallationIntegres(t *testing.T) {
	tags := weapTags(t)
	if len(tags) != 194 {
		t.Errorf("%d tags weap lus, 194 attendus", len(tags))
	}
	cas := []struct {
		nom                 string
		tag                 uint32
		canons, tirs, projs int
		cadence             float32
	}{
		{"Fusil électrique", 0x1a22fee6, 1, 3, 1, 60},
		{"Calcineur", 0x2ac9c2ff, 2, 0, 6, 1.337},
		{"BR75", 0x2b1824d5, 1, 3, 1, 15},
		{"Marteau", 0x841ac5e5, 0, 0, 0, 0},
		{"Épée", 0x4ff3937e, 0, 0, 0, 0},
	}
	for _, c := range cas {
		data, ok := tags[c.tag]
		if !ok {
			t.Errorf("%s : weap %08x absent du jeu", c.nom, c.tag)
			continue
		}
		b, err := hiweapon.ReadBarrels(data)
		if err != nil {
			t.Errorf("%s : %v", c.nom, err)
			continue
		}
		if len(b) != c.canons {
			t.Errorf("%s : %d canon(s), %d attendu(s)", c.nom, len(b), c.canons)
			continue
		}
		for i, x := range b {
			if x.ShotsPerFire != [2]int{c.tirs, c.tirs} || x.ProjectilesPerShot != c.projs || x.RoundsPerSecond != [2]float32{c.cadence, c.cadence} {
				t.Errorf("%s canon %d : tirs %v, projectiles %d, cadence %v ; attendu %d, %d, %g", c.nom, i, x.ShotsPerFire, x.ProjectilesPerShot, x.RoundsPerSecond, c.tirs, c.projs, c.cadence)
			}
		}
	}
}
