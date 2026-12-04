# Scratchy

[![CI](https://github.com/auron-labs/scratchy/actions/workflows/ci.yml/badge.svg)](https://github.com/auron-labs/scratchy/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/auron-labs/scratchy?style=flat-square)](https://github.com/auron-labs/scratchy/releases/latest)
[![License: MIT](https://img.shields.io/github/license/auron-labs/scratchy?style=flat-square)](LICENSE)

![Scratchy. Your scratchpad, one hotkey away.](docs/readme-banner.jpg)

Scratchy is a scratchpad that opens with one keyboard shortcut, from any app.
Press the hotkey, type, and press it again (or Esc) to put it away. Your notes
are saved as you type and are still there after a restart.

It runs on macOS, Windows and Linux.

- **One hotkey, anywhere.** The panel opens on the screen your pointer is on and
  hides when you click elsewhere.
- **Tabs for separate notes.** Keep a few notes side by side and switch with the
  keyboard.
- **Nothing to save.** Every keystroke is kept. Save a note to a file only when
  you want one.
- **Syntax highlighting.** Pick a note's language from the status bar, or let
  Scratchy pick one from the file name.
- **Stays out of the way.** No Dock or taskbar icon. Scratchy lives in the menu
  bar or system tray.

## Install

### macOS and Linux

```sh
curl -fsSL https://github.com/auron-labs/scratchy/releases/latest/download/install.sh | sh
```

On macOS this installs `Scratchy.app` in `/Applications` (or `~/Applications`
if you can't write there) and opens it. On Linux it installs Scratchy for your
user in `~/.local` and adds it to your applications menu. Neither needs `sudo`.

### Windows

In PowerShell:

```powershell
irm https://github.com/auron-labs/scratchy/releases/latest/download/install.ps1 | iex
```

This runs the Scratchy installer silently for your user and opens the app.

### Other downloads

The [releases page](https://github.com/auron-labs/scratchy/releases/latest)
also has the Windows installer (`scratchy-setup-<version>-<arch>.exe`) and
Linux `.deb`, `.rpm` and `.tar.gz` packages, for Intel/AMD (`amd64`) and ARM
(`arm64`) machines.

Scratchy checks for a new version each time it starts. When one is available,
**⋯ > Settings** shows it with an **Install update** button.

## Get started

1. Press the hotkey:

   | macOS | Windows | Linux |
   |---|---|---|
   | `Cmd+L` | `Win+Shift+L` | `Ctrl+L` |

   The Scratchy panel appears in the middle of the screen your pointer is on.

2. Type something.

3. Press the hotkey again, press Esc, or click another window. The panel hides.

4. Press the hotkey once more. Your text is where you left it, even after you
   quit Scratchy or restart your computer.

To start Scratchy when you log in, click its icon in the menu bar or system
tray and turn on **Open at login**. It then starts hidden, ready for the
hotkey.

## Using Scratchy

### Keyboard shortcuts

`Cmd` is `Ctrl` on Windows and Linux.

| Shortcut | Action |
|---|---|
| `Cmd+T` | New note |
| `Cmd+W` | Close note |
| `Ctrl+Tab` | Next note |
| `Cmd+S` | Save the note to a file |
| `Cmd+P` | Keep the panel on top, even when you click elsewhere |
| `Esc` | Hide the panel |
| `Cmd+Backspace` (macOS), `Ctrl+Shift+Backspace` (Windows, Linux) | Delete the current line |

Drag with the middle mouse button to put a cursor on each non-empty line you
drag across, then type on all of them at once.

### Notes

- Closing a note that has text asks you to confirm, because its text is
  deleted. Closing the last note hides the panel.
- **Save to a file** (`Cmd+S`) writes the note to a file you choose. The note
  stays in Scratchy, and the file isn't kept in sync with later edits.
- The status bar shows the line, column and word count. Click the language name
  to choose syntax highlighting for the note, or the wrap button to wrap long
  lines.

### Settings

Open **⋯ > Settings** in the panel's top-right corner to:

- **Change the hotkey.** Click **Change** and press the new shortcut. It must
  include `Ctrl`, `Alt`, `Shift` or `Cmd`.
- **Turn error reports on or off.**
- **Install an update**, when a new version is available.

**⋯ > Quit Scratchy** quits the app. You can also quit from the menu bar or
tray icon.

### Where your notes are stored

Scratchy keeps your notes and settings in one file, `app.db`, on your computer:

| System | Folder |
|---|---|
| macOS | `~/Library/Application Support/scratchy` |
| Windows | `%AppData%\scratchy` |
| Linux | `~/.config/scratchy` (or `$XDG_CONFIG_HOME/scratchy`) |

To back up your notes, copy that folder while Scratchy is not running.

## Troubleshooting

**The panel opens on its own with "Hotkey … is unavailable".** Another app
already uses that shortcut. Open **⋯ > Settings** and choose a different
hotkey.

**On Linux, the hotkey does nothing.** On Wayland, global shortcuts go through
your desktop, which may ask you to approve Scratchy's shortcut the first time.
If your desktop has no global shortcuts portal, open Scratchy from the tray
icon instead.

**Something else went wrong.** Scratchy writes logs here:

| System | Folder |
|---|---|
| macOS | `~/Library/Logs/scratchy` |
| Windows | `%LocalAppData%\scratchy\Logs` |
| Linux | `~/.local/state/scratchy` |

Include the latest log when you
[open an issue](https://github.com/auron-labs/scratchy/issues).

## Uninstall

- **macOS and Linux:** run the install script with `--uninstall`:

  ```sh
  curl -fsSL https://github.com/auron-labs/scratchy/releases/latest/download/install.sh | sh -s -- --uninstall
  ```

- **Windows:** uninstall Scratchy from **Settings > Apps**.

Uninstalling keeps your notes. Delete the folder listed in
[Where your notes are stored](#where-your-notes-are-stored) to remove them too.

## Contributing

To build Scratchy from source, run the tests or make a release, see
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

Scratchy is released under the [MIT License](LICENSE).
