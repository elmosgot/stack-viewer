package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func findListFixture() Model {
	return Model{
		width: 100, height: 24, focus: focusSources,
		stack: source.Stack{
			Root: "main",
			Local: []source.Entry{
				{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
				{Kind: source.KindStash, ID: "stash@{0}", Label: "stash@{0}", Available: true},
				{Kind: source.KindStaged, ID: "staged", Label: "Staged", Available: true},
			},
		},
		expanded: map[string]bool{
			localGroupKey:    true,
			branchesGroupKey: true,
		},
		commitSelections: map[string]source.Entry{},
		entryIdx:         1, // Working tree after local\ header
		files: []source.FileInfo{
			{Path: "main.go", Status: source.StatusModify},
			{Path: "hooks.ts", Status: source.StatusModify},
			{Path: "readme.md", Status: source.StatusModify},
		},
		fileIdx:      0,
		findMatchIdx: -1,
	}
}

func findDiffFixture() Model {
	rows := make([]diff.Row, 20)
	for i := range rows {
		text := "line"
		rows[i] = diff.Row{
			Left:  []diff.Segment{{Kind: diff.KindUnchanged, Text: text}},
			Right: []diff.Segment{{Kind: diff.KindUnchanged, Text: text}},
		}
	}
	rows[3] = diff.Row{
		Left:  []diff.Segment{{Kind: diff.KindRemoved, Text: "needle here"}},
		Right: []diff.Segment{{Kind: diff.KindAdded, Text: "other"}},
	}
	rows[12] = diff.Row{
		Left:  []diff.Segment{{Kind: diff.KindUnchanged, Text: "keep"}},
		Right: []diff.Segment{{Kind: diff.KindAdded, Text: "second needle"}},
	}
	return Model{
		width: 100, height: 40, focus: focusDiff, findMatchIdx: -1,
		files:    []source.FileInfo{{Path: "a.go", Status: source.StatusModify}},
		fileIdx:  0,
		diffRows: rows,
	}
}
