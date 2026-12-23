# Home Screen receiver and Windows tray

Use this mode when the tablet can access a trusted public HTTPS site but cannot install a local certificate. Both devices need internet access for pairing and reconnection. Video, touch and keyboard data travel directly across the local network. The PC must be awake, signed in and running Yoripane. Follow device management and network policies.

## Publish a receiver you control

Use a dedicated Cloudflare Workers origin with SQLite Durable Objects. Review the account, site name and [current limits](https://developers.cloudflare.com/durable-objects/platform/pricing/) first. Deploying replaces any Worker with that name in the selected account. Use a trusted checkout, PowerShell 7, npm and an authenticated Wrangler installation. From the repository root run

```powershell
npm ci --ignore-scripts
./scripts/site.ps1
wrangler deploy -c cloud/wrangler.jsonc
```

The site script stages only public receiver files in scratch/site. The optional in-app camera reader uses jsQR distributed with its Apache-2.0 license at /jsQR-LICENSE.txt. Redeploy after receiver changes. Do not publish the Windows console or pairing file. Use the HTTPS origin returned by Wrangler as the site below.

## Start Windows from source with a fixed peer

Windows installer users can instead enter the HTTPS origin once during setup and skip this section. See [setup details](installer.md).

Install the driver and FFmpeg described in the [README](../README.md). Leave the MTT display disconnected. Use stable private IPv4 addresses on a trusted LAN. Substitute your own site and tablet address.

```powershell
New-Item -ItemType Directory -Force dist
go build -trimpath -ldflags="-H=windowsgui" -o dist/YoripaneTray.exe .
.\dist\YoripaneTray.exe -resident -startup -site https://example.org -peer 192.168.50.24
```

Omit `-startup` for a manual launch. Keep this executable at a stable path. Startup saves the site and peer for the current Windows user and uses default media settings. Use the console build without `-resident` or `-startup` to diagnose problems. Allow only inbound UDP 48200–48209 for this executable, local adapter, local IPv4 address, current network profile and tablet IPv4 address. No inbound LAN TCP port is needed. Allow outbound HTTPS and secure WebSockets to your site. Keep port forwarding off. Check both IP addresses and the firewall after network changes.

## Connect

1. Click the tray icon to show the private console. Open just the site origin in iPad Safari. Use Share → Add to Home Screen and enable Open as Web App when available. Launch the icon before pairing. Safari also works without installation. See [Apple's iPad guide](https://support.apple.com/guide/ipad/ipad8f1f7a29/ipados).
2. In the receiver, choose **QR コードを読み取る** and show the PC QR code to the camera. Alternatively type the displayed key. Camera images are processed on the device. Only on a personal, trusted device where storage is allowed, check **この iPad に保存する**. Choose **ペアリングして接続**. Grant local network access if permitted and requested.
3. The session starts view-only by default. Use **今回だけ入力を許可** on Windows for this connection. **次回からもこの iPad の入力を許可** also allows future touch and keyboard control for this key and address. Input can affect the whole Windows session. Keep it off on shared devices.
4. Use **••• → 切断** to release the screen. Next time, open the icon and choose **接続する**. If storage was cleared or refused, pair again. The cached receiver shell alone cannot establish an offline session.

## Revoke and remove

Use **入力の自動許可を解除** to clear remembered input permission. Use **ペアリングを解除してキーを更新** to terminate the session, replace the key and clear input permission. Disconnect alone still allows future pairing. Remove stored keys on the tablet with **保存した PC を削除** in each browser or installed copy. Revoke before changing the site or peer.

Right-click the tray icon, uncheck **Start at sign-in**, then choose **Quit Yoripane**. Remove the dedicated firewall rule and any shortcut you created. After revocation and exit, remove the corresponding pairing file under `%LOCALAPPDATA%\Yoripane` if retiring the installation. Retire the dedicated Worker separately if no longer needed.

## Trust and testing

The relay sees connection addresses, timing, message sizes, a stable room identifier and a one-use challenge. It handles encrypted session descriptions and reconnect tickets. The website supplies executable code that can access the pairing key. Only trust an origin and deployment account you control. Protect the QR, key and any browser history containing a pairing fragment. An IP address is a network restriction, not hardware identity.

For a synthetic test with Chrome and a console build at scratch/Yoripane.exe, set `YORIPANE_SITE` to the deployed origin and run `node scripts/hosted.mjs`. This creates a separate demo pairing under the Windows user profile. It checks a simulated camera feed, video, remembering a key, reconnecting, forgetting, rotating and loading the cached UI. Physical iPad camera, network and management restrictions need a real-device check.
