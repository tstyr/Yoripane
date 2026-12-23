# Direct LAN setup

For hosted pairing without certificate installation, use [the Home Screen guide](home.md). The certificate and TCP instructions below apply only to direct mode.

Use a private network under your control. Give the PC and tablet stable private IPv4 addresses. Run the host without administrator rights. Keep management URLs on the PC. The receiver must see a valid TLS chain with an IP subject alternative name matching the PC address. Do not bypass warnings.

## With a trusted certificate

Replace the example addresses with your PC and tablet addresses. Keep the key outside the repository.

```powershell
.\scratch\Yoripane.exe -bind 192.168.50.20 -peer 192.168.50.21 -cert server.pem -key server.key
```

Use the QR from the host or visit the HTTPS URL shown there. If the firewall blocks access, scope any exception to the executable, interface, local address, tablet address, TCP 48199 and UDP 48200–48209. Remove temporary exceptions after testing. The application does not create any rules or change network profiles. See [Windows Firewall rules](https://learn.microsoft.com/windows/security/operating-system-security/network-security/windows-firewall/rules).

## Temporary lab certificate

A test on an unmanaged device can use a short-lived local issuer. Trusting a root is a device-wide change. Use this only if you understand that risk. Prefer an already trusted certificate.

```powershell
.\scratch\Yoripane.exe -bind 192.168.50.20 -peer 192.168.50.21 -temporary-ca scratch/test.cer -duration 20m
```

Only the public issuer is written. The issuer key signs one leaf in memory and is discarded. The server key stays in process memory. The certificates expire in eight hours. Restarting creates a different issuer and requires a new output filename.

Transfer the public .cer through a trusted channel. Optionally add `-offer-ca` to serve only that public DER to the specified peer for ten minutes at `http://192.168.50.20:48198/yoripane.cer`. This optional port is plaintext and unauthenticated. Use only on a trusted test network. Compare the entire SHA-256 fingerprint displayed by the PC with the certificate details on the tablet **before** installing or enabling trust. Reject any mismatch, unexpected payload or unavailable fingerprint. Do not enter credentials or pairing codes on the HTTP endpoint.

On iPad follow [Apple's profile installation instructions](https://support.apple.com/en-us/102400) and [manual certificate trust instructions](https://support.apple.com/en-us/102390). After testing, disconnect and remove the temporary profile under Settings → General → VPN & Device Management. Remove the temporary firewall rules. Confirm the host has exited and the virtual target is disconnected.

## iPad での確認

信頼済み証明書を優先してください。検証用に一時発行する場合、証明書を信頼すると端末全体に影響します。Windows 画面に表示された SHA-256 指紋を iPad 側の証明書詳細と全桁照合してください。異なる場合や詳細を確認できない場合は中止してください。

検証後は PC で Disconnect を押し、iPad の「設定 → 一般 → VPN とデバイス管理」で今回の Yoripane 用プロファイルだけを削除します。証明書の警告を無視して接続しないでください。
