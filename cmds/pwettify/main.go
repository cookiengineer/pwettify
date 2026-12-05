package main

import "pwettify/formatters"
import "fmt"
import "os"
import "path/filepath"
import "sort"
import "strings"

func showHelp() {

	extensions := make([]string, 0)

	for ext, _ := range formatters.Formatters {
		extensions = append(extensions, ext)
	}

	sort.Strings(extensions)

	fmt.Println("Usage:                pwettify /path/to/file.ext")
	fmt.Println("Supported Extensions: " + strings.Join(extensions, ", "))

	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("")
	fmt.Println("pwettify /tmp/raw.json > /tmp/prettified.json;")
	fmt.Println("pwettify /tmp/raw.html > /tmp/prettified.html;")
	fmt.Println("")

}

func extensionOf(file string) string {

	extension := filepath.Ext(file)

	return strings.ToLower(strings.TrimPrefix(extension, "."))

}

func formatBuffer(extension string, buffer []byte) ([]byte, error) {

	candidates := formatters.Formatters[extension]

	if len(candidates) > 0 {

		if len(candidates) == 1 {

			output, err := candidates[0].Format(buffer)

			if err == nil {
				return output, nil
			}

			return buffer, fmt.Errorf("%s: %s", candidates[0].Name, err)

		}

		matched := false

		for _, candidate := range candidates {

			if candidate.Supports(buffer) {

				matched = true

				output, err := candidate.Format(buffer)

				if err == nil {
					return output, nil
				}

			}

		}

		if matched {
			return buffer, fmt.Errorf("could not format .%s", extension)
		}

		for _, candidate := range candidates {

			output, err := candidate.Format(buffer)

			if err == nil {
				return output, nil
			}

		}

		return buffer, fmt.Errorf("could not format .%s", extension)

	}

	for _, candidate := range formatters.Detectors {

		if candidate.Supports(buffer) {

			output, err := candidate.Format(buffer)

			if err == nil {
				return output, nil
			}

		}

	}

	return buffer, fmt.Errorf("unsupported file extension: %q", extension)

}

func main() {

	if len(os.Args) != 2 {
		showHelp()
		os.Exit(1)
	}

	file := strings.TrimSpace(os.Args[1])
	buffer, err := os.ReadFile(file)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	output, err := formatBuffer(extensionOf(file), buffer)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	fmt.Print(string(output))

}
