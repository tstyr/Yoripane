## Windows 11 用セットアップ

**下の Assets から `Setup-x64.exe` をダウンロードして開いてください。** 受信サイトの URL は不要になりました。

1. 「Windows によって PC が保護されました」と出たら、**詳細情報 → 実行** を押します（未署名の開発版のためです）。
2. **かんたん接続（おすすめ）** のまま進めます。必要な部品は自動で入ります。「このデバイス ソフトウェアをインストールしますか？」と出たら、発行元が SignPath Foundation であることを確かめて **インストール** を押します。
3. PC に表示された QR を、同じ Wi-Fi の iPad のカメラで読み取ります。

[くわしい使い方と困ったとき](https://github.com/tstyr/Yoripane/blob/v0.3.0-preview.1/README.ja.md)

### 変わったところ

- **マウスカーソル**：iPad を触っても、指を離すと PC のカーソルが元の位置に戻ります。PC でマウスを動かしていた場合はそちらを優先します。Apple Pencil も指と同じ扱いになりました。
- **画面キーボード**：日本語の変換を確定すると正しく送られます。長い日本語が消える問題を直しました。入力欄がキーボードに隠れなくなり、Esc・Tab・Ctrl・Shift・Alt・矢印などのボタンが付きました。
- **導入**：URL も証明書も要らない「かんたん接続」を追加しました。QR を読み取ると自動でつながります。
- **案内**：入力が許可されていないときや、仮想画面のエラーのときに、iPad 側にも理由を表示します。

### ご注意

- かんたん接続のページは暗号化されない HTTP です。**自宅など信頼できる Wi-Fi でだけ**使ってください。
- 指で触れている間は、カーソルが一時的に iPad 側へ移ることがあります。タップしたウィンドウにはキーボードの入力先も移ります。
- **受信サイトを使っている方へ**：新しいキーボード画面を使うには、[受信サイトの再公開](https://github.com/tstyr/Yoripane/blob/v0.3.0-preview.1/docs/home.md)が必要です。古いサイトのままでも接続でき、カーソルの改善は有効です。
- 実物の iPad とこの版の組み合わせは未検証です。確認した範囲は[検証記録](https://github.com/tstyr/Yoripane/blob/v0.3.0-preview.1/docs/verification.md)にあります。

---

Unsigned Windows 11 x64 preview. Setup now offers an easy connection for a trusted home LAN, so no hosted receiver URL is needed. The PC pointer returns after a tablet touch, and on-screen typing handles IME text, long text and modifier keys. Hosted receivers must be redeployed to get the new keyboard.
