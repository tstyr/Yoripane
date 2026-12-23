const $ = (id) => document.getElementById(id);
const video = $("video"),
  code = $("code"),
  live = $("live");
import { cleanKey, exchange } from "/pair.js";
const hosted = document.documentElement.dataset.hosted === "yes";
const preset = location.hash.slice(1);
history.replaceState(null, "", "/");
const savedKey = "yoripane.paired.v1";
let paired = "",
  sessionSecret = "";
let cancelScan = () => {};
async function scanQR() {
  const btn = $("scan"),
    preview = $("scanner"),
    note = $("notice");
  if (!preview.hidden) {
    cancelScan();
    return;
  }
  let active = true,
    stream,
    tick;
  const expire = setTimeout(() => {
    cancelScan();
    note.textContent = "読み取りを終了しました。もう一度お試しください。";
  }, 60000);
  cancelScan = () => {
    active = false;
    clearTimeout(expire);
    clearTimeout(tick);
    stream?.getTracks().forEach((t) => t.stop());
    preview.srcObject = null;
    preview.hidden = true;
    btn.textContent = "QR コードを読み取る";
    note.textContent = "";
    cancelScan = () => {};
  };
  preview.hidden = false;
  btn.textContent = "読み取りを中止";
  note.textContent = "PC の管理画面に表示された QR コードを映してください。";
  try {
    stream = await navigator.mediaDevices.getUserMedia({
      video: { facingMode: { ideal: "environment" } },
      audio: false,
    });
    if (!active) {
      stream.getTracks().forEach((t) => t.stop());
      return;
    }
    preview.srcObject = stream;
    await preview.play();
    if (!window.jsQR)
      await new Promise((resolve, reject) => {
        const script = document.createElement("script");
        script.onload = resolve;
        script.onerror = reject;
        script.src = "/jsQR.js";
        document.head.append(script);
      });
    const canvas = document.createElement("canvas"),
      ctx = canvas.getContext("2d", { willReadFrequently: true });
    function read() {
      if (!active) return;
      if (preview.videoWidth && preview.videoHeight) {
        const scale = Math.min(
          1,
          800 / Math.max(preview.videoWidth, preview.videoHeight),
        );
        const w = (canvas.width = Math.round(preview.videoWidth * scale)),
          h = (canvas.height = Math.round(preview.videoHeight * scale));
        ctx.drawImage(preview, 0, 0, w, h);
        const result = window.jsQR(ctx.getImageData(0, 0, w, h).data, w, h, {
          inversionAttempts: "dontInvert",
        });
        if (result) {
          const prefix = location.origin + "/#";
          const key = cleanKey(result.data.slice(prefix.length));
          if (result.data.startsWith(prefix) && /^[A-Z2-7]{26}$/.test(key)) {
            code.value = key;
            cancelScan();
            note.textContent =
              "読み取りました。「ペアリングして接続」を押してください。";
            return;
          }
          note.textContent =
            "このサイト用の Yoripane の QR コードを映してください。";
        }
      }
      tick = setTimeout(read, 160);
    }
    read();
  } catch {
    if (active) {
      cancelScan();
      note.textContent = "カメラを利用できません。接続キーを入力してください。";
    }
  }
}
window.addEventListener("pagehide", () => cancelScan());
document.addEventListener("visibilitychange", () => {
  if (document.hidden) cancelScan();
});
function savePair(v) {
  try {
    if (v) localStorage.setItem(savedKey, v);
    else localStorage.removeItem(savedKey);
    return true;
  } catch {
    return false;
  }
}
function renderPair() {
  if (!hosted) return;
  const ready = !!paired;
  $("heading").textContent = ready ? "PC に接続" : "PC とペアリング";
  $("step").textContent = ready ? "Ready to connect" : "Set up Yoripane";
  $("help").textContent = ready
    ? "Windows の通知領域で Yoripane が待機中なら、そのまま接続できます。"
    : "PC の管理画面の QR コードを読み取るか、接続キーを入力してください。";
  code.hidden = ready;
  code.required = !ready;
  $("rememberRow").hidden = ready;
  $("scan").hidden = ready;
  $("scan").onclick = scanQR;
  $("forget").hidden = !ready;
  $("connect").textContent = ready ? "接続する →" : "ペアリングして接続 →";
}
if (hosted) {
  document.documentElement.lang = "ja";
  document.title = "Yoripane";
  document.body.classList.add("hosted");
  code.removeAttribute("pattern");
  code.setAttribute("inputmode", "text");
  code.autocomplete = "off";
  code.autocapitalize = "characters";
  code.spellcheck = false;
  code.maxLength = 40;
  code.placeholder = "XXXXX-XXXXX-XXXXX-XXXXX-XXXXXX";
  $("footerMode").textContent = "映像と操作は LAN 内で直接通信";
  $("install").hidden =
    matchMedia("(display-mode: standalone)").matches ||
    navigator.standalone === true;
  try {
    paired = localStorage.getItem(savedKey) || "";
  } catch {}
  if (preset) {
    code.value = cleanKey(preset);
    paired = "";
  }
  $("forget").onclick = () => {
    if (savePair("")) {
      paired = "";
      code.value = "";
      renderPair();
      $("notice").textContent = "このブラウザの接続キーを削除しました。";
    }
  };
  renderPair();
} else if (/^\d{8}$/.test(preset)) code.value = preset;
if ("serviceWorker" in navigator && isSecureContext)
  navigator.serviceWorker.register("/sw.js").catch(() => {});

