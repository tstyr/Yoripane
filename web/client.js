const $ = (id) => document.getElementById(id);
const video = $("video"),
  code = $("code"),
  live = $("live");
import { cleanKey, exchange } from "/pair.js";
const hosted = document.documentElement.dataset.hosted === "yes";
const lan = document.documentElement.dataset.lan === "yes";
const ja = hosted || lan;
const say = (en, jp) => (ja ? jp : en);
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
if (lan) {
  $("step").textContent = "Yoripane";
  $("heading").textContent = "PC の画面を広げる";
  $("help").textContent =
    "PC の画面に表示された 8 桁の番号を入力してください。";
  $("connect").textContent = "接続する →";
  $("footerMode").textContent = "同じ Wi-Fi 内で直接通信";
  document.body.classList.add("hosted", "lan");
}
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
if (ja) {
  $("full").textContent = "全画面";
  $("leave").textContent = "切断";
  for (const [id, label] of [
    ["keys", "キーボード"],
    ["tools", "メニュー"],
    ["pan", "表示位置を変える"],
    ["hideKeys", "キーボードを閉じる"],
    ["typing", "PC に入力"],
  ])
    $(id).setAttribute("aria-label", label);
}

// The host reports whether it accepts input, so a tap never fails silently.
let inputState = "",
  problem = "",
  toastTimer;
function toast(text, ms = 5000) {
  clearTimeout(toastTimer);
  $("toast").textContent = text;
  $("toast").hidden = !text;
  if (text) toastTimer = setTimeout(() => toast(""), ms);
}
function explainInput() {
  if (inputState === "off")
    toast(
      say(
        "View only. Choose Allow input on the PC.",
        "いまは表示だけです。操作するには PC の Yoripane の画面で「入力を許可」を押してください。",
      ),
    );
}
function inputResponse(state) {
  if (state === "elsewhere")
    return toast(
      say(
        "Tap the place to type on this screen first.",
        "先に、この画面の中で文字を入れたい場所をタップしてください。",
      ),
    );
  const before = inputState;
  inputState = state;
  if (state === "off") {
    release();
    outbox.length = 0;
    explainInput();
  } else if (before === "off")
    toast(say("Input enabled.", "操作できるようになりました。"), 2500);
}

