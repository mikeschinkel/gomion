package gomtui

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/mikeschinkel/go-dt"
)

// HighlightCode returns syntax-highlighted code as ANSI-styled string
func HighlightCode(code string, language string) (result string, err error) {
	var lexer chroma.Lexer
	var style *chroma.Style
	var formatter chroma.Formatter
	var iterator chroma.Iterator
	var buf bytes.Buffer

	lexer = lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	style = styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}

	formatter = formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}

	iterator, err = lexer.Tokenise(nil, code)
	if err != nil {
		err = NewErr(ErrSyntaxHighlight, err)
		goto end
	}

	err = formatter.Format(&buf, style, iterator)
	if err != nil {
		err = NewErr(ErrSyntaxHighlight, err)
		goto end
	}

	result = buf.String()

end:
	return result, err
}

// DetectChromaLexerName returns language name based on file extension
func DetectChromaLexerName(filename dt.RelFilepath) (name string) {
	var lexer chroma.Lexer
	var config *chroma.Config

	name = "text"

	ext := filename.Ext()
	if ext == "" {
		goto end
	}

	lexer = lexers.Match(string(filename))
	if lexer == nil {
		goto end
	}

	config = lexer.Config()
	if config == nil {
		goto end
	}
	if len(config.Aliases) == 0 {
		goto end
	}

	name = config.Aliases[0]

end:
	return name
}

// HighlightLines returns highlighted code split into lines
// Each line is a separate ANSI-styled string
func HighlightLines(code string, language string) (lines []string, err error) {
	var highlighted string

	highlighted, err = HighlightCode(code, language)
	if err != nil {
		goto end
	}

	lines = strings.Split(highlighted, "\n")

end:
	return lines, err
}
