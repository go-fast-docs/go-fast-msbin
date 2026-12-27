# Using the library and the command

## Using it

```go
doc, err := gofastmsbin.ExtractFile(ctx, "report.doc", nil)          // a whole file

f, err := gofastmsbin.Open("ledger.xls", &gofastcore.Options{Password: "sesame"})
defer f.Close()
for _, sheet := range f.Sheets() { ... }                             // listed without being read
for part, err := range f.Parts(ctx) { ... }                          // a sheet or a slide at a time
```

`Extract` and `ExtractFile` give a `gofastcore.Document`. `Open` gives a
`File`: its `Metadata`, its parts one at a time (`Parts`, `Part`) or as a
`Document`, its embedded files (`Children`), and for a workbook its `Sheets`.
`Extractor.MaxCells` bounds the cells kept from a workbook. `Detect` says
which of the three formats a compound file is (`doc`, `xls`, `ppt`, or
nothing) from its directory alone, for a program that has to choose a
library for one: an Outlook message is a compound file too. The exported
declarations are held to `testdata/api.txt` by a test.

When `Extract` fails because its input could not be read, `errors.Is` finds
both `ErrMalformed` and the reader's own error; when the context is done, the
error is the context's.
The library sets no limit of time of its own: a program sets one by giving
`Extract` a context with a deadline (`context.WithTimeout`), and a service
that reads untrusted files must.

The command prints JSON (the document, a line for each file when there are
several), Markdown, HTML or text:

```sh
go install github.com/go-fast-docs/go-fast-msbin/cmd/gofastmsbin@latest
gofastmsbin report.doc                    # JSON
gofastmsbin -format markdown slides.ppt
gofastmsbin -password sesame -cells ledger.xls
gofastmsbin -rounded ledger.xls  # numbers as the cells show them, not with every digit stored
gofastmsbin -unused-masters template.ppt  # also the masters no slide follows, in the stored part
gofastmsbin -quiet archive/               # every .doc, .xls and .ppt file below a directory
```

It reads the files embedded in a document too: those of the binary formats
with this library, and Office Open XML files (`.docx`, `.xlsx`, `.pptx`) with
[go-fast-ooxml](https://github.com/go-fast-docs/go-fast-ooxml), told apart by their
first bytes. The library itself imports the standard library and go-fast-core
only; a program that uses it decides what reads embedded files, through
`Options.Child`.

| Flag | Effect |
|---|---|
| `-parts` | parts to read, by number: `3`, or `2-5` (the body of a Word document is part 1; sheets and slides count from 1) |
| `-workers` | sheets or slides read at a time (`0`, the default: one for each CPU) |
| `-max-cells` | cells kept from a workbook (`0`: the default, 20 million; `-1`: no limit) |
| `-furniture` | in Markdown, HTML and text, include running headers and footers |
| `-stored[=kinds]` | in Markdown, HTML and text, include stored data (data the file keeps but shows nowhere): all of it, or only the kinds named (such as `field_code`, `macro`) |
| `-exclude-display[=reasons]` | in Markdown, HTML and text, leave out what the file declares not displayed: all of it, or only the reasons named (`hidden`, `no_ink`) |
| `-exclude-notes[=kinds]` | in Markdown, HTML and text, leave out notes: comments, text that tracked changes removed, speaker's notes and the rest, or only the kinds named (`=comment,deletion`); JSON always has everything |
| `-part-markers`, `-loc-markers` | in Markdown, HTML and text, a line before each part saying which it is, and before each block saying where it is in the source |
| `-fragment` | in HTML, write one `<article>` to put into another page, not a page of its own |
| `-version` | print the version and exit |

`-spans` reports bold, italic and the like, and links, as spans; it is on for
Markdown and HTML, which write them, unless `-spans=false` is given. `-emphasis=false`
leaves the formatting out of Markdown and HTML, and out of Markdown the escapes of characters that
would be read as markup within a line, and keeps the links. `-images files`
saves the pictures to files, which Markdown, HTML and JSON (`src`) link to: in the
folder `-images-dir` names, which stands for `-images files`, or beside the
output, `report.images` for `-o report.md`. A picture has one file, named
after its bytes, and nothing in the folder is ever replaced (go-fast-core's
documentation, Images). A picture with no file and no address of the web is the
comment `<!-- image -->` in Markdown, with its alternative text on the next
line, as a link where the picture stands in one.

What a file may cost is bounded (`Options.Limits`; a limit of `0` is the
default, `-1` none). `Limits.MaxDecodedBytes` (`-max-decoded-bytes`, 2 GiB)
is the decompressed bytes read from a file and the files embedded in it:
here the macro code and the pictures a file keeps compressed, and the
embedded files written out to be read. `Limits.MaxTextBytes`
(`-max-text-bytes`, 256 MiB and 8 times the size of the file)
is the text a document and the files embedded in it may hold ([Warnings](warnings.md)).
The text that drawings draw is held against `Limits.MaxTextBytes` before it
is known whether, and where, the document gives it, so that what is held
of such text never grows past the limit; what is let go is said by
`limit.exceeded`.

`-timeout` is the longest one file may take, with the files embedded in it
(a duration such as `10s`; 30s by default, `0` for no limit): one that takes
longer fails with a line that names it and the limit, nothing of it is
written, and the next is read.
The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest
legitimate file that fitted in its memory took 23.8 s beside other work; a PDF
report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs
a longer `-timeout` on such a board.

What is written for a file is held until the file is read, so that one that
fails or takes too long leaves no part of a document: the first 64 MiB in
memory, a larger output in a temporary file. `-timeout 0` writes it as it is
read.
