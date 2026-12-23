const $ = (id) => document.getElementById(id);
const video = $("video"),
  code = $("code"),
  live = $("live");
const preset = location.hash.slice(1);
history.replaceState(null, "", "/");
if (/^\d{8}$/.test(preset)) code.value = preset;
let report = false;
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
  cleanup();
  $("pair").hidden = false;
  live.hidden = true;
  $("more").hidden = true;
  $("tools").setAttribute("aria-expanded", "false");
  $("notice").textContent = message;
  $("connect").disabled = false;
  code.value = "";
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
}
function retry() {
  cleanup();
  if (!deadline) deadline = Date.now() + 11500;
  if (!ticket || Date.now() > deadline)
    return end("Session ended. Use a new code from your PC.");
  live.hidden = true;
  $("pair").hidden = false;
  $("connect").disabled = true;
  $("notice").textContent = "Reconnecting…";
  timer = setTimeout(() => connect(ticket), 950);
}
async function connect(key) {
  if (!window.RTCPeerConnection || !window.isSecureContext) {
    end("Open this page in a secure browser context.");
    return;
  }
  $("connect").disabled = true;
  $("notice").textContent = ticket ? "Reconnecting…" : "Connecting…";
  const peer = (pc = new RTCPeerConnection({ iceServers: [] }));
  const channel = (dc = peer.createDataChannel("control-v1"));
  const check = () => {
    if (pc === peer) retry();
  };
  channel.onmessage = (e) => {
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
  };
  timer = setTimeout(check, 22000);
  try {
    const tr = peer.addTransceiver("video", { direction: "recvonly" });
    const caps = RTCRtpReceiver.getCapabilities?.("video")?.codecs.filter(
      (c) =>
        c.mimeType.toLowerCase() === "video/h264" &&
        c.sdpFmtpLine?.includes("packetization-mode=1"),
    );
    if (caps?.length && tr.setCodecPreferences) tr.setCodecPreferences(caps);
    await peer.setLocalDescription(await peer.createOffer());
    const r = await fetch("/v1/connect", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ key, offer: peer.localDescription }),
      signal: AbortSignal.timeout(9000),
    });
    if (pc !== peer) return;
    if (!r.ok) throw Error();
    const answer = await r.json();
    ticket = answer.ticket;
    report = answer.diagnostics === true;
    nativeTouch = answer.nativeTouch === true;
    await peer.setRemoteDescription(answer.answer);
  } catch {
    if (pc === peer) {
      if (ticket) retry();
      else end("Could not pair. Check the code and try again.");
    }
  }
}
$("form").onsubmit = (e) => {
  e.preventDefault();
  connect(code.value);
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
