---
title: "Spinners"
weight: 80
---

## Spinners

All [spinners](#spinner) are part of the group. [`tui.LongRunning`](#longrunning) is the shortcut to display a [`Spinner`](#spinner) for a single function.

### NewSpinners

Create a group of spinners that share a terminal region. The group uses the
[`context.Context`](https://pkg.go.dev/context#Context) for its lifetime. Close it
when the work is finished to release the terminal resources. Use [`Add`](#spinnersadd)
to create a row and [`Close`](#spinnersclose) to stop the group.

{{< recorded name="spinner/new-spinners" title="Two spinners in a shared group" >}}

{{< recorded name="spinner/multi-spinners" title="Several spinners updating independently" >}}

### `Add` {#spinnersadd}

Add a top-level spinner to the group with a context and optional settings.
The spinner stops when its context is canceled. Create the group with
[`NewSpinners`](#newspinners). Use [`Add` on a spinner](#spinneradd) to create a
child instead. Set a label with [`WithPrefixf`](#withprefixf) or retain the
finished row with [`WithKeep`](#withkeep).

{{< recorded name="spinner/spinners-add" title="Adding a worker spinner to a group" >}}

### `MustAddBackground`

Add a top-level spinner with a background context. It panics if adding the
spinner fails. Use [`Add` on the group](#spinnersadd) when you need a context or want to handle
the error.

{{< recorded name="spinner/must-add-background" title="Adding a backup spinner with a background context" >}}

### `Close` {#spinnersclose}

Stop the group created by [`NewSpinners`](#newspinners) and wait for its
rendering loop to finish. Running spinners stop with the group. A deferred close
is useful when work can return early. See [`Close` on a spinner](#spinnerclose)
to stop one row. Set [`WithKeep`](#withkeep) when adding rows to retain them
after closing.

{{< recorded name="spinner/spinners-close" title="Closing a group of three running spinners" >}}

## Spinner

### `Add` {#spinneradd}

Create a child under this spinner with [`WithPrefixf`](#withprefixf) or other
options. Use [`Add` on the group](#spinnersadd) for a top-level row. A stopped
or failed parent returns [`ErrSpinnerStopped`](options.md#common-errors).
See [`NewSpinners`](#newspinners) to create the group and [`Close`](#spinnerclose)
to stop the child.

{{< recorded name="spinner/spinner-add" title="Upload tasks added under a deployment every 400ms" >}}

Children are drawn below their parent in the order they were added,
hanging from branches drawn with [`Theme.Symbols`](#themes) (`Branch`, `End` and `Guide`).

```text
▘ deploy: updating services (12s)
├ ▀ api: uploading image (8s)
│ └ ▝ layers: pushing layer 3 (2s)
└ ▐ web: restarting (3s)
▗ checking configuration (0s)
```

- [Closing](#spinnerclose), failing or canceling a spinner stops its running
  children too. A child stopping or failing never affects its parent or siblings,
  and finishing the last child does not finish the parent.
- A stopped or [failed](#fail) spinner takes no children: [`Add`](#spinneradd) returns
  [`ErrSpinnerStopped`](options.md#common-errors).
- A kept or failed child stays visible, and so do the stopped ancestors above
  it, drawn as a neutral row.
- The parent's time includes its children's work; it is not their sum.
- Custom [spinner templates](themes.md) may print `.Elapsed` and `.Depth`; the
  group draws the branches whatever the template prints.
- Every spinner takes one row. When the rows do not fit the terminal, the last
  visible row reads `… N more` and stands for the rows after it. They are not
  scrolled, and they show again when the terminal grows or other rows end.

{{< recorded name="spinner/spinner-options" title="Nested spinners with WithKeep and WithNoElapsed" >}}

### `Update`

Replace the spinner message with a string. Set its label when adding it with
[`WithPrefixf`](#withprefixf). See also [`Updatef`](#updatef) and [`Fail`](#fail).

{{< recorded name="spinner/update" title="A spinner moving through three stages" >}}

### `Updatef`

Update the message using [`fmt.Sprintf`](https://pkg.go.dev/fmt#Sprintf) formatting.
Use [`WithPrefixf`](#withprefixf) to set the label when adding the spinner.
For a plain string, use [`Update`](#update).

{{< recorded name="spinner/updatef" title="A formatted file count updated as work progresses" >}}

### `Fail`

Stop the spinner and display the error message. Running children also stop.
The failure remains visible on a terminal.

{{< recorded name="spinner/fail" title="A connection spinner reporting a timeout" >}}

### `Close` {#spinnerclose}

Stop one spinner. Its row is removed unless [`WithKeep`](#withkeep) is set.
Closing a parent also stops its running children. See [`Close` on the group](#spinnersclose)
to stop all spinners.

The second spinner closes while the first and third continue running.

{{< recorded name="spinner/spinner-close" title="Closing one spinner in a group of three" >}}

## Options

### WithPrefixf

Set a label formatted with [`fmt.Sprintf`](https://pkg.go.dev/fmt#Sprintf) before the
spinner message. The label is drawn in the accent color while the spinner runs.
Without a prefix, the spinner shows the message alone. Set it with [`Add` on the group](#spinnersadd)
or [`Add` on a spinner](#spinneradd).

{{< recorded name="spinner/with-prefixf" title="Three workers with numbered prefixes" >}}

### WithKeep

Keep the spinner row visible after [`Close` on a spinner](#spinnerclose) or
[`Close` on the group](#spinnersclose). Set it when adding the spinner. This
option affects terminal display only.

Apply `WithKeep` to each [`Add`](#spinnersadd) call to retain all three rows.

{{< recorded name="spinner/with-keep" title="All three completed spinners remain visible" >}}

Apply it to a single spinner to retain only that row.

{{< recorded name="spinner/with-keep-spinner" title="Only the second spinner remains visible" >}}

### WithNoElapsed

Hide the elapsed time on a spinner row. By default, terminal rows show the
time from creation until the spinner stops or fails. Pass the option to
[`NewSpinners`](#newspinners) for the whole group or to [`Add`](#spinnersadd) for
one spinner. Without a terminal there is no timer.

{{< recorded name="spinner/with-no-elapsed" title="A cache spinner with its timer hidden beside a default spinner" >}}

## LongRunning

`LongRunning(ctx, message, fn)` shows a spinner while the callback runs and
returns its error. The callback still runs if spinner setup fails. For multiple
spinners, create a group with [`NewSpinners`](#newspinners).

{{< recorded name="spinner/long-running" title="A spinner while a callback runs" >}}

## Without a TTY

When spinner output has no [TTY](https://en.wikipedia.org/wiki/Computer_terminal#Text_terminals),
stage changes are logged through [`slog.Default()`](https://pkg.go.dev/log/slog#Default).
On a TTY, the group renders animated spinners and emits no fallback logs.

The example sets `CI=true` before starting the process to demonstrate the
fallback. [`NewSpinners`](#newspinners) and [`Add`](#spinnersadd) work as usual.
[`Update`](#update), [`Updatef`](#updatef) and [`Close`](#spinnerclose) log
the stage changes and stop.

{{< recorded name="spinner/without-tty" title="Spinner stage changes logged in CI" >}}

Starts, changed [`Update`](#update)/[`Updatef`](#updatef) messages, and stops log at
[INFO](https://pkg.go.dev/log/slog#LevelInfo);
`Fail(err)` logs at [ERROR](https://pkg.go.dev/log/slog#LevelError). Records include
`spinner` (the group's spinner index), `prefix`,
and `status` (`started`, `running`, `stopped`, or `failed`). Repeated identical
updates and animation ticks produce no logs. Failed spinners do not also log a
stop. A stop can result from [`Close`](#spinnerclose) or context cancellation; it does not imply
that the work succeeded. [`WithKeep`](#withkeep) affects terminal display only.

The configured default logger controls the destination, format, and level
filtering. Other initialization errors are still returned. Nested spinners add
`parent` (the spinner index of the parent) and `depth` to their records. The
elapsed time is never logged.

## Themes

The frames are `Theme.Symbols.Spinner`. Each frame is a symbol: a single
display column, like every other symbol. The Unicode preset animates a block
around the four quadrants of the cell (`▘▀▝▐▗▄▖▌`) and terminals without the
Unicode glyphs show `|/-\`.

The example customizes weather frames, tree branches and the running row.
The row template uses `.Depth` to distinguish nested spinners.

{{< recorded name="spinner/theme" title="Custom weather frames and nested spinner branches" >}}

- Frames are cycled in order on each tick, every `Theme.Spinner.Interval`
  (100ms by default). After the last frame, the animation loops back to the
  first.
- An empty slice takes the preset. A frame that is empty, a control
  character, or not exactly one column wide makes `SetDefaultTheme` fail with
  `theme.Symbols.Spinner[i]`.
- Color the frames with the spinner templates, see [Themes](themes.md), not
  with escape codes inside the frames.
- A spinner group keeps the frames it started with.

## Sharing a terminal with prompts

Spinners can share the default terminal output with [`Input`](input.md) and [`Password`](input.md),
including their validation feedback. Spinner updates continue while a validator
runs. Closing a spinner group releases its rendering resources without changing
the active prompt's terminal input mode.

Route accompanying logs through [`tui.Stderr()`](options.md#stderr)
so they participate in the same rendering coordination. See
[Input and Password](input.md#withvalidation) for validation and feedback options.

{{< recorded name="spinner/multi-spinners-and-logs" title="Spinners and structured logs sharing one terminal" >}}
