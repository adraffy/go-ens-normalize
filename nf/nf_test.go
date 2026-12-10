package nf

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// nf-tests.json from ens-normalize-derive: {section: [[input, nfd, nfc], ...]}
func TestNF(t *testing.T) {
	b, err := os.ReadFile("nf-tests.json")
	if err != nil {
		t.Fatal(err)
	}
	var tests map[string]json.RawMessage
	if err := json.Unmarshal(b, &tests); err != nil {
		t.Fatal(err)
	}
	nf := New()
	for name, raw := range tests {
		var cases [][3]string
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		t.Run(name, func(t *testing.T) {
			for i, c := range cases {
				input := []rune(c[0])
				if nfd := nf.NFD(input); !slices.Equal(nfd, []rune(c[1])) {
					t.Errorf("NFD[%d]: expect %X, got %X", i, []rune(c[1]), nfd)
				}
				if nfc := nf.NFC(input); !slices.Equal(nfc, []rune(c[2])) {
					t.Errorf("NFC[%d]: expect %X, got %X", i, []rune(c[2]), nfc)
				}
			}
		})
	}
}

func TestUnicodeVersion(t *testing.T) {
	if v := New().UnicodeVersion(); v != "18.0.0" {
		t.Errorf("unexpected version: %s", v)
	}
}
