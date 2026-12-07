package diff

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	removedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffd7d7")).
			Background(lipgloss.Color("#5f0000"))
	addedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#d7ffd7")).
			Background(lipgloss.Color("#005f00"))
	removedGutterStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffd7d7")).
				Background(lipgloss.Color("#5f0000"))
	addedGutterStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#d7ffd7")).
				Background(lipgloss.Color("#005f00"))
	plainGutterStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#6c6c6c"))
	// ANSI 236 (#303030): slightly darker than 237; still visible without truecolor.
	lineNumBg    = lipgloss.Color("236")
	lineNumStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250")).
			Background(lineNumBg)
	addedLineNumStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#d7ffd7")).
				Background(lineNumBg)
	removedLineNumStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffd7d7")).
				Background(lineNumBg)
	collapseStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#8a8a8a")).Italic(true)
	searchHitStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#d7d7af")).
			Background(lipgloss.Color("#5f5f00"))
	searchCurrentStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffffd7")).
				Background(lipgloss.Color("#afaf00"))
	movedGutterStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#d7ffff")).
				Background(lipgloss.Color("#005f5f"))
	fuzzyGutterStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffd787")).
				Background(lipgloss.Color("#5f4700"))
)

func lineNumStyleForMode(mode paintMode) lipgloss.Style {
	switch mode {
	case paintModeAddedFile:
		return addedLineNumStyle
	case paintModeDeletedFile:
		return removedLineNumStyle
	default:
		return lineNumStyle
	}
}

func styleGutter(mark string, changeKind SegmentKind) string {
	text := " " + mark + " "
	if mark == "«" || mark == "»" {
		return movedGutterStyle.Render(text)
	}
	if mark == "~" {
		return fuzzyGutterStyle.Render(text)
	}
	if mark == "−" {
		return removedGutterStyle.Render(text)
	}
	if mark == "+" {
		return addedGutterStyle.Render(text)
	}
	return plainGutterStyle.Render(text)
}

func gutterMark(segments []Segment, kind SegmentKind, mark string) string {
	for _, segment := range segments {
		if segment.Kind == kind {
			return mark
		}
	}
	return " "
}

func paintSide(segments []Segment, language string, mode paintMode, query string, current bool) string {
	if mode != paintModeDiff {
		text, _ := expandTabs(joinSegments(segments), 0)
		return paintPlainWithSearch(text, language, query, current)
	}
	var out strings.Builder
	col := 0
	for _, segment := range segments {
		text, nextCol := expandTabs(segment.Text, col)
		out.WriteString(paintSegmentWithSearch(text, segment.Kind, language, query, current))
		col = nextCol
	}
	return out.String()
}

func joinSegments(segments []Segment) string {
	var out strings.Builder
	for _, segment := range segments {
		out.WriteString(segment.Text)
	}
	return out.String()
}
