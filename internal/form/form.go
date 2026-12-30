// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

// Package form builds sequential prompts from a struct.
package form

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/choice"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/prompt"
	"github.com/nfx/go-tui/internal/term"
)

type config struct {
	defaults   any
	hasDefault bool
	prefix     string
	dropdowns  map[string]any
}

// SetDefault implements option.Default.
func (c *config) SetDefault(d any) {
	c.defaults = d
	c.hasDefault = true
}

// WithDropdown configures the choices for a named field.
func WithDropdown(name string, items any) option.Opt {
	return option.OpT(func(c *config) error {
		if name == "" {
			return fmt.Errorf("%w: field name is empty", errs.ErrInvalidOption)
		}
		if c.dropdowns == nil {
			c.dropdowns = make(map[string]any)
		}
		c.dropdowns[name] = items
		return nil
	})
}

// WithPrefixf sets the heading displayed before the form.
func WithPrefixf(prefix string, args ...any) option.Opt {
	return option.OpT(func(c *config) error {
		c.prefix = fmt.Sprintf(prefix, args...)
		return nil
	})
}

type field struct {
	index        int
	name         string
	label        string
	typ          reflect.Type
	choices      []any
	dropdown     bool
	defaultValue option.DefaultValue
}

// Form prompts for exported fields in declaration order. Errors discard all answers.
func Form[T any](ctx context.Context, opts ...option.Opt) (T, error) {
	var zero T
	c := &config{}
	err := option.Opts(opts).Apply(c)
	if err != nil {
		return zero, err
	}
	fields, err := c.fields(reflect.TypeFor[T]())
	if err != nil {
		return zero, err
	}
	err = ctx.Err()
	if err != nil {
		return zero, err
	}
	err = c.heading(ctx)
	if err != nil {
		return zero, err
	}
	result := new(T)
	value := reflect.ValueOf(result).Elem()
	for _, f := range fields {
		err = ctx.Err()
		if err != nil {
			return zero, err
		}
		answer, err := f.read(ctx)
		if err != nil {
			return zero, fmt.Errorf("%s: %w", f.name, err)
		}
		value.Field(f.index).Set(answer)
	}
	return *result, nil
}

// fields validates the entire schema and resolves defaults before asking questions.
// TODO: Support recursive structs and resolve defaults by matching nested field names.
func (c *config) fields(typ reflect.Type) ([]field, error) {
	if typ.Kind() != reflect.Struct {
		return nil, fmt.Errorf("%w: form requires a struct, got %s", errs.ErrInvalidOption, typ)
	}
	defaults, err := c.defaultStruct()
	if err != nil {
		return nil, err
	}
	fields := make([]field, 0, typ.NumField())
	used := make(map[string]bool)
	for i := range typ.NumField() {
		sf := typ.Field(i)
		if !sf.IsExported() {
			continue
		}
		f := field{index: i, name: sf.Name, label: sf.Name, typ: sf.Type}
		if label := sf.Tag.Get("heading"); label != "" {
			f.label = label
		}
		f.defaultValue, err = c.fieldDefault(defaults, sf)
		if err != nil {
			return nil, err
		}
		items, configured := c.dropdowns[sf.Name]
		if configured {
			err = f.setChoices(items)
			used[sf.Name] = true
		} else {
			err = f.configure()
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", sf.Name, err)
		}
		fields = append(fields, f)
	}
	for name := range c.dropdowns {
		if !used[name] {
			return nil, fmt.Errorf("%w: unknown field %q", errs.ErrInvalidOption, name)
		}
	}
	return fields, nil
}

// fieldDefault resolves an explicit binding or matches the field name directly.
func (c *config) fieldDefault(defaults reflect.Value, sf reflect.StructField) (option.DefaultValue, error) {
	var result option.DefaultValue
	path, bound := sf.Tag.Lookup("bind")
	if !bound {
		path = sf.Name
	}
	value, err := c.defaultField(defaults, path)
	if err != nil {
		return result, err
	}
	if !value.IsValid() || !value.CanInterface() {
		if bound {
			return result, fmt.Errorf("%w: bind %q for %s does not resolve to an exported field",
				errs.ErrInvalidOption, path, sf.Name)
		}
		return result, nil
	}
	if !value.Type().AssignableTo(sf.Type) {
		return result, fmt.Errorf("%w: default for %s has type %s, want %s",
			errs.ErrInvalidOption, sf.Name, value.Type(), sf.Type)
	}
	return option.DefaultValue{Set: true, Raw: value.Interface()}, nil
}

// defaultField follows a field path, including through non-nil pointers.
func (c *config) defaultField(defaults reflect.Value, path string) (reflect.Value, error) {
	value := defaults
	for _, name := range strings.Split(path, ".") {
		for value.IsValid() && value.Kind() == reflect.Pointer && !value.IsNil() {
			value = value.Elem()
		}
		if !value.IsValid() || value.Kind() != reflect.Struct {
			return reflect.Value{}, nil
		}
		sf, ok := value.Type().FieldByName(name)
		if !ok {
			return reflect.Value{}, nil
		}
		next, err := value.FieldByIndexErr(sf.Index)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("%w: default for %s: %w", errs.ErrInvalidOption, path, err)
		}
		value = next
	}
	return value, nil
}

