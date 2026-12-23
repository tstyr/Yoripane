const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
export function cleanKey(value) {
  return value.toUpperCase().replace(/[\s-]/g, "");
}
function bytes(value) {
  const s = cleanKey(value);
  if (!/^[A-Z2-7]{26}$/.test(s)) throw Error("Invalid pairing key");
  let b = 0,
    n = 0,
    out = [];
  for (const c of s) {
    b = (b << 5) | alphabet.indexOf(c);
    n += 5;
    if (n >= 8) {
      n -= 8;
      out.push((b >> n) & 255);
    }
  }
  if (b & 3) throw Error("Invalid pairing key");
  return new Uint8Array(out);
}
const utf = new TextEncoder();
const encode = (b) =>
  btoa(String.fromCharCode(...b))
    .replaceAll("+", "-")
    .replaceAll("/", "_")
    .replaceAll("=", "");
const decode = (s) =>
  Uint8Array.from(atob(s.replaceAll("-", "+").replaceAll("_", "/")), (c) =>
    c.charCodeAt(0),
  );

// Nothing from the URL fragment or storage goes into a request URL.
export async function exchange(secret, offer, ticket) {
  const raw = bytes(secret);
  const digest = await crypto.subtle.digest("SHA-256", raw);
  const room = Array.from(new Uint8Array(digest), (v) =>
    v.toString(16).padStart(2, "0"),
  ).join("");
  const key = await crypto.subtle.importKey("raw", raw, "AES-GCM", false, [
    "encrypt",
    "decrypt",
  ]);
  return new Promise((resolve, reject) => {
    const ws = new WebSocket("wss://" + location.host + "/ws/" + room + "/pad");
    let challenge = "",
      done = false;
    const timeout = setTimeout(() => finish(null), 12500);
    function finish(answer) {
      if (done) return;
      done = true;
      clearTimeout(timeout);
      ws.close();
      if (answer) resolve(answer);
      else reject(Error("PC unavailable"));
    }
    ws.onerror = ws.onclose = () => finish(null);
    ws.onopen = () => ws.send("?");
    ws.onmessage = async ({ data }) => {
      try {
        if (typeof data !== "string" || data.length > 48000) throw Error();
        if (!challenge) {
          if (!/^[a-f0-9]{64}$/.test(data)) throw Error();
          challenge = data;
          const iv = crypto.getRandomValues(new Uint8Array(12));
          const packet = await crypto.subtle.encrypt(
            {
              name: "AES-GCM",
              iv,
              additionalData: utf.encode("offer/" + challenge),
            },
            key,
            utf.encode(JSON.stringify({ offer, ticket })),
          );
          ws.send(encode(new Uint8Array([...iv, ...new Uint8Array(packet)])));
        } else {
          const packet = decode(data);
          const plain = await crypto.subtle.decrypt(
            {
              name: "AES-GCM",
              iv: packet.slice(0, 12),
              additionalData: utf.encode("answer/" + challenge),
            },
            key,
            packet.slice(12),
          );
          finish(JSON.parse(new TextDecoder().decode(plain)));
        }
      } catch {
        finish(null);
      }
    };
  });
}
