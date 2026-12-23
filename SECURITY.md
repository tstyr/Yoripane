# Security policy

This is a development preview. Treat an authorized viewer like someone sitting at your unlocked PC. Use it only on a LAN you control. Never forward ports, bypass a certificate warning, grant broad firewall exceptions or run the host as administrator.

The Windows installer needs elevation to register the display adapter and create a scoped firewall rule. Run the day-to-day host as a regular user. The installer uses automatic peer discovery on a directly attached private IPv4 subnet. Anyone with the pairing key on a permitted subnet can connect. Use a private network and protect the QR. Easy connection serves the pairing page over unencrypted HTTP. Someone who can intercept traffic on the same network could alter that page or take over pairing, so use it only on a home network you trust and never on public Wi-Fi. Choose hosted HTTPS pairing otherwise. If you require a specific IP, use the manual host and a matching firewall rule instead.

Report vulnerabilities privately through GitHub's **Report a vulnerability** button. Include a minimal description and affected revision. Never attach desktop frames, pairing codes, QR images, console URLs, network addresses, SDP, certificate keys or unredacted logs to public issues. No release has a security support guarantee yet.

For [hosted mode](docs/home.md), trust the origin serving the receiver as well as the devices. The QR grants repeat access for the configured address. Do not save keys or remember input on shared devices. Use **ペアリングを解除してキーを更新** on the PC to revoke all copies and clear persistent input authorization. Disconnect alone permits future connections.

See [trust boundaries and remaining risks](docs/design.md). To revoke access immediately use Disconnect on the host, then exit it. If a display remains active, disconnect only the MTT display in Windows Settings.
