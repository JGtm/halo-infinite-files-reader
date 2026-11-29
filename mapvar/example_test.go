package mapvar_test

import (
	"fmt"
	"log"
	"os"

	"github.com/JGtm/halo-infinite-files-reader/mapvar"
)

// Decode a Forge map variant (a `.mvar` file downloaded from the Halo UGC service) and read what
// each placed object carries: position, per-axis scale, Forge mode, and the variant's sun.
func ExampleParse() {
	buf, err := os.ReadFile("map.mvar")
	if err != nil {
		log.Fatal(err)
	}
	v, err := mapvar.Parse(buf)
	if err != nil {
		log.Fatal(err)
	}
	for _, o := range v.Objects {
		if o.Scale != nil && o.ModeForge == mapvar.ModeForgeTelescopique {
			fmt.Printf("object %d at %+v, scaled %+v\n", o.Index, o.Pos, *o.Scale)
		}
	}
	if l := v.Lighting; l != nil && l.SunDirection != nil {
		fmt.Printf("sun: yaw %.1f, pitch %.1f degrees\n", l.SunDirection.Yaw, l.SunDirection.Pitch)
	}
}
