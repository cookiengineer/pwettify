package main

import "pwettify/formatters"
import "pwettify/unpack"
import "bytes"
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

	extensions = append(extensions, "vbe", "jse")

	sort.Strings(extensions)

	fmt.Println("Usage:                pwettify /path/to/file.ext")
	fmt.Println("Supported Extensions: " + strings.Join(extensions, ", "))
	fmt.Println("Automatic Containers: apk, docx, gz, msg, pdf, pptx, rar, tar, xlsx, xz, zip, zst")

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

func process(extension string, buffer []byte, depth int) ([]byte, error) {

	if depth > unpack.MaxDepth {
		return buffer, fmt.Errorf("maximum unwrap depth exceeded")
	}

	if extension == "ps1" || extension == "psm1" || extension == "psd1" {

		if decoded, ok := unpack.DecodePowerShellEncodedCommands(buffer); ok {
			buffer = decoded
		}

	}

	if extension == "vbe" || extension == "jse" {

		if decoded, ok := unpack.DecodeVBE(buffer); ok {

			inner := "vbs"

			if extension == "jse" {
				inner = "js"
			}

			output, err := process(inner, decoded, depth+1)

			if extension == "vbe" && err != nil && unpack.LooksText(decoded) {
				return output, nil
			}

			return output, err

		}

	}

	if unpack.IsCFB(buffer) {

		if modules, err := unpack.ExtractVBAProject(buffer); err == nil && len(modules) > 0 {

			var result bytes.Buffer
			appendVBAModules(&result, modules, depth)
			return result.Bytes(), nil

		}

		if message, ok := unpack.ExtractMSG(buffer); ok {
			return message, nil
		}

	}

	if extension == "pdf" || bytes.HasPrefix(buffer, []byte("%PDF-")) {

		if scripts, ok := unpack.ExtractPDFJavaScript(buffer); ok {
			return process("js", scripts, depth+1)
		}

	}

	if extension == "apk" {

		if manifest, ok := unpack.ExtractAPKManifest(buffer); ok {

			var result bytes.Buffer

			result.WriteString("=== AndroidManifest.xml ===\n")
			result.Write(manifest)

			if len(manifest) > 0 && manifest[len(manifest)-1] != '\n' {
				result.WriteByte('\n')
			}

			if archive, ok := unpack.FindArchive(buffer); ok {

				err := appendArchive(&result, archive, buffer, depth, func(name string) bool {
					return strings.EqualFold(name, "AndroidManifest.xml")
				})

				if err != nil {
					return result.Bytes(), err
				}

			}

			return result.Bytes(), nil

		}

	}

	if archive, ok := unpack.FindArchive(buffer); ok {

		var result bytes.Buffer

		err := appendArchive(&result, archive, buffer, depth, nil)

		if err != nil {
			return result.Bytes(), err
		}

		return result.Bytes(), nil

	}

	if decoder, ok := unpack.FindDecoder(buffer); ok {

		decoded, inner, err := decoder.Decode(buffer)

		if err == nil {

			if inner == "" {
				inner = extension
			}

			return process(inner, decoded, depth+1)

		}

	}

	return formatBuffer(extension, buffer)

}

func appendArchive(result *bytes.Buffer, archive unpack.Archive, buffer []byte, depth int, skip func(string) bool) error {

	return archive.Walk(buffer, func(entry unpack.Entry) error {

		if skip != nil && skip(entry.Name) {
			return nil
		}

		if strings.HasSuffix(strings.ToLower(entry.Name), "vbaproject.bin") {

			if modules, err := unpack.ExtractVBAProject(entry.Data); err == nil && len(modules) > 0 {

				result.WriteString("=== " + entry.Name + " ===\n")
				appendVBAModules(result, modules, depth)
				return nil

			}

		}

		output, _ := process(extensionOf(entry.Name), entry.Data, depth+1)

		result.WriteString("=== " + entry.Name + " ===\n")

		if unpack.LooksText(output) == false {
			result.WriteString(fmt.Sprintf("[binary, %d bytes]\n", len(entry.Data)))
			return nil
		}

		result.Write(output)

		if len(output) > 0 && output[len(output)-1] != '\n' {
			result.WriteByte('\n')
		}

		return nil

	})

}

func appendVBAModules(result *bytes.Buffer, modules []unpack.VBAModule, depth int) {

	for _, module := range modules {

		result.WriteString("=== VBA module: " + module.Name + " ===\n")

		output, _ := process("vbs", []byte(module.Source), depth+1)
		result.Write(output)

		if len(output) > 0 && output[len(output)-1] != '\n' {
			result.WriteByte('\n')
		}

	}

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

	output, err := process(extensionOf(file), buffer, 0)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		if unpack.LooksText(output) == false {
			return
		}
	}

	fmt.Print(string(output))

}
