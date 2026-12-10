package ensip15

import (
	"testing"
	"unicode/utf8"
)

func FuzzNormalize(f *testing.F) {
	for _, s := range []string{"raffy.eth", "RaFFY🚴‍♂️.eTh", "x̂", "ب-ًب", "€100", "a..b", "İzmir", "1⃣2⃣", "ξ"} {
		f.Add(s)
	}
	l := Shared()
	f.Fuzz(func(t *testing.T, name string) {
		if !utf8.ValidString(name) {
			return
		}
		norm, err := l.Normalize(name)
		beau, err2 := l.Beautify(name)
		if (err == nil) != (err2 == nil) {
			t.Fatalf("%q: normalize %v, beautify %v", name, err, err2)
		}
		if err != nil {
			return
		}
		// normalized names are fixed points, and beautified names normalize back
		if again, err := l.Normalize(norm); err != nil || again != norm {
			t.Fatalf("%q: not idempotent: %q => %q %v", name, norm, again, err)
		}
		if again, err := l.Normalize(beau); err != nil || again != norm {
			t.Fatalf("%q: beautified %q normalizes to %q %v", name, beau, again, err)
		}
	})
}
