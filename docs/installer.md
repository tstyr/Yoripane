# Windows setup notes

Use the [Japanese quick start](../README.ja.md) for normal use. **かんたん接続** is the default and needs no receiver site. For the second option, **受信サイトを使う**, the matching receiver can be deployed by a distributor following [the hosting guide](home.md). Send the plain HTTPS origin separately. Do not send a pairing QR, key, local management link or IP address to other users.

## Build and verify

Use Windows x64, Go as specified in go.mod, PowerShell 7 and Inno Setup 6 with support for external downloads, SHA-256 verification, full archive extraction and Japanese messages. Run `./scripts/build-installer.ps1` at the repository root. To select a specific compiler use `-Compiler` with the full ISCC.exe path. The result is an unsigned network installer in scratch. Pushing a version tag that matches `#define Version` runs the checks and publishes that exact build as a prerelease. Verify release assets against the SHA-256 shown by GitHub. Setup does not include a preset receiver, a private signing key or the downloaded third-party archives.

## Components

| Download | Purpose |
| --- | --- |
| [Gyan FFmpeg 9.1 Essentials](https://github.com/GyanD/codexffmpeg/releases/tag/9.1) | Local app tools. No system PATH edit. |
| [Virtual Display Driver 26.12.3 x64](https://github.com/VirtualDrivers/Virtual-Display-Driver/releases/tag/26.12.3) | New installations of Root\\MttVDD only. Windows enforces driver trust. |
| [NefCon 1.21.1](https://github.com/nefarius/nefcon/releases/tag/v1.21.1) | Temporary x64 helper for device creation and driver installation. |

Hashes and exact upstream asset URLs are pinned in [the installer](../installer/Yoripane.iss). An unavailable or changed archive blocks setup. Check upstream licenses before redistributing third-party binaries. The installer retrieves each archive at installation time. Driver configuration is initialized only for a new device when the default configuration directory is absent. Existing adapters are left in place. A new single MTT monitor can be detached after setup if a separate active output remains. Mirrored displays, ambiguous targets and an unsupported layout require manual attention. No driver signature policy changes or certificate installation. Windows asks a person to accept the driver publisher, SignPath Foundation, and preselects Don't install. Setup explains this first and offers a retry.

## Scope

Setup writes `lan` or the hosted origin to receiver.txt beside the executable. Run setup again to switch. An existing hosted origin stays selected on upgrade. The installed shortcut launches automatic mode. The standalone development binary keeps its loopback default. To try automatic mode from source use `-site https://example.org -peer auto` with your own origin. Automatic mode uses encrypted signaling and only private IPv4 WebRTC candidates on directly attached networks. It checks the selected ICE pair before capturing. Network membership alone cannot authorize access. Protect the key and trust the site delivering the JavaScript.

The inbound rule Yoripane.Setup.WebRTC.UDP is limited to the installed program, LAN and wireless interfaces, LocalSubnet, UDP 48200–48209 and the Private profile. The optional public-network task also enables the Public profile. Domain profiles are excluded. Hosted mode has no inbound TCP rule. Only enable the public option on networks you trust. Easy connection adds Yoripane.Setup.LAN.TCP for inbound TCP 48199 with the same program, interface, subnet and profile limits. Setup asks before enabling the public profile when Windows reports a public network. Setup changes no network classification. Remove any previous manual rules separately. Uninstall removes the dedicated rules and program files but leaves the shared virtual adapter and its settings intact. Disable startup from the tray and revoke saved access first. Pairing files remain under the Windows user's LocalAppData directory.

## Verification limits

Tests cover private-address selection, pinned peer regression, synthetic Chrome WebRTC playback and changes to video settings. An unprivileged extraction test exercises all three verified downloads and removal of the test files. The [installer workflow](../.github/workflows/installer.yml) also runs `scripts/setup-check.ps1` on a disposable Windows Server runner. It checks a silent elevated install, the driver node, both firewall rules, the served page and removal. This does not validate every Windows 11 PC, device restart, UAC prompts or a physical tablet. Test a clean PC before broad deployment.
