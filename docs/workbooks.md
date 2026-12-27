# Workbooks

- **Workbooks**: one `sheet` part per sheet, in the workbook's order, named
  as the sheet is. Cells are given as they are shown, through their number
  formats, with dates in ISO 8601; a cell's text is as the cell holds it,
  white space at its ends included, and a cell that holds white space
  alone is not empty (go-fast-core's `numfmt.Format.TextKept` leaves out
  only the white space a format adds at the ends); the cells of a sheet make `table` blocks
  with their place (`Loc.Range`), found as go-fast-ooxml finds them, so that
  a workbook saved in either format gives the same tables. Each region is
  one table, however large: go-fast is not a chunker, and nothing is cut by
  size. A table has a row for each row of its range: row *i* of a table
  (from 0) is the first row of its `Loc.Range` plus *i*, and so
  `Table.RowLocs` is left empty for a workbook's tables. The cells a workbook may hold (`Extractor.MaxCells`, 20 million)
  and the text budget bound it; past either, the table keeps the rows that
  fit, the sheet ends there, and `limit.exceeded` says so, and of the text
  budget which row of the table is its last (see "A table the limit ends
  in" under Warnings). Merged cells,
  comments (`note`, `comment`) and, with `Options.Spans`, hyperlinks are
  read; a picture's own hyperlink is `Image.Href`, with or without
  `Options.Spans`; a comment, a drop-down list or a validation's message
  on a cell of a table follows that table; a number is in its cell's format
  with every digit it is stored with (`29.536178%` in a cell that shows
  `30%`), and so are a chart's values, or as Excel shows it, rounded, with
  `Options.Rounded` (`-rounded`); with `Options.Cells`, for each
  cell that holds a number, a date, a truth value or an error, or the
  result of a formula, its type, its formula where it has one, and the
  stored value where the text does not show it in full, written as ECMAScript writes a
  number (as `encoding/json` writes a float64): `1234567`, `0.000012345`,
  and with an exponent below 1e-6 and from 1e21 up (`1e+21`). A cell that
  shows nothing (a number its format shows as nothing, a formula whose
  result is the empty string; a formula whose record states no result
  that can be read, flagged in `input.repaired`: its formula, with no
  type and no value) keeps the same, its text empty, with where
  it links to if `Options.Spans` is set too, as the entry of a cell with
  text has it and as go-fast-ooxml gives it (such a cell with a link and
  nothing else has no entry, there as here): in the table
  around it, or, outside every table, in a table of such cells: they make
  regions among themselves by the rule the other cells do, apart from
  those cells, in reading order; the other tables are as without the
  option, and the blocks the sheet has without it stand in the same
  order with it: a comment, a drop-down list or a validation's message
  follows only a table of cells that show something, and stays where it
  is without the option. A table of cells that show nothing is not text
  the sheet shows: a sheet that holds only such cells is `part.no_text`
  (`part.image_only` where it has pictures) with the option as without
  it. Text in a symbol font is
  translated, run by run. Declared: `hidden` for a hidden sheet, hidden rows
  and columns, and a value its format shows as nothing; for a shape that is
  hidden or in a hidden group, with its text, its picture or its chart; for
  a drop-down list whose arrow is hidden or whose cells are all hidden;
  for a validation's message whose cells are all hidden (it sets no
  reason of its own: it carries what the file declares of the cells it
  is for, as their content does).
  Nothing in this format answers to `no_ink`: the text of a text box has
  no fill of its own. Sheets are read in parallel; the result does not
  depend on how many at a time.
  Beyond cells: formulas as text (`Options.Cells`), drop-down lists (`note`,
  `choices`), the messages of data validations of any kind (a `note` of
  type `attribute` for each of the input message's title and text and the
  error message's title and text, the attribute's name, `promptTitle`,
  `prompt`, `errorTitle` or `error`, in `attribute`, the cells it is for
  in `Loc.Range`, as go-fast-ooxml gives a .xlsx file's; `hidden` on a
  hidden sheet, as every block of it, and where every cell it is for is
  in a hidden row or a hidden column, as the table's region over those
  cells; given as shown where some of its cells are shown), page headers and
  footers (`header` and `footer` blocks, the headers before the sheet's
  cells and the footers after them, from the Header and Footer records and
  the HeaderFooter record's even and first pages: the left, centre and
  right sections a tab apart, the fields Excel fills in as its dialog
  names them, `&[Page]`, `&[Pages]`, `&[Date]`, `&[Time]`, `&[File]`,
  `&[Tab]`, `&[Path]`, `&[Picture]`, fonts, sizes and colours left out; an
  even page's where odd and even pages do not differ, and a first page's
  where the first does not, declared `hidden`; a custom view's are not the
  sheet's, as go-fast-ooxml gives a .xlsx sheet's `headerFooter`), text boxes, pictures (`image`), charts (a `caption` and a
  `table` with `role` `chart`, as go-fast-ooxml gives them: categories
  taken from several columns of cells, or several rows, are levels, a
  column of the table each, the outermost first), pivot tables
  (`role` `pivot`). The stored part has the defined names and the formulas
  of macro sheets, and, after the properties and the macros, the records
  of each pivot cache whose source is gone (another workbook, a database,
  scenarios, or a sheet or name the workbook no longer has: the records
  are data the file holds and shows nowhere): a `table` with `stored`
  `pivot_cache`, the names of the cache's fields as its header row and a
  row for each record (or, for a cache that keeps no records, the values
  each field takes, a column each), as go-fast-ooxml gives a .xlsx
  file's. A date of a cache is in ISO 8601 (a date at midnight is a
  date; a time alone, which the file keeps on day 0 of January 1900, is
  on 31 December 1899); one that is not a date that can be read (a year
  0 or past 9999, a month 0 or 13, a day its month does not have, an
  hour past 23, a minute or a second past 59) is not rolled over into
  another date: its cell holds the six numbers as written (`2024 2 31 10
  0 0`: year, month, day, hour, minute, second), and `input.repaired`
  (info) on the stored part gives the number of such dates. A cache whose source is a range of the workbook repeats cells
  that are read, and is not read again. Links to other workbooks are
  `input.external_reference`, and so is a pivot cache fed from outside
  the file, once. Not read: the formulas of a pivot cache's calculated
  fields, and the text boxes of Excel 5/95.
