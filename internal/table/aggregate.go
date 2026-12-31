// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package table

import (
	"bytes"
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"text/template"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/errs"
)

type columnTotal struct {
	index   int
	meta    *fieldMetadata
	integer big.Int
	float   float64
}

// initTotals resolves names against the displayed columns after headers are built.
func (t *table) initTotals() error {
	seen := make(map[int]bool, len(t.totalNames))
	for _, name := range t.totalNames {
		index, err := t.totalColumn(name)
		if err != nil {
			return err
		}
		meta := t.columns[index].meta
		if seen[index] || !t.isIntKind(meta.kind) && !t.isUintKind(meta.kind) && !t.isFloatKind(meta.kind) {
			return fmt.Errorf("%w: column %q must be numeric and unique", errs.ErrInvalidOption, name)
		}
		seen[index] = true
		t.totals = append(t.totals, &columnTotal{index: index, meta: meta})
	}
	return nil
}

// totalColumn prefers field paths and accepts unambiguous displayed headers.
func (t *table) totalColumn(name string) (int, error) {
	for i, col := range t.columns {
		if col.meta.name == name {
			return i, nil
		}
	}
	match := -1
	for i, col := range t.columns {
		if col.meta.header != name {
			continue
		}
		if match >= 0 {
			return -1, fmt.Errorf("%w: ambiguous column %q", errs.ErrInvalidOption, name)
		}
		match = i
	}
	if match < 0 {
		return -1, fmt.Errorf("%w: unknown column %q", errs.ErrInvalidOption, name)
	}
	return match, nil
}

// observeTotals sums field values before formatting and skips nil pointers.
func (t *table) observeTotals(v any) {
	for _, total := range t.totals {
		raw, ok := t.fieldValueByPath(v, total.meta.name)
		if !ok {
			continue
		}
		value := reflect.ValueOf(raw)
		switch {
		case t.isIntKind(value.Kind()):
			total.integer.Add(&total.integer, big.NewInt(value.Int()))
		case t.isUintKind(value.Kind()):
			total.integer.Add(&total.integer, new(big.Int).SetUint64(value.Uint()))
		case t.isFloatKind(value.Kind()):
			total.float += value.Float()
		}
	}
}

// setTotal places the sum in a temporary row so column formatters can render it.
func (t *table) setTotal(row reflect.Value, total *columnTotal) error {
	field := row
	for _, part := range strings.Split(total.meta.name, ".") {
		for field.Kind() == reflect.Pointer {
			if field.IsNil() {
				field.Set(reflect.New(field.Type().Elem()))
			}
			field = field.Elem()
		}
		field = field.FieldByName(part)
	}
	if field.Kind() == reflect.Pointer {
		field.Set(reflect.New(field.Type().Elem()))
		field = field.Elem()
	}
	return t.assignTotal(field, total)
}

// assignTotal rejects sums that cannot be represented by the original field.
func (t *table) assignTotal(field reflect.Value, total *columnTotal) error {
	switch {
	case t.isIntKind(field.Kind()):
		if !total.integer.IsInt64() || field.OverflowInt(total.integer.Int64()) {
			return fmt.Errorf("column %q: total overflows %s", total.meta.name, field.Type())
		}
		field.SetInt(total.integer.Int64())
	case t.isUintKind(field.Kind()):
		if !total.integer.IsUint64() || field.OverflowUint(total.integer.Uint64()) {
			return fmt.Errorf("column %q: total overflows %s", total.meta.name, field.Type())
		}
		field.SetUint(total.integer.Uint64())
	default:
		if field.OverflowFloat(total.float) {
			return fmt.Errorf("column %q: total overflows %s", total.meta.name, field.Type())
		}
		field.SetFloat(total.float)
	}
	return nil
}

// addTotals queues a single row with the label immediately before the first total.
func (t *table) addTotals() error {
	if len(t.totals) == 0 || t.consumed == 0 {
		return nil
	}
	rt := t.rowType
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	row := reflect.New(rt)
	for _, total := range t.totals {
		err := t.setTotal(row.Elem(), total)
		if err != nil {
			return err
		}
	}
	cells := make([]ansi.Text, len(t.columns))
	first := len(t.columns)
	for _, total := range t.totals {
		first = min(first, total.index)
		text, err := t.renderTotal(row.Interface(), total)
		if err != nil {
			return err
		}
		cells[total.index] = ansi.Text(text)
	}
	err := t.decorate(cells, nil)
	if err != nil {
		return err
	}
	for _, total := range t.totals {
		cells[total.index] = t.boldTotal(cells[total.index])
	}
	t.totalLabel = first - 1
	if t.totalLabel >= 0 {
		cells[t.totalLabel] = t.boldTotal(ansi.Text("Total"))
	}
	t.addRow(cells)
	t.totalSeparator = true
	return nil
}

// paddedTotalLabel right-aligns the label while keeping the column gap.
func (t *table) paddedTotalLabel(buf *bytes.Buffer, label ansi.Text, col int) error {
	padding := t.columns[col].width - t.cellPad - label.Width()
	err := t.pad(buf, padding)
	if err != nil {
		return err
	}
	_, err = buf.Write(label)
	if err != nil {
		return err
	}
	return t.pad(buf, t.cellPad)
}

// renderTotal uses the automatic column format, or the field's default format
// for explicit row templates, which may contain arbitrary expressions.
func (t *table) renderTotal(row any, total *columnTotal) (string, error) {
	source := total.meta.Template()
	if t.autoTemplate {
		source = t.columnValueTemplate(total.meta)
	}
	tmpl, err := template.New("total").Funcs(t.templateFuncs()).Parse(source)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, row)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

// boldTotal uses the destination's attribute profile.
func (t *table) boldTotal(text ansi.Text) ansi.Text {
	bold, ok := t.look.Funcs["bold"].(func(...any) string)
	if !ok {
		return text
	}
	return ansi.Text(bold(text.String()))
}

// writeTotalSeparator spans the complete fitted row, including column gaps.
func (t *table) writeTotalSeparator(buf *bytes.Buffer) {
	width := 0
	for _, col := range t.columns {
		width += col.width
	}
	buf.Write(t.boldTotal(ansi.Text(strings.Repeat("─", width))))
	buf.WriteByte('\n')
}
