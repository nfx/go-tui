// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package integration

import (
	"bytes"
	tui "github.com/nfx/go-tui"
	"github.com/nfx/go-tui/internal/tcommon"
	"github.com/nfx/go-tui/terst"
	"testing"

	"github.com/nfx/go-tui/internal/assert"
)

func TestTableWithPrefix(t *testing.T) {
	var buf bytes.Buffer
	rows := []struct{ Name string }{{Name: "worker"}}
	err := tui.TableAuto(&buf, rows, tui.WithPrefixf("Agent %d", 2))
	assert.NoError(t, err)
	assert.Contains(t, terst.StripSGR(buf.String()), "Agent 2\n━━━━━━━\n")
}

func TestOptTRejectsWrongWidget(t *testing.T) {
	err := tui.WithDefault("x")("nope")
	assert.ErrorIs(t, err, tui.ErrBug)
	assert.Contains(t, err.Error(), "need option.Default, got string")
}

func TestEntryPointsRejectOptionsOfOtherWidgets(t *testing.T) {
	_, err := tui.Input(t.Context(), "Name", tui.WithWorkers(2))
	assert.ErrorIs(t, err, tui.ErrBug)

	_, err = tui.Dropdown(t.Context(), "Pick", []string{"a"}, tui.WithNonEmpty())
	assert.ErrorIs(t, err, tui.ErrBug)

	_, err = tui.NewMaxProgressBar(t.Context(), "bar", 1, tui.WithHideAnswer())
	assert.ErrorIs(t, err, tui.ErrBug)

	_, err = tui.NewSpinners(t.Context(), tui.WithPrefixf("group"))
	assert.ErrorIs(t, err, tui.ErrBug)

	tcommon.UseFrames(t)
	group, err := tui.NewSpinners(t.Context())
	assert.NoError(t, err)
	defer group.Close()
	_, err = group.Add(t.Context(), tui.WithHideAnswer())
	assert.ErrorIs(t, err, tui.ErrBug)

	_, err = tui.FilePicker(t.Context(), "Pick", tui.WithWorkers(2))
	assert.ErrorIs(t, err, tui.ErrBug)
}
