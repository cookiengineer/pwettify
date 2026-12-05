package php

import "bytes"
import "fmt"
import "github.com/VKCOM/php-parser/pkg/conf"
import parsererrors "github.com/VKCOM/php-parser/pkg/errors"
import "github.com/VKCOM/php-parser/pkg/parser"
import "github.com/VKCOM/php-parser/pkg/version"
import "github.com/VKCOM/php-parser/pkg/visitor/formatter"
import "github.com/VKCOM/php-parser/pkg/visitor/printer"
import "strings"

func Format(buffer []byte) ([]byte, error) {

	if hasComments(buffer) {
		return []byte(formatPreservingComments(buffer)), nil
	}

	var parseErrors []*parsererrors.Error

	root, err := parser.Parse(buffer, conf.Config{
		Version: &version.Version{Major: 8, Minor: 1},
		ErrorHandlerFunc: func(current *parsererrors.Error) {
			parseErrors = append(parseErrors, current)
		},
	})

	if err != nil {
		return nil, err
	}

	if len(parseErrors) != 0 {
		return nil, fmt.Errorf("%s", parseErrors[0].String())
	}

	root.Accept(formatter.NewFormatter())

	var result bytes.Buffer

	root.Accept(printer.NewPrinter(&result).WithState(printer.PrinterStatePHP))

	return []byte(convertIndent(result.String())), nil

}

func convertIndent(input string) string {

	lines := strings.Split(input, "\n")
	heredoc := ""

	var result strings.Builder

	for _, line := range lines {

		if heredoc != "" {

			result.WriteString(line)
			result.WriteByte('\n')

			trimmed := strings.TrimSpace(line)

			if trimmed == heredoc || trimmed == heredoc+";" {
				heredoc = ""
			}

			continue

		}

		if strings.Contains(line, "<<<") {
			heredoc = heredocName(line)
		}

		leading := 0

		for leading < len(line) && line[leading] == ' ' {
			leading++
		}

		result.WriteString(strings.Repeat("\t", leading/4))
		result.WriteString(strings.Repeat(" ", leading%4))
		result.WriteString(line[leading:])
		result.WriteByte('\n')

	}

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return ""
	}

	return output + "\n"

}

func heredocName(line string) string {

	index := strings.Index(line, "<<<")

	if index < 0 {
		return ""
	}

	value := strings.TrimSpace(line[index+3:])
	value = strings.TrimPrefix(value, "\"")
	value = strings.TrimPrefix(value, "'")

	end := 0

	for end < len(value) {

		char := value[end]

		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '_' {
			end++
			continue
		}

		break

	}

	if end == 0 {
		return ""
	}

	return value[:end]

}
