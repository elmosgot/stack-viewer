package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

type focusPane int

const (
	focusSources focusPane = iota
	focusFiles
	focusDiff
)

type landing int

const (
	landTop landing = iota
	landFirstBlock
	landLastBlock
)

// Model is the Bubble Tea root model.
type Model struct {
	repo            string
	width           int
	height          int
	focus           focusPane
	group           sourceGroup
	entries         []source.Entry
	files           []source.FileInfo
	entryIdx        int
	fileIdx         int
	entryScroll     int
	fileScroll      int
	diffScroll      int
	rightOffset     int
	diffLanding     landing
	diffRows        []diff.Row
	diffStub        string
	status          string
	errMsg          string
	loading         bool
	diffSeq         uint64
	changeBlockIdx  int
	gotoActive      bool
	gotoInput       string
	gotoPR          bool
	findActive      bool
	findInput       string
	sourceFilter    string
	fileFilter      string
	diffFind        string
	findMatchIdx    int
	moves           moves.Index
	movesSeq        uint64
	movesState      string
	pendingLand     *moves.Target
	pendingRestore  *moveReturn
	moveStack       []moveReturn
	crossPeer       *crossPeer
	crossSeq        uint64
	forceOpen       bool
	expandUnchanged bool
	unified         bool
	wsPolicy        string
}

// New creates a model for repo.
func New(repo string) Model {
	return Model{
		repo: repo, focus: focusSources, group: groupLocal,
		changeBlockIdx: -1, findMatchIdx: -1, wsPolicy: "trim",
	}
}

func (model Model) whitespacePolicy() string {
	if model.wsPolicy == "" {
		return "trim"
	}
	return model.wsPolicy
}

func (model Model) visibleEntries() []source.Entry {
	return filterEntries(model.entries, model.group)
}
