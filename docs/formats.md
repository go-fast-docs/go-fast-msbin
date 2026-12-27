# What is read

What holds for all three formats; the text of each is in a file of its own.

| Format | Extensions | `Source.Format` | State |
|---|---|---|---|
| Excel 97-2003 (BIFF8), Excel 5/95 (BIFF5) | `.xls`, `.xlt`, `.xla` | `xls` | read |
| Word 97-2003 | `.doc`, `.dot` | `doc` | read |
| Word 6/95 | `.doc` | `doc` | text (each run in the code page of its font's character set, else of the document's fonts or language; a run in a symbol font, Symbol, Wingdings and the others, as its font's codes, as in Word 97 to 2003 documents; in a file with extended characters (fExtChar), in units of two bytes: a unit past 0xFF is a character of two bytes of the run's code page, its high byte first, or of the document's where the run's has none of two bytes, a unit below 0x100 is its byte in the run's code page, a run with no font of its own taking the style sheet's standard font, and a unit whose high byte is 0x10 is its low byte in code page 1252: a rule seen in files, which no public specification states, as the Chinese and Traditional Chinese files of the corpus hold “ ” and ’ and LibreOffice reads them; the marks of a hyphen that does not break and of an optional hyphen as U+2011 and U+00AD), headings, tables, footnotes, lists of bullets (in a table cell the bullet is text of the cell, and so is a number), the label of an outline level or a numbered list whose descriptor gives text and no number (that text, as a bullet is given), headings, outline levels and numbered lists with their numbers (the file does not hold them: they are counted as Word 6 and 95 are seen to have counted them in documents published with their printed pages, by the rules `internal/doc/word6num.go` states; where Word was not seen, a paragraph is given without a number and counted in `input.unread_content`); hidden text and hidden rows declared; text a tracked change removed given as notes; formatting with `Options.Spans` (a run's and its character style's, not its paragraph style's); headers and footers, comments with their author, field codes as notes and links as spans, as in Word 97 to 2003 documents; a template's WordBasic macros, named (see Macros below). Not read: the data of form fields (their names, a drop-down list's entries, a check box's state; what is chosen or typed is text); a template's AutoText (its glossary document: each entry is counted in `input.unread_content` as an "AutoText entry (Word 6/95)", as the glossary's `SttbfGlsy` and `PlcfGlsy` tell them apart; where they cannot be read or do not agree on the number of entries, the glossary is counted as one "AutoText glossary (Word 6/95)"); the code of WordBasic macros |
| PowerPoint 97-2003 | `.ppt`, `.pps`, `.pot` | `ppt` | read |

## Places

