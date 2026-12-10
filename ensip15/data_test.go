package ensip15

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/adraffy/go-ens-normalize/util"
)

// the decoded spec.bin is the same as compress/data/spec.json
func TestDecodedSpec(t *testing.T) {
	b, err := os.ReadFile("../compress/data/spec.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Escape   []rune            `json:"escape"`
		Ignored  []rune            `json:"ignored"`
		CM       []rune            `json:"cm"`
		NSM      []rune            `json:"nsm"`
		NSMMax   int               `json:"nsm_max"`
		NFCCheck []rune            `json:"nfc_check"`
		Fenced   []json.RawMessage `json:"fenced"`
		Mapped   []json.RawMessage `json:"mapped"`
		Emoji    [][]rune          `json:"emoji"`
		Groups   []struct {
			Name       string  `json:"name"`
			Restricted bool    `json:"restricted"`
			Primary    []rune  `json:"primary"`
			Secondary  []rune  `json:"secondary"`
			CM         *[]rune `json:"cm"`
		} `json:"groups"`
		Wholes []struct {
			Valid    []rune `json:"valid"`
			Confused []rune `json:"confused"`
		} `json:"wholes"`
	}
	if err := json.Unmarshal(b, &spec); err != nil {
		t.Fatal(err)
	}
	l := New()
	sameSet := func(what string, set util.RuneSet, v []rune) {
		t.Helper()
		v = slices.Clone(v)
		slices.Sort(v)
		if !slices.Equal(set.ToArray(), v) {
			t.Errorf("%s: different", what)
		}
	}
	sameSet("escape", l.shouldEscape, spec.Escape)
	sameSet("ignored", l.ignored, spec.Ignored)
	sameSet("cm", l.combiningMarks, spec.CM)
	sameSet("nsm", l.nonSpacingMarks, spec.NSM)
	sameSet("nfc_check", l.nfcCheck, spec.NFCCheck)
	if l.maxNonSpacingMarks != spec.NSMMax {
		t.Error("nsm_max: different")
	}

	if len(l.fenced) != len(spec.Fenced) {
		t.Error("fenced: different")
	}
	for _, raw := range spec.Fenced {
		var pair [2]any
		json.Unmarshal(raw, &pair)
		if l.fenced[rune(pair[0].(float64))] != pair[1].(string) {
			t.Errorf("fenced: %v", pair)
		}
	}

	if len(l.mapped) != len(spec.Mapped) {
		t.Error("mapped: different")
	}
	for _, raw := range spec.Mapped {
		var pair [2]json.RawMessage
		json.Unmarshal(raw, &pair)
		var cp rune
		var cps []rune
		json.Unmarshal(pair[0], &cp)
		json.Unmarshal(pair[1], &cps)
		if !slices.Equal(l.mapped[cp], cps) {
			t.Errorf("mapped: %X", cp)
		}
	}

	if len(l.groups) != len(spec.Groups) {
		t.Fatal("groups: different")
	}
	for i, g := range spec.Groups {
		x := l.groups[i]
		if x.name != g.Name || x.restricted != g.Restricted || x.cmWhitelisted != (g.CM != nil) {
			t.Errorf("group %s: different", g.Name)
		}
		sameSet(g.Name+" primary", x.primary, g.Primary)
		sameSet(g.Name+" secondary", x.secondary, g.Secondary)
	}

	emojis := make(map[string]bool)
	for _, e := range l.emojis {
		emojis[string(e.beautified)] = true
	}
	if len(emojis) != len(spec.Emoji) {
		t.Error("emoji: different")
	}
	for _, e := range spec.Emoji {
		if !emojis[string(e)] {
			t.Errorf("emoji: %s", ToHexSequence(e))
		}
	}

	if len(l.wholes) != len(spec.Wholes) {
		t.Fatal("wholes: different")
	}
	for i, w := range spec.Wholes {
		sameSet("whole valid", l.wholes[i].valid, w.Valid)
		sameSet("whole confused", l.wholes[i].confused, w.Confused)
	}
}

func TestCommonGroupFirst(t *testing.T) {
	g := Shared().Groups()[0]
	if g.String() != "Common" || !g.IsCMWhitelisted() {
		t.Errorf("expected Common first: %s", g)
	}
}
