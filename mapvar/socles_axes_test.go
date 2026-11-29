package mapvar

import "testing"

// TestPadSpotsPorteLesAxesDuRepresentant : l'emplacement rend les axes de son objet
// REPRÉSENTATIF (le premier dans l'ordre spatial), pas ceux d'un objet fusionné après lui.
func TestPadSpotsPorteLesAxesDuRepresentant(t *testing.T) {
	premier := obj(0x6253CFC0, 0, 0, 0, 1)
	premier.Forward, premier.Up = Vec3{X: 1}, Vec3{Z: 1}
	fusionne := obj(0x6253CFC0, 0.2, 0, 0, 2)
	fusionne.Forward, fusionne.Up = Vec3{Y: 1}, Vec3{X: 1}

	spots := PadSpots(&Variant{Objects: []Object{fusionne, premier}})
	if len(spots) != 1 || spots[0].Objects != 2 {
		t.Fatalf("emplacements : %+v", spots)
	}
	if spots[0].InstanceID != 1 || spots[0].Forward != (Vec3{X: 1}) || spots[0].Up != (Vec3{Z: 1}) {
		t.Fatalf("axes %+v / %+v pour l'instance %d, attendu ceux du représentant 1",
			spots[0].Forward, spots[0].Up, spots[0].InstanceID)
	}
}

// TestHasLabel : le label se reconnaît par son hash, parmi d'autres ; le filtre d'Infection est un
// nom de la table, et son contraire ne le satisfait pas.
func TestHasLabel(t *testing.T) {
	if LabelName(LabelHash(LabelInfectionInclude)) != LabelInfectionInclude {
		t.Fatalf("%q absent de labelNames", LabelInfectionInclude)
	}
	o := Object{Labels: []int32{LabelHash("assault_exclude"), LabelHash(LabelInfectionInclude)}}
	if !o.HasLabel(LabelInfectionInclude) {
		t.Error("infection_include non reconnu")
	}
	if (Object{Labels: []int32{LabelHash("infection_exclude")}}).HasLabel(LabelInfectionInclude) ||
		(Object{}).HasLabel(LabelInfectionInclude) {
		t.Error("infection_include reconnu sur un objet qui ne le porte pas")
	}
}
