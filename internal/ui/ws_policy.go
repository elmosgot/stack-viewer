package ui

func nextWhitespacePolicy(policy string) string {
	switch policy {
	case wsIgnore:
		return wsDefault
	case wsDefault:
		return wsTrim
	default:
		return wsIgnore
	}
}

func whitespaceLabel(policy string) string {
	switch policy {
	case wsIgnore:
		return "ws:ignore"
	case wsDefault:
		return "ws:exact"
	default:
		return "ws:trim"
	}
}
