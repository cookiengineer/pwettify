package shell

import "bytes"
import "mvdan.cc/sh/v3/syntax"

func Format(buffer []byte) ([]byte, error) {

	file, err := parse(buffer)

	if err != nil {
		return nil, err
	}

	var result bytes.Buffer

	printer := syntax.NewPrinter(syntax.Indent(0))

	if err := printer.Print(&result, file); err != nil {
		return nil, err
	}

	return result.Bytes(), nil

}

func parse(buffer []byte) (*syntax.File, error) {

	variants := []syntax.LangVariant{
		syntax.LangBash,
		syntax.LangZsh,
		syntax.LangPOSIX,
		syntax.LangMirBSDKorn,
	}

	var lastError error

	for _, variant := range variants {

		parser := syntax.NewParser(syntax.KeepComments(true), syntax.Variant(variant))
		file, err := parser.Parse(bytes.NewReader(buffer), "")

		if err == nil {
			return file, nil
		}

		lastError = err

	}

	return nil, lastError

}
