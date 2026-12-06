package mapvar

import "testing"

func lbl(noms ...string) []int32 {
	out := make([]int32, 0, len(noms))
	for _, n := range noms {
		out = append(out, LabelHash(n))
	}
	return out
}

// TestSpawnsIn : la règle d'apparition. Un objet existe dans un mode s'il ne porte pas
// `<mode>_exclude` et, dès qu'il porte une étiquette `*_include`, s'il porte `<mode>_include`.
//
// Mutation qui doit rougir : ignorer l'exclusion, ou ignorer les inclusions d'un autre mode.
func TestSpawnsIn(t *testing.T) {
	cas := []struct {
		nom    string
		labels []int32
		mode   string
		want   bool
	}{
		{"sans etiquette : partout", nil, "slayer", true},
		{"sans etiquette : partout (infection)", nil, "infection", true},
		{"exclu de son mode", lbl("infection_exclude"), "infection", false},
		{"exclu d'un mode : present dans les autres", lbl("infection_exclude"), "ctf", true},
		{"inclus ailleurs seulement", lbl("firefight_include"), "slayer", false},
		{"inclus dans le mode", lbl("oddball_include"), "oddball", true},
		{"plusieurs inclusions, le mode en fait partie", lbl("ctf_include", "oddball_include"), "oddball", true},
		{"plusieurs inclusions, le mode n'en fait pas partie", lbl("ctf_include", "oddball_include"), "slayer", false},
		{"inclus ET exclu : l'exclusion gagne", lbl("ctf_include", "ctf_exclude"), "ctf", false},
		{"une étiquette de rôle n'est pas une inclusion", lbl("flag_spawn"), "slayer", true},
		{"étiquette inconnue : ne filtre rien", []int32{12345}, "slayer", true},
		{"filtre de KOTH (hash établi, nom inconnu)", []int32{LabelHashHillInclude, LabelHashHillRole}, "koth", true},
		{"filtre de KOTH hors KOTH", []int32{LabelHashHillInclude, LabelHashHillRole}, "slayer", false},
	}
	for _, c := range cas {
		o := Object{Labels: c.labels}
		if got := o.SpawnsIn(c.mode); got != c.want {
			t.Errorf("%s : SpawnsIn(%q) = %v, attendu %v", c.nom, c.mode, got, c.want)
		}
	}
}

// TestObjectsIn : la liste filtrée garde l'ordre du fichier.
func TestObjectsIn(t *testing.T) {
	v := &Variant{Objects: []Object{
		{Index: 0},
		{Index: 1, Labels: lbl("infection_exclude")},
		{Index: 2, Labels: lbl("infection_include")},
		{Index: 3, Labels: lbl("slayer_include")},
	}}
	idx := func(objs []Object) []int {
		var out []int
		for _, o := range objs {
			out = append(out, o.Index)
		}
		return out
	}
	if got := idx(v.ObjectsIn("infection")); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Errorf("ObjectsIn(infection) = %v, attendu [0 2]", got)
	}
	if got := idx(v.ObjectsIn("slayer")); len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 3 {
		t.Errorf("ObjectsIn(slayer) = %v, attendu [0 1 3]", got)
	}
}
