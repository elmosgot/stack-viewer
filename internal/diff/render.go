package diff

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/elmosgot/stack-viewer/internal/source"
)

// FormatRows paints Zooid-style side-by-side rows for the terminal.
func FormatRows(rows []Row, width int, filePath string, status source.Status) string {
	display := CollapseUnchanged(rows)
	return FormatDisplay(display, width, 1, 1, filePath, status, 0, -1, -1, "", -1, 0)
}

// FormatDisplay paints already-collapsed display rows from the given line counters.
// windowStart is the absolute display index of display[0].
// cursorStart/cursorEnd mark the current change-block [start, end); use -1 for none.
// currentMatch is the absolute display index of the active find hit; use -1 for none.
// colOffset skips that many display columns of code before fitting into codeW.
func FormatDisplay(
	display []DisplayRow,
	width, oldLine, newLine int,
	filePath string,
	status source.Status,
	windowStart, cursorStart, cursorEnd int,
	query string,
	currentMatch, colOffset int,
) string {
	codeW := displayCodeWidth(width, singleColumn(status))
	language := LanguageForPath(filePath)
	oldLine, newLine = clampStartLines(oldLine, newLine)
	var out strings.Builder
	for offset, item := range display {
		absIndex := windowStart + offset
		cursor := absIndex >= cursorStart && absIndex < cursorEnd
		current := query != "" && absIndex == currentMatch
		if item.Kind == displayKindCollapse {
			oldLine, newLine = writeCollapseRow(&out, item.HiddenCount, width, oldLine, newLine)
		} else {
			line, nextOld, nextNew := paintDisplayRow(
				item.Row, oldLine, newLine, codeW, language, status, cursor, query, current, colOffset,
			)
			out.WriteString(line)
			out.WriteByte('\n')
			oldLine, newLine = nextOld, nextNew
		}
	}
	return strings.TrimRight(out.String(), "\n")
}

// DisplayCodeWidth is the per-side (or full) code column width for a pane.
func DisplayCodeWidth(width int, single bool) int {
	return displayCodeWidth(width, single)
}

func displayCodeWidth(width int, single bool) int {
	if width < 20 {
		width = 20
	}
	var codeW int
	if single {
		codeW = width - 8
	} else {
		codeW = width/2 - 7
	}
	if codeW < 4 {
		return 4
	}
	return codeW
}

func padTrunc(text string, width int) string {
	plain := lipgloss.Width(text)
	if plain > width {
		return truncateANSI(text, width)
	}
	return text + strings.Repeat(" ", width-plain)
}

func padLeft(text string, width int) string {
	plain := lipgloss.Width(text)
	if plain >= width {
		return text
	}
	return strings.Repeat(" ", width-plain) + text
}

func truncateANSI(text string, width int) string {
	if lipgloss.Width(text) <= width {
		return text
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(text)
}

// sliceANSI returns the display-column window [start, start+width) of text,
// preserving ANSI sequences.
func sliceANSI(text string, start, width int) string {
	if width <= 0 {
		return ""
	}
	if start < 0 {
		start = 0
	}
	plain := ansi.StringWidth(text)
	if start >= plain {
		return ""
	}
	end := start + width
	if end > plain {
		end = plain
	}
	return ansi.Cut(text, start, end)
}

// MaxCodeColOffset is the largest horizontal scroll that still shows code.
func MaxCodeColOffset(display []DisplayRow, codeW int) int {
	if codeW < 1 {
		codeW = 1
	}
	maxW := 0
	for _, item := range display {
		if item.Kind == displayKindCollapse {
			continue
		}
		if w := sidePlainWidth(item.Row.Left); w > maxW {
			maxW = w
		}
		if w := sidePlainWidth(item.Row.Right); w > maxW {
			maxW = w
		}
	}
	if maxW <= codeW {
		return 0
	}
	return maxW - codeW
}

func sidePlainWidth(segments []Segment) int {
	text, _ := expandTabs(joinSegments(segments), 0)
	return lipgloss.Width(text)
}

func clampStartLines(oldLine, newLine int) (int, int) {
	if oldLine < 1 {
		oldLine = 1
	}
	if newLine < 1 {
		newLine = 1
	}
	return oldLine, newLine
}

func writeCollapseRow(
	out *strings.Builder,
	hiddenCount, width, oldLine, newLine int,
) (int, int) {
	label := fmt.Sprintf("⋯ %d unchanged lines", hiddenCount)
	out.WriteString(collapseStyle.Render(padTrunc(label, width)))
	out.WriteByte('\n')
	return oldLine + hiddenCount, newLine + hiddenCount
}
