package ui

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) diffPaneLines(width, innerH int) []string {
	switch {
	case model.loading:
		return []string{mutedStyle.Render(model.loadingLabel())}
	case model.errMsg != "" && len(model.diffRows) == 0 && model.diffStub == "":
		return []string{errStyle.Render(model.errMsg)}
	case model.diffStub != "":
		return []string{mutedStyle.Render("skipped: " + model.diffStub)}
	case len(model.diffRows) == 0:
		return []string{mutedStyle.Render("(no differences)")}
	}
	painted := model.paintDiffWindow(width, innerH)
	if painted == "" {
		return []string{}
	}
	return strings.Split(painted, "\n")
}

func (model Model) paintDiffWindow(width, innerH int) string {
	if model.crossPeer != nil {
		return model.paintCrossWindow(width, innerH)
	}
	display := model.diffDisplay()
	scroll := model.diffScroll
	if scroll < 0 || (len(display) > 0 && scroll >= len(display)) {
		scroll = 0
	}
	filePath, status := model.selectedFileMeta()
	cursorStart, cursorEnd := diff.ChangeBlockBounds(display, model.changeBlockIdx)
	currentMatch := model.currentFindRow()
	if model.singleColumnView() {
		end := scroll + innerH
		if end > len(display) {
			end = len(display)
		}
		oldLine, newLine := diff.StartingLineNumbers(display, scroll)
		return diff.FormatDisplayUnified(
			display[scroll:end], width, oldLine, newLine, filePath,
			scroll, cursorStart, cursorEnd, model.diffFind, currentMatch, model.diffColOffset,
		)
	}
	if model.rightOffset == 0 {
		end := scroll + innerH
		if end > len(display) {
			end = len(display)
		}
		oldLine, newLine := diff.StartingLineNumbers(display, scroll)
		return diff.FormatDisplay(
			display[scroll:end], width, oldLine, newLine, filePath, status,
			scroll, cursorStart, cursorEnd, model.diffFind, currentMatch, model.diffColOffset,
			model.diffLeftHalf,
		)
	}
	return diff.FormatDisplaySplit(
		display, width, innerH, scroll, scroll+model.rightOffset,
		filePath, status, cursorStart, cursorEnd, model.diffFind, currentMatch, model.diffColOffset,
		model.diffLeftHalf,
	)
}

func (model Model) selectedFileMeta() (string, source.Status) {
	files := model.filteredFiles()
	if model.fileIdx < 0 || model.fileIdx >= len(files) {
		return "", source.StatusModify
	}
	return files[model.fileIdx].Path, files[model.fileIdx].Status
}
