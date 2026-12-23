import { spawn } from "node:child_process";
import { once } from "node:events";
import { chromium } from "playwright-core";
import { strict as assert } from "node:assert";
import { mkdirSync } from "node:fs";
mkdirSync("scratch", { recursive: true });
const real = process.argv.includes("--real");
const host = spawn(
  "scratch/Yoripane.exe",
  ["-no-open", "-port", "48197", ...(real ? [] : ["-demo"])],
  { windowsHide: true, stdio: ["ignore", "pipe", "inherit"] },
);
let browser;
try {
  const [line] = await once(host.stdout, "data");
  const url = line.toString().match(/http:\/\/127\.0\.0\.1:\d+\/#[a-f0-9]+/)[0];
  browser = await chromium.launch({ channel: "chrome", headless: true });
  const admin = await browser.newPage(),
    client = await browser.newPage({
      viewport: { width: 1180, height: 820 },
      deviceScaleFactor: 1,
    });
  client.setDefaultTimeout(27000);
  client.on("pageerror", (e) => console.log(e.message));
  client.on("console", (m) => {
    if (m.type() === "error") console.log(m.text().slice(0, 150));
  });
  await admin.goto(url);
  await admin.waitForFunction(
    () => document.querySelector("#digits").textContent.length === 9,
  );
  await client.addInitScript(() => {
    const RTC = window.RTCPeerConnection;
    window.RTCPeerConnection = class extends RTC {
      createDataChannel(...args) {
        const ch = super.createDataChannel(...args);
        window.testChannel = ch;
        return ch;
      }
    };
  });
  await client.goto("http://127.0.0.1:48197");
  await client.screenshot({ path: "scratch/receiver.png" });
  const pin = (await admin.locator("#digits").textContent()).replace(" ", "");
  await client.locator("#code").fill(pin);
  await client.locator("#connect").click();
  await client.waitForFunction(
    () =>
      document.querySelector("#video").videoWidth > 0 &&
      !document.querySelector("#live").hidden,
  );
  await client.waitForTimeout(4000);
  if (process.argv.includes("--crash")) {
    host.kill();
    await client.waitForTimeout(2600);
    console.log("Host killed for display recovery test");
    process.exitCode = 0;
  } else {
    const sample = () =>
      client.evaluate(() => {
        const v = document.querySelector("#video");
        return [
          v.videoWidth,
          v.videoHeight,
          v.getVideoPlaybackQuality().totalVideoFrames,
          performance.now(),
        ];
      });
    const a = await sample();
    await client.waitForTimeout(5000);
    const b = await sample();
    console.log({
      width: b[0],
      height: b[1],
      frames: b[2],
      fps: ((b[2] - a[2]) * 1000) / (b[3] - a[3]),
      mode: await admin.locator("#mode").textContent(),
    });
    assert.ok(b[2] > 0);
    if (!real) assert.ok(b[2] > a[2], "Test pattern playback stalled");
    assert.equal(await admin.locator("#phase").textContent(), "Live");
    if (!real) {
      assert.equal(await admin.locator("#allow").isVisible(), false);
      await client.evaluate(() => window.testChannel.close());
    }
    if (!real) {
      await client.waitForFunction(
        () => document.querySelector("#live").hidden,
      );
      await client.waitForFunction(
        () => !document.querySelector("#live").hidden,
      );
      console.log("PASS reconnect");
    }
    await client.locator("#tools").click();
    await client.locator("#leave").click();
    await admin.waitForFunction(
      () => document.querySelector("#phase").textContent === "Ready",
      null,
      { timeout: 8000 },
    );
    assert.notEqual(
      (await admin.locator("#digits").textContent()).replace(" ", ""),
      pin,
    );
    console.log("PASS pairing, playback, release, PIN rotation");
  }
} finally {
  await browser?.close();
  host.kill();
}
