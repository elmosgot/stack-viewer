package diff

import "testing"

func TestIsWholeLineChange(t *testing.T) {
	tests := []struct {
		name     string
		segments []Segment
		kind     SegmentKind
		want     bool
	}{
		{
			name:     "fully removed",
			segments: []Segment{{Kind: KindRemoved, Text: "old"}},
			kind:     KindRemoved,
			want:     true,
		},
		{
			name: "indent plus removed",
			segments: []Segment{
				{Kind: KindUnchanged, Text: "\t  "},
				{Kind: KindRemoved, Text: "old"},
			},
			kind: KindRemoved,
			want: true,
		},
		{
			name: "word diff mixes code",
			segments: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindAdded, Text: "x"},
			},
			kind: KindAdded,
			want: false,
		},
		{
			name:     "unchanged only",
			segments: []Segment{{Kind: KindUnchanged, Text: "keep"}},
			kind:     KindRemoved,
			want:     false,
		},
		{
			name:     "empty",
			segments: nil,
			kind:     KindAdded,
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isWholeLineChange(tt.segments, tt.kind); got != tt.want {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestSideMode(t *testing.T) {
	whole := []Segment{{Kind: KindRemoved, Text: "gone"}}
	if got := sideMode(whole, KindRemoved, paintModeDeletedFile, paintModeDiff); got != paintModeDeletedFile {
		t.Fatalf("whole-line got %v", got)
	}
	inline := []Segment{
		{Kind: KindUnchanged, Text: "keep "},
		{Kind: KindRemoved, Text: "gone"},
	}
	if got := sideMode(inline, KindRemoved, paintModeDeletedFile, paintModeDiff); got != paintModeDiff {
		t.Fatalf("inline got %v", got)
	}
	if got := sideMode(whole, KindRemoved, paintModeDeletedFile, paintModeAddedFile); got != paintModeAddedFile {
		t.Fatalf("non-diff fallback got %v", got)
	}
}