**Every block of a Word document (97-2003, 6 and 95) records its location**: the characters it covers, `Loc.Chars` and `Loc.CharsLength`, as Word counts them (character positions: in Word 97-2003 UTF-16 code units; in Word 6 and 95 bytes, or in a file with extended characters units of two bytes; in the document's one count over all its stories: the main text, then footnotes, headers, comments and the rest): a paragraph from its first character to its paragraph mark included; a table, and each row (`Table.RowLocs`), from its first paragraph to the mark that ends its last row; a footnote, endnote or comment its own story's characters; a field's code note the field from its begin mark to its end mark, in however many paragraphs; what a form field's data gives (a drop-down field's entries, a ticked check box) the field's characters, as its code note; what a paragraph holds and gives as a block of its own (a picture, text a tracked change removed) the paragraph's characters. A `.doc` has no byte place a reader opens, which is why these are characters, not `Offset`/`Length`. A position is 32 bits, in the file (its piece table) and in `Loc.Chars`; where a malformed file's counts of the stories' characters (in its file information block) add up to 4294967295 or more, a location that runs past that position ends there, never wrapped, with `input.repaired` saying how many.

**A block that stands at no cell and in no box on the slide records where it is in the file**: the bytes of its record in the stream `Loc.Path` names (`Loc.Offset`, `Loc.Length`), as go-fast-odf gives the place of an element and go-fast-ooxml that of a .xlsx sheet's `oddHeader` or a notes page's shape. The path is the stream's in the compound file, its storages before it with `/` between. The blocks of a sheet that is a chart, which has no cells (the chart's caption and its table), record the sheet's records in the workbook's stream, from its `BOF` record to its `EOF`, as go-fast-ooxml gives the blocks of a chart sheet the part that holds the chart's frame (`loc.path`). A sheet's page header or footer records its `Header`, `Footer` or `HeaderFooter` record in the workbook's stream (`Workbook`; `Book` in Excel 5/95), with the `Continue` records it runs on into; the texts of one `HeaderFooter` record share its bytes. A block of a notes page (a speaker's note, the page's own header or footer, a table) records its shape's record, a table's group's, in the `PowerPoint Document` stream, and has no box: a printed page's places are not the slide's. In the stored part: a defined name records its `Lbl` record in the workbook's stream; an Excel 4 macro sheet its records there that were read, from its `BOF` record to its `EOF`; a document variable the bytes of its value, with the count before them, in the document's table stream (`1Table` or `0Table`); a WordBasic macro of a Word 6/95 template the bytes of its code, which is not read, in the `WordDocument` stream; a VBA module the storage of its project's modules (`Macros/VBA`, `_VBA_PROJECT_CUR/VBA`: the path alone), as go-fast-ooxml gives a module the project's part; a pivot cache's table the cache's stream (`_SX_DB_CUR/0001`: the path alone). A custom property gives the stream it is in, the path alone: `%05DocumentSummaryInformation` (in a file encrypted with its properties, `EncryptedSummary`).

**A stream's or a storage's name with a control character is a path with the character escaped**, as go-fast-core's `PathEscape` writes it. A path (a block's `loc.path`, an embedded file's `source.origin.loc.path`) names a stream or a storage of the compound file as the file writes it, and a path holds no control character; the names of a compound file's property streams and of an embedded object's own streams begin with one (`\005DocumentSummaryInformation`, `\001Ole10Native`). Such a name is given with each control character as a percent sign and the two hexadecimal digits of each of its bytes, and each percent sign of such a name as `%25`: `%05DocumentSummaryInformation`. `gofastcore.PathUnescape` gives the name back, to open the stream by. A name with no control character is given as it is written, percent signs included, as before. Such a name gave no path before: a custom property had no location, and an embedded file, a VBA module or a chart's columns in a storage or stream so named had none. Only a name that is not valid UTF-8 still gives none.

## Equations, properties, macros and embedded files

- **Equations** of the Equation Editor and of MathType, in Word documents
  and presentations, in UnicodeMath, the linear form go-fast-ooxml writes
  the equations of the newer formats in: `x=(−b±√(b^2−4ac))/(2a)`,
  `∑_(i=1)^n▒(x_i)`, `■(a&b@c&d)`. Every character of the equation is kept,
  in order. In a Word document an equation is text of its paragraph, and a
  paragraph that is an equation and nothing else is a `formula` block with
  `notation` `unicodemath`; on a slide an equation is a `formula` block
  where its picture stands. An equation that is read is not listed among
  the embedded files; one that cannot be read stays a picture and an
  embedded file. A character Unicode has nothing for is U+FFFD, with
  `text.unmapped_glyphs`. Not read: equations in workbooks and in Word 6/95
  documents (embedded files, as before).
- **Properties** (`Metadata`), from the two property-set streams: title,
  subject, author, keywords, dates, application; comments, template, last
  author, revision, category, manager, company and the program's version in
  `Extra`, under the keys go-fast-ooxml uses. A date of zero (a FILETIME
  of zero, as Office writes for a date not set) is no date, and nothing
  is said. Any other that is not a date that can be read (a FILETIME
  past the year 9999; a date kept as a count of days, VT_DATE, outside
  the years 100 to 9999 or not a number) fills no field: it is kept as
  written, the number in decimal, in `Extra` under the key go-fast-ooxml
  keeps the same date under (`created`, `modified`), and said in
  `input.repaired` (info) in the words of go-fast-ooxml, go-fast-odf,
  go-fast-pdf and go-fast-rtf ("the PIDSI_CREATE_DTM of the summary
  information is not a date that can be read; it is kept as written in
  Metadata.Extra["created"]"; the saved date is the PIDSI_LASTSAVE_DTM).
  When the document was last printed (the PIDSI_LASTPRINTED of the
  summary information) is in `Metadata.Extra["printed"]`, the one key of
  the series for it (go-fast-rtf's, and go-fast-ooxml's for
  `cp:lastPrinted`), in the form go-fast-ooxml gives a .docx's in
  (`2026-03-01T09:21:44Z`: a FILETIME is in UTC); one that is not a date
  that can be read is there as written, the number in decimal, with the
  same warning ("the PIDSI_LASTPRINTED of the summary information is not
  a date that can be read; it is kept as written in
  Metadata.Extra["printed"]"), and a date of zero is no date. The properties the author or
  a program defined are stored data, as in every library: a block of the
  stored part each, `stored` `custom_property`, with the name as written in
  `name` ("Checked By: Someone"); a property's date that is not a date
  that can be read is the number as written there too, and
  `input.repaired` gives the number of such properties. Text is decoded from the code page the
  stream names; a floating-point or currency number is written as a cell's
  stored value is (`1234567`, `12.3456`, `1e+21`).
- **Macros**: a VBA project is `input.active_content`, and the source of each
  module is a `code` block in the stored part (`stored` `macro`, `Language`
  `vba`). Nothing is run. A module whose source text is empty (removed,
  so that only its compiled code runs, or empty) is counted in
  `input.unread_content` ("VBA module with no source text (its compiled
  code not read)"). A workbook that lists modules of a VBA project
  among its sheets (Excel 5/95 module sheets) where the file has no VBA
  project that can be found says them in `input.active_content` ("VBA
  module sheet (macros)") and, since their code is not read, in
  `input.unread_content` ("VBA module sheet (its code)"). What an action
  of a presentation would run is read as text, as go-fast-pdf reads what a
  Launch action would start: a `code` block without a language (`stored`
  `macro`) of one line, "Action run macro: " and the macro's name or
  "Action start program: " and the program (the action's
  `MacroNameAtom`), "Action OLE verb: " and the number of an embedded
  object's verb, "Action open file: " and the address of a link to a file
  or another presentation. It records its location: the action's record,
  as bytes of the `PowerPoint Document` stream (`Loc.Path`, which is
  `PP97_DUALSTORAGE/PowerPoint Document` in a file saved for PowerPoint 95
  and 97 both; `Loc.Offset`, `Loc.Length`); a link written in several
  runs is one action, from the first run's record to the last's. There is
  a block for each action, however many run the same, so that each block
  traces to its source. The actions of a slide and its notes page are
  given on the slide, after what it shows, and then those of the
  master's shapes the slide shows, of its date, footer and number, and
  of the notes master's (where the slide has a notes page), each declared
  `hidden` where the slide does not show its shape; those of the handout
  master after what it puts with the first slide; each counted once
  however many slides show it. Those of a placeholder of a master, the
  notes master or the handout master, which no slide or page shows (a
  slide's own placeholder takes after its text and look, not its
  actions), are in the stored part, once. A master no slide follows (a
  template's, or a design no slide uses any more) is read only when
  `Options.UnusedMasters` asks for it (`-unused-masters`), as
  go-fast-ooxml and go-fast-odf read theirs; without it, the default, its
  shapes are not read, and nothing of them is given or counted, the
  actions of its shapes and placeholders neither. With it, it is in the
  stored part: its own text, pictures and tables as a slide that followed
  it would be given them, each block with its place and its box, stored as
  `master` with the name the master's record gives it in `name` (its slide
  name, or the name of its design, which PowerPoint shows as the
  master's), then what the actions of its shapes and of its date, footer
  and number placeholders would run, as `macro`; those of its other
  placeholders are with the other masters' placeholders'. Each counts
  once. Its placeholders, those of the date, the footer and the slide's
  number among them, are filled only by a slide and are not given; a field
  in its own text keeps the character the file writes for it,
  as no slide gives it a number or a date. Word 6/95 keeps
  WordBasic macros in a template (a `.dot`, or a `.doc` that is one), in a
  command table in its WordDocument stream (`fcCmds`; its records are those
  of Word 97's `Tcg` in [MS-DOC], coded as these versions write them). In a
  Word 6/95 file that has one, each macro is `input.active_content`
  ("WordBasic macro"), and is a paragraph of the stored part (`stored`
  `macro`, its name in `name`) with its name and, after a colon, the
  description the file gives it ("AutoOpen: Runs when the document opens.").
  Its code, which is WordBasic in a tokenized form, is not read: it is
  counted in `input.unread_content` ("WordBasic macro (its code not read)",
  or "execute-only WordBasic macro (its code not read)" for one whose code
  is XORed with a key, as Word makes a macro execute-only). A macro the
  table names nowhere is counted, and gives no name. The table's menus and
  toolbars are stepped over, not read. A table that cannot be read to its
  end (it lies outside the stream, does not begin as one does, runs past its
  length or has a record of a kind whose layout is not known here) is
  `input.stream_damaged` ("the macro table"), and the macros read before
  that are kept; a macro whose code lies outside the stream is not counted,
  and the table is damaged.
- **Embedded files** (`Children`, through `Options.Child`): a file wrapped by
  the object packager, an Office Open XML package, the content another
  program stored, and a document held as a storage of the file (a workbook in
  a Word document), which is written out as a compound file of its own, as
  go-fast-core's `oleobject` reads them (the code moved there from this
  library). An equation of Equation Editor or MathType that is not read as
  text is no file: it is counted in `input.unread_content` ("1 equation"). A
  linked object is `input.external_reference`; nothing is fetched. The state
  of an ActiveX control is handed on as any object's: its storage, or, for
  the controls of a workbook that keep theirs in the `Ctls` stream
  (`FtPioGrbit.fPrstm`), that stream, whole, as it is, named `Ctls`. Without
  `Options.Child` the files are listed, with their names, kinds and sizes. A
  presentation keeps its embedded files compressed, and one that is only
  listed, or that `Options.Child` does not read (`Options.ReadsChild`), is
  expanded no further than it takes to say so: its size is then the size it
  states, which for a file whose compressed data breaks off is more than
  could be expanded, and only what was expanded of it counts against
  `Limits.MaxDecodedBytes`.
- **Encrypted files**, with `Options.Password`: XOR obfuscation, the RC4
  encryption of Office 97 and RC4 with a CryptoAPI key, for the three
  formats. The password is checked against what the file keeps for that
  before anything is decrypted: without one the error wraps
  `ErrPasswordRequired`, with a wrong one `ErrWrongPassword`. A workbook
  encrypted with the password Excel uses when none was set (a protected
  workbook with no password to open it) is read without being given one. The
  document's `Metadata.Encrypted` is set, whoever's password opened the
  file, and it has the warning `input.decrypted`, which names the scheme and
  says which password that was. These
  schemes are weak: they are read because files kept in them exist. Each
  is checked against files other programs wrote, but for the XOR obfuscation
  of Word documents, of which none was found: there, LibreOffice opens what
  this project's test writer obfuscates, with the same password. The
  properties of an encrypted presentation, which are kept encrypted in a
  stream of their own, are read from it. Not read: the properties of a
  workbook or Word document that encrypts them in the same way (none was
  found to check a reader against); such a file has the properties its
  plain streams hold.

## Damaged files

- **Damaged containers**: a wrong byte-order mark, a directory whose chain of
  sectors breaks and lost short streams are read past, with `input.repaired`.

What is declared is only what the file states in one switch or one value
of the content or of what holds it, as go-fast-core's documentation, "What the
file declares", says. Colour, size, position and overlap are not judged:
text the colour of what is behind it, text too small to read, a shape off
the page or the slide, or one over another, is given as any other text,
with nothing declared of it.

The format is decided from the file, never from its name: all three are
compound files, told apart by the streams they hold. Excel 2 to 4, Word 2 and
older and PowerPoint 95 and older are not read; neither is a file of
another format under one of these names (RTF, HTML, a zip package). Each is
refused with a message that says which it is.

## Known limitations

- **The text of earlier saves is not read.** A Word document saved with
  "fast save" and a presentation saved several times can still hold, in
  bytes the document as it stands no longer points to, text that was later
  deleted or replaced. The library reads the document as its last save left
  it and gives none of that text, and nothing in the output says whether a
  file holds any. This was decided, not overlooked: it will be looked at
  again if someone needs it.
- What each format's entry above lists as "Not read". Where the library can
  tell that a file holds such content it says so with
  `input.unread_content` (see [Warnings](warnings.md)).
