// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

// Command gofastmsbin extracts Word, Excel and PowerPoint files in the
// binary formats of Office 97 to 2003 (.doc, .xls, .ppt) into the
// shared document model of the go-fast libraries and prints them as JSON,
// Markdown or plain text.
//
//	gofastmsbin [flags] file-or-directory...
//
// A directory stands for the Office files in it and below it. With one
// input the JSON is indented; with several, or with -children=separate,
// each document is one line.
//
// JSON, Markdown and text are written as the parts are read, a block and a
// row at a time, so that the document is never held whole, only about the
// parts being read (a sheet, a slide, a Word document's body); the bytes are
// those of the document read whole. What is written for a file is held until
// the file is read, the first 64 MiB in memory and a larger output in a
// temporary file, so that a file that fails or passes -timeout leaves no part
// of a document. With -timeout 0 it is written as it is read; should reading
// then stop partway through a file, what was written of it is cut short and
// the command says so and ends. With -children=separate a document is read
// whole, and written with each embedded object after it. Only the documents
// go to standard output: everything said about them goes to standard error,
// and the exit status is 1 if any input could not be read.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"

	"github.com/go-fast-docs/go-fast-core"
	"github.com/go-fast-docs/go-fast-core/imagefile"
	"github.com/go-fast-docs/go-fast-msbin"
	"github.com/go-fast-docs/go-fast-ooxml"
)

// heldInMemory is gofastcore.HeldOutput.InMemory: 0 for its default, and
// less in a test.
var heldInMemory int

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// The extensions of the files this command picks out of a directory.
var extensions = map[string]bool{
	".doc": true, ".dot": true,
	".xls": true, ".xlt": true, ".xla": true,
	".ppt": true, ".pps": true, ".pot": true,
}

