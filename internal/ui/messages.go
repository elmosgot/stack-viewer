package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

type stackMsg struct {
	stack source.Stack
	err   error
}

type filesMsg struct {
	seq   uint64
	files []source.FileInfo
	err   error
}

type diffMsg struct {
	seq  uint64
	rows []diff.Row
	stub string
	err  error
}

type movesProgressMsg struct {
	seq   uint64
	done  int
	total int
	work  movesWork
}

type movesMsg struct {
	seq   uint64
	index moves.Index
	err   error
	skip  string
}

type gotoPRMsg struct {
	entry source.Entry
	err   error
}
