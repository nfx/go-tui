// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package form

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/terst"
	"github.com/nfx/go-tui/theme"
)

// formBackend records form interactions without a terminal.
type formBackend struct {
	labels   []string
	headings []string
	fail     error
}

func (b *formBackend) Theme() theme.Theme { return theme.New() }

func (b *formBackend) Writer(context.Context) func(string) {
	return func(s string) { b.headings = append(b.headings, s) }
}

func (b *formBackend) Reader(
	ctx context.Context,
	req backend.Input,
	accept func(context.Context, backend.Answer) bool,
) error {
	b.labels = append(b.labels, req.Label)
	if b.fail != nil {
		return b.fail
	}
	accept(ctx, backend.Answer{UseDefault: true})
	return nil
}

func (b *formBackend) Dropdown(_ context.Context, req backend.Dropdown) (int, error) {
	b.labels = append(b.labels, req.Label)
	return 1, nil
}

func (b *formBackend) Multichoice(context.Context, backend.Multichoice) ([]int, error) {
	return nil, errs.ErrUnsupportedPlatform
}

func TestForm_defaultsAndOverrides(t *testing.T) {
	type input struct {
		Name  string
		Type  string
		Local bool `heading:"Local bank account"`
		Count int16
	}
	defaults := input{Name: "Example", Type: "first", Count: 12}
	terst.Quiet(t)
	got, err := Form[input](t.Context(), option.WithDefault(defaults), WithPrefixf("Account %d", 3),
		WithDropdown("Type", []string{"first", "second"}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, defaults) {
		t.Fatalf("got %+v, want %+v", got, defaults)
	}
}

func TestForm_backend(t *testing.T) {
	type input struct {
		Name  string
		Type  string
		Local bool `heading:"Local bank account"`
	}
	impl := &formBackend{}
	ctx, err := backend.WithBackend(t.Context(), impl)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Form[input](ctx, option.WithDefault(input{Name: "Example", Type: "first"}),
		WithPrefixf("Account %d", 3), WithDropdown("Type", []string{"first", "second"}))
	if err != nil {
		t.Fatal(err)
	}
	if got != (input{Name: "Example", Type: "second", Local: true}) {
		t.Fatalf("unexpected result %+v", got)
	}
	if len(impl.headings) != 1 || impl.headings[0] != "Account 3" {
		t.Fatalf("unexpected headings %v", impl.headings)
	}
	if len(impl.labels) != 3 || !strings.Contains(impl.labels[2], "Local bank account") {
		t.Fatalf("unexpected prompts %v", impl.labels)
	}
}

func TestForm_errors(t *testing.T) {
	type input struct{ Name string }
	tests := []struct {
		name string
		opts []option.Opt
	}{
		{"unknown field", []option.Opt{WithDropdown("Missing", []string{"x"})}},
		{"wrong choices", []option.Opt{WithDropdown("Name", []int{1})}},
		{"empty choices", []option.Opt{WithDropdown("Name", []string{})}},
		{"nil default", []option.Opt{option.WithDefault(nil)}},
		{"wrong default type", []option.Opt{option.WithDefault(struct{ Name int }{})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Form[input](t.Context(), tt.opts...)
			if !errors.Is(err, errs.ErrInvalidOption) || got != (input{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestForm_cancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, err := Form[struct{ Name string }](ctx)
	if !errors.Is(err, context.Canceled) || got.Name != "" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestForm_bind(t *testing.T) {
	type features struct{ Local bool }
	source := struct {
		Name     string
		Features *features
	}{Name: "Example", Features: &features{Local: true}}
	type input struct {
		Name  string
		Local bool `bind:"Features.Local" heading:"Local bank account"`
	}
	terst.Quiet(t)
	got, err := Form[input](t.Context(), option.WithDefault(&source))
	if err != nil {
		t.Fatal(err)
	}
	if got != (input{Name: "Example", Local: true}) {
		t.Fatalf("unexpected result %+v", got)
	}
}

func TestForm_invalidBindings(t *testing.T) {
	type input struct {
		Local bool `bind:"Features.Local"`
	}
	tests := []struct {
		name string
		opts []option.Opt
	}{
		{"no default", nil},
		{"missing field", []option.Opt{option.WithDefault(struct{}{})}},
		{"nil pointer", []option.Opt{option.WithDefault(struct{ Features *struct{ Local bool } }{})}},
		{"wrong type", []option.Opt{option.WithDefault(struct{ Features struct{ Local string } }{})}},
		{"scalar path", []option.Opt{option.WithDefault(struct{ Features string }{})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Form[input](t.Context(), tt.opts...)
			if !errors.Is(err, errs.ErrInvalidOption) || got != (input{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}
