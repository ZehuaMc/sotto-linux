# CachyOS / Plasma Wayland acceptance

Install and launch Sotto from the Plasma application menu using the [Linux build steps](../README.md#linux-cachyos--kde-plasma-wayland-x86_64). Confirm the real compositor session, not XWayland:

```bash
printf '%s / %s\n' "$XDG_CURRENT_DESKTOP" "$XDG_SESSION_TYPE"
CGO_ENABLED=0 SOTTO_LINUX_NATIVE=1 go test ./internal/ocr -run '^TestTesseractNative$' -v
CGO_ENABLED=0 MYGO_NATIVE_SQLITECORE="$PWD/build/linux-amd64/libSqlitecore.so" go test ./internal/history -v
```

The OCR probe reads a fixed bilingual image. The SQLite tests use temporary databases. Neither requires desktop input or reads the user clipboard.

## Interactive checks on an opted-in desktop

1. From the tray, open Settings and set the translation target to a different language. Check the Hotkeys tab against Plasma **System Settings → Keyboard → Shortcuts**. Assign the default bindings there if the desktop did not offer them. Verify `Ctrl+Alt+A` opens and focuses the input panel. Translate `weather` with the offline dictionary, then press the shortcut again to dismiss it.
2. In a new test editor, select `weather` and press `Ctrl+Alt+D`. Verify the result appears without taking keyboard focus. With a distinct test string in the regular clipboard, verify Paste still inserts that string afterward. An editor that does not set PRIMARY should not be treated as a source of selected text.
3. Open [the bilingual sample](../internal/ocr/testdata/linux-ocr-zh-en.png) and use `Ctrl+Alt+S`. Cancel once with Escape, then select the text. Check that only the selected text reaches OCR, that canceling does not create history, and that switching entries while the picker is open closes it without delivering a late result. Repeat with the source on a second monitor if available.
4. Toggle Minimal Translation Mode with `Ctrl+Alt+F`, repeat a selection, and check that the result and tray status reflect the mode. Open and close history with `Ctrl+Alt+H`; reopen it from the tray. Clear one unused shortcut, check it stops firing and remains unbound after restart, then reassign it.
5. Quit from the tray while a result or history window is open. Relaunch from the application menu and check the previous settings and translation history. Use a test credential to exercise Secret Service if needed; delete the test credential afterward.
