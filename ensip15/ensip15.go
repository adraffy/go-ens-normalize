// Package ensip15 implements ENS name normalization (ENSIP-15).
// https://docs.ens.domains/ensip/15
package ensip15

import (
	_ "embed"
	"slices"

	"github.com/adraffy/go-ens-normalize/nf"
	"github.com/adraffy/go-ens-normalize/util"
)

//go:embed spec.bin
var compressed []byte

// ENSIP15 is a normalizer. It is safe for concurrent use.
type ENSIP15 struct {
	nf                 *nf.NF
	shouldEscape       util.RuneSet
	ignored            util.RuneSet
	combiningMarks     util.RuneSet
	nonSpacingMarks    util.RuneSet
	maxNonSpacingMarks int
	nfcCheck           util.RuneSet
	fenced             map[rune]string
	mapped             map[rune][]rune
	groups             []*Group
	emojis             []EmojiSequence
	emojiRoot          *emojiNode
	possiblyValid      util.RuneSet
	wholes             []*Whole
	wholeMap           map[rune]*Whole
	_GREEK             *Group
	_ASCII             *Group
	_EMOJI             *Group
}

func decodeNamedCodepoints(d *util.Decoder) map[rune]string {
	ret := make(map[rune]string)
	for _, cp := range d.ReadSortedAscending(d.ReadUnsigned()) {
		ret[rune(cp)] = d.ReadString()
	}
	return ret
}

func decodeMapped(d *util.Decoder) map[rune][]rune {
	ret := make(map[rune][]rune)
	for {
		w := d.ReadUnsigned()
		if w == 0 {
			break
		}
		keys := d.ReadSortedUnique()
		n := len(keys)
		m := make([][]rune, n)
		for i := range n {
			m[i] = make([]rune, w)
		}
		for j := range w {
			v := d.ReadUnsortedDeltas(n)
			for i := range n {
				m[i][j] = rune(v[i])
			}
		}
		for i := range n {
			ret[rune(keys[i])] = m[i]
		}
	}
	return ret
}

// New decodes the embedded spec. Use Shared() unless you need a separate instance.
func New() *ENSIP15 {
	d := util.NewDecoder(compressed)
	l := ENSIP15{}
	l.nf = nf.New()
	l.shouldEscape = util.NewRuneSetFromInts(d.ReadUnique())
	l.ignored = util.NewRuneSetFromInts(d.ReadUnique())
	l.combiningMarks = util.NewRuneSetFromInts(d.ReadUnique())
	l.maxNonSpacingMarks = d.ReadUnsigned()
	l.nonSpacingMarks = util.NewRuneSetFromInts(d.ReadUnique())
	l.nfcCheck = util.NewRuneSetFromInts(d.ReadUnique())
	l.fenced = decodeNamedCodepoints(d)
	l.mapped = decodeMapped(d)
	l.groups = decodeGroups(d)
	l.emojis = decodeEmojis(d, nil)
	l.wholes = decodeWholes(d)
	d.AssertEOF()

	slices.SortFunc(l.emojis, func(a, b EmojiSequence) int {
		return compareRunes(a.normalized, b.normalized)
	})
	l.emojiRoot = makeEmojiTree(l.emojis)
	l.wholeMap = makeWholeMap(l.wholes, l.groups)

	// every codepoint that can appear in a valid label, including NFD parts
	possiblyValid := make(map[rune]bool)
	for _, g := range l.groups {
		for _, set := range []util.RuneSet{g.primary, g.secondary} {
			for cp := range set.All() {
				possiblyValid[cp] = true
			}
		}
	}
	union := util.NewRuneSetFromKeys(possiblyValid)
	for cp := range union.All() {
		for _, x := range l.nf.NFD([]rune{cp}) {
			possiblyValid[x] = true
		}
	}
	l.possiblyValid = util.NewRuneSetFromKeys(possiblyValid)

	l._GREEK = l.FindGroup("Greek")
	l._ASCII = &Group{
		index:   -1,
		name:    "ASCII",
		primary: l.possiblyValid.Filter(func(cp rune) bool { return cp < 0x80 }),
	}
	l._EMOJI = &Group{
		index: -1,
		name:  "Emoji",
	}
	return &l
}

// Normalize returns the normalized name, or an *InvalidLabelError.
func (l *ENSIP15) Normalize(name string) (string, error) {
	return l.transform(
		name,
		l.nf.NFC,
		func(e EmojiSequence) []rune { return e.normalized },
		func(tokens []OutputToken) (string, error) {
			cps := FlattenTokens(tokens)
			if _, err := l.checkValidLabel(cps, tokens); err != nil {
				return "", err
			}
			return string(cps), nil
		},
	)
}

// Beautify is like Normalize, but emoji keep FE0F, and ξ becomes Ξ in labels
// that aren't Greek.
func (l *ENSIP15) Beautify(name string) (string, error) {
	return l.transform(
		name,
		l.nf.NFC,
		func(e EmojiSequence) []rune { return e.beautified },
		func(tokens []OutputToken) (string, error) {
			cps := FlattenTokens(tokens)
			g, err := l.checkValidLabel(cps, tokens)
			if err != nil {
				return "", err
			}
			if g != l._GREEK {
				for i, x := range cps {
					if x == xiSmall {
						cps[i] = xiCapital
					}
				}
			}
			return string(cps), nil
		},
	)
}