// run is the command: it reads args and writes documents to stdout and
// messages to stderr, and returns the exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gofastmsbin", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var (
		format   = flags.String("format", "json", "what to print: json, markdown, html or text")
		output   = flags.String("o", "", "write to this file instead of standard output")
		parts    = flags.String("parts", "", "parts to read, by number: 3, or 2-5 (the body of a Word document is part 1; sheets and slides count from 1)")
		cells    = flags.Bool("cells", false, "report what the cells of a workbook hold besides what they show: formulas, types and stored values")
		rounded  = flags.Bool("rounded", false, "write numbers of a spreadsheet and of charts as the document shows them, rounded by their formats, and not with every digit they are stored with")
		workers  = flags.Int("workers", 0, "sheets or slides read at a time (0: one for each CPU)")
		password = flags.String("password", "", "password of an encrypted file, and of encrypted files embedded in it")
		maxCells = flags.Int64("max-cells", 0, "cells kept from a workbook (0: the default, 20 million; -1: no limit)")
		maxBytes = flags.Int64("max-decoded-bytes", 0, "decompressed bytes read from a file and the files embedded in it (0: the default, 2 GiB; -1: no limit)")
		maxText  = flags.Int64("max-text-bytes", 0, "bytes of text a document and the files embedded in it may hold (0: the default, 256 MiB and 8 times the size of the file; -1: no limit)")
		timeout  = gofastcore.AddTimeoutFlag(flags, "")
		quiet    = flags.Bool("quiet", false, "say nothing about files that were read; failures are still reported")
		version  = flags.Bool("version", false, "print the version and exit")
	)
	// The flags shared by every go-fast command (go-fast-core's documentation, "Commands").
	gofastcore.AddSpansFlag(flags, "")
	pictures := imagefile.AddFlags(flags, "")
	renderFlags := gofastcore.AddRenderFlags(flags)
	unused := gofastcore.AddUnusedMastersFlag(flags)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: gofastmsbin [flags] file-or-directory...")
		fmt.Fprintln(stderr, "Extracts Word, Excel and PowerPoint files in the binary formats (.doc, .xls, .ppt). A directory stands for such files in it and below it.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(stdout, "gofastmsbin", moduleVersion())
		return 0
	}
	fail := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "gofastmsbin: "+format+"\n", args...)
		return 2
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return 2
	}
	if *format != "json" && *format != "markdown" && *format != "html" && *format != "text" {
		return fail("unknown format %q: json, markdown, html or text", *format)
	}
	if *timeout < 0 {
		return fail("-timeout wants 0 (no limit) or more, not %v", *timeout)
	}
	opts := gofastcore.Options{Workers: *workers, Spans: renderFlags.Spans(*format), Cells: *cells, Rounded: *rounded, Password: *password}
	opts.UnusedMasters = *unused
	opts.Limits.MaxDecodedBytes, opts.Limits.MaxTextBytes = *maxBytes, *maxText
	mode, saver, err := pictures.Output(imagefile.Target{Format: *format, File: *output}, renderFlags)
	if err != nil {
		return fail("%v", err)
	}
	opts.Images = mode
	if *parts != "" {
		first, last, ok := strings.Cut(*parts, "-")
		if !ok {
			last = first
		}
		a, err1 := strconv.Atoi(strings.TrimSpace(first))
		b, err2 := strconv.Atoi(strings.TrimSpace(last))
		if err1 != nil || err2 != nil || a < 1 || b < a {
			return fail("-parts wants a number or a range such as 2-5, not %q", *parts)
		}
		opts.Parts = gofastcore.PartRange{First: a, Last: b}
	}
	extractor := &gofastmsbin.Extractor{MaxCells: *maxCells}
	opts.Child = gofastcore.PointToGofast(children(extractor))
	render := &gofastcore.RenderOptions{}
	renderFlags.Apply(render)
	if *format == "json" || render.Children || renderFlags.Separate() {
		// Where -children=false leaves the embedded documents out, the text
		// drawn in the pictures that stand for them is given.
		opts.ChildReads = reads(extractor, gofastcore.Options{Password: opts.Password, Limits: opts.Limits})
	}

	// The inputs: the files named, and the Office files in the
	// directories named.
	var inputs []string
	status := 0
	for _, arg := range flags.Args() {
		info, err := os.Stat(arg)
		if err != nil {
			fmt.Fprintf(stderr, "gofastmsbin: %v\n", err)
			status = 1
			continue
		}
		if !info.IsDir() {
			inputs = append(inputs, arg)
			continue
		}
		var found []string
		err = filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Fprintf(stderr, "gofastmsbin: %v\n", err)
				status = 1
				return nil
			}
			// Office keeps a lock file named "~$..." beside an open file.
			if !d.IsDir() && extensions[strings.ToLower(filepath.Ext(path))] && !strings.HasPrefix(d.Name(), "~$") {
				found = append(found, path)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(stderr, "gofastmsbin: %v\n", err)
			status = 1
		}
		sort.Strings(found)
		inputs = append(inputs, found...)
	}

	out := stdout
	if *output != "" {
		file, err := os.Create(*output)
		if err != nil {
			fmt.Fprintf(stderr, "gofastmsbin: %v\n", err)
			return 1
		}
		defer file.Close()
		out = file
	}
	w := bufio.NewWriter(out)
	defer w.Flush()
	var jsonOpts *gofastcore.JSONOptions
	if len(inputs) == 1 {
		jsonOpts = &gofastcore.JSONOptions{Indent: "  "}
	}
	dest := &struct{ io.Writer }{w} // where HTML goes: what is held of a file, or the output
	// HTML: a page for one document, one page of all for several.
	page := gofastcore.NewHTMLStream(dest, render, len(inputs) == 1 && !renderFlags.Separate())

	// open gives the writer of a document in the format asked for.
	open := func(w io.Writer, head *gofastcore.Document, path string) gofastcore.PartWriter {
		switch *format {
		case "markdown":
			return gofastcore.NewMarkdownRenderer(w, head, render)
		case "html":
			dest.Writer = w
			return page.Open(head, path)
		case "text":
			return gofastcore.NewTextRenderer(w, head, render)
		}
		return gofastcore.NewJSONWriter(w, head, jsonOpts)
	}
	held := gofastcore.HeldOutput{InMemory: heldInMemory} // what is written for a file, while -timeout may still end it
	defer held.Drop()

	written := 0
	for _, path := range inputs {
		if ctx.Err() != nil {
			fmt.Fprintln(stderr, "gofastmsbin: interrupted")
			return 1
		}
		o := opts
		o.Name = filepath.Base(path)
		if !renderFlags.Separate() {
			// Written a part at a time, as the parts are read. Markdown
			// and text of several files begin with the file's name, once
			// its first part has been read. With a time limit they go to
			// held first, and to the output once the file is read whole.
			fw := w
			if *timeout > 0 {
				held.Drop()
				fw = bufio.NewWriterSize(&held, 64<<10)
			}
			before := *page // to go on from, where nothing is written of the file
			begin := func() {
				if len(inputs) == 1 || *format == "json" || *format == "html" {
					return
				}
				if written > 0 {
					fmt.Fprintln(fw)
				}
				if *format == "markdown" {
					fmt.Fprintf(fw, "<!-- %s -->\n\n", strings.ReplaceAll(path, "--", "- -"))
				} else {
					fmt.Fprintf(fw, "==> %s <==\n", path)
				}
			}
			fctx, timed := gofastcore.StartFile(ctx, *timeout, 0)
			warnings, started, err := streamFile(fctx, extractor, path, &o, fw, func(head *gofastcore.Document) gofastcore.PartWriter { return open(fw, head, path) }, begin, saver)
			if err == nil && *format != "json" && *format != "html" {
				_, err = fmt.Fprintln(fw)
			}
			if err == nil && fw != w {
				err = fw.Flush()
			}
			err = timed(err)
			if err != nil {
				if started && fw == w {
					// What was written of the document is cut short.
					w.Flush()
					fmt.Fprintf(stderr, "%s: %v; the output for it is cut short\n", path, err)
					return 1
				}
				fmt.Fprintf(stderr, "%s: %v\n", path, err)
				status, *page = 1, before
				continue
			}
			if !*quiet {
				if note := gofastcore.Remarks(warnings, "-max-cells=Extractor.MaxCells", "-max-decoded-bytes", "-max-text-bytes"); note != "" {
					fmt.Fprintf(stderr, "%s: %s\n", path, note)
				}
			}
			if fw != w {
				err = held.CopyTo(w)
			}
			if err == nil {
				err = w.Flush()
			}
			if err != nil {
				fmt.Fprintf(stderr, "gofastmsbin: writing %s: %v\n", path, err)
				return 1
			}
			written++
			continue
		}
		fctx, timed := gofastcore.StartFile(ctx, *timeout, 0)
		doc, err := extractor.ExtractFile(fctx, path, &o)
		err = timed(err)
		if err == nil {
			err = saver.Save(doc, "")
		}
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)
			status = 1
			continue
		}
		if !*quiet {
			if note := doc.Remarks("-max-cells=Extractor.MaxCells", "-max-decoded-bytes", "-max-text-bytes"); note != "" {
				fmt.Fprintf(stderr, "%s: %s\n", path, note)
			}
		}
		// With -children=separate, each embedded object is a document of
		// its own after its file, traced to where it stands; the document
		// is read whole, and JSON written a document a line.
		docs := doc.Separate()
		for i, d := range docs {
			if err != nil {
				break
			}
			switch *format {
			case "json":
				if err = d.WriteJSON(w, nil); err == nil {
					err = w.WriteByte('\n')
				}
			case "html":
				name := ""
				if i == 0 {
					name = path // an embedded document begins with the line that names it
				}
				err = page.Write(d, name)
			case "markdown":
				if len(inputs) > 1 && i == 0 {
					if written > 0 {
						fmt.Fprintln(w)
					}
					fmt.Fprintf(w, "<!-- %s -->\n\n", strings.ReplaceAll(path, "--", "- -"))
				}
				if i > 0 {
					fmt.Fprintln(w)
				}
				if err = d.WriteMarkdown(w, render); err == nil {
					_, err = fmt.Fprintln(w)
				}
			default:
				if len(inputs) > 1 && i == 0 {
					if written > 0 {
						fmt.Fprintln(w)
					}
					fmt.Fprintf(w, "==> %s <==\n", path)
				}
				if i > 0 {
					fmt.Fprintln(w)
				}
				if err = d.WriteText(w, render); err == nil {
					_, err = fmt.Fprintln(w)
				}
			}
		}
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gofastmsbin: writing %s: %v\n", path, err)
			return 1
		}
		written++
	}
	if *format == "html" {
		dest.Writer = w
		err := page.Close()
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			fmt.Fprintf(stderr, "gofastmsbin: %v\n", err)
			return 1
		}
	}
	return status
}

