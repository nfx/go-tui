---
title: "Tables"
weight: 90
---

## Table

Renders a slice using an explicit row template. Separate columns with tabs.
Column widths account for wide characters, emoji and escape sequences.
See [Template helpers](#template-helpers) for functions available in row templates.
See [`TableAuto`](#tableauto) for templates generated from struct fields and
[`TableIter`](#tableiter) for streaming rows.

{{< recorded name="table/basic" title="A table rendered with an explicit row template" >}}

## TableAuto

Generates a row template from struct metadata for quick tabular output.
Use [`WithIncludeColumns`](#withincludecolumns) or
[`WithSkipColumns`](#withskipcolumns) to select fields, and
[`WithColumnFormat`](#withcolumnformat) or [`WithColumnTemplate`](#withcolumntemplate)
to customize their display. See [Header inference and tags](#header-inference-and-tags)
for field naming rules.

{{< recorded name="table/table-auto" title="A table generated from struct fields" >}}

## TableIter

Consumes an iterator ([`iter.Seq2`](https://pkg.go.dev/iter#Seq2)) and renders rows incrementally.
Iterator fetch errors are reported with row numbers. [`WithSortBy`](#withsortby)
collects the entire iterator before rendering, so use it with a finite iterator.
With [`WithColumnGreenRedScale`](#withcolumngreenredscale), previously rendered
rows are not recolored as new values arrive.

{{< recorded name="table/table-iter" title="Rows streaming into a table from an iterator" >}}

## Facts

`Facts` prints a single struct as a vertical list of fields and values.
Column options such as [`WithIncludeColumns`](#withincludecolumns),
[`WithSkipColumns`](#withskipcolumns), [`WithColumnRenamed`](#withcolumnrenamed)
and [`WithNA`](#withna) also apply to facts.

{{< recorded name="table/facts" title="A service displayed as a list of facts" >}}

## WithIncludeColumns

Select the fields to display in an automatic table or facts list.
Use [`WithSkipColumns`](#withskipcolumns) to hide specific fields instead.

{{< recorded name="table/with-include-columns" title="An automatic table showing selected columns" >}}

## WithSkipColumns

Hide fields from an automatic table or facts list.
Use [`WithIncludeColumns`](#withincludecolumns) to select the fields to display.

{{< recorded name="table/with-skip-columns" title="An automatic table with a column omitted" >}}

## WithColumnRenamed

Use `tui.WithColumnRenamed("Detail.Count", "Items")` to change the displayed
header for a field or nested field path. Field paths remain available to other
column options. The new header must be nonempty. When sorting by the new header,
place the rename option before [`WithSortBy`](#withsortby).

## WithSortBy

Sort by multiple columns in priority order with [`Table`](#table),
[`TableAuto`](#tableauto) or [`TableIter`](#tableiter). This example sorts by region
ascending, then latency descending within each region.

Each key can be a field name, nested field path or header. The optional
direction is case insensitive and defaults to ascending. Strings, booleans,
numbers and `time.Time` are supported. Nil pointers sort first in ascending
order. Equal rows retain their input order, and the input slice is unchanged.
Field names take precedence over headers; duplicate headers are ambiguous.

{{< recorded name="table/with-sort-by" title="A table sorted by region and latency" >}}

## WithAggregateTotal

Use `tui.WithAggregateTotal("Count", "Amount")` to sum numeric columns.
Names can be field paths or unambiguous displayed headers. The final row
contains the selected totals in bold when the output supports styling.
The label `Total` is right-aligned in the column immediately before the
first summed column, when one exists. Remaining cells are blank.
A rule spans the fitted table width. Nil values are skipped and an empty
table has no total row. Automatic tables apply their column formatters to
totals. Explicit row templates use the field's default format for totals.
Tables with totals buffer rows to fit the total and data together.

## WithColumnFormat

Format one column with a function that receives its field value.
For all fields of a type, use [`WithColumnTypeFormat`](#withcolumntypeformat).
For a row-based Go template, use [`WithColumnTemplate`](#withcolumntemplate).

{{< recorded name="table/with-column-format" title="Latency formatted in milliseconds" >}}

## WithColumnTypeFormat

Format fields of a particular type with a function. A column-specific
formatter set with [`WithColumnFormat`](#withcolumnformat) takes precedence over a
type formatter.

{{< recorded name="table/with-column-type-format" title="Time fields formatted using the kitchen layout" >}}

## WithColumnTemplate

Render a column with a Go template. The template receives the row value and
can use the same [template helpers](#template-helpers) as an explicit row template.
Use [`WithColumnFormat`](#withcolumnformat) for a function that receives the field value.

{{< recorded name="table/with-column-template" title="An updated time rendered with the ago helper" >}}

## WithFloat64AsPercent

Display float64 values as percentages.
Use [`WithFloat64AsPercentPositiveColored`](#withfloat64aspercentpositivecolored)
to also color positive and negative values.

{{< recorded name="table/with-float64-as-percent" title="Uptime values displayed as percentages" >}}

## WithFloat64AsPercentPositiveColored

Display float64 values as percentages, with green for positive values and red
for negative values. [`WithFloat64AsPercent`](#withfloat64aspercent) displays
percentages without this coloring.

{{< recorded name="table/with-float64-as-percent-positive-colored" title="Positive and negative percentage changes in color" >}}

## WithColumnGreenRedScale

Color a column on a five-step scale from green for low values to red for high
values. The scale ranks unique values seen so far. For [`TableIter`](#tableiter), previously
rendered rows are not recolored.
Use [`WithColumnRedGreenScale`](#withcolumnredgreenscale) when higher values are desirable.

{{< recorded name="table/with-column-green-red-scale" title="Latency colored from green to red" >}}

## WithColumnRedGreenScale

Color a column on a five-step scale from red for low values to green for high
values. This is useful when higher values are desirable.
Use [`WithColumnGreenRedScale`](#withcolumngreenredscale) when lower values are desirable.

{{< recorded name="table/with-column-red-green-scale" title="Uptime colored from red to green" >}}

## WithNA

Use a non-empty placeholder for empty cells and nil fields in automatic tables
and facts. Without it, empty cells remain blank.
See [`TableAuto`](#tableauto) and [`Facts`](#facts).

{{< recorded name="table/with-na" title="Missing values displayed as N/A" >}}

## WithMultilineCells

Render line breaks inside cells as aligned physical rows. Without this option,
line breaks are rendered as spaces. Wide characters and escape sequences are
measured in columns, and colors stay with their cells.
See [`WithMaxWidth`](#withmaxwidth) to cap the rendered row width.

{{< recorded name="table/table-multiline" title="A table with aligned multiline cells" >}}

## WithMaxWidth

Cap the total rendered row width, including cell padding. Long rows are
truncated to fit. See [`WithMultilineCells`](#withmultilinecells) for rendering
line breaks within cells.

{{< recorded name="table/with-max-width" title="A table constrained to a maximum width" >}}

## Header inference and tags

- Header names are inferred from `json` / `xml` tags first, then field names.
- `header:"CUSTOM"` overrides inferred headers.
- Header options include `align-right` and `align-left`.
- Nested structs are flattened unless the nested type exposes `String()`.

## Template helpers

Table templates use predefined helper functions documented in
[Template functions](themes.md#template-functions).
