package mapvar

import "testing"

// TestRepresentationPlacement : le hash de représentation se lit au chemin `#8/24[0]/1/0`,
// y compris négatif ou nul ; une liste vide ou une référence absente rendent nil.
func TestRepresentationPlacement(t *testing.T) {
	for _, tc := range []struct {
		name string
		bag  Value
		want *int32
	}{
		{name: "absente"},
		{name: "liste vide", bag: Value{Fields: map[uint16]Value{24: {}}}},
		{name: "référence absente", bag: Value{Fields: map[uint16]Value{24: {Items: []Value{{}}}}}},
		{name: "négative", bag: Value{Fields: map[uint16]Value{24: {Items: []Value{{Fields: map[uint16]Value{1: {Fields: map[uint16]Value{0: {Int: -420217844}}}}}}}}}, want: func() *int32 { n := int32(-420217844); return &n }()},
		{name: "zéro", bag: Value{Fields: map[uint16]Value{24: {Items: []Value{{Fields: map[uint16]Value{1: {Fields: map[uint16]Value{0: {Int: 0}}}}}}}}}, want: new(int32)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := parseObject(0, Value{Fields: map[uint16]Value{8: tc.bag}})
			if (o.RepresentationID == nil) != (tc.want == nil) || (tc.want != nil && *o.RepresentationID != *tc.want) {
				t.Fatalf("représentation = %v, attendue %v", o.RepresentationID, tc.want)
			}
		})
	}
}

// TestModeForgePlacement : le mode Forge se lit au chemin `#8/24[0]/0` ; sans lui, 0.
func TestModeForgePlacement(t *testing.T) {
	liste := func(mode int64) Value {
		return Value{Fields: map[uint16]Value{24: {Items: []Value{{Fields: map[uint16]Value{0: {Int: mode}}}}}}}
	}
	if o := parseObject(0, Value{Fields: map[uint16]Value{8: liste(ModeForgeTelescopique)}}); o.ModeForge != ModeForgeTelescopique {
		t.Fatalf("mode = %d, attendu %d", o.ModeForge, ModeForgeTelescopique)
	}
	if o := parseObject(0, Value{Fields: map[uint16]Value{8: {Fields: map[uint16]Value{}}}}); o.ModeForge != 0 {
		t.Fatalf("objet sans mode : %d", o.ModeForge)
	}
}

// TestPlacementSurVariantesPubliques : les trois champs se lisent sur les variantes de
// testdata (fichiers publics du service UGC). Les comptes sont ceux mesurés à la première lecture.
func TestPlacementSurVariantesPubliques(t *testing.T) {
	for _, c := range []struct {
		fichier                                           string
		objets, avecEchelle, avecMode, avecRepresentation int
	}{
		{"cliffhanger_map.mvar", 453, 0, 453, 453},
		{"cliffhanger_ridgeline.mvar", 443, 0, 443, 369},
		{"vagabond_fo08_wetland.mvar", 100, 3, 98, 76},
	} {
		v, err := Parse(fixture(t, c.fichier))
		if err != nil {
			t.Fatalf("%s : %v", c.fichier, err)
		}
		var echelle, mode, repr int
		for _, o := range v.Objects {
			if o.Scale != nil {
				echelle++
			}
			if o.ModeForge != 0 {
				mode++
			}
			if o.RepresentationID != nil {
				repr++
			}
		}
		if len(v.Objects) != c.objets || echelle != c.avecEchelle || mode != c.avecMode || repr != c.avecRepresentation {
			t.Errorf("%s : %d objets, %d avec échelle, %d avec mode, %d avec représentation ; attendu %d, %d, %d, %d",
				c.fichier, len(v.Objects), echelle, mode, repr, c.objets, c.avecEchelle, c.avecMode, c.avecRepresentation)
		}
	}
}
