# Pictures

- **The data of a picture** (`Options.Images` is `ImagesData`) is the
  picture as the document shows it, as go-fast-core's documentation has it
  (Images), in PowerPoint 97-2003 and for the floating pictures of Word
  97-2003: turned as its shape's rotation says, and in PowerPoint that of
  the groups it is in, and mirrored where the file says that the shape's
  flip holds for the picture (`fFlipHOverride`, `fFlipVOverride`,
  [MS-ODRAW] 2.3.2.12), to the nearest of the eight positions that right
  angles and mirrors give. The flags of the shape alone (`fFlipH`,
  `fFlipV`) do not mirror it: Office 97 and 2000 do not know the override,
  and the thumbnail PowerPoint 2000 made of a slide with such a picture
  shows it unmirrored. `Image.ID` then has the position after the
  picture's name (`image5.png-r90`), and the size is that of the picture as it
  is shown, with `ImagesMeta` too. Given as stored: every picture that is
  shown as it is stored, with the file's own bytes, but for a JPEG of four
  inks (below); a turned one that is not a PNG or JPEG, or cannot be
  decoded, with the warning
  `image.as_stored`; and, without a word, what is not looked at: a turned
  picture in Excel or in the line of a Word text, the turn of the group a
  Word picture is in, a group that is mirrored, and Word 6 and 95. The
  data's transparency and, but for a JPEG of four inks, its colours are as
  they are stored.
- **A picture that is cropped is given whole**, as the file holds it, in
  PowerPoint, Word and Excel 97-2003: what its shape cuts off
  (`cropFromTop`, `cropFromBottom`, `cropFromLeft`, `cropFromRight`,
  [MS-ODRAW] 2.3.23) is not cut from the data. `Image.Crop` says what is
  cut off and how large the picture is whole, with `ImagesMeta` too, so
  that a program can cut the part that is shown itself; `Image.ID` and the
  size are those of the whole picture. The crop is to a rectangle: the
  shape a picture is cut to is not applied.
- **A JPEG of four inks (CMYK) is given as an RGB JPEG**, also where the
  document does not turn it, as go-fast-core's documentation has it
  (Images): few programs show the colours of inks, and some show them
  inverted. Its `Image.ID` does not say so. One that cannot be decoded is
  given as it is stored, with the warning `image.as_stored`.
- **Pictures that are turned or made RGB are made several at a
  time**, on the workers that read the parts (`Options.Workers`, all the
  CPUs by default), with up to 256 MiB for all that are made at once. A
  photograph of 12 megapixels takes about a quarter of a second of one
  worker. The document is the same with any number of workers.
- **A drawing of Windows (WMF, EMF) is read for two things**, by
  go-fast-core's `metafile` and as its documentation has them (Images), in Word
  97-2003, Excel and PowerPoint. One that paints one bitmap and nothing
  else that is seen is given as that bitmap: a PNG, with `-bitmap` in its
  `Image.ID` (`image3.wmf-bitmap`). Any other is given as it is stored; it
  is never drawn. The text that it draws is a `note` of type `picture_text`
  after it, with the same place, and with `ImagesNone` too: the labels of a
  diagram, or the cells of a worksheet that a slide shows. A drawing shown
  many times, such as a logo of a master, has its text once. A drawing that
  several entries of the store name is read once for them all, however many
  name it, and what is gone over of it — a record's whole body, where
  records lie over one another — counts against `Limits.MaxDecodedBytes`.
  With `ImagesNone` these drawings alone are read of the pictures. What
  cannot be read of them (records of EMF+, damage, text whose characters
  the file does not give) is counted in `input.unread_content`; a drawing
  that cannot be expanded, its compressed head or its compressed end broken,
  is a damaged drawing, one of those. A drawing of the
  Macintosh (PICT) is given as it is stored, and its text is not read and
  not counted.
- **The picture of an embedded object says which file it stands for**: its
  `Attrs["child"]` is the number of the file in `Document.Children`, in
  Word 97-2003, Excel and PowerPoint. Where `Options.Child` can be expected
  to read the file (`Options.ReadsChild`), the text drawn in its picture is
  left out, as the file itself has it, but for the label of an icon, which
  the file does not have. An object is shown as an icon by a flag of its
  own format: the `fIcon` bit (0x0040) of a Word object's `ObjInfo` stream,
  the `fIcon` flag (`pioIcon`, 0x0008) of a workbook's `Obj` record's
  `FtPioGrbit`, or `drawAspect` `DVASPECT_ICON` of a presentation's
  `ExOleObjAtom`. A Microsoft Graph chart read in place from its datasheet
  leaves the labels its picture draws out too: they are the chart's table,
  and no `picture_text` note is given. The command says so
  (`Options.ChildReads`) of every Office file that opens, an encrypted one
  with its password, but not where `-children=false` leaves the embedded
  files out of Markdown, HTML and text.
- **A picture's name** (`Image.ID`) is its number in the store that the
  file keeps its pictures in (`image5.png`), that of a template's AutoText,
  which has a store of its own, after `image-a` (`image-a1.png`), and that
  of a picture in the line of a Word text its place in the `Data` stream
  (`image-d1024.png`).
- **Without pictures** (`Options.Images` is `ImagesNone`): no `image`
  block is given, and a picture's alternative text, text its author
  wrote, is kept, as go-fast-core's documentation has it for every library: a
  `note` with `type` `attribute` and the text, where the image block
  would stand (in a Word document among the blocks of its paragraph,
  with the paragraph's `Loc.Chars`; on a sheet at the picture's cell,
  `Loc.Range`; on a slide with the shape's box and record), with
  `attribute` `wzDescription`, the name the three formats give the text
  (the property of the shape that shows the picture, [MS-ODRAW]
  2.3.4.3). A picture with no alternative text gives nothing, and the
  other blocks are those a reading with pictures gives (two paragraphs
  of code with a picture between them stay two blocks). The note
  carries what the file declares of the picture, as its `image` block
  does with pictures: the note of a picture the file declares hidden is
  `hidden`. It carries nothing else of the picture: not the address it
  links to, its name or size, nor the number of the document of the
  embedded object it shows (`child`), which is among the children all
  the same; in the stored part it is marked as every block there is
  (`stored`, `name`). A picture's alternative text is the picture's, not
  text of the part: a part of pictures and no text is `part.image_only`
  whether they have alternative text or not, and so whatever
  `Options.Images` is, with `ImagesNone` too, where the alternative text
  stands as notes. With pictures
  (`ImagesMeta`, the default, and `ImagesData`) nothing changes: the
  alternative text is the `image` block's text.
