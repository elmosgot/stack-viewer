package diff

// SegmentKind marks a span inside a side-by-side row.
type SegmentKind string

const (
	KindUnchanged SegmentKind = "unchanged"
	KindRemoved   SegmentKind = "removed"
	KindAdded     SegmentKind = "added"
)

// Segment is one painted span on a side.
type Segment struct {
	Kind SegmentKind `json:"kind"`
	Text string      `json:"text"`
}

// Row is one aligned side-by-side line.
type Row struct {
	Left       []Segment `json:"left"`
	Right      []Segment `json:"right"`
	LeftLine   int       `json:"leftLine,omitempty"`
	RightLine  int       `json:"rightLine,omitempty"`
	MovedLeft  bool      `json:"-"`
	MovedRight bool      `json:"-"`
	FuzzyLeft  bool      `json:"-"`
	FuzzyRight bool      `json:"-"`
}

// Result is the JSON payload from jbdiff --format json.
type Result struct {
	Rows []Row `json:"rows"`
}
