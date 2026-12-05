package formatters

import "pwettify/formatters/css"
import "pwettify/formatters/csv"
import "pwettify/formatters/golang"
import "pwettify/formatters/html"
import "pwettify/formatters/ini"
import "pwettify/formatters/js"
import "pwettify/formatters/json"
import "pwettify/formatters/jsonl"
import "pwettify/formatters/jsx"
import "pwettify/formatters/mjs"
import "pwettify/formatters/shell"
import "pwettify/formatters/sql"
import "pwettify/formatters/ts"
import "pwettify/formatters/tsx"
import "pwettify/formatters/xml"
import "pwettify/formatters/yaml"

type Formatter struct {
	Name     string
	Supports func(buffer []byte) bool
	Format   func(buffer []byte) ([]byte, error)
}

var Formatters map[string][]Formatter = make(map[string][]Formatter)
var Detectors []Formatter

func register(formatter Formatter, extensions ...string) {

	for _, extension := range extensions {
		Formatters[extension] = append(Formatters[extension], formatter)
	}

}

func init() {

	cssFormatter := Formatter{"css", css.Supports, css.Format}
	csvFormatter := Formatter{"csv", csv.Supports, csv.Format}
	golangFormatter := Formatter{"golang", golang.Supports, golang.Format}
	htmlFormatter := Formatter{"html", html.Supports, html.Format}
	iniFormatter := Formatter{"ini", ini.Supports, ini.Format}
	jsFormatter := Formatter{"js", js.Supports, js.Format}
	jsonFormatter := Formatter{"json", json.Supports, json.Format}
	jsonlFormatter := Formatter{"jsonl", jsonl.Supports, jsonl.Format}
	jsxFormatter := Formatter{"jsx", jsx.Supports, jsx.Format}
	mjsFormatter := Formatter{"mjs", mjs.Supports, mjs.Format}
	shellFormatter := Formatter{"shell", shell.Supports, shell.Format}
	sqlFormatter := Formatter{"sql", sql.Supports, sql.Format}
	tsFormatter := Formatter{"ts", ts.Supports, ts.Format}
	tsxFormatter := Formatter{"tsx", tsx.Supports, tsx.Format}
	tsvFormatter := Formatter{"tsv", csv.Supports, func(buffer []byte) ([]byte, error) {
		return csv.FormatDelimiter(buffer, '\t')
	}}
	xmlFormatter := Formatter{"xml", xml.Supports, xml.Format}
	yamlFormatter := Formatter{"yaml", yaml.Supports, yaml.Format}

	register(cssFormatter, "css")

	register(csvFormatter, "csv")
	register(tsvFormatter, "tsv")

	register(golangFormatter, "go")

	register(htmlFormatter, "htm", "html")

	register(iniFormatter, "ini", "cfg", "conf", "properties", "editorconfig", "gitconfig", "desktop", "inf", "url", "service")

	register(jsFormatter, "js", "cjs")
	register(jsonFormatter, "json", "geojson", "har", "ipynb")
	register(jsonlFormatter, "jsonl", "ndjson")
	register(jsxFormatter, "jsx")
	register(mjsFormatter, "mjs")

	register(shellFormatter, "sh", "bash", "zsh", "mksh")

	register(sqlFormatter, "sql", "ddl", "pgsql", "mysql")

	register(tsFormatter, "ts", "mts", "cts")
	register(tsxFormatter, "tsx")

	register(xmlFormatter, "xml", "xhtml", "xaml", "xsd", "xsl", "xslt", "svg", "rss", "atom", "wsf", "mobileconfig", "rels")
	register(xmlFormatter, "config")
	register(iniFormatter, "config")

	register(yamlFormatter, "yaml", "yml")

	// Ambiguous manifest files: web app manifests are JSON, Windows
	// application manifests are XML.
	register(jsonFormatter, "manifest")
	register(xmlFormatter, "manifest")

	Detectors = []Formatter{
		jsonFormatter,
		jsonlFormatter,
		xmlFormatter,
		htmlFormatter,
		yamlFormatter,
		sqlFormatter,
		iniFormatter,
		csvFormatter,
	}

}
