package ensip15

import (
	"errors"
	"strings"
	"testing"
)

// messages and types from the reference implementation
// https://github.com/adraffy/ens-normalize-derive/blob/main/src/ensip15.ts
func TestMessages(t *testing.T) {
	l := Shared()
	for _, test := range []struct {
		name string
		msg  string // or normalized name if kind is nil
		kind []error
	}{
		// rule 2: combining mark base must be primary
		{"ب-ًب", `illegal placement: combining mark on non-Arabic: "- + ◌ً"`, []error{ErrIllegalPlacement, ErrCMInvalidBase}},
		{"א₪ּ", `illegal placement: combining mark on non-Hebrew: "₪ + ◌ּ"`, []error{ErrCMInvalidBase}},
		{"ก฿ั", `illegal placement: combining mark on non-Thai: "฿ + ◌ั"`, []error{ErrCMInvalidBase}},
		// rule 3: unsupported combining mark
		{"x̂", `illegal placement: unsupported combining mark: "x + ◌̂"`, []error{ErrIllegalPlacement, ErrCMUnsupported}},
		{"İzmir", `illegal placement: unsupported combining mark: "i + ◌̇"`, []error{ErrCMUnsupported}},
		{"abً", `illegal placement: unsupported combining mark: "b + ◌ً"`, []error{ErrCMUnsupported}},
		{"ა́", `illegal placement: unsupported combining mark: "ა + ◌́"`, []error{ErrCMUnsupported}},
		// groups
		{"$٠٠", "illegal mixture: Common + Arabic \"٠\"‎ {660}", []error{ErrIllegalMixture}},
		{"中ㄐ", "illegal mixture: Han + Restricted[Bopo] \"ㄐ\"‎ {3110}", []error{ErrIllegalMixture}},
		{"α∞", "whole-script confusable: Greek/Latin", []error{ErrWholeConfusable}},
		{"α1", "whole-script confusable: Greek/Latin", []error{ErrWholeConfusable}},
		// placement
		{"a_", "underscore allowed only at start", []error{ErrLeadingUnderscore}},
		{"ab--", `invalid label extension: "ab--"`, []error{ErrInvalidLabelExtension}},
		{"⁄a", "illegal placement: leading fraction slash", []error{ErrIllegalPlacement, ErrFencedLeading}},
		{"a⁄⁄b", "illegal placement: fraction slash + fraction slash", []error{ErrFencedAdjacent}},
		{"a⁄", "illegal placement: trailing fraction slash", []error{ErrFencedTrailing}},
		{"־א", "illegal placement: leading maqaf", []error{ErrFencedLeading}},
		{"́a", "illegal placement: leading combining mark", []error{ErrCMLeading}},
		{"💩́", `illegal placement: emoji + combining mark: "💩 + ◌́"`, []error{ErrCMAfterEmoji}},
		{"اًً", "duplicate non-spacing marks: \"◌ً\"‎ {64B}", []error{ErrNSMDuplicate}},
		{"اًٌٍَُ", "excessive non-spacing marks: \"اًٌٍَُ\"‎ (5/4)", []error{ErrNSMExcessive}},
		{"a\u202E", "disallowed character: {202E}", []error{ErrDisallowedCharacter}},
		// names
		{"x.a_", "Invalid label \"a_\"‎: underscore allowed only at start", []error{ErrLeadingUnderscore}},
		{"a..b", "Invalid label \"\"‎: empty label", []error{ErrEmptyLabel}},
		{strings.Repeat("́", 70) + ".eth", "Invalid label \"◌" + strings.Repeat("́", 31) + "…" + strings.Repeat("́", 31) + "\"‎: illegal placement: leading combining mark", []error{ErrCMLeading}},
		// valid
		{"", "", nil},
		{"€100", "€100", nil},
		{"א־א", "א־א", nil},
		{"a⃃b", "a⃃b", nil},
	} {
		norm, err := l.Normalize(test.name)
		if test.kind == nil {
			if err != nil || norm != test.msg {
				t.Errorf("%q: expected %q, got %q, %v", test.name, test.msg, norm, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%q: expected error", test.name)
			continue
		}
		if err.Error() != test.msg {
			t.Errorf("%q: wrong message:\n got: %q\nwant: %q", test.name, err.Error(), test.msg)
		}
		for _, kind := range test.kind {
			if !errors.Is(err, kind) {
				t.Errorf("%q: expected errors.Is(%v)", test.name, kind)
			}
		}
	}
}

func TestLabels(t *testing.T) {
	l := Shared()
	labels := l.Labels("Raffy.€100.💩.a_.中ㄐ.ελλάδα")
	types := []string{"ASCII", "Common", "Emoji", "", "", "Greek"}
	if len(labels) != len(types) {
		t.Fatalf("expected %d labels", len(types))
	}
	for i, label := range labels {
		if types[i] == "" {
			if label.Err == nil || label.Err.Index != i {
				t.Errorf("label %d: expected error", i)
			}
		} else if label.Err != nil || label.Group.String() != types[i] {
			t.Errorf("label %d: expected %s, got %v %v", i, types[i], label.Group, label.Err)
		}
	}
	if labels[0].Output != "raffy" {
		t.Errorf("wrong output: %q", labels[0].Output)
	}
	if l.Labels("") != nil && len(l.Labels("")) != 0 {
		t.Error("expected no labels")
	}
}

func TestInvalidLabelError(t *testing.T) {
	_, err := Shared().Normalize("a.b.c_d")
	var e *InvalidLabelError
	if !errors.As(err, &e) {
		t.Fatalf("expected InvalidLabelError: %T", err)
	}
	if e.Index != 2 || e.Label != "c_d" || !errors.Is(err, ErrLeadingUnderscore) {
		t.Errorf("wrong error: %+v", e)
	}
}

func TestBeautify(t *testing.T) {
	for _, test := range [][2]string{
		{"1⃣2⃣.eth", "1️⃣2️⃣.eth"},
		{"ξ.eth", "Ξ.eth"},
		{"aξ", "aΞ"},
		{"ξένος", "ξένος"},
		{"RaFFY🚴‍♂️.eTh", "raffy🚴‍♂️.eth"},
	} {
		if s := Beautify(test[0]); s != test[1] {
			t.Errorf("%q: expected %q, got %q", test[0], test[1], s)
		}
	}
}

func TestSafe(t *testing.T) {
	l := Shared()
	if s := l.SafeCodepoint(0x303); s != "\"◌̃\"‎ {303}" {
		t.Errorf("SafeCodepoint: %q", s)
	}
	if s := l.SafeCodepoint(0xFE0F); s != "{FE0F}" {
		t.Errorf("SafeCodepoint: %q", s)
	}
	if s := l.SafeImplode([]rune{0x303, 0xFE0F}); s != "◌̃{FE0F}" {
		t.Errorf("SafeImplode: %q", s)
	}
}

func TestNormalizeFragment(t *testing.T) {
	l := Shared()
	for _, test := range [][2]string{
		{"AB--", "ab--"},
		{"..̀", "..̀"},
		{"οо", "οо"},
	} {
		if s, err := l.NormalizeFragment(test[0], false); err != nil || s != test[1] {
			t.Errorf("%q: expected %q, got %q %v", test[0], test[1], s, err)
		}
	}
}
