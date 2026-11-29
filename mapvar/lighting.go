// Package mapvar — lighting.go : les options « Lumières et atmosphère » d'une variante.
package mapvar

// Lighting est la part des options « Lumières et atmosphère » d'une variante (root[1][39]) lue
// jusqu'ici. MESURÉ : le champ 0 est l'intensité de la lumière du soleil (0 à 100), la valeur que
// déclare le soleil du niveau quand la variante le garde (Recharge : 9 des deux côtés) ; les
// cartes Forge fixent la leur (Fortress 25 sur un canevas dont le soleil est à 5). Le champ 1 est
// la surcharge de couleur du soleil, un indice dans la liste de couleurs des globaux Forge ; le
// champ 18 vaut 1 sur les cartes dont la surcharge est une couleur de soleil (Fortress, Vacancy,
// Origin : des oranges chauds) et 2 là où elle n'en serait pas (le vert sombre de Solitude, le
// gris d'Outlook) : déduit pour être l'interrupteur de la surcharge.
//
// Le champ 2 est la direction du soleil, {0: lacet, 1: tangage} en degrés, l'azimut et la latitude
// du soleil du niveau tels que son `dwsg` les nomme : les variantes natives y rangent les valeurs
// de leur scénario (Recharge 250/28, Live Fire 138/52, Streets 220/22, Aquarius 60/40, toutes
// égales à leur `dwsg`), les cartes Forge les leurs (Fortress 60/30, Vacancy 50/20, Origin 0/330
// sur des canevas à 222/40 et 231,8/71,6). Un sous-champ omis vaut sa valeur par défaut, 0 (le
// lacet d'Origin).
type Lighting struct {
	SunIntensity *float64
	// SunColorIndex est le champ 1 (0 quand absent) ; SunColorSwitch est le champ 18 (0 quand
	// absent).
	SunColorIndex  int
	SunColorSwitch int
	// SunDirection est le champ 2, nil quand absent.
	SunDirection *SunDirection
}

// SunDirection est la direction du soleil d'une variante : Yaw est l'azimut du soleil et Pitch sa
// latitude, au sens du `dwsg` du niveau, en degrés.
type SunDirection struct {
	Yaw, Pitch float64
}

// SunColorOverrideOn est la valeur de Lighting.SunColorSwitch d'une surcharge de couleur du
// soleil active.
const SunColorOverrideOn = 1

// readLighting lit les options d'éclairage de root[1][39] ; nil quand la variante n'en porte pas.
func readLighting(root Value) *Lighting {
	hdr, ok := root.Field(1)
	if !ok {
		return nil
	}
	opts, ok := hdr.Field(39)
	if !ok || opts.Fields == nil {
		return nil
	}
	l := &Lighting{}
	if f, ok := opts.Field(0); ok {
		v := f.Float
		l.SunIntensity = &v
	}
	if f, ok := opts.Field(1); ok {
		l.SunColorIndex = int(f.Int)
	}
	if f, ok := opts.Field(18); ok {
		l.SunColorSwitch = int(f.Int)
	}
	if f, ok := opts.Field(2); ok && f.Fields != nil {
		d := &SunDirection{}
		if c, ok := f.Field(0); ok {
			d.Yaw = c.Float
		}
		if c, ok := f.Field(1); ok {
			d.Pitch = c.Float
		}
		l.SunDirection = d
	}
	return l
}
