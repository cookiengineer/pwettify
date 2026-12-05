package main

import "pwettify/formatters"
import "pwettify/unpack"
import "bufio"
import "bytes"
import "errors"
import "fmt"
import "golang.org/x/term"
import "io"
import "os"
import "path/filepath"
import "sort"
import "strings"

var errHelp = errors.New("help requested")
var errCancelled = errors.New("cancelled by user")

type payloadKind int

const (
	payloadText payloadKind = iota
	payloadArchive
	payloadVBA
	payloadMSG
	payloadPDF
	payloadAPK
	payloadBinary
)

type unwrapOptions struct {
	cwd         string
	overwrite   bool
	interactive bool
	stdin       io.Reader
	stderr      io.Writer
}

func showHelp() {

	extensions := make([]string, 0)

	for ext, _ := range formatters.Formatters {
		extensions = append(extensions, ext)
	}

	extensions = append(extensions, "vbe", "jse")

	sort.Strings(extensions)

	fmt.Println("Usage:")
	fmt.Println("  pwettify format <path>")
	fmt.Println("  pwettify unwrap [--overwrite] <path>")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  format   Format a file to stdout.")
	fmt.Println("  unwrap   Extract and format into the current directory.")
	fmt.Println("")
	fmt.Println("Supported Extensions: " + strings.Join(extensions, ", "))
	fmt.Println("Automatic Containers: apk, docx, gz, msg, pdf, pptx, rar, tar, xlsx, xz, zip, zst")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("")
	fmt.Println("  pwettify format /tmp/raw.json > /tmp/prettified.json")
	fmt.Println("  pwettify unwrap /tmp/evidence/sample.zip")
	fmt.Println("")

}

