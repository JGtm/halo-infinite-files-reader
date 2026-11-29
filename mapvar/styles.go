// Package mapvar — styles.go : les styles Forge d'une variante (couches de matériau et grime).
//
// Une variante liste ses styles à root[8]. Chaque style porte son identifiant à `[1][0]` ; un objet
// y renvoie par `#8/0[0]/13/0` (Object.StyleID). Les sous-champs sont lus comme l'extension
// d'Ekur (forge_level_reader.py) les lit ; aucun n'est interprété ici (hash, teinte et nombres
// sont rendus tels quels).
package mapvar

// StyleLayer décrit une couche d'un style : le hash de son matériau, sa teinte facultative et un
// scalaire (champs 1/0, 2 et 3 de la couche).
type StyleLayer struct {
	Hash   int32
	Tint   *Vec3
	Scalar float64
}

// StyleGrime est le grime d'un style : la palette qu'il pose sur les couches du style (Hash, 0
// quand absente) et sa quantité (Amount), champs 8 et 10 du style.
type StyleGrime struct {
	Hash   int32
	Amount float64
}

// readStyleID rend l'identifiant du style référencé par le sous-arbre gameplay d'un objet
// (`13/0`), nil quand l'objet n'en référence aucun.
func readStyleID(gp Value) *int32 {
	ref, ok := gp.Field(13)
	if !ok {
		return nil
	}
	id, ok := ref.Field(0)
	if !ok {
		return nil
	}
	n := int32(id.Int)
	return &n
}

// readStyles lit les couches de chaque style de la variante, par identifiant de style : jusqu'à
// quatre couches, aux champs 3 à 6 du style. Un style dont la première couche n'a pas de hash est
// rendu SANS couche (entrée présente, liste vide) : il n'est pas un style de matériau.
func readStyles(root Value) map[int32][]StyleLayer {
	out := map[int32][]StyleLayer{}
	styles, _ := root.Field(8)
	for _, style := range styles.Items {
		id, ok := styleID(style)
		if !ok {
			continue
		}
		var layers []StyleLayer
		if !premiereCoucheNommee(style) {
			out[id] = layers
			continue
		}
		for n := uint16(3); n <= 6; n++ {
			if layer, ok := readStyleLayer(style, n); ok {
				layers = append(layers, layer)
			}
		}
		out[id] = layers
	}
	return out
}

// readStyleLayer lit la couche du champ n d'un style ; false quand elle est absente ou sans hash.
func readStyleLayer(style Value, n uint16) (StyleLayer, bool) {
	l, ok := style.Field(n)
	if !ok {
		return StyleLayer{}, false
	}
	h, ok := l.Field(1)
	if !ok {
		return StyleLayer{}, false
	}
	h, ok = h.Field(0)
	if !ok {
		return StyleLayer{}, false
	}
	layer := StyleLayer{Hash: int32(h.Int)}
	if tint, ok := l.Field(2); ok && len(tint.Fields) > 0 {
		v := readVec(l, 2)
		layer.Tint = &v
	}
	if scalar, ok := l.Field(3); ok {
		layer.Scalar = scalar.Float
	}
	return layer, true
}

// styleID rend l'identifiant d'un style de root[8], au chemin `1/0`.
func styleID(style Value) (int32, bool) {
	ident, ok := style.Field(1)
	if !ok {
		return 0, false
	}
	id, ok := ident.Field(0)
	if !ok {
		return 0, false
	}
	return int32(id.Int), true
}

// premiereCoucheNommee dit si la première couche (champ 3) d'un style porte un hash (`1/0`).
func premiereCoucheNommee(style Value) bool {
	first, ok := style.Field(3)
	if !ok {
		return false
	}
	ref, ok := first.Field(1)
	if !ok {
		return false
	}
	_, ok = ref.Field(0)
	return ok
}

// readStyleGrimes lit le grime de chaque style de la variante, par identifiant de style.
func readStyleGrimes(root Value) map[int32]StyleGrime {
	out := map[int32]StyleGrime{}
	styles, _ := root.Field(8)
	for _, style := range styles.Items {
		id, ok := styleID(style)
		if !ok {
			continue
		}
		var g StyleGrime
		if f, ok := style.Field(8); ok {
			if h, ok := f.Field(0); ok {
				g.Hash = int32(h.Int)
			}
		}
		if f, ok := style.Field(10); ok {
			g.Amount = f.Float
		}
		out[id] = g
	}
	return out
}
