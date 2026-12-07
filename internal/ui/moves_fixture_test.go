package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func movesFixture() Model {
	index := moves.Index{
		Links: map[moves.Key]moves.Target{
			{Path: "a.go", Side: moves.SideRemoved, Line: 2}: {
				Path: "b.go", Side: moves.SideAdded, Line: 5,
			},
			{Path: "b.go", Side: moves.SideAdded, Line: 5}: {
				Path: "a.go", Side: moves.SideRemoved, Line: 2,
			},
			{Path: "a.go", Side: moves.SideRemoved, Line: 10}: {
				Path: "a.go", Side: moves.SideAdded, Line: 40,
			},
			{Path: "a.go", Side: moves.SideAdded, Line: 40}: {
				Path: "a.go", Side: moves.SideRemoved, Line: 10,
			},
		},
		Files: map[string]bool{"a.go": true, "b.go": true},
	}
	rows := []diff.Row{
		unchangedRow(1),
		{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "func moved() {"}},
			LeftLine: 2, MovedLeft: true,
		},
		unchangedRow(5),
		{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "func local() {"}},
			LeftLine: 10, MovedLeft: true,
		},
	}
	for line := 11; line < 40; line++ {
		rows = append(rows, unchangedRow(line))
	}
	rows = append(rows, diff.Row{
		Right:     []diff.Segment{{Kind: diff.KindAdded, Text: "func local() {"}},
		RightLine: 40, MovedRight: true,
	})
	return Model{
		width: 100, height: 16, focus: focusDiff, repo: "/tmp",
		stack: source.Stack{Local: []source.Entry{
			{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
		}},
		entryIdx: 1,
		files: []source.FileInfo{
			{Path: "a.go", Status: source.StatusModify},
			{Path: "b.go", Status: source.StatusModify},
		},
		fileIdx: 0, changeBlockIdx: 0, moves: index, diffRows: rows,
		findMatchIdx: -1,
	}
}

func unchangedRow(line int) diff.Row {
	return diff.Row{
		Left:     []diff.Segment{{Kind: diff.KindUnchanged, Text: "keep"}},
		Right:    []diff.Segment{{Kind: diff.KindUnchanged, Text: "keep"}},
		LeftLine: line, RightLine: line,
	}
}
