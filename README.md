# go-fast-msbin

Reads the Word, Excel and PowerPoint files that Office 97 to 2003 wrote into structured documents: text, tables, slides, notes and pictures, each block traced to its source. No Office is needed. The library uses the standard library and go-fast-core only.

**Status: v0.20.0 (2026-12-27), on go-fast-core v0.18.0 (schema 0.5).** The module is before v1.0: a minor version may change the Go API. What changed in each release is in [CHANGELOG.md](CHANGELOG.md), and what is not yet released in [`changelog.d`](changelog.d).

## What it reads

| Files | |
|---|---|
| `.doc`, `.dot` | Word 97 to 2003, and Word 6 and 95 |
| `.xls`, `.xlt`, `.xla` | Excel 97 to 2003, and Excel 5 and 95 |
| `.ppt`, `.pps`, `.pot` | PowerPoint 97 to 2003 |

Encrypted files are read with their password. [What is read](docs/formats.md) has the details and what is not read. The later formats, `.docx`, `.xlsx` and `.pptx`, are read by [go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml).

To read files of every format, archives among them, use [gofast](https://github.com/go-fast-docs/go-fast), the command and package that bring the libraries of the series together.

## Use it from Go

```sh
go get github.com/go-fast-docs/go-fast-msbin
```

```go
import (
	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-msbin"
)

// A whole file.
doc, err := gofastmsbin.ExtractFile(ctx, "report.doc", nil)

// A sheet or a slide at a time.
f, err := gofastmsbin.Open("ledger.xls", &gofastcore.Options{Password: "sesame"})
if err != nil {
	return err
}
defer f.Close()
for part, err := range f.Parts(ctx) {
	// ...
}
```

It needs Go 1.26 or later. The document is the same for every library of the series; [go-fast-core](https://github.com/go-fast-docs/go-fast-core) says what it holds.

## Use the command

```sh
go install github.com/go-fast-docs/go-fast-msbin/cmd/gofastmsbin@latest

gofastmsbin report.doc                        # JSON
gofastmsbin -format markdown slides.ppt
gofastmsbin archive/ > archive.jsonl           # every .doc, .xls and .ppt below a folder, one line each
```

| Option | |
|---|---|
| `-format` | `json` (the default), `markdown`, `html` or `text` |
| `-o FILE` | write to a file |
| `-parts 2-5` | only these sheets or slides |
| `-images` | `meta` (the default): a block for each picture. `data`: the bytes too, in JSON. `files`: pictures saved to files that the output links to. `none`: no pictures |
| `-spans` | bold, italic and links as spans in JSON; Markdown and HTML have them anyway |
| `-cells` | formulas, types and stored values of cells, in JSON |
| `-rounded` | numbers as the document shows them, not with every digit stored |
| `-exclude-display` | leave out what the file declares hidden or drawn with no ink |
| `-exclude-notes` | leave out comments, deleted text and other notes |
| `-stored` | include what the file keeps but shows nowhere (field codes, macros) |
| `-children=separate` | write each embedded file as a document of its own |
| `-password` | for encrypted files |
| `-timeout 10s` | the longest one file may take (30 s by default) |

`gofastmsbin -h` lists every option, and [Using the library and the command](docs/library.md) explains them.

## What to know first

- **A sheet or a slide is a part**; a Word document has one part, its body.
- **Cells are text as shown**, but with every digit that is stored; `-rounded` gives what Excel shows. Dates are ISO 8601.
- **Every block can be cited**: by its cells in a workbook, its box on a slide, its characters in a Word document.
- **Text deleted in earlier saves is not read**, though the file may still hold it.
- **Damage is a warning, not an error.** What can be read is returned, and `Warnings` say what could not.
- **Hidden content is given, and marked.** What the file declares not shown carries `Display`, and can be left out. Nothing is judged from how it looks.
- **Nothing is run and nothing is fetched**, and there is no OCR.

## Limits

What a file may cost is bounded, and a document that reaches a limit is cut there, with the warning `limit.exceeded`. By default a file and what is embedded in it may hold 256 MiB of text and 8 times the size of the file (`Limits.MaxTextBytes`) and decompress to 2 GiB (`Limits.MaxDecodedBytes`); a workbook keeps 20 million cells (`Extractor.MaxCells`). The library sets no limit of time: give `Extract` a context with a deadline where strangers send the files. [SECURITY.md](SECURITY.md) says what is promised about such files.

## Speed

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26), reading the text of 500 `.doc` files took 0.27 s with one worker and 0.06 s with 24 (Kreuzberg 0.81 and 0.14 s), of 300 `.xls` 0.27 and 0.07 s (calamine 0.31 and 0.10 s). On 200 `.ppt` Kreuzberg is faster: 0.17 and 0.06 s against 0.32 and 0.08 s. [Speed and memory](docs/speed.md) has more, and how to trade memory for time.

## Documentation

- [Using the library and the command](docs/library.md): every option, limits, errors
- [What is read](docs/formats.md): places, properties, macros, embedded and encrypted files, limitations
- [Workbooks](docs/workbooks.md)
- [Word documents](docs/word.md)
- [Presentations](docs/presentations.md)
- [Pictures](docs/pictures.md)
- [Warnings](docs/warnings.md): every code and what it means
- [Development](docs/development.md): the packages and the tests

The documentation of each function is on [pkg.go.dev](https://pkg.go.dev/github.com/go-fast-docs/go-fast-msbin).

## Licence

Apache License 2.0, see [LICENSE](LICENSE), with the credits to keep in [NOTICE](NOTICE). Releases up to v0.20.0 were published under the MIT License and stay under it. The licence does not cover the go-fast name and logo: [TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md) says what they may be used for. The corpus files keep their own licences, recorded per file in `testdata/corpus-dev.json` and `testdata/corpus-heldout.json`.
