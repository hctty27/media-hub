package app

import "testing"

func TestMakeSlug(t *testing.T) {
	cases := map[string]string{
		"City Night": "city-night",
		"山海之间":       "山海之间",
		"  A / B  ":  "a-b",
		"!!!":        "resource",
	}
	for input, want := range cases {
		if got := makeSlug(input); got != want {
			t.Fatalf("makeSlug(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestShortHashIsStable(t *testing.T) {
	if shortHash("folder:abc") != shortHash("folder:abc") {
		t.Fatal("short hash should be stable")
	}
	if shortHash("folder:abc") == shortHash("folder:def") {
		t.Fatal("different inputs should normally have different hashes")
	}
}
