package hiweapon

import "fmt"

// rootBlockFields : décalages, dans la disposition de référence de la racine d'un `weap`, des champs-blocs
// de la racine, dans l'ordre. Mesurés par llampwall (voir doc.go). La racine vivante a grandi depuis
// (des champs ajoutés avant certains d'entre eux) : ces nombres servent par leur ESPACEMENT, jamais
// comme décalages absolus.
var rootBlockFields = []int{
	92, 268, 448, 468, 492, 512, 532, 556, 584, 604,
	624, 644, 664, 684, 704, 724, 800, 820, 1096, 1156,
	1176, 1196, 1224, 1280, 1328, 1352, 1400, 1420, 1512, 1548,
	1568, 1592, 1616, 1636, 1656, 1676, 1696, 1840, 1860,
	2456, 2548, 2692, 2712, 2928, 2956, 2984,
	3104, 3152, 3200,
	3220, // barrels
	3512, 3568, 3888, 3972, 4032, 4288, 4396, 4416,
}

// barrelsRefField : décalage de référence du champ-bloc `barrels` dans la racine.
const barrelsRefField = 3220

// Le canon vivant (mesuré par llampwall sur l'installation) : 928 octets, là où la référence en pose 908.
const (
	barrelStride = 928

	offRoundsPerSecond    = 4   // cadence, bornes (2 flottants)
	offShotsPerFire       = 56  // tirs par pression, bornes (2 entiers courts)
	offFireRecovery       = 60  // temps de reprise (s)
	offRoundsPerShot      = 90  // cartouches du chargeur par tir (entier court)
	offProjectilesPerShot = 142 // projectiles par tir (entier court)
	offDirectionOffsets   = 144 // champ-bloc ancre de la distribution
	offPositionOffsets    = 164 // champ-bloc ancre de la distribution
	offErrorAngle         = 216 // angle d'erreur, bornes en radians (2 flottants)
	offProjectile         = 460 // référence du projectile (`proj`)

	groupProjectile = "proj"
)

// Bornes de plausibilité : au-delà, la lecture est refusée comme une disposition déplacée.
const (
	maxFloat         = 1e4
	maxShotsPerFire  = 1000
	maxCountPerShots = 1024
)

// rootShift rend le décalage du champ-bloc `barrels` vivant sur la référence : la suite de champs-blocs
// de référence autour de `barrels`, élargie d'un champ de chaque côté jusqu'à ce que la racine vivante
// ne la porte qu'une fois.
func rootShift(live []int) (int, error) {
	rank := -1
	for i, off := range rootBlockFields {
		if off == barrelsRefField {
			rank = i
		}
	}
	if rank <= 0 || rank+1 >= len(rootBlockFields) {
		return 0, fmt.Errorf("%w: `barrels` n'est pas encadré dans la table de référence", ErrLayout)
	}
	for w := 1; rank-w >= 0 && rank+w < len(rootBlockFields); w++ {
		run := rootBlockFields[rank-w : rank+w+1]
		matches, shift := 0, 0
		for i := 0; i+len(run) <= len(live); i++ {
			if sameGaps(run, live[i:i+len(run)]) {
				matches++
				shift = live[i] - run[0]
			}
		}
		switch {
		case matches == 1:
			return shift, nil
		case matches == 0:
			return 0, fmt.Errorf("%w: aucune suite de champs-blocs de la racine ne porte l'espacement de référence (fenêtre de %d)", ErrLayout, len(run))
		}
	}
	return 0, fmt.Errorf("%w: l'espacement de référence autour de `barrels` reste ambigu", ErrLayout)
}

// sameGaps dit si deux suites de même longueur ont les mêmes écarts entre termes consécutifs.
func sameGaps(a, b []int) bool {
	for j := 1; j < len(a); j++ {
		if a[j]-a[j-1] != b[j]-b[j-1] {
			return false
		}
	}
	return true
}
