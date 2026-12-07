package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestJumpFromKey(t *testing.T) {
	if _, ok := jumpFromKey("f1"); !ok {
		t.Fatal("f1")
	}
	if _, ok := jumpFromKey("f2"); !ok {
		t.Fatal("f2")
	}
	if _, ok := jumpFromKey("f3"); ok {
		t.Fatal("f3 should be gone")
	}
}

func TestJumpToLocal(t *testing.T) {
	model := findListFixture()
	model = jumpToLocal(model)
	entry := model.selectedEntry()
	if entry.Kind != source.KindWorking {
		t.Fatalf("got %+v", entry)
	}
}
