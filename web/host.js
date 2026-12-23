const $ = (id) => document.getElementById(id);
const secret = location.hash.slice(1) || sessionStorage.admin;
history.replaceState(null, "", "/");
if (secret) sessionStorage.admin = secret;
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
          "iPad の Safari で下記 URL を開き、ホーム画面に追加します。追加したアプリでこの QR を読み取ってください。";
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
    $("problem").textContent =
      "Host unavailable. Reopen the console from the PC.";
  } finally {
    busy = false;
  }
}
$("trust").onclick = () => {
  if ($("trust").dataset.saved === "true") update("clear-input");
  else if (
    confirm(
      "このキーと指定 IP を使う端末に、今後も Windows のタッチとキーボード操作を許可します。共用端末には許可しないでください。続行しますか？",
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
