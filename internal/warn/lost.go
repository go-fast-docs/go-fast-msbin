// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package warn

import (
	"strconv"

	"github.com/go-fast-docs/go-fast-core/clean"
	"github.com/go-fast-docs/go-fast-core/loss"
)

// The fixed bounds of this library that can leave content out. Each is
// said once per part it left something out of, as limit.exceeded with
// severity error, with how much it left out; a bound that only bounds
// work loses nothing and is not here.
var (
	// Shared by the three formats.
	CapProjects      = loss.NewCap("VBA projects past "+itoa(MaxProjects)+" were not read", "project", "projects")
	CapProjectSize   = loss.NewCap("VBA projects with a stream larger than "+itoa(MaxProjectSize>>20)+" MiB were not read", "project", "projects")
	CapModules       = loss.NewCap("modules of a VBA project past "+itoa(MaxModules)+" were not read", "module", "modules")
	CapPropertyName  = loss.NewCap("names of custom document properties longer than "+itoa(MaxPropertyName)+" bytes were cut there", "name", "names")
	CapPropertyValue = loss.NewCap("document property values longer than "+itoa(MaxPropertyValue)+" bytes were cut there", "value", "values")
	CapCustomProps   = loss.NewCap("custom document properties past "+itoa(MaxCustomProps)+" were not read", "property", "properties")
	CapProperties    = loss.NewCap("properties of a property set past "+itoa(MaxProperties)+" were not read", "property", "properties")
	CapObjects       = loss.NewCap("embedded objects past "+itoa(MaxObjects)+" were not listed", "object", "objects")
	CapObjectDepth   = loss.NewCap("embedded objects whose storages nest more than "+itoa(MaxObjectDepth)+" deep were listed and not handed on", "object", "objects")
	CapAddress       = loss.NewCap("addresses longer than "+itoa(MaxAddress)+" bytes were cut there", "address", "addresses")
	CapName          = loss.NewCap("names longer than "+itoa(MaxName)+" bytes were cut there", "name", "names")
	// Excel.
	CapSheets             = loss.NewCap("sheets past "+itoa(MaxSheets)+" were not read", "sheet", "sheets")
	CapSheetCols          = loss.NewCap("cells past column "+itoa(MaxCols)+" of the sheet were not read", "cell", "cells")
	CapComments           = loss.NewCap("comments of a sheet past "+itoa(MaxComments)+" were not read", "comment", "comments")
	CapLinks              = loss.NewCap("hyperlinks of a sheet past "+itoa(MaxLinks)+" were not read", "hyperlink", "hyperlinks")
	CapMerges             = loss.NewCap("merged ranges of a sheet past "+itoa(MaxMerges)+" were not read; their cells are given unmerged", "range", "ranges")
	CapCellStyles         = loss.NewCap("cell formats and fonts of the workbook past "+itoa(MaxCellStyles)+" were not read; cells that use them show their values unformatted", "format", "formats")
	CapNumberFormats      = loss.NewCap("number formats of the workbook past "+itoa(MaxNumberFormats)+" were not read; cells that use them show their values unformatted", "format", "formats")
	CapFormula            = loss.NewCap("formulas longer than "+itoa(MaxFormula)+" bytes were not read back", "formula", "formulas")
	CapNames              = loss.NewCap("defined names past "+itoa(MaxNames)+" were not read", "name", "names")
	CapExternalLinks      = loss.NewCap("links to other workbooks past "+itoa(MaxExternalLinks)+" were not read; formulas that use them are not read back", "link", "links")
	CapExternalNames      = loss.NewCap("names of a linked workbook past "+itoa(MaxExternalNames)+" were not read; formulas that use them are not read back", "name", "names")
	CapExternalSheets     = loss.NewCap("sheets of a linked workbook past "+itoa(MaxExternalNames)+" were not read; formulas that use them are not read back", "sheet", "sheets")
	CapSheetRefs          = loss.NewCap("references of the workbook's formulas to other sheets past "+itoa(MaxSheetRefs)+" were not read; formulas that use them are not read back", "reference", "references")
	CapSharedFormulas     = loss.NewCap("shared formulas of a sheet past "+itoa(MaxSharedFormulas)+" were not kept; cells that use them give no formula", "formula", "formulas")
	CapChoiceLists        = loss.NewCap("drop-down lists of a sheet past "+itoa(MaxChoiceLists)+" were not read", "list", "lists")
	CapChoiceRanges       = loss.NewCap("ranges of a sheet's drop-down lists past "+itoa(MaxChoiceRanges)+" were not read", "range", "ranges")
	CapValidationMessages = loss.NewCap("validations with messages past "+itoa(MaxChoiceLists)+" on a sheet were not read", "validation", "validations")
	CapPivotCaches        = loss.NewCap("pivot caches past "+itoa(MaxPivotCaches)+" were not read", "cache", "caches")
	CapPivotFields        = loss.NewCap("fields of a pivot cache past "+itoa(MaxPivotFields)+" were not read", "field", "fields")
	CapPivotItems         = loss.NewCap("values of a pivot cache field past "+itoa(MaxPivotItems)+" were not read", "value", "values")
	CapChartSeries        = loss.NewCap("chart series past "+itoa(MaxChartSeries)+" were not read", "series", "series")
	CapChartPoints        = loss.NewCap("chart points at an index past "+itoa(MaxChartPoints)+" were not read", "point", "points")
	CapChartTitle         = loss.NewCap("chart and series titles longer than "+itoa(MaxChartTitle)+" bytes were cut there", "title", "titles")
	CapChartTotal         = loss.NewCap("charts holding more than "+itoa(MaxChartTotal)+" points were cut there", "chart", "charts")
	CapChartLevels        = loss.NewCap("levels of chart categories past "+itoa(MaxChartLevels)+" were not read", "level", "levels")
	CapCharts             = loss.NewCap("charts of a sheet past "+itoa(MaxCharts)+" were not read", "chart", "charts")
	CapShapes             = loss.NewCap("shapes of a sheet with text past "+itoa(MaxShapes)+" were not read", "shape", "shapes")
	CapPictures           = loss.NewCap("pictures of the document past "+itoa(MaxPictures)+" were not read; shapes that show them are given with no picture", "picture", "pictures")
	CapChartLookup        = loss.NewCap("charts whose data is in sheets of more than "+itoa(MaxChartLookup>>20)+" MiB in all were given with what the charts keep of it, not with what the cells show", "chart", "charts")
	CapPivotTables        = loss.NewCap("pivot tables of a sheet past "+itoa(MaxPivotTables)+" were not read as tables; their cells are given as cells of the sheet", "table", "tables")
	// Word.
	CapFieldCode     = loss.NewCap("field codes longer than "+itoa(MaxFieldCode)+" bytes were cut there", "field", "fields")
	CapFieldDepth    = loss.NewCap("fields nested more than "+itoa(MaxFieldDepth)+" deep were read as text of the field around them; their codes were not kept", "field", "fields")
	CapTableCells    = loss.NewCap("tables of more than "+itoa(MaxTableCells)+" cells were cut there", "table", "tables")
	CapNotes         = loss.NewCap("footnotes, endnotes or comments of a kind past "+itoa(MaxNotes)+" were not read", "note", "notes")
	CapVariables     = loss.NewCap("document variables past "+itoa(MaxVariables)+" were not read", "variable", "variables")
	CapLists         = loss.NewCap("lists past "+itoa(MaxLists)+" were not read; their paragraphs are given without labels", "list", "lists")
	CapDrawingShapes = loss.NewCap("shapes of the document past "+itoa(MaxShapes)+" were not read", "shape", "shapes")
	CapSections      = loss.NewCap("sections past "+itoa(MaxNotes)+" were not read; what they say of their first-page headers and footers and of the numbering of their notes is not applied", "section", "sections")
	CapAuthors       = loss.NewCap("names of comment authors past "+itoa(MaxNotes)+" were not read", "name", "names")
	// Word and PowerPoint, and Excel's drawings.
	CapGroupDepth = loss.NewCap("groups of shapes nested more than "+itoa(MaxGroupDepth)+" deep were not read", "group", "groups")
	// PowerPoint.
	CapSlides       = loss.NewCap("slides past "+itoa(MaxSlides)+" were not read", "slide", "slides")
	CapSlideShapes  = loss.NewCap("shapes of a slide past "+itoa(MaxSlideShapes)+" were not read", "shape", "shapes")
	CapMasterPlaces = loss.NewCap("places of a master for the date, the footer and the slide's number past "+itoa(MaxMasterPlaces)+" were not read", "place", "places")
)

