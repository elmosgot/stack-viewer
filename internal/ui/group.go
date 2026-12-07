package ui

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

// F1/F2 jump targets after stack tree replaced F1–F4 groups.
func jumpFromKey(key string) (fn func(Model) Model, ok bool) {
	switch key {
	case "f1":
		return jumpToLocal, true
	case "f2":
		return jumpToCurrentBranch, true
	default:
		return nil, false
	}
}

func jumpToLocal(model Model) Model {
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.expanded[localGroupKey] = true
	rows := model.sourceRows()
	for i, row := range rows {
		if row.selectable && row.entry.Kind == source.KindWorking {
			model.entryIdx = i
			model.syncEntryScroll()
			return model
		}
	}
	idx := firstSelectableRow(rows)
	if idx >= 0 {
		model.entryIdx = idx
		model.syncEntryScroll()
	}
	return model
}

func jumpToCurrentBranch(model Model) Model {
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.expanded[branchesGroupKey] = true
	rows := model.sourceRows()
	for i, row := range rows {
		if row.nodeKey != "" && !strings.HasPrefix(row.nodeKey, "group:") &&
			row.expandable && badgesHas(row.badges, "*") {
			model.entryIdx = i
			model.syncEntryScroll()
			return model
		}
	}
	for i, row := range rows {
		if row.nodeKey != "" && !strings.HasPrefix(row.nodeKey, "group:") && row.expandable {
			model.entryIdx = i
			model.syncEntryScroll()
			return model
		}
	}
	return model
}
