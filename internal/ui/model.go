package ui

import (
	"github.com/charmbracelet/bubbles/spinner"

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
	repo                 string
	width                int
	height               int
	focus                focusPane
	stack                source.Stack
	extraPRs             []source.Entry
	expanded             map[string]bool
	commitSelections     map[string]source.Entry
	files                []source.FileInfo
	entryIdx             int
	fileIdx              int
	fileRowIdx           int // cursor in fileListRows (dirs + files)
	entryScroll          int
	fileScroll           int
	diffScroll           int
	rightOffset          int
	diffColOffset        int
	diffLanding          landing
	diffRows             []diff.Row
	diffStub             string
	status               string
	errMsg               string
	loading              bool
	spinner              spinner.Model
	stackLoaded          bool
	filesSeq             uint64
	diffSeq              uint64
	changeBlockIdx       int
	gotoActive           bool
	gotoInput            string
	gotoPR               bool
	findActive           bool
	findInput            string
	sourceFilter         string
	fileFilter           string
	diffFind             string
	findMatchIdx         int
	moves                moves.Index
	movesSeq             uint64
	movesState           string
	pendingLand          *moves.Target
	pendingRestore       *moveReturn
	moveStack            []moveReturn
	crossPeer            *crossPeer
	crossSeq             uint64
	forceOpen            bool
	preserveDiffView     bool // whitespace reload: keep scroll/offsets/forceOpen
	expandUnchanged      bool
	viewMode             viewMode // split → unified → inline
	wsPolicy             string
	commitPicker         *commitPicker
	leftWidth            int  // preferred left column width; 0 = auto
	sourcesHeight        int  // preferred Sources pane height; 0 = auto half
	diffLeftHalf         int  // preferred Diff left half width; 0 = equal
	draggingSplit        bool // mouse drag on left/right divider
	draggingSourcesSplit bool // mouse drag on Sources/Files divider
	draggingDiffSplit    bool // mouse drag on Diff old/new divider
	legendActive         bool
	legendScroll         int
	selection            textSelection
}

// New creates a model for repo.
func New(repo string) Model {
	return Model{
		repo: repo, focus: focusSources, loading: true,
		spinner: newLoadingSpinner(),
		expanded: map[string]bool{
			localGroupKey:    true,
			branchesGroupKey: true,
		},
		commitSelections: make(map[string]source.Entry),
		changeBlockIdx:   -1, findMatchIdx: -1, wsPolicy: wsTrim,
	}
}

func (model Model) whitespacePolicy() string {
	if model.wsPolicy == "" {
		return wsTrim
	}
	return model.wsPolicy
}
