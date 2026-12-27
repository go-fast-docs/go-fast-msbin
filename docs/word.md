# Word documents

- **Word documents**: one `body` part. Headings, list items with their
  labels (a label a level numbers in a language's words or suffixes, the
  formats `ordinal`, `cardinalText` and `ordinalText`, is written in the
  language the file states for it, in French `1er`, `Un`, `Premier` and
  in English for every other language and for none, as go-fast-core's
  `numbering` writes them; the language is the first stated of: the
  level's own, in the character properties of its number; the
  paragraph mark's, by its own properties, its character style and its
  paragraph's style with the styles under it; the paragraph style the
  level belongs to; it is the order go-fast-ooxml and go-fast-rtf take it
  in, but that a .doc file has no language of the document under its
  styles, as a .docx file's document defaults or RTF's `\deflang` are:
  [MS-DOC] 2.6.1 leaves the language of text undefined by default, and
  the language in the file's header is that of the program that wrote
  it, which is not taken; nothing is guessed from the text. A language
  identifier is read by go-fast-core's `langid`, the table of [MS-LCID]
  2.2 (`0x040C` is `fr-FR`, `0x0C0C` `fr-CA`), as go-fast-rtf reads RTF's
  `\lang`; one the table does not name is named by its primary language
  where the table has one language under it (`fr` for a French one,
  primary language `0x0C`), and `0x0400` and any other identifier
  `langid` gives no tag state no language. The
  lists of Word 6 and 95 are numbered in digits, roman numerals and
  letters only, which no language changes), quotations and code, by go-fast-ooxml's rules (a style's name
  read by go-fast-core's `KindOfStyle`, as in every library: Title,
  Subtitle, Heading 1 to 10, Quote, Preformatted Text and the rest; an
  empty paragraph of the Horizontal Line style in the body is a
  `thematic_break`, and so is Word's horizontal line, a shape marked one,
  as go-fast-ooxml and go-fast-rtf give it); tables with merged
  cells and header rows (a list item in a cell keeps its label as text
  of the cell, the label alone where the item has no text, as Word shows
  a numbered column; one in a cell merged into the one above it is
  neither numbered nor counted, as Word shows it; in the body an item
  with only its label gives no block); footnotes and endnotes with their numbers (in the format, from the first number and restarting as the document and its sections say, as go-fast-ooxml numbers them; in a format made of a language's words or suffixes, `ordinal`, `cardinalText` or `ordinalText`, in the language of the note's reference in the text, French in French and any other or none in English). A numbering format, a list level's or the notes', is named for go-fast-core's `numbering` as [MS-OSHARED] 2.2.1.3 (MSONFC) names its code, by the name of ST_NumberFormat a .docx file writes for the same format (the code 45 is `hebrew1`), as go-fast-rtf names the `\levelnfc` of an RTF file; a code that table does not name is `nfc` and its number (`nfc60`). A format the numbering does not write is written in decimal and counted in `text.numbering_format_unknown`;
  comments (with their dates where the file keeps them, Word 2002 on);
  tracked deletions as notes, with `author` and `date`. The date of a
  comment and of a tracked deletion is a date and time packed in 32 bits
  (DTTM, [MS-DOC] 2.9.52), given in ISO 8601 with no zone
  (`2024-03-04T14:30:00`). A packed date of zero is no date. One that is
  not a date (a month 0 or 13, a day its month does not have, an hour
  past 23), of a deletion or of a comment, is not made into another date
  and not dropped: `date` is then the number as written (`130218624`),
  and `input.repaired` (info) on the body gives the number of such
  notes, as go-fast-rtf reads the same packed dates of an RTF file.
  There is no key of `Metadata.Extra` for the date of a note, so it
  stays on the note; for the notes of building blocks the warning is on
  the stored part. Then the results of fields as text and
  their codes as notes. A `SYMBOL` field whose result holds no text, as
  Word writes one (an empty result between its separator and its end
  mark, or no separator at all, which is how Word 6 and 95 write an
  inserted symbol), gives its character in the text where the field
  stands, as go-fast-rtf gives it, with the formatting, the display
  reasons and the link of the run its end mark is in. The field is known
  by the type number the file stores for it ([MS-DOC] 2.9.90, 0x39) where
  it stores one, and otherwise, as in Word 6 and 95, by the first word of
  its code. The code is decimal, or hexadecimal after `0x`. With
  `\f "font"` naming Symbol, Wingdings, Wingdings 2, Wingdings 3 or
  Webdings, the character is the one the font draws for the code (go-fast-core's
  `symbol`; a code of 0x20 to 0xFF, or of 0xF020 to 0xF0FF by its low
  byte), U+FFFD with `text.unmapped_glyphs` where the font has none;
  otherwise with `\u` it is the Unicode character of that code point,
  with `\j` the character of the code in code page 932 (one byte or
  two), and with `\a` or none of these the character of the byte in the
  document's code page (a font `\f` names that is not one of the five is
  not looked at): in Word 6 and 95 the code page the document's text is
  read in, by its fonts or its language, as go-fast-rtf reads the byte in
  an RTF file's `\ansicpg`; in Word 97 to 2003, whose text is Unicode
  and whose text of one byte to a character is windows-1252 ([MS-DOC]
  2.9.73), windows-1252, as go-fast-ooxml reads a `.docx`'s. `\h` and
  `\s` say nothing of the character. A field with no code that can be
  read, or with a code that is not a byte where a byte is asked for,
  gives no character; half of a surrogate pair with `\u` is U+FFFD,
  counted in `text.unmapped_glyphs` with the symbol fonts' codes. A
  result that holds text stays as it is, whatever the instruction says,
  and the instruction is kept as its note either way. A field in
  another's code shows nothing. Form fields are given as go-fast-ooxml gives a .docx's
  legacy ones: the note of a form field's code carries its name in
  `field`, a drop-down field's entries follow it as a `choices` note, and
  a ticked check box as a block `checked` with `control` `checkbox` and
  its name in `field` (a box left at its default state has the state its
  default says), what is chosen or typed being the text the document
  shows: a drop-down field, which has no result text of its own, gives
  where it stands the entry its data says is chosen (`FFDataBits.iRes`,
  [MS-DOC] 2.9.79, counted from 0), or where that says none the
  one it starts with (`wDef`): 25 is what Word writes for a field with
  no result of its own, which shows its default (a check box reads it
  so), and Word's lists hold 25 entries at most, so 25 names an entry
  only in a list that has an entry 25 and otherwise says the default,
  `wDef`, is chosen, as go-fast-rtf reads `\ffres25`; an entry the list does not have, or one
  with no text, gives nothing, and a field that does have result text
  keeps that; the macros a form field runs when it is entered and when it is
  left are named on the note of its code, in `entry_macro` and
  `exit_macro`, and the field is a field that runs a macro in
  `input.active_content`; links; headers and footers once each; bookmarks as
  anchors; text boxes at their anchors; Microsoft Graph charts read in
  place from their datasheets, as on a slide (a chart table after the
  paragraph, and no embedded file); the text of WordArt shapes (a
  watermark is one), as a paragraph a line, a header's line in a header;
  pictures (one in a `HYPERLINK` field's
  result or with a hyperlink of its own is a link, `Image.Href`, with or
  without `Options.Spans`); document variables in the
  stored part, and a template's AutoText (its glossary document) after
  them, each item read as the body is, its blocks `stored`
  `building_block` with the item's name in `name` and, for a named
  AutoText item, `gallery` `autoTxt` (a formatted AutoCorrect item has
  none), as go-fast-ooxml gives a .dotx file's building blocks. With `Options.Spans`: bold, italic, underline, strike-through,
  super- and subscript, as a run or its character style sets them (what
  a paragraph's style gives every run is no span, as go-fast-ooxml reads
  a .docx file). Declared: `hidden` for hidden text and hidden shapes,
  hidden text being what the hidden switch or the special hidden switch
  (`sprmCFVanish`, `sprmCFSpecVanish`) marks, as go-fast-ooxml reads
  `w:vanish` and `w:specVanish` (the field-code hidden switch,
  `sprmCFFldVanish`, has no counterpart in a .docx file and is not read),
  wherever the text ends up: on a span of a paragraph or a note (a
  footnote, a comment, text a tracked change removed); on the cell of a
  table that holds hidden text (the whole cell: a cell is text without
  parts); on a row of a table whose end mark is hidden (the whole row); on
  a picture or a shape that stands in hidden text or in a hidden group;
  on a header or footer the document's own settings switch off, with
  what follows it: a first-page one where no section that uses it has a
  different first page (a section whose own is empty uses the one before
  it), an even-page one where the document does not have different odd
  and even pages. A header or footer whose text is also that of one that
  is shown is given once, and shown. A table in a header or footer is
  one block of it, rows on lines and cells parted by tabs, with a span
  over a cell declared hidden. A picture in a header or footer, in the
  line of its text or anchored in it, is an `image` block among its
  blocks, after its paragraph, each time a header or footer has it; the
  paragraphs of a text box anchored there are lines of the header or
  footer; as go-fast-ooxml gives them. A text box of the headers' story
  that no shape of a header or footer given holds is not given: nothing
  in the file says which header or footer, or which section's, it belongs
  to; each that has text is counted in `input.unread_content` ("text box
  of the headers and footers that no header or footer holds"). Nothing in this format answers to
  `no_ink`: the text fill of Word 2010 is kept only in the newer format.