func itoa(n int) string { return strconv.Itoa(n) }

// The bounds, where the code that keeps to them and the messages above
// both need them.
const (
	MaxProjects       = 16
	MaxProjectSize    = 1 << 28
	MaxModules        = 1 << 12
	MaxPropertyName   = clean.MaxLabel
	MaxPropertyValue  = 64 << 10
	MaxCustomProps    = 256
	MaxProperties     = 1 << 12
	MaxObjects        = 1 << 12
	MaxObjectDepth    = 64
	MaxAddress        = clean.MaxAddress
	MaxName           = clean.MaxLabel
	MaxSheets         = 1 << 16
	MaxCols           = 1 << 14
	MaxComments       = 1 << 18
	MaxLinks          = 1 << 18
	MaxMerges         = 1 << 18
	MaxCellStyles     = 1 << 17
	MaxNumberFormats  = 1 << 13
	MaxFormula        = 32 << 10
	MaxNames          = 1 << 14
	MaxExternalLinks  = 1 << 16
	MaxExternalNames  = 1 << 16
	MaxSheetRefs      = 1 << 16
	MaxSharedFormulas = 1 << 20
	MaxChoiceLists    = 1 << 14
	MaxChoiceRanges   = 1 << 18
	MaxChartSeries    = 1 << 10
	MaxChartPoints    = 1 << 20
	MaxChartTitle     = 4096
	MaxChartTotal     = 1 << 21
	MaxChartLevels    = 16
	MaxCharts         = 1 << 12
	MaxSlides         = 1 << 16
	MaxSlideShapes    = 1 << 14
	MaxFieldCode      = 1 << 16
	MaxFieldDepth     = 64
	MaxTableCells     = 1 << 22
	MaxPivotTables    = 1 << 10
	MaxPivotCaches    = 1 << 10
	MaxPivotFields    = 1 << 14
	MaxPivotItems     = 1 << 20
	MaxChartLookup    = 256 << 20
	MaxShapes         = 1 << 16
	MaxPictures       = 1 << 16
	MaxNotes          = 1 << 20
	MaxVariables      = 1 << 14
	MaxLists          = 1 << 14
	MaxGroupDepth     = 64 // officeart.MaxDepth
	MaxMasterPlaces   = 64
)

// The nouns of the warning that parts could not be read to their end.
const (
	DamagedOne  = "stream could not be read to its end"
	DamagedMany = "streams could not be read to their end"
)
