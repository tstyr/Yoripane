// Easy LAN mode and on-screen typing, checked in installed Chrome with the
// synthetic picture. It opens the page over plain HTTP on the PC's LAN address.
import { spawn } from "node:child_process";
import { once } from "node:events";
import { chromium } from "playwright-core";
import { strict as assert } from "node:assert";
import { mkdirSync } from "node:fs";
mkdirSync("scratch", { recursive: true });
const host = spawn(
  "scratch/Yoripane.exe",
  ["-lan", "-demo", "-no-open", "-port", "48196", "-encoder", "libx264"],
  { windowsHide: true, stdio: ["ignore", "pipe", "inherit"] },
);
let browser;
try {
  let output = "";
  while (!output.includes("Receiver http"))
    output += (await once(host.stdout, "data"))[0];
  const panel = output.match(/http:\/\/127\.0\.0\.1:\d+\/#[a-f0-9]+/)[0];
  const receiver = output.match(/Receiver (http:\/\/[\d.]+:48196)/)[1];
  browser = await chromium.launch({ channel: "chrome", headless: true });
  const admin = await browser.newPage(),
    client = await browser.newPage({
      viewport: { width: 1180, height: 820 },
      deviceScaleFactor: 1,
      hasTouch: true,
    });
  const errors = [];
  client.on("pageerror", (e) => errors.push(e.message));
  admin.on("pageerror", (e) => errors.push(e.message));
  client.setDefaultTimeout(20000);
  await client.addInitScript(() => {
    window.sent = [];
    const create = RTCPeerConnection.prototype.createDataChannel;
    RTCPeerConnection.prototype.createDataChannel = function (...args) {
      const ch = create.apply(this, args),
        send = ch.send.bind(ch);
      ch.send = (d) => {
        if (d[0] === "{") window.sent.push(JSON.parse(d));
        send(d);
      };
      return (window.testChannel = ch);
    };
  });
  await admin.goto(panel);
  await admin.waitForFunction(
    () => document.querySelector("#digits").textContent.length === 9,
  );
  assert.equal(await admin.locator("#url").textContent(), receiver);
  assert.ok(await admin.locator("#guide").isVisible());
  await admin.screenshot({ path: "scratch/lan-host.png" });
  const code = (await admin.locator("#digits").textContent()).replace(" ", "");

  // The QR link connects by itself, although this is not a secure context.
  await client.goto(receiver + "/#" + code);
  assert.equal(await client.evaluate(() => isSecureContext), false);
  await client.waitForFunction(
    () => !document.querySelector("#live").hidden && window.testChannel,
  );
  console.log("PASS easy LAN pairing over HTTP");
  const cdp = await client.context().newCDPSession(client);
  const taken = async () => {
    await client.waitForTimeout(80);
    return client.evaluate(() =>
      window.sent.splice(0).filter((m) => m.kind !== "release"),
    );
  };
  const text = (t) => ({ kind: "text", text: t }),
    key = (t, mods) => ({ kind: "key", text: t, ...(mods ? { mods } : {}) });
  await client.locator("#keys").click();
  assert.equal(
    await client.evaluate(() => document.activeElement.id),
    "typing",
  );
  await taken();

  // Japanese conversion: nothing leaves before it is confirmed, then once.
  for (const t of ["に", "にほ", "日本語"])
    await cdp.send("Input.imeSetComposition", {
      text: t,
      selectionStart: t.length,
      selectionEnd: t.length,
    });
  assert.deepEqual(await taken(), []);
  await cdp.send("Input.insertText", { text: "日本語" });
  assert.deepEqual(await taken(), [text("日本語")]);

  await cdp.send("Input.insertText", { text: "a" });
  assert.deepEqual(await taken(), [text("a")]);
  // Android keyboards delete without a usable keydown event.
  await client.evaluate(() => document.execCommand("delete"));
  await client.evaluate(() => document.execCommand("delete"));
  assert.deepEqual(await taken(), [key("Backspace"), key("Backspace")]);
  await client.keyboard.press("Backspace");
  await client.keyboard.press("Enter");
  assert.deepEqual(await taken(), [key("Backspace"), key("Enter")]);

  const long = "長い日本語の文章です😀".repeat(12);
  await cdp.send("Input.insertText", { text: long });
  const parts = await taken();
  assert.equal(parts.map((p) => p.text).join(""), long);
  assert.ok(parts.every((p) => Buffer.byteLength(p.text) <= 64));
  await client.evaluate(() => {
    const data = new DataTransfer();
    data.setData("text/plain", "1\r\n2");
    document
      .querySelector("#typing")
      .dispatchEvent(new ClipboardEvent("paste", { clipboardData: data }));
  });
  assert.deepEqual(await taken(), [text("1"), key("Enter"), text("2")]);

  await client.locator('[data-mod="c"]').click();
  await cdp.send("Input.insertText", { text: "z" });
  await cdp.send("Input.insertText", { text: "z" });
  await client.locator('[data-mod="s"]').click();
  await client.locator('[data-key="ArrowLeft"]').click();
  await client.keyboard.press("Control+a");
  assert.deepEqual(await taken(), [
    key("z", "c"),
    text("z"),
    key("ArrowLeft", "s"),
    key("a", "c"),
  ]);
  assert.equal(
    await client.evaluate(() => document.activeElement.id),
    "typing",
    "toolbar took the focus",
  );
  console.log("PASS conversion, Backspace, long text, paste, modifiers");

  // Tap low on the picture, then pretend the on-screen keyboard opens.
  await client.touchscreen.tap(500, 700);
  const tap = await taken();
  assert.ok(tap.length >= 2 && tap.every((m) => m.kind === "touch"));
  assert.equal(
    await client.evaluate(() => document.activeElement.id),
    "typing",
    "tap closed the keyboard",
  );
  const place = await client.evaluate(() => {
    Object.defineProperty(visualViewport, "height", {
      value: 420,
      configurable: true,
    });
    visualViewport.dispatchEvent(new Event("resize"));
    const bar = document.querySelector("#keyboard").getBoundingClientRect();
    const v = document.querySelector("#video").getBoundingClientRect();
    return { top: bar.top, bottom: bar.bottom, tapped: 700 + v.top };
  });
  assert.ok(place.bottom <= 421 && place.top > 0, "bar is covered");
  assert.ok(place.tapped > 0 && place.tapped < place.top, "tap is covered");
  await client.screenshot({ path: "scratch/keyboard.png" });
  await client.locator("#hideKeys").click();
  assert.equal(
    await client.evaluate(
      () => document.querySelector("#video").style.transform,
    ),
    "",
  );

  // A pen must not drive the PC's only mouse pointer.
  await taken();
  const pen = { x: 400, y: 400, button: "left", pointerType: "pen" };
  await cdp.send("Input.dispatchMouseEvent", {
    type: "mousePressed",
    buttons: 1,
    clickCount: 1,
    ...pen,
  });
  await cdp.send("Input.dispatchMouseEvent", {
    type: "mouseReleased",
    clickCount: 1,
    ...pen,
  });
  const drawn = await taken();
  assert.ok(drawn.length >= 2 && drawn.every((m) => m.kind === "touch"));
  console.log("PASS keyboard placement, focus, pen contact");

  await client.locator("#tools").click();
  await client.screenshot({ path: "scratch/menu.png" });
  await client.locator("#leave").click();
  await admin.waitForFunction(
    () => document.querySelector("#phase").textContent === "待機中",
    null,
    { timeout: 8000 },
  );
  assert.deepEqual(errors, []);
  console.log("PASS disconnect");
} finally {
  await browser?.close();
  host.kill();
}
