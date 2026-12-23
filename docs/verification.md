# Validation log

Development observations from Windows 11 x64 and local headless Chrome. These are short, single-machine checks. The PC had AMD integrated and discrete graphics. AMF identifies the encoder interface, not which physical GPU ran it.

| Test | Observation | Scope |
| --- | --- | --- |
| Extend and restore | New 1920 × 1080 desktop to the right of the existing screen. MTT inactive again after close | Real installed virtual driver |
| Watchdog | MTT inactive after force-terminating just the host during playback | One local process failure |
| Capture to Chrome | 89 decoded frames, zero reported packet losses or frame drops in one run. About 10 frames/s over a five-second interval on a mostly static desktop | Real virtual output, local WebRTC, AMF |
| Moving test pattern | 1280 × 720, about 60 frames/s counted over a five-second interval after forcing periodic IDR. Chrome also reported 15 dropped frames across that run | Synthetic video on loopback |
| Software encoder | About 30 frames/s over five seconds at 1280 × 720 and a 30 fps target | Synthetic video on loopback |
| Reconnect | Closing the data channel reconnected the browser. Explicit disconnect rotated the pairing code | Synthetic video |
| Safety | Unit tests cover pairing, origin checks, layout comparison, display filter, input mapping, AVC framing, DER issuance and synthetic isolation | No tablet required |

Early AMF runs stalled. Forced keyframes and paced test input improved short checks. No sustained performance claim. Browser frame counters include dropped frames. The host does not measure capture-to-photon latency or guarantee decoder profile and level compatibility. Native-resolution motion, touch accuracy, long sessions, other GPU vendors and suspend/resume need separate tests.

## Physical tablet check

A tester confirmed a moving bar on the virtual desktop in an iPad browser on the same Wi-Fi. The configured stream was 1920 × 1080, libx264, 30 fps and 8 Mbps targets. This is one visual confirmation. No receiver FPS, latency, device generation or browser version was measured. The local certificate trust flow was not independently verified.

Use PowerShell 7 to run `./scripts/display-check.ps1` during an active MTT session. It displays a stopwatch and moving bar on the secondary target for two minutes. With the host operator present, temporarily enable input, tap the button and check for **Tap received**. Disable input promptly. The script never grants access or changes the layout.

## Native Windows touch

A local Chrome test sent two simultaneous contacts through the WebRTC data channel. A registered Win32 test window on the virtual display received WM_TOUCH with two independent contact IDs, motion and lift events. A subsequent iPad session on Wi-Fi reached two simultaneous contacts in the Windows test panel. It received 1,532 WM_TOUCH messages, including stationary updates. This count measures input messages, not rendered frames. App-specific gesture behavior and ten-finger operation remain unverified. Run `./scripts/touch-panel.ps1` in PowerShell 7 during an active connection to see current positions, peak simultaneous contacts and distance. Only enable input for a test device you control. Disable input afterward. Apps decide how to interpret these events.

## Interactive preset on an iPad

An initial full-width software path exhibited noticeable stalls. A later Wi-Fi run kept a 1920 × 1080 workspace, scaled capture to 1280 × 720, selected h264_amf at a 5 Mbps target with a 60 fps ceiling and used elapsed-time RTP timestamps. The user reported better interaction. Several variables changed together, so this does not establish the contribution of each change.

For the first 60 complete one-second receiver reports after startup with a moving test window, decoded FPS averaged 54.2 (range 50–57). Median reported jitter-buffer delay was 18 ms, median decode time 5 ms and median control-channel round trip 7 ms. Reported cumulative packet loss stayed at zero. These are browser counters rounded per interval. They neither measure final presentation rate nor establish finger-to-glass latency. This short trial does not predict full-resolution or sustained performance.

Use `-diagnostics` to have the receiver send numeric video and control counters to the paired PC once per second. An unavailable receiver value is logged as -1. No third-party telemetry. Avoid publishing raw console logs.

## Pointer return, typing and easy setup in 0.3.0-preview.1

These checks run in GitHub Actions on a disposable Windows Server 2025 runner. No physical tablet took part. The runner has no GPU and could not capture the virtual display, so video there used the synthetic picture.

| Test | Observation | Scope |
| --- | --- | --- |
| Pointer without the fix | A real injected tap moved the pointer from (60, 70) to the tapped point (570, 390) and clicked once | Own test window without touch support |
| Pointer with the fix | The pointer was back at (60, 70) after one tap and after a double tap. One and two clicks arrived at the tapped point | Same window. `TestDesktopCursor` |
| Real virtual display | On the installed 1920 × 1080 MTT display, input did nothing before permission. Afterwards a tap clicked once and the pointer returned to the main screen. Japanese text above 50 characters, an emoji, Ctrl+A, Backspace, an arrow and Shift+Home reached a text box | Host input path without a browser or video. `TestVirtualDisplayInput` |
| Clean installation | Silent setup installed the driver, both firewall rules and the app, which served its page. Uninstall removed the app and rules. The driver publisher was accepted in advance. Without that, Windows waits for a person to choose Install | `scripts/setup-check.ps1` |
| Typing | A Japanese conversion was sent once, after confirmation. Backspace without keydown, a 132-character text, pasted lines and modifiers produced the expected messages | Chrome with simulated IME events, synthetic video |
| Keyboard placement | The bar and the tapped place stayed visible in a reduced visual viewport. Taps and bar buttons kept the focus | Simulated viewport size in Chrome |
| Easy LAN pairing | The QR link connected and played over plain HTTP on the PC's private address | Chrome on the same machine |

Safari and Android on-screen keyboards, a real pen, long drags and the complete path from a tablet still need device checks.

## Reproduction

Run the README checks. Record each renderer and encoder independently. For motion, move a non-sensitive animated window onto the test target. Inspect receiver stats, host throughput, Windows Task Manager GPU engines and CPU. Verify release after explicit disconnect, network loss beyond the grace period, host termination and client sleep. Compare the active monitor layout before and after each trial. Do not include private desktop captures in public results.
