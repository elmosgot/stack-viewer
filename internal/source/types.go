package source

import "time"

// Kind identifies how a change set is selected.
type Kind string

const (
	KindWorking  Kind = "working"
	KindStaged   Kind = "staged"
	KindStash    Kind = "stash"
	KindWorktree Kind = "worktree"
	KindBranch   Kind = "branch"
	KindPR       Kind = "pr"
	KindCommits  Kind = "commits"
)

// Status is the change type for one path.
type Status string

const (
	StatusAdd       Status = "add"
	StatusModify    Status = "modify"
	StatusDelete    Status = "delete"
	StatusConflict  Status = "conflict"
	StatusUntracked Status = "untracked"
)

// IsNewFile reports whether the path has no before-side content (add or untracked).
func IsNewFile(status Status) bool {
	return status == StatusAdd || status == StatusUntracked
}

// Entry is one selectable change set in the left pane.
type Entry struct {
	Kind      Kind
	ID        string
	Label     string
	Base      string // compare base for KindBranch (parent or default)
	Available bool
	Reason    string
	PR        *PRInfo // optional flags for KindPR entries
}

// PRInfo is PR metadata attached to a stack node or entry.
type PRInfo struct {
	Number   int
	Title    string
	Base     string
	Head     string
	Draft    bool
	Review   string // "approved", "changes", or ""
	CI       string // "pass", "fail", "pending", or ""
	Conflict bool
}

// Commit is one git log row for the commit picker.
type Commit struct {
	SHA     string
	Subject string
	Author  string
	Date    string
}

// StackNode is one branch (or orphan PR/worktree) in the stack tree.
type StackNode struct {
	Branch       string
	Parent       string
	WorktreePath string
	PR           *PRInfo
	Current      bool
	Children     []*StackNode
	OrphanPR     bool
	OrphanWT     bool
	Merged       bool
	Upstream     string
	UpstreamGone bool
	Ahead        int
	Behind       int
	LastCommit   time.Time
	Dirty        bool
}

// Stack is the unified sources tree for a repo.
type Stack struct {
	Root    string
	Local   []Entry
	Nodes   []*StackNode
	Remotes []RemoteGroup // remote-tracking refs from the local checkout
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