let report = false;
const preference = "yoripane.video.v1";
let pendingVideo;
function setQuality(q) {
  for (const name of ["width", "fps"]) {
    const el = $(name);
    if (!Array.from(el.options).some((o) => Number(o.value) === q[name]))
      el.add(new Option(q[name] + (name === "fps" ? " fps" : " px"), q[name]));
    el.value = q[name];
  }
  $("rate").value = q.mbps;
  $("rateLabel").textContent = $("rate").value + " Mbps";
}
$("rate").oninput = () => {
  $("rateLabel").textContent = $("rate").value + " Mbps";
};
$("standard").onclick = () => setQuality({ width: 1280, fps: 60, mbps: 5 });
function applyQuality() {
  const q = {
    width: Number($("width").value),
    fps: Number($("fps").value),
    mbps: Number($("rate").value),
  };
  $("adjust").disabled = true;
  $("feedback").textContent = "映像を切り替えています…";
  send("video:" + JSON.stringify(q));
  clearTimeout(pendingVideo);
  pendingVideo = setTimeout(() => {
    $("adjust").disabled = false;
    $("feedback").textContent = "応答がありません。再度お試しください。";
  }, 35000);
}
$("apply").onclick = applyQuality;
function qualityResponse(data) {
  clearTimeout(pendingVideo);
  $("adjust").disabled = false;
  if (data === "rejected") {
    $("feedback").textContent = "少し待ってから再度お試しください。";
    return;
  }
  const q = JSON.parse(data);
  setQuality(q);
  $("current").textContent =
    q.W + " × " + q.H + "  ·  " + q.fps + " fps  ·  " + q.mbps + " Mbps";
  $("feedback").textContent = "配信幅を指定します。元の画面サイズが上限です。";
  const { width, fps, mbps } = q;
  try {
    if (q.status === "ready") {
      const saved = JSON.parse(localStorage.getItem(preference));
      if (
        saved &&
        [saved.width, saved.fps, saved.mbps].every(Number.isInteger) &&
        (saved.width !== width || saved.fps !== fps || saved.mbps !== mbps)
      ) {
        setQuality(saved);
        applyQuality();
      }
    } else if (q.status === "applied") {
      $("feedback").textContent = "適用しました。";
      localStorage.setItem(preference, JSON.stringify({ width, fps, mbps }));
      $("feedback").textContent = "適用しました。次回もこの設定を使います。";
    } else {
      $("feedback").textContent = "切り替えに失敗し、前の設定に戻しました。";
      localStorage.removeItem(preference);
    }
  } catch {}
}
if (hosted) {
  $("full").textContent = "全画面";
  $("keys").textContent = "キーボード";
  $("leave").textContent = "切断";
}

let pulse = 0,
  ack = 0,
  prior = null;
let pc,
  dc,
  ticket = "",
  timer,
  heartbeat,
  lastPong,
  deadline = 0;
