package ui

import (
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func (model Model) onGotoKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case keyEsc:
		model.gotoActive = false
		model.gotoInput = ""
		model.gotoPR = false
		return model, nil
	case keyEnter:
		return model.submitGoto()
	case keyBackspace:
		if len(model.gotoInput) > 0 {
			model.gotoInput = model.gotoInput[:len(model.gotoInput)-1]
		}
		return model, nil
	}
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		model.gotoInput += key
	}
	return model, nil
}

func (model Model) openGoto() (tea.Model, tea.Cmd) {
	model.findActive = false
	model.findInput = ""
	model.gotoActive = true
	model.gotoInput = ""
	model.gotoPR = model.focus != focusDiff
	model.status = ""
	return model, nil
}

func (model Model) submitGoto() (tea.Model, tea.Cmd) {
	if model.gotoPR {
		return model.submitGotoPR()
	}
	return model.submitGotoLine()
}

func (model Model) submitGotoLine() (tea.Model, tea.Cmd) {
	model.gotoActive = false
	line, err := strconv.Atoi(model.gotoInput)
	model.gotoInput = ""
	if err != nil || line < 1 {
		model.status = "invalid line"
		return model, nil
	}
	display := model.diffDisplay()
	index := diff.DisplayIndexForNewLine(display, line)
	if index < 0 {
		model.status = "invalid line"
		return model, nil
	}
	model.focus = focusDiff
	model.rightOffset = 0
	model.diffColOffset = 0
	model.diffScroll = scrollToChangeBlock(
		model.diffScroll, index, len(display), model.diffVisibleRows(),
	)
	if block := diff.ChangeBlockIndex(display, index); block >= 0 {
		model.changeBlockIdx = block
	}
	model.status = ""
	return model, nil
}
