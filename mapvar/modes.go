package mapvar

import "strings"

// modes.go : la règle d'apparition d'un objet par mode de jeu.
//
// RÈGLE (Cartographer, OpenSpartan, Den, licence MIT, `src/host/src/limits.rs`, fonction `spawns`,
// et son test) : un objet existe dans un mode s'il ne porte pas `<mode>_exclude` et, dès qu'il
// porte une étiquette `*_include`, s'il porte `<mode>_include`. Les étiquettes de rôle
// (`flag_spawn`, `*_zone`...) ne filtrent rien.
//
// LE MODE EST UN RADICAL D'ÉTIQUETTE (`infection`, `ctf`, `oddball`, `slayer`, `koth`...), pas le
// nom d'un mode de LevelUp : la correspondance « mode du match -> radical » appartient à
// l'appelant. Le radical `koth` est le seul dont l'inclusion se lit par hash : le filtre de la
// colline (LabelHashHillInclude) est établi par la géométrie, son nom n'est pas retrouvé.
//
// LIMITE : une étiquette `*_include` dont le nom n'est pas dans la table ne se voit pas comme une
// inclusion (on ne devine pas un nom). L'objet qui ne porte QUE de telles étiquettes passe pour
// sans filtre. Variant.UnresolvedLabels mesure ce reste.

const (
	suffixInclude = "_include"
	suffixExclude = "_exclude"
	modeKOTH      = "koth"
)

// includeHash est le hash de l'étiquette d'inclusion du mode.
func includeHash(mode string) int32 {
	if mode == modeKOTH {
		return LabelHashHillInclude
	}
	return LabelHash(mode + suffixInclude)
}

// isIncludeFilter dit si le hash est une étiquette d'inclusion de mode (nom résolu en
// `*_include`, ou le filtre de KOTH).
func isIncludeFilter(h int32) bool {
	return h == LabelHashHillInclude || isModeIncludeLabel(labelNames[h])
}

// SpawnsIn dit si l'objet existe dans une partie du mode (radical d'étiquette).
func (o Object) SpawnsIn(mode string) bool {
	if o.hasHash(LabelHash(mode + suffixExclude)) {
		return false
	}
	hasInclude := false
	for _, h := range o.Labels {
		if isIncludeFilter(h) {
			hasInclude = true
			break
		}
	}
	return !hasInclude || o.hasHash(includeHash(mode))
}

func (o Object) hasHash(h int32) bool {
	for _, l := range o.Labels {
		if l == h {
			return true
		}
	}
	return false
}

// ObjectsIn rend, dans l'ordre du fichier, les objets de la variante qui existent dans le mode.
func (v *Variant) ObjectsIn(mode string) []Object {
	var out []Object
	for _, o := range v.Objects {
		if o.SpawnsIn(mode) {
			out = append(out, o)
		}
	}
	return out
}

// ModeFilters rend les radicaux des filtres de mode de l'objet : ceux de ses étiquettes
// `<radical>_include` puis ceux de ses `<radical>_exclude`, dans l'ordre des étiquettes. Un hash
// sans nom n'y figure pas (voir Variant.UnresolvedLabels).
func (o Object) ModeFilters() (include, exclude []string) {
	for _, h := range o.Labels {
		name := labelNames[h]
		switch {
		case strings.HasSuffix(name, suffixInclude):
			include = append(include, strings.TrimSuffix(name, suffixInclude))
		case strings.HasSuffix(name, suffixExclude):
			exclude = append(exclude, strings.TrimSuffix(name, suffixExclude))
		}
	}
	return include, exclude
}