// Keep the tablet awake while it is used as a screen. Needs HTTPS or localhost.
let wakeLock;
async function stayAwake() {
  if (live.hidden || document.hidden || !navigator.wakeLock) return;
  if (wakeLock && !wakeLock.released) return;
  try {
    wakeLock = await navigator.wakeLock.request("screen");
    if (live.hidden) await wakeLock.release();
  } catch {}
}
document.addEventListener("visibilitychange", stayAwake);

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
  outbox.length = 0;
  inputState = "";
  toast("");
  showKeyboard(false);
  wakeLock?.release().catch(() => {});
  wakeLock = null;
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
  if (problem) return end(problem);
  if (!deadline) deadline = Date.now() + 11500;
  if (!ticket || Date.now() > deadline)
    return end(
      say(
        "Session ended. Use a new code from your PC.",
        hosted
          ? "接続が終わりました。もう一度接続できます。"
          : "接続が終わりました。PC に表示された新しい QR を読み取ってください。",
      ),
    );
  live.hidden = true;
  $("pair").hidden = false;
  $("scan").disabled = $("forget").disabled = $("connect").disabled = true;
  $("notice").textContent = say("Reconnecting…", "再接続しています…");
  timer = setTimeout(() => connect(ticket), 950);
}
async function connect(key) {
  // WebRTC itself also works on the plain HTTP page of the easy LAN mode.
  if (!window.RTCPeerConnection || !(lan || window.isSecureContext)) {
    end(
      say(
        "Open this page in a secure browser context.",
        "このブラウザーでは使えません。Safari または Chrome で開いてください。",
      ),
    );
    return;
  }
  problem = "";
  $("scan").disabled = $("forget").disabled = $("connect").disabled = true;
  $("notice").textContent = ticket
    ? say("Reconnecting…", "再接続しています…")
    : say("Connecting…", "接続しています…");
  const peer = (pc = new RTCPeerConnection({ iceServers: [] }));
  const channel = (dc = peer.createDataChannel("control-v1"));
  const check = () => {
    if (pc === peer) retry();
  };
  channel.onmessage = (e) => {
    if (pc !== peer) return;
    if (typeof e.data === "string" && e.data.startsWith("video:"))
      return qualityResponse(e.data.slice(6));
    if (typeof e.data === "string" && e.data.startsWith("input:"))
      return inputResponse(e.data.slice(6));
    if (typeof e.data === "string" && e.data.startsWith("problem:")) {
      problem = e.data.slice(8);
      return;
    }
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
    stayAwake();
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
    nativeKeys = answer.nativeKeys === true;
    $("keyboard").classList.toggle("basic", !nativeKeys);
    await peer.setRemoteDescription(answer.answer);
  } catch {
    if (pc === peer) {
      if (ticket) retry();
      else
        end(
          hosted
            ? "接続できません。PC の待機状態と接続キー、ネットワークを確認してください。"
            : say(
                "Could not pair. Check the code and try again.",
                "接続できません。PC に表示された最新の QR を読み取るか、番号を確認してください。",
              ),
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
  setTimeout(() => end(say("Disconnected.", "切断しました。")), 150);
};
function toggleMenu(open) {
  $("more").hidden = !open;
  $("tools").setAttribute("aria-expanded", String(open));
}
$("tools").onclick = () => toggleMenu($("more").hidden);
$("full").onclick = async () => {
  try {
    if (document.fullscreenElement) await document.exitFullscreen();
    else if (live.requestFullscreen) await live.requestFullscreen();
    else if (live.webkitRequestFullscreen) live.webkitRequestFullscreen();
    else throw Error();
  } catch {
    toast(
      say(
        "Use browser full screen",
        "この端末では、共有メニューの「ホーム画面に追加」で全画面に近い表示になります。",
      ),
    );
  }
};
// Typing. The field always holds one invisible character, because on-screen
// keyboards report nothing when Backspace is pressed in an empty field.
let nativeKeys = false,
  composing = false,
  modifiers = "",
  pan = "auto",
  anchor = 0.5;
const typing = $("typing"),
  keyboard = $("keyboard"),
  blank = "\u200b",
  utf8 = new TextEncoder();

// Long text is queued in small pieces. Earlier hosts drop text above 64 bytes.
const outbox = [];
let pumping = false;
async function pump() {
  if (pumping) return;
  pumping = true;
  while (outbox.length) {
    if (dc?.bufferedAmount > 16384)
      await new Promise((resolve) => setTimeout(resolve, 40));
    else send(outbox.shift());
  }
  pumping = false;
}
function sendText(text) {
  let part = "",
    size = 0;
  const push = () => {
    if (part) outbox.push({ kind: "text", text: part });
    part = "";
    size = 0;
  };
  for (const c of text.replace(/\r\n?/g, "\n")) {
    if (c === "\n" || c === "\t") {
      push();
      outbox.push({ kind: "key", text: c === "\n" ? "Enter" : "Tab" });
      continue;
    }
    const n = utf8.encode(c).length;
    if (size + n > 60) push();
    part += c;
    size += n;
  }
  push();
  pump();
}
function setModifiers(next) {
  modifiers = next;
  for (const b of document.querySelectorAll("[data-mod]"))
    b.setAttribute("aria-pressed", String(next.includes(b.dataset.mod)));
}
function sendKey(name, mods = modifiers) {
  outbox.push(
    mods && nativeKeys
      ? { kind: "key", text: name, mods }
      : { kind: "key", text: name },
  );
  setModifiers("");
  pump();
}
function resetTyping() {
  typing.value = blank;
  typing.setSelectionRange(1, 1);
}
function flushTyping() {
  if (composing || typing.value === blank) return;
  const erased = !typing.value.includes(blank);
  const text = typing.value.replaceAll(blank, "");
  resetTyping();
  if (!text) {
    if (erased) sendKey("Backspace");
  } else if (modifiers && nativeKeys && /^[a-z0-9]$/i.test(text)) sendKey(text);
  else {
    setModifiers("");
    sendText(text);
  }
}
typing.addEventListener("compositionstart", () => (composing = true));
typing.addEventListener("compositionend", () => {
  composing = false;
  // Browsers disagree on whether the last input event comes before this one.
  setTimeout(flushTyping);
});
typing.addEventListener("input", (e) => {
  if (!e.isComposing) flushTyping();
});
typing.addEventListener("beforeinput", (e) => {
  if (e.inputType !== "insertLineBreak" || composing) return;
  e.preventDefault();
  flushTyping();
  sendKey("Enter");
});
// An input element would join the lines of a pasted text.
typing.addEventListener("paste", (e) => {
  const text = e.clipboardData?.getData("text/plain");
  if (!text) return;
  e.preventDefault();
  sendText(text);
});

function showKeyboard(open) {
  if (keyboard.hidden === !open) return;
  keyboard.hidden = !open;
  $("keys").setAttribute("aria-expanded", String(open));
  composing = false;
  setModifiers("");
  pan = "auto";
  if (open) {
    toggleMenu(false);
    resetTyping();
    layout();
    typing.focus({ preventScroll: true });
    explainInput();
  } else typing.blur();
  layout();
}
$("keys").onclick = () => showKeyboard(keyboard.hidden);
$("hideKeys").onclick = () => showKeyboard(false);

// The on-screen keyboard covers the page without resizing it on iPad. Put the
// bar right above it and slide the picture so the last tapped place is visible.
function layout() {
  if (keyboard.hidden) {
    video.style.transform = "";
    return;
  }
  const view = window.visualViewport;
  const top = view?.offsetTop ?? 0;
  const bottom = top + (view?.height ?? innerHeight) - keyboard.offsetHeight;
  keyboard.style.transform = "translateY(" + Math.round(bottom) + "px)";
  const { clientWidth: w, clientHeight: h } = live;
  const picture = video.videoWidth
    ? video.videoHeight * Math.min(w / video.videoWidth, h / video.videoHeight)
    : h;
  const start = (h - picture) / 2;
  const first = start - top,
    last = start + picture - bottom;
  let shift = 0;
  if (last > 0) {
    shift = start + anchor * picture - (top + bottom) / 2;
    if (pan === "top") shift = first;
    if (pan === "bottom") shift = last;
    shift = Math.min(last, Math.max(Math.min(first, 0), shift));
  }
  video.style.transform = "translateY(" + Math.round(-shift) + "px)";
}
$("pan").onclick = () => {
  pan = pan === "top" ? "bottom" : "top";
  layout();
};
window.visualViewport?.addEventListener("resize", layout);
window.visualViewport?.addEventListener("scroll", layout);
window.addEventListener("resize", layout);
video.addEventListener("resize", layout);
// Buttons and taps on the picture must not take the focus from the field,
// otherwise the on-screen keyboard closes.
keyboard.addEventListener("mousedown", (e) => {
  if (e.target !== typing) e.preventDefault();
});
video.addEventListener("touchstart", (e) => e.preventDefault(), {
  passive: false,
});
video.addEventListener("mousedown", (e) => {
  if (!keyboard.hidden) e.preventDefault();
});
$("extra").onclick = (e) => {
  const { key, mod } = e.target.closest("button")?.dataset ?? {};
  if (mod)
    setModifiers(
      modifiers.includes(mod) ? modifiers.replace(mod, "") : modifiers + mod,
    );
  if (key) {
    explainInput();
    flushTyping();
    sendKey(key);
  }
};
window.addEventListener("keydown", (e) => {
  if (
    live.hidden ||
    e.isComposing ||
    e.keyCode === 229 || // Safari reports the key that confirms a conversion.
    e.target.closest?.("#more") ||
    e.target.tagName === "BUTTON"
  )
    return;
  const altGraph = e.getModifierState?.("AltGraph");
  // On an iPad keyboard, Command is where Windows has Control.
  const mods = altGraph
    ? ""
    : (e.ctrlKey || e.metaKey ? "c" : "") + (e.altKey ? "a" : "");
  if (mods && !nativeKeys) return;
  const named =
    [
      "Backspace",
      "Tab",
      "Escape",
      "Enter",
      "ArrowUp",
      "ArrowDown",
      "ArrowLeft",
      "ArrowRight",
    ].includes(e.key) ||
    (nativeKeys &&
      ["Delete", "Home", "End", "PageUp", "PageDown"].includes(e.key));
  if (named) {
    e.preventDefault();
    flushTyping();
    sendKey(e.key, nativeKeys && e.shiftKey ? mods + "s" : mods || modifiers);
  } else if (mods && /^[a-z0-9]$/i.test(e.key)) {
    // Paste belongs to the tablet's clipboard while its field is in use.
    if (e.key.toLowerCase() === "v" && e.target === typing) return;
    e.preventDefault();
    sendKey(e.key, e.shiftKey ? mods + "s" : mods);
  } else if (!mods && e.key.length === 1 && e.target !== typing) {
    e.preventDefault();
    sendText(e.key);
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
// A pen draws like a finger. Only a real mouse should drive the PC pointer.
const isMouse = (e) => e.pointerType === "mouse";
let multi = false,
  lastY = 0,
  drag = false;
video.onpointerdown = (e) => {
  const p = point(e);
  if (!p || e.button !== 0) return;
  if (!$("more").hidden) toggleMenu(false);
  explainInput();
  anchor = p.y;
  video.setPointerCapture(e.pointerId);
  if (nativeTouch && !isMouse(e)) {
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
  if (isMouse(e)) {
    send({ kind: "down", ...p });
    drag = true;
  }
};
video.onpointermove = (e) => {
  if (nativeTouch && !isMouse(e)) {
    e.preventDefault();
    updateFinger(e, false);
    return;
  }
  const first = touches.get(e.pointerId);
  if (!first && !isMouse(e)) return;
  const touch = !isMouse(e);
  const p = point(e, !!first);
  if (!p) return;
  if (multi) {
    if (
      touches.size >= 2 &&
      e.pointerId === [...touches.keys()][1] &&
      Math.abs(e.clientY - lastY) > 18
    ) {
      send({ kind: "wheel", ...p, delta: lastY - e.clientY, touch });
      lastY = e.clientY;
    }
    return;
  }
  if (first && !drag) {
    if (Math.hypot(first.x - p.x, first.y - p.y) < 0.005) return;
    send({ kind: "down", ...first, touch });
    drag = true;
  }
  send({ kind: "move", ...p, touch });
};
video.onpointerup = (e) => {
  if (nativeTouch && !isMouse(e)) {
    e.preventDefault();
    updateFinger(e, true);
    return;
  }
  const start = touches.get(e.pointerId);
  if (!start) return;
  if (!multi) {
    const touch = !isMouse(e);
    if (!drag) send({ kind: "down", ...start, touch });
    send({ kind: "up", ...point(e, true), touch });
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

// Scanning the QR code already proves the intent, so skip one more tap.
if (lan && code.value) connect(code.value);