// NormalizeFragment maps and normalizes (NFC, or NFD if decompose) part of
// a name without validating it, eg. for substring search. It only fails on
// disallowed characters.
func (l *ENSIP15) NormalizeFragment(frag string, decompose bool) (string, error) {
	nf := l.nf.NFC
	if decompose {
		nf = l.nf.NFD
	}
	return l.transform(
		frag,
		nf,
		func(e EmojiSequence) []rune { return e.normalized },
		func(tokens []OutputToken) (string, error) {
			return string(FlattenTokens(tokens)), nil
		},
	)
}

func (l *ENSIP15) transform(
	name string,
	nf func([]rune) []rune,
	ef func(EmojiSequence) []rune,
	normalizer func(tokens []OutputToken) (string, error),
) (string, error) {
	labels := Split(name)
	for i, label := range labels {
		cps := []rune(label)
		tokens, err := l.outputTokenize(cps, nf, ef)
		if err == nil {
			var norm string
			if norm, err = normalizer(tokens); err == nil {
				labels[i] = norm
				continue
			}
		}
		return "", l.invalidLabel(i, len(labels), label, err)
	}
	return Join(labels), nil
}

func (l *ENSIP15) invalidLabel(index, count int, label string, err error) *InvalidLabelError {
	msg := err.Error()
	if count > 1 {
		msg = "Invalid label " + l.quoted([]rune(label), 63) + ": " + msg
	}
	return &InvalidLabelError{Index: index, Label: label, Err: err, msg: msg}
}

// Label is one label of a name, from Labels.
type Label struct {
	Input  string // the label as it was input
	Output string // the normalized label, if valid
	// Group is the label's type: a group from the spec, or ASCIIGroup() or
	// EmojiGroup(). Group.String() is eg. "Latin", "Common" or "Restricted[Bopo]".
	Group *Group
	Err   *InvalidLabelError // why the label is invalid, or nil
}

// Labels normalizes each label of a name separately. Unlike Normalize, it
// doesn't stop at the first invalid label.
func (l *ENSIP15) Labels(name string) []Label {
	labels := Split(name)
	ret := make([]Label, len(labels))
	for i, label := range labels {
		ret[i].Input = label
		tokens, err := l.outputTokenize([]rune(label), l.nf.NFC, func(e EmojiSequence) []rune { return e.normalized })
		if err == nil {
			cps := FlattenTokens(tokens)
			var g *Group
			if g, err = l.checkValidLabel(cps, tokens); err == nil {
				ret[i].Output = string(cps)
				ret[i].Group = g
				continue
			}
		}
		ret[i].Err = l.invalidLabel(i, len(labels), label, err)
	}
	return ret
}

func checkLeadingUnderscore(cps []rune) error {
	allowed := true
	for _, cp := range cps {
		if allowed {
			allowed = cp == underscore
		} else if cp == underscore {
			return newError(ErrLeadingUnderscore, "%s", ErrLeadingUnderscore)
		}
	}
	return nil
}

func checkLabelExtension(cps []rune) error {
	if len(cps) >= 4 && cps[2] == hyphen && cps[3] == hyphen {
		return newError(ErrInvalidLabelExtension, "invalid label extension: \"%s\"", string(cps[:4]))
	}
	return nil
}

func (l *ENSIP15) checkCombiningMarks(tokens []OutputToken) error {
	for i, x := range tokens {
		if x.Emoji == nil {
			cp := x.Codepoints[0]
			if l.combiningMarks.Contains(cp) {
				if i == 0 {
					return newPlacementError(ErrCMLeading, "leading combining mark")
				}
				return newPlacementError(ErrCMAfterEmoji, "emoji + combining mark: \"%s + %s\"", string(tokens[i-1].Codepoints), l.SafeImplode([]rune{cp}))
			}
		}
	}
	return nil
}

func (l *ENSIP15) checkFenced(cps []rune) error {
	if name, ok := l.fenced[cps[0]]; ok {
		return newPlacementError(ErrFencedLeading, "leading %s", name)
	}
	n := len(cps)
	lastPos := -1
	var lastName string
	for i := 1; i < n; i++ {
		if name, ok := l.fenced[cps[i]]; ok {
			if lastPos == i {
				return newPlacementError(ErrFencedAdjacent, "%s + %s", lastName, name)
			}
			lastPos = i + 1
			lastName = name
		}
	}
	if lastPos == n {
		return newPlacementError(ErrFencedTrailing, "trailing %s", lastName)
	}
	return nil
}

func (l *ENSIP15) checkValidLabel(cps []rune, tokens []OutputToken) (*Group, error) {
	if len(cps) == 0 {
		return nil, newError(ErrEmptyLabel, "%s", ErrEmptyLabel)
	}
	if err := checkLeadingUnderscore(cps); err != nil {
		return nil, err
	}
	hasEmoji := len(tokens) > 1 || tokens[0].Emoji != nil
	if !hasEmoji && isASCII(cps) {
		if err := checkLabelExtension(cps); err != nil {
			return nil, err
		}
		return l._ASCII, nil
	}
	chars := make([]rune, 0, len(cps))
	for _, t := range tokens {
		if t.Emoji == nil {
			chars = append(chars, t.Codepoints...)
		}
	}
	if len(chars) == 0 {
		return l._EMOJI, nil
	}
	if err := l.checkCombiningMarks(tokens); err != nil {
		return nil, err
	}
	if err := l.checkFenced(cps); err != nil {
		return nil, err
	}
	unique := uniqueRunes(chars)
	group, err := l.determineGroup(unique, chars)
	if err != nil {
		return nil, err
	}
	if err := l.checkGroup(group, chars); err != nil {
		return nil, err
	}
	if err := l.checkWhole(group, unique); err != nil {
		return nil, err
	}
	return group, nil
}
