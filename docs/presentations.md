# Presentations

- **Presentations**: one `slide` part per slide, in the order of the show,
  with the size of a slide in points and the place of every block on it
  (`Loc.BBox`). The title is a `heading` and the part's name; the body's
  paragraphs are list items with their level and their bullet or number, as
  the slide's master and the paragraph say; text boxes are paragraphs; a
  table is a `table`, with `Attrs["name"]` the name the file gives its
  group (`wzName`, "Table 3") where it gives one, held to the length of a
  name and not charged to the text budget, as go-fast-ooxml names a table
  by its frame; pictures are `image` blocks; comments are `note` blocks,
  with `author` and `date` (eight numbers of 16 bits in the file: year,
  month, day of the week, day, hour, minute, second, thousandths; given
  in ISO 8601 with no zone. All zero is no date. One that is not a date,
  with a year before 1601 or past 9999, a month 0 or 13, a day its month
  does not have, an hour past 23 or a minute or second past 59, is not
  dropped and not given as a date: `date` is then the eight numbers as
  written, `2024 2 0 31 10 0 0 0`, and `input.repaired` (info) on the
  slide gives the number of such comments).
  Speaker's notes are text with its formatting and links, read as
  go-fast-ooxml reads them in a .pptx file: after the slide's blocks, the
  text of every shape of its notes page is a `note` of type `speaker`, a
  paragraph at a time, and a table there is a `table`, named as on a
  slide, in the order the shapes of a slide are read in; a page-number
  field shows the slide's number. The page's own header and footer follow
  as `header` and `footer`, then the notes master's header and footer
  (where the page has none of its own) and its own text, by whether it is
  in the upper or lower half of the page; a header or footer the
  presentation does not show is declared `hidden` (a presentation with no record of what notes pages show, which [MS-PPT] makes optional and gives no default for, shows them, as a .pptx notes master with no `p:hf` does). Not given: the picture
  of the slide, and the date and page-number placeholders, which Office
  fills in when it prints. Pictures, Microsoft Graph charts, sounds and
  videos and other embedded objects (equations among them) on a notes
  page, and on the notes master (once for it, however many pages show
  it), are not read and are counted in `input.unread_content`; a chart or
  an equation only notes pages or the notes master show is listed with
  the embedded files.
  Blocks of a notes page have no box: a printed page's places are not
  the slide's; each records its shape's record in the stream instead
  (`Loc.Path`, `Loc.Offset`, `Loc.Length`). The handout master's header, footer and text of its own are
  given once, with the first slide, as `header` and `footer`, as
  go-fast-ooxml gives a .pptx handout master. What a master puts on every
  slide that follows it follows go-fast-core's rule for a master's
  content, as go-fast-ooxml and go-fast-odf give it: its own text,
  pictures and tables, after the slide's own shapes, as `header` and
  `footer` (a table as a `table`), and the date, the footer and the
  number of the slide, where the slide has no shapes of its own for them,
  in their place among the slide's shapes, as `footer`, with what the
  slide puts in their fields. Where the slide does not show its master's
  shapes, or a title master its master's, or the presentation or the
  slide says a date, footer or number is not shown (or none on title
  slides), each is given all the same, declared `hidden`, the slide's
  number too; what a title master repeats of its master in the same place
  is given once, or twice where one copy is shown and the other not.
  Each block from a master, the notes master or the handout master
  records the place of its shape's record (a table's group's) as bytes of
  the `PowerPoint Document` stream (`Loc.Path`, `Loc.Offset`,
  `Loc.Length`), as well as its box on the slide. The order is go-fast-ooxml's, by
  go-fast-core's `order`: the title, then each top-level shape or group as
  one unit (a group's shapes together), from the top down and left to
  right among units that start beside each other, what lies outside the
  slide after what is on it, and what has no place last; a notes page the
  same, on the page's size. A Microsoft Graph chart is
  read with the slide that shows it, from its datasheet, as a chart's table.
  With `Options.Spans`, links: a link to another slide of the presentation
  has no address and is not given, as in go-fast-ooxml. A picture a click
  on follows a link is a link (`Image.Href`, with or without
  `Options.Spans`), but not one whose click starts a program, runs a macro
  or opens a file. Declared: `hidden`
  for a slide left out of the
  show, and for a shape that is hidden or in a hidden group, with what it
  holds (in a table made of a group's shapes, the cell of a hidden shape).
  Nothing in this format answers to `no_ink`. The presentation is what its
  last edit left of it; slides are read in parallel. A file saved for
  PowerPoint 95 and 97 both is read from the PowerPoint 97 copy it holds. Not read: sound and
  video, and tables that are embedded Word or Excel objects (read as
  embedded files).
