package ensip15

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

// tests.json from ens-normalize-derive: the first entry is the version
func TestNormalize(t *testing.T) {
	b, err := os.ReadFile("tests.json")
	if err != nil {
		t.Fatal(err)
	}
	var tests []struct {
		Name    string  `json:"name"`
		Norm    *string `json:"norm"`
		Error   bool    `json:"error"`
		Comment string  `json:"comment"`
	}
	if err := json.Unmarshal(b, &tests); err != nil {
		t.Fatal(err)
	}
	if len(tests) == 0 || tests[0].Name != "version" {
		t.Fatal("expected version")
	}
	l := Shared()
	for _, test := range tests[1:] {
		norm, err := l.Normalize(test.Name)
		switch {
		case test.Error:
			if err == nil {
				t.Errorf("%s: expected error: %s (%s)", ToHexSequence([]rune(test.Name)), ToHexSequence([]rune(norm)), test.Comment)
			} else if !errors.As(err, new(*InvalidLabelError)) {
				t.Errorf("%s: expected InvalidLabelError: %T", ToHexSequence([]rune(test.Name)), err)
			}
		case err != nil:
			t.Errorf("%s: unexpected error: %v (%s)", ToHexSequence([]rune(test.Name)), err, test.Comment)
		default:
			expect := test.Name
			if test.Norm != nil {
				expect = *test.Norm
			}
			if norm != expect {
				t.Errorf("%s: wrong norm: %s vs %s (%s)", ToHexSequence([]rune(test.Name)), ToHexSequence([]rune(expect)), ToHexSequence([]rune(norm)), test.Comment)
			}
		}
	}
}
