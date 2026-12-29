package four

import "flag"

// long asks for the comparisons over a million games a size, run by hand before a release.
var long = flag.Bool("long", false, "compare the two makings of the rules over a million games a size")
