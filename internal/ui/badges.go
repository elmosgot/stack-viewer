package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

const staleAfter = 30 * 24 * time.Hour

type badge struct {
	text  string
	color lipgloss.Color
}

var (
	badgeGreen  = lipgloss.Color("40")
	badgeBlue   = lipgloss.Color("39")
	badgeRed    = lipgloss.Color("196")
	badgeYellow = lipgloss.Color("220")
	badgeCyan   = lipgloss.Color("51")
	badgeOrange = lipgloss.Color("208")
	badgeMuted  = lipgloss.Color("245")
	badgeWhite  = lipgloss.Color("252")
)

func nodeBadges(node *source.StackNode) []badge {
	if node == nil {
		return nil
	}
	out := make([]badge, 0, 8)
	if node.WorktreePath != "" {
		out = append(out, badge{text: "wt", color: badgeMuted})
	}
	if node.PR != nil {
		out = append(out, badge{text: fmt.Sprintf("#%d", node.PR.Number), color: badgeWhite})
		out = append(out, prFlags(node.PR)...)
	}
	if node.Current {
		out = append(out, badge{text: "*", color: badgeWhite})
	}
	out = append(out, branchFlags(node)...)
	return out
}

func branchFlags(node *source.StackNode) []badge {
	if node == nil || node.OrphanPR {
		return nil
	}
	out := make([]badge, 0, 6)
	if node.Merged {
		out = append(out, badge{text: "M", color: badgeGreen})
	}
	if node.UpstreamGone {
		out = append(out, badge{text: "G", color: badgeOrange})
	} else if node.Upstream == "" && !node.OrphanWT {
		out = append(out, badge{text: "L", color: badgeMuted})
	}
	if node.Ahead > 0 {
		out = append(out, badge{text: fmt.Sprintf("↑%d", node.Ahead), color: badgeYellow})
	}
	if node.Behind > 0 {
		out = append(out, badge{text: fmt.Sprintf("↓%d", node.Behind), color: badgeCyan})
	}
	if !node.LastCommit.IsZero() && time.Since(node.LastCommit) > staleAfter {
		out = append(out, badge{text: "S", color: badgeMuted})
	}
	if node.Dirty {
		out = append(out, badge{text: "W", color: badgeYellow})
	}
	return out
}

func prFlags(info *source.PRInfo) []badge {
	if info == nil {
		return nil
	}
	out := make([]badge, 0, 4)
	if info.Draft {
		out = append(out, badge{text: "D", color: badgeBlue})
	} else {
		out = append(out, badge{text: "R", color: badgeGreen})
	}
	switch info.Review {
	case "approved":
		out = append(out, badge{text: "A", color: badgeGreen})
	case "changes":
		out = append(out, badge{text: "C", color: badgeRed})
	}
	switch info.CI {
	case "pass":
		out = append(out, badge{text: "✓", color: badgeGreen})
	case "fail":
		out = append(out, badge{text: "✗", color: badgeRed})
	case "pending":
		out = append(out, badge{text: "…", color: badgeYellow})
	}
	if info.Conflict {
		out = append(out, badge{text: "X", color: badgeRed})
	}
	return out
}

func badgesText(bs []badge) string {
	if len(bs) == 0 {
		return ""
	}
	parts := make([]string, len(bs))
	for i, b := range bs {
		parts[i] = b.text
	}
	return strings.Join(parts, " ")
}

func badgesHas(bs []badge, want string) bool {
	for _, b := range bs {
		if b.text == want {
			return true
		}
	}
	return false
}

func badgesWidth(bs []badge) int {
	if len(bs) == 0 {
		return 0
	}
	w := 2 // leading spaces
	for i, b := range bs {
		if i > 0 {
			w++
		}
		w += lipgloss.Width(b.text)
	}
	return w
}

// fitBadges drops/truncates trailing badges so the rendered badge strip
// fits in maxWidth columns (including the leading "  ").
func fitBadges(bs []badge, maxWidth int) []badge {
	if len(bs) == 0 || maxWidth <= 0 {
		return nil
	}
	if badgesWidth(bs) <= maxWidth {
		return bs
	}
	out := append([]badge(nil), bs...)
	for len(out) > 0 && badgesWidth(out) > maxWidth {
		last := len(out) - 1
		over := badgesWidth(out) - maxWidth
		tw := lipgloss.Width(out[last].text)
		if tw > over {
			out[last].text = truncate(out[last].text, tw-over)
			if out[last].text == "" || badgesWidth(out) > maxWidth {
				out = out[:last]
			}
			continue
		}
		out = out[:last]
	}
	return out
}

func renderBadges(bs []badge, bg lipgloss.Color) string {
	if len(bs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(bs)*2)
	parts = append(parts, styleBadge("  ", badgeMuted, bg))
	for i, b := range bs {
		if i > 0 {
			parts = append(parts, styleBadge(" ", badgeMuted, bg))
		}
		parts = append(parts, styleBadge(b.text, b.color, bg))
	}
	return strings.Join(parts, "")
}

func styleBadge(text string, fg, bg lipgloss.Color) string {
	style := lipgloss.NewStyle().Foreground(fg)
	if bg != "" {
		style = style.Background(bg)
	}
	return style.Render(text)
}

func rowBackground(state rowState) lipgloss.Color {
	switch state {
	case rowFocused:
		return lipgloss.Color("62")
	case rowSelected:
		return lipgloss.Color("237")
	default:
		return ""
	}
}
