package unpack

import "bytes"
import "encoding/xml"
import "github.com/avast/apkparser"
import "strings"

func ExtractAPKManifest(buffer []byte) ([]byte, bool) {

	var manifest bytes.Buffer

	encoder := xml.NewEncoder(&manifest)
	encoder.Indent("", "\t")

	_, _, err := apkparser.ParseApkReader(bytes.NewReader(buffer), encoder)

	if err != nil || manifest.Len() == 0 {
		return nil, false
	}

	return cleanXML(manifest.Bytes()), true

}

func cleanXML(buffer []byte) []byte {

	lines := strings.Split(string(buffer), "\n")

	var result strings.Builder

	for _, line := range lines {

		trimmed := strings.TrimSpace(line)

		if trimmed == "&#x9;" || trimmed == "&#xA;" || trimmed == "&#xD;" || trimmed == "" {
			continue
		}

		result.WriteString(line)
		result.WriteByte('\n')

	}

	return []byte(strings.TrimRight(result.String(), "\n"))

}
