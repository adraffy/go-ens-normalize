package ensip15

import (
	"maps"
	"slices"

	"github.com/adraffy/go-ens-normalize/nf"
	"github.com/adraffy/go-ens-normalize/util"
)

// ShouldEscape returns the codepoints that are printed as {XX} in messages.
func (l *ENSIP15) ShouldEscape() util.RuneSet {
	return l.shouldEscape
}

// Ignored returns the codepoints that are removed.
func (l *ENSIP15) Ignored() util.RuneSet {
	return l.ignored
}

// GetMapped returns what cp maps to, or nil.
func (l *ENSIP15) GetMapped(cp rune) []rune {
	return slices.Clone(l.mapped[cp])
}

// Mapped returns every mapping.
func (l *ENSIP15) Mapped() map[rune][]rune {
	m := make(map[rune][]rune, len(l.mapped))
	for k, v := range l.mapped {
		m[k] = slices.Clone(v)
	}
	return m
}

// Fenced returns the characters that can't be leading, trailing or adjacent, with their names.
func (l *ENSIP15) Fenced() map[rune]string {
	return maps.Clone(l.fenced)
}

// CombiningMarks returns the combining marks.
func (l *ENSIP15) CombiningMarks() util.RuneSet {
	return l.combiningMarks
}

// Wholes returns the sets of whole-script confusables.
func (l *ENSIP15) Wholes() []*Whole {
	return slices.Clone(l.wholes)
}

// Groups returns the groups in spec order (the order that names a label's type).
func (l *ENSIP15) Groups() (v []*Group) {
	return slices.Clone(l.groups)
}

// Emojis returns every emoji, sorted.
func (l *ENSIP15) Emojis() (v []EmojiSequence) {
	return slices.Clone(l.emojis)
}

// ASCIIGroup is the type of a label that is only ASCII.
func (l *ENSIP15) ASCIIGroup() *Group {
	return l._ASCII
}

// EmojiGroup is the type of a label that is only emoji.
func (l *ENSIP15) EmojiGroup() *Group {
	return l._EMOJI
}

// NF returns the Unicode normalizer.
func (l *ENSIP15) NF() *nf.NF {
	return l.nf
}
