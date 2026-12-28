// Package vec1 adds the vector search of the SQLite authors
// (https://sqlite.org/vec1) to every connection opened by the driver.
// vec1.c is an unchanged copy, vendor.sh takes a newer one.
package vec1

/*
#cgo CFLAGS: -O3 -DNDEBUG -DVEC1_STATIC
// Apple deprecates automatic extensions of its own SQLite, this is another one.
#cgo CFLAGS: -Wno-deprecated-declarations
#cgo darwin LDFLAGS: -Wl,-undefined,dynamic_lookup

int sqlite3_vec1_extra_init(const char *unused);
*/
import "C"

import (
	"fmt"

	_ "github.com/tailscale/sqlite/cgoregister" // SQLite itself
)

func init() {
	if code := C.sqlite3_vec1_extra_init(nil); code != 0 {
		panic(fmt.Errorf("register vec1: SQLite error %d", int(code)))
	}
}
