<div align="center">

<img src="packaging/icon-256.png" width="112" alt="SnowDesk icon">

# SnowDesk for Windows

Snow falls across your desktop, settles on window edges and the taskbar, and scatters when you move a window.

</div>

## Run SnowDesk

1. On Windows 10 or 11 (x64), extract the Windows ZIP into a folder you want to keep. If you have the source code, follow the build instructions below.
2. Double-click **SnowDesk.exe**. The app runs in the notification area without opening a console or a main window.
3. Click the SnowDesk icon near the clock. If you don't see it, open **Show hidden icons** with the up arrow.

Choose **Pause** to hide the snow temporarily. Click **Pause** again to resume, or **Quit SnowDesk** to exit.

## Customize your desktop

- **Frame rate** lets you choose **30 FPS** (default), **60 FPS**, or **120 FPS**. Changes apply immediately and are saved for the next launch.

- **Snow amount**, **Flake size**, and **Opacity** control the snowfall. Try Blizzard for the heaviest snow.
- **Pile up on windows** lets snow collect on exposed window tops and the bottom taskbar. Resize a window to shake snow off, fling it sideways, or brush a pile away with the pointer.
- **Decorations** includes Christmas lights, icicles, wind gusts, cursor sparkles, frosted corners, shooting stars, fireflies, falling leaves, and candles. Drag the candles to move them to another corner.
- Hover over the tray icon for the Christmas countdown.
- **Start at sign-in** launches SnowDesk for your Windows account. Turn it off before moving the executable, then enable it again from the new location.

## Windows behavior and privacy

SnowDesk uses a transparent, click-through Win32 overlay on the **primary display**. Only the candle drag area accepts clicks when candles are enabled. The overlay hides when a foreground window covers the display. Higher frame rates, resolutions and more effects can increase CPU use. Visible smoothness depends on your display's refresh rate and how quickly your PC can render each frame.

SnowDesk reads window bounds, visibility, window classes and pointer position. It does not capture screen contents, read window titles or connect to a network.

Settings are stored in `%APPDATA%\SnowDesk\settings.json`. Start at sign-in uses the `SnowDesk` value under `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run`.

To uninstall, turn off **Start at sign-in**, quit SnowDesk and delete the executable. Delete the settings file if you want to remove your preferences too.

## CPU and GPU usage

On an Intel Core i5-12400F (12 logical processors) and NVIDIA GeForce RTX 4060 at 1920 × 1080, a roughly 30-second sample with the **Normal** snow preset, window piles, Christmas lights, icicles and cursor sparkles gave these results:

| Metric | Observed usage |
| --- | ---: |
| SnowDesk CPU, averaged across all logical processors | 0.49% |
| SnowDesk GPU, as reported by Windows GPU Engine counters | 0% detected |

For the same 1080p settings, these are rough estimates of average CPU usage as a share of the whole CPU.

| PC type | Estimated CPU usage |
| --- | ---: |
| Older or low-power PC with 4 logical processors | ~1–4% |
| Typical laptop or desktop with 8–12 logical processors | ~0.5–2% |
| Recent desktop with 16 or more logical processors | ~0.2–1% |

These estimates use the i5-12400F measurement as a reference. Higher resolutions and heavier snowfall can push usage above these ranges.

SnowDesk renders on the CPU. Windows composites the overlay through Desktop Window Manager, so the GPU figure only covers usage attributed directly to SnowDesk. Usage varies with resolution and enabled effects.

## Build from source

Install [Go 1.27 or newer for Windows](https://go.dev/dl/). From the repository root in PowerShell, run

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-H=windowsgui" -o build/SnowDesk.exe .
.\build\SnowDesk.exe
```

The first build downloads the Go Windows bindings. No C compiler is required.

To run the optional two-second overlay test, quit SnowDesk and leave the primary desktop visible. In PowerShell, run

```powershell
$env:SNOWDESK_DESKTOP_TEST = "1"
try { go test -count=1 -timeout 15s -run TestDesktop . }
finally { Remove-Item Env:SNOWDESK_DESKTOP_TEST }
```

## License

[MIT](LICENSE)
