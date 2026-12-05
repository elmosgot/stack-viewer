package diff

import "strings"

func paintPlainWithSearch(text, language, query string, current bool) string {
	if query == "" {
		return highlightPlain(text, language)
	}
	return paintSearchRuns(text, query, current, func(part string) string {
		return highlightPlain(part, language)
	})
}

func paintSegmentWithSearch(text string, kind SegmentKind, language, query string, current bool) string {
	paint := func(part string) string {
		switch kind {
		case KindRemoved:
			return removedStyle.Render(part)
		case KindAdded:
			return addedStyle.Render(part)
		default:
			return highlightPlain(part, language)
		}
	}
	if query == "" {
		return paint(text)
	}
	return paintSearchRuns(text, query, current, paint)
}

func paintSearchRuns(text, query string, current bool, paint func(string) string) string {
	if text == "" {
		return ""
	}
	lowerText := strings.ToLower(text)
	lowerQuery := strings.ToLower(query)
	if lowerQuery == "" {
		return paint(text)
	}
	hitStyle := searchHitStyle
	if current {
		hitStyle = searchCurrentStyle
	}
	var out strings.Builder
	start := 0
	for start <= len(text) {
		rel := strings.Index(lowerText[start:], lowerQuery)
		if rel < 0 {
			out.WriteString(paint(text[start:]))
			break
		}
		idx := start + rel
		if idx > start {
			out.WriteString(paint(text[start:idx]))
		}
		end := idx + len(query)
		if end > len(text) {
			end = len(text)
		}
		out.WriteString(hitStyle.Render(text[idx:end]))
		start = end
		if start == idx {
			break
		}
	}
	return out.String()
}