function send(data) {
  if (dc?.readyState === "open" && dc.bufferedAmount < 65536)
    dc.send(typeof data === "string" ? data : JSON.stringify(data));
}
function cleanup() {
  clearTimeout(pendingVideo);
  $("adjust").disabled = true;
  $("feedback").textContent = "";
  $("current").textContent = "新しい Windows 版が必要です";
  release();
  clearTimeout(timer);
  clearInterval(heartbeat);
  const old = pc;
  pc = null;
  dc = null;
  old?.close();
  video.srcObject = null;
  $("typing").hidden = true;
}
function end(message = "") {
  ticket = "";
  deadline = 0;
  sessionSecret = "";
  cleanup();
  $("pair").hidden = false;
  live.hidden = true;
  $("more").hidden = true;
  $("tools").setAttribute("aria-expanded", "false");
  $("notice").textContent = message;
  $("scan").disabled = $("forget").disabled = $("connect").disabled = false;
  code.value = "";
  renderPair();
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
}
function retry() {
  cleanup();
  if (!deadline) deadline = Date.now() + 11500;
  if (!ticket || Date.now() > deadline)
    return end("Session ended. Use a new code from your PC.");
  live.hidden = true;
  $("pair").hidden = false;
  $("scan").disabled = $("forget").disabled = $("connect").disabled = true;
  $("notice").textContent = "Reconnecting…";
  timer = setTimeout(() => connect(ticket), 950);
}
async function connect(key) {
  if (!window.RTCPeerConnection || !window.isSecureContext) {
    end("Open this page in a secure browser context.");
    return;
  }
  $("scan").disabled = $("forget").disabled = $("connect").disabled = true;
  $("notice").textContent = ticket ? "Reconnecting…" : "Connecting…";
  const peer = (pc = new RTCPeerConnection({ iceServers: [] }));
  const channel = (dc = peer.createDataChannel("control-v1"));
  const check = () => {
    if (pc === peer) retry();
  };
  channel.onmessage = (e) => {
    if (pc !== peer) return;
    if (typeof e.data === "string" && e.data.startsWith("video:"))
      return qualityResponse(e.data.slice(6));
    if (e.data === "ack" && pulse) {
      ack = performance.now() - pulse;
      pulse = 0;
    }
    if (e.data === "pong") lastPong = Date.now();
  };
  channel.onclose = check;
  channel.onopen = () => {
    if (pc !== peer) return;
    lastPong = Date.now();
    if (hosted && !paired && $("remember").checked && sessionSecret) {
      if (savePair(sessionSecret)) paired = sessionSecret;
    }
    deadline = 0;
    heartbeat = setInterval(() => {
      if (Date.now() - lastPong > 8000) check();
      else send("ping");
    }, 2000);
    send("ping");
  };
  peer.onconnectionstatechange = () => {
    if (["failed", "disconnected"].includes(peer.connectionState)) check();
  };
  peer.ontrack = (e) => {
    if (pc === peer) {
      try {
        if ("jitterBufferTarget" in e.receiver)
          e.receiver.jitterBufferTarget = 0;
        if ("playoutDelayHint" in e.receiver) e.receiver.playoutDelayHint = 0;
      } catch {}
      prior = null;
      pulse = 0;
      video.srcObject = new MediaStream([e.track]);
      video.play().catch(() => {});
    }
  };
  video.onplaying = () => {
    if (pc !== peer) return;
    clearTimeout(timer);
    live.hidden = false;
    $("pair").hidden = true;
    $("notice").textContent = "";
    code.value = "";
    renderPair();
  };
  timer = setTimeout(check, 30000);
  try {
    const tr = peer.addTransceiver("video", { direction: "recvonly" });
    const caps = RTCRtpReceiver.getCapabilities?.("video")?.codecs.filter(
      (c) =>
        c.mimeType.toLowerCase() === "video/h264" &&
        c.sdpFmtpLine?.includes("packetization-mode=1"),
    );
    if (caps?.length && tr.setCodecPreferences) tr.setCodecPreferences(caps);
    await peer.setLocalDescription(await peer.createOffer());
    let answer;
    if (hosted) {
      answer = await exchange(sessionSecret, peer.localDescription, ticket);
      if (pc !== peer) return;
    } else {
      const r = await fetch("/v1/connect", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ key, offer: peer.localDescription }),
        signal: AbortSignal.timeout(9000),
      });
      if (pc !== peer) return;
      if (!r.ok) throw Error();
      answer = await r.json();
    }
    ticket = answer.ticket;
    report = answer.diagnostics === true;
    nativeTouch = answer.nativeTouch === true;
    await peer.setRemoteDescription(answer.answer);
  } catch {
    if (pc === peer) {
      if (ticket) retry();
      else
        end(
          hosted
            ? "接続できません。PC の待機状態と接続キー、ネットワークを確認してください。"
            : "Could not pair. Check the code and try again.",
        );
    }
  }
}
$("form").onsubmit = (e) => {
  e.preventDefault();
  cancelScan();
  sessionSecret = paired || cleanKey(code.value);
  connect(paired || code.value);
};
$("leave").onclick = () => {
  send("bye");
  setTimeout(() => end("Disconnected."), 150);
};
$("tools").onclick = () => {
  $("more").hidden = !$("more").hidden;
  $("tools").setAttribute("aria-expanded", String(!$("more").hidden));
};
$("full").onclick = async () => {
  try {
    if (document.fullscreenElement) await document.exitFullscreen();
    else if (live.requestFullscreen) await live.requestFullscreen();
    else if (live.webkitRequestFullscreen) live.webkitRequestFullscreen();
    else throw Error();
  } catch {
    $("full").textContent = "Use browser full screen";
  }
};
$("keys").onclick = () => {
  const box = $("typing");
  box.hidden = !box.hidden;
  if (!box.hidden) box.focus();
};
$("typing").oninput = (e) => {
  if (!e.isComposing) {
    send({ kind: "text", text: e.target.value });
    e.target.value = "";
  }
};
window.addEventListener("keydown", (e) => {
  if (
    live.hidden ||
    e.metaKey ||
    e.ctrlKey ||
    e.altKey ||
    e.isComposing ||
    e.target.closest?.("#more") ||
    e.target.tagName === "BUTTON"
  )
    return;
  if (
    [
      "Backspace",
      "Tab",
      "Escape",
      "Enter",
      "ArrowUp",
      "ArrowDown",
      "ArrowLeft",
      "ArrowRight",
    ].includes(e.key)
  ) {
    e.preventDefault();
    send({ kind: "key", text: e.key });
  } else if (e.key.length === 1 && e.target !== $("typing")) {
    e.preventDefault();
    send({ kind: "text", text: e.key });
  }
});
function point(e, clamp = false) {
  if (!video.videoWidth) return;
  const r = video.getBoundingClientRect();
  const scale = Math.min(
    r.width / video.videoWidth,
    r.height / video.videoHeight,
  );
  const w = video.videoWidth * scale,
    h = video.videoHeight * scale;
  let x = (e.clientX - r.left - (r.width - w) / 2) / w,
    y = (e.clientY - r.top - (r.height - h) / 2) / h;
  if (!clamp && (x < 0 || x > 1 || y < 0 || y > 1)) return;
  return { x: Math.min(1, Math.max(0, x)), y: Math.min(1, Math.max(0, y)) };
}
// Each contact is sent as [stable slot, normalized x, normalized y].
// Quantization bounds a ten-contact snapshot well below the 512 byte limit.
let nativeTouch = true;
const fingers = new Map();
function snapshot() {
  send({ kind: "touch", points: [...fingers.values()] });
}
function position(slot, p) {
  return [slot, Math.round(p.x * 65535), Math.round(p.y * 65535)];
}
function beginFinger(e, p) {
  if (fingers.size >= 10) return;
  const used = new Set([...fingers.values()].map((v) => v[0]));
  let slot = 0;
  while (used.has(slot)) slot++;
  fingers.set(e.pointerId, position(slot, p));
  snapshot();
}
function updateFinger(e, up) {
  const current = fingers.get(e.pointerId);
  if (!current) return;
  const p = point(e, true);
  if (!p) {
    release();
    return;
  }
  const next = position(current[0], p);
  if (current[1] !== next[1] || current[2] !== next[2]) {
    fingers.set(e.pointerId, next);
    snapshot();
  }
  if (up) {
    fingers.delete(e.pointerId);
    snapshot();
  }
}
// Windows requires continued updates during a stationary press.
setInterval(() => {
  if (fingers.size) snapshot();
}, 45);
video.addEventListener("lostpointercapture", (e) => {
  if (fingers.has(e.pointerId) || touches.has(e.pointerId)) release();
});
video.addEventListener("contextmenu", (e) => e.preventDefault());
document.addEventListener("visibilitychange", () => {
  if (document.hidden) release();
});
window.addEventListener("pagehide", release);
window.addEventListener("resize", release);

