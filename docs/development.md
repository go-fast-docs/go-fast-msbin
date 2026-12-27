# Development

## Layout

| Path | Content |
|---|---|
| `extract.go`, `file.go` | The public entry points: `Extract`, `ExtractFile`, `Extractor`; `Open` and `File`, for a part at a time |
| `cmd/gofastmsbin` | The command: JSON, Markdown, HTML or text for files and directories; embedded Office Open XML files read with go-fast-ooxml; files of other formats are listed only (the umbrella command `gofast` of [go-fast](https://github.com/go-fast-docs/go-fast) reads them) |
| `internal/xls` | The Excel reader: records, shared strings, cell formats, sheets, formulas, lists, shapes, charts |
| `internal/doc` | The Word reader: pieces, properties, styles, lists, tables, notes, fields, text boxes, pictures; Word 6/95 |
| `internal/ppt` | The PowerPoint reader: edits and the persist directory, masters and their text styles, slides, shapes, text, notes, comments |
| `internal/ptg` | Compiled formulas back to text |
| `internal/officeart`, `internal/media` | The drawing layer the three formats share: shapes, their properties, pictures |
| `internal/chart` | A chart's data as a caption and a table |
| `internal/crypt` | The three schemes of encryption: a password checked, and the keys it gives |
| `internal/oleps` | Property sets: the document's properties |
| `internal/stored` | The stored part that the source of VBA modules goes to |
| `internal/embed` | Embedded objects, handed on as files |
| `internal/mtef` | Equations of the Equation Editor and MathType (MTEF 2, 3 and 5), written in UnicodeMath |
| `internal/unit`, `internal/warn` | What the readers of the three formats share: the stream they read from, a part's result, the wording of bounds and repeated warnings |
| `internal/numtext` | A number the file stores, written as text: a cell's stored value, a number of a property set |
| `internal/detect` | What a file is: format, generation, encryption |
| go-fast-core's `cfb`, `charset`, `clean`, `blocktext`, `symbol`, `label`, `numbering`, `vba`, `numfmt`, `fieldcode`, `envelope`, `oleobject`, `inflate`, `order`, `headercode` | What the go-fast libraries share, imported: compound files (the container of all three formats), code pages, the text conventions of the shared model, a block's text built with its spans, symbol fonts, list labels, the counting of Word's numbered lists, the source of VBA modules, number formats, the type of a Word field and what it refers to or runs, what protects an encrypted file, what an embedded object holds, deflate streams (compressed pictures and a presentation's compressed embedded objects), the order of a slide's shapes, the code of a sheet's page headers and footers |
| `internal/msbintest` | Test harness: writers of property sets, workbooks, Word documents and presentations, and of the three schemes of encryption; the corpus manifest |
| `testdata/oracle_shared.py`, `oracle_xls.py`, `oracle_lo.py`, `oracle_crypt.py` | What olefile and olevba read of each corpus file, what xlrd reads of each workbook and what LibreOffice shows of it, for the tests that compare the library with them; and LibreOffice opening, with a password, what the test writer encrypts |
| `testdata/corpus-dev.json`, `testdata/corpus-heldout.json`, `testdata/fetch.py` | Manifest of 2,550 real files from the test suites of Apache POI, Apache Tika and LibreOffice, from data.gov.uk and from Govdocs1, Word 6/95 files of the Microsoft Software Library's application notes and one of the Wolfram Library Archive, and the script that downloads them. The files are not in the repository. One file in five is held out by its hash, scored and never looked at; the Word 6/95 files of the application notes and of Wolfram's archive are all development files. The manifest is one file per set, so that reading the development files' entries never shows a held-out file's name, and the files are in one tree per set, `testdata/corpus/dev/<source>/` and `testdata/corpus/heldout/<source>/`, so that listing the development files never shows one either |
| `testdata/gen/fixtures.py` | Workbooks of known content, written by xlwt into `testdata/corpus/fixtures/` (not in the repository), each but one with an `.xlsx` twin of the same content written by openpyxl; the documents this library must make of them (`testdata/gen/expected/`), written from that content and not from the library's output; and the size and SHA-256 of each file (`testdata/gen/manifest.json`). The script makes the same bytes on every run; CI runs it, with the versions pinned in `testdata/gen/requirements.txt`, and checks that what is committed is what it writes |
| `bench` | The baselines of the tools in use today (`baseline.md`), measured before the library read any file, and [`comparison.md`](../bench/comparison.md): the library beside them on the same files (`compare.py`). On the large files it takes 0.08 s (`.doc`), 0.01 s (`.ppt`) and 0.10 s (`.xls`, against calamine's 0.22 s and LibreOffice's 3 to 8 s); on the corpus it reads more workbooks than xlrd or calamine (1,076 of 1,111) |

## Running the tests

```sh
go test ./...
python3 -I testdata/gen/fixtures.py && go test -run TestGeneratedFixtures -v .   # needs xlwt and openpyxl
GOFASTOOXML_SRC=../go-fast-ooxml go test -run TestGeneratedTwins -v .           # each .xls against its .xlsx twin, read by go-fast-ooxml's command
python3 testdata/fetch.py && go test -run TestCorpus -v .   # the corpus, and what it is made of
python -I testdata/oracle_shared.py testdata testdata/corpus/oracle-shared.jsonl   # needs olefile and oletools
go test -run TestSharedAgainstOracles -v .
python -I testdata/oracle_xls.py testdata testdata/corpus/oracle-xls           # needs xlrd
python3 testdata/oracle_lo.py testdata testdata/corpus/oracle-lo-xls          # needs LibreOffice; contained
python3 testdata/oracle_lo.py testdata testdata/corpus/twins-xls --twin       # each workbook as .xlsx
python3 testdata/oracle_lo.py testdata testdata/corpus/twins-doc --twin --format doc
python3 testdata/oracle_lo.py testdata testdata/corpus/oracle-lo-doc --text --format doc
go test -run 'TestDocTwins|TestDocTextAgainstLibreOffice' -v .
python3 testdata/oracle_lo.py testdata testdata/corpus/twins-ppt --twin --format ppt
go test -run 'TestPptTwins|TestEquationTwins' -v .
go test -run 'TestCellsAgainstXlrd|TestShownAgainstLibreOffice|TestTwins|TestFormulasAgainstTwins' -v .
go test -run '^$' -bench Large .                                               # needs bench/baseline.py generate
go test -run '^$' -bench Corpus .                                              # every file of a format, as a batch
../bench-env/.venv-ooxml/bin/python bench/compare.py                           # the library beside the baseline's tools; LibreOffice contained
go test -run 'TestSoak|TestAllocationBudgets' -v .                             # the whole corpus four ways; what the large files allocate
go test -run TestWorkbookRegions -v .                                          # every workbook read both ways: its stream in memory, a sheet at a time
go run ./cmd/gofastmsbin file.doc
GOFAST_MSBIN_LIBREOFFICE=1 go test -run TestEncryptedWordAgainstLibreOffice . # LibreOffice opens what the test writer encrypts; contained
```

Tests that need the corpus or the Python comparison tools skip themselves when
those are absent; so do the generated fixtures, unless `GOFASTMSBIN_FIXTURES`
is `require`, as in CI.
