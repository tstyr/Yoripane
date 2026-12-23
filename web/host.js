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
    $("digits").textContent = s.Code.slice(0, 4) + " " + s.Code.slice(4);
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
    $("problem").textContent =
      "Host unavailable. Reopen the console from the PC.";
  } finally {
    busy = false;
  }
}
$("stop").onclick = () => update("stop");
$("allow").onclick = () => update("toggle");
update();
setInterval(() => update(), 1000);
