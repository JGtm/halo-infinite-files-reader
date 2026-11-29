package mapvar

import "testing"

// TestReadLighting : root[1][39] donne l'intensité du soleil, l'indice de sa surcharge de couleur
// et l'interrupteur de cette surcharge ; des options absentes donnent nil.
func TestReadLighting(t *testing.T) {
	v := func(fields map[uint16]Value) Value { return Value{Fields: fields} }
	root := v(map[uint16]Value{1: v(map[uint16]Value{39: v(map[uint16]Value{0: {Float: 25}, 1: {Int: 104}, 18: {Int: 1}})})})
	l := readLighting(root)
	if l == nil || l.SunIntensity == nil || *l.SunIntensity != 25 || l.SunColorIndex != 104 || l.SunColorSwitch != SunColorOverrideOn {
		t.Fatalf("éclairage %+v", l)
	}
	if readLighting(v(map[uint16]Value{1: v(map[uint16]Value{0: {Int: 3}})})) != nil {
		t.Fatal("éclairage lu sans options")
	}
	if l := readLighting(v(map[uint16]Value{1: v(map[uint16]Value{39: v(map[uint16]Value{5: {Float: 2}})})})); l == nil || l.SunIntensity != nil || l.SunDirection != nil {
		t.Fatalf("intensité ou direction absente lue : %+v", l)
	}
}

// TestReadSunDirection : root[1][39][2] est {0: lacet, 1: tangage}, un sous-champ omis valant 0.
// Les cas sont des valeurs rangées : Fortress {60, 30} ; Origin ne range que son tangage, 330.
func TestReadSunDirection(t *testing.T) {
	v := func(fields map[uint16]Value) Value { return Value{Fields: fields} }
	root := func(dir Value) Value {
		return v(map[uint16]Value{1: v(map[uint16]Value{39: v(map[uint16]Value{0: {Float: 2}, 2: dir})})})
	}
	for _, c := range []struct {
		name string
		dir  Value
		want SunDirection
	}{
		{"Fortress", v(map[uint16]Value{0: {Float: 60}, 1: {Float: 30}}), SunDirection{Yaw: 60, Pitch: 30}},
		{"Origin", v(map[uint16]Value{1: {Float: 330}}), SunDirection{Yaw: 0, Pitch: 330}},
	} {
		l := readLighting(root(c.dir))
		if l == nil || l.SunDirection == nil || *l.SunDirection != c.want {
			t.Fatalf("%s : %+v", c.name, l)
		}
	}
}

// TestLightingSurVariantesPubliques : Parse range l'éclairage dans Variant.Lighting. Les valeurs
// sont celles lues à la première lecture des variantes de testdata (fichiers publics du service
// UGC) : seule la première range une intensité, les deux autres ne rangent que leur direction.
func TestLightingSurVariantesPubliques(t *testing.T) {
	for _, c := range []struct {
		fichier   string
		intensite *float64
		direction SunDirection
	}{
		{"cliffhanger_map.mvar", ptr(1.100000023841858), SunDirection{Yaw: 81, Pitch: 23.5}},
		{"cliffhanger_ridgeline.mvar", nil, SunDirection{}},
		{"vagabond_fo08_wetland.mvar", nil, SunDirection{}},
	} {
		v, err := Parse(fixture(t, c.fichier))
		if err != nil {
			t.Fatalf("%s : %v", c.fichier, err)
		}
		l := v.Lighting
		if l == nil || l.SunDirection == nil || *l.SunDirection != c.direction ||
			(l.SunIntensity == nil) != (c.intensite == nil) || (c.intensite != nil && *l.SunIntensity != *c.intensite) {
			t.Errorf("%s : éclairage %+v", c.fichier, l)
		}
	}
}

func ptr(v float64) *float64 { return &v }
