# Changelog

## Unreleased

## 0.3.0-preview.1

- Return the PC mouse pointer to its previous position after a tablet touch. Movement at the PC takes priority. Treat a pen like a finger.
- Rebuild on-screen typing. Send confirmed IME text, stop dropping Japanese text longer than about 21 characters, support Backspace on Android keyboards and pasted lines, and keep the bar and the tapped place above the keyboard. Add Esc, Tab, Ctrl, Shift, Alt, arrows, Home, End and Delete.
- Add easy connection for a trusted home LAN. Setup no longer needs a hosted receiver URL. Scan the QR to connect.
- Explain disabled input, a missing text target and display errors on the tablet. Show startup errors in a dialog. Use Japanese in the tray menu and the easy mode pages.
- Keep the tablet awake during a session where the browser permits it.
- Build, install, check and publish the installer in GitHub Actions.

## 0.2.0-preview.1

- Add a Windows x64 installer with verified dependency downloads, setup-time virtual display provisioning and a scoped firewall exception.
- Enter the hosted receiver origin once. Connect on a private LAN through the QR code without entering IP addresses. Preserve explicitly pinned peers for manual installations.

## 0.1.0-preview.1

- Adjust streaming width, frame rate and bitrate during playback. Remember the settings on the receiver.
- Package the Windows x64 executables and a self-hostable web receiver without a preset endpoint.

- Add optional HTTPS Home Screen pairing, encrypted signaling, a Windows tray icon, sign-in startup and revocable per-pair input consent.

- Pace RTP timestamps from elapsed time, limit video width to 1280 by default and report optional receiver timings.

- Add a Windows x64 host, a loopback management console and a WebRTC browser receiver.
- Temporarily activate an existing disconnected MTT1337 virtual monitor with a separate recovery process.
- Add opt-in Windows touch, mouse and limited keyboard support, browser statistics, temporary test TLS and synthetic playback checks.
- Driver installation and sustained tablet performance remain open.
