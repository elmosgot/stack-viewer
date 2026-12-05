package lang

func phpProfile() Profile {
	line, block := cFamilyComments()
	return Profile{
		LineComments: append(line, "#"), BlockComments: block,
		Quotes: []rune{'"', '\''},
		Keywords: keywordSet(
			"function", "return", "if", "else", "elseif", "while", "foreach",
			"for", "class", "public", "private", "protected", "static", "new",
			"use", "namespace", "null", "true", "false", "array", "echo",
		),
	}
}

func typescriptProfile() Profile {
	line, block := cFamilyComments()
	return Profile{
		LineComments: line, BlockComments: block,
		Quotes: []rune{'"', '\'', '`'},
		Keywords: keywordSet(
			"function", "return", "if", "else", "while", "for", "class",
			"const", "let", "var", "import", "export", "from", "async", "await",
			"type", "interface", "extends", "implements", "new", "null", "undefined",
		),
	}
}

func javascriptProfile() Profile {
	p := typescriptProfile()
	delete(p.Keywords, "type")
	delete(p.Keywords, "interface")
	delete(p.Keywords, "implements")
	return p
}

func pythonProfile() Profile {
	return Profile{
		LineComments: []string{"#"},
		Quotes:       []rune{'"', '\''},
		Keywords: keywordSet(
			"def", "return", "if", "elif", "else", "while", "for", "class",
			"import", "from", "as", "with", "try", "except", "None", "True", "False",
			"async", "await", "yield", "lambda", "pass",
		),
	}
}

func rustProfile() Profile {
	line, block := cFamilyComments()
	return Profile{
		LineComments: line, BlockComments: block,
		Quotes: []rune{'"', '\''},
		Keywords: keywordSet(
			"fn", "return", "if", "else", "while", "for", "loop", "match",
			"let", "mut", "struct", "enum", "impl", "trait", "use", "mod",
			"pub", "async", "await", "self", "Self", "true", "false",
		),
	}
}

func goProfile() Profile {
	line, block := cFamilyComments()
	return Profile{
		LineComments: line, BlockComments: block,
		Quotes: []rune{'"', '\'', '`'},
		Keywords: keywordSet(
			"func", "return", "if", "else", "for", "range", "switch", "case",
			"struct", "interface", "type", "var", "const", "package", "import",
			"go", "defer", "chan", "map", "nil", "true", "false",
		),
	}
}

func cProfile() Profile {
	line, block := cFamilyComments()
	return Profile{
		LineComments: line, BlockComments: block,
		Quotes: []rune{'"', '\''},
		Keywords: keywordSet(
			"return", "if", "else", "while", "for", "switch", "case", "struct",
			"typedef", "enum", "void", "int", "char", "float", "double", "const",
			"static", "extern", "sizeof", "NULL",
		),
	}
}

func cppProfile() Profile {
	p := cProfile()
	for _, w := range []string{
		"class", "public", "private", "protected", "namespace", "template",
		"typename", "new", "delete", "true", "false", "nullptr",
	} {
		p.Keywords[w] = true
	}
	return p
}
