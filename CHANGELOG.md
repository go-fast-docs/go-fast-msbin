# Changelog

## v0.21.0 (2026-12-27)

- **The licence is the Apache License 2.0**, where it was MIT. Commercial use, changes and forks are free as before, and nothing you build with it has to be opened. New are a grant of patent rights, credits in `NOTICE` that stay with every copy, a note in files that somebody changed, and the plain statement that the licence gives no right to the go-fast name and logo ([TRADEMARKS.md](https://github.com/go-fast-docs/go-fast/blob/main/TRADEMARKS.md)). Releases up to v0.20.0 stay under MIT.
- **On go-fast-core v0.19.0** (was v0.18.0) and go-fast-ooxml v0.21.0 (was v0.19.4), under the same licence.

## v0.20.0 (2026-12-27)

- **A paragraph in Word's built-in style Caption is a `caption`**, where it was a `paragraph`. The text, and the Markdown written of it, are the same; in HTML it is `<p class="caption">`. In a list, a table cell, a header or a note it is what it was, and so is an equation. The four word-processing libraries change together, by the one table of style names in go-fast-core (`KindOfStyle`).
  - New cases in `TestWordStyleKinds`; they failed before the change.
- **Text that a tracked change removed is struck out in Markdown** (`~~March~~`), where it stood as an ordinary paragraph; HTML had it in `<del>` already.
- **`-exclude-notes[=kinds]`** (`RenderOptions.ExcludeNotes`, `ExcludeNoteKinds`) leaves notes out of Markdown, HTML and text: comments, deleted text, speaker's notes, or only the kinds named, as in `-exclude-notes=comment,deletion`.
- **On go-fast-core v0.18.0** (was v0.16.0).

## v0.19.1 (2026-12-27)

- **The command is built with go-fast-ooxml v0.19.4.** Its go.mod still named older releases, so a command installed from this repository read embedded documents as those did.
- **The README lists every option of the command.**
- **Comments and names say what is so now.** Comments that named phases of the work, tests that no longer exist or people are corrected, and parameters, results and functions nothing used are gone.
- **The code is written as Go 1.26 has it.** `go fix` was run over it (`min` and `max`, ranges over numbers and the like). Nothing it gives changes.
- **The workflow that fuzzes is named Weekly.** It was still named Nightly, and has run once a week since 2026-12-24.
- **Code this library had a copy of comes from go-fast-core.** The tables of a sheet (`grid`), the parts of formulas that .xls and .xlsb files share (`formula`), the counting and wording of what was left out (`loss`), the words and characters of fields (`fieldcode`), the reader that keeps a read's error (`input`), and the command's `-timeout` and held output. What the library gives is the same, but for the equations below.
- **In an equation, an argument between bars is not put in parentheses again:** `√|x|`, where it was `√(|x|)`, as go-fast-ooxml writes it.
  - New case in `TestLinear`; it failed before the change.
- **On go-fast-core v0.16.0** (was v0.15.3), which counts a reference to white space outside the root element of an XML file (`&#32;`) as text outside it.
- **The README is short, and what it said in detail is in `docs`**, in a file for each subject: the command, the library, how each kind of file maps, the warnings, the limits, speed. The detailed text is what it was, but for its references to other sections, which are links now.

## v0.19.0 (2026-12-26)

- **Word 6/95: a table's rows end where the file says they do.** A row was taken to end at the second of two cell marks that follow each other, which is also how an empty cell is written: a row with an empty cell was cut there, its later cells became rows of their own, in the first columns, and text after the table could be read into its last cell. The mark that ends a row says so (`sprmPFTtp`), and a paragraph says it is in a table (`sprmPFInTable`), the first paragraph of a row's first cell too, which was given as text before the table. Both are read now. A mark that does not say it is in a table is read as before.
- **Word 6/95: headings, outline levels and numbered lists have their numbers.** The file does not hold them: Word counts them as it lays out the page. Only simple numbered lists were counted; a heading `2.2.1 HTTP Request` was given as `HTTP Request`, and counted in `input.unread_content`. They are now counted as Word 6 and 95 counted them in documents published with their printed pages; `internal/doc/word6num.go` states the rules. A heading's number is its `Marker`, a list item's too; in a table cell the number is text of the cell, as a bullet is, and a cell that is only numbered has its number alone. A section's outline labels (`sprmSOlstAnm`) are read. What Word was not seen to do still gives no number, and is counted as before; a paragraph that a tracked change removed as a whole no longer is.
  - Compared with the printed pages: 1,133 of 1,138 numbers of headings and outline levels are the page's, and 1,250 of 1,254 of numbered lists. The five are of one document whose pages show numbers its file does not give; two of the four are of one table, and two are the comparison's own mismatches.
- **Word 6/95: a paragraph's properties are read past its line spacing** (`sprmPDyaLine`), which is four bytes and was taken for two: a list, a bullet or a table's mark stated after it was not seen.
  - New `TestWord6TableRows`, `TestWord6HeadingNumbers`, `TestWord6OutlineLists`, `TestWord6NumberCertain`, `TestWord6CellNumbers`; they failed before the change. `TestWord6Numbers` and `TestWord6UnnumberedParagraphs` expect the numbers now given.

## v0.18.1 (2026-12-26)

- **A file whose document stream cannot be read is refused with the reason, and as `ErrMalformed`.** A Word or Excel file whose `WordDocument`, `Workbook` or `Book` stream the compound file could not give was refused with `ErrUnsupported`, as "of a generation the file does not state", which sent the reader looking for an old version of the format (go-fast-core #194). The error now says what is wrong with the compound file.
  - New `TestDocumentStreamThatCannotBeRead`; it failed before the change.
- Built on go-fast-core v0.15.3: a compound file whose container of short streams ends inside its last 64-byte sector is read; an `.xls` file of this kind was refused (go-fast-core #194). The output for 1,999 of the 2,000 `.doc`, `.xls` and `.ppt` files of the series' comparison is the same; the other is the file that is now read.

## v0.18.0 (2026-12-25)

- **Files wrapped in the embedded objects of a presentation are read.** An object of a `.ppt` that wraps a file (the object packager's, an Office Open XML package, the content another program stored) was handed on as the object's own compound file, which nothing reads: a `.docx`, `.xlsx` or PDF embedded in a presentation was listed as `child.unsupported`. It is now taken out of the object, as it is for Word documents and workbooks, and has the name, media type and size of the file. In 400 presentations of the benchmark sets two Word documents, a workbook and a PDF are read that were not. The text drawn in the picture of such a file is left out where the file is read, as for every other object.
  - New `TestPresentationWrappedFiles`.
- **`.ppt` read about 7% faster.** An embedded object that `Options.Child` does not read is expanded no further than it takes to say so, and only that counts against `Limits.MaxDecodedBytes`; it was expanded whole. The room for a compressed drawing is made at once where it holds a bitmap, which expands more than 16 times.
- Built on go-fast-core v0.15.2, which builds the text of blocks faster. The output is the same.

## v0.17.2 (2026-12-24)

- Built on go-fast-core v0.15.1: the streams of a file are read in runs of sectors, not one by one. The command takes 15 % less time on 200 `.ppt` files, 10 % less on 200 `.doc` and 6 % less on 200 `.xls`; what it writes is the same.

## v0.17.1 (2026-12-23)

- **The number of a footnote or an endnote in a format made of a language's
  words (`ordinal`, `cardinalText`, `ordinalText`) is written in the language
  of its reference in the text**, as a list's label is in the label's:
  `1er`, `Un`, `Premier` in a French text. It was English whatever the file
  said.
  - New `TestNoteNumberLanguage`; its French cases failed before the
    change.

## v0.17.0 (2026-12-23)

- **A spreadsheet's numbers have every digit the file stores.** A cell
  was written as Excel shows it, rounded by its format: 841 for 840.582,
  with nothing in the output to say so unless `Options.Cells` was set. It
  is now `840.582`, and `29.536178%` in a cell that shows 29.54%: the
  percent sign, currency, thousands and scaling are as they were. The
  values of a workbook's charts follow the same rule. Dates are unchanged.
  `Options.Rounded`, and `-rounded` in the command, give the numbers as
  before, as the cells show them.
- **The name of a sheet is written in Markdown, plain text and HTML**, as a
  heading of level 2 before the sheet's first block (in plain text a line
  of its own), by go-fast-core v0.15.0. It was only in the JSON
  (`Part.Name`) and in the comments of `PartMarkers`.

## v0.16.0 (2026-12-22)

- **The command writes HTML**: `-format html`, a page for one document and one page of all for several. It has what the Markdown has,
  and merged cells, underlining, the numbers of a list and the places that links lead to (go-fast-core's README, HTML).
  `-fragment` writes an `<article>` in place of a page, and with `-images files` or `data` drawings of Windows (WMF, EMF) are SVG.
- go-fast-core is v0.14.0. Its room for making pictures as the document shows them is 16 times `MaxDecodedBytes`, from 8.
- **A list label in words keeps its language where the text is not proofed** (`.doc`): the language identifier 0x0400 states none, and
  what the style or the property before it states stays, as in go-fast-rtf. Such a label in a French document was English.
- A damaged workbook with more than one table of shared strings (SST) was read by the last, with what was kept of the first by the numbers of its strings: where a string changes font, and what cleaning counted in it. A cell whose string had the number of one that changed font in the first table was cut at that byte, and where that was the middle of a character its text was not UTF-8, which the document contract forbids. Nothing is kept of an earlier table now, and the document says that the workbook is damaged (`Workbook (more than one table of shared strings)`). Found by the nightly fuzzing of `FuzzWorkbook`; the input is kept. New `TestTwoTablesOfSharedStrings`.

## v0.15.0 (2026-12-20)

- **Pins go-fast-core v0.12.1 (from v0.10.0)**: `gofastmsbin` takes its shared flags for formatting and pictures (README; go-fast-core's README, Inline Markdown, Images and Commands).
  - **Markdown has the formatting and the links of the document: `-spans` is on for it, and `-emphasis` with it.** `-emphasis=false` leaves out bold, italic and the like and keeps the links; `-spans=false` leaves out the links of text too, and gives the text as it was but for pictures and the end of a heading like `Code #`, now `Code \#`. No option brings back two things: the line of a picture with no address was `![](its ID)`, a link that led nowhere, and is `<!-- image -->` with the alternative text on the next line, as a link where the picture stands in one; and a link to a script (`javascript:`, `vbscript:`, `data:`), which `-spans` wrote, is its text alone. The Markdown a Go program gets has the formatting when it sets `Options.Spans`, and the escapes in any case; `RenderOptions.NoEmphasis` leaves both out.
  - The Markdown of the 2,035 development files grows by 0.3%. In JSON only pictures change, as the next entries say.
  - **`-images files` and `-images-dir` save pictures to files, which Markdown and JSON link to.** A picture has one file, named after its bytes; nothing in the folder is ever replaced or removed; a document whose picture cannot be saved fails; nothing of it is written unless `-timeout 0` is given, where what was written before the picture stays.
  - New `TestPicturesAndFormatting` in the command.
- **Pins go-fast-ooxml v0.17.0 (from v0.16.0)**, which the command uses to read embedded Office Open XML files: such a file is read as that release reads it (its changelog). The library does not use it.
- **The text drawn in WMF and EMF pictures is read, in Word 97-2003, Excel and PowerPoint files.** It was left out without a word. It is a `note` of type `picture_text` after the picture, with the picture's place, for every value of `Options.Images`: the labels of a diagram, or the cells of a worksheet that a slide shows. A drawing that is shown many times has it once. Of 2,035 development files, 157 have 606 such notes.
  - With `ImagesNone`, these pictures are read for their text; no other picture is.
  - A drawing whose records are of EMF+ alone, that is damaged, or whose text cannot be turned into characters is counted in `input.unread_content`; one that cannot be expanded, its compressed head or its compressed end broken, is a damaged drawing.
  - These pictures are now expanded with `ImagesMeta` and `ImagesNone` too, each once, and what they expand to counts against `Limits.MaxDecodedBytes`; a drawing that several entries of the store name is read once, however many name it, and what is gone over of it counts there too.
  - The text a drawing holds is held against `Limits.MaxTextBytes` before it is known whether, and where, the document gives it, so what is held never grows past the limit.
  - Reading them costs: over the 2,035 development files, 9 % more instructions (29.3 against 26.9 thousand million with no pictures asked for) and 9 to 14 % more bytes allocated, nearly all of it the decompressing of the drawings, which each is once. All the files together take 1.1 s of one processor.
- **A WMF or EMF picture that paints one bitmap and nothing else is given as that bitmap**, a PNG turned as the document shows it, with `-bitmap` in its `Image.ID`. It was given as the WMF or EMF file.
- **The `MIME` of these pictures is `image/wmf` or `image/emf`**, the registered names. It was `image/x-wmf` or `image/x-emf`.
- **In PowerPoint and Excel, the picture of an embedded object names the file it stands for** in `Attrs["child"]`, its number in `Document.Children`, as in Word. Where `Options.ReadsChild` says that the file is read, the text drawn in its picture is left out. The label of an icon is given all the same: the file does not have it.
  - The command sets `Options.ChildReads`, asking whether the file opens. With `-children=false` in Markdown and text, which leaves the embedded files out, the text is given. With it, 204 of the 627 notes that the command gives of the development files (those of the embedded files among them) are left out, each of a file that is read, and of the others only the 7 labels of icons stand beside a file that is read.
  - An object shown as an icon keeps its label: the file does not have it. The flag is `fIcon` (0x0040) of a Word object's `ObjInfo` stream, `fIcon` (`pioIcon`, 0x0008) of a workbook's `Obj` record's `FtPioGrbit`, or `drawAspect` `DVASPECT_ICON` of a presentation's `ExOleObjAtom`.
  - New `TestPreviewText` and `TestReads` of the command.
  - New `TestDrawings`, `TestDrawingNotRead`, `TestObjectPictures`, `TestObjectPictureLimits`, `TestDrawingLimits`, `TestDrawingsOverOneAnother`, `TestObjectNumbersLimit`, `TestHeaderBoxLimit`, `TestDrawingOneOffset`, `TestDrawingBrokenHead`, `TestObjectShownAsIcon`, `TestDrawingTextHeld`.
- **A picture of a template's AutoText has an ID of its own.** The AutoText has its own store of pictures, numbered from 1 as the document's is, so two pictures could have the ID `image1.png`, and only the first had its data. Those of the AutoText are now `image-a1.png` and so on. They are also turned like the others, and the limit on decoded bytes is said where it leaves one out.
  - New `TestAutoTextPicture`; it failed before the change.
- **The data of an image is the picture as the document shows it, in Word and PowerPoint files.** `Options.Images` at `ImagesData` gave the picture as the file stores it: a photograph taken with the camera on its side, which the document turns upright, came out lying down. It is now turned and mirrored as the document shows it, to the nearest of the eight positions that right angles and mirrors give (go-fast-core's README, Images). A picture shown as it is stored is still the file's own bytes, but for a JPEG of printing inks (below).
  - **The ID of an image says its position** where that is not the one it is stored in: `-r90`, `-r180`, `-r270` (turned clockwise), `-m` (mirrored), `-m90`, `-m180`, `-m270` after the name of the resource. A picture shown in two positions is two images, each with its data once. A program that takes the ID for the name of a member of the file takes the position off first. `Image.Width` and `Image.Height` are those of the picture as it is shown, with `ImagesMeta` too.
  - The schema version is 0.5 (go-fast-core): `id`, `width`, `height` and `data` of an image were those of the picture as the file stores it. What cannot be given as the document shows it has the ID and the size of the picture as it is stored.
  - New warning `image.as_stored` (severity `warning`): an image is turned or mirrored in the document and its data is not, and why: its format is not decoded here (only PNG and JPEG are), it is damaged, or a limit leaves no room for it.
  - A PNG that is turned is written with the same pixels, a JPEG again at quality 92; a photograph of 8 megapixels takes about a quarter of a second as JPEG and a second as PNG. Nothing is decoded without `ImagesData`, or for a picture shown as it is stored that is not a JPEG of printing inks.
  - In PowerPoint 97-2003 the shape's rotation is followed, with that of the groups it is in, and in Word 97-2003 that of a floating picture. A flip is followed where the file says that it holds for the picture (`fFlipHOverride`, `fFlipVOverride`, [MS-ODRAW] 2.3.2.12); the flags of the shape alone do not mirror it, as PowerPoint 2000 shows such a picture unmirrored. A picture in Excel, one in the line of a Word text, and one that a Word group turns are given as they are stored: none of the files looked at turns a picture so.
  - New `TestPictureAsShown`, `TestPictureFlagsAlone`, `TestPictureAsShownInGroups`, `TestPictureAsShownOnEverySlide`, `TestPictureAsShownWithField`, `TestPictureAsStored`; they failed before the change. New `TestPictureAsShownCancelled`.
- **`Image.Crop` says what a document cuts off a picture, and the picture is given whole, as before.** The picture is given whole, as the file stores it, and what the document does not show is said, so that a program sees all that is in its documents.
  - `Image.Crop` says what is cut off at each side, as parts of the picture stored, and the size of that picture, with `ImagesMeta` too; it is absent for a picture that is not cropped. `Image.ID`, `Image.Width` and `Image.Height` are those of the whole picture.
  - The sides of the crop are those of the picture as it is stored, before the turn, as the document does it. A border that a document adds (a side below zero) is not added, a crop of less than half a pixel is none, and a picture shown in another shape than a rectangle is given as the rectangle around it.
  - Read are the properties `cropFromTop`, `cropFromBottom`, `cropFromLeft` and `cropFromRight` ([MS-ODRAW] 2.3.23) of the shape, in PowerPoint and Excel 97-2003 and in Word 97-2003 for a floating picture and one in the line of the text. Of the development files, 61 of 409 presentations, 21 of 736 documents and 3 of 890 workbooks crop a picture.
  - New `TestPictureCropped`, `TestPictureCroppedOnEverySlide`; they failed before the change.
- **A JPEG of printing inks (CMYK) is given as an RGB JPEG**, also where the document does not turn it: the data was the file's own bytes, of which few programs show the colours and some show them inverted.
  - `Image.ID` and the size are the same as before. The colours are made as go-fast-pdf makes them (`picture.Inks`), not by the profile in the file. One that cannot be decoded, or that a limit leaves no room for, is given as it is stored, with `image.as_stored`.
  - Of the development files, 8 of 736 documents and 1 of 890 workbooks have one.
  - New `TestPictureInks`; it failed before the change.
- **Pictures that are turned or made RGB are made several at a time**, on the workers of `Options.Workers` (go-fast-core, `picture.NewDelivery`), with up to 256 MiB for all that are made at once. `File.Parts` and `File.Part` do so too. The document and its warnings are the same with any number of workers.
  - `File.Parts` reads on while a picture is made. The parts that wait behind it have up to 64 MiB of records (SECURITY.md), as many as those read ahead.
  - New `TestPictureAnyWorkers`, `TestPictureInLastPart`, `TestPicturePartsLeft`, `TestPictureNames` and `TestSheetsBehindAPicture`.
- **A slide of very many shapes is read with a third of the memory allocated.** Room for a slide's shapes is made once, where there are more than 256, and no longer by growing the list: a presentation of 2,097,152 small text boxes, 16,000 to a slide, read under a `MaxTextBytes` of 16 MiB, allocated 4,203 MiB and now 1,513 MiB, in about three quarters of the time. Room is made only for shapes whose bytes can give something.
  - New `TestShapesRoom`; it failed before the change.

## v0.14.0 (2026-12-16)

- **Excel: the note of a validation's message is `hidden` where every cell it is for is in a hidden row or a hidden column** (go-fast-core's README, `note` types, `attribute`: an attribute note sets no `Display` reason of its own and carries the reasons the file declares for the element its attribute is on, those a block of that element's content has; README, "Excel workbooks"). The notes of a data validation's messages (`promptTitle`, `prompt`, `errorTitle`, `error`) were given as shown whatever their cells: the message of cells in a hidden row or a hidden column, whose content is in a `hidden` region of its table, read as shown. The note is now `hidden` where every cell of its ranges is in a hidden row or a hidden column, by the rows and columns the table's regions are made of, as the note of a drop-down list's choices already was; a message for cells of which some are shown is given as shown. On a hidden sheet the note was already `hidden`, as every block of the sheet is; that is unchanged, and now tested. The library's only other attribute note, a picture's alternative text with `ImagesNone`, already carries what is declared of its picture.
  - New `TestValidationMessagesOfHiddenCells` (a hidden row, a hidden column, ranges in both, cells partly hidden, one range hidden and one shown, and the same on a hidden sheet): the cases of hidden rows and columns failed before; the hidden sheet's passed before, and stay as the proof of it.
  - README: also says, as go-fast-core's README now does, that a part of pictures and no text is `part.image_only` whether the pictures have alternative text or not, whatever `Options.Images` is. The code already did so (`TestWordAltTextWithoutPictures`, `TestWorkbookAltTextWithoutPictures`, `TestPresentationAltTextWithoutPictures`, `TestStoredMasterAltTextWithoutPictures`); no code changes for it.
  - Over the corpus with the command, against the main branch, by hash (2,035 development and 515 held-out files, 0 missing), in JSON and in Markdown, each as it is, with `-images none`, with `-cells` and with both: no development file changes in any of the eight forms; 1 held-out `.xls` file changes in JSON, in each of its four forms, and not in Markdown (counted, not looked at). Messages and exit statuses unchanged. The 890 development workbooks have 810 such notes, in 27 files; 1 of them carries `hidden`, as before (no development file has a message whose cells are all in hidden rows or columns).
- **Excel: `part.no_text` does not depend on `Options.Cells`.** A sheet that holds only cells that show nothing (a formula whose result is the empty string, a number its format shows as nothing) had `part.no_text` without the option and lost it with the option, because the sheet then has tables of those cells, all of empty text. The warning states a fact about the text a sheet shows, and an option that adds details does not change it: the sheet now has the warning with the option in exactly the cases it has it without, and the tables of cells that show nothing are given as before. The reader counts the tables of cells that show nothing (`grid.Sheet.Shown` says which they are) and does not take them for text; `part.image_only`, decided at the same place, follows the same rule. The warning's code, severity, empty message and location are unchanged.
  - New `TestNoTextDoesNotDependOnCells` (seven sheets, with and without the option, in a workbook of Excel 97 and later and in one of Excel 5: only cells that show nothing, in one table and in two; no cells; one cell that shows something, apart and in the table of the others; a comment); the three sheets of only cells that show nothing failed before.
  - Over the corpus: 9 sheets of 2 of the 890 development workbooks now have `part.no_text` with `-cells` and did not (474 sheets have it without the option, 465 had it with it, 474 have it now); none of the 221 held-out workbooks changes (92 sheets on both sides).
- **Excel: two malformed forms of a sheet's records are flagged (`input.repaired`).** A `String` record where no formula awaits one (the formula before it states a result that is not text, or has had its `String` record, or there is none; [MS-XLS] 2.4.268 makes it the result of the formula before it), and a record of a cell shorter than the part every record of its kind has (`Number` under 14 bytes, `RK` and `LabelSst` under 10, `MulRk` under 12, `BoolErr` under 8, `Label` and `RString` under 9, or under 8 in a workbook of Excel 5 or 95, `Blank` under 6, `MulBlank` under 8, a `Formula` record under the 14 bytes that hold its cell and its result) were passed over without a word. They are passed over as before, so the text and the tables are unchanged, and each kind is now counted per sheet (`unit.Tally.StrayString`, `ShortCell`) and said once for the document, in the form of the two malformed formula records: "1 String record follows no formula that awaits its result of text: the record gives the result of no cell, and is passed over"; "2 records of cells are shorter than the part every record of their kind has: such a record is passed over, and no cell is read from it". The same with or without `Options.Cells`. Each is a count and not a list, so a file with millions of such records gives the same two warnings. A record that the end of the stream cuts is not counted: the sheet is said to be cut off (`part.failed`), as before. The record of a text that is empty in a workbook of Excel 5 or 95, which is 8 bytes, is whole and is not flagged.
  - New `TestRecordsPassedOverAreFlagged` (fourteen workbooks, with and without `Options.Cells`: a `String` record with no formula before it, after a formula whose result is a number, a truth value, an error or the empty string, and after a formula's own `String` record; a short record of each kind; both on two sheets; Excel 5; whole records and a sheet that breaks off in a record are not flagged; the tables are those of the workbook without the record) and `TestRecordsPassedOverAreCountedNotListed` (200,000 records of each kind: two warnings with the counts, no more warnings or blocks than with two, and under 2,000 allocations); the eleven malformed workbooks and the count failed before.
  - Over the corpus: 1 of the 890 development workbooks gets the new warning, for 1 `Number` record of 10 bytes (a file of LibreOffice's tests made by a fuzzer); none has a `String` record that awaits no formula; none of the 221 held-out workbooks gets either.
  - Checks of the two changes together, against the main branch. Over the corpus with the command, by hash of output, messages and exit status (890 development and 221 held-out workbooks, 0 missing; 863 and 213 give a document, the others are refused on both sides alike), in JSON, in Markdown, in JSON with `-cells` and in JSON with `-cells -spans` (the development files give 476.8 MB, 148.6 MB, 1,489.8 MB and 1,490.8 MB): Markdown, no file changes; JSON, 1 development file, the new `input.repaired`; with `-cells`, and with `-cells -spans`, 3 development files, that one and the 2 with `part.no_text`; no held-out file changes in any form. `FuzzWorkbook` for 5 minutes: 3,306,546 executions, no failure. `BenchmarkLargeXLS`, one run each on a busy machine: 55.3 ms on main, 55.1 ms here, 174 MB allocated on both.
- **Excel: with `Options.Cells`, the blocks a sheet has without the option stand in the same order with it.** With the option, the cells that show nothing and lie outside every table are given as tables of their own; those tables were handed to `grid.Follow` with the others, so a comment, a drop-down list or a validation's message on such a cell followed its table of empty cells and could move before a table it came after without the option: cells that show nothing at A5:A6, a comment on A6 and text at C5 gave `table C5`, `note A6` without the option and `table A5:A6`, `note A6`, `table C5` with it. The notes now follow only the tables of the cells that show something (`grid.Sheet.Shown`), as in go-fast-ooxml (`internal/sml`, `sh.shown`): with the option the same sheet gives `table A5:A6`, `table C5`, `note A6`; only the tables of cells that show nothing are added, each at its place, and nothing else moves.
  - New `TestCellsThatShowNothingMoveNothing` (five layouts, with comments, drop-down lists and validation messages: the blocks without the option are, in order, among those with it, and every other block is a table of cells that show nothing); four of the five failed before.
- **Excel: a link on a cell that shows nothing is in the cell's entry.** With `Options.Cells`, a cell that shows nothing (a formula whose result is the empty string, a number its format shows as nothing) has an entry in `Table.Cells`; the entry was built without the cell's link, so with `Options.Spans` too the link of such a cell was lost, where the link of a cell with text is in its entry. The entry now has it (`Href`), under the same two options as in go-fast-ooxml (`Options.Cells` gives the entry, `Options.Spans` the link), in a table of cells with text and in a table of cells that show nothing, and its length is taken from the text budget with the rest of the entry. A cell that shows nothing and has a link and nothing else (an empty cell, text that is empty) has no entry, as before and as in go-fast-ooxml; in go-fast-odf a link is a span of a cell's text, so a cell that shows nothing has none.
  - New `TestLinkOfCellThatShowsNothing` (the four combinations of the two options; a link of one cell, of a place in the workbook, of a range kept as a range; a link on an empty cell) and `TestLinkOfCellThatShowsNothingIsCharged` (the least budget that holds the sheet is larger by the link's length); both failed before.
- **Excel: two malformed forms of a formula's record are flagged (`input.repaired`), and the cell keeps its formula with `Options.Cells`.** A `Formula` record that states a result of text (`FormulaValue` with `fExprO` 0xFFFF and a first byte of 0) with no `String` record after it, and one whose first byte is other than 0 to 3, were dropped without a word: no cell, no formula, no warning. Both break [MS-XLS] 2.5.133. Each is now read as written and counted by kind in the document's `input.repaired` ("2 formulas state a result of text and no String record follows them: the file gives no result for such a cell, which is read as showing nothing"; "1 formula states a result of no kind the format has (a number, text, a truth value, an error or the empty string): ..."), the same with or without `Options.Cells`, in the form of the count of cells written twice (severity `warning`, one warning for the document). The file states no result, and none is made up: the cell shows nothing, and with `Options.Cells` it keeps its formula in an entry with no type and no value, in the table around it or in a table of cells that show nothing; where the formula cannot be read back either, there is no entry. A `String` record is missing where the next `Formula` record or the end of the sheet comes first; a sheet that breaks off after the formula is said to be cut off, as before, and not to lack the record. The same for the records Excel 3 and 4 numbered (0x0206, 0x0406) and in a workbook of Excel 5 or 95, which share the code.
  - New `TestFormulaWithNoResultThatCanBeRead` (twelve workbooks, with and without `Options.Cells`: each kind, at the end of a sheet, with a shared formula that comes and one that does not, on two sheets, in the three record numbers and in Excel 5; results the format has and a sheet that breaks off are not flagged); the ten malformed ones failed before.
  - Checks of the three changes together, against the main branch. Over the corpus with the command, by hash (2,035 development and 515 held-out files, 0 missing; 1,959 and 490 give a document, the others are refused on both sides alike), in JSON, in Markdown, in JSON with `-cells` and in JSON with `-cells -spans` (the flags take effect: the development files give 550.9 MB, 169.7 MB, 1,601.0 MB and 1,605.9 MB): no file changes in any of the four forms, development or held-out, in output, messages or exit status. No file of the corpus has a note on a cell that only a table of cells that show nothing holds and that moved, a link on a cell that shows nothing, or either malformed formula record: none of the 890 development workbooks (nor of the 221 held-out ones) gets the new `input.repaired`, so the three changes rest on the built workbooks of their tests. Nor does any development workbook have a `String` record where none is expected, or one that follows its formula after another cell's record (counted with a build made for the count). `FuzzWorkbook` for 10 minutes: 8,218,165 executions, no failure. `BenchmarkLargeXLS`, one run each on a busy machine: 56.1 ms on main, 53.5 ms here, 174 MB allocated on both.
- **The warning of the limit on cells names its field**, as those of the limits on text and on decoded bytes do: "the limit on the number of cells (Extractor.MaxCells) was reached". The line on standard error for such a file can then name the option that raises it, `-max-cells`. The text of that `limit.exceeded` changes; its code and the document do not.
- **A chart whose cells are cut while they are read says so.** At most 2,097,152 cells are kept for one chart: those of a Microsoft Graph datasheet, and those its series name, looked up in their sheet. The cells past them were left out with no warning, unless the chart's table met its own bound too; the chart is now cut with `limit.exceeded`, "charts holding more than 2097152 points were cut there", once for the chart. A datasheet of 2,100 rows and 1,024 columns lost 52 rows, and a series of 9,000 values given as the last of 256 columns lost 808 of them.
  - New `TestChartCellsBound`; it failed before the change.
- **Pins go-fast-core v0.8.0 (from v0.7.2): Markdown keeps every list item an item and a footnote a paragraph, a table with no text is left out of Markdown and text, a hidden sheet's reason covers its whole table, and a name keeps the white space it states.** No code of the library changes for it, and no test expected the old output: the suite passes as it was. What go-fast-core v0.8.0 changes in what the library gives: in Markdown, a list item whose marker Markdown does not read as one begins a bullet item with it (`- (a) For the purposes of this section` where it was `(a) For the purposes of this section`, run on into the item before), and a nested item is written under the nearest item above it, at the column of that item's text (CORE-R8); a footnote is a paragraph that begins `\[^1]: `, not a footnote definition, which renderers drop when nothing refers to it (CORE-R3); a line that begins `<` or `[` as an HTML block or a link definition would is escaped (`\<record>.value`, CORE-R2); a table whose cells hold no text is left out of Markdown and text. In JSON, a table of a hidden sheet that also has a hidden row or column has a region over the whole table before the narrower ones (CORE-R1), and a chart's title, an axis title, a sheet's or a table cell's text that go through `clean.Label` keep their runs of white space (`Times  ANDA` where it was `Times ANDA`, CORE-R9).
  - Over the corpus with the command, against the main branch, by hash, 0 files missing (2,035 development files; 515 held-out files run, hashed and counted, not looked at); exit statuses and messages the same in every file. JSON: 11 development files change (4 `.ppt`, 7 `.xls`) and 1 held-out file: 4 by the region over a hidden sheet's whole table (CORE-R1: `46250.xls`, `57231_MixedGasReport.xls`, `59858.xls`, and a workbook embedded in `003661.ppt`) and 7 by white space kept (CORE-R9: `000982.ppt`, `002423.ppt`, `003396.ppt`, `003993.xls`, `44d843c3b4553b1c.xls`, `CVE-2015-2523-1.xls`, `12843-1.xls`), as go-fast-core's changelog counts them for this library (11 and 1). Markdown: 327 development files change (141 `.doc`, 179 `.ppt`, 1 `.pps`, 6 `.xls`) and 77 held-out files (33 `.doc`, 42 `.ppt`, 2 `.xls`). In the development files, every changed line is one of: a list item (CORE-R8, 263 files, 8,959 lines), a footnote (CORE-R3, 63 files, 1,901 lines), an escaped start of line (CORE-R2, 17 files), a table with no text left out (3 files), white space kept in a name (CORE-R9, 5 files); 322 files change by the first three and 5 only by the last two. go-fast-core's changelog counts for this library 324 development and 75 held-out files by its Markdown changes and 3 and 2 by tables with no text: 327 and 77 together, as measured here.
- **The label of a Word list item that numbers in a language's words is written in the language the file states for it** (README, "Word documents"; go-fast-core v0.8.0's `numbering.Lists.Language`). The formats `ordinal`, `cardinalText` and `ordinalText` (MSONFC 5, 6 and 7) were written in English whatever the language: `1st`, `One`, `First` in a French document. They are now `1er`, `Un`, `Premier` where the label's language is French, and in English for every other language and for none, as before (go-fast-core writes these two). The language is the first stated of: the level's own, in the character properties of its number (`LVL.grpprlChpx`, [MS-DOC] 2.4.6.3); the paragraph mark's, by its own properties, its character style and its paragraph's style with the styles under it ([MS-DOC] 2.4.6.6); the paragraph style the level belongs to (`LSTF.rgistdPara`). It is stated by `sprmCRgLid0_80` and `sprmCRgLid0` ([MS-DOC] 2.6.1), a language identifier read by the table of [MS-LCID] 2.2 (`0x040C` `fr-FR`, `0x0C0C` `fr-CA`; a French identifier the table does not name is `fr`; `0x0400` and any other the table does not name state none). This is the order go-fast-ooxml and go-fast-rtf take the language in, with one difference the format forces, written in the README and in `labelLanguage`'s doc: a .doc file has no language of the document under its styles ([MS-DOC] 2.6.1: "By default, the text language is undefined"), and the language identifier in the file's header is that of the program that wrote the file, not of its text, so it is not taken. Nothing is guessed from the text. The lists of Word 6 and 95 are numbered here in digits, roman numerals and letters only, which no language changes: nothing changes for them.
  - New `TestWordListLabelLanguage` (French by the style, as Word 97 and as Word 2000 state it; French of Canada, of no region, and an identifier the table does not name; German, no language, text that is not checked; the mark's own language, its character style's, a style based on Normal, the text's language which is not the mark's; the level's own language before the mark's; the level's style after it; the formats that are no language's) and `TestLidTag`. The French cases failed before; the cases in another language and with no language give the English labels they gave, which is what go-fast-core writes for them.
  - Over the corpus with the command, against the pin alone, by hash (2,035 development and 515 held-out files, 0 missing), in JSON and in Markdown: nothing changes, in output, messages or exit statuses. Of the 228 development `.doc` files with list items, 227 state a language in their Normal style and 2 have a level in one of the three formats, both in English of the United Kingdom (in one of them the Normal style is German and the items' marks English).
- **With `ImagesNone`, a picture's alternative text is kept as a note where the picture stood** (go-fast-core v0.8.0's rule for every library: its README, "The model", `note` types, `Options` and `ImagesNone`; README, "Without pictures"). `ImagesNone` gave no block for a picture, and its alternative text, text its author wrote, was lost. It now gives a `note` with `type` `attribute`, the text, and `attribute` `wzDescription`, the name the three formats give it (the property of the shape that shows the picture, [MS-ODRAW] 2.3.4.3), where the `image` block stands with pictures: in a Word document among the blocks of its paragraph, for a picture in the line of the text and for a shape anchored there, in a header, a note or a text box as in the body; on a sheet at the picture's cell; on a slide with the shape's box and record, a master's picture on each slide that shows it and an unused master's in the stored part. The note carries what the file declares of the picture, as its `image` block does with pictures: the note of a picture the file declares hidden is `hidden` (for every library). It carries nothing else of the picture: no link address, name or size, and not the number of the document of the embedded object it shows (`child`); in the stored part it is marked as every block there is (`stored`, `name`). A picture whose alternative text is empty or white space alone gives no note. With pictures (`ImagesMeta`, `ImagesData`) nothing changes. The command's `-images none` says so in its help.
  - **A part of pictures and no text is `part.image_only` with `ImagesNone` too, also the stored part.** The notes of alternative text stand for the pictures and are not counted as text there; and an unused master of pictures alone, given in the stored part (`Options.UnusedMasters`), was `part.no_text` with `ImagesNone`, as the stored part was not told of pictures left out.
  - **Word: two paragraphs of code with a picture between them stay two blocks with `ImagesNone`.** They were joined into one, as nothing stood between them, where a reading with pictures gives two: the other blocks of a document no longer depend on whether its pictures are asked for. Found by the new test over the corpus in 1 held-out file (counted, not looked at) and no development file.
  - New `TestWordAltTextWithoutPictures`, `TestWorkbookAltTextWithoutPictures`, `TestPresentationAltTextWithoutPictures` and `TestStoredMasterAltTextWithoutPictures` (the note at the picture's place, once, with what is declared of it; no note for a picture with no alternative text; the other blocks as with pictures; `part.image_only` either way), which failed before, and `TestAltTextWithoutPicturesOverTheCorpus`: every file of the corpus read with pictures and without gives the same blocks but for the pictures (2,550 files, 2,449 read; 90 have pictures with alternative text, 400 notes; of them 0 of the 346 in the development files and 3 of the 54 in the held-out files carry `hidden`). `TestWordObjectPictureNamesChild` also reads without pictures: the notes name no child, and the children are there. `FuzzWord`, `FuzzWorkbook` and `FuzzPresentation` now read each input without pictures too and check the same, and that a note carries nothing but its two attributes; `FuzzWord` has a new seed, a list numbered in French words with a shape that has alternative text.
  - Over the corpus with the command, against the pin alone, by hash (2,035 development and 515 held-out files, 0 missing): without `-images none` nothing changes, in JSON or in Markdown. With `-images none`, 75 development files change in JSON and in Markdown (26 `.doc`, 31 `.ppt`, 1 `.pps`, 17 `.xls`) and 18 held-out files (7 `.doc`, 4 `.ppt`, 7 `.xls`); in the development files the whole change is 354 notes of alternative text (82 in `.doc`, 166 in `.ppt`, 6 in `.pps`, 100 in `.xls`; in 2 files only in embedded files the command reads), and nothing else differs. Messages and exit statuses unchanged.
- **Word: a control character in a numbered list level's label is left out of the marker and counted.** A level's label (the template of `LVL.xst`) was written into the marker as the file holds it, and a control character in it (U+0080, a vertical tab) made the document one `Validate` refuses: "marker contains control character U+0080". Found by `FuzzWord` in this round; the main branch does the same. A control character is no text, in a label as in a paragraph: it is left out, and counted in the part's `text.control_characters_removed` with those of the text. A tab and a line end are kept, as before; a bullet's character is a code of its font, read as before.
  - New `TestWordListLabelControlCharacters`, which failed before, and the input `FuzzWord` found, kept among its seeds. `FuzzWord` then ran its 10 minutes (15,021,421 executions) with no failure.
  - Over the corpus with the command, against the three changes above, by hash (2,035 development and 515 held-out files, 0 missing), in JSON and in Markdown: no development file changes; 1 held-out `.doc` file changes in JSON and not in Markdown (counted, not looked at). Messages and exit statuses unchanged.
- **Pins go-fast-core v0.8.1 (from v0.8.0).** Nothing the library gives changes by it: v0.8.1 is documentation, a faster check for duplicate attributes in `xmlscan`, and the new package `langid`, which the next entry takes up. No code of the library changes for the pin and no test expected anything else: the suite passes as it was.
  - Over the corpus with the command built at the main branch and at the pin, by hash of what it writes, its messages and its exit status, in JSON and in Markdown, 0 files missing: 2,013 development files and 515 held-out files (run, hashed and counted, not looked at), of which 2,427 are read and 101 refused (76 and 25) by both. 0 files change, in either format, in either set.
- **A language identifier of a .doc file is read by go-fast-core's `langid`, the one table of [MS-LCID] 2.2 that go-fast-rtf reads too; the library's own table is gone** (README, "Word documents"; `langid.Tag`, go-fast-core v0.8.1). The library had a table of its own of 410 identifiers (`lidTags`, with `lidTag` and `lidFrench`, in `internal/doc/lang.go`), and go-fast-rtf another, so the two could name different languages for the same identifier. Both now call `langid.Tag`, in the same way: 0 and `0x0400` state no language, and an identifier `langid` gives no tag has none; nothing is made up for it. The language is read for one thing, the label of a list item that numbers in a language's words (`1er`, `Un`, `Premier`), and whether it is French is decided from the tag by go-fast-core's `numbering`, as before (`fr-CA` and `fr-015` are French). No label changes: of the 65,536 identifiers, none is French by one table and not by the other.
  - What reads otherwise, of all identifiers of 16 bits: 8,429, none of which loses its tag. Two had another tag: `0x040A`, `es-ES_tradnl` before (which is not a language tag) and `es-ES` now, and `0xE40C`, `fr` before and `fr-015` now, the name of the row the specification marks reserved. 8,427 had no tag and have one: the rows the specification marks reserved and names, which the library's table left out (`0x2409` is `en-029`), the three pseudo-locales, and the identifiers the table does not name, which are named by their primary language where the table has one language under it (`0x7C09` is `en`), the rule the library had for French alone.
  - `TestLidTag` asks `langid.Tag` and expects the new tag for four identifiers: `0x040A` `es-ES` (was `es-ES_tradnl`), `0xE40C` `fr-015` (was `fr`), `0x7C09` `en` (was none), `0x2409` `en-029` (was none); the other fourteen are as they were. Where it counted the French entries of the library's table (16 of 410), it now goes over every identifier of 16 bits: the French ones are those whose primary language is `0x0C` and no other, 17 named by the table (the 16, and `0xE40C`) and 47 that are `fr`. `TestWordListLabelLanguage` is unchanged and passes.
  - Over the corpus as for the pin, against the main branch: 2,013 development files and 515 held-out files, 0 missing, JSON and Markdown; 0 files change. `BenchmarkLargeDOC`, `BenchmarkLargeXLS` and `BenchmarkLargePPT` (GOMAXPROCS=4, two runs of 5 on each side, on a machine shared with other work): 73.3 and 74.5 ms at the main branch, 74.7 and 75.5 ms here; 60.0 and 65.7 ms, 58.6 and 59.9 ms; 12.0 and 12.0 ms, 11.6 and 12.0 ms: no difference beyond that between two runs, with the same allocations (for `large.doc`, 42,509 here, 42,509 and 42,510 at the main branch). The command is 13,126,703 bytes, 13,138,839 at the main branch (linux/amd64).
- **Word: ligatures in a list label are written as letters.** A level of a list whose label holds a presentation-form ligature (U+FB00 to U+FB06) beside its number gave a `Marker` with the ligature in it, where go-fast-core's model has every marker with its ligatures written as their letters, as the text of the paragraph already was; the document did not pass `Validate` (found by `FuzzWord`). The label's characters are now written as letters where the level is read (the `xst` of an `LVL`, [MS-DOC]), once for every list item, numbered heading and label in a table cell that the level labels, an override's own level included. A bullet was never written as a ligature (go-fast-core's `label.Bullet`), and the labels of Word 6/95 lists are bytes of a Windows code page, none of which has these characters; a footnote's marker is a number. Neither changes.
  - New `TestWordListLabelLigatures` (a numbered item, a numbered heading and a bullet); it failed before the change. The input the fuzzer found is kept as a seed of `FuzzWord`.
  - Over the corpus with the command, against the main branch, by hash (2,035 development and 515 held-out files, 0 missing), in JSON and in Markdown: no file changes in either set. No file of the corpus has a ligature in a list label.
- **Word: a packed date that is not a date is kept as written and flagged.** The date of a comment and of a tracked deletion is a date and time packed in 32 bits (DTTM, [MS-DOC] 2.9.52). One with a month 0 or 13, an hour past 23 or a minute past 59 was dropped with nothing said, and one whose day its month does not have was made into another date (31 February 2024 gave `2024-03-02T10:00:00`). Now, as go-fast-rtf reads the same packed dates of an RTF file: zero is no date, and nothing is said, as before; any other that is not a date is not made into another date and not dropped: the note's `Attrs["date"]` holds the number as written (`130218624`), and `input.repaired` (info) on the body gives the number of such notes, in go-fast-rtf's words: "2 dates of comments or of tracked deletions are not dates that can be read; they are kept as written in the notes' Attrs["date"]" (for the notes of building blocks, on the stored part). A date that is a date is given as before.
  - New `TestNoteDates` (a comment and a tracked deletion: a date, zero, 31 February, 29 February of a year that has none, month 13, month 0, hour 25, minute 60; both in one document, the count in the singular and the plural); it failed before the change.
  - Over the corpus: the 736 development Word files hold 1,603 packed dates of comments and tracked deletions (in 32 files): 1,593 are dates, 10 are zero, none is anything else and none was rolled over. The 193 held-out ones hold 299: 6 dates, 293 zero, no other.
- **PowerPoint: a comment's date that is not a date is kept as written and flagged.** The date of a comment on a slide is eight numbers of 16 bits (year, month, day of the week, day, hour, minute, second, thousandths). One outside the ranges was dropped with nothing said, and one whose day its month does not have was given as a date there is not (`2024-02-31T10:00:00`). Now all zero is no date, and nothing is said; any other that is not a date (a year before 1601 or past 9999, a month 0 or 13, a day its month does not have, an hour past 23, a minute or a second past 59) is kept as written in the note's `Attrs["date"]`, the eight numbers in decimal in the order of the file (`2024 2 0 31 10 0 0 0`), and `input.repaired` (info) on the slide gives the number of such notes ("1 date of a comment is not a date that can be read; it is kept as written in the note's Attrs["date"]").
  - New `TestSlideCommentDates`; it failed before the change.
  - Over the corpus: none of the 409 development and 101 held-out presentations has a comment with a date, so nothing of theirs changes.
- **Properties: a date that is not a date that can be read is kept as written and flagged.** A creation or saved date of the summary information kept as a FILETIME past the year 9999, or as a count of days (VT_DATE) outside the years 100 to 9999 or not a number, filled nothing and nothing was said. A FILETIME of zero is still no date, silently. Any other that cannot be read fills no field and is now kept as written, the number in decimal, in `Metadata.Extra` under the key go-fast-ooxml keeps the same date under (`created`, `modified`), and said in `input.repaired` (info) in the words of go-fast-ooxml, go-fast-odf, go-fast-pdf and go-fast-rtf: "the PIDSI_CREATE_DTM of the summary information is not a date that can be read; it is kept as written in Metadata.Extra["created"]" (the saved date is the PIDSI_LASTSAVE_DTM). A custom property's date that cannot be read had an empty value in its block: it is the number as written there too, and `input.repaired` gives the number of such properties ("1 date of a custom property is not a date that can be read; it is kept as written in the property's block").
  - New `TestPropertyDates`; it failed before the change.
  - Over the corpus: the development files hold 4,299 creation and saved dates: 4,128 are dates, 171 are zero, none is anything else; their 18 custom properties with a date are all dates. The held-out files hold 1,054: 1,024 dates, 29 zero, and 1 that cannot be read, in 1 file, which now has it in `Metadata.Extra` with the warning. No property of either set is a VT_DATE.
- **Excel: a date of a pivot cache that is not a date is not rolled over into another.** A date of a cache whose source is gone (`SXDtr`: year, month, day, hour, minute, second) was written with whatever date its numbers add up to: a month 13 became January of the next year, 31 February became 2 March. One that is not a date that can be read (a year 0 or past 9999, a month 0 or 13, a day its month does not have, an hour past 23, a minute or a second past 59) is now kept as written in its cell, the six numbers in decimal in the order of the file (`2024 2 31 10 0 0`), and `input.repaired` (info) on the stored part gives the number of such dates ("2 dates of pivot caches are not dates that can be read; they are kept as written in the caches' tables"). A time alone, which the file keeps on day 0 of January 1900, is read as before.
  - New `TestPivotCacheDates`; it failed before the change.
  - Over the corpus: the caches read hold 1,936 dates in the development workbooks (1,168 dates, 768 times alone) and 1,168 in the held-out ones, all dates: nothing of theirs changes.
  - Checks of the four changes together, against the main branch. Over the corpus with the command, by hash of output, messages and exit status (2,035 development and 515 held-out files, 0 missing; 1,959 and 490 give a document, the others are refused on both sides alike), in JSON and in Markdown (the development files give 550.9 MB and 169.7 MB): no development file changes in either form; 1 held-out file changes in JSON, the one with the creation or saved date that cannot be read (264 bytes more), and none in Markdown. Under the race detector, the root package with the corpus and the readers' packages pass. Fuzzing for 3 minutes each, no failure: `FuzzWord` 4,190,648 executions, `FuzzPresentation` 5,775,804, `FuzzWorkbook` 2,002,017, `FuzzRead` of the property sets 31,248,185. One run each on a busy machine, main then here: `BenchmarkLargeDOC` 68.8 ms and 69.0 ms (74.4 MB and 42,509 allocations on both), `BenchmarkLargeXLS` 50.6 ms and 53.8 ms (174.7 MB and 174.6 MB), `BenchmarkLargePPT` 9.3 ms and 8.9 ms (48.4 MB and 235,207 allocations on both).
- **A failed read reports its cause and `ErrMalformed`.** When the input cannot be read (a disk or a connection that fails), `errors.Is` and `errors.As` find the reader's own error in the error `Extract` returns, beside `gofastcore.ErrMalformed`; it was the reader's error alone where the first 512 bytes could not be read, and `ErrMalformed` alone, with the reader's error in the message only, after them. The message is the same, with "malformed input" after it where it was the reader's error alone. When the read fails because the context is done, the error is the context's alone; it could be `ErrMalformed`. It is so in every library of the series.
  - A file whose first sector of the document's stream could not be read was refused with `ErrUnsupported`, as one of a version that is not read; it is now this error.
  - A read that fails once the document's stream is read is damage to what it was in, as before: what was read is given, with a warning.
  - New `TestReadError`; it failed before the change.
- **A chart's table that is cut says so.** A workbook chart's table over the bound on its cells (2,097,152) was cut with no warning; it is now `limit.exceeded`, "charts holding more than 2097152 points were cut there", as in go-fast-ooxml. A chart is counted once, where each of its series that met the bound was counted.
- **Pins go-fast-core v0.10.0 (from v0.9.2)**, which brings the default limit on text that grows with the size of the file, `Document.WriteJSON`, and the command's options in the line on standard error. What each changes here is said in an entry of its own.
- **Pins go-fast-core v0.9.2 (from v0.8.1).** v0.9.0 reads a code point from U+0080 to U+009F as the windows-1252 character of its value (`text.c1_read_as_windows_1252`), flags a label number written in decimal for a numbering format not known (`text.numbering_format_unknown`), bounds a name on the bytes written, adds `PathEscape` for a name with a control character, the stored kind `outside_parts`, and reads more cut zip archives; v0.9.1 gives a table's rows and its cells' details a cost in the text limit (`RowCost`, `DetailCost`), names Word's numbering codes once for every library (`numbering.FormatOfCode`) and has the white space of text not yet cleaned (`clean.TrimSpace`); v0.9.2 changes only the test package `limittest`, which now measures under the collector's default settings whatever `GOGC` and `GOMEMLIMIT` are set. The next four entries take up the first four of v0.9.0, the one after them the cost of rows and details, and the rest what was owed with the pin. The stored kind and the zip archives do not reach this library: it reads no multipart message, and no zip archive (a compound file only; a zip archive is refused by its first bytes, and an embedded file is handed on as its bytes).
- **A code point from U+0080 to U+009F is read as the windows-1252 character it stands for, and is no longer removed** (go-fast-core's rule for the series; README, Warnings). A Word document's reader removed every such code point itself, before go-fast-core saw the text, and counted it in `text.control_characters_removed`, and read U+0085 as a line feed; a presentation's left them out and counted nothing; a workbook's handed them to go-fast-core, which removed them. The 27 that windows-1252 defines are now read as that character (U+0092 the right single quotation mark, U+0085 the ellipsis, which is not white space and not a line end), the five it leaves undefined (U+0081, U+008D, U+008F, U+0090, U+009D) are written as U+FFFD so that the place shows, and none is removed; go-fast-core's `blocktext` and `clean` do it, as in every library. The C0 controls and U+007F are removed and counted as before.
  - **Which input changes.** A character of two bytes with such a value (a Word 97 to 2003 document's text, a presentation's `TextCharsAtom`, a workbook's string), the low byte of one (a presentation's `TextBytesAtom`, a workbook's string of one byte to a character), a byte a code page gives no character (a Word 6/95 document's text, a property's value, the code of a VBA module), and, in a Word 97 to 2003 document's text of one byte to a character, the five bytes windows-1252 leaves undefined, now U+FFFD where they were removed. **What does not change:** a byte 0x80 to 0x9F of a Word document's text of one byte to a character that windows-1252 gives a character was that character and still is, and is not counted: it is what the file holds ([MS-DOC] 2.9.73). The reader's own table of those bytes, and the equation reader's, are go-fast-core's `charset.C1`.
  - **New warning `text.c1_read_as_windows_1252`** (severity `warning`), with both counts, worded by go-fast-core's `C1ReadAsWindows1252Message`; `text.control_characters_removed` is worded by `ControlCharactersRemovedMessage` and no longer counts these code points. Its message changes for it: "7" on a part is "7 control characters with no meaning as text were removed from the text", "1 in document properties" is "1 control character with no meaning as text was removed from the document properties", and "16 in shared strings and sheet names" ends "from the shared strings and the sheets' names", the words go-fast-ooxml says the same things in. Both are raised where they were: on the part for its text, on the document for the properties and a workbook's shared strings.
  - **Names and values that were cleaned and not counted are counted**, as go-fast-ooxml counts them: with the text of their part where the reader of the text gives them (a bookmark's name, a form field's name and entries, alternative text, the author of a comment, the name of a master no slide follows), else as "names and values" on the part that gives them (a document variable, a macro's name, a defined name and its formula, a pivot cache's items) or on the document (a number format's code, an external workbook's sheet names and names). 15 development files have a `text.control_characters_removed` for names and values, for control characters that were removed before with nothing said: the bytes before a defined name in 13 workbooks ("\x04\x15\x00__123Graph_A...", names another program wrote), the values of document variables in one Word document, and one workbook made to break readers.
  - **Word 6/95: the text after the last paragraph mark** is given as a paragraph, and what cleaning did to it was never counted; it is counted where the paragraph is given.
  - **Only text that is given is counted, where it is given** (go-fast-odf's rule; README, Warnings). Text a limit leaves out was counted: a paragraph that did not fit, the rows of a table past the cut, the cells of a sheet no table gives. Now it is not, in any of the three formats, and of a text cut at its bound only the part given is (below).
    - A list level's label is cleaned where the level is read, and what cleaning did to it is counted for each label given that is written from it, as go-fast-rtf counts: a level no item shows, and an item that gives no block, count nothing. It was counted once for the level, and the control characters left out of a label were too: a list of 40 items whose label has one now says 40. The name of the author of a Word 6/95 comment is counted with the comment it is given on, as the Word 97 reader counts it: an author the file lists who wrote no comment raised a count.
    - A workbook's shared strings, and the sheets' names and names of an external workbook, were counted where they are read; each is now counted once for the document, where a cell or a formula that is given first gives it. What a chart takes from cells is counted with the cells.
    - Counted now and not before: the text a slide takes from its master, on each slide that gives it; the names of a pivot cache's fields, with its rows.
    - Counted though the blocks may not hold it: text cleaning left nothing of; a number format's code, where the formats are read; a custom property, when the file is opened, as go-fast-ooxml counts it; the texts of a chart that gives a block, where the limit cuts its table.
  - **Word 6/95: a label of text in a table cell** was given as it is stored; it is cleaned as the cell's text and a label in the body are.
  - **Not counted**, though read by the same rule: a name or an address kept through go-fast-core's bounded functions alone (`clean.Label`, `clean.Name`, `clean.Address`), which give no count: the name of a stream or a storage in a message, of an embedded file, of a slide's table, the address a shape of a slide or a field of a Word document links to (README, Warnings).
  - **Text is trimmed as go-fast-core's text conventions say**, not as Unicode does, where it is trimmed before it is cleaned (the code of a field, a label of a Word 6/95 list, a style's name): U+0085 at its ends is kept, by go-fast-core's `clean.TrimSpace`.
  - **A field's code and a formula are bounded as they are given.** A field's code is cut at 65,536 bytes and a formula longer than 32 KiB is not read back; both bounds were applied to the bytes read, and a code point from U+0080 to U+009F, two bytes read, is three written, so that either could be given half as long again as its bound. The code is cut at the bound as given, at a character's end, and counted as cut; the formula is not read back. The other bounds on names are go-fast-core's, on the bytes written. A property's value (65,536 bytes) and a Word 6/95 field's code were bounded on the bytes the file stores alone, and a custom property's name, cut on the text given, was counted whole: all three are bounded as stored and then as given, by go-fast-ooxml's `warn.CleanBounded` (the same file), and only the part given is counted. A Word 97 field's code whose last character passes the bound was cut before it with nothing said; it is now said to be cut.
  - **Measured** with the command against the main branch over the 2,035 development files and the 6 generated ones (0 missing; the learning set of the shared corpus holds no compound file), in JSON, JSON with spans, cells and unused masters, Markdown, Markdown with stored data, headers, locations and part markers, and text, by hash, exit status and message; 1,965 are read and 76 refused on both sides. 27 files change by this entry: 6 have the new warning, 77 code points in all (7 read as characters in 2 files, 70 replaced by U+FFFD in 5), 15 have the new count of names and values, and the others the new words of a message. The text of 6 files changes (Markdown and text too): in a workbook four cells that began with U+009F begin "Ÿ" where it was removed; five Word documents whose text is not text (bytes of the file's own structures, in files made to break readers or damaged) have U+FFFD at each undefined byte where it was removed. In every other development file, the quotation marks, dashes and ellipses of English and French text are bytes windows-1252 defines or characters above U+009F, and nothing changes. No character of the old text or Markdown output is missing from the new, in any file. Of the 515 held-out files (run, hashed and counted, not looked at), 13 change by this entry, 6 with the new warning (2,590 code points read as characters, 1,794 replaced); the text and Markdown outputs of 5 change, and in one of them a part has one block more than it had. Counting a label for each label given changes no development file and one held-out file, in JSON alone: built without that one change, the library gives that file's earlier output. (A synthetic document of three items whose level's label has a U+0092 says 3 characters where it said 1, with the same text; one whose level no item shows says nothing where it said 1; `TestWordListLabelControlCharacters` pins the rule.) Not counting what is not given changes 4 development files at the default limits and 19 at `-max-text-bytes 20000`, in their JSON; of the held-out files none at the default limits and 8 at 20,000. In each the warnings alone change, by the counts of `text.control_characters_removed` and `text.c1_read_as_windows_1252`; every block and property is the same. Bounding a property as given changes no development file; one held-out file no longer says that a property's value was cut, of a value the library does not give.
  - New `TestWordC1ReadAsWindows1252`, `TestWordNarrowBytes`, `TestWordC1EveryPlace`, `TestWord6C1`, `TestExcelC1ReadAsWindows1252`, `TestPowerPointC1ReadAsWindows1252`, `TestU0085IsNotWhiteSpace`, `TestWord6AuthorCountedWhereGiven`, `TestFieldCodeBoundIsOfTheCodeGiven`, `TestFormulaBoundIsOfTheFormulaGiven`, `TestCleaningCountsTextGiven` (a document of each format, Word 6 among them, under a range of limits, with one worker and four: what is counted is what the blocks hold), `TestExcelSharedTextCountedOnceWhereGiven`, `TestFieldCodeCutIsNotCounted`, `TestFieldCodeCutInACharacter`, `TestPropertyBoundsAreOfTheTextGiven`, `TestWord6CellLabelCleaned`; they failed before the change. `TestWordOtherLineEnds`, `TestWordListLabelControlCharacters`, `TestMasterActionTargets` and `TestMetadata` expect the new rule and the new words.
- **A cut name is counted as it is written.** A name, a label or an address longer than its bound is cut and counted (`limit.exceeded`, "names longer than 4095 bytes were cut there", with the bytes left out). The count was made on the bytes read: a name of code points from U+0080 to U+009F, written half as long again as read, was cut and not counted, and a name whose bytes past the bound are control characters, which cleaning removes, was counted and not cut. A name is now counted exactly where go-fast-core cut it (`clean.NameCut`, `LabelCut`, `AddressCut`), with the bytes left out of the name as written (`clean.Bounded`), as go-fast-ooxml counts; a custom property's name likewise.
  - **The text budget counts text as it is written: nothing changes.** Every charge of `Limits.MaxTextBytes` is made with a block's text as it is given, a cell's as it is kept, or the paragraph being built, which go-fast-core's `blocktext` gives as written.
  - New `TestCutNamesCountedAsWritten` (go-fast-ooxml's); it failed before the change. New `TestTextBudgetCountsTextAsWritten` (go-fast-rtf's, for a Word document, a workbook and a presentation of such code points: under every budget from 1 byte to the whole document the blocks cost no more than the budget, and `limit.exceeded` is raised exactly when something is left out) and `TestLostCarriesWhatCleaningCounted`.
- **A label number written in decimal because its numbering format is not known is flagged** (`text.numbering_format_unknown`, severity `warning`, worded by go-fast-core's `numbering.UnknownFormats` as in every library; README, Word documents and Warnings). A level's format code was named for go-fast-core's `numbering` for 12 codes, and every other code was named `decimal`: the third item of a list numbered in Hebrew letters has the label "3.", and nothing said that the document shows a letter there. Each code is now named by go-fast-core's `numbering.FormatOfCode`, as [MS-OSHARED] 2.2.1.3 (MSONFC) names it, by the name of ST_NumberFormat a .docx file writes for the same format (45 is `hebrew1`), and a code that table does not have is `nfc` and the code (`nfc60`); go-fast-rtf names the codes of an RTF file by the same function, and this library has no table of its own. The labels written are the same. The numbers written in decimal for a format `numbering` does not write are counted by the format's name, for the labels given only (not for an empty item, which gives no block), on the body, or on the stored part for a template's building blocks.
  - **The number of a footnote or an endnote** in such a format is counted too, for the notes given. A note format's code is read whole, two bytes; its low byte alone was read.
  - Over the development files: 5 Word documents have the warning (20 label numbers each in `ideographTraditional`, `ideographZodiac` and `ideographLegalTraditional`, 2 in `japaneseCounting`, 1 in `hindiVowels`), and nothing else of them changes; 1 held-out file has it.
  - New `TestNumberingFormatUnknown` (a known format and a bullet say nothing; one format, two in one label, labels not given, a code with no name, a label in a table cell) and `TestNoteNumberFormats`; they failed before the change.
- **A table's rows and its cells' details take room in the text limit** (`Limits.MaxTextBytes`; go-fast-core's rule since v0.9.1, README, Warnings). A table took 128 bytes (`BlockCost`) and 16 for each cell (`CellCost`) besides its text, so a row took nothing of its own and neither did a cell's detail (`Table.Cells`, with `Options.Cells`), which hold more than a cell does. A table now takes `BlockCost`, `RowCost` (48) for each row, `CellCost` for each cell, `DetailCost` (24) for each cell that has a detail, and its text and the strings of its details, in every reader: a Word document's and a Word 6/95 document's tables, a slide's, a sheet's, a chart's and a pivot cache's, and what a Word table gives back for the rows a bound on its cells leaves out. `internal/warn`'s `RowFit`, `FitRows` and `RowsCost` are go-fast-ooxml's.
  - **Only a document that reaches the limit changes**, and it is cut earlier: rows of 5 cells of 10 bytes take 178 bytes where they took 130. At the default limit (256 MiB) no development file changes by this.
  - **A sheet's rows are read while the limit has room for them, their cells and their details**, not for their text alone (a row of the sheet counted as a row of one table). The rows were read while their text had room and the tables then took the whole limit; now the reading stops where the tables will, and the blocks made after a table (the lines above or beside it) have the room that is left. A table that has every row read says "reading stopped inside a table, which has its rows up to row N" where it said "the table is cut off after its row N".
  - **What the readers hold is bounded by the limit**, measured by go-fast-core's `limittest.CheckRows` (2,097,152 rows of one empty cell, of one cell of one byte and of no cell, with each reader of tables) and `limittest.CheckDetails` (rows of 1 and of 64 numbers with their details, with the sheet reader) under limits of 4 and 16 MiB, whose ceilings are 96 and 288 MiB. No constant is raised; four things the readers held are reduced. Rows of 64 numbers with `Options.Cells` were all read before the tables cut them (472 MiB held under 4 MiB for 32,768 rows written as a number record each; 101 MiB now, of which 38 are the stream, and 62 for the same rows as Excel writes a run of numbers, which is what the test reads). The room made ahead for a sheet's cells is no more than the limit has room for. A row of a Word table that waits for its table holds where its characters are as two numbers, not as a location (259 MiB for 258,109 rows under 16 MiB; 147 MiB now). And the workers read no more records at one time than the text limit has room left for, a byte of text for a byte of records: sixteen workers each reading a slide of 16,000 shapes held 298 MiB under 4 MiB (53 MiB now). The last changes how many sheets or slides are read at one time only where their records are larger than what is left of the limit: under the default, a workbook or a presentation with more than 256 MiB of records in the parts being read.
  - **What a format cannot write is written as near as it can be.** A table in which no cell has text gives no block, in every reader, so the rows of one empty cell follow one row whose cell has a byte; a sheet and a slide have no empty cell, and their table is that row. A row of no cell is a row mark alone in a Word document, which gives no table, and no other format has one. The memory is measured in each case. The inputs are small as a compressed file is: a Word document's pieces name 1,024 rows over and over, and a presentation's directory names one slide for 130 of its 132 slides.
  - **Measured at `-max-text-bytes 20000`**, where 712 of the 2,041 development files reached the limit and 732 do: against the build before this entry, the text of 358 files changes. In 283 the new text is the old with lines left out, 9,442 in all: the earlier cut. In 75 (72 workbooks, 2 presentations with an embedded workbook's tables, 1 Word document) it also has lines the old had not: in the workbooks, 2,462 lines of the blocks that now have room and 7,847 rows left out at the ends of tables; in the Word document, a table cut earlier whose columns are those of the rows kept. Every one of the 358 has `limit.exceeded`. 22 more change with `-cells` alone (the details' cost), and 11 in what the text output does not show: blocks of the stored part, a footer or a field's code left out by the earlier cut, or the words of the warning. No exit status changes. Of the 515 held-out files (counted, not looked at) 101 change, 89 of them in their text.
  - New `TestTextLimitRows` and `TestTextLimitDetails`; they failed before the change (by the rows kept, and by the memory held). `TestTextLimitInATable`, `TestTextLimitStopsReadingInATableOfASheet` and `TestTextBudgetCountsTextAsWritten` count by the new rule (`limittest.TableCost`).
- **A stream's or a storage's name with a control character is a path, escaped** (go-fast-core's `PathEscape`; README, "A stream's or a storage's name with a control character"). Such a name gave no path. A custom property's block had no location, since its stream is named `\005DocumentSummaryInformation`: it now gives the stream, `%05DocumentSummaryInformation` (`EncryptedSummary` in a file encrypted with its properties), the path alone, as go-fast-ooxml gives a custom property its part. An embedded file in a storage so named has its `source.origin.loc.path`, a VBA module the storage of its project, and a chart's columns the stream of their cells. `gofastcore.PathUnescape` gives the name back. Only a name that is not valid UTF-8 still gives none.
  - Over the development files: 1,307 custom-property blocks of 218 files have a location they had not (and 95 more in embedded documents); 517 in 64 held-out files. No other path changes.
  - New `TestMacroPathWithControlCharacter`; `TestOriginPathControl`, `TestPlacesOfHeadersNotesAndStoredContent` and `TestEncryptedPresentation` expect the paths; they failed before the change.
- **Excel: the blocks of a sheet that is a chart record where the sheet is.** The caption and the table of a chart sheet, which has no cells, had no location. They record the sheet's records in the workbook's stream, from its `BOF` record to its `EOF` (`loc.path`, `loc.offset`, `loc.length`), as a macro sheet's code does, and as go-fast-ooxml gives the blocks of a chart sheet the part that holds the chart's frame.
  - Over the development files: 49 tables and 35 captions of 36 files (and 206 tables and 147 captions in embedded workbooks); 50 tables and 17 captions in 12 held-out files.
  - New `TestPlaceOfAChartSheet`; it failed before the change.
- **Word: the state 25 of a drop-down form field names the entry 25 where the list has one.** 25 (`FFDataBits.iRes`) is what Word writes for a field with no result of its own, which shows the entry it starts with (`wDef`), and Word's lists hold 25 entries at most; in a list that does have an entry 25 the state names it, as go-fast-rtf reads `\ffres25`. Such a list gave the entry it starts with. No file of the corpus has one.
  - New `TestWordLegacyDropDownEntry25`; it failed before the change.
- **The help of `-max-decoded-bytes` is the sentence the go-fast commands share** (go-fast-ooxml's reference sentences, in its entry for this pin). Was: "bytes a file and the files embedded in it may be expanded to: macro code, compressed pictures, embedded files written out (0: the default, 2 GiB; -1: no limit)". Is: "decompressed bytes read from a file and the files embedded in it (0: the default, 2 GiB; -1: no limit)"; what is decompressed in these formats is in the README (Using it). `-format`, `-o`, `-images`, `-spans`, `-password`, `-max-text-bytes`, `-quiet` and `-version` already had the reference sentences, and `-workers` its form ("sheets or slides read at a time (0: one for each CPU)"). The command has no `-max-input-bytes`.
  - New `TestSharedFlagHelp`, in go-fast-ooxml's form, pins them; it failed before the change.
- **Cost of the above.** The corpus benchmarks against the main branch, each run every file of the format once, in instructions per operation counted by the processor, with one processor and no collection, where two runs of one side differ by less than 0.5%: `BenchmarkCorpusXLSOneWorker` +1.9% (18,703 to 19,066 million; 1.8 of it is keeping what cleaning counted until a table gives the cell, about 18 instructions a cell), `BenchmarkCorpusDOC` +0.1%, `BenchmarkCorpusPPTOneWorker` -0.1%. By time, on a machine other work kept busy, the workbooks take 937 and 986 ms (median of 12 runs a side; the fastest 854 and 865, the slowest 1,265 and 1,346). The presentations were first measured 2% slower (249.8 to 255.4 ms, median of 7 runs a side). That is not work done, and no more than where the linker places the code can cost: the main branch's code and this entry's, each linked six times with its functions in another order (`-ldflags=-randlayout`), 4 runs of each, pinned to two logical processors, take 249.3 and 252.0 ms on average, 1.1% apart, where the same code takes 246 to 255 ms (main) and 245 to 263 ms (this entry) by its layout alone; and no commit of the entry makes a step (seven measured, -0.1% to +1.5%). Allocations for the batch: 1,381,970 to 1,390,309 for the workbooks, 1,268,250 to 1,263,219 for the Word documents and 1,455,174 to 1,452,561 for the presentations (0.6% more, 0.4% and 0.2% less).
- **Pins go-fast-ooxml v0.16.0 (from v0.15.0)**, which reads the Office Open XML documents embedded in a file. What changes for them is in that library's changelog.
  - Over 2,038 files, against the main branch: JSON with spans differs in 3 and Markdown in none, all of it in embedded documents: the date a document was last printed (`Metadata.Extra["printed"]`), and the place of each custom property in its part (`Loc`). The files themselves are the same.
- **A table the text limit ends in keeps the rows read whole** (README, "A table the limit ends in"). In a Word document (97-2003, 6 and 95) and on a slide a table's cost was taken when the table had been read to its end, so a table the limit (`Limits.MaxTextBytes`) ended in was lost whole, with everything read of it. The cost is now taken row by row as the rows are read: the row being read when the limit is reached is left out, and the table is given with the rows before it, in a Word document with a location that ends at its last kept row. The warning says which row is the last, in go-fast-xml's words: "the limit on text (Limits.MaxTextBytes) was reached; the table is cut off after its row N; the document is cut off there" (a slide: "the slide is cut off there"). A sheet, which kept its rows already, says the same of a table it had to shorten, and, where reading stopped at the limit with every row read kept, "reading stopped inside a table, which has its rows up to row N; rows after it, if the file has any, are not read; the sheet is cut off there"; several tables of one sheet are named together, "reading stopped inside N tables, which have their rows up to rows a, b, in the order of their blocks". A table read whole costs what it cost.
  - New `TestTextLimitInATable` (Word, Word 95, PowerPoint and Excel, four limits each for the first three; whole rows only, the cost within the limit, the same document for 1 and 8 workers) and `TestTextLimitStopsReadingInATableOfASheet`; they failed on the main branch, where Word, Word 95 and PowerPoint gave no table at all.
  - Over the 2,035 development files and the 515 held-out ones (0 missing), against the main branch at the default limits: no output changes by it; no file of either set reaches the limit inside a table.
  - Over the development files with the limit set to 20,000 bytes: of the 211 Word documents and 206 presentations that reach it, 16 documents and 2 presentations keep rows of a table they had lost whole (8,838 words more in 19 files); 21 of those files and 247 of the 292 workbooks that reach it now say in which table and after which row. A table's row that does not fit ends the reading, as the warning says: one presentation no longer has the heading of a later slide (9 words), which was read after the slide before it was cut off, and one document has one footnote less (64 words) beside the 15 rows it keeps.
- **Word: a `SYMBOL` field with no result text gives its character**, as go-fast-rtf gives it. The field's instruction names the character (`SYMBOL 183 \f "Symbol"`), and Word may save no result for it; the field then read as nothing. Where the field has no result text (no separator, or an empty result), its character is text where the field stands: with `\f` naming Symbol, Wingdings, Wingdings 2, Wingdings 3 or Webdings, the character the font draws for the code; else with `\u` the code point; else with `\j` the code in code page 932; else the byte in windows-1252 (Word 97-2003) or in the document's code page (Word 6 and 95). A field that has result text keeps it, and the note with the field's instruction stays.
  - New `TestWordSymbolFieldWithNoResult` and `TestWord6SymbolFieldWithNoResult`; they failed on the main branch.
  - Over the 736 development Word files: 9 `SYMBOL` fields in 8 files, all of Word 6 or 95, all with no result, and each now gives its character (a bullet in three templates' headers, a minus sign in five documents); none in a Word 97-2003 file. No held-out file changes by it.
- **Blocks at no cell and in no box record where they are in the file.** A sheet's page headers and footers, the blocks of a notes page and the blocks of the stored part had no location. They now have one in the form go-fast-odf gives an element's: `loc.path`, the stream in the compound file, with `loc.offset` and `loc.length`. A page header or footer has the bytes of its `Header`, `Footer` or `HeaderFooter` record in the workbook's stream; a block of a notes page those of its shape's record in the `PowerPoint Document` stream, as a master's blocks have. In the stored part a defined name has the bytes of its `Lbl` record, an Excel 4 macro sheet those of its records that were read, a document variable those of its value in the table stream, a WordBasic macro of a Word 6/95 template those of its code; a VBA module has the storage of its project's modules and a pivot cache's table the cache's stream (the path alone). A custom property has none: the name of its stream begins with U+0005, which go-fast-core gives as no path. No text changes.
  - New `TestPlacesOfHeadersNotesAndStoredContent`; it failed on the main branch.
  - Over the development files: 13,548 blocks in 684 files gain a location and change in nothing else: 1,170 page headers and footers, 3,373 speaker notes, and in the stored part 7,913 defined names, 805 macro sheets and VBA modules, 201 WordBasic macros, 83 document variables and 3 pivot caches. Of the held-out files, 160 gain locations (2,897 blocks) and change in nothing else by it.
- **Word: the entry chosen in a legacy drop-down form field is read.** A `FORMDROPDOWN` field has no result text: its choice is an index in its data, and it read as nothing, while the README said that what is chosen is the text the document shows. The entry `FFDataBits.iRes` names ([MS-DOC] 2.9.79, counted from 0), or where that says none (25) the one the field starts with (`wDef`), is now text where the field stands. The `choices` note stays; a field with result text keeps it; an entry the list does not have, or one with no text, gives nothing. Word 6 and 95 form fields are not read, as before.
  - New `TestWordLegacyDropDownChosenEntry`; it failed on the main branch.
  - Over the development files: 6 Word documents gain the chosen entries of their drop-down fields. No held-out file changes by it.
- **When a document was last printed is in `Metadata.Extra["printed"]`.** The `PIDSI_LASTPRINTED` of the summary information was not read. It is kept under `printed`, the one key of the series for it (go-fast-rtf's, and go-fast-ooxml's for `cp:lastPrinted`), in the form go-fast-ooxml gives a .docx's in (`2026-03-01T09:21:44Z`: a FILETIME is in UTC); a value that is not a date that can be read is kept as written, the number in decimal, with the warning the other dates have ("the PIDSI_LASTPRINTED of the summary information is not a date that can be read; it is kept as written in Metadata.Extra["printed"]"). A FILETIME of zero is no date, and nothing is said.
  - New `TestPropertyLastPrinted`; it failed on the main branch.
  - Over the development files: 632 of the 1,959 that are read state when they were last printed (310 Word documents, 232 workbooks, 90 presentations), all dates, and 18 more hold an embedded file that does; of the 490 held-out files that are read, 168 state it, all dates.
- **The tables of a sheet take the text limit in the order in which they are given** (README, "Warnings"). Where a worksheet holds several tables, they were charged to the text limit (`Limits.MaxTextBytes`) in the order in which they are found: the declared ones first, then the bands of rows between empty rows from the last to the first, then, with `Options.Cells`, those of cells that show nothing. Where the limit was reached, a table near the top could be missing or cut short while one below it was given whole. The tables are now found first and then written in the order of their blocks, by first row and then by first column: what a limit leaves of a sheet's tables is their beginning, up to one cut. The same change in go-fast-ooxml and go-fast-msbin. Nothing changes where the limit is not reached.
  - New `TestTablesOfASheetTakeTheLimitInOrder` (declared tables, tables side by side, tables of cells that show nothing, at limits from 1 byte to the cost of the whole sheet); it failed before ("limit 596 of 4228: block 0 is C7:C7 and not A1:B5").
  - Over the files of the corpus with the command, against the main branch, by hash, exit status and message, 0 missing: the development files (2,035) and the held-out files (515, counted only). At the default limits, as JSON and as JSON with `-spans -cells -unused-masters`, and for the development files as Markdown, no file changes, by this entry or another here. With `-max-text-bytes` at 20000 and at 100000, as JSON with and without the same three options, no exit status changes, and 202 development files and 52 held-out ones do: 178 and 45 by this entry, 4 and 1 by the next, 28 and 6 by the one after it, 8 and 5 by the one on charts (a file can change by several).
  - Every document of the development files that reaches one of these limits, against the same one without a limit, cell by cell: 128 of the 719 that reach 20000 bytes, and 71 of the 267 that reached 100000, had a table missing or cut short above one that was given (133 of 734 and 77 of 290 with the three options); none has now, and every cell given has the text it has without a limit. Where the rows below the cut join what is above into one table, the rows read can be several tables (5 files at most): they are in their order, and the last is the one cut. A sheet's headers and comments take the limit after its tables, and the shapes, pictures and charts on it before them, as before.
- **`.xls` with `Options.Cells`: a row of cells takes the text limit before the cells below it that show nothing.** Those cells (a formula with no result, a number its format shows as nothing) were charged as they were read, and a row with text only when the next such row began or the sheet ended: where the limit was near, cells below a row took the room it needed, and the row was left out while they were given. Each row is now charged before any cell of another, and one there is no room for is left out with its cells that show nothing, as in go-fast-ooxml.
  - New `TestRowTakesTheLimitBeforeTheCellsBelowIt`; it failed before. Of the files above it changes 4 development workbooks and 1 held-out one.
- **Nothing follows a sheet the text limit cuts off.** Where the reading of a sheet's rows stopped at the limit, the room left was less than the next row takes, and a comment of the sheet or the table of a later sheet small enough for it was still given after the cut. The limit is now reached there for all that follows, as it is where a table is cut off. The same change in go-fast-ooxml and go-fast-msbin.
  - New `TestNothingFollowsASheetTheLimitCuts`; it failed before.
- **A chart's table keeps the rows there is room for, and a row that is not given takes nothing.** The room of a chart's rows was taken for as many as could fit with no text in them, and their text after that: where the text ended the table sooner, the room of the rows left out was not given back, and the ranges of its columns (`Table.ColLocs`) or its attributes found no room, or were given past the limit. The block is now charged first, with its attributes and ranges, and then each row with its cells and its text, and the table ends before the first row that does not fit. The limit is then reached, as everywhere else, and nothing follows; before, what came after the chart could still be given. The same change in go-fast-ooxml and go-fast-msbin.
  - New `TestBlocksKeepTheRowsThatFit` (limits from 1 byte to the cost of the whole chart); it failed before.
- **The default of `Limits.MaxTextBytes` grows with the size of the file: 256 MiB and 8 times its bytes** (go-fast-core's `Limits.TextLimit`). It was 256 MiB for a file of any size, which cuts large files that are simply full of text. A value that is set is used exactly as given, and -1 is no limit, as before. An embedded document has the default of its own size, and no more than the document it is embedded in has left. What a hostile file may take grows with its size too: a document may take 16 times the limit in memory (go-fast-core's README, "How much text a file may become"), so a service that reads files from strangers sets `MaxTextBytes` itself.
  - New `TestTextLimitGrowsWithTheFile`.
- **`-timeout`: the longest one file may take, 30 s by default.** A file that takes longer, with the files embedded in it, fails with one line that names it and the limit; nothing of it is written, the next file is read, and the exit status is 1. The time counts from when the reading of the file starts, not while it waits for its turn. A file could hold up a batch for as long as it liked. `-timeout 0` is no limit, as before. The default comes from measurement: on a Raspberry Pi 4 with 2 GB the slowest legitimate file that fitted in its memory took 23.8 s beside other work; a PDF report of 423 MB, read there with `GOMEMLIMIT=1000MiB`, took 36.7 s and needs a longer `-timeout` on such a board. Every go-fast command has the flag, with the same sentence in its help.
  - New `TestTimeout` and `TestStartFile`; they failed before the change.
  - The library sets no limit of time of its own, as before: the README says how a program sets one, and that a service reading untrusted files must.
- **The output of a file is held until the file is read.** `gofastmsbin` wrote a document as it read it, so a file that failed partway left the beginning of a document in the output, and ended the run. What is written for a file is now held, the first 64 MiB in memory and a larger output in a temporary file that only the user can read and that is gone however the command ends; a file that fails leaves nothing, and the next is read. On the ten largest outputs measured (18 to 64 MB) it takes up to 0.01 s longer and up to 33 MB more memory. `-timeout 0` writes a document as it is read, as before. When the temporary file cannot be made or written, the file fails with a line that says so and names `-timeout 0`.
  - New `TestHeldOutput`, `TestHeldPieces` and `TestHeldOutputFails`; they failed before the change.
- **With `-children=separate` the command writes the JSON of a document as it goes, not made whole first** (go-fast-core's `Document.WriteJSON`), as it does without the option. The bytes are the same.
  - New `TestJSONWrittenInPieces`; it failed before the change.
- **Fixes from a review (R1 to R9 below).**
  - **Word 6/95 files with extended characters (fExtChar) are read as the characters of their code pages (R1).** Such a file holds its text in units of two bytes; they were read as UTF-16, and only in a file saved fast (with a piece table): one saved in full was read a byte at a time, giving half its text, garbled. A unit past 0xFF is a character of two bytes of the run's code page (949, 936, 950 or 932 by its font's character set), its high byte first, or of the document's code page where the run's has no characters of two bytes; a unit below 0x100 is its byte in the run's code page; a run with no font of its own takes the style sheet's standard font. A unit whose high byte is 0x10 is its low byte in code page 1252 (a rule seen in files, which no public specification states): the Chinese and Traditional Chinese files of the corpus hold their curly quotes and apostrophes so, in runs of code page 936 and 950, and LibreOffice reads them so (0x1092 is the apostrophe). Field codes are read the same way. Against the LibreOffice text of the corpus, word for word (F1): `ooo17498-2.doc`, `ooo17498-3.doc`, `ooo17498-4.doc` and `ooo8726-1.doc` go from 0.000 to 1.000, `poi/Bug51944.doc` from 0.994 to 0.997 (the unit 0x350D gives "5" and a line break where LibreOffice gives "5"). `TestWord6WideText` assumed UTF-16; it is rebuilt from what the corpus files hold, with and without a piece table (`TestWord6WideSymbolsAndFields` too).
  - **Word 6/95 runs in a symbol font (Symbol, Wingdings and the others) are translated by go-fast-core's `symbol` tables (R5)**, as in Word 97 to 2003 documents; a code with no character in Unicode gives U+FFFD and is counted in `text.unmapped_glyphs`. They were read in the code page (`TestWord6SymbolFonts`).
  - **Word 6/95: the marks of a hyphen that does not break (0x1E) and of an optional hyphen (0x1F) are U+2011 and U+00AD (R8)**, as in Word 97 to 2003 documents; they were left as control characters (`TestWord6Hyphens`).
  - **Word 6/95: text after the story's last paragraph mark has its location (R7)**, as removed text's note does (`TestWord6TextAfterLastMark`, `TestWord6RemovedTextLoc`).
  - **Word 97 to 2003: removed text (tracked deletions) is read as live text is (R2).** A character in a symbol font given by sprmCSymbol goes to the note of removed text, not to the live text; a run in a symbol font is translated there too; a pair of surrogates is kept, not given as two U+FFFD; the marks of hyphens are U+2011 and U+00AD (`TestDeletedTextReadAsText`).
  - **Word 97 to 2003: a field's code keeps every character (R6)**: characters from U+D800 up, pairs of surrogates and U+E000 to U+FFFF were left out, so a `HYPERLINK` address or a field's note lost them (`TestFieldCodeKeepsAllCharacters`).
  - **Word 97 to 2003: a text box of the headers' story that no shape of a header or footer holds is counted (R4)** in `input.unread_content` ("text box of the headers and footers that no header or footer holds") when it has text; it was left out with nothing said. It is still not given: nothing in the file says which header or footer it belongs to (README, `TestUnanchoredHeaderTextBox`).
  - **Workbooks, with `Options.Cells`: a cell that shows nothing keeps its formula, type and stored value (R3)**: a number its format shows as nothing, and a formula whose result is the empty string (stated in the `FORMULA` record, or by a `STRING` record of no text). Their entries were left out. The cell's text stays empty; in a table, its entry is among the others; outside every table, such cells make tables of their own, of empty cells with their entries: regions among themselves by the rule the other cells do, apart from those cells, in reading order (taken for go-fast-ooxml too), declared hidden in a hidden row or column and taking from the text budget as any table does. Such a table's text is empty: go-fast-core is to write nothing for a table whose cells are all empty in `Text` and Markdown, so that text and Markdown are the same with the option or without; until this library pins that release, they write its empty rows. The other tables, and everything without the option, are as they were (`TestCellDetailsOfCellsThatShowNothing`, `TestLoneCellThatShowsNothing`, `TestCellsThatShowNothingMakeTables`; `TestFormulaOfItsOwnCell` now expects the formula of a cell whose result is the empty string; the generated workbook `nombres` expects the entry of its formula `B6*2`).
  - **Workbooks: a cell that more than one record of its sheet writes is flagged, and its entry is its record's (malformed input is read as written and flagged).** Such a cell is read, as before, from its first record that shows text, or from its first where none does; the records left out are now counted in `input.repaired` ("N records of cells are left out, as other records of their sheets write the same cells: ..."), with or without `Options.Cells`; they were left out with nothing said. With `Options.Cells`, the cell's entry is now that record's: where a record of text came first and a number after it, the text was given with the number's entry. The records of empty cells (`BLANK`, `MULBLANK`), which hold only a format, are not looked at. Fuzzing found the case of a record of text and one that shows nothing at one place, which gave the cell's entry twice (`TestCellWrittenTwice`, `TestCellThatShowsNothingAndTextAtOnePlace`, and the inputs kept under `testdata/fuzz`). Over the corpus (2,035 dev files, 515 held-out run and counted), one file raises the warning, `libreoffice/sc/qa/unit/data/xls/pass/CVE-2015-2520-1.xls` (180 records), and its output changes in nothing else; no held-out file raises it; no entry of the corpus changes.
  - **A reader that streams the parts (`File.Parts`, then `File.Warnings`), the command among them, is told what a reader of the whole document is.** A part's findings were kept only where it had something else to say; the count of a Word document's character locations cut at the last position a file can state was lost so (a bug before this change), and so was the count of a sheet's cells written twice. `TestCharsPastLastPosition` now checks both ways of reading, and `TestCellWrittenTwiceStreamed` the cells; found by `TestStreamedJSONOverTheCorpus`.
  - **The error for a range of parts that selects none counts the sheets, slides or parts, not the stored part, and says "1 sheet", not "1 sheets" (R9)**; `File.Part`'s error names the stored part with its number (`TestPartsErrorCounts`).
  - Fixed in the CHANGELOG: the 0.5.2 note on Word 95 files with extended characters said their text was UTF-16.
  - Over the corpus with the command, against the main branch, 0 files missing (2,035 dev files; 515 held-out files run, hashed and counted, not looked at); exit statuses and messages the same throughout. JSON: 18 dev files change, 17 `.doc` and `CVE-2015-2520-1.xls` (the warning for a cell written twice): R1 in `ooo17498-2.doc`, `ooo17498-3.doc`, `ooo17498-4.doc`, `ooo8726-1.doc` and `Bug51944.doc`; R8 in four Word 6/95 files of `govdocs` and `mslib` (51 hyphens that do not break, which were U+002D); R8 and R7 in five LibreOffice Word 6/95 test files (20 optional hyphens, which were left out, and 6 hyphens that do not break; text after the last paragraph mark located, and in one a field's note after it given); R5 in `forcepoint-44.doc`, a Word 6 file (a Wingdings 0x28, which was "(", is U+1F57F); R6 in `tdf90408B.doc` (five `MACROBUTTON` codes keep their U+F06F); R4 in one `govdocs` file (4 text boxes counted). 8 held-out files change, all `.doc`. Markdown: 15 dev and 4 held-out files; with `Options.Spans`: 18 and 8. With `Options.Cells`: 51 dev files (the 17 `.doc` files and 34 `.xls`) and 17 held-out (8 `.doc`, 9 `.xls`). In the dev workbooks 2,143 entries are added inside tables (20 files), and 113 tables of cells that show nothing are added (20 files; 19,544 entries, nearly all formulas whose result is the empty string; `govuk/e545c02b60f9dbbe.xls` has 13,706 of them in one table, and its JSON with `Options.Cells` goes from 520 KB to 3.7 MB, the entries' formulas); 30 such tables in 4 held-out files. Without `Options.Cells` no workbook changes.

- **A workbook cell's text keeps the white space at its ends** (README, "Workbooks"). Every text cell was trimmed: `  au bord  ` gave `"au bord"`, and a cell of white space alone was no cell, though Excel counts it as not blank. A `.xls` has no mark of which white space is the cell's: the text is kept as written, from the shared strings, a `LABEL` record and a formula's string result alike, and a cell of white space alone is a cell. What a number format adds at the ends of the text (the accounting formats' `_(@_)`) is not written, with go-fast-core's new `numfmt.Format.TextKept`; the cell's own white space is kept through any format. A chart's labels read from cells stay trimmed, as go-fast-ooxml trims those a chart keeps. `Markdown()` writes the cell as it is: a Markdown table does not show the spaces at a cell's ends, and a line break there is a `<br>` (core's renderer, unchanged). go-fast-ooxml keeps the same white space in an `.xlsx` where `xml:space="preserve"` marks it, which the twin of the generated `classeur.xls` has.
  - Tests: new `TestCellTextEnds` (shared strings, a `LABEL`, a formula's string, white space alone, a no-break space, the accounting format, with and without `Options.Cells`). `TestCellKinds` expects `"  padded  "`. The generated workbook `classeur` expects `"  au bord  "` (`testdata/gen/fixtures.py`, its expected JSON and the manifest regenerated); `TestGeneratedTwins` needs go-fast-ooxml with the same change.
  - Over the development set (2,035 files), against the main branch, JSON, JSON with `Options.Cells` and Markdown, 0 files missing: 337 files change, the same in each form (315 `.xls`, and the workbooks in 19 `.ppt` and 3 `.doc` files). 72,979 cells gain white space at their ends, and 6,334 cells of white space alone are given where they were left out; in 60 files the ranges, number or rows of tables change with them, as a cell of white space alone now belongs to a region. Exit statuses and messages are the same. In Markdown 69,499 lines change, 64,666 of them only by white space. The 515 held-out files, by hash: 100 change (94 `.xls`, 5 `.ppt`, 1 `.doc`), in each form.
  - Cost: over the 890 development workbooks, one worker, the least of three readings in each of two rounds, user-space instructions: 14.764 billion against 14.799 billion on the main branch, 0.24% fewer (the trimming goes).
  - Fixed in the README: with `Options.Cells` a cell's detail is given for a cell that holds a number, a date, a truth value or an error, or the result of a formula, with its formula; it said "the type of each value".
  - Needs go-fast-core v0.7.2 (`numfmt.Format.TextKept`).

- **With `Options.Cells`, a cell's stored value is written as ECMAScript writes a number, and is given only where the text does not show it in full.** It was written with Go's `strconv` `'g'` format, which puts an exponent from the seventh digit before the point on: 1234567 in General showed `1234567` and still had the value `1.234567e+06`, and under `#,##0` (`1,234,567`) its value was `1.234567e+06` where go-fast-ooxml gives `1234567` for the same cell of a `.xlsx` file. The value is now the fewest digits that read back as the same float64, in decimal from 1e-6 up to 1e21 and with an exponent outside (`1e+21`, `1e-7`), as `encoding/json` and go-fast-core's JSON writer write a float64; it is given, as before, only where it differs from the text. The output without `Options.Cells` is unchanged. A floating-point or currency number of a property set (a custom property, in the stored part) is written the same way: it was `1.234567e+06` for 1234567. One helper does both (`internal/numtext`). `TestGeneratedFixtures` (below; its `.cells.json` documents fail on the main branch), `TestAppend` in `internal/numtext`, `TestValueTypes` in `internal/oleps` (four numbers added, three of which fail on the main branch).
  - Over the corpus with the command, JSON, against the main branch, 0 files missing. With default options: all 2,035 dev files and all 515 held-out files (run and hashed, not looked at) give the same output, exit statuses and messages too; no corpus file has a property-set number the old format wrote with an exponent. With `-cells`: 158 dev files change, and 45 held-out. In the dev files 49,014 values are dropped, as the text shows them in full (`4638918` had the value `4.638918e+06`), and 37,040 are written in decimal (`1,321,045`: `1.321045e+06` becomes `1321045`); nothing else changes. The dev files' JSON with `-cells` is 0.14% smaller.
- **Workbooks of known content, with the documents this library must make of them** (`testdata/gen/fixtures.py`). Three workbooks are written by xlwt: `classeur` (a table with a merged heading, a hidden row and a hidden column; number formats of money, percent, accounting, scientific notation, fractions, a currency sign and text; dates and times in several formats, 1900-02-28 among them; truth values and the seven error values; tables side by side and a cell alone; page headers and footers with fields and formatting codes; text in French, Japanese, Greek and emoji, and with spaces at its ends; a hidden, a very hidden and an empty sheet), `dates1904` (the 1904 date system) and `nombres` (General's fifteen digits, 0.1 + 0.2, 1e20, a number rounded by its format, a zero section, a formula xlwt writes with the empty string as its result). The expected JSON, with default options and with `Options.Cells`, is written from the content, not from the library's output: `TestGeneratedFixtures` compares the whole document. `classeur` and `dates1904` also have an `.xlsx` twin of the same content, written by openpyxl; `TestGeneratedTwins` compares the sheets this library reads from each `.xls` with those go-fast-ooxml's command reads from its twin, block by block and cell by cell (go-fast-ooxml beside this module, or `GOFASTOOXML_SRC`), and they are the same. The workbooks are not committed: the script writes the same bytes on every run into `testdata/corpus/fixtures/`, and its manifest gives each file's size and SHA-256. CI installs the versions of xlwt and openpyxl pinned with their hashes (`testdata/gen/requirements.txt`), runs the script, checks that the committed expected documents and manifest are what it writes, and runs the tests with the fixtures required (`GOFASTMSBIN_FIXTURES=require`). With default options every document was already as expected; the stored values with `Options.Cells` were not (above).
- **Pins go-fast-core v0.7.1 (from v0.7.0); the output is unchanged.** v0.7.1 adds the XML scanner's option `xmlscan.Options.DeepNames`. This library does not use the scanner; the command links it through go-fast-ooxml (v0.15.0, unchanged), for the Office Open XML files embedded in the files it reads, which reads them as before with what go-fast-core measured as 0.10 to 0.15% more instructions (its CHANGELOG).
  - Over the corpus (2,035 dev files, 515 held-out), the command's JSON against the main branch, 0 files missing: every file byte for byte the same, exit statuses and messages too (the held-out files by hash).
- **A master no slide follows is read only when asked, by go-fast-core v0.7.0's `Options.UnusedMasters` (flag `-unused-masters`), and is then in the stored part by the stored kind `master`.** go-fast-ooxml and go-fast-odf read a `.pptx`'s layouts and masters and an `.odp`'s master pages under the same option, so that the three give the same. Without the option, the default, such a master's shapes are not read, and nothing of them is given or counted: **the actions of its shapes and of its placeholders are no longer given in the stored part nor counted in `input.active_content`, as #126 (below) gave and counted them**, nor are its pictures linked to outside files (`input.external_reference`), its actions whose targets are not text (`input.unread_content`) or what a bound left out of it (`limit.exceeded`) counted. Its text styles are still read, as before, and give nothing. With the option: its own text, pictures and tables, as a slide that followed it would be given them (header or footer by the half of the slide, with the box and the place of the shape's record in the `PowerPoint Document` stream), each block stored as `master` with the master's name in `name` where its record gives one (its SlideNameAtom, or the name of its design, which PowerPoint shows as the master's name), then what the actions of its shapes and of its date, footer and number placeholders would run, as `macro`; those of its other placeholders are with the other masters' placeholders', and each is counted once, as #126 counted them. A master listed under an id another master is listed under later is one no slide follows. Its placeholders, the date, footer and slide-number ones among them, are filled only by a slide and are not given, as everywhere; a field in its own text keeps the character the file writes for it ("Page *"), as no slide gives it a number. A stored part of pictures alone says `part.image_only`, as a slide of pictures does (it said nothing; only such a master's pictures make one). The code of a VBA project is in the stored part with the option or without it, as before. New flag `-unused-masters` in `gofastmsbin`, from go-fast-core's `AddUnusedMastersFlag`. `TestUnusedMasterStored` (fails on the main branch; without the option, the master's actions neither given nor counted, which replaces #126's `TestUnusedMasterActions`), `TestUnusedMastersFlag`, `TestFinishSaysWhatThePartHolds`.
  - Over the corpus (2,035 dev files, 515 held-out), JSON, against the main branch (with #126), 0 files missing: without the option, every file byte for byte the same, exit statuses and messages too (the held-out files by hash): no corpus file has an action on a master no slide follows, as #126 found. With `-unused-masters`: 10 dev files change and 6 held-out (run and counted, not looked at); no slide changes. The 10 dev files gain 51 stored `master` blocks (44 pictures, 7 texts), 7 of them a stored part they did not have, 3 of those pictures alone (`part.image_only`). JSON +0.007% over all 2,550. Instructions over the 409 dev presentations, the whole command, the collector off, one thread, each file the least of five runs: without the option 0.04% fewer than the main branch (the go-fast-core pin with it), with it 0.06% more.
- **Pins go-fast-core v0.7.0 (from v0.6.4).** v0.7.0 makes `Location.Chars` and `CharsLength` `uint32`, not `int64`, so that a `Block` is 248 bytes, as in v0.6.4 (v0.6.5 made it 264 and v0.6.6 256, where every array of a `[]Block` grown by append from 3 blocks up took the next size class of the allocator); a character position of a Word file is 32 bits in the file, as the two fields now are. The Word reader keeps its positions as `int64` and converts them where it gives a location (13 places in `internal/doc`), through one function that cuts a location that runs past 2^32-1 (the next entry). The JSON and schema 0.4 are unchanged. Since v0.6.6, `encoding/json` writes the keys of a part, a block and a span in the order of their fields, not of the schema (core's `AppendJSON` and `JSONWriter`, which the command writes with, keep the schema's): the command's `TestStreamedJSONOverTheCorpus` now writes the document read whole with `AppendJSON`, as go-fast-ooxml's does, where it used a `json.Encoder`. As v0.6.4's `Block` is 248 bytes too, reading allocates about what it did: measured with one worker, the collector held off, each file's least of 15 readings (5 rounds of 3), in MB of 10^6 bytes, the 2,035 development files and the three generated files allocate 3,378.41 MB where they allocated 3,378.32 (+0.003%), in 3,355,263 allocations where they took 3,355,283; with `TestAllocationBudgets`' reading (`GOGC=off`, `GOMAXPROCS=1`, the least of 5), `large.doc` 74.37 MB where it was 74.36, `large.ppt` 48.39 MB where it was 48.41, the allocations the same (42,496 and 237,999). Over the corpus with the command, JSON with default options, against the main branch: all 2,035 development files and the three generated files, and all 515 held-out files (run and hashed, not looked at), give the same output, exit statuses and messages too.
- **A Word document whose counts of characters add up to 2^32-1 or more no longer gives locations that run past the last position a file can state; it says so with `input.repaired`.** Where a story begins is the sum of the counts of characters that the file information block gives for the stories before it (`ccpText`, `ccpFtn`, `ccpHdd` and so on, each up to 2^31-1), and a malformed file can make a story, and the location of a block in it (a comment, a note, a paragraph, a table and its rows, a field's code), run past 2^32-1, where no piece of the text can be. Such a location now ends at 2^32-1, and one that would begin past it is not given (none is given in practice: a block needs text, and a piece's positions are 32 bits); with `uint32` fields the end would otherwise wrap. The document has one `input.repaired` warning (severity `warning`) that counts the locations given that end there: "the counts of characters the file information block gives for the stories add up to 4294967295 or more, the last character position a Word file can state: 1 character location that runs past it ends there". Before, a comment of 41 characters whose story began 20 characters before the end had `chars` 4294967275 and `chars_length` 41, with nothing said. Word 97-2003 and Word 6/95 alike. A code block joined from several paragraphs takes its length from its last paragraph's end only where that comes after its first's. `TestCharsPastLastPosition` (Word 97 and Word 6, each with a synthetic file information block and piece table; both fail on the main branch), `TestCharsLoc` in `internal/doc`. No file of the corpus has such counts: the output over it is unchanged (the entry above). README (the Word locations, and `input.repaired`).
- **A slide's blocks are given in one array made for them**, and those of its notes page in one more, sized from what will be given: a block for each paragraph and table of the slide's shapes and of what its master puts on it, one for each picture, chart or equation, its comments, and what actions would run; then the notes page's, the notes master's and those that follow. They were added to arrays each twice the last; with go-fast-core v0.6.5 and v0.6.6, whose `Block` is 264 and 256 bytes (248 in v0.6.4, and again in v0.7.0), the allocator's 8-byte header on each array took most of them into its next size class. The room asked for is never more than what the document's text limit can still pay for. A Word document's body (Word 97-2003 and Word 6/95) takes its headers into the array its text was read into, where that has room, rather than copying all of the text into a new array; a sheet's headers, cells and footers go into one array of their number; and each building block of a template is added at once. Output is unchanged: over the corpus with the command, JSON, with default options and again with `-images none -spans -max-text-bytes 20000`, all 2,035 dev files and all 515 held-out files (run and hashed, not looked at) give the same output as the main branch, and the three generated files too. `TestSlideBlocksInOneArray` (fails on the main branch). Measured with one worker, `GOGC=off`, `GOMAXPROCS=1`, the least of five runs, in MB of 10^6 bytes: `large.ppt` allocates 48.41 MB in 237,999 allocations where it allocated 53.53 MB in 242,649, and with go-fast-core v0.6.6 48.80 MB where it allocated 55.24 MB, over `TestAllocationBudgets`' 52 MiB; `large.doc` 74.36 MB where it was 82.00 (with v0.6.6, 68.19 where it was 76.08). Over the 2,035 dev files: 3,083.5 MB where it was 3,139.2 (1.8% less) and 0.8% fewer allocations; the presentations 3.0% less and 1.7% fewer allocations, the Word documents 6.6% less, the workbooks 0.6% less. Instructions: 0.5% fewer over the presentations, 0.06% fewer over all the dev files. No budget of `TestAllocationBudgets` is changed.
- **What a PowerPoint master puts on a slide follows go-fast-core's rule for a master's content, the same in `.ppt`, `.pptx` and `.odp`.**
  - A table a master has of its own is given on every slide that follows it, as its text and pictures are. It was left out, with nothing said.
  - A slide that does not show its master's shapes (`fMasterObjects` off), or a title master that does not show its master's, is given them all the same, declared `hidden`; they were left out. What a title master repeats of its master in the same place is then given twice, its own copy shown and the master's hidden.
  - A date, footer or slide number the master puts on the slide that the presentation or the slide says is not shown (its headers and footers, or none on title slides) is given all the same, declared `hidden`, the slide's number too, in the master's words with what the slide puts in its fields; they were left out.
  - The date, the footer and the slide's number are read in their place among the slide's shapes, as a `.pptx` slide's own are, before what the master has of its own; they came last.
  - Each block from a master, the notes master or the handout master records the place of its shape's record (a table's group's) in the `PowerPoint Document` stream (`Loc.Path`, `Loc.Offset`, `Loc.Length`), as well as its box.
  - What the actions of a master's shapes would run is given on every slide that shows them, after the slide's own, those of its date, footer and number with them, and those of the notes master's header, footer and text on every notes page's slide, each declared `hidden` where its shape is; the handout master's after what it puts with the first slide. They were in the stored part. Those of a placeholder no slide or page shows (a master's title or body, the notes master's body) stay there. Those of a master no slide follows were also given there, by #126; they now are only with `Options.UnusedMasters` (above). Each is counted once, as before; the control characters taken out of an action's name are counted on each slide that gives it.
  - Each hidden copy of a master's text has spans of its own (and a table its own regions), so that marking it hidden writes nothing the master's other copies share.
  - `TestMasterTable`, `TestTitleMasterHidesItsMaster`, `TestPaperMasterActions`, `TestMasterSpansOnSlidesThatHideIt` (each fails on the main branch); `TestMasterActionTargets`, `TestMasterTextAndFooters` and `TestActionsCountedPerLink` now hold the new behaviour.
- Over the corpus's presentations (409 dev, 101 held-out), JSON with default options, against the main branch: 340 of the 409 dev files change, and 87 of the 101 held-out files. In the dev files, 3,113 dates, footers and slide numbers are added declared `hidden` (265 files), and 125 pictures and 9 headers of masters on slides that do not show them (42 and 7 files); every block from a master gains the place of its record; the date, footer and number move before the master's own text; 30 files lose `part.image_only` from 73 slides and 13 files `part.no_text` from 17, as those slides now hold text, declared hidden. No dev file has a table or an action on a master. The JSON of the dev files is 6.1% larger (median 10.3% a file; 315% at most, a one-slide file that gains a hidden footer and five hidden pictures). Instructions over the 409 dev files, one worker, the whole command, six runs each: from 0.7% fewer to 3.1% more, with the machine's load. `large.ppt` (1,500 slides, each gaining a hidden slide number) allocates 51 MiB where it allocated 43, in 242,646 allocations where it was 217,404, within `TestAllocationBudgets`' 52 MiB.
- **The corpus files are in one tree per set**: `testdata/corpus/dev/<source>/` and `testdata/corpus/heldout/<source>/` in place of `testdata/corpus/<source>/`, so that listing the development files never shows a held-out file's name. Each manifest entry's `path` names the file in its set's tree (`corpus/dev/...` or `corpus/heldout/...`); nothing else in an entry changes, and the tests and scripts, which open a file by its `path`, read the same files. `testdata/fetch.py` stores each file in its set's tree, and moves a file it finds where it was before into its tree (counted as `moved`).

## [0.13.0] - 2026-12-10

- **Pins go-fast-core v0.6.4 and go-fast-ooxml v0.15.0.** This library reads no XML itself; the command reads an Office Open XML file embedded in a document with go-fast-ooxml, which now reads a part past a document type declaration and says so. One that declares anything (an internal subset), before the root element, is passed over with `input.repaired` in go-fast-core's words (`xmlscan.InternalSubsetMessage`), and nothing it declares is read; one out of place, inside the root element or after another, is passed over where it is and counted as XML that breaks a rule, also `input.repaired`. With go-fast-ooxml v0.14.0 the part stopped at the declaration, with no warning: an embedded Word document lost its body from there. `TestCommandReadsEmbeddedFilesPastADoctype`. Over the corpus with the command, JSON and default options, against the main branch: no output changes, of the 2,035 dev files and of the 515 held-out files (run and counted, not looked at).
- go-fast-core v0.6.1 gave the `fieldcode` kinds that the next entries read (`MACROBUTTON`, `PRINT`, `DATABASE` and `RD` fields, and links that run a script); this release pins v0.6.4 (above).
- **A Word `MACROBUTTON` field, and a `HYPERLINK` field whose address is `javascript:` or `vbscript:`, are active content.** The first runs a macro when clicked, the second a script when followed; neither was counted. Both are now counted in `input.active_content` (info) with go-fast-core's `fieldcode`, in Word 97-2003 and Word 6/95 documents: a `MACROBUTTON` field by its type number (0x33) where the file has one, else its first word, as a "field that runs a macro" (go-fast-odf's kind for a `text:execute-macro` field); a `HYPERLINK` field by `fieldcode.ScriptLink` (where the file stores a type number, only if it is HYPERLINK's, 0x58), as an "address that runs a script (javascript:, vbscript:)" (go-fast-html's kind for such a link): "1 field that runs a macro, 1 address that runs a script (javascript:, vbscript:); none of it is run". The macro's name was already the field's note, and the address the link's. A field nested past the bound on field depth, whose code is not kept, is counted as a `MACROBUTTON` field by its type, but its address is not read. `TestWordMacroButtonAndScriptLink`.
- **An ActiveX control is active content in every format**, an "ActiveX control" in `input.active_content`, as go-fast-rtf counts `\objocx` and go-fast-ooxml a part of an `activeX` folder; nothing was said. Its code is not in the file. Over the dev corpus the counts are those of the controls' storages, records and streams, and the same as go-fast-ooxml gives for the .xlsx twins of POI's `45538_form_*.xls` (40).
  - A Word document: each object (a storage of `ObjectPool`) whose `ObjInfo` stream has `fOCX` (bit 12 of its flags), whether a `CONTROL` or `HTMLCONTROL` field shows it or not; the field is not counted again. Its storage was already handed on as an embedded file. `TestWordActiveXControls`.
  - A workbook: each `Obj` record whose `FtPioGrbit` has `fCtl` (bit 4), counted with the sheet that holds it. One with `fPrstm` (bit 5) keeps its state in the `Ctls` stream, which is now handed on whole, named `Ctls`, as an embedded file (it was left out); one without, in its storage `MBD` and eight hex digits, handed on as before. `TestWorkbookActiveXControls`.
  - A presentation: each `ExControlContainer` (record type 0x0FEE) of its list of objects. The storage of its state, which its `ExOleObjAtom` names, was already handed on. No dev presentation has one; `TestPresentationActiveXControls`.
- **A Word `PRINT` field is active content**, a "field that sends code to the printer" in `input.active_content`: it sends its code (printer escape codes, or PostScript with `\p`, which the printer runs) to the printer when the document is printed; nothing was said. By its type number (0x30) or else its first word, with go-fast-core's `fieldcode.Print`; its code was already the field's note. Andrew's decision (2026-12-09). `TestWordMacroButtonAndScriptLink`.
- **A Word `DATABASE` or `RD` field refers outside the document**, counted in `input.external_reference` with the `INCLUDETEXT` and other such fields, by go-fast-core's `fieldcode`: a `DATABASE` field shows the result of a query of a database or another data source, an `RD` field names a file a table of contents or an index takes in. Neither has a known type number, so the first word decides. `TestWordDatabaseAndRDFields`.
- Over the corpus with JSON and default options, the five entries above, against the main branch built on go-fast-core v0.6.1: 33 of the 2,035 dev files change, and only in `input.active_content` and in what is handed on. 23 workbooks count their ActiveX controls (1 to 40), and each hands on its `Ctls` stream, which the command does not read (`child.unsupported`); 5 Word documents count theirs (1 to 58); 6 Word documents, one of them among those 5, count fields that run a macro: 3 where nothing was counted, and 3 whose form fields were counted by their macros as actions (1, 4 and 2 actions, now 1, 2 and 2 fields). No dev file has a `PRINT`, `DATABASE` or `RD` field or a script link. 10 of the 515 held-out files change (7 hand on a `Ctls` stream), only in those (compared by hash, not looked at).
- **Every form field of a Word 97-2003 document names its field, and a ticked check box says it is ticked**, as go-fast-ooxml gives a .docx's legacy form fields: the note of a `FORMTEXT`, `FORMCHECKBOX` or `FORMDROPDOWN` field's code carries the field's name (FFData's `xstzName`) in `field`, where only a drop-down list's `choices` note had it; a ticked check box gives a block `checked` after its code, with `control` `checkbox` and its name in `field`, as go-fast-ooxml and go-fast-odf give theirs. A box left at its default state (`iRes` 25, which [MS-DOC] 2.9.79 calls undefined) has the state its default (`wDef`) gives, as LibreOffice reads it and as a .docx box with no `w:checked` has its `w:default`: LibreOffice's `checkbox-radiobutton.doc` has such a box whose text says it is checked. A drop-down list's `choices` note now follows its own field's code note, where it followed the codes of all the paragraph's fields, and records the field's characters, as the code note does, where it had the paragraph's. A check box whose data cannot be read is counted in `input.unread_content` ("check box of a form field (its state)"), as a drop-down list is. Word 6/95 form fields are as before: their data is not read, which the README now says. `TestWordFormFields`, `TestWordFormCheckBoxUnread`.
- **A Word document's sections past 1,048,576, and names of its comments' authors past 1,048,576, are `limit.exceeded`** with how many; they were left out with nothing said (crafted files only). Past the bound on sections, what a section says of its first-page headers and footers and of the numbering of its notes is not applied. The names of authors are those of Word 6/95 documents too; a comment names its author by a two-byte number, so no comment can refer to a name past the bound. The bound on bookmark names is gone: their table counts them in two bytes ([MS-DOC] 2.9.279), so it never cut any. SECURITY.md lists the two bounds. `TestWordSectionsAndAuthorsBound`.
- `Open` and `OpenReaderAt` have tests of their own (`TestOpen`, `TestOpenReaderAt`).
- README: the status line names this release and the go-fast-core it pins, and the Layout lists every go-fast-core package imported (`blocktext`, `envelope`, `fieldcode`, `inflate`, `oleobject` and `order` were missing).
- Over the corpus's `.doc` files, JSON with default options: 21 of the 714 dev files change, and only as above (247 code notes gain a name, 3 check boxes give `checked`, drop-down `choices` notes move after their own code and to their field's characters); 7 of the 193 held-out files change, in the same ways only (run and counted, not looked at). No warning changes.
- **The command writes Markdown and text a part at a time**, as it already wrote JSON: a sheet, a slide or a Word document's body as soon as it is read, so that it holds about one part and not the whole document; the bytes are those of the document read whole. With `-children=separate` a document is still read whole. The command's own JSON part writer is gone: JSON, Markdown and text are written by go-fast-core's `PartWriter` (`JSONWriter`, `Renderer`), the same bytes as before; go-fast-ooxml's command does the same. Over the corpus files of its formats, its output is byte for byte that of the command before: JSON, Markdown and text with the default render options, Markdown and text with `-furniture -stored -part-markers -loc-markers`, JSON and Markdown with `-children=separate`. `PartWriter` came with go-fast-core v0.6.0.
- **A Word 6/95 paragraph that the file says is numbered and that is given without its number is counted in `input.unread_content`** ("numbered paragraph (its number)", at warning), where nothing was said: an outline level's (`sprmPNLvlAnm` 1 to 9), a heading style's numbers (the kind of list and the descriptor the paragraph's style gives, or the style it is based on, where the paragraph's own properties do not say), and a numbered list's where Word was not seen to count it (an empty paragraph, one after an empty paragraph or a table, one in a table, one whose descriptor is not the run's, one numbered with the higher levels, `fNumber1`, `fNumberAcross` or `fRestartHdn`), and a numbered paragraph of a footnote, endnote, comment, header or footer. A paragraph given its number is not counted, nor one whose descriptor gives no number (a bullet's format, 255). What is read is unchanged: the numbers are still given only where Word was seen to count them (#58). `TestWord6UnnumberedParagraphs`.
- **A Word 6/95 template's AutoText is counted in `input.unread_content`** ("AutoText glossary (Word 6/95)", at warning), where nothing was said: a template (`fDot`) whose glossary document (a file information block at `pnNext` x 512 that says it holds only AutoText, `fGlsy`) has text. It is not read. Its entries are counted one by one ("AutoText entry (Word 6/95)"), as the glossary's `SttbfGlsy` and `PlcfGlsy` (at 0xA0 and 0xA8 of its file information block, where Word 97 has its own) tell them apart, read as the Word 6 templates added to the corpus (below) write them: the names a length byte, the name and a zero each, after the table's length; where each entry begins, then where the last ends and where the text ends. Where the two cannot be read or do not agree on the number of entries, the glossary is counted as one ("AutoText glossary (Word 6/95)"); a glossary that names no entry is not counted. The README says so. `TestWord6AutoText`, `TestWord6AutoTextEntries`.
- Of the corpus's `.doc` files, 3 dev files gain the numbered-paragraph count (49, 30 and 5; the PDFs Word made of the first two show such paragraphs with their numbers). No file of the corpus was a Word 6/95 template before those below were added: of their 15 templates with a glossary document, 8 have 1 to 5 entries, and 7 name none (their glossary is the text's last mark alone, which was counted as one glossary).
- **Active content whose instruction is not given as text is counted in `input.unread_content` as well** (at warning), as go-fast-core's README now says of code that is not read (go-fast-core #112):
  - A presentation's action whose target is not text: "action whose target is not text" (see "What an action of a presentation would run is read as text" below, which gives the rest as text). An action that runs a verb of an embedded object (an OLE action, `II_OLEAction`) is now `input.active_content` too, as go-fast-ooxml counts `ppaction://ole`; it was not counted at all.
  - A workbook that lists modules of a VBA project among its sheets (`BoundSheet8` type 6, Excel 5/95 module sheets) where the file has no VBA project that can be found: "VBA module sheet (macros)" in `input.active_content` and "VBA module sheet (its code)" in `input.unread_content`; nothing was said. With the project found, its code is read into the stored part as before. `TestModuleSheets`; `TestSheetsAndWhatTheyDeclare` now expects both for its module sheet.
- **A VBA module whose source text is empty is counted in `input.unread_content`** ("VBA module with no source text (its compiled code not read)", at warning), as go-fast-ooxml counts it: its source removed, so that only its compiled code (p-code) runs, or nothing at all; it was left out with nothing said. Any module of a Word document's, workbook's or presentation's project whose source is empty counts; the project is still `input.active_content`. `TestMacros` (Word document, workbook) and `TestPresentationObjects` now have such a module. Over the corpus (JSON, default options), 1 of the 2,013 dev files changes, POI's `60279.doc`, only by this warning; none of the 515 held-out files changes.
- **The macros a Word 97-2003 form field runs when it is entered and when it is left are given**, on the note of its code, in `entry_macro` and `exit_macro` (FFData's `xstzEntryMcr`, `xstzExitMcr`), and the field is counted in `input.active_content` as a "field that runs a macro", once however many it names, as a `MACROBUTTON` field is and as go-fast-odf counts a `text:execute-macro` field; they were skipped. go-fast-ooxml and go-fast-rtf are to give theirs under the same keys. `TestWordFormFieldMacros`.
- A document's warnings read a part at a time (`File.Parts` and `File.Warnings`, as the command reads it) lost active content that a part's reading found and nothing else in that part's tally did; it is kept now. Nothing raised such content before the form-field macros.
- Over the corpus with JSON and default options, these and the Word 6/95 entries above together: 13 of the 2,013 dev files change, each only in `input.unread_content`, `input.active_content` and the new `entry_macro` and `exit_macro`: 7 presentations (44 OLE actions, newly active and counted as unread, and one program action, already active, counted as unread), 3 Word documents with form-field macros (1, 4 and 2 macros), and the 3 Word 6/95 documents with numbered paragraphs; no dev workbook changes. 5 of the 515 held-out files change (3 .doc, 1 .ppt, 1 .xls), and only in those warnings and keys (compared by hash, not looked at).
- **What an action of a presentation would run is read as text**, as go-fast-pdf reads what a Launch action would start: a `code` block without a language, stored `macro`, of one line: "Action run macro: " and the macro's name, "Action start program: " and the program (the action's `MacroNameAtom`), "Action OLE verb: " and the number of the embedded object's verb (`oleVerb`), "Action open file: " and the address of a link to a file or another presentation (with or without `Options.Spans`). It records its location: the action's record, as bytes of the `PowerPoint Document` stream (`Loc.Path`, `Loc.Offset`, `Loc.Length`); a link written in several runs is one action, from the first run's record to the last's. There is a block for each action, however many run the same, so that each block traces to its source. The actions of a slide and of its notes page are given on the slide, after what it shows, as go-fast-pdf gives a page's scripts on the page; those of a master, the notes master and the handout master in the stored part, which a presentation with no macros now has for them, once however many slides show them. `input.active_content` says of these actions "(read as text into the stored part)", and they are no longer counted in `input.unread_content`. An action whose target is not text (no `MacroNameAtom`, or a link to a file whose address the presentation does not keep) is its own kind of active content, "action that starts a program, opens a file or runs a macro named by other than text", and is counted in `input.unread_content` as "action whose target is not text", as go-fast-pdf counts a Launch action's. `TestActionTargets`, `TestMasterActionTargets`; `TestOpenFileAction` and `TestActionsCountedPerLink` now expect the new wording, and the latter that each of a master's actions is given once, in the stored part. Over the corpus (JSON, default options), 8 of the 2,013 dev files change, all presentations, only by these blocks (44 OLE verbs, 1 program, 1 file: one for each action counted, each at a place of its own) and the two warnings: the actions that were counted as unread are all given as text now; no exit code changes. 3 of the 515 held-out files change, only in the same way, with 13 blocks for their 13 actions (compared by hash with these blocks and warnings taken out, not looked at).
- **A Word 6/95 document with no comments is no longer counted as holding one comment not read.** Word writes such a document's comments' story as its last mark alone (`ccpAtn` 1, a `PlcfandRef` of one position and no comment), and that story was counted in `input.unread_content` as "1 comment (Word 6/95)", as comment text whose references cannot be read; it is counted now only where the story has text, as the README says. The five Word 6/95 documents of the Microsoft Software Library's application notes that #117 adds to the corpus (WD1015, WD1114, WD1215, WD1216, WD1253) each had it, and lose it. Of the corpus's 37 Word 6/95 dev files, 2 change, LibreOffice's fuzzed `crash-3.doc` and `hang-1.doc`, whose `ccpAtn` is a number past the text: only that warning goes. None of the 10 held-out Word 6/95 files changes (compared by hash). `TestWord6CommentStoryMarkOnly`.
- A sheet's page headers and footers are read by go-fast-core's `headercode`, which go-fast-ooxml uses for `.xlsx` sheets too, in place of this library's copy of the same code. One fix comes with it: a character beyond ASCII written right after `&`, or within a colour's code (`&K` and six characters), was cut, and the bytes left of it were read as U+FFFD; it is kept whole now. Every other header and footer reads as before: JSON and Markdown (with headers and footers) over the 1,111 .xls workbooks of the corpus (890 development, 221 held out) are byte for byte the same.
- **The WordBasic macros of a Word 6/95 template are found, counted and named**, where nothing was said of them: the command table at `fcCmds` in the WordDocument stream (the records of Word 97's `Tcg` in [MS-DOC], coded as these versions write them, which the README describes). Each macro is `input.active_content` ("WordBasic macro"); its name and the description the file gives it are a paragraph of the stored part (`stored` `macro`, its name in `name`: "AutoOpen: Runs when the document opens."); its code, tokenized WordBasic, is not read and is counted in `input.unread_content` ("WordBasic macro (its code not read)", or "execute-only WordBasic macro (its code not read)" where it is XORed with a key). The table's menus and toolbars are stepped over. Every offset and length is checked against the table and the stream: a table that cannot be read to its end is `input.stream_damaged` ("the macro table"), the macros read before that kept; a macro whose code lies outside the stream is not counted. Any Word 6/95 file with a table is read, template or not (a `.doc` may be a template). `TestWord6Macros`, `TestWord6NoMacros`, `TestWord6MacrosUnnamed`, `TestWord6MacrosDamaged`, `FuzzMacros6`.
- **A Word 6/95 paragraph of an outline level or a numbered list whose descriptor gives text and no number (format 255) is given that text as its label**, as a bullet is given: a list item's marker, a numbered heading's, a table cell's text in front of its own; in a symbol font each character as the font's symbol. It was given no label, and nothing counted it. `TestWord6TextLabels`.
- **The corpus has 22 Word 6/95 files more**: 21 from seven application notes of the Microsoft Software Library (WD0264, WD1015, WD1025, WD1114, WD1215, WD1216, WD1253, each a self-extracting zip on a mirror of ftp.microsoft.com) and Wolfram's `MATHMACR.DOT` (MathSource 264): 17 templates with WordBasic macros (1 to 22 each), and 5 documents with none. They are listed in `testdata/corpus-dev.json` with their sources' terms (the notes may be copied unmodified, with all their components, not for profit; Wolfram's states no licence) and are not in the repository. All are development files, whatever their hash says. `testdata/fetch.py` downloads them (`mslib`, `wolfram`), and now undoes PKZIP's implode (method 6), which three of the notes use.
- Over the corpus's `.doc` files, JSON with default options, the three entries above: every one of the 17 templates gives its macros, each named (none execute-only, no table damaged), and the 8 with AutoText entries count them; the 5 documents without macros are unchanged. Of the 714 dev files from before, 4 change, each only by `input.stream_damaged` ("the macro table"): LibreOffice's fuzzed Word 6 files `crash-3.doc`, `hang-1.doc`, `ofz21168-1.doc` and `forcepoint92.doc`, whose command tables lie at offset 0, outside the stream, or do not begin with 0xFF. 1 of the 193 held-out files changes (run and compared by hash, not looked at).
- **The corpus manifest is one file per set**: `testdata/corpus.json` is now `testdata/corpus-dev.json` (2,035 files) and `testdata/corpus-heldout.json` (515), each entry unchanged, so that reading the development files' entries never shows a held-out file's name. The tests and scripts that read it (`internal/msbintest`, `testdata/fetch.py`, the oracle scripts, `bench/baseline.py`) read both and see the same files in the same order; `testdata/fetch.py` writes both, checks the hash of every file of both, and names only a development file it cannot fetch (a held-out one is counted).

## [0.12.0] - 2026-12-08

- **The module moved to `github.com/go-fast-docs/go-fast-msbin`**, with the repository, which is now in the go-fast-docs organisation. Import it by its new path. Earlier versions stay available under the old path, `github.com/AOShei/go-fast-msbin`, from the Go module proxy.
- Pins go-fast-core v0.5.0, the same move for core: its types now come from `github.com/go-fast-docs/go-fast-core`, which is why the minor version goes up. The documents the library returns are unchanged.
- The command gofastmsbin reads what it hands to go-fast-ooxml with v0.14.0 of it (from v0.10.1), at its new path; what changed between them is in go-fast-ooxml's changelog.

## [0.11.1] - 2026-12-07

- **With `Options.Cells`, the formulas of a workbook's cells count against the limit on text as they are read**, where only the cells' text did: a formula's text was taken from the budget only when the sheet's tables were made, after every cell of the sheet had been read and its formula kept. A formula that 52,959 cells share, written once in under a kilobyte and reading back as 32 KB for each cell, held 2,862 MiB under a `MaxTextBytes` of 4 MiB and 3,247 MiB under 16 MiB (with `MaxDecodedBytes` the same), and allocated 17,855 MiB; reading now stops once the formulas and stored values kept could not fit, and it holds 23 and 54 MiB and allocates 23 and 78 MiB. As before, the table keeps the rows that fit and `limit.exceeded` says the sheet is cut off. Within the limit nothing changes; a workbook cut off by it may be cut a few rows earlier, as a sheet already was for its text, and keep tables of fewer columns.
- **A formula's references to other sheets cost less**: each sheet's name, as a reference writes it (in quotes where it needs them), is written once for the workbook, not again for each reference of each cell, and a function's call is written once from its arguments. Reading the corpus's workbooks with `Options.Cells` makes 22% fewer allocations (9,937,530 to 7,756,600) and took 6.8% less time (median of 6, 2.69 s to 2.51 s, one worker on a shared machine); without `Options.Cells` 1.5% fewer allocations. The text of every formula is the same, which `FuzzFormula` now checks.
- **A presentation's compressed VBA project that expands past `MaxDecodedBytes` is `limit.exceeded`**, in the stored part, as an embedded object is; it was `input.stream_damaged`, and a project that expanded within what was left of the budget but that the budget could then not take was left out with no warning at all. A project that cannot be expanded is still `input.stream_damaged`. The project now costs 9.6 and 33.6 MiB at the most under limits of 4 and 16 MiB (5.6 and 17.6 before): a document that meets a limit is read a second time, in order, as any is. A workbook's or Word document's project is in the file itself, not compressed in a record, and was already read within the limits.
- **With `Options.Cells`, a cell has only its own formula**: a formula cell that is not given (its result is the empty string) left its formula to the next cell read that was not a formula, a number, a truth value or an error; the formula is now dropped with its cell. Over the corpus's 2,013 dev files with `Options.Cells`, 12 workbooks change, each only by losing such formulas (521 in all, 504 in one file); with default options none. `TestFormulaOfItsOwnCell`.
- **A presentation's compressed object that does not expand is `input.stream_damaged`, not `limit.exceeded`**: a chart or an equation read with its slide, and an embedded object listed or handed on, whose bytes kept compressed could not be expanded were said to be over the limit on what is decoded (and the embedded files after it "listed and not read") whenever there was such a limit, as there is by default. Only one that expands past the limit is `limit.exceeded` now; a damaged one is named among the streams not read to their end, and handed on as a child that says its storage is damaged, as a workbook's or a Word document's damaged object is. Over the corpus's 2,013 dev files one presentation changes, a damaged file from LibreOffice's fuzzing tests, whose two limit warnings become one more damaged stream. `TestPresentationDamagedCompressedObject`.
- **What a limit on decoded bytes leaves of a document is the same for any number of workers**: when a limit is met while several workers read the parts, the parts are read again in order, and that reading had only what the workers had left of the decode budget, which depended on how far each had got. Each reading now counts what it decodes on a budget of its own, taken from the document's only for the reading that is kept, so the reading in order has the whole budget, as a reading with one worker does. With one worker nothing changes. Over the corpus's 2,013 dev files, read with one worker and three times with all of them, under `MaxDecodedBytes` of 64 KiB (with and without `Options.Cells` and a text limit of 64 KiB) the readings now agree; before, 14 files (13 presentations and a workbook) gave the output of one worker only by chance. `TestPresentationDecodeLimitWorkers`.
- `TestAmplification` holds the first three, with every case about text read under both limits.
- Over the corpus's 2,528 files (dev and held-out, held-out run and counted only), JSON with default options and with `Options.Cells`, the first three changes together: no file changes. With `Options.Cells` and both limits at 64 KiB, 21 workbooks change, each cut off by the limit. The 5 presentations that differ there or under a `MaxDecodedBytes` of 64 KiB alone read the same before and after with one worker (see the workers, above).
- Pins go-fast-core v0.4.9, for `limittest` (tests only).

## [0.11.0] - 2026-12-06

- **A numbered paragraph of a Word 6/95 document has its number** (#58): it is a list item (`Ordered`, `Marker` such as "1.", "1)" or "(C)"), where it was a paragraph with no number. Word counts these numbers as it lays the page out; the file stores only each paragraph's kind of list and how its label is made (its format, the text around the number and its first number). They are counted as Microsoft Word showed them in PDFs it made of the dev Word 6/95 documents (Word for the web; Word 95 was not at hand):
  - The paragraphs of lists of numbers, bullets and no labels that follow one another make a run. Its numbered paragraphs count from the first number of their descriptor, across the paragraphs of bullets and with no label between them (Word was seen counting across bullets with text and across empty paragraphs with no label). A paragraph with text that is in none of these lists, an outline level's among them, ends the run, and the next numbered paragraph counts from its first number again.
  - Where Word was not seen, no number is given rather than one that may be wrong, up to the next paragraph that ends the run: a numbered paragraph that is empty or in a table, a run that goes on after an empty paragraph or a table, a paragraph whose descriptor is not the run's, and descriptors that number in tables, restart after headings or put the higher levels' numbers first. The formats are those Word 6 numbers with: 1, I, i, A and a.
  - A numbered heading keeps its number as its `Marker`. A page break inside a numbered paragraph does not count it twice; a section's mark ends its paragraph (where the run of the paragraph's properties ends).
  - Still not read: the numbers of outline levels and of heading styles. Word for the web's PDFs disagree with what the files themselves say for them (a document's own text, and a table of contents Word 6 wrote), so their counting is not known here.
  - `TestWord6Numbers`; `TestWord6Bullets` now expects its numbered paragraph's number.
- Over the corpus's 907 `.doc` files (714 dev, 193 held-out; held-out run and counted only), JSON with and without `-spans`, against 0.10.1: 6 files change, all Word 6/95 documents, and only by paragraphs that become numbered list items: 5 of the 38 dev ones (25 paragraphs, each number as in Word's PDF) and 1 of the 10 held-out ones (8 paragraphs). No Word 97 to 2003 document changes.

## [0.10.1] - 2026-12-05

- **Fields nested more than 64 deep cost a bit each, in every Word document**: past the bound, what is kept of a field is whether its result has begun, not the field, and the text in such fields is no longer checked against every field around it. A Word 97 to 2003 document of 200,000 nested fields with 20,000 characters in them took 80 s and allocated 198 MB; it takes 0.04 s and 110 MB (`TestWordFieldsNestedDeep`). As before, a field past the bound gives its result as text, its code is not kept, and `limit.exceeded` says so; one that brings in another file or runs a program is still counted, by its type number or else the first word of its code, and a picture in the result of an INCLUDEPICTURE field is counted with it. One thing such a field no longer does in a Word 97 to 2003 document: a HYPERLINK field past the bound gives no link (its address is in its code, which is not kept). Fields within the bound are read as before.
- **A Word 6/95 document's DDE fields are said** in `input.active_content`, as a Word 97 document's are; since 0.10.0 they were counted and never said. `TestWord6FieldBounds`.
- **A footnote or endnote of a Word 6/95 document records its location** (`Loc.Chars`, `Loc.CharsLength`): its story's characters in the document's one count, as a Word 97 note's; it had none, though the README said every block of a Word document has one. `TestWord6NotePlaces`.
- **A field in a Word 6/95 footnote or endnote is counted** in `input.external_reference` or `input.active_content`, as one in the body, a header or a comment is; it was not. `TestWord6NotePlaces`.
- **The bounds of a Word 6/95 document are said** (`limit.exceeded`), as a Word 97 document's are: comments past 1,048,576 (`TestWord6CommentsBound`), fields nested more than 64 deep and field codes longer than 65,536 bytes (`TestWord6FieldBounds`). A field nested past the bound is read as in a Word 97 document (above), where its code was read as the code of the field around it (or as text) and its marks ended the fields around it.
- **The `text.unmapped_glyphs` warning of a Word 6/95 document names the code page its characters were in** (a run's is its font's, since 0.10.0), all of them where there are several; it named the document's. `TestWord6UnmappedCodePage`.
- Comments in the Word 6/95 reader and the README's Status line brought up to date with what is read.
- Over the corpus's 907 `.doc` files (714 dev, 193 held-out; held-out run and counted only), JSON with and without `-spans`, against 0.10.0: 4 files change, all Word 6/95 documents: 3 of the 38 dev ones, only by the places of their 5 footnotes, and 1 of the 10 held-out ones. No Word 97 to 2003 document changes (652 dev, 172 held-out), nor any of the other 35, whose version the comparison did not tell. No file of the corpus nests fields past the bound, has a field code past its bound or comments past theirs, or has a DDE field.

## [0.10.0] - 2026-12-04

- **Word 6/95 documents give their headers and footers, comments, field codes and links**, as Word 97 to 2003 documents do; they were counted in `input.unread_content` and not read. What is read is checked against the files of the corpus and their LibreOffice twins:
  - **Headers and footers**: which story is which header or footer by the document's and each section's flags (grpfIhdt). The flags are numbered from the low bit, 0x01 the header of even pages; a section's changes begin with a count of two bytes. In every dev file with headers the stories the flags account for are all the stories there are. Before the text and after it, each text once, declared hidden where the document's own settings switch off every story that has it (even pages where pages do not face, first pages where no section has its own), as in Word 97.
  - **Comments**: notes after the paragraph that refers to them, with their author's name (`author`): a comment's record (20 bytes) gives the author's number at byte 10 among the owners' names, as the one dev file with comments shows (its LibreOffice twin names the same authors).
  - **Field codes** are notes after their paragraph (`stored` `field_code`), from the field's begin mark to its end mark; a HYPERLINK field's result is a link span with `Options.Spans`. A field that brings in another file is counted in `input.external_reference`, one that runs something in `input.active_content`.
  - A story of the headers that no section's flags account for is still counted in `input.unread_content`, and so is comment text whose references cannot be read.
  - `TestWord6HeadersFootersComments`; `TestWord95` gains its field codes.
- **A Word 6/95 run is decoded in the code page of its font's character set** (the run's font, sprmCFtc, over its character style's and its paragraph style's), where the whole document was decoded in one code page: a Japanese document's German text in a Western font is German ("zurück", "öffentlicher", "(§"), not Shift-JIS ("ﾖffentliche", "(ｧ", and U+FFFD for the "ü" of "zurück"). A font that names no character set (the default, symbols, the Macintosh's, the console's) is in the document's code page, as before. Only documents whose fonts name a code page other than the document's read their runs' properties for it. Of the 38 dev Word 6/95 documents one changes, and its non-ASCII words now all match its LibreOffice twin's (22 of 22, against none); decoding the Western character set in the document's code page instead changes nothing. One held-out document changes. `TestWord6MixedCodePages`.
- The README states two limits (#59, #63): row *i* of a workbook's table is the first row of its `Loc.Range` plus *i* (every one of 10,283 sheet tables of 300 dev workbooks has a row for each row of its range), so `Table.RowLocs` stays empty for workbooks; and a text box of a Word document's headers' story that no shape anchors is not given, since nothing says which header or footer it belongs to.
- An embedded object whose storage's name holds a C1 control character (U+0080 to U+009F) is given with no place (`Source.Origin`), as one with any other control character was: the place broke go-fast-core's `Validate` (found by FuzzExtract). Every name given as a path, an embedded workbook's stream for its chart's columns among them, is checked with go-fast-core's `PathOK`. `TestOriginPathControl`.
- Pins go-fast-core v0.4.6 (faster cleaning of non-ASCII text, and `PathOK`).
- List numbers of Word 6/95 numbered paragraphs stay unread (#58): Word counts them as it lays the page out, and how it counts them is not known well enough to give numbers that are right.
- Over the corpus (dev and held-out, held-out run and counted only): only Word 6/95 documents change, 17 dev and 5 held-out. Dev: 7 headers, 23 footers, 3 comments and 207 field codes gained, and 12 `input.unread_content` warnings replaced by what they counted; held-out: 10 headers, 15 footers and 440 field codes gained. No Word 97 to 2003 document changes.

## [0.9.0] - 2026-12-04

- **The picture an embedded object shows in a Word document names its document** (`Attrs["child"]`, go-fast-core's `AttrChild`, from 1): the picture in the result of the object's field. Its number is known when the body is read (the objects read in place, equations and Microsoft Graph charts, are no documents and take no number), so it is given in the parts streamed too. `TestWordObjectPictureNamesChild`.
- **An embedded object of a workbook says which sheet and cell it stands at** (`Source.Origin.Part` and `Loc.Range`, beside its storage in `Loc.Path`): from the Obj record that names its storage (`FtPictFmla`), at the cell its shape is anchored to. `TestWorkbookObjectSheet`.
- **An embedded object whose storage is so damaged that nothing of it could be read is listed** as a child with a `child.failed` warning, where it was left out: every object that is not a link or an equation now has a child, which is what lets its picture's number be known before the objects are handed on.
- Over the corpus (dev and held-out, held-out run and counted only): output the same but for these; 290 dev and 25 held-out pictures name their object's document; 33 of the 37 dev workbook objects name their sheet and cell; one dev file gains the child of a damaged object.

## [0.8.0] - 2026-12-04

- **Each column of an Excel 97-2003 chart's table says which cells it is taken from** (`Table.ColLocs`, go-fast-core v0.4.2; the source-traceability audit's fix 10): its series' reference (BRAI) written as a formula writes it, with its sheet (`Data!$B$2:$B$9`), the categories' range for each category column. A reference to the chart's own sheet is given its sheet's name; one that is not one range of this workbook (another workbook's cells, a defined name) gives none. A Microsoft Graph chart of a Word document whose series name cells of its data sheet names the object's workbook stream (`Loc.Path`, `ObjectPool/_2001/Workbook`); one of a presentation, a record of its stream with no path, gives none. `TestShapesPicturesAndCharts`, `TestWordGraphChartRanges`.
- **The command has `-loc-markers`** (go-fast-core v0.4.2): in Markdown and text, a line before each block with its place.
- Pins go-fast-core v0.4.2. Over the corpus (dev and held-out, held-out run and counted only): output the same but for the column places; 894 of 1,169 dev and 125 of 153 held-out `.xls` chart columns have one; the workbooks embedded in `.ppt` and `.doc` files name their own cells.

## [0.7.0] - 2026-12-03

- **Every embedded object says where it stands, as far as the file says** (`Source.Origin`, go-fast-core v0.4; the source-traceability audit's fix 9): a Word document's object its body and its storage in the compound file (`Loc.Path`, `ObjectPool/_989232967`); a workbook's its storage; a presentation's the first slide that shows it (`Part`), from the shapes that refer to it. Over the dev files: every `.doc` (368) and `.xls` (37) object, and 446 of the 471 `.ppt` objects (the others are shown on no slide: on notes pages or masters). Not yet: the picture an object shows in a Word document naming its document, and a workbook object's sheet. `TestObjectOrigins`. Pins go-fast-core v0.4.1.
- **The command writes embedded objects as documents of their own with `-children=separate`**, each after its file with its `source.origin`; JSON is then a document a line rather than a part at a time.

## [0.6.0] - 2026-12-03

- **Every block of a Word document records its location, as character positions** (`Loc.Chars`/`CharsLength`, go-fast-core v0.4.0; the source-traceability audit's fix 6: `.doc` blocks had no place but a bookmark, 2.6%). Word counts a document's text in character positions (UTF-16 code units), one count over all its stories; a `.doc` has no byte place a reader opens. A paragraph covers its characters, its mark included; a table and **each row** (`Table.RowLocs`, new) from its first paragraph to the mark that ends its last row; a footnote, endnote or comment its story's characters; a field's code note its field from begin to end mark (a table of contents' over all its paragraphs); a picture, text a tracked change removed, a drop-down field's entries, the characters of their paragraph; a run of code paragraphs joined into one block, all of them. Word 6 and 95 too.
- Over the dev `.doc` files: 99.98% of body blocks are placed (83,749 of 83,762). Read straight from the document's text at each place (`doc.TextAt`), 98.7% of placed Word 97-2003 blocks hold their words in order; the others hold text that is not stored there as characters (a drop-down field's entries, computed list labels, a symbol font's characters, WordArt placed at its paragraph, equations, merged cells' text in another order) — `TestDocCharsCorpus`, which requires 98%. Output otherwise the same over every `.doc`, `.xls` and `.ppt` of the corpus, dev and held-out (held-out run and counted only), with and without spans. `FuzzWord` 200 s.
- Cost on the dev `.doc` files: +0.85% instructions, +1.9% bytes (the rows' places).

## [0.5.2] - 2026-12-03

- **Word 95 files with extended characters are read in full.** A Word 6 or 95 file whose header sets the flag fExtChar, saved with a piece table, holds its text in pieces as Word 97 does, in units of two bytes but where a piece says it is of bytes. (Corrected under Unreleased, 2026-12-11: those units are not UTF-16 but characters of the run's code page, one or two bytes each; this release read them as UTF-16, which held for Bug51944's ASCII text and not for its two units past ASCII, nor for the Korean, Chinese and Traditional Chinese files of the corpus.) Every piece was read as bytes, so such a file gave half its text, garbled (`poi/test-data/document/Bug51944.doc` of the corpus: 1,661 characters, against 3,294 now, word for word those of its LibreOffice twin but three, where the file holds the code units U+350D and U+1092, which LibreOffice shows as "5" and "’"). Characters past ASCII and pairs of surrogates are read as they are; runs, paragraphs and notes, whose places count characters, fall where they should (`TestWord6WideText`). A file without that flag, or without a piece table, is read as before: no other `.doc` of the corpus changes (dev and held-out, held-out run and counted only).
- **Word 6 and 95 text is read faster**: the piece that holds a character is looked for only past the end of the last one, not for each character. 17% fewer instructions over the corpus's other 33 dev Word 6/95 files; output unchanged.

## [0.5.1] - 2026-12-03

- **Pins go-fast-core v0.3.1; embedded objects are handed over with `OwnedBytes`.** The file of an embedded object (of a Word file or an Excel workbook, read by core's `oleobject` into a buffer of its own) and an object of a presentation (expanded for the call, or a record of the presentation's stream, which is read into a buffer of its own and not written into after it is decrypted) are given to `Options.Child` as `gofastcore.OwnedBytes(data)` instead of `bytes.NewReader(data)`, so that go-fast-pdf reads an embedded PDF in place, without a second copy. The output is unchanged.

- **The command pins go-fast-ooxml v0.10.1**, which hands its embedded files over the same way.

## [0.5.0] - 2026-12-03

- **A macro's language is `Block.Language` (go-fast-core v0.3.0, schema 0.4)**, `"language"` on the block in JSON, where it was `Attrs["language"]`: VBA modules (`vba`) and Excel 4 macro sheets (`excel4`) in the stored part. Pins go-fast-ooxml v0.10.0 for the command.

## [0.4.0] - 2026-12-02

- **Requires Go 1.26** (was 1.25), the oldest Go release still supported, as every module of the series now does (go-fast-core's README, Series conventions: the minimum follows Go's supported releases). CI tests Go 1.26 and the latest stable release.
- **Pins go-fast-core v0.2.5; the command writes its JSON with core's
  `AppendJSON`** (`Document.AppendJSON` for the document's own fields
  and what follows its parts, `Part.AppendJSON` and `Block.AppendJSON`
  for each part and block, indented to the depth they stand at), in
  place of `encoding/json`, and the cells of a table with core's
  `AppendJSONString` (v0.2.5), straight into the output's buffer, so the
  whole document is in the form `AppendJSON` writes on every toolchain
  (built by Go 1.26, `encoding/json` would write a byte that is not
  UTF-8 in a cell as `\ufffd`, and U+FFFD everywhere else). The command
  no longer encodes with `encoding/json`, and the program is about 1 MB
  smaller. The go-fast-ooxml pin
  is unchanged. The command still writes a part at a time, a block at a
  time and a table a row at a time, never the whole document's encoding,
  and the output is the same bytes: the command at the previous main and
  this one, run over the 2,531 .doc, .xls and .ppt files of the corpus
  (the shared corpus has none) (one input indented; 40 inputs to a run,
  one line each; with `-spans`, `-cells` and `-workers 4`; Markdown),
  wrote the same standard output, standard error and exit status in all
  5,260 runs of each. The command keeps one buffer from one document to
  the next, dropped after a document that grew it past 64 MiB; it holds
  about one block's encoding. Whole-command instructions (every
  instruction of the process, one worker, each batch in runs of 100
  files, the fewest of 5 rounds), against the previous main: .doc (908
  files) −15.8%, .xls (1,112) −5.5%, .ppt (511) −15.6%. Of that, core
  v0.2.4 with the command as it was gives −0.8%, −1.4% and −0.7%; the
  JSON writing alone −15.1%, −4.2% and −15.0%. Peak resident memory, the
  least of 5 runs: `large.xls` 94.5 MiB before and after, `large.doc`
  69.6 to 67.6 MiB, the largest .ppt that reads (17 MB) 40.4 to 40.6
  MiB, all with one worker; over each batch's runs, the largest peak
  went from 75.8 to 78.0 MiB (.doc), 201.5 to 205.7 MiB (.xls) and 63.8
  to 66.0 MiB (.ppt). The cells written with `AppendJSONString` in place
  of `encoding/json` (measured last, against the main that already had
  the rest): writing the rows of every sheet of the .xls batch (22.1
  million cells) takes the same instructions (+0.1%), the whole command
  .doc −1.1%, .xls −0.2%, .ppt −0.9%; the same bytes in all 5,260 runs.

## [0.3.0] - 2026-12-02

- **Pins go-fast-core v0.2.3.** The command uses core's
  `Document.Remarks` (the line on standard error naming a document's
  warnings of severity error) and `PointToGofast` (the message of an
  embedded file it does not read names `gofast`) in place of its own
  copies; what it writes is the same.
- **The command's message for an embedded file it does not read names
  `gofast`**: such a file is listed with `child.unsupported`, and the
  message now ends "the command gofast of github.com/AOShei/go-fast reads
  embedded files of every go-fast format", as in every go-fast command.
### Added

- **Excel: page headers and footers** (M10), as go-fast-ooxml gives a
  .xlsx sheet's `headerFooter` (its O5): the Header and Footer records,
  and the HeaderFooter record's texts for the even pages and the first
  page (Excel 2007 on), are `header` and `footer` blocks of the sheet,
  the headers before its cells and the footers after them. The left,
  centre and right sections are a tab apart; the fields Excel fills in
  are written as its dialog names them (`&[Page]`, `&[Pages]`, `&[Date]`,
  `&[Time]`, `&[File]`, `&[Tab]`, `&[Path]`, `&[Picture]`); "&&" is an
  "&"; fonts, sizes, colours and the like are left out. An even page's
  where odd and even pages do not differ, and a first page's where the
  first does not, are declared `hidden`. A custom view's are not the
  sheet's. Excel 5/95 is read too. Before, they were lost with no
  warning.
  - **In the corpus:** 267 of 863 development workbooks gain 428 headers
    (6 hidden) and 544 footers (8 hidden); 58 of 213 held out gain 79
    headers and 83 footers (1 hidden each). 70 development and 9
    held-out sheets that had no text now have these.
  - **Against the .xlsx twins read by go-fast-ooxml:** 946 headers and
    footers agree (159 held out). Of those only here, 25 hold a picture
    (`&[Picture]`), which LibreOffice leaves out of the .xlsx, and 1 is a
    first page's, which it leaves out too. Of those only in the twin, 96
    are LibreOffice's own ("&[Tab]", "Page &[Page]") for sheets with none,
    and 18 are of chart sheets, which LibreOffice turns into worksheets:
    a chart sheet's are not read, as go-fast-ooxml reads none of a
    `chartsheet`.
- **Excel: the messages of data validations** (O6), as go-fast-ooxml
  gives a .xlsx file's: the title and text of the input message and of
  the error message, of any kind of validation, are `note` blocks of type
  `attribute` at the cells it is for, the attribute's name (`promptTitle`,
  `prompt`, `errorTitle`, `error`) in `attribute`, the ranges in
  `Loc.Range` as the file writes them, following the table those cells
  are in. Before, they were lost with no warning.
  - **In the corpus:** 27 development workbooks gain 810 notes (116
    prompt titles, 143 prompts, 215 error titles, 336 errors); 8 held out
    gain 88.
  - **Against the .xlsx twins:** 808 of the 810 development notes and
    all 88 held out have a note of the twin with the same attribute and
    text. Their ranges differ where LibreOffice cuts a whole column down
    to the rows in use and orders the ranges anew (B1:B65536 here,
    B1:B1030 in the twin).
- **Word: a template's AutoText** is read into the stored part, after
  the document variables, as go-fast-ooxml reads a .dotx file's building
  blocks: a template keeps it in a glossary document, a second document
  in the same streams whose file information block is at `pnNext` × 512
  ([MS-DOC] 2.5.2, `fGlsy`), its items named by `SttbfGlsy` and placed by
  `PlcfGlsy`. Each item is read as the body is, its blocks `stored`
  `building_block` with the item's name in `name`; a named AutoText item
  has `gallery` `autoTxt`, the gallery Word gives AutoText in a .dotx
  file, and a formatted AutoCorrect item none. An item with no text
  gives nothing. No file of the corpus has AutoText (two templates, one
  held out, have none); the reading is tested on a template written by
  the test harness.

- **Excel: pivot caches whose source is gone** (B3), as go-fast-ooxml
  reads a .xlsx file's: where a cache's source ([MS-XLS] SXVS and its
  DConRef, DConName or DConBin, or the ranges of a consolidation) is
  another workbook, a database, scenarios, or a sheet or name the
  workbook no longer has, its stream in the `_SX_DB_CUR` storage is read
  into the stored part, after the properties and the macros: a `table`
  with `stored` `pivot_cache`, its fields' names as the header row and a
  row for each record (values named by number in SXDBB, or given in
  place), or, for a cache that keeps no records, the values each field
  takes, a column each. Values are written as go-fast-ooxml writes a
  .xlsx cache's (numbers to fifteen digits, TRUE and FALSE, dates in ISO
  8601, a time alone on 1899-12-31). A cache fed from outside the file
  counts once in `input.external_reference`. Before, the records were
  not read, and not counted.
  - **In the corpus:** 3 development workbooks and 1 held out each gain
    one cache, all fed from another workbook (9,613, 1,197 and 768
    records, each as many as the cache says it holds), and one more
    reference outside the file; nothing else changes. The other 18
    development and 3 held-out caches are drawn from a sheet of their
    workbook. LibreOffice leaves out of the .xlsx twins the caches whose
    source is another workbook, so the twins cannot be compared.
  - **Not read:** the formulas of calculated fields (SxFmla, whose
    field names are PtgSxName tokens the formula reader does not know
    yet), which go-fast-ooxml gives for a .xlsx file as "Name:
    =formula"; one development and one held-out cache have one.

- The handout master of a presentation gives its header, footer and text
  of its own once, with the first slide, as `header` and `footer`
  (declared `hidden` where the record of what notes pages and handouts
  show says so), as go-fast-ooxml gives a .pptx handout master (O10). It
  was not read. In the corpus 40 development presentations gain 49
  headers and footers (most the author's name in the footer) and 11 held
  out 16.
- A drop-down form field of a Word document gives its entries as a
  `choices` note after its paragraph, one per line, with the field's name
  in `field`, from its form field data, as go-fast-rtf and go-fast-odf
  give theirs; what was chosen is the field's result, text, as before.
  They were counted in `input.unread_content`, as they still are where
  the data cannot be read. In the corpus 7 development documents gain 17
  lists.
- A Microsoft Graph chart embedded in a Word document (`EMBED
  MSGraph.Chart.8`) is read in place from its datasheet, as on a slide: a
  chart table after the paragraph where its picture stands, in place of
  the picture; it is no longer an embedded file nobody reads. In the
  corpus 2 development documents gain 10 charts.
- A comment of a Word document saved by Word 2002 or later says when it
  was made (`Attrs["date"]`, from the ATRDPost10 of the file's
  `AtrdExtra`), as go-fast-ooxml gives `w:date`. In the corpus 16
  development and 2 held-out documents gain dates.
- The text of a WordArt shape in a Word document (`gtextUNICODE`: a
  watermark is one, in a header) is the shape's text, a paragraph a line
  after the paragraph it is anchored in, a line of the header in a
  header, as the readers of workbooks and presentations give it and as
  go-fast-ooxml and go-fast-rtf give theirs. It was left out without a
  word. In the corpus 12 development documents gain it (11 header or
  footer lines, 3 paragraphs; a watermark repeated in each section's
  header is given once, as every header text is) and 2 held out.
- Word's horizontal line (Format, Borders and Shading, Horizontal Line: a
  shape in the line of the text its properties mark one, `fHorizRule`)
  is a `thematic_break` in the body, as go-fast-ooxml gives `o:hr` and
  go-fast-rtf `fHorizRule`; it gave nothing, or the picture of the line
  where it had one. In a table, a header, a note or a text box it stays
  as it was. In the corpus 5 development documents gain 9 breaks and 1
  held-out document 4.
- A Word 6/95 document says what it has that this library does not
  read: its comments ("3 comments (Word 6/95)", counted by their
  references) and its headers and footers (the stories of them with
  text, "2 headers or footers (Word 6/95)"), in `input.unread_content`.
  They were lost without a word; reading them waits for the Word 6
  specification. In the corpus 17 development and 5 held-out documents
  gain the warning.
- **`Image.Href`** (go-fast-core v0.1.33): a picture that is itself a link
  says where it leads, whether or not `Options.Spans` is set (it is a
  field of the image, not a span, as go-fast-rtf gives it), and is charged
  to the text budget with its description:
  - on a slide or a master, a picture whose click follows a link
    (InteractiveInfo, "Hyperlink to: URL" and the like), at the address
    its text would be given; not what the mouse passing over it does,
    nor a click that starts a program, runs a macro or opens a file
    (active content), nor a jump to a slide of the presentation;
  - in a Word document, a picture in the line of the text that stands in
    the result of a `HYPERLINK` field, at the field's address; and a
    picture (in the line or drawn over the page) with a hyperlink of its
    own (`pihlShape`);
  - on a sheet, a picture with a hyperlink of its own (`pihlShape`): an
    address, or `#Sheet!A1` for a place in the workbook.
  `Markdown()` writes the link around the picture. A hyperlink of the
  drawing layer is read as a cell's (`HLink`) is, by one reader. In the
  corpus 17 files of the development set gain 39 linked pictures (9
  presentations 30, 7 Word documents 7: 6 by a `HYPERLINK` field and 1 by
  `pihlShape` on a picture over the page, 1 workbook 2, to places in
  it), and 5 held out gain 36.
- `input.external_reference` counts pictures linked to a file or an
  address (the shape's `pibFlags` says the picture is linked), in the
  three formats (in a presentation, on its slides and masters and not on
  its notes pages: speaker's notes are text with their formatting, as
  current PowerPoint lets them be, in a .ppt file as in a .pptx one),
  and in Word documents the fields that bring in a file:
  `INCLUDEPICTURE`, `INCLUDETEXT`, `INCLUDE`, `LINK` and `IMPORT`, as
  go-fast-rtf counts them. A linked picture that is the result of an
  `INCLUDEPICTURE` field, and a `LINK` field whose object is a linked
  object, are counted once. A `DDE` or `DDEAUTO` field of a Word
  document is `input.active_content`. Nothing is fetched or run.
- In a Word document of Word 97 to 2003, a header or footer the
  document's own settings switch off is declared `hidden`, with the
  field codes that follow it: a first-page one where no section that
  uses it has a different first page, an even-page one where the
  document does not have different odd and even pages, as go-fast-ooxml
  declares them. A header or footer whose text is that of one that is
  shown is given once, as before, and is shown.

- A table on a slide has the name of its group in `Attrs["name"]`
  (`wzName`, "Table 3"), as go-fast-ooxml gives a table on a slide its
  frame's name and go-fast-odf its frame's: cleaned, held to the length
  of a name with a cut said by `limit.exceeded`, and not charged to the
  text budget. A group with no name gives the table none; PowerPoint 97
  to 2003 writes no names, so most tables of such files have none. In the
  corpus 9 tables of 7 presentations gain a name; 450 have none.

### Changed

- **go-fast-core v0.2.2 is required.** Its `oleobject` gives an embedded
  object's storage whose only stream that could hold the file is empty
  as the storage itself (`application/x-ole-storage`), and its `xmlscan`
  (used here by go-fast-ooxml, for the Office Open XML files embedded in
  a document) reads end tags and prefixes as strictly as XML requires.
  Over the test corpus (8,067 files, the held-out ones run and counted
  only), as JSON with spans and cells, the output is byte for byte the
  same. The command keeps go-fast-ooxml at
  `v0.7.7-0.20261201190836-bb27233ba9e7`.
- **Spans give only the formatting of the run and its character
  style** (Andrew's decision), as go-fast-ooxml gives a .docx file's:
  bold, italic, underline, strike-through, super- and subscript that a
  paragraph's style gives every run of the paragraph are no longer
  spans, in Word 97 to 2003 and in Word 6/95 documents. A run that sets
  one of them itself (on, or the opposite of its paragraph's style), or
  whose character style does, is a span as before. Hidden text is
  declared whatever sets it, its paragraph's style included, as before.
  - **In the corpus** (spans on): 234 of 714 development Word documents
    and 62 of 193 held out change. Styled spans: bold 23,685 to 18,163,
    italic 12,854 to 11,642, underline 6,549 to 6,195, superscript
    1,895 to 1,756; strike-through and subscript unchanged.
  - **Against the .docx twins** (857 documents, the 13.9 million
    characters of the blocks both libraries give with the same text):
    the characters whose styles agree with go-fast-ooxml's rise from
    98.22% to 99.60% (development 98.26% to 99.58%, held out 98.09% to
    99.63%). Bold that only this library gave falls from 163,311
    characters to 7,628, italic from 55,192 to 9,382, superscript from
    12,847 to 7. Bold that only go-fast-ooxml gives rises from 1,174 to
    1,488 characters, in two documents: there LibreOffice wrote a
    caption style's bold as the run's own and left the paragraph with
    no style.

- **Custom properties are stored data.** A property the author or a
  program defined is a block of the stored part, `stored`
  `custom_property`, its name as written in `name` and the text "name:
  value", as go-fast-core v0.2.0 asks of every library (T10); it was in
  `Metadata.Extra` as `custom.<name>`, the name in lower case. The
  stored part comes after the document variables of a Word document and
  before its VBA projects; a file with custom properties and nothing
  else stored now has a stored part. In the corpus 218 development and
  64 held-out files change (213 of them gain a stored part).
- The names of a Word document's paragraph styles are read by
  go-fast-core's `KindOfStyle`, the one table every library uses: as
  before for Title, Subtitle, Heading 1 to 9, the quotation and the code
  styles; new, LibreOffice's Heading 10 (a heading clamped to level 6,
  its level in `Attrs["level"]`), its escaped names
  (`Preformatted_20_Text`), and an empty paragraph of the Horizontal
  Line style in the body, a `thematic_break`. No file of the corpus
  changes. Word 6/95 documents keep knowing headings by their built-in
  style numbers.
- Embedded objects of Word documents and workbooks are read with
  go-fast-core's `oleobject` (the code moved there from this library's
  `internal/embed`, which keeps finding the storages and handing the
  files on). The same files are handed on with the same names, except
  that an object holding an equation of Equation Editor or MathType
  ("Equation Native") that is not read as text is no longer handed on as
  a compound file nobody reads: it is counted in `input.unread_content`
  ("1 equation"), as core's package says of it. A packaged file whose
  name is cut to a label's length says so (`limit.exceeded`). No file of
  the corpus changes.
- **One warning per shared code, worded by go-fast-core v0.2.0.** Active
  content is one `input.active_content` for the document, worded by
  `ActiveContentMessage` with the kinds go-fast-ooxml names ("1 VBA
  project (macros) (read as text into the stored part), 2 DDE fields,
  which ask another program for data; none of it is run"); a workbook
  with a VBA project and macro sheets gave two. The property streams that
  could not be read to their end are named in the one
  `input.stream_damaged` with the other streams ("2 streams could not be
  read to their end (the property stream SummaryInformation, ...)"),
  where each gave a warning of its own; `input.repaired` for a damaged
  compound file and for a presentation's edits found by search is one
  warning naming both. The text and decode budgets' `limit.exceeded` is
  worded by `TextLimitMessage` and `DecodeLimitMessage` ("the limit on
  text (Limits.MaxTextBytes) was reached; the sheet is cut off there").
  In the corpus 162 development and 45 held-out files change wording;
  16 development files lose a second `input.stream_damaged` and 3 a
  second `input.repaired`, 1 a second `input.active_content`.
- Requires `go-fast-core` v0.2.0 (schema 0.3). The command reads
  embedded Office Open XML files with go-fast-ooxml at the commit that
  moved it to core v0.2.0 (a pseudo-version,
  v0.7.7-0.20261201190836-bb27233ba9e7): v0.7.6 imports core's package
  `hidden`, which v0.2.0 removes. The release pins go-fast-ooxml v0.8.0
  in its place.
- **The command says where files of other formats are read.** An
  embedded file that is neither a binary Office file nor an Office Open
  XML file is still listed only (`child.unsupported`); the command's
  documentation and the README now name the umbrella command `gofast` of
  go-fast, which reads documents with files of other formats in them.
  Library commands hand embedded files only to the extractors they
  already import, one way (go-fast-core's README, Dependencies).
- **Word list numbering is go-fast-core's `numbering`** (core v0.2.1),
  the engine go-fast-ooxml and go-fast-rtf count lists with too. This
  library still reads the list table and its overrides (PlfLst, PlfLfo)
  into `numbering.Lists` (a level's paragraph style by its number, as
  text); its own copy of the engine is gone. Requires `go-fast-core`
  v0.2.1. Over the 907 Word documents of the corpus the output is byte
  for byte the same.

- **A shape with a large table of properties is read in time in
  proportion to it** (F3 of the second benchmark): each property of an
  OfficeArt table (an OPT record, up to 4,095 properties) was looked for
  among those read before it, so a large table took time in the square
  of its size. Past 32 properties on a shape, a mark of the numbers it
  has (a bitset, allocated once per reader) lets a new property be added
  without a search; a property given again still keeps the later value.
  Smaller tables are read as before. Measured in-process with one worker
  (user-space instructions, base and head in turns, best of six rounds):
  `001016.ppt` 16.00 to 3.66 million instructions (-77%), `003653.ppt`
  5.17 to 2.61 million (-49%), the 510 presentations of the corpus -1.5%,
  `large.ppt` unchanged (+0.08%, within the spread of the runs);
  allocations of the batch +0.01%. The output of every file of the
  corpus is byte for byte the same, with and without spans and images.
- Reading a presentation takes fewer instructions and allocations, with
  the same output: the reading order works in buffers the slide's reader
  keeps and sorts indices, not copies of the shapes; the fields of a text
  are a slice, not a map; a shape's properties are a slice reused from
  shape to shape, not two maps per shape (in Word and Excel drawings
  too); a character's symbol font is looked up only where its font is
  one. Measured in process against the release before, one worker, user
  instructions: `generated/large.ppt` -23.5% instructions, -27.7%
  allocations, -13.6% bytes allocated; the 510 presentations of the
  corpus -11.1%, -21.0%, -4.3%; Word documents -0.5% and -2.1%
  allocations; workbooks unchanged.
- **`input.unread_content` is worded by go-fast-core's
  `UnreadContentMessage`**, as in every library: each kind with how many,
  in the singular or the plural as the number asks, the most numerous
  first ("2 objects in speaker notes, 1 chart in speaker notes"; it was
  "1 chart in speaker notes, 2 object in speaker notes", the notes kinds
  in the singular whatever the number and "10" sorted before "2"). The
  kinds of speaker notes are go-fast-ooxml's, word for word, with their
  plurals ("pictures in speaker notes", "audio or video clips in speaker
  notes"), and the sounds and videos of a presentation are "audio or
  video clips", as go-fast-ooxml names a clip on a slide (they were
  "sounds" and "videos"). The numbers do not change. One action that is
  active content is "1 action that starts a program, opens a file or runs
  a macro; none was run" (it was "1 actions that start ..."), as in
  go-fast-ooxml. In the corpus the wording changes in 29 files of the
  development set and 6 held out (`input.unread_content`) and in 2 and 2
  (`input.active_content`); no count changes.
- **The shapes of a slide and of a notes page are read in go-fast-core's
  order** (package `order`, moved there from go-fast-ooxml), built as
  go-fast-ooxml builds it for a .pptx slide, so that a presentation reads
  in the same order in either format: the title first; then each
  top-level shape or group as one unit, at the box around what in it is
  read, from the top down and left to right among units that start above
  the middle of the first of them; what lies wholly outside the slide (or
  the notes page) after what is on it; what has no place last; and the
  shapes of a group in the same order among themselves. Before, every
  shape was sorted by its top, then its left, groups or not. In the
  corpus 972 of the 6,103 slides of 193 of the 409 presentations of the
  development set change order (and 45 slides of presentations embedded
  in other files), and 205 of 1,282 slides of 45 of 101 presentations
  held out (and 16 embedded); the text of no slide changes.
- **A region of a sheet is one table, however large.** go-fast is not a
  text splitter or chunker (go-fast-core's series convention): a region
  of more than 1,048,576 cells was written as several tables, each a run
  of its rows, the later ones continuing the one before; it is now one
  table, as go-fast-ooxml now gives it. The cells a workbook may hold
  (`Extractor.MaxCells`, 20 million) and the text budget bound it, as
  they did: past either, the table keeps the rows that fit and
  `limit.exceeded` says so. A sparse region is still written as tables of
  one row each (`table.region_split`). In the corpus two workbooks of the
  development set (govdocs 000034 and 000043, a region of 25 and 26
  columns by some 50,000 rows) and one held out give one table where they
  gave two; notes on its cells now follow the whole table. Peak memory
  and time do not change: a generated sheet of 65,536 rows by 64 columns
  (4.2 million cells, four tables before) peaks at 359 MB either way in
  0.23 s (JSON), under a 4 GB cap; `generated/large.xls` (1,966,080 cells
  on three sheets, never cut) at 160 MB in 0.10 s, before and after.
- Speaker notes of a presentation are text with its formatting, read as
  go-fast-ooxml reads them in a .pptx file (one definition for both
  libraries). The text of every shape of a notes page is a speaker's
  note, as before, with its links (not counted in
  `input.external_reference`, as before), now in the order the shapes of
  a slide are read in (from the top down, then from the left across;
  before, in the order of the file). New:
  - a table on a notes page is a `table` block, named as on a slide
    (before, it was left out);
  - the page's own header and footer follow its notes (before, they were
    among them), and the notes master is read: its header and footer,
    where the page has none of its own, and its own text follow as
    `header` and `footer`, a header or footer the presentation does not
    show declared `hidden`;
  - the date and page-number placeholders of a notes page are not given
    (before, they were footers); a page-number field in text shows the
    slide's number, as before;
  - pictures, Microsoft Graph charts, sounds and videos and other
    embedded objects (equations among them) on a notes page are counted
    in `input.unread_content` as "picture in speaker notes", "chart in
    speaker notes", "audio or video clip in speaker notes" and "object
    in speaker notes", word for word as go-fast-ooxml names them (in the
    singular whatever the number: "2 object in speaker notes"; before,
    nothing said they were there), and a chart
    or an equation only notes pages show is listed with the embedded
    files (before, it was in neither).

  In the corpus 19 presentations of the development set and 8 held out
  change. The notes master gives headers and footers in 15 of them (in
  5, the text box of its page number, "Page 3" or "3"); in 6 the notes
  of a page change order; one held-out presentation counts an object in
  its speaker notes, now an embedded file. No date or page-number
  placeholder of a notes page in the corpus has text.
- A click action of a presentation that opens a file ("Hyperlink to:
  Other File", the `ppaction://hlinkfile` of a .pptx file) is counted in
  `input.active_content` with the actions that start a program or run a
  macro, as go-fast-core's README lists an action that opens a file and
  as go-fast-ooxml counts `ppaction://hlinkfile`; on text its address is
  still given as a link's. The message is go-fast-ooxml's: "N actions
  that start a program, open a file or run a macro; none was run" (it
  said "actions on slides that start a program or run a macro"). In the
  corpus one presentation of the development set and one held out gain
  the warning, and one changes only its wording.
- The message of `input.external_reference` is worded by go-fast-core's
  `ExternalReferenceMessage`, as in every library: "3 references to
  files or addresses outside the document; nothing was fetched" (it was
  "3 links to files outside the document; nothing was fetched"). The
  number is the same. In the corpus 88 files of the development set and
  25 held out change wording only.
- A click action of a presentation that opens another presentation
  ("Hyperlink to: Other PowerPoint Presentation", the
  `ppaction://hlinkpres` of a .pptx file) is counted in
  `input.active_content` with the actions that open a file, with the same
  message, as go-fast-ooxml counts it: it opens a file, which may run
  what it holds. On text its address is still given as the link's; a
  picture it is on is not given it as `Image.Href`. In the corpus one
  held-out presentation gains the warning; none of the development set
  has such an action.
- Actions of a presentation that are active content (start a program,
  run a macro, open a file) are counted once per link, as go-fast-ooxml
  counts them and as go-fast-core counts places: a link the file writes
  in several runs, each with its action, the runs one after the other and
  the actions the same, is one (it was one per run); a shape whose click
  and mouse-over both are such actions is one (it was two); an action of
  a master or of the notes master is counted once for the presentation,
  as their linked pictures are (it was counted for each slide where the
  master's text has fields to fill in, and not at all otherwise). No file
  of the corpus changes: two presentations of the development set have
  such an action, one each.
- Requires `go-fast-core` v0.1.34 (was v0.1.32), which brings
  `Image.Href`, `ExternalReferenceMessage` (v0.1.33),
  `UnreadContentMessage` and the shared reading order of drawn pages,
  `order` (v0.1.34). v0.1.34 also decodes the DOS code pages 437 and 850
  and corrects 20 two-byte pairs of GB18030; no text of the corpus is in
  them (no file changes with the pin alone).

### Fixed

- **A list item in a table cell keeps its label as text of the cell,
  even where the label is all the cell holds** (Andrew's decision; as
  go-fast-rtf does): a numbered column, "1." to "84.", which Word shows.
  Such a cell was empty, and a table whose only text was such labels
  was not given. In the body an item with only its label still gives no
  block, and still counts in its list.
  - **Word 97 to 2003:** a list item in a cell merged into the one above
    it is neither numbered nor counted, as Word shows the column (the
    second merged cell of LibreOffice's tdf49102 test shows "2."); it
    counted, so numbers after it ran on (1., 4., 7.).
  - **Word 6/95:** a paragraph of a list of bullets in a cell keeps its
    bullet, in front of its text or alone; it had none in a cell. A
    numbered paragraph still has no number in this version.
  - **In the corpus** (907 Word documents): 3 development and 2
    held-out documents change, and nothing outside their tables. 11
    empty cells gain their label (1 development, a bullet; 10 held
    out); 3 development cells gain the number of an empty numbered
    heading on a line before their text (7.4.15 before 7.4.16); the
    table of LibreOffice's tdf49102 test is given, numbered 1. to 4.;
    47 held-out cells of one document are numbered without the items
    of merged cells; 3 held-out Word 6/95 cells gain their bullet in
    front of their text. Against the .docx twins read by go-fast-ooxml,
    all 60 changed held-out cells now match one of the twin's cells (18
    did before).

- In a Word document of Word 97 to 2003, footnotes and endnotes are
  numbered as the document says: in its format (Arabic, Roman, letters,
  Chicago's *, †, ‡, §), from its first number, restarting in each
  section where it says so, as go-fast-ooxml reads `numFmt`, `numStart`
  and `numRestart`: from the Dop for files of Word 97 and 2000, from the
  sections for later ones. They were always 1, 2, 3 and i, ii, iii, one
  count for the whole document. Against the .docx twins read by
  go-fast-ooxml, 113 more footnotes are the same (1,916 to 2,029); in the
  corpus 4 development documents and 1 held out change. Word 6/95
  documents keep 1, 2, 3.
- Fixed bounds that left content out without a word now say so
  (`limit.exceeded`), as the others do: in a Word document the store of
  pictures (65,536), the shapes of the drawings (65,536), the footnotes,
  endnotes and comments of each kind (1 million, Word 6/95 too), the
  document variables and the lists (16,384 each); groups of shapes
  nested more than 64 deep in the three formats; the places a slide
  master keeps for the date, the footer and the number (64). What the
  bounds leave out of a slide master or the notes master, read when the
  presentation is opened, is said with the presentation's warnings (it
  was said nowhere). Document variables past the bound no longer shift
  the values of those kept. No file of the corpus reaches these bounds.
- In a presentation, a slide whose title is empty (a text of the outline
  with no characters) gave its body twice: once as the title, a heading
  that also named the slide, and once as its body. A text of the outline
  now ends at the next one's header, as [MS-PPT] counts them
  (OutlineTextRefAtom, 2.9.78), so an empty title is empty. In the
  corpus 6 development and 2 held-out presentations change; against the
  .pptx twins read by go-fast-ooxml, headings only here fall from 103 to
  41 and the words' precision rises from 0.9911 to 0.9972.
- A symbol inserted in a Word document (Insert, Symbol: `sprmCSymbol`)
  that Word did not mark as a special character (`sprmCFSpec`) was read
  as the character it stands at, "(": "better (( 90%)", "21( C", "(2(
  nephropathy". It is now the symbol, whether or not marked, as Word and
  LibreOffice read it ("≥ 90%", "21° C", "α2µ"). Word 6 and 95 documents
  keep inserted symbols the same way, in their own coding (number 74:
  the font and the character in one byte), and now read them too, which
  they did not at all. In the corpus 60 development and 19 held-out
  documents change; against the .docx twins read by go-fast-ooxml, 796
  more blocks are the same (99,704 to 100,500) and the words' precision
  rises from 0.9878 to 0.9889, the recall from 0.9871 to 0.9877.
- In a Word document of Word 97 to 2003, a list item keeps its label
  where its paragraph becomes text of another block: in a table cell
  ("• Unspecified site", where it gave "Unspecified site"), and in the
  lines of a header, a footer, a note, a comment or a text box, as
  go-fast-ooxml keeps it. A footnote's number is not a label and is left
  out, as there. Against the .docx twins read by go-fast-ooxml, 137 more
  tables are the same (1,224 to 1,361 of 1,596), and the words' recall
  rises from 0.9855 to 0.9871; 35 development and 10 held-out files
  change.
- The target of a link in the text of a slide, a notes page or a Word
  document counts against the text a document may hold
  (`Options.Limits.MaxTextBytes`) each time it is written, once for each
  span, as go-fast-core asks of link targets and as go-fast-ooxml counts
  them; a cell's link and an image's `Href` already did. One long address
  linked from many places could make a document hold far more than its
  limit. No file of the corpus changes under the default limit.
- A presentation with no record of what its notes pages show at head and
  foot (`NotesHeadersFootersContainer`) gives the notes master's header
  and footer as shown, where they were declared `hidden`. [MS-PPT]
  (2.4.15.6, v10.1 of 2024-11-12) makes the record optional and says
  nothing of what holds without it; nothing then says they are not
  shown, and a .pptx notes master with no `p:hf` shows them (its
  attributes are true by default), as go-fast-ooxml gives them. With the
  record, its flags decide, as before. No file of the corpus changes.
- Pictures, Microsoft Graph charts, sounds and videos and other embedded
  objects on the notes master of a presentation are counted in
  `input.unread_content` by the kinds of a notes page ("picture in
  speaker notes" and the like), once for the notes master, as
  go-fast-ooxml counts them; before, nowhere. Its placeholders (the
  picture of the slide, the date, the page's number, the header and
  footer) are not. A clip only the notes master shows is not counted
  among the presentation's sounds and videos besides, and a chart or an
  equation only it shows is listed with the embedded files. A picture of
  the notes master linked to a file outside is still counted in
  `input.external_reference` as well, as before. No file of the corpus
  changes.
- A sound or a video of a presentation that a notes page shows and no
  slide or master does is counted once, as an "audio or video clip in
  speaker notes", where it was also counted among the presentation's
  sounds and videos, as go-fast-ooxml counts a clip once where it is
  shown. One a slide shows is counted with the presentation's, and as
  well on a notes page that shows it; one shown nowhere is counted with
  the presentation's, once. Sounds the presentation keeps in its
  collection of sounds (played by actions, transitions and embedded
  clips) are counted as before. No file of the corpus changes.
- In a presentation, a link to another slide of the same presentation
  (a slide by its number, the next, previous, first or last slide, a
  custom show) is no longer given an address: the entry of the links
  such a link names holds only the title of the slide it leads to ("Slide
  3"), which was given as the link's address. It has
  none, as go-fast-ooxml gives none for a jump within a .pptx file. In the
  corpus three presentations of the development set and one held out
  lose such links (41 to 1, 23 to 0, 11 to 1 in the development set).
- In a Word document of Word 97 to 2003, a field is known by the type
  number the file stores where it begins ([MS-DOC] `flt`, in the field
  tables of the main text, notes, comments, headers and text boxes),
  which does not depend on the language of its instruction: the fields
  of a localized Word now count in `input.external_reference` and
  `input.active_content` as English ones do (`INCLUREIMAGE` of a French
  Word is `INCLUDEPICTURE`). Where the file stores no known type, the
  first word of the instruction decides, read with go-fast-core's
  `fieldcode` package, as go-fast-ooxml and go-fast-rtf read it. In the
  corpus one document gains 13 links to files outside, its French
  `INCLUREIMAGE` fields; nothing else changes.
- In a Word document of Word 97 to 2003, text the special hidden switch
  marks (`sprmCFSpecVanish`, which Word sets on a line break that parts
  a paragraph's styles) is declared `hidden`, toggling what its style
  says as the hidden switch does, as go-fast-ooxml declares
  `w:specVanish`. Before, the switch was ignored. No file of the corpus
  has it.
- In a Word document of Word 97 to 2003 saved with "fast save", a piece
  of the text that changes the properties of all its text with a single
  change of its own (a `Prm0`, [MS-DOC] 2.9.215) has that change read,
  as the same change in the text's own properties is: text it hides is
  declared `hidden`, text it marks deleted is given as a deletion note,
  a paragraph it gives an outline level is a heading, and its bold,
  italic and the like are spans with `Options.Spans`. Before, such a
  change was ignored; a piece that names a list of changes (a `Prm1`)
  was already read.
- In a Word document of Word 97 to 2003, a picture in a header or
  footer is an `image` block among the header's or footer's blocks,
  after the paragraph it is in, with its description and what the file
  declares of it, as go-fast-ooxml, go-fast-odf and go-fast-rtf give a
  header's pictures. Before, a picture with no description was dropped,
  and one with a description became a line of `header` or `footer`
  text. What is anchored in a header or footer, on the drawing of the
  headers, is now read as what is anchored in the main text is: its
  pictures, and the text of its text boxes as lines of the header or
  footer. Before, none of it was read.
- A chart of a workbook whose categories are taken from several columns
  of cells, or several rows, gives each as a level of categories, a
  column of the table each, the outermost first, as go-fast-ooxml gives
  the levels of the same chart in an .xlsx file. Before, only the last
  column was given, which for categories along rows was not the
  categories at all. The points run as the series' values do; up to 16
  levels are read, the innermost, and the rest are counted in
  `limit.exceeded`.

## [0.2.10] - 2026-11-30

### Changed

- In a workbook, a comment or a drop-down list on a cell of a table
  comes directly after that table, the table's notes in the order of
  their cells (go-fast-core's rules 8 and 9, and as go-fast-ooxml
  orders them). Before, a note sat at its own cell, so a table beside
  it that begins on a row in between came between the two. A note on a
  cell outside every table stays at its cell, and what floats over the
  sheet stays at the cell it is anchored to. Only the order of blocks
  changes; a note's `Loc.Range` is still its own cell.
- The command reads embedded Office Open XML files with `go-fast-ooxml`
  v0.7.6 (was v0.7.5), which orders a workbook's notes the same way.

## [0.2.9] - 2026-11-30

### Changed

- The command reads embedded Office Open XML files with `go-fast-ooxml`
  v0.7.5 (was v0.7.0), which is on `go-fast-core` v0.1.31 as this
  library is. The library itself still requires only `go-fast-core`.

## [0.2.8] - 2026-11-30

### Fixed

- A hidden row of a table inside a cell of a Word table was not
  declared. The inner table's text is text of the outer cell, and a
  cell is text without parts: the cell is declared hidden as a whole
  (`Table.Display`), as it is for any hidden text in it.

## [0.2.7] - 2026-11-30

### Fixed

What a file declares hidden was not declared in several places where the
text is not a paragraph of its own. The text itself was there in each
case but one (the cells under a merge); what was missing is the
declaration.

- **Word footnotes, endnotes and comments** lost what their paragraphs
  said beside their text: hidden text in them was not declared, and with
  `Options.Spans` they had no spans, so their bold, their italics and
  their links were missing. Their paragraphs are joined with their spans
  now, and hidden text is declared, on the block and by a span. A
  paragraph hidden whole is hidden with its line break, so that the text
  without the hidden content has no empty line. The text of the block
  does not change.
- **Hidden text in a cell of a Word table** was not declared. A cell is
  text without parts, so the cell is declared hidden as a whole
  (`Table.Display`) when any of its text is, as go-fast-ooxml declares
  it, and the reason is on the block.
- **A cell under a vertical merge in a Word table** lost its text. Word
  does not show it, but the file holds it: it joins the text of the
  merge's first cell, on a line of its own, as go-fast-ooxml reads it.
- **A table in a Word header or footer** was read as a line of the
  header for each line of each cell, with nothing declared. It is one
  block of the header, its rows on lines and its cells parted by tabs,
  as it reads across the page and as go-fast-ooxml and go-fast-odf write
  it; a line break or a tab in a cell is a space. A cell that holds
  hidden text is hidden as a whole, by a span of the block's text.
- **Text that a tracked change removed** (Word) is still one note for
  each removal, and the note is now built as a paragraph's text is, as
  go-fast-ooxml and go-fast-odf build it. Where all of the removed text
  was hidden text the note is declared hidden; where part of it was, a
  span covers that part. With `Options.Spans` the note has the
  formatting and the links of the removed text.
- **A picture in hidden text and a shape anchored in hidden text**
  (Word) are declared hidden.
- **A hidden group of shapes** hides the shapes in it, in a Word
  document and on a slide. A text box of a hidden shape that no anchor
  in the text holds was given with no declaration; it is declared
  hidden.
- **A table made of a group's shapes on a slide**: the cell of a hidden
  shape is declared hidden, and the table as a whole where every text
  in it is a hidden shape's.

- **A footnote's, an endnote's or a comment's text is its own** (Word).
  The text a tracked change removed from it, and the codes of its
  fields, were lines of the note's text, as if they stood in it. They
  are notes that follow it, as they follow a paragraph. A picture in a
  note follows it too, where its description was a line of the note.
- **A table in a footnote, an endnote or a comment** (Word) was left
  out. It is text of the note, written as lines: its rows on lines and
  its cells parted by tabs.
- **A hidden group of shapes on a sheet** hides the shapes in it.
- **A hidden row of a Word table** was not declared. A file hides a row
  by hiding the mark that ends it; the row is then one region of the
  table (`Table.Display`), whatever its cells hold, and where every row
  is hidden the table is hidden as a whole. A row of which only the
  cells' text is hidden keeps its hidden cells.
- **Word 6/95 documents:** hidden text was given as text like any
  other, and text a tracked change removed was given as if it were
  still there. Both are read now:
  - hidden text is declared, by a span of its paragraph or footnote, on
    the block where all of it is hidden, and on the cell of a table;
    what the paragraph's style says of it is followed;
  - removed text is no longer in its paragraph: it is a note after it
    (`type: deletion`), with no author or date;
  - with `Options.Spans`, formatting is given: bold, italic, underline,
    strike-through, super- and subscript, by what a run says over its
    paragraph's style and its character style;
  - a row of a table is hidden as a whole where the mark that ends it
    is hidden text.

  - a paragraph of a list of bullets is a list item with its bullet,
    the character the file keeps for it.

  A numbered paragraph still has its text and not its number. The
  number is not in the file: that version keeps the number's format and
  where it starts, and Word counts. It is left out until it can be
  counted as Word counts it.

### Changed

- Requires `go-fast-core` v0.1.31 (was v0.1.27). Paragraphs made into
  one block (a note's or a comment's, a run of code paragraphs in a Word
  document, a presentation's title of several paragraphs) are joined by
  core's `blocktext.Lines`, and a table among them is written by its
  `AddTable`, as the other go-fast libraries do.

## [0.2.6] - 2026-11-29

### Changed

- Requires `go-fast-core` v0.1.27 (was v0.1.26), which makes the
  building of a block's text and spans faster. The output is the same.

## [0.2.5] - 2026-11-29

### Changed

- Requires `go-fast-core` v0.1.26 (was v0.1.25), which settles two rules
  for spans. The text of no block changes.
  - A span of hidden text covers what the file hides, white space
    included, so that the text without it is the text Word shows. Where
    Word hides " hidden" with its space in "Closing hidden.", the span
    covers the space too, which 0.2.4 left out of it, and the text
    without it is "Closing.". A Word paragraph whose only hidden text is a
    space or a tab is declared to have hidden text again, as before
    0.2.4, with a span over it.
  - A span of a style or a link covers no white space at its ends, as
    0.2.4 said, and that now includes the no-break space (U+00A0), the
    narrow no-break space (U+202F) and the other Unicode spaces: where
    "Java" and a no-break space after it are bold, the span is over
    "Java". Where hidden text is also bold or a link and has white space
    at its ends, the style or link is a span of its own.

## [0.2.4] - 2026-11-29

### Fixed

- A presentation's links were lost, all of a paragraph's and with no
  warning, when cleaning changed the paragraph's text: a ligature written
  as its letters, a control character removed. They are spans of the text
  again (`Options.Spans`).
- In a Word document, a block of a hidden shape's text box that also has
  hidden text in it is declared hidden as a whole. The reason stayed on
  the span of the hidden text as well, which said only that part was
  hidden.

### Changed

- Requires `go-fast-core` v0.1.25 (was v0.1.18). The text and the spans
  of a paragraph, in a Word document and in a presentation, are built by
  core's `blocktext`, as the other go-fast libraries build theirs. The
  text does not change, but for the line ends below. The spans follow
  the shared rules:
  - a span covers no white space at its ends;
  - a span over white space alone is dropped. A Word paragraph whose
    only hidden text is a space or a tab is no longer declared to have
    hidden text;
  - two spans that say the same (style, link, what is declared), with
    only white space between them, are one span.
- In a Word document, next line (U+0085) and the line and paragraph
  separators (U+2028, U+2029) are line feeds, as the other libraries
  read them. U+0085 was removed and the other two were kept as they
  were.
- Word documents are read about 2% slower, for the shared builder.

## [0.2.3] - 2026-11-28

### Changed

- A compound file that is the envelope of an encrypted package is refused
  in go-fast-core's words, which say what protects it: rights management,
  a password or certificates, or an encryption the file does not state.
  The refusal said "an encrypted Office Open XML package (.docx, .xlsx,
  .pptx)" for all three, though the package may be an XPS document. It
  is `ErrUnsupported` as before. Requires `go-fast-core` v0.1.18 (was
  v0.1.17).

## [0.2.2] - 2026-11-28

### Changed

- Requires `go-fast-core` v0.1.17 (was v0.1.14). The envelope of an
  encrypted package is known by core's test, the one go-fast-ooxml and
  go-fast-pdf use. A compound file that holds rights-managed content and
  nothing else of an envelope (a `\x09DRMContent` stream alone) is now
  refused as an encrypted package; it was refused as a compound file with
  no Word, Excel or PowerPoint document in it.

## [0.2.1] - 2026-11-27

### Fixed

- A VBA project that names UTF-16 (code page 1200 or 1201) as the code
  page of its source has the source read as bytes, the ASCII kept and the
  rest U+FFFD and counted, as before v0.2.0. In v0.2.0 such source was
  read in pairs of bytes. Requires `go-fast-core` v0.1.14 (was v0.1.13),
  which has the fix.

## [0.2.0] - 2026-11-27

### Changed

- Requires `go-fast-core` v0.1.13 (was v0.1.9). What the go-fast
  libraries share is read by core's packages, in place of this library's
  copies: compound files, code pages, the text conventions of the shared
  model, symbol fonts, list labels and VBA projects. A fix to one of them
  now reaches every library. Text kept as bytes in a code page (Excel 5/95
  workbooks, Word 6/95 documents, property sets, VBA source) is decoded as
  the other libraries decode it, which changes four things:
  - More code pages are decoded: 866, 10007 (Mac Cyrillic), 20866 and
    21866 (KOI8), 28591 to 28605 (ISO 8859), 50220 to 50222 (ISO-2022-JP),
    51932 (EUC-JP) and 54936 (GB18030). Their text above ASCII was U+FFFD
    before.
  - A byte from 0x80 to 0x9F that a Windows code page leaves undefined is
    the control character of that value, which is removed and counted
    under `text.control_characters_removed`. It was U+FFFD, counted under
    `text.unmapped_glyphs`.
  - In a double-byte code page, a lead byte followed by an ASCII byte that
    makes no character with it is U+FFFD and the ASCII character is kept.
    The ASCII character was lost before.
  - Code page 936's byte 0x80 is the euro sign, and code page 950 decodes
    the Hong Kong characters (HKSCS) it leaves undefined.
- A name (of a sheet, a custom property, a style) is kept whole up to
  4 KiB; the bound was 1 KiB. A name or label cut at its bound is cut
  between characters, never inside one.
- Not changed: a workbook of Excel 5/95 or a property set that names
  UTF-16 (code page 1200 or 1201) for strings it keeps as bytes is read
  as before, the ASCII kept and the rest U+FFFD and counted.
- The command requires `go-fast-ooxml` v0.7.0 (was v0.5.0), which reads
  the Office Open XML files embedded in a document with core's packages
  too. An embedded compound file that is damaged and holds no document
  is now listed as `child.unsupported`, with this library's reason; it
  was `child.failed`.

## [0.1.5] - 2026-11-25

### Changed

- Requires `go-fast-core` v0.1.9 (was v0.1.8), whose number formats
  write a whole number through a plain format (`#,##0`, `0.00`) directly.
  Workbooks are read about 2% faster. What is read from a file does not
  change.

## [0.1.4] - 2026-11-25

### Changed

- Requires `go-fast-core` v0.1.8 (was v0.1.6). A workbook's numbers are
  shown through their formats by core's package `numfmt`, the engine this
  library had a copy of. What is read from a file does not change.
- Workbooks are read faster: the corpus's 1,111 in 0.69 s (was 0.76 s).
  A sheet repeats its numbers, and one shown before through the same
  format is copied and not worked out again. Each sheet being read
  holds a cache for this, of 368 KB at most when a sheet has filled it.

## [0.1.3] - 2026-11-24

### Added

- `Detect(r, size)` says which of the three formats a compound file is,
  as `Extractor.Formats` names them (`doc`, `xls`, `ppt`), or `""` for
  anything else: an Outlook message, another program's object, input that
  is no compound file. It decides as `Extract` does and reads the file's
  header and directory only (6 MB of the corpus's 1 GB), so a program that
  reads several kinds of compound file can choose a library for one. It
  names the format of a file `Extract` then refuses for its generation or
  its encryption, so that the refusal is this library's.

## [0.1.2] - 2026-11-24

### Changed

- The command requires `go-fast-ooxml` v0.5.0 (was v0.3.0), and with it
  `go-fast-core` v0.1.6 (was v0.1.5). For a `.docx`, `.xlsx` or `.pptx`
  embedded in a document this fixes three readers of go-fast-ooxml that
  could lose headings of a Word document with a large style sheet, shared
  formulas of a workbook (with `-cells`) and the categories of a newer
  chart, and reads them with core's decompressor. No file of the corpus
  gives different output.

### Fixed

- A row of a Word table whose cells are merged along the row had the merged
  cell's text copied once for each cell merged into it. A row has at most
  255 cells, so the cost was bounded; it is now one copy. A row of 250
  merged cells of 64 KiB each takes 0.13 s (was 0.23 s) and allocates
  151 MB (was 2,030 MB). The output is the same.

## [0.1.1] - 2026-11-24

### Added

- `input.unread_content` now says of more that it is not read: the sounds
  and videos of a presentation, the text boxes of an Excel 5/95 workbook,
  and the drop-down lists of a Word form (their entries; what is chosen is
  text, as before). The message counts each kind, and names one of a kind
  in the singular ("1 formula not read back", which was "1 formulas ...").

### Fixed

- A long run of code paragraphs in a Word document, a presentation title of
  very many paragraphs, and thousands of shapes in one cell of a
  presentation's table were joined by copying the text once for each: the
  time grew with the square of their number (60,000 paragraphs took 4.4 s;
  they take 0.05 s).
- Characters of equations that Unicode has nothing for are counted in
  `text.unmapped_glyphs` when the equation is in a footnote, a comment, a
  header or a text box.
- The warning for the decode limit on a slide names equations among what is
  not read.

### Changed

- **The last of a number's fifteen digits is rounded as LibreOffice rounds
  it**: from the shortest decimal that is read back as the stored value,
  half up, and no longer from the binary value. 664.5600532184905 is
  `664.560053218491`, which was `664.56005321849`. In the corpus this
  changes 5,857 of 18 million cells, in 58 workbooks, and datasheets of
  charts in 5 presentations; go-fast-ooxml v0.3.0 has the same change, so
  the two still agree. Three of those cells hold numbers below 1e-300,
  which have fewer digits than fifteen and now show only those
  (`3.3E-321`, which was `3.30035851421953E-321`).
- A duration that rounds to nothing has no minus sign: `[h]:mm:ss` of
  -1e-12 is `0:00:00`, which was `-0:00:00`.
- Requires `go-fast-core` v0.1.5 (was v0.1.2). `Document.Text` and
  `Document.Markdown` allocate their result once. Compressed objects and
  pictures are expanded with core's `inflate` package, which the library
  now imports, in place of `compress/zlib`: the presentations of the corpus
  in 0.21 s (was 0.30 s). The output is the same.
- The command requires `go-fast-ooxml` v0.3.0 (was v0.2.0), which reads a
  long run of code paragraphs in an embedded `.docx` in linear time.

- Faster on batches of ordinary files: the workbooks of the corpus in 0.77 s
  (was 1.09 s), the Word documents in 0.18 s (was 0.20 s), the
  presentations in 0.28 s (was 0.45 s), before the change of decompressor
  above. A workbook of many small sheets allocates a quarter less.
- An embedded object of a presentation that is only listed (no
  `Options.Child`) is expanded only as far as it takes to say what it is.
  Its size is then what it says it expands to; for an object whose
  compressed data breaks off, that is more than what could be expanded.
- An embedded object of a presentation is named for what it is (`.doc`,
  `.xls`, `.ppt`) from its directory alone. One that is damaged outside its
  directory now gets that name too; it had none.

## [0.1.0] - 2026-11-23

The first release. Requires `go-fast-core` v0.1.2; the command also requires
`go-fast-ooxml` v0.2.0. `IMPLEMENTATION_PLAN.md` has what each
phase of the work found and measured.

### Added

- **Excel workbooks** (`.xls`: Excel 97-2003, and Excel 5 and 95). One
  `sheet` part per sheet; cells as shown, through their number formats;
  tables found as go-fast-ooxml finds them; merged cells, comments,
  hyperlinks; formulas as text, cell types and stored values with
  `Options.Cells`; drop-down lists, text boxes, pictures, charts, pivot
  tables; defined names and macro sheets in the stored part; links to other
  workbooks reported. Sheets are read in parallel.
- **Word documents** (`.doc`: Word 97-2003). One `body` part: headings, list
  items with their labels, tables with merged cells, footnotes, endnotes,
  comments, tracked deletions, fields, links, headers and footers,
  bookmarks, text boxes, pictures, document variables; spans with
  `Options.Spans`. Of Word 6 and 95 documents: text, headings, tables and
  footnotes.
- **PowerPoint presentations** (`.ppt`: PowerPoint 97-2003). One `slide`
  part per slide with its size and the place of every block: titles,
  bulleted and numbered text by the master's styles, text boxes, tables,
  pictures, notes, comments, links; what a master puts on every slide;
  Microsoft Graph charts from their datasheets. Slides are read in parallel.
- **Properties** as `Metadata`; **VBA modules** as code in the stored part,
  never run; **embedded files** as `Children`, through `Options.Child`.
- **Equations** of the Equation Editor and MathType in Word documents and
  presentations, in UnicodeMath as go-fast-ooxml writes those of the newer
  formats: text of their paragraph in Word, a `formula` block where a
  paragraph or a shape is an equation and nothing else.
- **Encrypted files**, with `Options.Password`: XOR obfuscation, RC4 and RC4
  CryptoAPI. `ErrPasswordRequired`, `ErrWrongPassword`; the password Excel
  uses when none is set is tried unasked. A decrypted document has
  `Metadata.Encrypted` set and the warning `input.decrypted`.
- **What a file declares of display**: `hidden` for a hidden sheet, row,
  column, slide or shape, hidden text, and a cell its format shows as
  nothing.
- **Damaged files** read as far as they are sound, with `input.repaired`: a
  wrong byte-order mark, a broken directory chain, a stream that breaks off,
  a presentation whose Current User stream leads nowhere.
- **`Open` and `File`**: the parts one at a time (`Parts`, `Part`),
  `Sheets`, `Children`, `Metadata`, `Warnings`.
- **The `gofastmsbin` command**: JSON, Markdown or text for files and
  directories; embedded files of the binary formats and of Office Open XML
  are read too.
- **Limits**: `Options.Limits` (input, decoded bytes, text, depth) and
  `Extractor.MaxCells`; fixed bounds reported with `limit.exceeded`.
  `SECURITY.md` lists them.

### Warnings

- Every warning has a code of go-fast-core's; the library has none of its
  own. Among them, from core v0.1.2: `input.stream_damaged`,
  `input.unread_content`, `input.decrypted`,
  `text.control_characters_removed` and `table.region_split`.

### Memory

- A workbook's stream is not held in memory: each sheet reads its own
  records. Read a part at a time (`File.Parts`), the parts are handed on as
  they are read, and large sheets are not read far ahead of the caller.
- The command writes JSON a block and a row at a time. On a workbook of two
  million cells it peaks at 160 MB (calamine: 215 MB), on a Word document
  of 1.5 million words at 70 MB.

### Not read

- Excel 2 to 4, Word 2 and older, and PowerPoint 95 and older: refused, with
  an error that says which.
- The text of earlier saves that the file as it stands no longer points to.
- Equations in workbooks and in Word 6/95 documents (listed as embedded
  files), sound and video, form-field drop-down entries in Word, the pivot caches of sources that are gone, the
  text boxes of Excel 5/95, and in Word 6/95 documents lists, hidden text
  and tracked changes.
- The properties of an encrypted workbook or Word document that keeps them
  encrypted in a stream of their own; those of an encrypted presentation
  are read.