// streamFile opens the file at path and writes the document it holds a
// part at a time, as each is read, with the PartWriter open gives for its
// fields before the parts, so that what is held is about one part and not
// the whole document. begin is called before the first part is written,
// or before the end of a document with no part: an error before then
// leaves out as it was. Each part is flushed to out as it is done.
//
// It returns the document's warnings, its own and its parts', for the
// remarks on standard error. saver saves the pictures of each part before
// it is written; nil saves none. written says whether any of the document has
// been written: an error after that leaves the output cut short.
func streamFile(ctx context.Context, e *gofastmsbin.Extractor, path string, o *gofastcore.Options, out *bufio.Writer,
	open func(head *gofastcore.Document) gofastcore.PartWriter, begin func(), saver *imagefile.Saver) (warnings []gofastcore.Warning, written bool, err error) {
	f, err := e.Open(path, o)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	pw := open(&gofastcore.Document{SchemaVersion: gofastcore.SchemaVersion, Source: f.Source(), Metadata: f.Metadata()})
	var pictures *imagefile.Pictures
	if saver != nil {
		if pictures, err = saver.Document(""); err != nil {
			return nil, false, err
		}
	}
	for part, err := range f.Parts(ctx) {
		if err != nil {
			return warnings, written, err
		}
		if pictures != nil {
			if err := pictures.Part(&part); err != nil {
				return warnings, written, fmt.Errorf("a picture cannot be saved: %w", err)
			}
		}
		warnings = append(warnings, part.Warnings...)
		if !written {
			begin()
			written = true
		}
		if err := pw.WritePart(&part); err != nil {
			return warnings, written, err
		}
		if err := out.Flush(); err != nil {
			return warnings, written, err
		}
	}
	if !written {
		begin()
		written = true
	}
	// The children and the warnings are complete once the parts have been
	// read; Children adds to what Warnings says.
	children, err := f.Children(ctx)
	if err != nil {
		return warnings, written, err
	}
	if pictures != nil {
		if err := pictures.Children(children); err != nil {
			return warnings, written, fmt.Errorf("a picture cannot be saved: %w", err)
		}
	}
	own := f.Warnings()
	warnings = append(warnings, own...)
	if err := pw.WriteChildren(children); err != nil {
		return warnings, written, err
	}
	if err := pw.WriteWarnings(own); err != nil {
		return warnings, written, err
	}
	return warnings, written, pw.Close()
}