func parseArgs(args []string, allowOverwrite bool) (string, bool, error) {

	overwrite := false
	positional := make([]string, 0)

	for index := 0; index < len(args); index++ {

		argument := args[index]

		if argument == "--" {
			positional = append(positional, args[index+1:]...)
			break
		}

		if allowOverwrite && (argument == "--overwrite" || argument == "-overwrite") {
			overwrite = true
			continue
		}

		if argument == "--help" || argument == "-h" {
			return "", false, errHelp
		}

		if strings.HasPrefix(argument, "-") && argument != "-" {
			return "", false, fmt.Errorf("unknown flag: %s", argument)
		}

		positional = append(positional, argument)

	}

	if len(positional) != 1 {
		return "", false, fmt.Errorf("expected exactly one path argument")
	}

	return positional[0], overwrite, nil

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

func unwrapPayload(extension string, buffer []byte, depth int) ([]byte, string, payloadKind, bool) {

	if depth > unpack.MaxDepth {
		return buffer, extension, payloadBinary, false
	}

	if extension == "vbe" || extension == "jse" {

		if decoded, ok := unpack.DecodeVBE(buffer); ok {

			inner := "vbs"

			if extension == "jse" {
				inner = "js"
			}

			data, resultExtension, kind, _ := unwrapPayload(inner, decoded, depth+1)
			return data, resultExtension, kind, true

		}

	}

	if extension == "apk" {
		return buffer, extension, payloadAPK, false
	}

	if _, ok := unpack.FindArchive(buffer); ok {
		return buffer, extension, payloadArchive, false
	}

	if unpack.IsCFB(buffer) {

		if modules, err := unpack.ExtractVBAProject(buffer); err == nil && len(modules) > 0 {
			return buffer, extension, payloadVBA, false
		}

		if _, ok := unpack.ExtractMSG(buffer); ok {
			return buffer, extension, payloadMSG, false
		}

		return buffer, extension, payloadBinary, false

	}

	if extension == "pdf" || bytes.HasPrefix(buffer, []byte("%PDF-")) {
		return buffer, extension, payloadPDF, false
	}

	if extension == "b64" || extension == "base64" {

		if decoded, inner, err := unpack.DecodeBase64(buffer); err == nil && len(decoded) > 0 {
			data, resultExtension, kind, _ := unwrapPayload(inner, decoded, depth+1)
			return data, resultExtension, kind, true
		}

	}

	if extension == "hex" {

		if decoded, inner, err := unpack.DecodeHex(buffer); err == nil && len(decoded) > 0 {
			data, resultExtension, kind, _ := unwrapPayload(inner, decoded, depth+1)
			return data, resultExtension, kind, true
		}

	}

	if extension == "utf16" {

		if decoded, inner, err := unpack.DecodeUTF16(buffer); err == nil && len(decoded) > 0 {
			data, resultExtension, kind, _ := unwrapPayload(inner, decoded, depth+1)
			return data, resultExtension, kind, true
		}

	}

	if decoder, ok := unpack.FindDecoder(buffer); ok {

		decoded, inner, err := decoder.Decode(buffer)

		if err == nil {

			if inner == "" {
				inner = extension
			}

			data, resultExtension, kind, _ := unwrapPayload(inner, decoded, depth+1)
			return data, resultExtension, kind, true

		}

	}

	if unpack.LooksText(buffer) {
		return buffer, extension, payloadText, false
	}

	return buffer, extension, payloadBinary, false

}

func detectExtension(buffer []byte) string {

	for _, candidate := range formatters.Detectors {
		if candidate.Supports(buffer) {
			return candidate.Name
		}
	}

	return ""

}

func isTransformExtension(extension string) bool {

	switch extension {
	case "gz", "tgz", "bz2", "tbz2", "xz", "txz", "zst", "tzst", "b64", "hex", "vbe", "jse", "utf16", "z":
		return true
	}

	return false

}

func contentExtension(extension string, buffer []byte, transformed bool) string {

	if transformed == false {

		if extension != "" {
			return extension
		}

		if detected := detectExtension(buffer); detected != "" {
			return detected
		}

		return "txt"

	}

	if detected := detectExtension(buffer); detected != "" {
		return detected
	}

	if extension != "" && isTransformExtension(extension) == false {
		return extension
	}

	return "txt"

}

func pwettifiedFileName(input string, contentExtension string) string {

	base := filepath.Base(input)
	extension := filepath.Ext(base)
	stem := strings.TrimSuffix(base, extension)

	if contentExtension != "" && strings.EqualFold(filepath.Ext(stem), "."+contentExtension) {
		stem = strings.TrimSuffix(stem, filepath.Ext(stem))
	}

	if contentExtension != "" {
		return stem + "_pwettified." + contentExtension
	}

	return stem + "_pwettified"

}

func containerDirName(input string) string {
	return strings.ReplaceAll(filepath.Base(input), ".", "_") + "_pwettified"
}

func nestedContainerDirName(input string) string {
	return containerDirName(filepath.Base(input))
}

func formatFile(path string) ([]byte, error) {

	buffer, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	data, extension, kind, _ := unwrapPayload(extensionOf(path), buffer, 0)

	switch kind {

	case payloadText:

		output, err := process(extension, data, 0)

		if err != nil {

			if unpack.LooksText(output) {
				fmt.Fprintln(os.Stderr, err)
				return output, nil
			}

			return nil, err

		}

		return output, nil

	case payloadBinary:

		return nil, fmt.Errorf("%s: unsupported binary format", path)

	default:

		return nil, containerError{path}

	}

}

type containerError struct {
	path string
}

func (e containerError) Error() string {
	return fmt.Sprintf("%s is a container/archive format.\nUse: pwettify unwrap %q", e.path, e.path)
}

func runFormat(args []string) error {

	path, _, err := parseArgs(args, false)

	if err != nil {
		return err
	}

	output, err := formatFile(path)

	if err != nil {
		return err
	}

	_, err = os.Stdout.Write(output)

	return err

}

func safeJoin(root string, name string) (string, error) {

	if name == "" {
		return "", fmt.Errorf("empty archive entry name")
	}

	normalized := strings.ReplaceAll(name, "\\", "/")

	if strings.HasPrefix(normalized, "/") || filepath.IsAbs(normalized) {
		return "", fmt.Errorf("unsafe absolute archive path: %q", name)
	}

	if len(normalized) >= 2 && normalized[1] == ':' {
		return "", fmt.Errorf("unsafe drive archive path: %q", name)
	}

	cleaned := filepath.Clean(normalized)

	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("unsafe relative archive path: %q", name)
	}

	joined := filepath.Join(root, cleaned)
	relative, err := filepath.Rel(root, joined)

	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe archive path: %q", name)
	}

	return joined, nil

}

func writeOutputFile(path string, data []byte) error {

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	temp, err := os.CreateTemp(filepath.Dir(path), ".pwettify-*")

	if err != nil {
		return err
	}

	tempName := temp.Name()
	defer os.Remove(tempName)

	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}

	if err := temp.Close(); err != nil {
		return err
	}

	os.Remove(path)

	return os.Rename(tempName, path)

}

func prepareTarget(path string, isDir bool, opts unwrapOptions) error {

	info, err := os.Lstat(path)

	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s is a symlink; refusing to overwrite", path)
	}

	if info.IsDir() != isDir {
		return fmt.Errorf("%s exists with the wrong file type", path)
	}

	if opts.overwrite == false {

		if opts.interactive == false {
			return fmt.Errorf("%s already exists; pass --overwrite to replace it", path)
		}

		confirmed, err := confirmOverwrite(path, isDir, opts.stdin, opts.stderr)

		if err != nil {
			return err
		}

		if confirmed == false {
			return errCancelled
		}

	}

	if isDir {
		return os.RemoveAll(path)
	}

	return os.Remove(path)

}

