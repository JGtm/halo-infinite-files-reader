package mapvar

import "testing"

// TestObjectTypeValeursBrutes : chaque constante porte la valeur du champ #7 relevée sur les
// variantes ; le type nommé se lit sur Flags sans le changer.
func TestObjectTypeValeursBrutes(t *testing.T) {
	cas := []struct {
		raw  uint8
		want ObjectType
		nom  string
	}{
		{1, ObjectTypeDefault, "default"},
		{3, ObjectTypeTeleporter, "teleporter"},
		{4, ObjectTypeNamedLocation, "named_location"},
		{7, ObjectTypeSpawnPoint, "spawn_point"},
		{8, ObjectTypeSpawnZone, "spawn_zone"},
		{10, ObjectTypeLauncher, "launcher"},
		{14, ObjectTypeSafeVolume, "safe_volume"},
		{15, ObjectTypeKillVolume, "kill_volume"},
		{21, ObjectTypeForgePrimitive, "forge_primitive"},
		{28, ObjectTypeNavCutter, "nav_cutter"},
		{29, ObjectTypeLightProbe, "light_probe"},
	}
	for _, c := range cas {
		o := Object{Flags: c.raw}
		if got := o.Type(); got != c.want {
			t.Errorf("Flags %d : Type() = %d, attendu %d", c.raw, got, c.want)
		}
		if got := o.Type().String(); got != c.nom {
			t.Errorf("Flags %d : String() = %q, attendu %q", c.raw, got, c.nom)
		}
	}
}

// TestObjectTypeInconnu : un type hors table garde son numéro, rien n'est deviné.
func TestObjectTypeInconnu(t *testing.T) {
	o := Object{Flags: 99}
	if got := o.Type().String(); got != "unknown(99)" {
		t.Fatalf("String() = %q, attendu %q", got, "unknown(99)")
	}
	if o.Type() != ObjectType(99) {
		t.Fatalf("Type() = %d, attendu 99", o.Type())
	}
}
