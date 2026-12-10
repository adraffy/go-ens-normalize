package ensip15

import (
	"fmt"

	"github.com/adraffy/go-ens-normalize/util"
)

// Group is a set of characters that can be used together in a label,
// usually a script, eg. "Latin" or "Restricted[Bopo]".
type Group struct {
	index         int
	name          string
	restricted    bool
	cmWhitelisted bool
	primary       util.RuneSet
	secondary     util.RuneSet
}

// Name is the group's name without "Restricted[...]", eg. "Bopo".
func (g *Group) Name() string {
	return g.name
}

// String is the group's type in messages, eg. "Latin" or "Restricted[Bopo]".
func (g *Group) String() string {
	if g.restricted {
		return fmt.Sprintf("Restricted[%s]", g.name)
	}
	return g.name
}

// IsRestricted is true if the group can't be mixed with anything.
func (g *Group) IsRestricted() bool {
	return g.restricted
}

// IsCMWhitelisted is true if the group only allows precomposed combining
// marks (and skips the non-spacing mark checks).
func (g *Group) IsCMWhitelisted() bool {
	return g.cmWhitelisted
}

// Primary is the group's own characters.
func (g *Group) Primary() util.RuneSet {
	return g.primary
}

// Secondary is the characters the group shares with others.
func (g *Group) Secondary() util.RuneSet {
	return g.secondary
}

// Contains is true if cp is valid in the group.
func (g *Group) Contains(cp rune) bool {
	return g.primary.Contains(cp) || g.secondary.Contains(cp)
}

// FindGroup returns the group with this name (without "Restricted[...]"), or nil.
func (l *ENSIP15) FindGroup(name string) *Group {
	for _, g := range l.groups {
		if g.name == name {
			return g
		}
	}
	return nil
}

func decodeGroups(d *util.Decoder) (ret []*Group) {
	for {
		name := d.ReadString()
		if len(name) == 0 {
			break
		}
		bits := d.ReadUnsigned()
		ret = append(ret, &Group{
			index:         len(ret),
			name:          name,
			restricted:    (bits & 1) != 0,
			cmWhitelisted: (bits & 2) != 0,
			primary:       util.NewRuneSetFromInts(d.ReadUnique()),
			secondary:     util.NewRuneSetFromInts(d.ReadUnique()),
		})
	}
	return ret
}

// determineGroup returns the first group (in spec order) that has every
// character. unique is the label's distinct characters, in order.
func (l *ENSIP15) determineGroup(unique, chars []rune) (*Group, error) {
	groups := l.groups
	var buf []*Group
	for _, cp := range unique {
		next := buf[:0]
		for _, g := range groups {
			if g.Contains(cp) {
				next = append(next, g)
			}
		}
		if len(next) == 0 {
			if !l.anyGroupContains(cp) {
				return nil, l.errorDisallowed(cp)
			}
			return nil, l.errorGroupMember(groups[0], cp, chars)
		}
		if len(next) == 1 {
			return next[0], nil
		}
		// next can't alias l.groups, and filtering in place is safe
		groups, buf = next, next
	}
	return groups[0], nil
}

func (l *ENSIP15) anyGroupContains(cp rune) bool {
	for _, g := range l.groups {
		if g.Contains(cp) {
			return true
		}
	}
	return false
}

// checkGroup checks that every character is in the group and, for a group
// without a combining mark whitelist, the combining mark rules.
func (l *ENSIP15) checkGroup(g *Group, chars []rune) error {
	for _, cp := range chars {
		if !g.Contains(cp) {
			return l.errorGroupMember(g, cp, chars)
		}
	}
	if g.cmWhitelisted {
		return nil
	}
	// a combining mark takes the script of its base (UAX-24), so the base
	// must be one of the group's own characters, not one it shares
	// (eg. Arabic "-" + U+064B). chars[0] can't be a combining mark.
	base := chars[0]
	for _, cp := range chars[1:] {
		if !l.combiningMarks.Contains(cp) {
			base = cp
		} else if !g.primary.Contains(base) {
			return newPlacementError(ErrCMInvalidBase, "combining mark on non-%s: \"%s + %s\"", g, l.SafeImplode([]rune{base}), l.SafeImplode([]rune{cp}))
		}
	}
	decomposed := l.nf.NFD(chars)
	e := len(decomposed)
	for i := 1; i < e; i++ {
		if !l.nonSpacingMarks.Contains(decomposed[i]) {
			continue
		}
		j := i + 1
		for ; j < e; j++ {
			cp := decomposed[j]
			if !l.nonSpacingMarks.Contains(cp) {
				break
			}
			for k := i; k < j; k++ {
				if decomposed[k] == cp {
					return newError(ErrNSMDuplicate, "duplicate non-spacing marks: %s", l.SafeCodepoint(cp))
				}
			}
		}
		if n := j - i; n > l.maxNonSpacingMarks {
			return newError(ErrNSMExcessive, "excessive non-spacing marks: %s (%d/%d)", l.quoted(decomposed[i-1:j], -1), n, l.maxNonSpacingMarks)
		}
		i = j
	}
	return nil
}
