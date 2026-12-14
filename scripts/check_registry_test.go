package main

import "testing"

// ghostty's tags as the API lists them: the library's vt-* sort above the
// terminal's v*, and there is no latest release to ask for instead.
var ghosttyTags = []string{"vt-1.1.0", "vt-1.0.2", "vt-1.0.1", "vt-1.0.0", "v1.4.0", "v1.3.1", "v1.10.0-rc1", "tip"}

func TestNewestTagStaysInTheFamily(t *testing.T) {
	for _, c := range []struct{ current, want string }{
		{"v1.3.1", "v1.4.0"},     // the terminal: never the library's vt-*
		{"vt-1.0.2", "vt-1.1.0"}, // the library would follow its own line
		{"v1.4.0", "v1.4.0"},     // nothing newer: stays put, -rc1 is no release
		{"", "vt-1.1.0"},         // no version yet: the old first-listed rule
	} {
		if got := newestTag(ghosttyTags, c.current); got != c.want {
			t.Errorf("newestTag(current %q) = %q, want %q", c.current, got, c.want)
		}
	}
}

func TestNewestTagComparesNumbersAsNumbers(t *testing.T) {
	if got := newestTag([]string{"v1.9.0", "v1.10.0", "v1.2.0"}, "v1.2.0"); got != "v1.10.0" {
		t.Errorf("got %q, want v1.10.0", got)
	}
}

func TestSameFamily(t *testing.T) {
	for _, c := range []struct {
		tag, current string
		want         bool
	}{
		{"v1.4.0", "v1.3.1", true},
		{"vt-1.1.0", "v1.3.1", false},
		{"1.2", "1.1", true},
		{"v1.2", "1.1", false},
		{"v2.0.0-beta", "v1.0.0", false},
		{"anything", "nightly", true},
	} {
		if got := sameFamily(c.tag, c.current); got != c.want {
			t.Errorf("sameFamily(%q, %q) = %v, want %v", c.tag, c.current, got, c.want)
		}
	}
}
