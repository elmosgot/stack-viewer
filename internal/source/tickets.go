package source

import (
	"regexp"
	"strings"
)

var ticketRE = regexp.MustCompile(`[A-Z]{2,}-\d+`)

// branchTickets returns Jira-style keys embedded in a branch name
// (e.g. BADM-3058, BADM-4031 from feature/BADM-3058-BADM-4031-…).
func branchTickets(branch string) []string {
	branch = strings.TrimPrefix(branch, "refs/heads/")
	return ticketRE.FindAllString(branch, -1)
}

// storyTicket returns the leading ticket when the branch embeds two or more
// tickets (subtask naming). Empty when the branch is not a double-ticket subtask.
func storyTicket(branch string) string {
	tickets := branchTickets(branch)
	if len(tickets) < 2 {
		return ""
	}
	return tickets[0]
}

// resolveStoryParent finds a single-ticket story branch among nodes for a
// double-ticket subtask. When several match, prefers the nearest tip by
// rev-list count (story..subtask).
func resolveStoryParent(repo, branch string, nodes map[string]*StackNode) string {
	key := storyTicket(branch)
	if key == "" {
		return ""
	}
	var candidates []string
	for name := range nodes {
		if name == branch {
			continue
		}
		tickets := branchTickets(name)
		if len(tickets) == 1 && tickets[0] == key {
			candidates = append(candidates, name)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	if len(candidates) == 1 {
		return candidates[0]
	}
	best := ""
	bestCount := -1
	for _, name := range candidates {
		count := revListCount(repo, name+".."+branch)
		if count <= 0 {
			continue
		}
		if best == "" || count < bestCount || (count == bestCount && name < best) {
			best = name
			bestCount = count
		}
	}
	if best != "" {
		return best
	}
	best = candidates[0]
	for _, name := range candidates[1:] {
		if name < best {
			best = name
		}
	}
	return best
}
