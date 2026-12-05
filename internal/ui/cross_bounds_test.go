package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestPeerBlockBoundsAndAlign(t *testing.T) {
	index := moves.Index{
		Links: map[moves.Key]moves.Target{
			{Path: "a.php", Side: moves.SideRemoved, Line: 2}: {
				Path: "b.php", Side: moves.SideAdded, Line: 5, Fuzzy: true,
			},
			{Path: "b.php", Side: moves.SideAdded, Line: 5}: {
				Path: "a.php", Side: moves.SideRemoved, Line: 2, Fuzzy: true,
			},
			{Path: "a.php", Side: moves.SideRemoved, Line: 3}: {
				Path: "b.php", Side: moves.SideAdded, Line: 6, Fuzzy: true,
			},
			{Path: "b.php", Side: moves.SideAdded, Line: 6}: {
				Path: "a.php", Side: moves.SideRemoved, Line: 3, Fuzzy: true,
			},
		},
		Files: map[string]bool{"a.php": true, "b.php": true},
	}
	model := Model{
		width: 100, height: 24, focus: focusDiff,
		files: []source.FileInfo{
			{Path: "a.php", Status: source.StatusModify},
			{Path: "b.php", Status: source.StatusModify},
		},
		fileIdx: 0, changeBlockIdx: 0, moves: index,
		diffRows: []diff.Row{
			{Left: []diff.Segment{{Kind: diff.KindUnchanged, Text: "keep"}}, LeftLine: 1, RightLine: 1},
			{
				Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "moved1"}},
				LeftLine: 2, MovedLeft: true, FuzzyLeft: true,
			},
			{
				Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "moved2"}},
				LeftLine: 3, MovedLeft: true, FuzzyLeft: true,
			},
		},
		crossPeer: &crossPeer{
			path: "b.php", status: source.StatusModify, holdLeft: true,
			landLine: 5, landSide: moves.SideAdded, fromLine: 2,
			rows: []diff.Row{
				{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "pad"}}, RightLine: 4},
				{
					Right:     []diff.Segment{{Kind: diff.KindAdded, Text: "moved1"}},
					RightLine: 5, MovedRight: true, FuzzyRight: true,
				},
				{
					Right:     []diff.Segment{{Kind: diff.KindAdded, Text: "moved2"}},
					RightLine: 6, MovedRight: true, FuzzyRight: true,
				},
			},
		},
		findMatchIdx: -1,
	}
	peerDisp := diff.CollapseUnchanged(model.crossPeer.rows)
	start, end := model.peerBlockBounds(peerDisp)
	if start != 1 || end != 3 {
		t.Fatalf("bounds=%d,%d", start, end)
	}
	model.diffScroll = 0
	model = model.alignPeerToBlock()
	// curStart=1, offsetInView=1, peerStart=1 -> scroll 0
	if model.crossPeer.scroll != 0 {
		t.Fatalf("peer.scroll=%d", model.crossPeer.scroll)
	}
	next, _ := model.jumpNextBlock()
	got := next.(Model)
	if got.crossPeer == nil {
		t.Fatal("peer cleared")
	}
}
