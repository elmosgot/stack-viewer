package source

// Kind identifies how a change set is selected.
type Kind string

const (
	KindWorking  Kind = "working"
	KindStaged   Kind = "staged"
	KindStash    Kind = "stash"
	KindWorktree Kind = "worktree"
	KindBranch   Kind = "branch"
	KindPR       Kind = "pr"
)

// Status is the change type for one path.
type Status string

const (
	StatusAdd    Status = "add"
	StatusModify Status = "modify"
	StatusDelete Status = "delete"
)

// Entry is one selectable change set in the left pane.
type Entry struct {
	Kind      Kind
	ID        string
	Label     string
	Available bool
	Reason    string
}

// FileInfo is one path in a change set (bodies loaded on demand).
type FileInfo struct {
	Path   string
	Status Status
	Stub   string
}

// FileBodies holds before/after text for one opened path.
type FileBodies struct {
	Path   string
	Status Status
	Before string
	After  string
	Stub   string
}
