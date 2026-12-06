// Package hiweapon lit, dans un tag `weap` de Halo Infinite, le canon de l'arme : ce que chaque
// canon (`barrels`) tire et à quelle cadence.
//
// Pour chaque canon, ReadBarrels rend la cadence (coups par seconde, bornes), les tirs par pression
// de gâchette (bornes), les cartouches du chargeur consommées par tir, les projectiles par tir, le
// temps de reprise, l'angle d'erreur et le projectile (`proj`) tiré. Une arme sans canon (le
// Marteau, l'Épée) rend une liste vide et aucune erreur ; toute disposition qui n'est pas celle
// mesurée (tag mal formé, bloc de taille inattendue, référence d'un autre groupe, valeur hors
// bornes) est une erreur typée (ErrNotATag, ErrLayout, ErrUnexpectedGroup), jamais une valeur
// devinée.
//
// # Origine des décalages
//
// Les décalages du bloc `barrels` (taille d'un canon, position de chaque champ lu, référence du
// projectile) et la suite des champs-blocs de la racine d'un `weap` qui sert à repérer ce bloc ont
// été mesurés par llampwall (projet hindsight / infinite-theater-3d) sur l'installation du jeu, en
// alignant la disposition de référence sur les tables de structures et de références du tag vivant.
// Ce paquet en est une réécriture : seuls les nombres sont repris, avec leur crédit (voir NOTICE.md).
//
// # Prudence
//
// Les décalages sont ceux de la version du jeu mesurée. Une version qui les déplacerait est refusée
// (ErrLayout) quand la dérive se voit : taille de bloc qui ne divise plus, références d'un autre
// groupe, champs-blocs de la distribution absents, valeurs hors bornes. Le test `gamefiles` rejoue
// la lecture sur l'installation locale.
package hiweapon
