package mapvar

// fermants.go : les objets qui FERMENT un passage aux joueurs, reconnus par leur type Forge.
//
// UN FERMANT est un objet posé qui empêche d'aller quelque part : un bloqueur de joueur, une
// porte, une grille, une barrière. Sur une carte native, les fermants que la variante étiquette
// (`infection_exclude`, ...) ferment ou ouvrent des zones selon le mode : voir Variant.ClosersIn.
//
// ORIGINE DE LA TABLE. Les noms viennent de la table des noms des objets Forge de libfilmshell
// (OpenSpartan, Den, licence MIT, `src/game/forge_data.rs`, tirée du manifeste Forge du jeu) ; le
// type Forge d'un objet (Object.TypeID) est l'identifiant de cette table. Le classement par
// famille est fait sur le NOM, avec ces règles, sans autre source :
//
//	bloqueur de joueur   « Player Blocker » et « Scalable Player Blocker », avec ou sans taille
//	bloqueur universel   « Universal Blocker » et « Scalable Universal Blocker »
//	bloqueur d'équipe    « Team Blocker » et « Scalable Team Blocker » (ne ferme que pour une équipe)
//	porte                le mot « Door » ou « Doors » (pas Doorframe ni Doorway : des cadres)
//	grille               le mot « Gate » ou « Gates » (pas « Gateway », ni « Gate Outpost Engine »)
//	barrière             le mot « Barrier », sauf les « Energy Barrier »
//
// CE QUI N'Y EST PAS, volontairement : les bloqueurs de projectiles, de véhicules et à sens
// unique (ils ne ferment pas à pied), les clôtures sans porte, et les barrières d'énergie (leur
// effet sur un joueur n'est pas établi). Table figée : un type Forge ajouté par le jeu n'y est
// pas tant qu'elle n'est pas régénérée depuis la table des noms.
//
// CE QUE LA TABLE NE DIT PAS : si une porte animée est ouverte à un instant donné, ni l'emprise
// de l'objet (taille dans le nom d'un bloqueur, modèle pour une porte).

// CloserKind est la famille d'un fermant.
type CloserKind string

// Familles de fermants.
const (
	CloserPlayerBlocker    CloserKind = "player_blocker"
	CloserUniversalBlocker CloserKind = "universal_blocker"
	CloserTeamBlocker      CloserKind = "team_blocker"
	CloserDoor             CloserKind = "door"
	CloserGate             CloserKind = "gate"
	CloserBarrier          CloserKind = "barrier"
)

// Closer décrit le type Forge d'un fermant : sa famille et son nom anglais dans le jeu.
type Closer struct {
	Kind CloserKind
	Name string
}

// Closer rend la description du fermant que l'objet est, ou false si son type Forge n'en est pas un.
func (o Object) Closer() (Closer, bool) {
	c, ok := closerTypes[o.TypeID]
	return c, ok
}

// ClosersIn rend, dans l'ordre du fichier, les fermants de la variante qui existent dans le mode
// (règle d'apparition : Object.SpawnsIn).
func (v *Variant) ClosersIn(mode string) []Object {
	var out []Object
	for _, o := range v.Objects {
		if _, ok := o.Closer(); ok && o.SpawnsIn(mode) {
			out = append(out, o)
		}
	}
	return out
}