// moduleVersion is the version this command was built from.
func moduleVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// children reads the files embedded in a document: one of the binary
// Office formats with this library, an Office Open XML file (.docx,
// .xlsx, .pptx) with go-fast-ooxml. Which it is is decided from the
// file's first bytes, never from its name. Anything else is listed and
// not read: the command gofast of github.com/go-fast-docs/go-fast reads
// documents with files of other formats in them.
func children(extractor *gofastmsbin.Extractor) gofastcore.ChildFunc {
	open := &gofastooxml.Extractor{}
	return func(ctx context.Context, name, mime string, r io.ReaderAt, size int64, o *gofastcore.Options) (*gofastcore.Document, error) {
		zipped, compound := begins(r)
		switch {
		case zipped:
			return open.Extract(ctx, r, size, o)
		case compound:
			// A compound file: one of these formats, or an encrypted
			// Office Open XML package, which is a compound file too.
			doc, err := extractor.Extract(ctx, r, size, o)
			if errors.Is(err, gofastcore.ErrUnsupported) {
				if other, err2 := open.Extract(ctx, r, size, o); err2 == nil || !errors.Is(err2, gofastcore.ErrUnsupported) {
					return other, err2
				}
			}
			return doc, err
		}
		return nil, fmt.Errorf("gofastmsbin: an embedded file that is neither a binary Office file nor an Office Open XML file: %w", gofastcore.ErrUnsupported)
	}
}

// begins reports whether a file begins as a zip archive or as a compound
// file does.
func begins(r io.ReaderAt) (zipped, compound bool) {
	var head [8]byte
	n, _ := r.ReadAt(head[:], 0)
	return n >= 4 && string(head[:4]) == "PK\x03\x04", n == 8 && string(head[:]) == "\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1"
}

// lookBytes bounds what is decompressed of an embedded file to tell whether it
// is read (reads), as each file that is shown is looked at, and then read on
// the limit of the document. Of the 409 different Office files embedded in 8,702 development files, all are told rightly with 64 KiB.
const lookBytes = 256 << 10

// reads reports whether children reads a file (Options.ChildReads): whether
// it opens, for which its directory and what its parts share are read, not
// the parts. A file that is damaged there does not, nor does one that is
// encrypted, but for one that the password in opts opens, nor one whose main part is
// longer than lookBytes: the text of its picture is then given twice and not
// lost.
func reads(extractor *gofastmsbin.Extractor, opts gofastcore.Options) gofastcore.ChildReadsFunc {
	if limit := opts.Limits.MaxDecodedBytes; limit <= 0 || limit > lookBytes {
		opts.Limits.MaxDecodedBytes = lookBytes
	}
	open := &gofastooxml.Extractor{}
	return func(_, _ string, r io.ReaderAt, size int64) bool {
		if r == nil {
			return false
		}
		zipped, compound := begins(r)
		if compound {
			if f, err := extractor.OpenReaderAt(r, size, &opts); err == nil {
				f.Close()
				return true
			}
		} else if !zipped {
			return false
		}
		f, err := open.OpenReaderAt(r, size, &opts)
		if err != nil {
			return false
		}
		f.Close()
		return true
	}
}
