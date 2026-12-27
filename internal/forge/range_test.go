package forge

import "testing"

func TestParseRange(t *testing.T) {
	cases := []struct {
		in, base, head string
		three          bool
	}{
		{"", "HEAD~1", "HEAD", false},
		{"HEAD~1..HEAD", "HEAD~1", "HEAD", false},
		{"main..feature", "main", "feature", false},
		{"main...feature", "main", "feature", true},
		{"main", "main", "HEAD", false},
	}
	for _, tc := range cases {
		got, err := ParseRange(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if got.BaseRef != tc.base || got.HeadRef != tc.head || got.ThreeDot != tc.three {
			t.Fatalf("%q: got %+v", tc.in, got)
		}
	}
}

func TestSliceFile(t *testing.T) {
	slice := SliceFile("a.go", "HEAD", "abc", "one\ntwo\nthree\n", 2, 3)
	if slice.TotalLines != 3 || len(slice.Lines) != 2 || slice.Lines[0] != "two" {
		t.Fatalf("%+v", slice)
	}
}
