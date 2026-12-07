package ui

type viewMode int

const (
	viewSplit viewMode = iota
	viewUnified
	viewInline
)

func (mode viewMode) next() viewMode {
	switch mode {
	case viewSplit:
		return viewUnified
	case viewUnified:
		return viewInline
	default:
		return viewSplit
	}
}

func (mode viewMode) label() string {
	switch mode {
	case viewUnified:
		return "unified"
	case viewInline:
		return "inline"
	default:
		return ""
	}
}

func (model Model) singleColumnView() bool {
	return model.viewMode == viewUnified || model.viewMode == viewInline
}