func confirmOverwrite(path string, isDir bool, stdin io.Reader, stderr io.Writer) (bool, error) {

	reader := bufio.NewReader(stdin)

	for {

		if isDir {
			fmt.Fprintf(stderr, "Output directory %q already exists.\nRemove and recreate it? [Y/n] ", path)
		} else {
			fmt.Fprintf(stderr, "Output file %q already exists.\nOverwrite it? [Y/n] ", path)
		}

		line, err := reader.ReadString('\n')

		if err != nil && len(line) == 0 {
			return false, errCancelled
		}

		switch strings.ToLower(strings.TrimSpace(line)) {
		case "", "y", "yes":
			return true, nil
		case "n", "no":
			return false, errCancelled
		}

	}

}

func isInteractiveStdin() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func sanitizeFileName(value string) string {

	value = strings.ReplaceAll(value, "/", "_")
	value = strings.ReplaceAll(value, "\\", "_")
	value = strings.ReplaceAll(value, "..", "_")
	value = strings.TrimSpace(value)
	value = strings.Trim(value, ".")

	if value == "" {
		return "Module"
	}

	return value

}

func writeVBAModules(directory string, modules []unpack.VBAModule, depth int) error {

	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}

	for index, module := range modules {

		name := module.Name

		if name == "" {
			name = module.Stream
		}

		if name == "" {
			name = fmt.Sprintf("Module%d", index+1)
		}

		output, err := process("vbs", []byte(module.Source), depth+1)

		if err != nil && unpack.LooksText(output) == false {
			return err
		}

		if err := writeOutputFile(filepath.Join(directory, sanitizeFileName(name)+".vbs"), output); err != nil {
			return err
		}

	}

	return nil

}

func writePDFContainer(directory string, data []byte, depth int) error {

	scripts, ok := unpack.ExtractPDFScripts(data)

	if ok == false {
		return fmt.Errorf("no extractable PDF JavaScript found")
	}

	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}

	for index, script := range scripts {

		output, err := process("js", []byte(script), depth+1)

		if err != nil && unpack.LooksText(output) == false {
			return err
		}

		path := filepath.Join(directory, fmt.Sprintf("script_%d.js", index+1))

		if err := writeOutputFile(path, output); err != nil {
			return err
		}

	}

	return nil

}

func writeMSGContainer(directory string, data []byte) error {

	message, ok := unpack.ExtractMSGParts(data)

	if ok == false {
		return fmt.Errorf("no extractable MSG properties found")
	}

	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}

	var headers strings.Builder

	if message.Subject != "" {
		headers.WriteString("Subject: " + message.Subject + "\n")
	}

	if message.Sender != "" {
		value := message.Sender

		if message.SenderEmail != "" && strings.Contains(message.Sender, message.SenderEmail) == false {
			value += " <" + message.SenderEmail + ">"
		}

		headers.WriteString("From: " + value + "\n")
	} else if message.SenderEmail != "" {
		headers.WriteString("From: " + message.SenderEmail + "\n")
	}

	if message.To != "" {
		headers.WriteString("To: " + message.To + "\n")
	}

	if message.Cc != "" {
		headers.WriteString("Cc: " + message.Cc + "\n")
	}

	if message.Date != "" {
		headers.WriteString("Date: " + message.Date + "\n")
	}

	if err := writeOutputFile(filepath.Join(directory, "headers.txt"), []byte(headers.String())); err != nil {
		return err
	}

	body := strings.ReplaceAll(message.Body, "\r\n", "\n")

	return writeOutputFile(filepath.Join(directory, "body.txt"), []byte(body))

}

func writeArchive(directory string, data []byte, depth int) error {

	archive, ok := unpack.FindArchive(data)

	if ok == false {
		return fmt.Errorf("unsupported archive format")
	}

	return archive.Walk(data, func(entry unpack.Entry) error {

		entryPath, err := safeJoin(directory, entry.Name)

		if err != nil {
			return err
		}

		entryExtension := extensionOf(entry.Name)
		entryData, nestedExtension, entryKind, transformed := unwrapPayload(entryExtension, entry.Data, depth+1)

		if strings.HasSuffix(strings.ToLower(entry.Name), "vbaproject.bin") {

			if err := writeOutputFile(entryPath, entry.Data); err != nil {
				return err
			}

			if modules, err := unpack.ExtractVBAProject(entry.Data); err == nil && len(modules) > 0 {
				return writeVBAModules(filepath.Join(filepath.Dir(entryPath), "vba"), modules, depth+1)
			}

			return nil

		}

		switch entryKind {

		case payloadArchive, payloadAPK, payloadVBA, payloadMSG, payloadPDF:

			if err := writeOutputFile(entryPath, entry.Data); err != nil {
				return err
			}

			nestedDirectory := filepath.Join(filepath.Dir(entryPath), nestedContainerDirName(entry.Name))

			if err := os.MkdirAll(nestedDirectory, 0755); err != nil {
				return err
			}

			return writeContainer(nestedDirectory, nestedExtension, entryData, entryKind, depth+1)

		case payloadText:

			if transformed {

				if err := writeOutputFile(entryPath, entry.Data); err != nil {
					return err
				}

				contentExt := contentExtension(nestedExtension, entryData, true)
				target := filepath.Join(filepath.Dir(entryPath), pwettifiedFileName(entry.Name, contentExt))

				output, err := process(nestedExtension, entryData, depth+1)

				if err != nil && unpack.LooksText(output) == false {
					return err
				}

				return writeOutputFile(target, output)

			}

			output, err := process(entryExtension, entry.Data, depth+1)

			if err != nil && unpack.LooksText(output) == false {
				return err
			}

			return writeOutputFile(entryPath, output)

		default:

			return writeOutputFile(entryPath, entry.Data)

		}

	})

}