const touches = new Map();
let multi = false,
  lastY = 0,
  drag = false;
video.onpointerdown = (e) => {
  const p = point(e);
  if (!p || e.button !== 0) return;
  video.setPointerCapture(e.pointerId);
  if (nativeTouch && e.pointerType === "touch") {
    e.preventDefault();
    beginFinger(e, p);
    return;
  }
  touches.set(e.pointerId, p);
  if (touches.size > 1) {
    send({ kind: "release" });
    multi = true;
    lastY = e.clientY;
    return;
  }
  drag = false;
  if (e.pointerType !== "touch") {
    send({ kind: "down", ...p });
    drag = true;
  }
};
video.onpointermove = (e) => {
  if (nativeTouch && e.pointerType === "touch") {
    e.preventDefault();
    updateFinger(e, false);
    return;
  }
  const first = touches.get(e.pointerId);
  if (!first && e.pointerType !== "mouse") return;
  const p = point(e, !!first);
  if (!p) return;
  if (multi) {
    if (
      touches.size >= 2 &&
      e.pointerId === [...touches.keys()][1] &&
      Math.abs(e.clientY - lastY) > 18
    ) {
      send({ kind: "wheel", ...p, delta: lastY - e.clientY });
      lastY = e.clientY;
    }
    return;
  }
  if (first && !drag) {
    if (Math.hypot(first.x - p.x, first.y - p.y) < 0.005) return;
    send({ kind: "down", ...first });
    drag = true;
  }
  send({ kind: "move", ...p });
};
video.onpointerup = (e) => {
  if (nativeTouch && e.pointerType === "touch") {
    e.preventDefault();
    updateFinger(e, true);
    return;
  }
  const start = touches.get(e.pointerId);
  if (!start) return;
  if (!multi) {
    if (!drag) send({ kind: "down", ...start });
    send({ kind: "up", ...point(e, true) });
  }
  touches.delete(e.pointerId);
  if (!touches.size) multi = false;
};
video.onwheel = (e) => {
  e.preventDefault();
  const p = point(e);
  if (p) send({ kind: "wheel", ...p, delta: e.deltaY });
};
function release() {
  send({ kind: "release" });
  fingers.clear();
  touches.clear();
  multi = false;
}
video.onpointercancel = release;
window.onblur = release;
setInterval(async () => {
  if (!pc || live.hidden || (!report && $("more").hidden)) return;
  if (!pulse || performance.now() - pulse > 4000) {
    pulse = performance.now();
    send("pulse");
  }
  const source = pc;
  const stats = await source.getStats();
  if (source !== pc) return;
  let queue = "–",
    decode = "–";
  let fps = 0,
    rtt = "–",
    lost = 0;
  stats.forEach((s) => {
    if (s.type === "inbound-rtp" && s.kind === "video") {
      fps = s.framesPerSecond || 0;
      if (prior) {
        const n = s.framesDecoded - prior.framesDecoded;
        const elapsed = s.timestamp - prior.timestamp;
        if (elapsed > 0 && n >= 0) fps = Math.round((n * 1000) / elapsed);
        const count =
          s.jitterBufferEmittedCount - prior.jitterBufferEmittedCount;
        if (count > 0)
          queue = Math.round(
            (1000 * (s.jitterBufferDelay - prior.jitterBufferDelay)) / count,
          );
        if (n > 0 && s.totalDecodeTime != null)
          decode = Math.round(
            (1000 * (s.totalDecodeTime - prior.totalDecodeTime)) / n,
          );
      }
      prior = s;
      lost = s.packetsLost;
    }
    if (
      s.type === "candidate-pair" &&
      s.nominated &&
      s.currentRoundTripTime != null
    )
      rtt = Math.round(s.currentRoundTripTime * 1000);
  });
  if (report)
    send(
      [fps, queue, decode, Math.round(ack), lost].map((n) =>
        Number.isFinite(n) ? Math.round(n) : -1,
      ),
    );
  $("stats").textContent =
    fps +
    " fps · " +
    rtt +
    " ms RTT · " +
    lost +
    " lost\n" +
    queue +
    " ms buffer · " +
    decode +
    " ms decode\n" +
    Math.round(ack) +
    " ms control round trip";
}, 1000);
