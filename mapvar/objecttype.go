package mapvar

import "strconv"

// ObjectType est le type d'objet du jeu (`m_type`), l'octet du champ #7 de chaque objet : ce qui
// décide des propriétés qu'il porte, et donc de son rôle (point d'apparition, volume de mort,
// primitive Forge...). Object.Flags porte la même valeur brute ; Object.Type la nomme.
//
// Sources des noms :
//   - 1, 3, 4, 7, 8, 10, 14, 15, 21 : `ObjectType` de libfilmshell (OpenSpartan, Den, licence MIT,
//     `src/map_variant.rs`) ;
//   - 28 et 29 : relevés sur les variantes Forge du catalogue de LevelUp. Les objets de type 28
//     s'appellent « Nav Cutter » (1 184 objets, 79 cartes) et ceux de type 29 « Light probe marker »
//     (un par carte), d'après la table des noms Forge de libfilmshell croisée avec le type.
//
// Une valeur hors de cette liste reste un ObjectType valide : String() la rend `unknown(N)`.
type ObjectType uint8

// Types d'objet connus.
const (
	// ObjectTypeDefault : tout autre objet posé (décors, socles d'arme et de véhicule, objectifs,
	// zones, collines, bloqueurs à taille fixe) ; son objet Forge (TypeID) les distingue.
	ObjectTypeDefault ObjectType = 1
	// ObjectTypeTeleporter : un téléporteur.
	ObjectTypeTeleporter ObjectType = 3
	// ObjectTypeNamedLocation : un lieu nommé (volume dont le HUD tire le nom d'un endroit).
	ObjectTypeNamedLocation ObjectType = 4
	// ObjectTypeSpawnPoint : un point d'apparition de joueur.
	ObjectTypeSpawnPoint ObjectType = 7
	// ObjectTypeSpawnZone : une zone d'apparition.
	ObjectTypeSpawnZone ObjectType = 8
	// ObjectTypeLauncher : un lanceur (le canon à impulsion du jeu).
	ObjectTypeLauncher ObjectType = 10
	// ObjectTypeSafeVolume : un volume de sécurité.
	ObjectTypeSafeVolume ObjectType = 14
	// ObjectTypeKillVolume : un volume de mort (mort immédiate ou à compte à rebours).
	ObjectTypeKillVolume ObjectType = 15
	// ObjectTypeForgePrimitive : une primitive Forge (bloc, mur, sol).
	ObjectTypeForgePrimitive ObjectType = 21
	// ObjectTypeNavCutter : une coupe du maillage de navigation (« Nav Cutter »).
	ObjectTypeNavCutter ObjectType = 28
	// ObjectTypeLightProbe : une sonde de lumière (« Light probe marker », une par carte).
	ObjectTypeLightProbe ObjectType = 29
)

var objectTypeNames = map[ObjectType]string{
	ObjectTypeDefault:        "default",
	ObjectTypeTeleporter:     "teleporter",
	ObjectTypeNamedLocation:  "named_location",
	ObjectTypeSpawnPoint:     "spawn_point",
	ObjectTypeSpawnZone:      "spawn_zone",
	ObjectTypeLauncher:       "launcher",
	ObjectTypeSafeVolume:     "safe_volume",
	ObjectTypeKillVolume:     "kill_volume",
	ObjectTypeForgePrimitive: "forge_primitive",
	ObjectTypeNavCutter:      "nav_cutter",
	ObjectTypeLightProbe:     "light_probe",
}

// String rend le nom du type en snake_case, ou `unknown(N)` pour un type hors liste.
func (t ObjectType) String() string {
	if n, ok := objectTypeNames[t]; ok {
		return n
	}
	return "unknown(" + strconv.Itoa(int(t)) + ")"
}

// Type rend le type d'objet du jeu de l'objet (son champ #7, que Flags porte brut).
func (o Object) Type() ObjectType { return ObjectType(o.Flags) }
