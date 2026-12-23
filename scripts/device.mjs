// Real virtual display, capture, Windows touch and keyboard input together.
// It takes over the desktop, so run it only on a disposable PC such as CI.
import { spawn } from "node:child_process";
import { once } from "node:events";
import { chromium } from "playwright-core";
import { strict as assert } from "node:assert";
import { readFileSync, rmSync } from "node:fs";
const file = "scratch/device.json";
rmSync(file, { force: true });
const host = spawn(
  "scratch/Yoripane.exe",
  "-lan -no-open -port 48196 -encoder libx264 -fps 30".split(" "),
  { windowsHide: true, stdio: ["ignore", "pipe", "inherit"] },
);
let browser, panel;
try {
  let output = "";
  while (!output.includes("Receiver http"))
    output += (await once(host.stdout, "data"))[0];
  browser = await chromium.launch({ channel: "chrome", headless: true });
  const admin = await browser.newPage(),
    client = await browser.newPage({
      viewport: { width: 1180, height: 820 },
      hasTouch: true,
    });
  await admin.goto(output.match(/http:\/\/127\.0\.0\.1:\d+\/#[a-f0-9]+/)[0]);
  await admin.waitForFunction(
    () => document.querySelector("#digits").textContent.length === 9,
  );
  const code = (await admin.locator("#digits").textContent()).replace(" ", "");
  await client.goto(output.match(/Receiver (http:\S+)/)[1] + "/#" + code);
  await client.waitForFunction(
    () => !document.querySelector("#live").hidden,
    null,
    { timeout: 40000 },
  );
  console.log("PASS capture of the virtual display");
  panel = spawn("pwsh", ["-NoProfile", "-File", "scripts/device-panel.ps1"], {
    windowsHide: true,
    stdio: ["ignore", "inherit", "inherit"],
  });
  const read = () => {
    try {
      return JSON.parse(readFileSync(file, "utf8"));
    } catch {
      return null;
    }
  };
  async function until(what, ok) {
    let s;
    for (let i = 0; i < 100; i++) {
      s = read();
      if (s && ok(s)) return s;
      await client.waitForTimeout(100);
    }
    throw Error(what + ": " + JSON.stringify(s));
  }
  const home = (s) => s.x === 200 && s.y === 200;
  await until("panel", home);
  await client.waitForTimeout(1000);

  await client.touchscreen.tap(590, 410);
  await client.locator("#toast").waitFor();
  await client.waitForTimeout(400);
  assert.equal(read().clicks, 0, "input worked without permission");
  await admin.locator("#allow").click();
  await client.waitForFunction(() =>
    document.querySelector("#toast").textContent.includes("操作できる"),
  );
  await client.touchscreen.tap(590, 410);
  await until("tap", (s) => s.clicks === 1);
  await client.waitForTimeout(400);
  await until("pointer after tap", home);
  console.log("PASS permission, tap, pointer returned");

  const cdp = await client.context().newCDPSession(client);
  await client.locator("#keys").click();
  await cdp.send("Input.imeSetComposition", {
    text: "にほんご",
    selectionStart: 4,
    selectionEnd: 4,
  });
  await cdp.send("Input.insertText", { text: "日本語" });
  const long = "長い文章も途中で消えません。".repeat(4);
  await cdp.send("Input.insertText", { text: long });
  await until("Japanese", (s) => s.text === "日本語" + long);
  await client.screenshot({ path: "scratch/device.png" });
  await client.locator('[data-mod="c"]').click();
  await cdp.send("Input.insertText", { text: "a" });
  await cdp.send("Input.insertText", { text: "xyz" });
  await client.locator('[data-key="Backspace"]').click();
  await client.locator('[data-key="ArrowLeft"]').click();
  await cdp.send("Input.insertText", { text: "1" });
  const end = await until("shortcut and keys", (s) => s.text === "x1y");
  assert.ok(home(end), "typing moved the pointer");
  console.log("PASS Japanese typing, Ctrl+A, Backspace, arrow");
} catch (e) {
  await browser
    ?.contexts()[1]
    ?.pages()[0]
    ?.screenshot({ path: "scratch/device-failed.png" })
    .catch(() => {});
  throw e;
} finally {
  panel?.kill();
  await browser?.close();
  host.kill();
}
