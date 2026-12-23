# Yoripane

**[Windows 11 x64 セットアップ](https://github.com/tstyr/Yoripane/releases/download/v0.2.0-preview.1/Yoripane-0.2.0-preview.1-Setup-x64.exe)**　[日本語の使い方・トラブル対処](README.ja.md)

初回は配布元から受け取った受信サイトの URL を入力します。FFmpeg と未導入の仮想ディスプレイドライバーをセットアップが準備します。PC に表示された QR を iPad で読み取ると接続できます。IP 入力は不要です。

## Quick start for iPad

1. Obtain the trusted Yoripane receiver **site URL** from your distributor, or [deploy one](docs/home.md). This build has no default service. Connect both devices to a trusted LAN with internet access.
2. Quit older copies. Download the [Windows 11 x64 installer](https://github.com/tstyr/Yoripane/releases/tag/v0.2.0-preview.1). This unsigned development preview requires administrator access during setup. Enter your HTTPS origin once. Setup downloads FFmpeg, adds a missing MTT virtual display adapter and configures a local-subnet UDP rule. See [setup details](docs/installer.md).
3. Launch Yoripane from Start. Scan the QR **inside the PC page** with the iPad camera, then tap **ペアリングして接続**. The address bar on Windows is a private console for that PC. No IP entry, certificate profile or command line is needed.
4. Move a window with Windows + Shift + Arrow. Input starts disabled. Grant it from the PC only for a trusted tablet. Choose **••• → 切断** to disconnect.

For Home Screen use, add the site in Safari, launch the installed app and scan the QR inside it. Save a key only on your own device. Right-click the tray icon for **Start at sign-in**.

During playback, open **••• → 画質設定** to select the capture width, frame rate ceiling and target bitrate. Press **適用** to apply. The receiver remembers successful settings in local browser storage. Switching restarts the encoder briefly while retaining the virtual desktop.

**Give a Windows app its own screen in your tablet browser.** Move a window onto a virtual monitor and view it over your local network.

[日本語](README.ja.md) · [Design decisions](docs/design.md) · [Security](SECURITY.md) · [Contributing](CONTRIBUTING.md)

![Yoripane receiver pairing screen captured in Chrome](docs/receiver.png)

**Developer preview for Windows 11 x64.** Tested with a real 1920 × 1080 virtual output and Chrome on the same PC. A user confirmed a moving test window on a physical iPad over Wi-Fi. A Windows test window also registered two simultaneous touches from the iPad. Broad compatibility and 2360 × 1640 at 60 fps remain validation targets. Source builds require a separate driver installation. Do not use around sensitive content.

## Developer demo on the PC only

Install Go matching go.mod, and a recent FFmpeg build on PATH with H.264 encoding. For real displays, verify `ffmpeg -h filter=gfxcapture` lists `hmonitor`. In a standard PowerShell window at the repository root run

```powershell
New-Item -ItemType Directory -Force scratch
go mod verify
go build -trimpath -o scratch/Yoripane.exe .
.\scratch\Yoripane.exe -demo
```

The host opens a local management page. Open [the receiver](http://127.0.0.1:48199/) in a second tab on the same PC. Enter the eight digits and click **Connect display**. A moving test pattern requires no driver and permits no input. Choose **••• → Disconnect**, then press Ctrl+C in PowerShell. The default loopback URL works only on this PC.

## Extend the desktop

1. Use a trusted, signed installation of [Virtual Display Driver](https://github.com/VirtualDrivers/Virtual-Display-Driver) exposing one **MTT1337** monitor. In Windows Display settings leave that virtual monitor disconnected. Keep your physical monitor active. Avoid other software controlling the same target.
2. Run `.\scratch\Yoripane.exe -list`. Look for `active=false MTT=true`. Optional `-probe-display` briefly activates and restores it. Start the host without `-demo` for local verification.
3. For a tablet choose [direct LAN setup](docs/lan.md) or the [Home Screen receiver and Windows tray](docs/home.md). Scan the QR or enter the code. Move a window onto the new desktop using Windows display settings to check its position. The host shows sent FPS and bitrate. Receiver controls include full screen, a keyboard field and WebRTC statistics.
4. Input starts off. **Allow input** sends fingers as Windows touch contacts. Try one-finger scrolling or two-finger zoom in a touch-aware app. Windows may translate touches into clicks for older software. The receiver also supports a physical mouse and limited text and navigation keys. Use only with a trusted device. Disconnect from either side. A dropped session holds the screen for 12 seconds after loss is detected.

## Video controls

| Flag | Default | Meaning |
| --- | --- | --- |
| -fps | 60 | Capture ceiling, 15–60 |
| -max-width | 1280 | Stream width cap. Use 0 for native pixels |
| -diagnostics | off | Print receiver and sender counters locally |
| -mbps | 5 | Target bitrate, 2–50 |
| -encoder | auto | Probe h264_amf, h264_nvenc, h264_qsv, libx264 |
| -peer | unrestricted private peers | Limit the receiver to one IPv4 address |
| -mouse-touch | off | Use mouse emulation for fingers in legacy applications |
| -duration | 0 | Optional time limit such as 20m |

The default profile keeps the Windows workspace at its original size and reduces the video resolution to prioritize responsiveness. For sharper text try `-max-width 0 -mbps 14`. For software fallback try `-fps 30 -encoder libx264`. Static desktop FPS can drop naturally. Use a trusted FFmpeg build and watch CPU load on software encoding.

## Architecture and validation

An independent Windows guard temporarily attaches the dormant display. FFmpeg captures the selected HMONITOR, then Pion sends H.264 over WebRTC. A control data channel handles input. A separate loopback console manages access. Direct mode runs offline. Optional hosted pairing uses a trusted HTTPS receiver and a WebSocket relay for encrypted signaling. Media and controls still travel directly over the LAN.

```powershell
go test .
go vet .
npm ci --ignore-scripts
npm run check
.\scripts\notices.ps1
npm run smoke
```

The smoke test uses installed Chrome, FFmpeg and the built executable. Use `npm run smoke -- --real` only on a suitable test PC. Adding `--crash` terminates the test host. Verify recovery with `-list`. See [validation notes](docs/verification.md).

## What remains

- Expand Safari and Chrome testing on physical tablets, perform long runs, measure latency and address intermittent stalls.
- Improve GPU transfer, frame timing and bitrate adaptation. Test additional GPU vendors.
- Support per-session display creation, mode selection, DPI and rotation changes and a signed installation flow. Today Windows supplies the existing mode, the browser fits the video and topology changes can end a session.
- Improve Windows controls, accessibility and keyboard handling. The command-line build leaves firewall configuration to the operator.

Original code and illustration are [MIT licensed](LICENSE). FFmpeg and driver binaries are separate. See [licensing notes](docs/design.md) before redistribution.
