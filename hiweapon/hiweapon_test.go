package hiweapon

import (
	"errors"
	"testing"
)

func TestReadBarrelsRefuseLesOctetsQuiNeSontPasUnTag(t *testing.T) {
	for name, b := range map[string][]byte{
		"vide":          nil,
		"trop court":    make([]byte, 16),
		"mauvais magic": append([]byte("abcd"), make([]byte, 0x60)...),
	} {
		if _, err := ReadBarrels(b); !errors.Is(err, ErrNotATag) {
			t.Errorf("%s : erreur %v, ErrNotATag attendue", name, err)
		}
	}
}

func TestRootShift(t *testing.T) {
	live := make([]int, len(rootBlockFields))
	for i, off := range rootBlockFields {
		live[i] = off + 24 // une racine qui a grandi de 24 octets en tête
	}
	got, err := rootShift(live)
	if err != nil || got != 24 {
		t.Fatalf("rootShift = %d, %v ; 24 attendu", got, err)
	}
	// Un espacement différent autour de `barrels` : refus typé, pas de valeur inventée.
	bad := append([]int(nil), live...)
	for i := range bad {
		if rootBlockFields[i] >= barrelsRefField {
			bad[i] += 4
		}
	}
	if _, err := rootShift(bad); !errors.Is(err, ErrLayout) {
		t.Fatalf("espacement déplacé : erreur %v, ErrLayout attendue", err)
	}
}

func TestBarrelCheck(t *testing.T) {
	ok := Barrel{RoundsPerSecond: [2]float32{10, 10}, ShotsPerFire: [2]int{1, 3}, RoundsPerShot: 1, ProjectilesPerShot: 1}
	if err := ok.check(); err != nil {
		t.Fatalf("canon plausible refusé : %v", err)
	}
	for name, b := range map[string]Barrel{
		"cadence négative": {RoundsPerSecond: [2]float32{-1, 1}},
		"bornes inversées": {ShotsPerFire: [2]int{3, 1}},
		"tirs énormes":     {ShotsPerFire: [2]int{0, 5000}},
		"projectiles":      {ProjectilesPerShot: -1},
	} {
		if err := b.check(); !errors.Is(err, ErrLayout) {
			t.Errorf("%s : erreur %v, ErrLayout attendue", name, err)
		}
	}
}
