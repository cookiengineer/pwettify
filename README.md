
# pwettify

The Malware Reverse Engineer's standalone prettifier for the command
line, which runs on the target machine without having to install
additional packages or dependencies.


## Motivation

I got annoyed by the messed up Perl and Python ecosystem for simple
tools like prettifiers, where an installation on a system took me
more than half an hour of managing outdated dependencies and
packages on AUR.

This project is my attempt of supporting the most important file formats
in terms of de-minifying them which I need for my malware reverse
engineering tasks and program analysis I do on an almost daily basis.

The idea is to try to keep the codebase as small as possible while using
the standard libraries wherever possible.

If there's an important file format that is currently unsupported, don't
hesitate to create an issue! Pull requests are also very welcomed here! :)


## Building

```bash
cd /path/to/pwettify;

make build;

sudo cp ./pwettify /usr/bin/pwettify;
sudo chmod +x /usr/bin/pwettify;
```


## Usage

```bash
# Show Help
pwettify;

# Format a text-like file to stdout
pwettify format /path/to/raw.json > /path/to/prettified.json;

# Unwrap a container into the current working directory
cd ~/Investigations/123;
pwettify unwrap /tmp/evidence/sample.zip;
```

`format` prints formatted output to stdout. If the input is a
container/archive, it exits with an error and shows the matching
`unwrap` command.

`unwrap` writes into the current working directory and never modifies the
input location. Container outputs get a `_pwettified` directory suffix,
with dots replaced by underscores:

```text
foo.bar.what.ever.xml formats to ./foo.bar.what.ever_pwettified.xml
foo.bar.what.ever.zip unwraps to ./foo_bar_what_ever_zip_pwettified/
foo.bar.what.ever.gz  unwraps to ./foo.bar.what.ever_pwettified.xml
```

## Unwrap Usage

If a target already exists, `unwrap` asks for confirmation:

```text
Output directory ".../foo_zip_pwettified" already exists.
Remove and recreate it? [Y/n]
```

Pass the `--overwrite` flag to skip the prompt. In non-interactive
environments, the target must be removed first or the `--overwrite`
flag must be used.

Binary archive entries are kept raw at their original relative paths.
Containers inside archives are kept raw and are additionally unwrapped
into a nested `_pwettified` directory.

### Unwrap Limitations

Supported unwrap inputs include:

- Compression: gzip, bzip2, xz, zstd
- Archives: zip, tar, 7z, rar (common malware archive passwords are tried)
- Encodings: Base64, hex, UTF-16LE/BE
- Microsoft Script Encoder: `.vbe`, `.jse`
- PowerShell: `-EncodedCommand` / `-enc` arguments are decoded
- PDF: embedded JavaScript is extracted and formatted
- Office VBA: macro modules are extracted and decompressed from `.docm`,
  `.xlsm`, `.pptm`, legacy `.doc`/`.xls`/`.ppt`, and `vbaProject.bin`
- Android: `.apk` binary `AndroidManifest.xml` is decoded to XML
- Outlook: `.msg` headers and body are extracted
- OOXML: `.docx`/`.xlsx`/`.pptx` XML and `.rels` parts are formatted

Decoded payloads are limited to 512 MiB file size, archives are limited to
8192 entries, and recursive unwrapping limited to 8 levels to avoid
decompression bombs (or "ZIP bombs").

## Testing

```bash
cd /path/to/pwettify;

make fmt;
make vet;
make test;
```

# Supported Formats

Some file formats are planned but unsupported right now. If you have
a nice way to support them in pure go, please don't hesitate to make
a pull request!

