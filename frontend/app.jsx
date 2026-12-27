import React, { useState as use, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  Laptop,
  ShieldCheck,
  FileCode2,
  ArrowRight,
  ArrowLeft,
  ArrowUpRight,
  Wifi,
  Check,
  RefreshCw,
  FolderOpen,
  Unplug,
  Link2,
  LoaderCircle,
  TriangleAlert,
  CircleHelp,
  Copy,
  Send,
  ClipboardPaste,
  Search,
  X,
  Monitor,
  LockKeyhole,
  FlaskConical,
  Download,
  Radio,
  Files,
  ChevronRight,
  PanelTop,
  Play,
  KeyRound,
} from "lucide-react";
import { Mark, Art, Orbit } from "./art";
import "./style.css";
const api = window.go.main.App;
const returnAction = "return";
const checkpointAction = "checkpoint";
const maxCheckpoints = 20;
const size = (n) =>
  n < 1024
    ? n + " B"
    : n < 1048576
      ? (n / 1024).toFixed(1) + " KB"
      : (n / 1048576).toFixed(1) + " MB";
const timeLeft = (at, t) => {
  let n = Math.max(0, at - t);
  return [Math.floor(n / 3600), Math.floor((n % 3600) / 60), n % 60]
    .map((x) => String(x).padStart(2, "0"))
    .join(":");
};
function Button({
  children,
  onClick,
  disabled,
  kind = "",
  icon: Icon,
  end = false,
}) {
  return (
    <button className={kind} disabled={disabled} onClick={onClick}>
      {Icon && !end && <Icon />}
      {children}
      {Icon && end && <Icon />}
    </button>
  );
}
function Note({ children, warn = false }) {
  return (
    <div className={"note " + (warn ? "warn" : "")}>
      {warn ? <TriangleAlert /> : <ShieldCheck />}
      <div>{children}</div>
    </div>
  );
}
function Title({ name, sub }) {
  return (
    <div className="heading">
      <h1>{name}</h1>
      <p>{sub}</p>
    </div>
  );
}
function Row({ icon: I, title, sub, children }) {
  return (
    <div className="row">
      <span className="ico">
        <I />
      </span>
      <div className="grow">
        <b>{title}</b>
        <p>{sub}</p>
      </div>
      {children}
    </div>
  );
}
function App() {
  const [s, S] = use({ Phase: "idle" }),
    [n, N] = use({}),
    [step, Step] = use(0),
    [mode, Mode] = use("wireguard"),
    [cfg, Cfg] = use({
      Tunnel: "ProjectLinkWG",
      Host: "10.203.87.1",
      Dev: "10.203.87.2",
    }),
    [wgIP, WgIP] = use(""),
    [wgError, WgError] = use(""),
    [diag, D] = use(""),
    [busy, B] = use(""),
    [err, E] = use(""),
    [tip, T] = use(""),
    [list, L] = use(null),
    [selection, F] = use(null),
    sel = selection ?? [],
    [find, Q] = use(""),
    [img, I] = use("pl-demo"),
    [test, P] = use(false),
    [inv, V] = use(""),
    [modal, M] = use(""),
    [now, Now] = use(0);
  const timer = useRef(),
    seq = useRef(0);
  const say = (t) => {
    T(t);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => T(""), 2200);
  };
  const sync = async () => {
    let id = ++seq.current;
    let v = await api.Status();
    if (id === seq.current) S(v);
    Now(Math.floor(Date.now() / 1000));
  };
  const run = async (name, f) => {
    if (busy) return;
    B(name);
    E("");
    try {
      await f();
      await sync();
    } catch (e) {
      E(String(e));
    } finally {
      B("");
    }
  };
  const local = mode === "local",
    wg = mode === "wireguard";
  const connection = { ...cfg, Mode: mode };
  const net = async (m = mode) => {
    if (m === "tailscale") N(await api.Network());
    if (m === "wireguard") {
      WgIP("");
      WgError("");
      try {
        WgIP(await api.CheckWireGuard({ ...cfg, Mode: m }));
      } catch (e) {
        WgError(String(e));
      }
    }
  };
  const deployment = () =>
    run("准备部署", async () => {
      const attached = await api.CopyDeployment(connection);
      say(
        attached
          ? "已复制 Host 部署信息，包含 Dev 公钥"
          : "已复制部署步骤，需另行提供 Dev 公钥",
      );
    });
  const check = async () => {
    D("");
    await api.Check();
    D("ok");
  };
  useEffect(() => {
    run("检测中", () => Promise.all([check(), net()]));
    let id = setInterval(() => sync().catch((e) => E(String(e))), 850);
    return () => clearInterval(id);
  }, []);
  const host = s.Role === "Host",
    stage = s.Phase,
    done = stage === "done",
    bad = stage === "failed",
    idle = stage === "idle",
    work = stage === "work",
    testing = stage === "testing",
    returns = s.Returns || 0,
    canContinue = s.CanContinue && returns < maxCheckpoints;
  const returnHint = canContinue
    ? `还可回传并继续 ${maxCheckpoints - returns} 次。选择「回传并结束」会断开连接。`
    : returns >= maxCheckpoints
      ? "已完成 20 次中途回传。还可回传一次，完成后连接将结束。"
      : "当前共享端仅支持回传并结束。双方升级到 v2.2.0 后可多次回传。";
  const steps = host
    ? ["连接准备", "选择文件", "安全配对", "接收成果"]
    : ["连接准备", "安全配对", "开发与测试", "确认回传"];
  const ix = idle
    ? step
    : done
      ? 3
      : bad
        ? step
        : work || testing || stage === "sending"
          ? host || list || stage === "sending"
            ? 3
            : 2
          : host
            ? 2
            : 1;
  useEffect(() => {
    if (err) document.querySelector("article")?.scrollTo(0, 0);
  }, [err]);
  const ready = diag && (wg ? wgIP : local || n.IP),
    nick = host ? "共享端" : "开发端";
  const copy = (k) =>
    run("复制", async () => {
      await api.Copy(k);
      say("已复制到剪贴板");
    });
  const reset = () =>
    run("断开", async () => {
      await api.Reset();
      Step(0);
      M("");
      P(false);
      V("");
      L(null);
      F(null);
      Q("");
      await net();
    });
  const showList = (l) => {
    if (l?.Entries) {
      L(l);
      // Only the first Dev preview in a session starts with all files selected.
      const names = l.Entries.map((x) => x.Name);
      const available = new Set(names);
      F((previous) =>
        host || previous === null
          ? names
          : previous.filter((name) => available.has(name)),
      );
      Q("");
    }
  };
  const pick = (demo) =>
    run("扫描项目", async () => {
      let data = await api.Pick(demo);
      showList(data);
      if (data.Entries) Step(1);
    });
  const link = (k) => api.Link(k);
  const send = (kind) =>
    run("提交", async () => {
      M("");
      await api.Action(kind, sel);
      // The backend consumes the preview immediately. A fast save may finish
      // between two polls, so never wait to observe "sending" to discard it.
      L(null);
    });
  const btn = (text, fn, Icon, kind = "", disabled = false, end = false) => (
    <Button
      kind={kind}
      icon={Icon}
      end={end}
      disabled={!!busy || disabled}
      onClick={fn}
    >
      {text}
    </Button>
  );
  const prev = (fn) => btn("返回", fn, ArrowLeft, "flat");
  function setup() {
    return (
      <>
        <div className="hero">
          <div>
            <span className="eyebrow">
              {host ? "HOST" : "DEV"} &nbsp; / &nbsp; 01
            </span>
            <h1>{host ? "共享一个项目" : "连接共享项目"}</h1>
            <p>
              {host
                ? "选择要分享的文件，收到修改后再决定是否合并。"
                : "接收独立副本，在本机开发，完成后回传修改。"}
            </p>
          </div>
          <Art />
        </div>
        <div className="modes">
          {[
            ["wireguard", ShieldCheck, "WireGuard", "自建加密隧道"],
            ["tailscale", Wifi, "Tailscale", "共享设备连接"],
            ["local", Laptop, "本机演练", "同机运行两端"],
          ].map(([v, Icon, t, p]) => (
            <button
              key={t}
              aria-pressed={v === mode}
              disabled={!!busy}
              className={"mode " + (v === mode ? "selected" : "")}
              onClick={() => {
                if (busy) return;
                Mode(v);
                run("检测中", () => net(v));
                E("");
              }}
            >
              <Icon />
              <div>
                <b>{t}</b>
                <p>{p}</p>
              </div>
              <span className="radio">{v === mode && <Check />}</span>
            </button>
          ))}
        </div>
        <div className="line">
          <h3>环境检查</h3>
          {btn(
            "重新检测",
            () => run("检测中", () => Promise.all([check(), net()])),
            RefreshCw,
            "flat small",
          )}
        </div>
        <div className="card">
          <Row
            icon={ShieldCheck}
            title="本机自检"
            sub="文件访问边界与 SSH 加密传输"
          >
            {diag ? (
              <span className="good">
                <Check />
                已通过
              </span>
            ) : (
              <span>{busy ? "检测中" : "请重新检测"}</span>
            )}
          </Row>
          {wg ? (
            <div className="wg">
              <div className="fields">
                {[
                  ["Tunnel", "隧道名称"],
                  ["Host", host ? "Host 本机 IP" : "Host 对端 IP"],
                  ["Dev", host ? "Dev 对端 IP" : "Dev 本机 IP"],
                ].map(([key, title]) => (
                  <label key={key}>
                    {title}
                    <input
                      value={cfg[key]}
                      maxLength={key === "Tunnel" ? 32 : 15}
                      disabled={!!busy}
                      spellCheck={false}
                      autoComplete="off"
                      onChange={(e) => {
                        Cfg({ ...cfg, [key]: e.target.value.trim() });
                        WgIP("");
                        WgError("");
                        E("");
                      }}
                    />
                  </label>
                ))}
              </div>
              <div className="wgstatus">
                {wgIP ? (
                  <span className="good">
                    <Check />
                    接口和路由已核对 · {wgIP}
                  </span>
                ) : (
                  <span>{wgError || "填入隧道内地址后点击「重新检测」"}</span>
                )}
                {btn("复制部署给 Codex", deployment, Copy, "soft small")}
              </div>
            </div>
          ) : local ? (
            <Row
              icon={Monitor}
              title="仅本机可用"
              sub="127.0.0.1 · 无需联网或安装 Tailscale"
            >
              <span className="good">
                <Check />
                已就绪
              </span>
            </Row>
          ) : (
            <Row
              icon={Wifi}
              title="Tailscale 网络"
              sub={
                n.IP ||
                (!n.Installed
                  ? "需要在两台电脑上分别安装并登录"
                  : "打开 Tailscale 完成登录后重新检测")
              }
            >
              {n.IP ? (
                <span className="good">
                  <Check />
                  已连接
                </span>
              ) : (
                btn(
                  n.Installed ? "连接网络" : "一键安装",
                  () =>
                    run(n.Installed ? "等待登录" : "安装中", async () => {
                      if (!n.Installed) await api.Install();
                      await net();
                      if (!(await api.Network()).IP) {
                        await api.Login();
                        await net();
                      }
                    }),
                  n.Installed ? Link2 : Download,
                  "soft small",
                )
              )}
            </Row>
          )}
        </div>
        {wg ? (
          <Note>
            {host
              ? "在本机 Codex 粘贴部署信息。仅向指定 Dev 开放隧道内 TCP 42327。"
              : "首次配置时，将部署信息私发给 Host 在其 Codex 中粘贴。Dev 无需开放入站端口。"}
          </Note>
        ) : local ? (
          <Note>双方都选「本机演练」。共享端可直接选用内置示例项目。</Note>
        ) : (
          <div className="hint">
            {!n.IP && (
              <button className="inline" onClick={() => link("download")}>
                官网下载 ↗
              </button>
            )}
            {host ? (
              <span>
                首次使用请在{" "}
                <button className="inline" onClick={() => link("share")}>
                  设备管理 ↗
                </button>{" "}
                共享本机，并在{" "}
                <button className="inline" onClick={() => link("acl")}>
                  访问策略 ↗
                </button>{" "}
                中仅允许对方访问 TCP 42327。
              </span>
            ) : (
              "请先接受对方的 Tailscale 设备邀请，无需共享自己的电脑。"
            )}
          </div>
        )}
        <div className="foot">
          <span className="muted">
            <LockKeyhole />
            临时密钥 · 不开放远程终端
          </span>
          {btn(
            host ? "选择项目" : "输入邀请码",
            () => {
              Step(1);
              E("");
            },
            ArrowRight,
            "primary",
            !ready,
            true,
          )}
        </div>
      </>
    );
  }
  function fileList() {
    let matches = list.Entries.filter((x) =>
        x.Name.toLowerCase().includes(find.toLowerCase()),
      ),
      set = new Set(sel),
      selected = list.Entries.filter((x) => set.has(x.Name)),
      all = matches.length > 0 && matches.every((x) => set.has(x.Name));
    return (
      <>
        <div className="card filebox">
          <div className="folder">
            <FolderOpen />
            <span title={list.Path}>{list.Path}</span>
            {host
              ? btn("更换", () => pick(false), null, "flat small")
              : btn(
                  "刷新",
                  () =>
                    run("扫描项目", async () => showList(await api.Preview())),
                  RefreshCw,
                  "flat small",
                )}
          </div>
          <div className="filter">
            <label>
              <input
                type="checkbox"
                checked={all}
                onChange={() => {
                  for (let x of matches)
                    all ? set.delete(x.Name) : set.add(x.Name);
                  F([...set]);
                }}
              />
              全选
            </label>
            <Search />
            <input
              placeholder="搜索文件"
              value={find}
              onChange={(e) => Q(e.target.value)}
            />
          </div>
          <div className="tree">
            {matches.map((x) => (
              <label key={x.Name}>
                <input
                  type="checkbox"
                  checked={set.has(x.Name)}
                  onChange={() => {
                    set.has(x.Name) ? set.delete(x.Name) : set.add(x.Name);
                    F([...set]);
                  }}
                />
                <FileCode2 />
                <span title={x.Name}>{x.Name}</span>
                <small>{size(x.Size)}</small>
              </label>
            ))}
            {!matches.length && <p>没有匹配项</p>}
          </div>
          <div className="summary">
            已选 {sel.length} / {list.Entries.length} 个文件 ·{" "}
            {size(selected.reduce((a, b) => a + b.Size, 0))}
            <span>已过滤 {list.Skipped} 项</span>
          </div>
        </div>
        {!host && (
          <details>
            <summary>与初始副本对比（勾选前）</summary>
            <pre>{list.Diff || "暂未检测到文件改动"}</pre>
          </details>
        )}
        {host && (
          <>
            <label className="opt">
              <input
                type="checkbox"
                checked={test}
                onChange={(e) => P(e.target.checked)}
              />
              允许在我的 Docker 容器中运行 pytest <small>可选</small>
            </label>
            {test && (
              <div className="opt">
                <input
                  placeholder="可信任的本地镜像名称"
                  value={img}
                  onChange={(e) => I(e.target.value)}
                />
                <small>将运行对方代码并返回日志，最多 20 次</small>
              </div>
            )}
          </>
        )}
        <Note>
          {host
            ? "只传送清单内勾选的文件。请检查表格、配置和源码中的敏感内容。"
            : "修改后请刷新，新增文件请手动勾选。只发送勾选的副本，未选文件可能显示为缺失。"}
        </Note>
        <div className="foot">
          {prev(() => {
            L(null);
            E("");
          })}
          <div className="actions transfer">
            {!host &&
              s.Testing &&
              s.Tests < 20 &&
              btn(
                "运行测试",
                () => send("test"),
                FlaskConical,
                "soft",
                !sel.length,
              )}
            {host ? (
              btn(
                "生成邀请",
                () =>
                  run("生成邀请", async () => {
                    await api.Invite(connection, sel, test ? img.trim() : "");
                    Step(2);
                    L(null);
                    try {
                      await api.Copy("invite");
                      say("邀请码已复制");
                    } catch {}
                  }),
                Link2,
                "primary",
                !sel.length || (test && !img.trim()),
              )
            ) : (
              <>
                {btn(
                  "回传并结束",
                  () => M(returnAction),
                  canContinue ? null : Send,
                  canContinue ? "flat" : "primary",
                  !sel.length,
                )}
                {canContinue &&
                  btn(
                    "回传并继续",
                    () => M(checkpointAction),
                    Send,
                    "primary",
                    !sel.length,
                  )}
              </>
            )}
          </div>
        </div>
      </>
    );
  }
  function pairing() {
    if (stage === "verify")
      return (
        <>
          <Title name="核对连接码" sub="请通过可信聊天核对两边的 8 位字符。" />
          <div className="verify card">
            <KeyRound />
            <strong>{s.Check}</strong>
            <p>
              对方地址　{s.Peer}　·　剩余 {timeLeft(s.Deadline, now)}
            </p>
            {btn("复制核对码", () => copy("check"), Copy, "soft")}
          </div>
          <Note>
            此时尚未发送文件。
            {host
              ? "请让对方先报出核对码，完全一致后再发送。"
              : "把核对码告诉项目所有者，等待对方确认发送。"}
          </Note>
          <div className="foot">
            {btn("取消连接", reset, Unplug, "flat")}
            {host ? (
              btn("一致，发送所选文件", () => send("approve"), Send, "primary")
            ) : (
              <span className="good">
                <LoaderCircle className="spin" />
                等待确认
              </span>
            )}
          </div>
        </>
      );
    if (host)
      return (
        <>
          <Title
            name="邀请开发者"
            sub="将下面的临时邀请码私发给对方，双方保持这个窗口打开。"
          />
          <div className="card invite">
            <div className="line">
              <b>本次邀请码</b>
              <small>剩余 {timeLeft(s.Deadline, now)}</small>
            </div>
            <code>{s.Invite}</code>
            {btn("复制邀请码", () => copy("invite"), Copy, "primary")}
          </div>
          <div className="card">
            <Row
              icon={Files}
              title={s.Count + " 个文件 · " + size(s.Size)}
              sub={s.Testing ? "已允许 Docker 测试" : "仅传输项目副本"}
            >
              <span className="good">
                <Radio />
                等待连接
              </span>
            </Row>
          </div>
          <Note>对方连接后还需你核对一次连接码。请勿公开发布邀请码。</Note>
          <div className="foot">{btn("撤销邀请", reset, Unplug, "flat")}</div>
        </>
      );
    return (
      <>
        <Title name="加入协作" sub="请共享端选择文件并生成本次邀请码。" />
        <div className="card invite">
          <div className="line">
            <b>共享端邀请码</b>
            {btn(
              "从剪贴板粘贴",
              () => run("粘贴", async () => V(await api.Paste())),
              ClipboardPaste,
              "flat small",
            )}
          </div>
          <textarea
            autoFocus
            value={inv}
            placeholder="PL2/…"
            maxLength={240}
            onChange={(e) => V(e.target.value)}
          />
          <p>
            连接模式　
            {local
              ? "本机演练"
              : wg
                ? "WireGuard · " + cfg.Host
                : "Tailscale 跨设备协作"}
          </p>
        </div>
        <Note>
          连接后将显示一组核对码。请确认对方身份，收到副本后再审阅项目内容。
        </Note>
        <div className="foot">
          {prev(() => Step(0))}
          {btn(
            "开始连接",
            () => run("连接中", () => api.Join(connection, inv.trim())),
            Link2,
            "primary",
            !inv.trim(),
          )}
        </div>
      </>
    );
  }
  function active() {
    if (bad)
      return (
        <>
          <Title name="协作已停止" sub="如需重连，请双方重新配对。" />
          <Note warn>{s.Error}</Note>
          {s.Path && <p>本机副本保存在 {s.Path}</p>}
          <div className="foot">
            {s.Path && btn("打开目录", () => api.Reveal(), FolderOpen, "soft")}
            {btn("重新开始", reset, RefreshCw, "primary")}
          </div>
        </>
      );
    if (!work && !done && !testing)
      return (
        <div className="center">
          <LoaderCircle className="spin" />
          <h2>{stage === "sending" ? "正在发送副本" : "正在建立 SSH 连接"}</h2>
          {btn("取消", reset, null, "flat")}
        </div>
      );
    if (list && !host && !done)
      return (
        <>
          <Title name="预览发送内容" sub={returnHint} />
          {fileList()}
        </>
      );
    const latestTitle = host
      ? `已收到第 ${returns} 次回传`
      : `共享端已保存第 ${returns} 次回传`;
    const latestHint = host
      ? "连接仍在继续。下方是最新副本，每次回传都保存在独立目录中。"
      : "连接仍在继续。可以等待下一项任务，在原工作目录中继续开发。";
    return (
      <>
        <Title
          name={
            done
              ? host
                ? "已收到修改副本"
                : "回传已完成"
              : testing
                ? "正在运行测试"
                : returns
                  ? latestTitle
                  : host
                    ? "等待开发者回传"
                    : "项目已就绪"
          }
          sub={
            done
              ? "连接已结束，原始项目保持不变。"
              : returns
                ? latestHint
                : host
                  ? "对方正在使用所选副本。请保持电脑联网且不要休眠。"
                  : "在自己的 Codex 中打开项目目录，完成修改后预览并回传。"
          }
        />
        <div className="card">
          <Row
            icon={done ? Check : Radio}
            title={
              (returns ? "本次回传 · " : "") +
              s.Count +
              " 个文件 · " +
              size(s.Size)
            }
            sub={"对方地址　" + s.Peer}
          >
            {!done && (
              <span className="good">剩余 {timeLeft(s.Deadline, now)}</span>
            )}
          </Row>
          {s.Path && (
            <div className="path">
              <code>{s.Path}</code>
              <div className="actions">
                {btn(
                  "打开目录",
                  () => run("打开", () => api.Reveal()),
                  FolderOpen,
                  "soft small",
                )}
                {btn("复制路径", () => copy("path"), Copy, "flat small")}
                {!host &&
                  !done &&
                  btn(
                    "复制 Codex 提示词",
                    () => copy("guide"),
                    Copy,
                    "flat small",
                  )}
              </div>
            </div>
          )}
        </div>
        {done ? (
          <>
            <h3>第 {returns} 次回传 · 与初始副本对比</h3>
            <pre>{s.Changes || "没有内容差异"}</pre>
            <Note>
              {host
                ? "请审阅后手动合并。协作结束后请停用专用隧道或撤销设备共享。"
                : "请确认对方已收到文件，按约定清理本地副本。"}
            </Note>
          </>
        ) : (
          <>
            {returns > 0 && (
              <details key={returns}>
                <summary>第 {returns} 次回传 · 与初始副本对比</summary>
                <pre>{s.Changes || "没有内容差异"}</pre>
              </details>
            )}
            {s.Testing && (
              <div className="card">
                <Row
                  icon={FlaskConical}
                  title={"Docker 测试 · " + s.Tests + " / 20"}
                  sub={
                    s.Auto
                      ? "标记文件触发已开启，回传前请先关闭"
                      : "在共享端的临时容器中运行 pytest"
                  }
                >
                  {!host &&
                    s.Tests < 20 &&
                    btn(
                      s.Auto ? "关闭自动测试" : "自动测试",
                      () => (s.Auto ? send("auto") : M("auto")),
                      Play,
                      "soft small",
                      testing,
                    )}
                </Row>
                {s.Log && <pre>{s.Log}</pre>}
              </div>
            )}
            <Note>
              {host
                ? returns
                  ? "请审阅后手动合并。保持双方联网，断开后需重新配对。"
                  : "你可以随时断开连接。已经传出的文件副本不会远程删除。"
                : returns
                  ? returnHint
                  : "先审阅收到的脚本和项目指令，再交给 Codex。请勿将私人文件放入工作目录。"}
            </Note>
          </>
        )}
        <div className="foot">
          {btn(
            done ? "新建协作" : "断开连接",
            () => (done ? reset() : M("stop")),
            done ? RefreshCw : Unplug,
            "flat",
          )}
          {!done &&
            !host &&
            btn(
              "预览与回传",
              () => run("扫描项目", async () => showList(await api.Preview())),
              ArrowRight,
              "primary",
              testing || s.Auto,
              true,
            )}
          {host &&
            done &&
            mode === "tailscale" &&
            btn("管理设备共享", () => link("share"), ArrowUpRight, "soft")}
        </div>
      </>
    );
  }
  function page() {
    if (!idle)
      return ["verify", "waiting"].includes(stage) ? pairing() : active();
    if (step === 0) return setup();
    if (!host) return pairing();
    return (
      <>
        <Title
          name="选择要共享的文件"
          sub="从本机项目创建一次性快照，原目录保留在你的电脑上。"
        />
        {list ? (
          fileList()
        ) : (
          <>
            <div className="center dashed">
              <FolderOpen />
              <h2>选择一个项目文件夹</h2>
              <p>UTF-8 文本 · 每个文件 ≤ 3 MiB · 总计 ≤ 32 MiB</p>
              {btn("浏览文件夹", () => pick(false), FolderOpen, "primary")}
              {btn("用示例项目试试", () => pick(true), FileCode2, "flat")}
            </div>
            <Note>
              自动跳过点开头的文件、链接及常见依赖目录。请在下一步核对清单。
            </Note>
            <div className="foot">{prev(() => Step(0))}</div>
          </>
        )}
      </>
    );
  }
  if (!s.Role)
    return (
      <div className="center">
        <LoaderCircle className="spin" />
        正在启动 ProjectLink
      </div>
    );
  const dialog = {
    help: [
      "协作指南",
      "① 两端选同一模式。WireGuard 首次使用请在 Dev 复制部署信息，交给 Host 的 Codex，双方配置后重新检测。Tailscale 需先共享设备并限制端口。本机演练无需联网。\n\n② 共享端选择项目、核对清单并发送邀请码。开发者粘贴后，将短码告诉共享端。核对一致后才传送。\n\n③ 双方使用 v2.2.0 或更高版本时，可在 12 小时内「回传并继续」最多 20 次，最后选择「回传并结束」。每次回传都另存新副本，由共享端审阅合并。断线后需要重新配对。",
    ],
    stop: [
      "断开本次连接？",
      "未回传的工作会留在本机。对方已收到的副本仍会保留。",
    ],
    [checkpointAction]: [
      "回传并继续开发？",
      `将发送 ${sel.length} 个文件。共享端会另存一份副本，双方保持连接。可在当前目录继续开发，剩余时间不会重置。请确认没有敏感内容。`,
    ],
    [returnAction]: [
      "回传并结束连接？",
      `将发送 ${sel.length} 个文件并结束本次连接。继续开发需要重新配对。请确认没有敏感内容。`,
    ],
    auto: [
      "允许标记文件触发测试？",
      "收到 PROJECTLINK-TEST 时，将自动发送工作目录中全部符合条件的文件（包括新增文件），最多 20 次。PROJECTLINK-RESULT.txt 是保留的结果文件，会被替换。只对已审阅的项目开启。",
    ],
  }[modal];
  return (
    <div className="shell">
      <aside>
        <div className="brand">
          <Mark />
          ProjectLink
        </div>
        <div className="identity">
          {host ? <FolderOpen /> : <Laptop />}
          {nick}
          <small>{host ? "HOST" : "DEV"}</small>
        </div>
        <div className="caption">协作步骤</div>
        <nav>
          {steps.map((label, i) => (
            <div key={label} className={i === ix ? "on" : i < ix ? "was" : ""}>
              <span>{i < ix || (done && i === ix) ? <Check /> : i + 1}</span>
              {label}
            </div>
          ))}
        </nav>
        <div className="space" />
        <Orbit />
        <button className="version" onClick={() => link("repo")}>
          v2.2.0　·　Windows x64 <ArrowUpRight />
        </button>
      </aside>
      <main>
        <header>
          <span>
            <PanelTop />
            协作工作台 <ChevronRight />
            {steps[ix]}
          </span>
          <button className="flat small" onClick={() => M("help")}>
            <CircleHelp />
            使用帮助
          </button>
        </header>
        <article key={stage + step + !!list}>
          {err && <Note warn>{err}</Note>}
          {page()}
        </article>
      </main>
      {tip && (
        <div className="toast">
          <Check />
          {tip}
        </div>
      )}
      {busy && (
        <div className="toast">
          <LoaderCircle className="spin" />
          {busy}
        </div>
      )}
      {dialog && (
        <div className="overlay">
          <section>
            <div className="line">
              <h2>{dialog[0]}</h2>
              <button className="flat" onClick={() => M("")}>
                <X />
              </button>
            </div>
            <p>{dialog[1]}</p>
            <div className="foot">
              {btn("关闭", () => M(""), null, "flat")}
              {modal === "help"
                ? btn("仓库说明", () => link("repo"), ArrowUpRight, "soft")
                : btn(
                    modal === "stop" ? "断开" : "确认",
                    () => (modal === "stop" ? reset() : send(modal)),
                    null,
                    "primary",
                  )}
            </div>
          </section>
        </div>
      )}
    </div>
  );
}
createRoot(document.getElementById("root")).render(<App />);
