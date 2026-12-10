package ensip15

import (
	"slices"

	"github.com/adraffy/go-ens-normalize/util"
)

const (
	FE0F = 0xFE0F
	ZWJ  = 0x200D
)

// EmojiSequence is an emoji: Normalized has no FE0F, Beautified is fully-qualified.
type EmojiSequence struct {
	normalized []rune
	beautified []rune
}

func (seq EmojiSequence) Normalized() string {
	return string(seq.normalized)
}
func (seq EmojiSequence) Beautified() string {
	return string(seq.beautified)
}
func (seq EmojiSequence) String() string {
	return seq.Beautified()
}
func (seq EmojiSequence) IsMangled() bool {
	return len(seq.normalized) < len(seq.beautified)
}
func (seq EmojiSequence) HasZWJ() bool {
	return slices.Contains(seq.beautified, ZWJ)
}

func decodeEmojis(d *util.Decoder, prev []rune) (v []EmojiSequence) {
	for _, cp := range d.ReadSortedAscending(d.ReadUnsigned()) {
		beautified := append(slices.Clone(prev), rune(cp))
		normalized := slices.DeleteFunc(slices.Clone(beautified), func(x rune) bool { return x == FE0F })
		if len(normalized) == len(beautified) {
			normalized = beautified
		}
		v = append(v, EmojiSequence{
			normalized,
			beautified,
		})
	}
	for _, cp := range d.ReadSortedAscending(d.ReadUnsigned()) {
		v = append(v, decodeEmojis(d, append(prev, rune(cp)))...)
	}
	return v
}

type emojiNode struct {
	emoji    *EmojiSequence
	children map[rune]*emojiNode
}

func (node *emojiNode) child(cp rune) *emojiNode {
	if node.children == nil {
		node.children = make(map[rune]*emojiNode)
	}
	child, ok := node.children[cp]
	if !ok {
		child = &emojiNode{}
		node.children[cp] = child
	}
	return child
}

// makeEmojiTree: FE0F is optional everywhere it appears in the fully-qualified form.
func makeEmojiTree(all []EmojiSequence) *emojiNode {
	root := &emojiNode{}
	for i := range all {
		emoji := &all[i]
		v := []*emojiNode{root}
		for _, cp := range emoji.beautified {
			if cp == FE0F {
				for _, node := range v {
					v = append(v, node.child(cp))
				}
			} else {
				for i, node := range v {
					v[i] = node.child(cp)
				}
			}
		}
		for _, node := range v {
			node.emoji = emoji
		}
	}
	return root
}

// ParseEmojiAt returns the longest emoji at cps[pos:] and the position after
// it, or (nil, -1).
func (l *ENSIP15) ParseEmojiAt(cps []rune, pos int) (emoji *EmojiSequence, end int) {
	end = -1
	node := l.emojiRoot
	for pos < len(cps) {
		if node.children == nil {
			break
		}
		node = node.children[cps[pos]]
		if node == nil {
			break
		}
		pos++
		if node.emoji != nil {
			emoji = node.emoji
			end = pos
		}
	}
	return emoji, end
}
