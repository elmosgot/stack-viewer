package diff

import (
	"bytes"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/formatters"
	"github.com/alecthomas/chroma/v3/lexers"
	"github.com/alecthomas/chroma/v3/styles"
)

var (
	lexerMu    sync.Mutex
	lexerCache = map[string]chroma.Lexer{}
)

func lexerFor(language string) chroma.Lexer {
	lexerMu.Lock()
	defer lexerMu.Unlock()
	if cached, ok := lexerCache[language]; ok {
		return cached
	}
	lexer := lexers.Get(language)
	if lexer == nil {
		return nil
	}
	lexer = chroma.Coalesce(lexer)
	lexerCache[language] = lexer
	return lexer
}

func highlightPlain(text, language string) string {
	if text == "" || language == "" {
		return text
	}
	lexer := lexerFor(language)
	if lexer == nil {
		return text
	}
	iterator, err := lexer.Tokenise(text)
	if err != nil {
		return text
	}
	style := styles.Get("swapoff")
	if style == nil {
		style = styles.Fallback
	}
	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}
	var buf bytes.Buffer
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return text
	}
	return strings.TrimRight(buf.String(), "\n")
}
