package formatters

import "pwettify/formatters/batch"
import "pwettify/formatters/css"
import "pwettify/formatters/csv"
import "pwettify/formatters/eml"
import "pwettify/formatters/golang"
import "pwettify/formatters/html"
import "pwettify/formatters/ini"
import "pwettify/formatters/js"
import "pwettify/formatters/json"
import "pwettify/formatters/jsonl"
import "pwettify/formatters/jsx"
import "pwettify/formatters/lua"
import "pwettify/formatters/mjs"
import "pwettify/formatters/perl"
import "pwettify/formatters/php"
import "pwettify/formatters/plist"
import "pwettify/formatters/powershell"
import "pwettify/formatters/python"
import "pwettify/formatters/reg"
import "pwettify/formatters/ruby"
import "pwettify/formatters/shell"
import "pwettify/formatters/sql"
import "pwettify/formatters/ts"
import "pwettify/formatters/toml"
import "pwettify/formatters/tsx"
import "pwettify/formatters/vbscript"
import "pwettify/formatters/xml"
import "pwettify/formatters/yaml"
import "pwettify/formatters/yara"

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

	batchFormatter := Formatter{"batch", batch.Supports, batch.Format}
	cssFormatter := Formatter{"css", css.Supports, css.Format}
	csvFormatter := Formatter{"csv", csv.Supports, csv.Format}
	emlFormatter := Formatter{"eml", eml.Supports, eml.Format}
	golangFormatter := Formatter{"golang", golang.Supports, golang.Format}
	htmlFormatter := Formatter{"html", html.Supports, html.Format}
	iniFormatter := Formatter{"ini", ini.Supports, ini.Format}
	jsFormatter := Formatter{"js", js.Supports, js.Format}
	jsonFormatter := Formatter{"json", json.Supports, json.Format}
	jsonlFormatter := Formatter{"jsonl", jsonl.Supports, jsonl.Format}
	jsxFormatter := Formatter{"jsx", jsx.Supports, jsx.Format}
	luaFormatter := Formatter{"lua", lua.Supports, lua.Format}
	mjsFormatter := Formatter{"mjs", mjs.Supports, mjs.Format}
	perlFormatter := Formatter{"perl", perl.Supports, perl.Format}
	phpFormatter := Formatter{"php", php.Supports, php.Format}
	plistFormatter := Formatter{"plist", plist.Supports, plist.Format}
	powershellFormatter := Formatter{"powershell", powershell.Supports, powershell.Format}
	pythonFormatter := Formatter{"python", python.Supports, python.Format}
	regFormatter := Formatter{"reg", reg.Supports, reg.Format}
	rubyFormatter := Formatter{"ruby", ruby.Supports, ruby.Format}
	shellFormatter := Formatter{"shell", shell.Supports, shell.Format}
	sqlFormatter := Formatter{"sql", sql.Supports, sql.Format}
	tsFormatter := Formatter{"ts", ts.Supports, ts.Format}
	tsxFormatter := Formatter{"tsx", tsx.Supports, tsx.Format}
	tomlFormatter := Formatter{"toml", toml.Supports, toml.Format}
	tsvFormatter := Formatter{"tsv", csv.Supports, func(buffer []byte) ([]byte, error) {
		return csv.FormatDelimiter(buffer, '\t')
	}}
	vbscriptFormatter := Formatter{"vbscript", vbscript.Supports, vbscript.Format}
	xmlFormatter := Formatter{"xml", xml.Supports, xml.Format}
	yamlFormatter := Formatter{"yaml", yaml.Supports, yaml.Format}
	yaraFormatter := Formatter{"yara", yara.Supports, yara.Format}

	register(batchFormatter, "bat", "cmd")

	register(cssFormatter, "css")

	register(csvFormatter, "csv")
	register(tsvFormatter, "tsv")

	register(emlFormatter, "eml")

	register(golangFormatter, "go")

	register(htmlFormatter, "htm", "html")

	register(iniFormatter, "ini", "cfg", "conf", "properties", "editorconfig", "gitconfig", "desktop", "inf", "url", "service")

	register(jsFormatter, "js", "cjs")
	register(jsonFormatter, "json", "geojson", "har", "ipynb")
	register(jsonlFormatter, "jsonl", "ndjson")
	register(jsxFormatter, "jsx")
	register(luaFormatter, "lua")
	register(mjsFormatter, "mjs")

	register(perlFormatter, "pl", "pm")

	register(phpFormatter, "php", "phtml")

	register(plistFormatter, "plist", "entitlements")

	register(powershellFormatter, "ps1", "psm1", "psd1")

	register(pythonFormatter, "py", "pyw")

	register(regFormatter, "reg")

	register(rubyFormatter, "rb", "rake", "gemspec")

	register(shellFormatter, "sh", "bash", "zsh", "mksh")

	register(sqlFormatter, "sql", "ddl", "pgsql", "mysql")

	register(tomlFormatter, "toml")

	register(tsFormatter, "ts", "mts", "cts")
	register(tsxFormatter, "tsx")

	register(vbscriptFormatter, "vbs", "vba")

	register(xmlFormatter, "xml", "xhtml", "xaml", "xsd", "xsl", "xslt", "svg", "rss", "atom", "wsf", "mobileconfig", "rels")
	register(xmlFormatter, "config")
	register(iniFormatter, "config")

	register(yamlFormatter, "yaml", "yml")

	register(yaraFormatter, "yar", "yara")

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
