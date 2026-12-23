const $ = (id) => document.getElementById(id);
const secret = location.hash.slice(1) || sessionStorage.admin;
history.replaceState(null, "", "/");
if (secret) sessionStorage.admin = secret;
let offlineSince = 0;
let last,
  busy = false;
async function update(op = "status") {
  if (busy && op === "status") return;
  busy = true;
  try {
    const r = await fetch("/v1/" + op, {
      method: "POST",
      headers: { "X-Admin": secret },
    });
    if (!r.ok) throw Error();
    const s = await r.json(),
      ready = !!s.Code,
      live = s.Phase === "Live";
    $("phase").textContent = s.Phase;
    $("title").textContent = ready
      ? "Pair a display"
      : live
        ? "Connected"
        : s.Phase;
    $("hint").textContent = ready
      ? "Scan with your tablet, or open this address and enter the pairing code."
      : s.Input
        ? s.MouseTouch
          ? "Mouse emulation enabled."
          : "Windows touch enabled. Use one or more fingers."
        : "View only. You can end the session here.";
    $("details").hidden = $("qr").hidden = !ready;
    $("controls").hidden = !live || s.Demo;
    $("device").hidden = ready;
    $("device").textContent = s.Peer;
    $("allow").textContent = s.Input ? "Disable input" : "Allow input";
    $("stop").textContent = ready ? "New code" : "Disconnect";
    $("digits").textContent = s.Remote
      ? s.Code.replace(/^(.{5})(.{5})(.{5})(.{5})(.{6})$/, "$1-$2-$3-$4-$5")
      : s.Code.slice(0, 4) + " " + s.Code.slice(4);
    $("url").textContent = s.URL;
    if (ready && $("qr").src !== s.QR) $("qr").src = s.QR;
    if (!ready) $("qr").removeAttribute("src");
    $("mode").textContent = ready
      ? "Code refreshes every 5 minutes"
      : s.Size + " · " + s.Encoder;
    $("source").textContent =
      (s.Demo ? "Test pattern" : "Virtual display") +
      " · " +
      s.FPS +
      " fps target · " +
      s.Mbps +
      " Mbps";
    $("problem").textContent = s.Problem;
    for (const id of ["guide", "trouble", "warning"])
      $(id).hidden = !s.LAN || !ready;
    if (s.LAN) {
      $("network").textContent = "同じ Wi-Fi の中だけで通信します";
      $("source").textContent = s.Demo ? "テスト映像" : "";
      $("allow").textContent = s.Input ? "入力を停止" : "入力を許可";
      $("stop").textContent = ready ? "番号を作り直す" : "切断";
      $("stop").hidden = !ready && s.Phase === "Ready";
      $("phase").textContent = live
        ? "接続中"
        : ready
          ? "待機中"
          : s.Phase === "Ready"
            ? "ネットワーク未接続"
            : "接続しています";
      $("title").textContent = live
        ? "iPad に表示しています"
        : ready
          ? "iPad とつなぐ"
          : s.Phase === "Ready"
            ? "Wi-Fi を確認してください"
            : "接続しています…";
      $("hint").textContent = !live
        ? ""
        : s.Input
          ? "iPad のタッチとキーボードで操作できます。"
          : "いまは表示だけです。iPad から操作するには、下のボタンを押してください。";
      $("device").textContent = live ? "接続先 " + s.Peer : "";
      $("mode").textContent = ready
        ? "番号は 5 分ごとに変わります"
        : live
          ? s.Size
          : "";
    }
    if (s.Remote && ready && !s.Online) {
      if (!offlineSince) offlineSince = Date.now();
      if (Date.now() - offlineSince > 9000)
        $("problem").textContent =
          "受信サイトに接続できません。インターネットと設定した URL を確認してください。URL の変更はセットアップを再実行してください。";
    } else offlineSince = 0;
    if (s.Remote) {
      document.body.classList.add("relay");
      $("network").textContent = "接続にはインターネットが必要です";
      $("revoke").hidden = false;
      $("revoke").textContent = "ペアリングを解除してキーを更新";
      $("trust").hidden = s.Demo || (!live && !s.RememberInput);
      $("trust").dataset.saved = String(s.RememberInput);
      $("trust").textContent = s.RememberInput
        ? "入力の自動許可を解除"
        : "次回からもこの iPad の入力を許可";
      $("allow").textContent = s.Input
        ? "今回は入力を停止"
        : "今回だけ入力を許可";
      $("stop").textContent = "切断";
      if (live) {
        $("title").textContent = "接続中";
        $("hint").textContent = s.Input
          ? "Windows への入力を許可しています。"
          : "表示専用です。タッチ操作は下で許可できます。";
      }
      $("stop").hidden = ready;
      if (ready) {
        $("phase").textContent = s.Online ? "待機中" : "接続サービスに接続中…";
        $("title").textContent = "iPad と接続";
        $("hint").textContent =
          "同じ Wi-Fi に接続した iPad のカメラで QR を読み取り、「ペアリングして接続」を押してください。";
        $("mode").textContent = "QR と接続キーは共有しないでください。";
        $("revoke").textContent = "ペアリングを解除してキーを更新";
      }
    }
    const now = performance.now();
    let metrics = "";
    if (last && live && s.Frames >= last.Frames) {
      const elapsed = (now - last.now) / 1000;
      metrics =
        ((s.Frames - last.Frames) / elapsed).toFixed(1) +
        " fps sent · " +
        (((s.Bytes - last.Bytes) * 8e-6) / elapsed).toFixed(1) +
        " Mbps";
    }
    $("metrics").textContent = metrics;
    last = { ...s, now };
  } catch {
    $("details").hidden =
      $("qr").hidden =
      $("controls").hidden =
      $("trust").hidden =
        true;
    $("qr").removeAttribute("src");
    $("digits").textContent = "";
    $("problem").textContent = "PC で Yoripane を開き直してください。";
  } finally {
    busy = false;
  }
}
$("trust").onclick = () => {
  if ($("trust").dataset.saved === "true") update("clear-input");
  else if (
    confirm(
      "このキーを持つ接続可能な端末に、今後も Windows のタッチとキーボード操作を許可します。共用端末には許可しないでください。続行しますか？",
    )
  )
    update("trust-input");
};
$("revoke").onclick = () => {
  if (confirm("保存済みのキーを無効にし、現在の接続を終了しますか？"))
    update("forget");
};
$("stop").onclick = () => update("stop");
$("allow").onclick = () => update("toggle");
update();
setInterval(() => update(), 1000);