// defaultStruct resolves the supplied struct or pointer without dereferencing nil.
func (c *config) defaultStruct() (reflect.Value, error) {
	value := reflect.ValueOf(c.defaults)
	for value.IsValid() && value.Kind() == reflect.Pointer && !value.IsNil() {
		value = value.Elem()
	}
	if !c.hasDefault {
		return reflect.Value{}, nil
	}
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("%w: form default must be a non-nil struct", errs.ErrInvalidOption)
	}
	return value, nil
}

// configure chooses the default widget for a supported field type.
func (f *field) configure() error {
	switch f.typ.Kind() {
	case reflect.Bool:
		choices := reflect.MakeSlice(reflect.SliceOf(f.typ), 2, 2)
		choices.Index(0).SetBool(false)
		choices.Index(1).SetBool(true)
		return f.setChoices(choices.Interface())
	case reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return nil
	default:
		return fmt.Errorf("%w: unsupported field type %s", errs.ErrInvalidOption, f.typ)
	}
}

// setChoices snapshots a typed slice and checks its values against the field.
func (f *field) setChoices(items any) error {
	values := reflect.ValueOf(items)
	if !values.IsValid() || values.Kind() != reflect.Slice || values.Len() == 0 {
		return fmt.Errorf("%w: dropdown requires a non-empty slice", errs.ErrInvalidOption)
	}
	f.choices = make([]any, values.Len())
	for i := range values.Len() {
		value := values.Index(i)
		if !value.Type().AssignableTo(f.typ) {
			return fmt.Errorf("%w: choice type %s cannot be assigned to %s",
				errs.ErrInvalidOption, value.Type(), f.typ)
		}
		f.choices[i] = value.Interface()
	}
	f.dropdown = true
	return nil
}

// read delegates to the existing widgets, then converts the answer to the field type.
func (f *field) read(ctx context.Context) (reflect.Value, error) {
	var opts []option.Opt
	if f.defaultValue.Set {
		opts = append(opts, option.WithDefault(f.defaultValue.Raw))
	}
	if f.dropdown {
		answer, err := choice.Dropdown(ctx, f.label, f.choices, opts...)
		if err != nil {
			return reflect.Value{}, err
		}
		value := reflect.New(f.typ).Elem()
		if answer != nil {
			value.Set(reflect.ValueOf(answer))
		}
		return value, nil
	}
	if f.typ.Kind() != reflect.String {
		opts = append(opts, prompt.WithValidation(func(_ context.Context, text string) error {
			_, err := f.parse(text)
			return err
		}))
	}
	answer, err := prompt.Input(ctx, f.label, opts...)
	if err != nil {
		return reflect.Value{}, err
	}
	return f.parse(answer)
}

// parse converts input without truncation or overflow.
func (f *field) parse(text string) (reflect.Value, error) {
	value := reflect.New(f.typ).Elem()
	var err error
	switch f.typ.Kind() {
	case reflect.String:
		value.SetString(text)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var n int64
		n, err = strconv.ParseInt(strings.TrimSpace(text), 10, f.typ.Bits())
		value.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var n uint64
		n, err = strconv.ParseUint(strings.TrimSpace(text), 10, f.typ.Bits())
		value.SetUint(n)
	case reflect.Float32, reflect.Float64:
		var n float64
		n, err = strconv.ParseFloat(strings.TrimSpace(text), f.typ.Bits())
		value.SetFloat(n)
	default:
		return reflect.Value{}, fmt.Errorf("%w: unsupported field type %s", errs.ErrInvalidOption, f.typ)
	}
	if err != nil {
		return reflect.Value{}, err
	}
	return value, nil
}

// heading uses the same accent and rule as a table heading.
func (c *config) heading(ctx context.Context) error {
	title := ansi.Text(c.prefix).OneLine()
	if title == "" {
		return nil
	}
	if binding := backend.FromContext(ctx); binding != nil {
		headingCtx, cancel := context.WithCancel(ctx)
		write := binding.Backend.Writer(headingCtx)
		write(title)
		cancel()
		return nil
	}
	_, out := term.DefaultStreams(ctx)
	if !term.Default.OutputIsTerminalFor(ctx, out) {
		return nil
	}
	look := term.Default.BindTheme(ctx, term.Default.CurrentTheme(), out, nil)
	if bold, ok := look.Funcs["bold"].(func(...any) string); ok {
		title = bold(title)
	}
	text := look.Style(look.Roles.Accent, ansi.Text(title))
	rule := look.Style(look.Roles.Accent, ansi.Text(strings.Repeat("━", ansi.Text(title).Width())))
	_, err := fmt.Fprintf(out, "%s\n%s\n", text, rule)
	if err != nil {
		return fmt.Errorf("heading: %w", err)
	}
	return nil
}
