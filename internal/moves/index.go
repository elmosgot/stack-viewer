package moves

// Side identifies which half of a diff row a line belongs to.
type Side int

const (
	SideRemoved Side = iota
	SideAdded
)

// Key identifies one moved line in a change set.
type Key struct {
	Path string
	Side Side
	Line int
}

// Target is the counterpart of a moved line.
type Target struct {
	Path  string
	Side  Side
	Line  int
	Fuzzy bool
}

// Index maps moved lines to their counterparts in both directions.
type Index struct {
	Links map[Key]Target
	Files map[string]bool
}

// Lookup returns the counterpart for key, if any.
func (index Index) Lookup(key Key) (Target, bool) {
	if index.Links == nil {
		return Target{}, false
	}
	target, ok := index.Links[key]
	return target, ok
}

// Empty reports whether the index has no links.
func (index Index) Empty() bool {
	return len(index.Links) == 0
}

func newIndex() Index {
	return Index{
		Links: make(map[Key]Target),
		Files: make(map[string]bool),
	}
}

func (index Index) link(from, to Key) {
	index.Links[from] = Target{Path: to.Path, Side: to.Side, Line: to.Line}
	index.Links[to] = Target{Path: from.Path, Side: from.Side, Line: from.Line}
	index.Files[from.Path] = true
	index.Files[to.Path] = true
}

func (index Index) linkFuzzy(from, to Key) {
	index.Links[from] = Target{Path: to.Path, Side: to.Side, Line: to.Line, Fuzzy: true}
	index.Links[to] = Target{Path: from.Path, Side: from.Side, Line: from.Line, Fuzzy: true}
	index.Files[from.Path] = true
	index.Files[to.Path] = true
}

func (index Index) markFuzzy(from Key) {
	to, ok := index.Links[from]
	if !ok {
		return
	}
	to.Fuzzy = true
	index.Links[from] = to
	rev := Key{Path: to.Path, Side: to.Side, Line: to.Line}
	if back, ok := index.Links[rev]; ok {
		back.Fuzzy = true
		index.Links[rev] = back
	}
}

func (index Index) linkOneWay(from Key, to Target) {
	if _, exists := index.Links[from]; exists {
		return
	}
	to.Fuzzy = true
	index.Links[from] = to
	index.Files[from.Path] = true
	index.Files[to.Path] = true
}
