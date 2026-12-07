package hiweapon

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// Erreurs typées de la lecture ; chaque refus les enveloppe avec un détail (errors.Is).
var (
	// ErrNotATag : les octets ne sont pas un tag `ucsh` lisible.
	ErrNotATag = errors.New("hiweapon: pas un tag ucsh lisible")
	// ErrLayout : la disposition du tag n'est pas celle mesurée (bloc, taille, champ ou valeur).
	ErrLayout = errors.New("hiweapon: disposition du tag différente de celle mesurée")
	// ErrUnexpectedGroup : une référence désigne un tag d'un autre groupe que celui attendu.
	ErrUnexpectedGroup = errors.New("hiweapon: référence vers un groupe inattendu")
)

// Barrel est ce que tire un canon d'arme.
type Barrel struct {
	// RoundsPerSecond : cadence du canon, bornes basse et haute (coups par seconde).
	RoundsPerSecond [2]float32
	// ShotsPerFire : tirs par pression de gâchette, bornes (une rafale en tire plusieurs).
	ShotsPerFire [2]int
	// RoundsPerShot : cartouches du chargeur consommées par tir.
	RoundsPerShot int
	// ProjectilesPerShot : projectiles lancés par tir.
	ProjectilesPerShot int
	// FireRecovery : secondes avant la pression suivante.
	FireRecovery float32
	// ErrorAngle : angle d'erreur du projectile, bornes en radians.
	ErrorAngle [2]float32
	// Projectile : identifiant global du tag `proj` tiré (0 : aucun).
	Projectile uint32
}

// ReadBarrels lit les canons d'un tag `weap` (ses octets décompressés). Une arme sans canon rend une
// liste vide et aucune erreur.
func ReadBarrels(tag []byte) ([]Barrel, error) {
	t, err := openTag(tag)
	if err != nil {
		return nil, err
	}
	root, err := t.root()
	if err != nil {
		return nil, err
	}
	shift, err := rootShift(t.blockFields(root))
	if err != nil {
		return nil, err
	}
	blk := t.child(root, barrelsRefField+shift)
	if blk < 0 {
		return nil, nil
	}
	abs, size := t.blockAbs(blk)
	if abs < 0 {
		return nil, fmt.Errorf("%w: bloc des canons hors du fichier", ErrLayout)
	}
	if size%barrelStride != 0 {
		return nil, fmt.Errorf("%w: bloc des canons de %d octets, pas un multiple de %d", ErrLayout, size, barrelStride)
	}
	out := make([]Barrel, 0, size/barrelStride)
	for i := 0; i < size/barrelStride; i++ {
		b, err := t.readBarrel(blk, abs, i)
		if err != nil {
			return nil, fmt.Errorf("canon %d: %w", i, err)
		}
		out = append(out, b)
	}
	return out, nil
}

// readBarrel lit le canon i du bloc blk (de position abs).
func (t *tagFile) readBarrel(blk, abs, i int) (Barrel, error) {
	base := i * barrelStride
	if !t.hasBlockField(blk, base+offDirectionOffsets) || !t.hasBlockField(blk, base+offPositionOffsets) {
		return Barrel{}, fmt.Errorf("%w: champs-blocs de la distribution absents à +%d et +%d", ErrLayout, offDirectionOffsets, offPositionOffsets)
	}
	e := abs + base
	f32 := func(o int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(t.b[e+o:])) }
	i16 := func(o int) int { return int(int16(binary.LittleEndian.Uint16(t.b[e+o:]))) }
	var b Barrel
	var err error
	if b.Projectile, err = t.refOfGroup(e+offProjectile, groupProjectile); err != nil {
		return Barrel{}, fmt.Errorf("projectile: %w", err)
	}
	b.RoundsPerSecond = [2]float32{f32(offRoundsPerSecond), f32(offRoundsPerSecond + 4)}
	b.ShotsPerFire = [2]int{i16(offShotsPerFire), i16(offShotsPerFire + 2)}
	b.FireRecovery = f32(offFireRecovery)
	b.RoundsPerShot = i16(offRoundsPerShot)
	b.ProjectilesPerShot = i16(offProjectilesPerShot)
	b.ErrorAngle = [2]float32{f32(offErrorAngle), f32(offErrorAngle + 4)}
	return b, b.check()
}

// check refuse une lecture hors des bornes plausibles (signe d'une disposition déplacée).
func (b Barrel) check() error {
	for _, v := range []float32{b.RoundsPerSecond[0], b.RoundsPerSecond[1], b.FireRecovery, b.ErrorAngle[0], b.ErrorAngle[1]} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 || v > maxFloat {
			return fmt.Errorf("%w: valeur flottante %g hors bornes", ErrLayout, v)
		}
	}
	if b.ShotsPerFire[0] < 0 || b.ShotsPerFire[1] < b.ShotsPerFire[0] || b.ShotsPerFire[1] > maxShotsPerFire {
		return fmt.Errorf("%w: tirs par pression %v hors bornes", ErrLayout, b.ShotsPerFire)
	}
	if b.RoundsPerShot < 0 || b.RoundsPerShot > maxCountPerShots || b.ProjectilesPerShot < 0 || b.ProjectilesPerShot > maxCountPerShots {
		return fmt.Errorf("%w: cartouches %d ou projectiles %d par tir hors bornes", ErrLayout, b.RoundsPerShot, b.ProjectilesPerShot)
	}
	return nil
}
