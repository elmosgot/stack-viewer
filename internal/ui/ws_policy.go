package ui

func nextWhitespacePolicy(policy string) string {
	switch policy {
	case "ignore":
		return "default"
	case "default":
		return "trim"
	default:
		return "ignore"
	}
}

func whitespaceLabel(policy string) string {
	switch policy {
	case "ignore":
		return "ws:ignore"
	case "default":
		return "ws:exact"
	default:
		return "ws:trim"
	}
}