// closerTypes : type Forge (Object.TypeID, int32) -> fermant.
var closerTypes = map[int32]Closer{
	-2131404914: {CloserBarrier, "Concrete Barrier Short MP"},              // 0x80f5578e
	-2125044412: {CloserBarrier, "Steel Concrete Barrier Short MP"},        // 0x81566544
	-2121329010: {CloserDoor, "Human Brutalist Door Top B"},                // 0x818f168e
	-2101671295: {CloserUniversalBlocker, "Universal Blocker 1x1x1"},       // 0x82bb0a81
	-2076293527: {CloserDoor, "Forerunner Door Inquisitor MP"},             // 0x843e4669
	-2019291984: {CloserUniversalBlocker, "Universal Blocker 16x32x8"},     // 0x87a40cb0
	-1966135157: {CloserPlayerBlocker, "Player Blocker 4x4x4"},             // 0x8acf288b
	-1958026184: {CloserDoor, "Opal Unrefined Door D"},                     // 0x8b4ae438
	-1909914527: {CloserDoor, "UNSC Heavy Door"},                           // 0x8e290461
	-1868367315: {CloserTeamBlocker, "Team Blocker 8x8x8"},                 // 0x90a2fa2d
	-1813805760: {CloserPlayerBlocker, "Player Blocker 128x32x32"},         // 0x93e38540
	-1796165553: {CloserUniversalBlocker, "Universal Blocker 128x128x128"}, // 0x94f0b04f
	-1779038656: {CloserDoor, "UNSC Spartan Door - Original"},              // 0x95f60640
	-1762893655: {CloserTeamBlocker, "Team Blocker 128x32x32"},             // 0x96ec60a9
	-1737474781: {CloserTeamBlocker, "Team Blocker 16x2x8"},                // 0x98703d23
	-1727241262: {CloserUniversalBlocker, "Universal Blocker 16x4x4"},      // 0x990c63d2
	-1712852608: {CloserPlayerBlocker, "Player Blocker 32x32x32"},          // 0x99e7f180
	-1705963242: {CloserBarrier, "Concrete Barrier Short"},                 // 0x9a511116
	-1664225091: {CloserTeamBlocker, "Team Blocker 1x1x1"},                 // 0x9ccdf0bd
	-1648904157: {CloserDoor, "Opal Unrefined Door F MP"},                  // 0x9db7b823
	-1643620849: {CloserPlayerBlocker, "Player Blocker 16x4x4"},            // 0x9e08560f
	-1630109204: {CloserUniversalBlocker, "Universal Blocker 64x64x64"},    // 0x9ed681ec
	-1623436998: {CloserDoor, "Opal Unrefined Door C"},                     // 0x9f3c513a
	-1619352010: {CloserDoor, "Forerunner Door Animated MP"},               // 0x9f7aa636
	-1582792304: {CloserDoor, "Opal Unrefined Door E MP"},                  // 0xa1a88190
	-1578641907: {CloserPlayerBlocker, "Player Blocker 8x8x8"},             // 0xa1e7d60d
	-1564610277: {CloserPlayerBlocker, "Player Blocker 8x2x2"},             // 0xa2bdf11b
	-1545927443: {CloserDoor, "UNSC Heavy Door Base Wear MP"},              // 0xa3db04ed
	-1504577813: {CloserPlayerBlocker, "Player Blocker 32x2x16"},           // 0xa651f6eb
	-1501399034: {CloserGate, "Massive Wooden Gate"},                       // 0xa6827806
	-1496642065: {CloserDoor, "Forerunner Spartan Door"},                   // 0xa6cb0def
	-1479214964: {CloserBarrier, "Steel Concrete Barrier Long"},            // 0xa7d4f88c
	-1420481844: {CloserTeamBlocker, "Team Blocker 256x64x64"},             // 0xab552acc
	-1407058610: {CloserUniversalBlocker, "Universal Blocker 128x32x64"},   // 0xac21fd4e
	-1377302151: {CloserDoor, "Opal Unrefined Door B"},                     // 0xade80979
	-1368584665: {CloserDoor, "UNSC Vehicle Door - Original"},              // 0xae6d0e27
	-1367471358: {CloserDoor, "Covenant Drop Pod Door"},                    // 0xae7e0b02
	-1342618612: {CloserTeamBlocker, "Team Blocker 256x256x256"},           // 0xaff9440c
	-1323344609: {CloserDoor, "Covenant Tank Door"},                        // 0xb11f5d1f
	-1302862255: {CloserTeamBlocker, "Team Blocker 8x2x4"},                 // 0xb257e651
	-1299421876: {CloserUniversalBlocker, "Universal Blocker 256x256x256"}, // 0xb28c654c
	-1261696019: {CloserTeamBlocker, "Team Blocker 128x2x64"},              // 0xb4cc0bed
	-1243907050: {CloserTeamBlocker, "Team Blocker 128x32x64"},             // 0xb5db7c16
	-1213571076: {CloserDoor, "Forerunner Behemoth Door MP"},               // 0xb7aa5ffc
	-1210852217: {CloserTeamBlocker, "Team Blocker 8x2x2"},                 // 0xb7d3dc87
	-1178823128: {CloserPlayerBlocker, "Player Blocker 1x1x1"},             // 0xb9bc9628
	-1170643676: {CloserDoor, "Forerunner Vehicle Door"},                   // 0xba396524
	-1168405682: {CloserUniversalBlocker, "Universal Blocker 8x8x8"},       // 0xba5b8b4e
	-1132236065: {CloserTeamBlocker, "Scalable Team Blocker"},              // 0xbc8372df
	-1116440378: {CloserTeamBlocker, "Team Blocker 16x4x4"},                // 0xbd7478c6
	-1101324062: {CloserTeamBlocker, "Team Blocker 64x64x64"},              // 0xbe5b20e2
	-1062701635: {CloserDoor, "Human Brutalist Door B MP"},                 // 0xc0a875bd
	-1062580973: {CloserPlayerBlocker, "Player Blocker 256x64x64"},         // 0xc0aa4d13
	-1026014331: {CloserDoor, "Human Brutalist Door A MP"},                 // 0xc2d84385
	-1018432779: {CloserTeamBlocker, "Team Blocker 128x128x128"},           // 0xc34bf2f5
	-971980135:  {CloserUniversalBlocker, "Universal Blocker 32x8x8"},      // 0xc610c299
	-952468892:  {CloserDoor, "Forerunner Behemoth Door"},                  // 0xc73a7a64
	-949264406:  {CloserPlayerBlocker, "Scalable Player Blocker"},          // 0xc76b5fea
	-917970433:  {CloserUniversalBlocker, "Universal Blocker 8x32x4"},      // 0xc948e1ff
	-867485774:  {CloserPlayerBlocker, "Player Blocker 256x64x64"},         // 0xcc4b37b2
	-777776255:  {CloserPlayerBlocker, "Player Blocker 8x2x2"},             // 0xd1a41381
	-772142774:  {CloserTeamBlocker, "Team Blocker 16x32x8"},               // 0xd1fa094a
	-695072432:  {CloserTeamBlocker, "Team Blocker 256x2x128"},             // 0xd6920950
	-617446958:  {CloserDoor, "UNSC Spartan Door"},                         // 0xdb3281d2
	-614278675:  {CloserPlayerBlocker, "Player Blocker 16x32x8"},           // 0xdb62d9ed
	-608431683:  {CloserDoor, "Opal Unrefined Door A MP"},                  // 0xdbbc11bd
	-585381882:  {CloserUniversalBlocker, "Universal Blocker 32x8x8"},      // 0xdd1bc806
	-577894883:  {CloserPlayerBlocker, "Player Blocker 8x2x4"},             // 0xdd8e061d
	-535888671:  {CloserDoor, "Shutter Doors MP"},                          // 0xe00efce1
	-528409582:  {CloserPlayerBlocker, "Player Blocker 64x64x64"},          // 0xe0811c12
	-512312831:  {CloserTeamBlocker, "Team Blocker 32x2x16"},               // 0xe176ba01
	-457041346:  {CloserUniversalBlocker, "Universal Blocker 32x32x32"},    // 0xe4c21a3e
	-441649130:  {CloserUniversalBlocker, "Scalable Universal Blocker"},    // 0xe5acf816
	-435695488:  {CloserDoor, "UNSC Heavy Door Base Wear MP"},              // 0xe607d080
	-425933955:  {CloserDoor, "UNSC Heavy Door Wide MP"},                   // 0xe69cc37d
	-410788533:  {CloserTeamBlocker, "Team Blocker 32x32x16"},              // 0xe783dd4b
	-397876968:  {CloserPlayerBlocker, "Player Blocker 8x32x4"},            // 0xe848e118
	-373809393:  {CloserBarrier, "Steel Concrete Barrier Long MP"},         // 0xe9b81f0f
	-362617525:  {CloserUniversalBlocker, "Universal Blocker 8x2x2"},       // 0xea62e54b
	-324375991:  {CloserTeamBlocker, "Team Blocker 256x32x128"},            // 0xecaa6a49
	-284129658:  {CloserDoor, "Welded Double Security Door"},               // 0xef108686
	-230028072:  {CloserGate, "Massive Welded Gate"},                       // 0xf24a0cd8
	-218250049:  {CloserBarrier, "Concrete Barrier Long MP"},               // 0xf2fdc4bf
	-210709667:  {CloserDoor, "Forerunner Dead Door Small"},                // 0xf370d35d
	-204435982:  {CloserDoor, "Forerunner Dead Door Small"},                // 0xf3d08df2
	-194636126:  {CloserUniversalBlocker, "Universal Blocker 8x2x4"},       // 0xf46616a2
	-174989335:  {CloserDoor, "Prison Cell Door"},                          // 0xf591dfe9
	-129152303:  {CloserDoor, "Prison Interior Door"},                      // 0xf84d4ad1
	-93769059:   {CloserDoor, "Human Brutalist Door B"},                    // 0xfa69329d
	-68300803:   {CloserTeamBlocker, "Team Blocker 32x8x8"},                // 0xfbedcffd
	-67333374:   {CloserDoor, "Forerunner Door Small Animated"},            // 0xfbfc9302
	-39168989:   {CloserDoor, "Opal Unrefined Door C MP"},                  // 0xfdaa5423
	-29809561:   {CloserBarrier, "Steel Concrete Barrier Short"},           // 0xfe392467
	20077409:    {CloserUniversalBlocker, "Universal Blocker 128x32x32"},   // 0x01325b61
	37323842:    {CloserUniversalBlocker, "Universal Blocker 256x64x64"},   // 0x02398442
	45101814:    {CloserUniversalBlocker, "Universal Blocker 64x32x32"},    // 0x02b032f6
	79767035:    {CloserDoor, "Welded Double Security Door MP"},            // 0x04c125fb
	122541670:   {CloserPlayerBlocker, "Player Blocker 256x2x64"},          // 0x074dd666
	133379520:   {CloserDoor, "Banished Vehicle Door"},                     // 0x07f335c0
	161920811:   {CloserUniversalBlocker, "Universal Blocker 16x4x4"},      // 0x09a6b72b
	177237589:   {CloserTeamBlocker, "Team Blocker 256x64x64"},             // 0x0a906e55
	195775167:   {CloserDoor, "UNSC Tank Door"},                            // 0x0bab4abf
	209024185:   {CloserBarrier, "Constuction Barrier"},                    // 0x0c7574b9
	241522969:   {CloserUniversalBlocker, "Universal Blocker 256x64x64"},   // 0x0e655919
	266672194:   {CloserUniversalBlocker, "Universal Blocker 4x4x4"},       // 0x0fe51842
	318685665:   {CloserDoor, "Banished Spartan Door"},                     // 0x12fec1e1
	381701570:   {CloserUniversalBlocker, "Universal Blocker 2x2x2"},       // 0x16c04dc2
	388733565:   {CloserDoor, "Human Brutalist Door Top A"},                // 0x172b9a7d
	389427611:   {CloserPlayerBlocker, "Player Blocker 16x2x8"},            // 0x1736319b
	407729377:   {CloserTeamBlocker, "Team Blocker 64x32x32"},              // 0x184d74e1
	433310338:   {CloserDoor, "Human Brutalist Door Bottom A MP"},          // 0x19d3ca82
	455197259:   {CloserDoor, "UNSC Heavy Door"},                           // 0x1b21c24b
	486114968:   {CloserUniversalBlocker, "Universal Blocker 64x16x16"},    // 0x1cf98698
	497956623:   {CloserPlayerBlocker, "Player Blocker 128x32x64"},         // 0x1dae370f
	533902327:   {CloserUniversalBlocker, "Universal Blocker 32x2x16"},     // 0x1fd2b3f7
	590607935:   {CloserPlayerBlocker, "Player Blocker 32x32x16"},          // 0x2333f63f
	601549405:   {CloserPlayerBlocker, "Player Blocker 32x8x8"},            // 0x23daea5d
	660587119:   {CloserUniversalBlocker, "Universal Blocker 8x2x2"},       // 0x275fc26f
	668419691:   {CloserTeamBlocker, "Team Blocker 8x2x2"},                 // 0x27d7466b
	672283073:   {CloserTeamBlocker, "Team Blocker 64x2x32"},               // 0x281239c1
	683517175:   {CloserPlayerBlocker, "Player Blocker 256x32x128"},        // 0x28bda4f7
	703364958:   {CloserPlayerBlocker, "Player Blocker 256x256x256"},       // 0x29ec7f5e
	711955974:   {CloserPlayerBlocker, "Player Blocker 64x2x32"},           // 0x2a6f9606
	728794582:   {CloserDoor, "Human Brutalist Door Top B MP"},             // 0x2b7085d6
	731035848:   {CloserDoor, "Forerunner Door Static MP"},                 // 0x2b92b8c8
	812102300:   {CloserDoor, "Wooden Door MP"},                            // 0x3067b29c
	812349883:   {CloserTeamBlocker, "Team Blocker 64x16x16"},              // 0x306b79bb
	832201110:   {CloserDoor, "Human Brutalist Door Bottom B MP"},          // 0x319a6196
	836904696:   {CloserDoor, "Welded Security Door"},                      // 0x31e226f8
	873146006:   {CloserPlayerBlocker, "Player Blocker 64x16x16"},          // 0x340b2696
	906930433:   {CloserUniversalBlocker, "Universal Blocker 16x2x8"},      // 0x360ea901
	914504198:   {CloserPlayerBlocker, "Player Blocker 2x2x2"},             // 0x36823a06
	928931228:   {CloserTeamBlocker, "Team Blocker 32x32x32"},              // 0x375e5d9c
	959678830:   {CloserDoor, "Forerunner Door Medium MP"},                 // 0x3933896e
	973538166:   {CloserTeamBlocker, "Team Blocker 16x16x16"},              // 0x3a070376
	1032218150:  {CloserTeamBlocker, "Team Blocker 64x16x16"},              // 0x3d866626
	1048384104:  {CloserPlayerBlocker, "Player Blocker 16x4x4"},            // 0x3e7d1268
	1089546926:  {CloserUniversalBlocker, "Universal Blocker 256x32x128"},  // 0x40f12aae
	1135224796:  {CloserDoor, "Opal Unrefined Door D MP"},                  // 0x43aa27dc
	1140941380:  {CloserDoor, "Opal Unrefined Door E"},                     // 0x44016244
	1184897444:  {CloserTeamBlocker, "Team Blocker 16x4x4"},                // 0x46a019a4
	1210572661:  {CloserGate, "Iron Gate"},                                 // 0x4827df75
	1219126943:  {CloserGate, "Chain link Fence Gate"},                     // 0x48aa669f
	1251050275:  {CloserUniversalBlocker, "Universal Blocker 256x2x64"},    // 0x4a918323
	1252397759:  {CloserTeamBlocker, "Team Blocker 128x32x32"},             // 0x4aa612bf
	1316554231:  {CloserTeamBlocker, "Team Blocker 2x2x2"},                 // 0x4e7905f7
	1321973632:  {CloserTeamBlocker, "Team Blocker 8x32x4"},                // 0x4ecbb780
	1337005876:  {CloserTeamBlocker, "Team Blocker 32x8x8"},                // 0x4fb11734
	1390657894:  {CloserPlayerBlocker, "Player Blocker 64x32x32"},          // 0x52e3c166
	1447093313:  {CloserDoor, "Human Brutalist Door Top A MP"},             // 0x5640e441
	1541665944:  {CloserGate, "Chain link Fence Gate MP"},                  // 0x5be3f498
	1546847002:  {CloserUniversalBlocker, "Universal Blocker 64x16x16"},    // 0x5c33031a
	1567265114:  {CloserDoor, "Human Brutalist Door A"},                    // 0x5d6a915a
	1583471165:  {CloserUniversalBlocker, "Universal Blocker 32x32x16"},    // 0x5e61da3d
	1622837419:  {CloserBarrier, "Concrete Barrier Long"},                  // 0x60ba88ab
	1624681032:  {CloserPlayerBlocker, "Player Blocker 128x128x128"},       // 0x60d6aa48
	1640301935:  {CloserDoor, "UNSC Vehicle Door"},                         // 0x61c5056f
	1640567645:  {CloserUniversalBlocker, "Universal Blocker 128x2x64"},    // 0x61c9135d
	1664937520:  {CloserPlayerBlocker, "Player Blocker 64x16x16"},          // 0x633cee30
	1664980146:  {CloserDoor, "Covenant Spartan Door"},                     // 0x633d94b2
	1697458031:  {CloserPlayerBlocker, "Player Blocker 128x2x64"},          // 0x652d276f
	1735640563:  {CloserTeamBlocker, "Team Blocker 4x4x4"},                 // 0x6773c5f3
	1758669707:  {CloserDoor, "Human Brutalist Door Bottom A"},             // 0x68d32b8b
	1772410041:  {CloserUniversalBlocker, "Universal Blocker 16x16x16"},    // 0x69a4d4b9
	1775719222:  {CloserUniversalBlocker, "Universal Blocker 128x32x32"},   // 0x69d75336
	1794131831:  {CloserDoor, "Human Brutalist Door Bottom B"},             // 0x6af04777
	1857035317:  {CloserDoor, "Welded Security Door MP"},                   // 0x6eb01c35
	1898734760:  {CloserDoor, "Opal Unrefined Door B MP"},                  // 0x712c64a8
	1968330654:  {CloserPlayerBlocker, "Player Blocker 32x8x8"},            // 0x7552579e
	2019687498:  {CloserGate, "Gates Commercial District B MP"},            // 0x7861fc4a
	2065109822:  {CloserPlayerBlocker, "Player Blocker 16x16x16"},          // 0x7b17133e
	2081381999:  {CloserPlayerBlocker, "Player Blocker 128x32x32"},         // 0x7c0f5e6f
	2109055802:  {CloserDoor, "High Charity Door"},                         // 0x7db5a33a
	2115624840:  {CloserUniversalBlocker, "Universal Blocker 64x2x32"},     // 0x7e19df88
}
