package ensip15

import (
	"slices"

	"github.com/adraffy/go-ens-normalize/util"
)

// Whole is a set of characters that look alike across groups.
type Whole struct {
	valid    util.RuneSet
	confused util.RuneSet
	// cp => groups (outside the groups that have cp) with a lookalike of cp
	complements map[rune][]*Group
}

// Valid is the whole's characters that are allowed to be confused.
func (w *Whole) Valid() util.RuneSet {
	return w.valid
}

// Confused is the whole's characters that make a label whole-script confusable.
func (w *Whole) Confused() util.RuneSet {
	return w.confused
}

// uniqueWhole marks a character that is in exactly one group and no whole:
// a label with one can't be whole-script confusable.
var uniqueWhole = &Whole{}

func decodeWholes(d *util.Decoder) (wholes []*Whole) {
	for {
		confused := util.NewRuneSetFromInts(d.ReadUnique())
		if confused.Size() == 0 {
			break
		}
		valid := util.NewRuneSetFromInts(d.ReadUnique())
		wholes = append(wholes, &Whole{
			valid:       valid,
			confused:    confused,
			complements: make(map[rune][]*Group),
		})
	}
	return wholes
}

// makeWholeMap maps each character that can make a label whole-script
// confusable to its whole, and each unique character to uniqueWhole.
func makeWholeMap(wholes []*Whole, groups []*Group) map[rune]*Whole {
	wholeValid := make(map[rune]bool)
	for _, w := range wholes {
		for cp := range w.valid.All() {
			wholeValid[cp] = true
		}
	}
	m := make(map[rune]*Whole)
	for _, w := range wholes {
		members := append(w.valid.ToArray(), w.confused.ToArray()...)
		slices.Sort(members)
		used := false
		for _, cp := range members {
			if !wholeValid[cp] {
				m[cp] = w
				used = true
			}
		}
		if !used {
			continue
		}
		// connect the groups that share each member into extents
		type extent struct {
			groups []*Group
			cps    []rune
		}
		var extents []*extent
		for _, cp := range members {
			var gs []*Group
			for _, g := range groups {
				if g.Contains(cp) {
					gs = append(gs, g)
				}
			}
			i := slices.IndexFunc(extents, func(x *extent) bool {
				return slices.ContainsFunc(gs, func(g *Group) bool { return slices.Contains(x.groups, g) })
			})
			if i < 0 {
				i = len(extents)
				extents = append(extents, &extent{})
			}
			ext := extents[i]
			ext.cps = append(ext.cps, cp)
			for _, g := range gs {
				if !slices.Contains(ext.groups, g) {
					ext.groups = append(ext.groups, g)
				}
			}
		}
		// complement: every group of the whole outside the extent, in order of appearance
		for _, ext := range extents {
			var comp []*Group
			for _, x := range extents {
				for _, g := range x.groups {
					if !slices.Contains(ext.groups, g) && !slices.Contains(comp, g) {
						comp = append(comp, g)
					}
				}
			}
			for _, cp := range ext.cps {
				w.complements[cp] = comp
			}
		}
	}
	// characters in exactly one group, and no whole
	count := make(map[rune]int)
	for _, g := range groups {
		for cp := range g.primary.All() {
			count[cp]++
		}
		for cp := range g.secondary.All() {
			count[cp]++
		}
	}
	for cp, n := range count {
		if _, ok := m[cp]; !ok && n == 1 {
			m[cp] = uniqueWhole
		}
	}
	return m
}

func (l *ENSIP15) checkWhole(group *Group, unique []rune) error {
	var maker []*Group
	var shared []rune
	for _, cp := range unique {
		w := l.wholeMap[cp]
		switch {
		case w == uniqueWhole:
			return nil
		case w != nil:
			comp := w.complements[cp]
			if maker == nil {
				maker = slices.Clone(comp)
			} else {
				maker = slices.DeleteFunc(maker, func(g *Group) bool { return !slices.Contains(comp, g) })
			}
			if len(maker) == 0 {
				return nil
			}
		default:
			shared = append(shared, cp)
		}
	}
	for _, other := range maker {
		if !slices.ContainsFunc(shared, func(cp rune) bool { return !other.Contains(cp) }) {
			return newError(ErrWholeConfusable, "whole-script confusable: %s/%s", group, other)
		}
	}
	return nil
}
