package ensip15

import (
	"fmt"
	"strings"
)

const (
	hyphen     = 0x2D
	underscore = 0x5F
	stop       = "."
	ellipsis   = 0x2026
	dottedCirc = 0x25CC
	lrm        = 0x200E // U+200E LEFT-TO-RIGHT MARK
	xiSmall    = 0x3BE
	xiCapital  = 0x39E
)

// Join joins labels with ".".
func Join(labels []string) string {
	return strings.Join(labels, stop)
}

// Split splits a name into labels. The empty name has no labels.
func Split(name string) []string {
	if len(name) == 0 {
		return nil // empty name allowance
	}
	return strings.Split(name, stop)
}

// ToHexSequence formats codepoints as hex: "61 1F600".
func ToHexSequence(cps []rune) string {
	var sb strings.Builder
	for i, cp := range cps {
		if i > 0 {
			sb.WriteByte(' ')
		}
		appendHex(&sb, cp)
	}
	return sb.String()
}

func appendHex(sb *strings.Builder, cp rune) {
	fmt.Fprintf(sb, "%02X", cp)
}

func appendHexEscape(sb *strings.Builder, cp rune) {
	sb.WriteByte('{')
	appendHex(sb, cp)
	sb.WriteByte('}')
}

func isASCII(cps []rune) bool {
	for _, cp := range cps {
		if cp >= 0x80 {
			return false
		}
	}
	return true
}

func uniqueRunes(cps []rune) []rune {
	seen := make(map[rune]struct{}, len(cps))
	v := make([]rune, 0, len(cps))
	for _, cp := range cps {
		if _, ok := seen[cp]; !ok {
			seen[cp] = struct{}{}
			v = append(v, cp)
		}
	}
	return v
}

func compareRunes(a, b []rune) int {
	if c := len(a) - len(b); c != 0 {
		return c
	}
	for i, x := range a {
		if c := int(x) - int(b[i]); c != 0 {
			return c
		}
	}
	return 0
}

// SafeCodepoint formats a codepoint for an error message: "x"‎ {78}.
// A codepoint that shouldn't be printed is only {XX}.
func (l *ENSIP15) SafeCodepoint(cp rune) string {
	var sb strings.Builder
	if !l.shouldEscape.Contains(cp) {
		l.appendQuoted(&sb, []rune{cp}, -1)
		sb.WriteByte(' ')
	}
	appendHexEscape(&sb, cp)
	return sb.String()
}

// SafeImplode formats codepoints for an error message: a leading combining
// mark gets a dotted circle (◌), and codepoints that shouldn't be printed
// become {XX}.
func (l *ENSIP15) SafeImplode(cps []rune) string {
	var sb strings.Builder
	l.safeImplode(&sb, cps, -1)
	return sb.String()
}

// safeImplode truncates to limit codepoints (with an ellipsis) if limit >= 0.
func (l *ENSIP15) safeImplode(sb *strings.Builder, cps []rune, limit int) {
	if len(cps) == 0 {
		return
	}
	if l.combiningMarks.Contains(cps[0]) {
		sb.WriteRune(dottedCirc)
	}
	if limit >= 0 && len(cps) > limit {
		half := limit >> 1
		v := make([]rune, 0, 2*half+1)
		v = append(v, cps[:half]...)
		v = append(v, ellipsis)
		cps = append(v, cps[len(cps)-half:]...)
	}
	for _, cp := range cps {
		if l.shouldEscape.Contains(cp) {
			appendHexEscape(sb, cp)
		} else {
			sb.WriteRune(cp)
		}
	}
}

// appendQuoted writes "..." followed by U+200E: the text can be
// right-to-left, and the mark stops it from reordering what follows.
// https://www.w3.org/International/questions/qa-bidi-unicode-controls#exceptions
func (l *ENSIP15) appendQuoted(sb *strings.Builder, cps []rune, limit int) {
	sb.WriteByte('"')
	l.safeImplode(sb, cps, limit)
	sb.WriteByte('"')
	sb.WriteRune(lrm)
}

func (l *ENSIP15) quoted(cps []rune, limit int) string {
	var sb strings.Builder
	l.appendQuoted(&sb, cps, limit)
	return sb.String()
}
