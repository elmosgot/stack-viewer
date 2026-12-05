package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

const (
	movesMaxFiles = 400
	movesMaxBytes = 4 * 1024 * 1024
)

type movesWork struct {
	seq    uint64
	repo   string
	entry  source.Entry
	files  []source.FileInfo
	idx    int
	sides  []moves.FileSides
	bytes  int
	policy string
}

func indexMovesCmd(repo string, entry source.Entry, files []source.FileInfo, seq uint64, policy string) tea.Cmd {
	if len(files) > movesMaxFiles {
		return func() tea.Msg {
			return movesMsg{seq: seq, skip: "moves: skipped (large change set)"}
		}
	}
	if policy == "" {
		policy = "trim"
	}
	return stepMoves(movesWork{seq: seq, repo: repo, entry: entry, files: files, policy: policy})
}

func stepMoves(work movesWork) tea.Cmd {
	return func() tea.Msg {
		if work.idx >= len(work.files) {
			return movesMsg{seq: work.seq, index: moves.Build(work.sides)}
		}
		info := work.files[work.idx]
		work.idx++
		work = indexOneFile(work, info)
		if work.bytes > movesMaxBytes {
			return movesMsg{seq: work.seq, skip: "moves: skipped (large change set)"}
		}
		return movesProgressMsg{
			seq: work.seq, done: work.idx, total: len(work.files), work: work,
		}
	}
}

func indexOneFile(work movesWork, info source.FileInfo) movesWork {
	if info.Stub != "" {
		return work
	}
	bodies, err := source.LoadBodies(work.repo, work.entry, info)
	if err != nil {
		return work
	}
	bodies = source.PrepareBodies(bodies)
	bodies.Stub = source.StubFor(bodies)
	if bodies.Stub != "" {
		return work
	}
	work.bytes += len(bodies.Before) + len(bodies.After)
	if work.bytes > movesMaxBytes {
		return work
	}
	result, err := diff.Compare(bodies.Before, bodies.After, work.policy)
	if err != nil {
		return work
	}
	work.sides = append(work.sides, moves.Collect(info.Path, result.Rows))
	return work
}
