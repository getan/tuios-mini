package app

import (
	"strings"
)

// railNameSuffix is the short id a duplicated label carries: enough of the
// window id to tell two panes apart, short enough to leave the name readable.
const railNameSuffix = 4

// disambiguateNames appends a short id to every label that appears more than
// once, so two panes called "api" read as "api 3f2a" and "api 9c01" instead of
// as the same row twice. Labels that are unique are returned untouched.
//
// The suffix is the shortest prefix that tells the group's ids apart, so two
// panes whose ids happen to share a prefix still get distinguishable rows
// rather than the same four characters twice. keys are the ids used to cut it,
// one per label, in the same order. An empty key leaves that label alone: a
// caller with nothing to distinguish the row by is better served by the plain
// name than by a fabricated suffix.
func disambiguateNames(labels, keys []string) []string {
	if len(labels) != len(keys) {
		return labels
	}
	groups := make(map[string][]int, len(labels))
	for i, label := range labels {
		if label != "" {
			groups[label] = append(groups[label], i)
		}
	}
	out := make([]string, len(labels))
	copy(out, labels)
	for label, idx := range groups {
		if len(idx) < 2 {
			continue
		}
		width := distinctPrefixWidth(keys, idx)
		for _, i := range idx {
			suffix := shortWindowID(keys[i], width)
			if suffix == "" || strings.HasSuffix(label, " "+suffix) {
				continue
			}
			out[i] = label + " " + suffix
		}
	}
	return out
}

// distinctPrefixWidth is the shortest prefix length at which every id in the
// group differs from the others, starting at railNameSuffix. Ids that are
// identical through their whole length fall back to that length.
func distinctPrefixWidth(keys []string, idx []int) int {
	width := railNameSuffix
	for {
		seen := make(map[string]bool, len(idx))
		unique := true
		for _, i := range idx {
			p := shortWindowID(keys[i], width)
			if seen[p] {
				unique = false
				break
			}
			seen[p] = true
		}
		if unique {
			return width
		}
		width++
		// Nothing longer can separate ids that are already compared whole.
		if width > longestKey(keys, idx) {
			return width
		}
	}
}

// longestKey is the length of the longest id in the group.
func longestKey(keys []string, idx []int) int {
	longest := 0
	for _, i := range idx {
		if len(keys[i]) > longest {
			longest = len(keys[i])
		}
	}
	return longest
}

// shortWindowID is the prefix of id used to tell duplicated names apart. It is
// the same length the default "Terminal <id>" title already shows, so a pane
// that never got a name and one that did are told apart the same way.
func shortWindowID(id string, width int) string {
	if len(id) < width {
		return id
	}
	return id[:width]
}
