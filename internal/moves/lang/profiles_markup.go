package lang

func cssProfile() Profile {
	return Profile{
		BlockComments: []BlockComment{{Start: "/*", End: "*/"}},
		Quotes:        []rune{'"', '\''},
		Keywords: keywordSet(
			"important", "from", "to", "var", "calc", "url", "rgb", "rgba",
		),
	}
}

func htmlProfile() Profile {
	return Profile{
		BlockComments: []BlockComment{{Start: "<!--", End: "-->"}},
		Quotes:        []rune{'"', '\''},
		Keywords: keywordSet(
			"div", "span", "class", "id", "href", "src", "script", "style",
			"html", "body", "head", "meta", "link", "form", "input", "button",
		),
	}
}

func markdownProfile() Profile {
	return Profile{
		BlockComments: []BlockComment{{Start: "<!--", End: "-->"}},
		Quotes:        []rune{'"', '\''},
		Keywords:      map[string]bool{},
	}
}

func jsonProfile() Profile {
	return Profile{
		Quotes:   []rune{'"'},
		Keywords: keywordSet("true", "false", "null"),
	}
}

func xmlProfile() Profile {
	return Profile{
		BlockComments: []BlockComment{{Start: "<!--", End: "-->"}},
		Quotes:        []rune{'"', '\''},
		Keywords:      map[string]bool{},
	}
}

func envProfile() Profile {
	return Profile{
		LineComments: []string{"#"},
		Quotes:       []rune{'"', '\''},
		Keywords:     map[string]bool{},
	}
}
