package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func sideScrollFixture(rows int) Model {
	diffRows := make([]diff.Row, rows)
	for i := range diffRows {
		text := string(rune('a' + i%26))
		// Keep every row as a change so CollapseUnchanged does not shrink the list.
		diffRows[i] = diff.Row{
			Left:  []diff.Segment{{Kind: diff.KindRemoved, Text: text}},
			Right: []diff.Segment{{Kind: diff.KindAdded, Text: text + "!"}},
		}
	}
	return Model{
		width: 100, height: 24, focus: focusDiff, fileIdx: 0,
		files:    []source.FileInfo{{Path: "a.go", Status: source.StatusModify}},
		diffRows: diffRows,
	}
}

func changeBlockFixture() Model {
	model := sideScrollFixture(8)
	// Split into two blocks with an unchanged gap that stays visible as context.
	model.diffRows[2] = diff.Row{
		Left:  []diff.Segment{{Kind: diff.KindUnchanged, Text: "gap"}},
		Right: []diff.Segment{{Kind: diff.KindUnchanged, Text: "gap"}},
	}
	model.diffRows[3] = diff.Row{
		Left:  []diff.Segment{{Kind: diff.KindUnchanged, Text: "gap2"}},
		Right: []diff.Segment{{Kind: diff.KindUnchanged, Text: "gap2"}},
	}
	return model
}
