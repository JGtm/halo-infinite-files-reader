package mapvar

import "testing"

// TestStylesForge : les couches d'un style se lisent par identifiant de style (hash, teinte,
// scalaire), et l'objet renvoie à son style par `#8/0[0]/13/0`.
func TestStylesForge(t *testing.T) {
	v := func(fields map[uint16]Value) Value { return Value{Fields: fields} }
	root := v(map[uint16]Value{8: {Items: []Value{v(map[uint16]Value{1: v(map[uint16]Value{0: {Int: 12}}), 3: v(map[uint16]Value{1: v(map[uint16]Value{0: {Int: 34}}), 2: v(map[uint16]Value{0: {Float: .5}, 1: {Float: .25}, 2: {Float: 1}}), 3: {Float: 1}})})}}})
	styles := readStyles(root)
	layer := styles[12][0]
	if layer.Hash != 34 || layer.Tint == nil || layer.Tint.X != .5 || layer.Scalar != 1 {
		t.Fatalf("style : %+v", layer)
	}
	raw := v(map[uint16]Value{8: v(map[uint16]Value{0: {Items: []Value{v(map[uint16]Value{13: v(map[uint16]Value{0: {Int: 12}})})}}})})
	o := parseObject(0, raw)
	if o.StyleID == nil || *o.StyleID != 12 {
		t.Fatalf("référence : %+v", o.StyleID)
	}
	sans := v(map[uint16]Value{8: v(map[uint16]Value{0: {Items: []Value{v(map[uint16]Value{})}}})})
	if o := parseObject(0, sans); o.StyleID != nil {
		t.Fatalf("objet sans style : %+v", o.StyleID)
	}
}

// TestStyleSansCouchePrincipale : un style dont la première couche n'a pas de hash est rendu
// avec une liste vide, et un style sans identifiant est ignoré.
func TestStyleSansCouchePrincipale(t *testing.T) {
	v := func(fields map[uint16]Value) Value { return Value{Fields: fields} }
	ident := func(id int64) Value { return v(map[uint16]Value{0: {Int: id}}) }
	root := v(map[uint16]Value{8: {Items: []Value{
		v(map[uint16]Value{1: ident(7)}),
		v(map[uint16]Value{3: v(map[uint16]Value{})}),
	}}})
	styles := readStyles(root)
	if couches, ok := styles[7]; !ok || len(couches) != 0 || len(styles) != 1 {
		t.Fatalf("styles : %+v", styles)
	}
}

// TestGrimesDeStyle : le grime d'un style se lit aux champs 8 (palette) et 10 (quantité).
func TestGrimesDeStyle(t *testing.T) {
	v := func(fields map[uint16]Value) Value { return Value{Fields: fields} }
	root := v(map[uint16]Value{8: {Items: []Value{
		v(map[uint16]Value{1: v(map[uint16]Value{0: {Int: 3}}), 8: v(map[uint16]Value{0: {Int: -99}}), 10: {Float: 0.4}}),
		v(map[uint16]Value{1: v(map[uint16]Value{0: {Int: 5}})}),
	}}})
	g := readStyleGrimes(root)
	if g[3] != (StyleGrime{Hash: -99, Amount: 0.4}) || g[5] != (StyleGrime{}) || len(g) != 2 {
		t.Fatalf("grimes : %+v", g)
	}
}

// TestStylesSurVariantesPubliques : Parse rend toujours des tables non nil. Les trois variantes
// de testdata (fichiers publics du service UGC) n'ont aucun style ni objet qui y renvoie : elles
// ne prouvent que ce cas vide, la lecture des styles n'est couverte que par les tests ci-dessus.
func TestStylesSurVariantesPubliques(t *testing.T) {
	for _, nom := range []string{"cliffhanger_map.mvar", "cliffhanger_ridgeline.mvar", "vagabond_fo08_wetland.mvar"} {
		v, err := Parse(fixture(t, nom))
		if err != nil {
			t.Fatalf("%s : %v", nom, err)
		}
		if v.Styles == nil || v.StyleGrimes == nil || len(v.Styles) != 0 || len(v.StyleGrimes) != 0 {
			t.Errorf("%s : styles %v, grimes %v ; attendu deux tables vides non nil", nom, v.Styles, v.StyleGrimes)
		}
		for _, o := range v.Objects {
			if o.StyleID != nil {
				t.Errorf("%s : l'objet %d renvoie au style %d", nom, o.Index, *o.StyleID)
			}
		}
	}
}