func writeAPKContainer(directory string, data []byte, depth int) error {

	if manifest, ok := unpack.ExtractAPKManifest(data); ok {
		if err := writeOutputFile(filepath.Join(directory, "AndroidManifest_pwettified.xml"), manifest); err != nil {
			return err
		}
	}

	return writeArchive(directory, data, depth)

}

func writeVBAContainer(directory string, data []byte, depth int) error {

	modules, err := unpack.ExtractVBAProject(data)

	if err != nil || len(modules) == 0 {
		return fmt.Errorf("no extractable VBA modules found")
	}

	return writeVBAModules(filepath.Join(directory, "VBA"), modules, depth)

}

func writeContainer(directory string, extension string, data []byte, kind payloadKind, depth int) error {

	switch kind {

	case payloadArchive:
		return writeArchive(directory, data, depth)

	case payloadAPK:
		return writeAPKContainer(directory, data, depth)

	case payloadVBA:
		return writeVBAContainer(directory, data, depth)

	case payloadMSG:
		return writeMSGContainer(directory, data)

	case payloadPDF:
		return writePDFContainer(directory, data, depth)

	}

	return fmt.Errorf("unsupported container format")

}

func unwrapFile(path string, opts unwrapOptions) (string, error) {

	buffer, err := os.ReadFile(path)

	if err != nil {
		return "", err
	}

	data, extension, kind, transformed := unwrapPayload(extensionOf(path), buffer, 0)

	if kind == payloadBinary {
		return "", fmt.Errorf("%s: no supported unwrappable content", path)
	}

	if kind == payloadText {

		contentExt := contentExtension(extension, data, transformed)
		target := filepath.Join(opts.cwd, pwettifiedFileName(path, contentExt))

		if err := prepareTarget(target, false, opts); err != nil {
			return "", err
		}

		output, err := process(extension, data, 0)

		if err != nil {

			if unpack.LooksText(output) == false {
				return "", err
			}

			fmt.Fprintln(opts.stderr, err)

		}

		if err := writeOutputFile(target, output); err != nil {
			return "", err
		}

		return target, nil

	}

	target := filepath.Join(opts.cwd, containerDirName(path))

	if err := prepareTarget(target, true, opts); err != nil {
		return "", err
	}

	if err := os.MkdirAll(target, 0755); err != nil {
		return "", err
	}

	if err := writeContainer(target, extension, data, kind, 0); err != nil {
		return "", err
	}

	return target, nil

}

func runUnwrap(args []string) error {

	path, overwrite, err := parseArgs(args, true)

	if err != nil {
		return err
	}

	cwd, err := os.Getwd()

	if err != nil {
		return err
	}

	options := unwrapOptions{
		cwd:         cwd,
		overwrite:   overwrite,
		interactive: isInteractiveStdin(),
		stdin:       os.Stdin,
		stderr:      os.Stderr,
	}

	target, err := unwrapFile(path, options)

	if err != nil {
		return err
	}

	fmt.Println(target)

	return nil

}

func main() {

	if len(os.Args) < 2 {
		showHelp()
		os.Exit(1)
	}

	var err error

	switch os.Args[1] {

	case "format":
		err = runFormat(os.Args[2:])

	case "unwrap":
		err = runUnwrap(os.Args[2:])

	case "help", "-h", "--help":
		showHelp()
		return

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
		showHelp()
		os.Exit(1)

	}

	if err != nil {

		if errors.Is(err, errHelp) {
			showHelp()
			return
		}

		if errors.Is(err, errCancelled) {
			fmt.Fprintln(os.Stderr, "cancelled")
		} else {
			fmt.Fprintln(os.Stderr, err)
		}

		os.Exit(1)

	}

}
