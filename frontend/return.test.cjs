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

function mount(t, overrides) {
  const dom = new JSDOM('<div id="root"></div>', {
    runScripts: "outside-only",
  });
  const w = dom.window;
  t.after(() => w.close());
  const api = {
    Check: async () => {},
    CheckWireGuard: async () => "",
    ...overrides,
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
  return { w, button, click, page: () => w.document.body.textContent };
}

function preview(files) {
  return { Entries: files.map((Name) => ({ Name, Size: 1 })), Skipped: 0 };
}

test("Dev on a legacy Host confirms only selected files and can only finish", async (t) => {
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
  const { w, button, click, page } = mount(t, {
    Status: async () => ({ Role: "Dev", Phase: "work", Count: 1, Size: 1 }),
    Preview: async () => preview(files),
    Action: async (kind, names) => calls.push([kind, Array.from(names)]),
  });
  await click("预览与回传");
  const all = await waitFor(() =>
    w.document.querySelector(".filter input[type=checkbox]"),
  );
  assert.match(page(), /当前共享端仅支持回传并结束/);
  assert.equal(button("回传并继续"), undefined);
  all.click();
  await waitFor(() => button("回传并结束")?.disabled);
  await click("刷新");
  await waitFor(() => !button("刷新").disabled);
  assert.ok(
    button("回传并结束").disabled,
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
  await waitFor(() => button("回传并结束"));
  assert.match(w.document.querySelector(".summary").textContent, /已选 7 \/ 9/);
  await click("回传并结束");
  await waitFor(() => button("确认"));
  assert.match(
    w.document.querySelector(".overlay p").textContent,
    /将发送 7 个文件并结束本次连接/,
  );
  await click("关闭");
  await waitFor(() => !button("确认"));
  assert.deepEqual(calls, []);
  await click("回传并结束");
  await click("确认");
  await waitFor(() => calls.length);
  assert.deepEqual(calls, [["return", wanted]]);
});

test("fast checkpoint saves dismiss the preview and preserve explicit selections", async (t) => {
  const calls = [];
  const state = {
    Role: "Dev",
    Phase: "work",
    CanContinue: true,
    Returns: 0,
    Path: "Work-1/project",
    Count: 2,
    Size: 2,
    Testing: true,
  };
  let files = ["task.md", "private.txt"];
  const { w, button, click, page } = mount(t, {
    Status: async () => ({ ...state }),
    Preview: async () => preview(files),
    Action: async (kind, names) => {
      calls.push([kind, Array.from(names)]);
      // Deliberately skip the sending phase to simulate a fast acknowledgement.
      state.Returns++;
      state.Changes = "changed task.md";
      if (kind === "return") state.Phase = "done";
    },
  });
  await click("预览与回传");
  await waitFor(() => button("回传并继续"));
  assert.ok(button("回传并继续").classList.contains("primary"));
  assert.ok(!button("回传并结束").classList.contains("primary"));
  assert.match(page(), /还可回传并继续 20 次/);
  const rows = w.document.querySelectorAll(".tree input");
  rows[1].click();
  await waitFor(() => page().includes("已选 1 / 2"));
  await click("回传并继续");
  await waitFor(() => button("确认"));
  assert.match(
    w.document.querySelector(".overlay p").textContent,
    /发送 1 个文件.*保持连接/,
  );
  await click("关闭");
  await waitFor(() => !button("确认"));
  assert.deepEqual(calls, []);
  await click("回传并继续");
  await click("确认");
  await waitFor(() => page().includes("共享端已保存第 1 次回传"));
  assert.ok(!button("回传并继续"));
  assert.match(page(), /Work-1\/project/);
  assert.match(page(), /还可回传并继续 19 次/);
  files.push("new.txt");
  await click("预览与回传");
  await waitFor(() => page().includes("已选 1 / 3"));
  await click("回传并继续");
  await click("确认");
  await waitFor(() => page().includes("共享端已保存第 2 次回传"));
  await click("预览与回传");
  await click("回传并结束");
  await click("确认");
  await waitFor(() => page().includes("回传已完成"));
  assert.match(page(), /第 3 次回传/);
  assert.deepEqual(calls, [
    ["checkpoint", ["task.md"]],
    ["checkpoint", ["task.md"]],
    ["return", ["task.md"]],
  ]);
});

test("the last checkpoint leaves the final return available", async (t) => {
  const { button, click, page } = mount(t, {
    Status: async () => ({
      Role: "Dev",
      Phase: "work",
      CanContinue: false,
      Returns: 20,
      Count: 1,
      Size: 1,
    }),
    Preview: async () => preview(["task.md"]),
  });
  await click("预览与回传");
  await waitFor(() => button("回传并结束"));
  assert.equal(button("回传并继续"), undefined);
  assert.match(page(), /已完成 20 次中途回传/);
  assert.ok(button("回传并结束").classList.contains("primary"));
});

test("Host can inspect the latest review while remaining connected", async (t) => {
  let opened = false;
  const { button, click, page, w } = mount(t, {
    Status: async () => ({
      Role: "Host",
      Phase: "work",
      Path: "Review-2/project",
      Changes: "changed task.md",
      Count: 1,
      Size: 12,
      Returns: 2,
    }),
    Reveal: async () => {
      opened = true;
    },
  });
  await waitFor(() => button("打开目录"));
  assert.match(page(), /已收到第 2 次回传/);
  assert.match(page(), /Review-2\/project/);
  assert.match(
    w.document.querySelector("details pre").textContent,
    /changed task.md/,
  );
  assert.ok(button("断开连接"));
  assert.equal(button("新建协作"), undefined);
  await click("打开目录");
  await waitFor(() => opened);
});
