import { spawn } from "node:child_process";
import { once } from "node:events";
import { chromium } from "playwright-core";
import { strict as assert } from "node:assert";
import { mkdirSync } from "node:fs";
mkdirSync("scratch", { recursive: true });
const url = process.env.YORIPANE_SITE;
if (!url || !url.startsWith("https://"))
  throw Error("Set YORIPANE_SITE to your trusted origin");
const host = spawn(
  process.env.YORIPANE_HOST || "scratch/Yoripane.exe",
  [
    "-site",
    url,
    "-peer",
    process.env.YORIPANE_AUTO === "1" ? "auto" : "127.0.0.1",
    "-demo",
    "-no-open",
    "-encoder",
    "libx264",
    "-fps",
    "30",
    "-duration",
    "2m",
  ],
  { windowsHide: true, stdio: ["ignore", "pipe", "inherit"] },
);
let browser;
try {
  const [line] = await once(host.stdout, "data");
  const panel = line
    .toString()
    .match(/http:\/\/127\.0\.0\.1:\d+\/#[a-f0-9]+/)[0];
  browser = await chromium.launch({ channel: "chrome", headless: true });
  const admin = await browser.newPage(),
    client = await browser.newPage({
      viewport: { width: 1180, height: 820 },
      deviceScaleFactor: 1,
      hasTouch: true,
    });
  client.setDefaultTimeout(20000);
  client.on("pageerror", (e) => console.log(e.name));
  client.on("response", (r) => {
    if (r.status() >= 400) console.log("Receiver HTTP", r.status());
  });
  client.on("websocket", (socket) => {
    socket.on("framereceived", (d) => console.log("Signal", d.payload.length));
    socket.on("socketerror", () => console.log("socket error"));
  });
  await admin.goto(panel);
  await client.goto(url);
  await client.screenshot({ path: "scratch/home.png" });
  assert.equal(
    await client.evaluate(() => document.documentElement.dataset.hosted),
    "yes",
  );
  await client.evaluate(async () => {
    await navigator.serviceWorker.ready;
  });
  console.log("Worker installed");
  await admin.waitForFunction(
    () => document.querySelector("#phase").textContent === "待機中",
    null,
    { timeout: 15000 },
  );
  console.log("Host online");
  const secret = (await admin.locator("#digits").textContent()).replaceAll(
    "-",
    "",
  );
  assert.equal(secret.length, 26);
  await client.evaluate(
    async (src) => {
      const image = new Image();
      image.src = src;
      await image.decode();
      const c = document.createElement("canvas");
      c.width = c.height = 512;
      const context = c.getContext("2d");
      navigator.mediaDevices.getUserMedia = async () => {
        const stream = c.captureStream(10);
        setTimeout(() => context.drawImage(image, 0, 0, 512, 512), 250);
        return stream;
      };
    },
    await admin.locator("#qr").getAttribute("src"),
  );
  await client.locator("#scan").click();
  await client.waitForFunction(
    () => document.querySelector("#code").value.length === 26,
  );
  assert.ok(await client.locator("#scanner").isHidden());
  console.log("QR accepted");
  await client.locator("#remember").check();
  for (let i = 0; i < 2; i++) {
    if (i) {
      await client.reload();
      assert.ok(await client.locator("#code").isHidden());
    }
    await client.locator("#connect").click();
    await client.waitForFunction(
      () =>
        document.querySelector("#video").videoWidth > 0 &&
        !document.querySelector("#live").hidden,
    );
    console.log("Video", i + 1);
    await client.locator("#tools").click();
    await client.locator("#quality summary").click();
    if (!i) {
      await client.selectOption("#width", "960");
      await client.selectOption("#fps", "24");
      await client.locator("#rate").fill("4");
      await client.click("#apply");
    }
    await client.waitForFunction(
      () =>
        document.querySelector("#video").videoWidth === 960 &&
        document.querySelector("#current").textContent.includes("24 fps") &&
        document.querySelector("#current").textContent.includes("4 Mbps"),
    );
    await client.screenshot({ path: "scratch/quality.png" });
    console.log("Quality 960 / 24 / 4 OK");
    await client.locator("#leave").click();
    await admin.waitForFunction(
      () => document.querySelector("#phase").textContent === "待機中",
      null,
      { timeout: 8000 },
    );
    await client.waitForTimeout(1200);
  }
  await client.locator("#forget").click();
  assert.ok(await client.locator("#code").isVisible());
  admin.on("dialog", (d) => d.accept());
  await admin.locator("#revoke").click();
  await admin.waitForFunction(
    (old) =>
      document.querySelector("#digits").textContent.replaceAll("-", "") !== old,
    secret,
  );
  await client.context().setOffline(true);
  await client.reload();
  assert.ok(await client.locator("#code").isVisible());
  console.log(
    "PASS hosted pair, remember, reconnect, forget, revoke, offline shell",
  );
} finally {
  host.kill();
  await browser?.close();
}
