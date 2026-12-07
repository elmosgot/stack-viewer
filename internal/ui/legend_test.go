package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestLegendToggleAndEsc(t *testing.T) {
	model := Model{width: 140, height: 60}
	got, _ := model.onKey(keyMsg("i"))
	m := got.(Model)
	if !m.legendActive {
		t.Fatal("i should open legend")
	}
	view := m.View()
	if !strings.Contains(view, "Legend") {
		t.Fatalf("missing Legend title: %q", view)
	}
	if !strings.Contains(view, "merged into default") {
		t.Fatalf("missing branch M meaning: %q", view)
	}
	if !strings.Contains(view, "added") || !strings.Contains(view, "modified") ||
		!strings.Contains(view, "deleted") {
		t.Fatalf("missing file A/M/D meanings: %q", view)
	}
	if !strings.Contains(view, "stack-viewer") {
		t.Fatalf("dimmed background should keep UI text: %q", view)
	}
	if !strings.Contains(view, "Hotkeys") {
		t.Fatalf("missing Hotkeys section: %q", view)
	}
	if !strings.Contains(view, "cycle focus") || !strings.Contains(view, "refresh") ||
		!strings.Contains(view, "quit") {
		t.Fatalf("missing hotkey blurbs: %q", view)
	}
	got, _ = m.onKey(keyMsg("i"))
	m = got.(Model)
	if m.legendActive {
		t.Fatal("second i should close legend")
	}
	m.legendActive = true
	got, _ = m.onKey(tea.KeyMsg{Type: tea.KeyEsc})
	m = got.(Model)
	if m.legendActive {
		t.Fatal("esc should close legend")
	}
}

func TestLegendScroll(t *testing.T) {
	model := Model{width: 110, height: 24}
	got, _ := model.onKey(keyMsg("i"))
	m := got.(Model)
	if !m.legendActive {
		t.Fatal("i should open legend")
	}
	if m.legendScroll != 0 {
		t.Fatalf("open should reset scroll, got %d", m.legendScroll)
	}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "↓ more below") {
		t.Fatalf("short terminal should show more-below cue: %q", view)
	}
	if strings.Contains(view, "↑ more above") {
		t.Fatalf("top of legend should not show more-above: %q", view)
	}
	if strings.Contains(view, "quit") {
		t.Fatalf("last hotkey should be clipped until scrolled: %q", view)
	}
	if !strings.Contains(view, "↑↓ scroll") {
		t.Fatalf("scrollable legend should mention scroll in footer: %q", view)
	}

	for i := 0; i < 80; i++ {
		got, _ = m.onKey(keyMsg("down"))
		m = got.(Model)
	}
	view = ansi.Strip(m.View())
	if !strings.Contains(view, "quit") {
		t.Fatalf("after scrolling down, quit hotkey should appear: %q", view)
	}
	if strings.Contains(view, "↓ more below") {
		t.Fatalf("bottom of legend should clear more-below cue: %q", view)
	}
	if !strings.Contains(view, "↑ more above") {
		t.Fatalf("scrolled legend should show more-above cue: %q", view)
	}

	got, _ = m.onKey(keyMsg("up"))
	m = got.(Model)
	if m.legendScroll <= 0 {
		t.Fatal("up should reduce legendScroll from bottom")
	}
	got, _ = m.onKey(keyMsg("k"))
	m = got.(Model)
	got, _ = m.onKey(keyMsg("j"))
	m = got.(Model)
}

func TestLegendBoxFitsTerminal(t *testing.T) {
	for _, width := range []int{80, 100, 110, 140} {
		for _, height := range []int{16, 24, 40, 60} {
			for _, scroll := range []int{0, 5, 40, 80} {
				box := legendBox(width, height, scroll)
				gotH := lipgloss.Height(box)
				gotW := lipgloss.Width(box)
				if gotH > height {
					t.Fatalf("w=%d h=%d scroll=%d: box height %d exceeds terminal", width, height, scroll, gotH)
				}
				if gotW > width {
					t.Fatalf("w=%d h=%d scroll=%d: box width %d exceeds terminal", width, height, scroll, gotW)
				}
				maxBoxH := legendMaxBoxHeight(height)
				maxBoxW := legendMaxBoxWidth(width)
				if gotH > maxBoxH {
					t.Fatalf("w=%d h=%d scroll=%d: box height %d exceeds max %d", width, height, scroll, gotH, maxBoxH)
				}
				if gotW > maxBoxW {
					t.Fatalf("w=%d h=%d scroll=%d: box width %d exceeds max %d", width, height, scroll, gotW, maxBoxW)
				}
				plain := ansi.Strip(box)
				lines := strings.Split(plain, "\n")
				if len(lines) == 0 {
					t.Fatalf("empty legend box at w=%d h=%d", width, height)
				}
				if !strings.Contains(lines[0], "╭") || !strings.Contains(lines[0], "╮") {
					t.Fatalf("missing top border at w=%d h=%d: %q", width, height, lines[0])
				}
				last := lines[len(lines)-1]
				if !strings.Contains(last, "╰") || !strings.Contains(last, "╯") {
					t.Fatalf("missing bottom border at w=%d h=%d: %q", width, height, last)
				}
			}
		}
	}
}

func TestLegendViewShowsRightBorder(t *testing.T) {
	for _, width := range []int{80, 100, 110} {
		m := Model{width: width, height: 40, legendActive: true}
		view := ansi.Strip(m.View())
		if !strings.Contains(view, "╮") || !strings.Contains(view, "╯") {
			t.Fatalf("width=%d: right border corners missing from view", width)
		}
		for _, ln := range strings.Split(view, "\n") {
			if w := lipgloss.Width(ln); w > width {
				t.Fatalf("width=%d: view line wider than terminal (%d): %q", width, w, ln)
			}
		}
	}
}

func TestLegendStacksHotkeysWhenNarrow(t *testing.T) {
	wide := legendScrollableLines(200)
	narrow := legendScrollableLines(70)
	if len(narrow) <= len(wide) {
		t.Fatalf("narrow layout should be taller when hotkeys stack: narrow=%d wide=%d", len(narrow), len(wide))
	}
	wideText := strings.Join(wide, "\n")
	narrowText := strings.Join(narrow, "\n")
	if !strings.Contains(wideText, "Hotkeys") || !strings.Contains(narrowText, "Hotkeys") {
		t.Fatal("both layouts should include Hotkeys")
	}
	// Wide three-column row keeps Hotkeys on the same band as Sources.
	wideJoined := false
	for _, ln := range wide {
		if strings.Contains(ansi.Strip(ln), "Sources") && strings.Contains(ansi.Strip(ln), "Hotkeys") {
			wideJoined = true
			break
		}
	}
	if !wideJoined {
		t.Fatalf("wide layout should keep Hotkeys beside Sources: %q", wideText)
	}
	for _, ln := range narrow {
		plain := ansi.Strip(ln)
		if strings.Contains(plain, "Sources") && strings.Contains(plain, "Hotkeys") {
			t.Fatalf("narrow layout should stack Hotkeys below, not beside Sources: %q", plain)
		}
	}
	m := Model{width: 80, height: 40, legendActive: true}
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Hotkeys") {
		t.Fatalf("narrow view should still show Hotkeys section: %q", view)
	}
	if !strings.Contains(view, "cycle focus") {
		t.Fatalf("narrow stacked legend should show hotkey blurbs without clipping the section away: %q", view)
	}
}

func TestHelpMentionsLegend(t *testing.T) {
	if !strings.Contains(helpLine(), "i legend") {
		t.Fatalf("help missing i legend: %q", helpLine())
	}
}
