package codec

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/adraffy/go-ens-normalize/util"
)

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// the embedded binaries must be rebuilt (go generate ./...) when the data changes
func TestBinariesUpToDate(t *testing.T) {
	var spec Spec
	readJSON(t, "../../compress/data/spec.json", &spec)
	var nf NF
	readJSON(t, "../../compress/data/nf.json", &nf)
	specEnc, err := EncodeSpec(&spec)
	if err != nil {
		t.Fatal(err)
	}
	nfEnc, err := EncodeNF(&nf)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		path string
		enc  *Encoder
	}{
		{"../../ensip15/spec.bin", specEnc},
		{"../../nf/nf.bin", nfEnc},
	} {
		b, err := OptimalMagic(x.enc.Symbols).Encode(x.enc.Symbols)
		if err != nil {
			t.Fatal(err)
		}
		old, err := os.ReadFile(x.path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(b, old) {
			t.Errorf("%s is out of date: run go generate ./...", x.path)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 100 {
		symbols := make([]int, 1+r.IntN(500))
		for i := range symbols {
			symbols[i] = r.IntN(1 << r.IntN(21))
		}
		magic := OptimalMagic(symbols)
		b, err := magic.Encode(symbols)
		if err != nil {
			t.Fatal(err)
		}
		d := util.NewDecoder(b)
		for i, x := range symbols {
			if y := d.ReadUnsigned(); x != y {
				t.Fatalf("symbol %d: expected %d, got %d (%v)", i, x, y, magic.Widths)
			}
		}
		d.AssertEOF()
	}
}

func TestEncoder(t *testing.T) {
	var e Encoder
	set := []int{9, 1, 2, 3, 7, 0x10FFFF, 5, 6}
	e.Unique(set)
	e.String("Raffy💩")
	e.Tree([][]int{{1, 2}, {1}, {3, 4, 5}, {1, 3}})
	b, err := Magic{Widths: []int{1, 4, 21}}.Encode(e.Symbols)
	if err != nil {
		t.Fatal(err)
	}
	d := util.NewDecoder(b)
	if v := d.ReadSortedUnique(); !slices.Equal(v, []int{1, 2, 3, 5, 6, 7, 9, 0x10FFFF}) {
		t.Errorf("unique: %v", v)
	}
	if s := d.ReadString(); s != "Raffy💩" {
		t.Errorf("string: %q", s)
	}
	// tree: leaves then children, recursively
	var seqs [][]int
	var read func(prefix []int)
	read = func(prefix []int) {
		for _, x := range d.ReadSortedAscending(d.ReadUnsigned()) {
			seqs = append(seqs, append(slices.Clone(prefix), x))
		}
		for _, x := range d.ReadSortedAscending(d.ReadUnsigned()) {
			read(append(slices.Clone(prefix), x))
		}
	}
	read(nil)
	d.AssertEOF()
	if len(seqs) != 4 {
		t.Errorf("tree: %v", seqs)
	}
}

func TestOptimalMagic(t *testing.T) {
	symbols := []int{0, 0, 0, 1, 2, 3, 100, 1000, 70000}
	best := OptimalMagic(symbols)
	b, _ := best.Encode(symbols)
	// compare with every list of up to 4 widths
	var search func(prev int, widths []int)
	search = func(prev int, widths []int) {
		if len(widths) > 0 {
			if c, err := (Magic{widths}).Encode(symbols); err == nil && len(c) < len(b) {
				t.Errorf("%v (%d bytes) beats %v (%d bytes)", widths, len(c), best.Widths, len(b))
			}
		}
		if len(widths) == 4 {
			return
		}
		for w := prev + 1; w <= 18; w++ {
			search(w, append(slices.Clone(widths), w))
		}
	}
	search(0, nil)
}
