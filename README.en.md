<p align="center"><img src="assets/icon-256.png" width="160" alt="go-gio-kit icon: blocks showing the letters GO, an input box, a small window and password dots, with speed lines on the left"></p>

# go-gio-kit

[繁體中文](README.md) | **English** | [日本語](README.ja.md)

> The Traditional Chinese README is the authoritative version. If the versions differ, it takes precedence.

[![PayPal](https://img.shields.io/badge/PayPal-paypal.me%2FThe78ester-00457C?logo=paypal&logoColor=white)](https://paypal.me/The78ester) [![Ko-fi](https://img.shields.io/badge/Ko--fi-the78ester-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/the78ester)

💖 If this tool helps you, please consider supporting development via [PayPal](https://paypal.me/The78ester) or [Ko-fi](https://ko-fi.com/the78ester).

Reusable UI building blocks for [Gio](https://gioui.org) desktop apps: forms for entering tokens and passwords safely, dark and light themes, and window fixes that Gio itself does not handle (Japanese IME on Windows, dark title bar).

Packages that do not depend on a GUI (OS credential store, encrypted files, config folders and more) live in a separate repo: [go-desktop-kit](https://github.com/The78estHerry/go-desktop-kit).

## Packages

| Package | Purpose | Status |
|---|---|---|
| `gioform` | Forms: plain text fields, Secret fields (tokens, passwords), NewSecret fields (setting a new password, with confirmation and strength hint), Choice fields (radio buttons), Select fields (drop-down lists), Combo fields (drop-downs you can type in), Duration fields (times), Check fields (check boxes), option icons, buttons in list rows, foldable advanced fields, adding and removing options, validation, dark and light themes | v0.6.0 |
| `giowin` | Window fixes: Japanese IME on Windows, dark title bar, reading the OS color scheme, the owner window for desktop/userauth prompts (`AuthWindow`) | v0.3.0 |
| `giowidget` | Desktop widget window: borderless, optionally on top, dragged by its background, kept out of the taskbar; remembers its position, jumps next to the pointer, moves to the primary monitor while its monitor is unplugged and back afterwards | v0.2.0 |

## Install

```bash
go get github.com/The78estHerry/go-gio-kit@latest
```

Requires Gio v0.10.3.

## Example

```go
th := gioform.NewTheme(gioform.System.Dark(systemDark))
form := gioform.New(th, []gioform.Field{
    {Key: "host", Label: "Server", Placeholder: "git.example.com",
        Required: true, Validate: gioform.Host("")},
    {Key: "user", Label: "User name", Placeholder: "your-name", Required: true},
    {Key: "token", Label: "Token", Type: gioform.Secret, Required: true, Trim: true},
})

var gw giowin.Window
for {
    e := w.Event()
    gw.HandleEvent(e) // giowin must see every event
    switch e := e.(type) {
    case app.FrameEvent:
        gtx := app.NewContext(&ops, e)
        form.Layout(gtx)
        if v, ok := form.Submitted(); ok {
            save(v.Text("host"), v.Text("user"), v.Secret("token").Bytes())
            v.Wipe() // clear as soon as you are done
            form.Reset()
        }
        e.Frame(gtx.Ops)
    }
}
```

A complete example, which also serves as a manual test, is in [`gioform/example`](gioform/example/main.go):

```bash
go run ./gioform/example
```

The UI text is English by default; replace `form.Labels` (type `gioform.Labels`) to translate it.

### Choice and time fields

- **Select**: a drop-down list that scrolls when long. With the focus on the field, Up and Down change the choice; Enter or Space opens the list, and Esc only closes it without canceling the form.
- **Combo**: a drop-down you can type in. Typing filters the options, Down opens the list, and text that is not in the list is accepted too.
- **Duration**: `◀ 5 min ▶` steps through common values; click the value to type `90` (minutes), `10s`, `3m`, `2:30` or `1m30s`. `Min` and `Max` limit it with a message when exceeded; how to type a time is behind "?". `ParseDuration` and `FormatDuration` can be used on their own.
- **Check**: a check box with the label beside it. Its value is `CheckOn` or `CheckOff`; `Default: CheckOn` starts it checked, and `Required` means it must be checked (as for "I agree"). Read it with `Form.Checked` or `Values.Checked`.
- **Adding and removing options**: set `Field.Add` and `Field.Remove` to show the buttons. "+" in a Combo adds the typed text; in a Select it turns the field into a text box and Enter adds (with `AddExternal` the app handles it). `Option.Fixed` options can never be removed, and `Field.CanRemove` lets the app decide by its own rules; when removing is not allowed the whole button fades, and hovering it shows a warning icon with the reason (replace the icon in `Theme.Icons`). The developer chooses whether removing asks first (`ConfirmRemove`) and can be undone (`UndoRemove`). `Form.OptionsChanged` reports changes so the app can save them.
- **Buttons in list rows**: `Option.Actions` adds small buttons (such as "Edit" and "Remove") to an option in the open list. `Form.OptionActed` reports a click, which does not change the field's value; `Disabled` says why a button cannot be used. `Field.AddInList` puts the Add button of a Select with `AddExternal` in the last row of the list.
- **Advanced and hidden fields**: `Field.Advanced` fields are folded away behind an "Advanced settings" row (`Labels.Advanced`) until the user opens it or one of them has an error; `Form.AdvancedSummary` can say what they hold meanwhile. `Form.SetHidden` takes a field that does not matter now out of the form: it keeps what was typed, but is neither checked nor submitted.
- **Hints of empty fields**: `Palette.Hint` gives them a color of their own, so they do not look typed in; without it they use `Muted`.
- **Disabling a field**: `Form.SetDisabled(key, reason)` fades the whole field, takes it out of focus and input, and shows a warning icon with the reason inside its box (call it again to update it, for example to count down). While a field is disabled the form cannot be submitted; the submit button fades too and shows the reason while hovered. An empty reason enables the field again, and `Form.Focus(key)` moves the caret back to it.

## Security design

- **Secret fields cannot be copied**: a Gio editor still puts its plain text on the clipboard on Ctrl+C/Ctrl+X even when masked; gioform intercepts those keys before the editor sees them. Paste works as usual.
- **Shown only while held**: the Show button of a Secret field masks the text again when released.
- **Values are wipeable bytes**: `SecretValue.Wipe` overwrites the content with zeros. Go strings cannot be cleared and the Gio editor keeps its text as a string, so wiping is best effort; keep secrets in the OS credential store rather than in memory.
- **No API that outputs secrets**: the package only hands values to the caller and never logs or prints them.
- **New passwords may use any Unicode**: strength counts characters, so a sentence in Chinese can be a strong password. The confirmation is compared while typing.

## What giowin fixes

- **Japanese IME on Windows**: Gio v0.10.3 treats `GCS_DELTASTART` (where the change begins) as the start of the composition, so romaji such as `chi`, `tsu`, `kya` and `kitte` can hardly be typed (Zhuyin is not affected). giowin clears that flag before the message reaches Gio. The fix will be removed once upstream is fixed.
- **Dark title bar**: Windows draws the title bar itself; `SetDarkTitleBar` switches it along with the UI.
- **OS color scheme**: `SystemPrefersDark` reads the dark/light setting on Windows, macOS and Linux (GNOME).

## Platform support

Tested on real hardware on Windows only. The macOS and Linux code is implemented but not yet verified on real machines; reports are welcome.

| Package | Windows | macOS | Linux |
|---|---|---|---|
| `gioform` | Tested | Not tested | Not tested |
| `giowin` | Tested | Implemented, not tested (color scheme only) | Implemented, not tested (color scheme only) |
| `giowidget` | Tested | Implemented, not tested (borderless and on top; the window manager places it) | Implemented, not tested (same) |

## License

[MIT](LICENSE). This software is provided as is, without warranty of any kind; the author is not liable for any damage caused by its use.

If this tool helps you, sponsorship to support development is welcome via [PayPal](https://paypal.me/The78ester) or [Ko-fi](https://ko-fi.com/the78ester).
