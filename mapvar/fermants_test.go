package mapvar

import "testing"

// Identifiants de type relevés dans la table des noms Forge de libfilmshell (voir fermants.go).
const (
	typeHeavyDoor     int32 = -1909914527 // « UNSC Heavy Door »
	typeIronGate      int32 = 1210572661  // « Iron Gate »
	typeGatesDistrict int32 = 2019687498  // « Gates Commercial District B MP »
	typeConstrBarrier int32 = 209024185   // « Constuction Barrier »
	typePlayerBlocker int32 = 389427611   // « Player Blocker 16x2x8 »
	typeScalablePlr   int32 = -949264406  // « Scalable Player Blocker »
	typeTeamBlocker   int32 = 1735640563  // « Team Blocker 4x4x4 »
	typeUniversalBlk  int32 = 20077409    // « Universal Blocker 128x32x32 »
)

// TestCloserFamilles : chaque famille est reconnue par le type Forge de l'objet.
func TestCloserFamilles(t *testing.T) {
	cas := []struct {
		typeID int32
		kind   CloserKind
		nom    string
	}{
		{typeHeavyDoor, CloserDoor, "UNSC Heavy Door"},
		{typeIronGate, CloserGate, "Iron Gate"},
		{typeGatesDistrict, CloserGate, "Gates Commercial District B MP"},
		{typeConstrBarrier, CloserBarrier, "Constuction Barrier"},
		{typePlayerBlocker, CloserPlayerBlocker, "Player Blocker 16x2x8"},
		{typeScalablePlr, CloserPlayerBlocker, "Scalable Player Blocker"},
		{typeTeamBlocker, CloserTeamBlocker, "Team Blocker 4x4x4"},
		{typeUniversalBlk, CloserUniversalBlocker, "Universal Blocker 128x32x32"},
	}
	for _, c := range cas {
		got, ok := Object{TypeID: c.typeID}.Closer()
		if !ok {
			t.Errorf("type %d (%s) : non reconnu comme fermant", c.typeID, c.nom)
			continue
		}
		if got.Kind != c.kind || got.Name != c.nom {
			t.Errorf("type %d : %+v, attendu %s / %q", c.typeID, got, c.kind, c.nom)
		}
	}
}

// TestCloserNonFermants : un objet ordinaire, un volume et un type inconnu ne ferment rien.
func TestCloserNonFermants(t *testing.T) {
	for _, o := range []Object{{TypeID: 0}, {TypeID: 937132837, Flags: 15}, {TypeID: 123456789}} {
		if c, ok := o.Closer(); ok {
			t.Errorf("type %d reconnu à tort comme fermant : %+v", o.TypeID, c)
		}
	}
}

// TestTableDesFermants : la table n'a que des familles connues et des noms non vides ; une entrée
// n'est jamais rangée sous deux familles (une clé de table est unique par construction).
func TestTableDesFermants(t *testing.T) {
	if len(closerTypes) < 100 {
		t.Fatalf("table des fermants trop courte : %d", len(closerTypes))
	}
	familles := map[CloserKind]bool{CloserPlayerBlocker: true, CloserUniversalBlocker: true,
		CloserTeamBlocker: true, CloserDoor: true, CloserGate: true, CloserBarrier: true}
	for id, c := range closerTypes {
		if !familles[c.Kind] || c.Name == "" {
			t.Errorf("entrée %d invalide : %+v", id, c)
		}
	}
}

// TestClosersIn : seuls les fermants actifs dans le mode sont rendus.
func TestClosersIn(t *testing.T) {
	v := &Variant{Objects: []Object{
		{Index: 0, TypeID: typeHeavyDoor, Labels: lbl("infection_exclude")},
		{Index: 1, TypeID: typePlayerBlocker, Labels: lbl("infection_include")},
		{Index: 2, TypeID: typeIronGate},
		{Index: 3, TypeID: 123456789},
	}}
	got := v.ClosersIn("infection")
	if len(got) != 2 || got[0].Index != 1 || got[1].Index != 2 {
		t.Fatalf("ClosersIn(infection) = %v, attendu les objets 1 et 2", got)
	}
	got = v.ClosersIn("slayer")
	if len(got) != 2 || got[0].Index != 0 || got[1].Index != 2 {
		t.Fatalf("ClosersIn(slayer) = %v, attendu les objets 0 et 2", got)
	}
}

// TestModeLabelsOf : les étiquettes de mode d'un objet, rendues par nom, `_include` et
// `_exclude` seulement ; un hash sans nom reste dans les non résolus.
func TestModeLabelsOf(t *testing.T) {
	o := Object{Labels: append(lbl("infection_exclude", "flag_spawn", "ctf_include"), 424242)}
	inc, exc := o.ModeFilters()
	if len(inc) != 1 || inc[0] != "ctf" || len(exc) != 1 || exc[0] != "infection" {
		t.Fatalf("ModeFilters = %v / %v, attendu [ctf] / [infection]", inc, exc)
	}
}
