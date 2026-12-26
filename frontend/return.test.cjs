const { test } = require("node:test");
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const { setTimeout: delay } = require("node:timers/promises");
const { JSDOM } = require("jsdom");

async function waitFor(read) {
  for (let i = 0; i < 200; i++) {
    const result = read();
    if (result) return result;
    await delay(10);
  }
  assert.fail("UI timeout: " + read);
}

test("Dev confirms only the selected preview files using the return command", async (t) => {
  const dom = new JSDOM('<div id="root"></div>', {
    runScripts: "outside-only",
  });
  const w = dom.window;
  t.after(() => w.close());
  const calls = [];
  const wanted = [
    "a.md",
    "b.md",
    "c.md",
    "d.md",
    "e.md",
    "f.md",
    "tests/Case.java",
  ];
  let files = ["unselected.txt", "removed.md", ...wanted];
  const api = {
    Check: async () => {},
    CheckWireGuard: async () => "",
    Status: async () => ({ Role: "Dev", Phase: "work", Count: 1, Size: 1 }),
    Preview: async () => ({
      Entries: files.map((Name) => ({ Name, Size: 1 })),
      Skipped: 0,
    }),
    Action: async (kind, names) => calls.push([kind, Array.from(names)]),
  };
  w.go = { main: { App: api } };
  w.HTMLElement.prototype.scrollTo = () => {};
  const button = (name) =>
    [...w.document.querySelectorAll("button")].find(
      (b) => b.textContent === name,
    );
  const click = async (name) => {
    const b = await waitFor(() => {
      const candidate = button(name);
      return candidate && !candidate.disabled && candidate;
    });
    b.click();
  };
  w.eval(readFileSync(join(__dirname, "dist/app.js"), "utf8"));
  await click("预览与回传");
  const all = await waitFor(() =>
    w.document.querySelector(".filter input[type=checkbox]"),
  );
  all.click();
  await waitFor(() => button("回传副本")?.disabled);
  await click("刷新");
  await waitFor(() => !button("刷新").disabled);
  assert.ok(
    button("回传副本").disabled,
    "refresh must preserve an empty selection",
  );
  const rows = w.document.querySelectorAll(".tree label");
  for (const row of rows) {
    if (row.querySelector("span").title !== "unselected.txt") {
      row.querySelector("input").click();
      await delay(0);
    }
  }
  files = ["unselected.txt", "new.txt", ...wanted];
  await click("刷新");
  await waitFor(() => w.document.querySelector('span[title="new.txt"]'));
  assert.match(w.document.querySelector(".summary").textContent, /已选 7 \/ 9/);
  await click("返回");
  await click("预览与回传");
  await waitFor(() => button("回传副本"));
  assert.match(w.document.querySelector(".summary").textContent, /已选 7 \/ 9/);
  await click("回传副本");
  await waitFor(() => button("确认"));
  assert.match(
    w.document.querySelector(".overlay p").textContent,
    /将发送 7 个文件/,
  );
  await click("关闭");
  await waitFor(() => !button("确认"));
  assert.deepEqual(calls, []);
  await click("回传副本");
  await click("确认");
  await waitFor(() => calls.length);
  assert.deepEqual(calls, [["return", wanted]]);
});
