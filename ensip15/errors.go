package ensip15

import (
	"errors"
	"fmt"
	"slices"
)

// Every error from Normalize and Beautify matches (with errors.Is) one of
// these. Its message is the same as the reference implementation's,
// eg. "illegal placement: leading fraction slash".
var (
	ErrDisallowedCharacter   = errors.New("disallowed character")
	ErrEmptyLabel            = errors.New("empty label")
	ErrLeadingUnderscore     = errors.New("underscore allowed only at start")
	ErrInvalidLabelExtension = errors.New("invalid label extension")
	ErrIllegalMixture        = errors.New("illegal mixture")
	ErrWholeConfusable       = errors.New("whole-script confusable")
	ErrNSMDuplicate          = errors.New("duplicate non-spacing marks")
	ErrNSMExcessive          = errors.New("excessive non-spacing marks")

	// ErrIllegalPlacement is the parent of the errors below.
	ErrIllegalPlacement = errors.New("illegal placement")
	ErrFencedLeading    = errors.New("leading fenced")
	ErrFencedAdjacent   = errors.New("adjacent fenced")
	ErrFencedTrailing   = errors.New("trailing fenced")
	ErrCMLeading        = errors.New("leading combining mark")
	ErrCMAfterEmoji     = errors.New("emoji + combining mark")
	// ErrCMUnsupported: a combining mark that isn't valid in the label's group.
	ErrCMUnsupported = errors.New("unsupported combining mark")
	// ErrCMInvalidBase: in a group without a combining mark whitelist,
	// a combining mark that follows a character the group only shares.
	ErrCMInvalidBase = errors.New("combining mark on shared character")
)

// labelError has a message and the sentinel errors it matches.
type labelError struct {
	msg  string
	errs []error
}

func (e *labelError) Error() string   { return e.msg }
func (e *labelError) Unwrap() []error { return e.errs }

func newError(kind error, format string, args ...any) error {
	return &labelError{fmt.Sprintf(format, args...), []error{kind}}
}

func newPlacementError(kind error, format string, args ...any) error {
	return &labelError{"illegal placement: " + fmt.Sprintf(format, args...), []error{ErrIllegalPlacement, kind}}
}

// InvalidLabelError is the error for a name: which label failed and why.
type InvalidLabelError struct {
	Index int    // the label's position in the name
	Label string // the label as it was input
	Err   error  // why it is invalid
	msg   string
}

// Error is the label's error, prefixed with the label if the name has more than one.
func (e *InvalidLabelError) Error() string { return e.msg }
func (e *InvalidLabelError) Unwrap() error { return e.Err }

func (l *ENSIP15) errorDisallowed(cp rune) error {
	return newError(ErrDisallowedCharacter, "disallowed character: %s", l.SafeCodepoint(cp))
}

// errorGroupMember: cp isn't in group g. chars is the label's text (without
// emoji, NFC), to find the base of a combining mark.
func (l *ENSIP15) errorGroupMember(g *Group, cp rune, chars []rune) error {
	if l.combiningMarks.Contains(cp) {
		// name the mark's base, not an unrelated group that has the mark
		// a label can't start with a combining mark, so there is a base
		base := chars[0]
		for i := slices.Index(chars, cp) - 1; i >= 0; i-- {
			if !l.combiningMarks.Contains(chars[i]) {
				base = chars[i]
				break
			}
		}
		return newPlacementError(ErrCMUnsupported, "unsupported combining mark: \"%s + %s\"", l.SafeImplode([]rune{base}), l.SafeImplode([]rune{cp}))
	}
	conflict := l.SafeCodepoint(cp)
	for _, other := range l.groups {
		if other.primary.Contains(cp) {
			conflict = other.String() + " " + conflict
			break
		}
	}
	return newError(ErrIllegalMixture, "illegal mixture: %s + %s", g, conflict)
}
