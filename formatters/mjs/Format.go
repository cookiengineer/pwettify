package mjs

import "github.com/evanw/esbuild/pkg/api"
import "fmt"
import "strings"

func Format(buffer []byte) ([]byte, error) {

	result := api.Transform(string(buffer), api.TransformOptions{
		Loader:            api.LoaderJS,
		MinifyWhitespace:  false,
		MinifyIdentifiers: false,
		MinifySyntax:      false,
		Format:            api.FormatESModule,
		Target:            api.ES2024,
	})

	if len(result.Errors) != 0 {
		return nil, fmt.Errorf("esbuild: %s", result.Errors[0].Text)
	}

	lines := strings.Split(string(result.Code), "\n")

	for l, line := range lines {
		lines[l] = replacePrefix(line, "  ", "\t")
	}

	return []byte(strings.Join(lines, "\n")), nil

}
