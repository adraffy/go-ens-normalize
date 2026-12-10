package codec

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Spec is spec.json from ens-normalize-derive.
type Spec struct {
	Created  string         `json:"created"`
	Unicode  string         `json:"unicode"`
	CLDR     string         `json:"cldr"`
	Escape   []int          `json:"escape"`
	Ignored  []int          `json:"ignored"`
	CM       []int          `json:"cm"`
	NSM      []int          `json:"nsm"`
	NSMMax   int            `json:"nsm_max"`
	NFCCheck []int          `json:"nfc_check"`
	Fenced   []Pair[string] `json:"fenced"`
	Mapped   []Pair[[]int]  `json:"mapped"`
	Groups   []Group        `json:"groups"`
	Emoji    [][]int        `json:"emoji"`
	Wholes   []Whole        `json:"wholes"`
}

// Group is a group in spec.json.
type Group struct {
	Name       string `json:"name"`
	Restricted bool   `json:"restricted"`
	Primary    []int  `json:"primary"`
	Secondary  []int  `json:"secondary"`
	// CM is the combining mark whitelist. A group with a whitelist (even an
	// empty one) skips the non-spacing mark checks.
	CM *[]int `json:"cm"`
}

// Whole is a set of whole-script confusables in spec.json.
type Whole struct {
	Valid    []int `json:"valid"`
	Confused []int `json:"confused"`
}

// NF is nf.json from ens-normalize-derive.
type NF struct {
	Created    string        `json:"created"`
	Unicode    string        `json:"unicode"`
	Ranks      [][]int       `json:"ranks"`
	Exclusions []int         `json:"exclusions"`
	Decomp     []Pair[[]int] `json:"decomp"`
	QC         []int         `json:"qc"`
}

// Pair is a JSON [codepoint, value] tuple.
type Pair[T any] struct {
	CP    int
	Value T
}

func (p *Pair[T]) UnmarshalJSON(b []byte) error {
	var v []json.RawMessage
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if len(v) != 2 {
		return fmt.Errorf("expected pair: %s", b)
	}
	if err := json.Unmarshal(v[0], &p.CP); err != nil {
		return err
	}
	return json.Unmarshal(v[1], &p.Value)
}

// GroupFlags packs a group's booleans: 1 = restricted, 2 = has a CM whitelist.
func GroupFlags(g Group) int {
	flags := 0
	if g.Restricted {
		flags |= 1
	}
	if g.CM != nil {
		flags |= 2
	}
	return flags
}

// EncodeSpec returns the symbols of spec.bin.
func EncodeSpec(spec *Spec) (*Encoder, error) {
	e := &Encoder{}
	e.Unique(spec.Escape)
	e.Unique(spec.Ignored)
	e.Unique(spec.CM)
	e.Symbol(spec.NSMMax)
	e.Unique(spec.NSM)
	e.Unique(spec.NFCCheck)

	fenced := slices.Clone(spec.Fenced)
	slices.SortFunc(fenced, func(a, b Pair[string]) int { return cmp.Compare(a.CP, b.CP) })
	e.Symbol(len(fenced))
	e.SortedAscending(pairKeys(fenced))
	for _, x := range fenced {
		e.String(x.Value)
	}

	// mapped, bucketed by output length: keys, then one column per output position
	mapped := slices.Clone(spec.Mapped)
	slices.SortFunc(mapped, func(a, b Pair[[]int]) int { return cmp.Compare(a.CP, b.CP) })
	var widths []int
	buckets := make(map[int][]Pair[[]int])
	for _, x := range mapped {
		n := len(x.Value)
		if n == 0 {
			return nil, fmt.Errorf("empty mapping: %X", x.CP)
		}
		if _, ok := buckets[n]; !ok {
			widths = append(widths, n)
		}
		buckets[n] = append(buckets[n], x)
	}
	for _, w := range widths {
		v := buckets[w]
		e.Symbol(w)
		e.Unique(pairKeys(v))
		for i := range w {
			col := make([]int, len(v))
			for j, x := range v {
				col[j] = x.Value[i]
			}
			e.UnsortedDeltas(col)
		}
	}
	e.Symbol(0)

	for _, g := range spec.Groups {
		if g.Name == "" {
			return nil, fmt.Errorf("unnamed group")
		}
		e.String(g.Name)
		e.Symbol(GroupFlags(g))
		e.Unique(g.Primary)
		e.Unique(g.Secondary)
	}
	e.String("")

	e.Tree(spec.Emoji)

	for i, w := range spec.Wholes {
		if len(w.Confused) == 0 {
			return nil, fmt.Errorf("whole %d has no confused characters", i)
		}
		e.Unique(w.Confused)
		e.Unique(w.Valid)
	}
	e.Unique(nil)
	return e, nil
}

// EncodeNF returns the symbols of nf.bin.
func EncodeNF(nf *NF) (*Encoder, error) {
	e := &Encoder{}
	version, _, _ := strings.Cut(nf.Unicode, " ")
	e.String(version)
	e.Unique(nf.Exclusions)
	e.Unique(nf.QC)

	decomp := slices.Clone(nf.Decomp)
	slices.SortFunc(decomp, func(a, b Pair[[]int]) int { return cmp.Compare(a.CP, b.CP) })
	var decomp1, decomp2 []Pair[[]int]
	for _, x := range decomp {
		switch len(x.Value) {
		case 1:
			decomp1 = append(decomp1, x)
		case 2:
			decomp2 = append(decomp2, x)
		default:
			return nil, fmt.Errorf("expected 1 or 2 codepoints: %X", x.CP)
		}
	}
	e.Unique(pairKeys(decomp1))
	e.UnsortedDeltas(column(decomp1, 0))
	e.Unique(pairKeys(decomp2))
	e.UnsortedDeltas(column(decomp2, 0))
	e.UnsortedDeltas(column(decomp2, 1))

	for i, v := range nf.Ranks {
		if len(v) == 0 {
			return nil, fmt.Errorf("empty rank: %d", i)
		}
		e.Unique(v)
	}
	e.Unique(nil)
	return e, nil
}

func pairKeys[T any](v []Pair[T]) []int {
	keys := make([]int, len(v))
	for i, x := range v {
		keys[i] = x.CP
	}
	return keys
}

func column(v []Pair[[]int], i int) []int {
	col := make([]int, len(v))
	for j, x := range v {
		col[j] = x.Value[i]
	}
	return col
}
