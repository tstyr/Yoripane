# Yoripane

Windows の拡張画面に移したウィンドウを LAN 内のブラウザで表示する開発版です。受信端末に専用アプリは不要です。

![Chrome で撮影した接続画面](docs/receiver.png)

## プロファイルを入れずに iPad から接続する

[公開 HTTPS 受信ページと Windows 常駐の設定](docs/home.md)を利用できます。接続時と再接続時はインターネットが必要です。映像と操作は同じ LAN 内で直接送ります。PC の電源を入れてサインインし、Yoripane を起動しておきます。

1. 自分で管理する HTTPS サイトを Safari で開き、共有 → ホーム画面に追加を選びます。制限がある場合は許可されている範囲で Safari を使います。
2. ホーム画面の Yoripane を開き、PC の通知領域のアイコンをクリックして表示した QR を読み取ります。カメラを使えない場合は接続キーを入力します。
3. 自分専用で保存可能な端末だけ「この iPad に保存する」を選び、「ペアリングして接続」を押します。次回は「接続する」で開始できます。
4. 既定は表示専用です。PC の「今回だけ入力を許可」または「次回からもこの iPad の入力を許可」を選ぶと、Windows のタッチとキー入力を使えます。端末の返却前には PC で「ペアリングを解除してキーを更新」を実行してください。
5. 切断は iPad の「••• → Disconnect」です。常駐を止めるときは Windows の通知領域で右クリックし、Start at sign-in のチェックを外して Quit Yoripane を選びます。

## PC だけで試す

Windows 11 x64、go.mod 指定の Go、H.264 エンコード対応の FFmpeg が必要です。管理者権限を使わず PowerShell で実行します。

```powershell
New-Item -ItemType Directory -Force scratch
go build -trimpath -o scratch/Yoripane.exe .
.\scratch\Yoripane.exe -demo
```

管理画面が開いたら、同じ PC の別のタブで [受信画面](http://127.0.0.1:48199/) を開き、8桁のコードを入力します。デモは合成映像のみで入力はできません。「•••」から切断し、PowerShell で Ctrl+C を押します。

## 拡張画面を使う

署名と配布元を確認した [Virtual Display Driver](https://github.com/VirtualDrivers/Virtual-Display-Driver) と、gfxcapture の hmonitor 指定に対応する FFmpeg が必要です。Windows のディスプレイ設定で仮想画面だけを切断しておきます。`-list` で `active=false MTT=true` を確認し、`-demo` を外して起動します。接続中だけ既存の仮想画面を拡張します。物理画面への自動切り替えはありません。

公開サイトを使わずに iPad から直接接続する場合は [LAN と証明書の設定](docs/lan.md) が必要です。初期設定は PC 内からだけ接続できます。管理画面の QR を読み取るか、受信画面でコードを入力してください。入力は PC 側で Allow input を押すまで無効です。許可すると Windows 全体の操作に影響し得ます。信頼できる端末だけで使用してください。

タッチは Windows のタッチイベントとして送信されます。対応アプリでは1本指でスクロール、2本指で拡大縮小ができます。古いアプリではクリックに変換されることがあります。マウス互換操作を使うときだけ、起動引数に `-mouse-touch` を追加します。操作確認には配信中に別の PowerShell 7 から `.\scripts\touch-panel.ps1` を実行します。

切断後に仮想画面が残る場合、Windows の設定で MTT 画面だけを切断してください。通信断の検出後は12秒間の再接続猶予があります。既定では Windows の作業領域を維持し、映像は幅1280ピクセルまで、上限60fps、目標5Mbps で配信します。文字の精細さを優先するなら `-max-width 0 -mbps 14`、ソフトウェアで動かすなら `-fps 30 -encoder libx264` を指定できます。

実装済みなのは既存画面の一時有効化、WebRTC 配信、Windows への直接タッチ入力、限定的なキー入力です。実機での検証範囲は[試験記録](docs/verification.md)を参照してください。Wi-Fi 接続した iPad 実機で、拡張画面のテストウィンドウとアニメーションの表示を確認しました。2本の指も Windows アプリが別々のタッチとして同時に受信しました。2360×1640・60fps は目標値です。ドライバーの自動導入、自動画質調整、解像度や DPI の自動変更、正式な配布パッケージは未対応です。

[英語版](README.md) · [設計](docs/design.md) · [MIT ライセンス](LICENSE)
