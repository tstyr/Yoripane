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

Early AMF runs stalled. Forced keyframes and paced test input improved short checks. No sustained performance claim. Browser frame counters include dropped frames. The host does not measure capture-to-photon latency or guarantee decoder profile and level compatibility. Physical iPad playback, native-resolution motion, touch accuracy, long sessions, other GPU vendors and suspend/resume need separate tests.

## Reproduction

Run the README checks. Record each renderer and encoder independently. For motion, move a non-sensitive animated window onto the test target. Inspect receiver stats, host throughput, Windows Task Manager GPU engines and CPU. Verify release after explicit disconnect, network loss beyond the grace period, host termination and client sleep. Compare the active monitor layout before and after each trial. Do not include private desktop captures in public results.