| Extension    | Formatter                                          | Package                                                                         |
|:-------------|:---------------------------------------------------|:--------------------------------------------------------------------------------|
| bat          | [batch](./formatters/batch)                        | standard library                                                                |
| cmd          | [batch](./formatters/batch)                        | standard library                                                                |
| css          | [css](./formatters/css)                            | [github.com/evanw/esbuild](https://pkg.go.dev/github.com/evanw/esbuild/pkg/api) |
| csv          | [csv](./formatters/csv)                            | `encoding/csv`                                                                  |
| eml          | [eml](./formatters/eml)                            | `net/mail`, `mime/multipart`                                                    |
| go           | [golang](./formatters/golang)                      | `go/format`                                                                     |
| ini          | [ini](./formatters/ini)                            | standard library                                                                |
| js           | [js](./formatters/js)                              | [github.com/evanw/esbuild](https://pkg.go.dev/github.com/evanw/esbuild/pkg/api) |
| json         | [json](./formatters/json)                          | `encoding/json`                                                                 |
| jsonl        | [jsonl](./formatters/jsonl)                        | `encoding/json`                                                                 |
| jsx          | [jsx](./formatters/jsx)                            | [github.com/evanw/esbuild](https://pkg.go.dev/github.com/evanw/esbuild/pkg/api) |
| lua          | [lua](./formatters/lua)                            | standard library                                                                |
| htm          | [html](./formatters/html)                          | [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html)               |
| html         | [html](./formatters/html)                          | [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html)               |
| manifest     | [json](./formatters/json), [xml](./formatters/xml) | `encoding/json`, `encoding/xml`                                                 |
| mjs          | [mjs](./formatters/mjs)                            | [github.com/evanw/esbuild](https://pkg.go.dev/github.com/evanw/esbuild/pkg/api) |
| pl           | [perl](./formatters/perl)                          | standard library                                                                |
| pm           | [perl](./formatters/perl)                          | standard library                                                                |
| php          | [php](./formatters/php)                            | [github.com/VKCOM/php-parser](https://pkg.go.dev/github.com/VKCOM/php-parser)   |
| phtml        | [php](./formatters/php)                            | [github.com/VKCOM/php-parser](https://pkg.go.dev/github.com/VKCOM/php-parser)   |
| plist        | [plist](./formatters/plist)                        | `howett.net/plist`                                                              |
| entitlements | [plist](./formatters/plist)                        | `howett.net/plist`                                                              |
| ps1          | [powershell](./formatters/powershell)              | standard library                                                                |
| psm1         | [powershell](./formatters/powershell)              | standard library                                                                |
| psd1         | [powershell](./formatters/powershell)              | standard library                                                                |
| py           | [python](./formatters/python)                      | standard library                                                                |
| pyw          | [python](./formatters/python)                      | standard library                                                                |
| rb           | [ruby](./formatters/ruby)                          | standard library                                                                |
| rake         | [ruby](./formatters/ruby)                          | standard library                                                                |
| gemspec      | [ruby](./formatters/ruby)                          | standard library                                                                |
| reg          | [reg](./formatters/reg)                            | standard library                                                                |
| sh           | [shell](./formatters/shell)                        | [mvdan.cc/sh/v3](https://pkg.go.dev/mvdan.cc/sh/v3/syntax)                      |
| bash         | [shell](./formatters/shell)                        | [mvdan.cc/sh/v3](https://pkg.go.dev/mvdan.cc/sh/v3/syntax)                      |
| zsh          | [shell](./formatters/shell)                        | [mvdan.cc/sh/v3](https://pkg.go.dev/mvdan.cc/sh/v3/syntax)                      |
| mksh         | [shell](./formatters/shell)                        | [mvdan.cc/sh/v3](https://pkg.go.dev/mvdan.cc/sh/v3/syntax)                      |
| sql          | [sql](./formatters/sql)                            | standard library                                                                |
| toml         | [toml](./formatters/toml)                          | standard library                                                                |
| ts           | [ts](./formatters/ts)                              | [github.com/evanw/esbuild](https://pkg.go.dev/github.com/evanw/esbuild/pkg/api) |
| tsx          | [tsx](./formatters/tsx)                            | [github.com/evanw/esbuild](https://pkg.go.dev/github.com/evanw/esbuild/pkg/api) |
| vbs          | [vbscript](./formatters/vbscript)                  | standard library                                                                |
| vba          | [vbscript](./formatters/vbscript)                  | standard library                                                                |
| xml          | [xml](./formatters/xml)                            | `encoding/xml`                                                                  |
| xhtml        | [xml](./formatters/xml)                            | `encoding/xml`                                                                  |
| yaml         | [yaml](./formatters/yaml)                          | [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3)                         |
| yar          | [yara](./formatters/yara)                          | standard library                                                                |
| yara         | [yara](./formatters/yara)                          | standard library                                                                |

## Alias Formats

File extension aliases are registered for common variants:

- JSON: `jsonl`, `ndjson`, `geojson`, `har`, `ipynb`
- XML: `config`, `xaml`, `xsd`, `xsl`, `xslt`, `svg`, `rss`, `atom`, `wsf`, `mobileconfig`, `rels`
- YAML: `yml`
- JavaScript: `cjs`
- TypeScript: `mts`, `cts`
- INI: `cfg`, `conf`, `properties`, `editorconfig`, `gitconfig`, `desktop`, `inf`, `url`, `service`
- CSV: `tsv`
- SQL: `ddl`, `pgsql`, `mysql`
- Shell: `sh`, `bash`, `zsh`, `mksh`
- PowerShell: `psm1`, `psd1`
- Python: `pyw`
- Ruby: `rake`, `gemspec`
- Perl: `pm`
- PHP: `phtml`
- VBScript: `vba`
- Plist: `entitlements`
- YARA: `yar`


# License

This project is released under the AGPL-3.0 license.
See [LICENSE](./LICENSE.txt) for details.

