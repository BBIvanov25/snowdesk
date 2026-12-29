# Contributing to SnowDesk

Thanks for helping make it snow on more Windows PCs! Bug reports, ideas and pull requests are all welcome.

## Reporting a bug

Open an [issue](https://github.com/BBIvanov25/snowdesk/issues/new/choose) and include

- your Windows version and build number, plus your processor model,
- what you did, what you expected, and what happened,
- a screenshot or short screen recording if it is visual.

## Suggesting a feature

Open a feature request issue. Describe what you would like to see and why. Small, delightful effects that stay light on CPU fit best.

## Working on the code

Use Windows 10 or 11 (x64) with [Go 1.27 or newer for Windows](https://go.dev/dl/). From the repository root in PowerShell, run

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-H=windowsgui" -o build/SnowDesk.exe .
.\build\SnowDesk.exe
```

| Path | What it is |
|---|---|
| `snow/` | The platform-independent simulation for flakes, piles, decorations and the countdown. |
| `snow/draw.go` | Turns each frame into soft dots and colored triangles. |
| `main_windows.go` | Manages the Win32 overlay, desktop window enumeration and frame scheduling. |
| `render_windows.go` | Draws the snow and decorations into the overlay bitmap on the CPU. |
| `tray_windows.go` | Handles the notification-area menu, preferences and Start at sign-in. |

### Pull requests

1. Fork the repo and create a branch from `main`.
2. Keep each pull request to one change, and add or update tests for behavior you change.
3. Run the tests and vet checks above, then try the resulting executable on Windows.
4. Describe what changed and how you checked it. A before/after screenshot helps for visual changes.

Please keep the app usable without administrator privileges and light on CPU and battery.

By contributing you agree that your contributions are licensed under the [MIT License](LICENSE), and to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
