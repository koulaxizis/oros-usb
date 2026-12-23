// Passes requests from the orOS page to the oros-system native host.
//
// Two requests are the browser's own business (orOS Portable and the
// desktop apps): "window.mode" switches the sender's window between full
// screen and a window, then lets the host keep the choice for the next
// start; "session.exit" closes every window, so the launcher closes too;
// "window.away" and "window.back" minimize a full-screen orOS while Tor
// Browser's window is open and bring it back in full screen.
const HOST = "online.useoros.system";

const native = (msg) => new Promise((resolve) => {
  chrome.runtime.sendNativeMessage(HOST, msg, (res) => {
    const err = chrome.runtime.lastError;
    resolve(res || { ok: false, error: err ? err.message : "no answer" });
  });
});

async function windowMode(msg, sender) {
  if (msg.mode !== "fullscreen" && msg.mode !== "window") return { ok: false, error: "unknown mode" };
  if (!sender.tab) return { ok: false, error: "no window" };
  await chrome.windows.update(sender.tab.windowId, { state: msg.mode === "fullscreen" ? "fullscreen" : "maximized" });
  return native(msg);
}

async function windowAway(sender, back) {
  if (!sender.tab) return { ok: false, error: "no window" };
  await chrome.windows.update(sender.tab.windowId, back ? { state: "fullscreen", focused: true } : { state: "minimized" });
  return { ok: true };
}

async function exitAll() {
  const wins = await chrome.windows.getAll();
  await Promise.all(wins.map((w) => chrome.windows.remove(w.id).catch(() => {})));
  return { ok: true };
}

// A window that opened before the browser had loaded this extension (the
// first start of a new profile) has no content script: load it again once.
async function reloadBare() {
  const tabs = await chrome.tabs.query({ url: "http://localhost:47800/*" });
  for (const tab of tabs) {
    chrome.tabs.sendMessage(tab.id, { cmd: "oros-here" }, (res) => {
      if (chrome.runtime.lastError || !res) chrome.tabs.reload(tab.id);
    });
  }
}
chrome.runtime.onStartup.addListener(() => setTimeout(reloadBare, 1500));
chrome.runtime.onInstalled.addListener(() => setTimeout(reloadBare, 1500));

// orOS's window on another site: Dropbox's sign-in page (sync.js sends
// the whole window there and back) has no content script, so no watchdog
// ping, and oros-session restarted orOS after 40 s, in the middle of the
// sign-in, again and again (Chris 2026-11-28). When the orOS page goes
// ("watchdog.away", on pagehide) the pings come from here, every 10 s,
// until an orOS page pings again or for 15 minutes at most. An alarm
// wakes this worker again if the browser stopped it meanwhile.
const AWAY_MAX = 15 * 60 * 1000;
let awayUntil = 0, awayTimer = null;
function awayStop() {
  awayUntil = 0;
  if (awayTimer) clearInterval(awayTimer);
  awayTimer = null;
  chrome.alarms.clear("oros-away");
  chrome.storage.session.remove("awayUntil");
}
function awayPing() {
  if (!awayUntil || Date.now() > awayUntil) return awayStop();
  native({ cmd: "ping", awake: false });
}
function awayRun() {
  if (!awayTimer) awayTimer = setInterval(awayPing, 10000);
}
function awayStart() {
  awayUntil = Date.now() + AWAY_MAX;
  chrome.storage.session.set({ awayUntil });
  chrome.alarms.create("oros-away", { periodInMinutes: 0.5 });
  awayRun();
}
// A crashed orOS page (renderer over its memory limit, Chris 2026-12-19:
// "the whole Chromium froze") sends no pings, so oros-session restarted
// labwc three times and the page stayed dead. Every 30 s each orOS tab is
// asked whether its content script is there: a tab with no receiving end
// (crashed) is reloaded at once, one that does not answer within 10 s
// twice in a row (hung) too. Before the reload a ping keeps the watchdog
// from restarting the desktop meanwhile. At most 3 reloads in 10 minutes,
// so a page that crashes again at once is not reloaded forever.
const RESCUE_MAX = 3, RESCUE_SPAN = 10 * 60 * 1000;
chrome.alarms.create("oros-rescue", { periodInMinutes: 0.5 });
function hereOrNot(tabId) {
  return new Promise((resolve) => {
    const t = setTimeout(() => resolve({ state: "hung" }), 10000);
    chrome.tabs.sendMessage(tabId, { cmd: "oros-here" }, (res) => {
      clearTimeout(t);
      resolve(chrome.runtime.lastError || !res ? { state: "gone" } : { state: "here", res });
    });
  });
}
async function rescue() {
  const tabs = await chrome.tabs.query({ url: "http://localhost:47800/*" });
  const s = await chrome.storage.session.get(["hung", "reloads"]);
  const hung = s.hung || {}, now = Date.now();
  let reloads = (s.reloads || []).filter((t) => now - t < RESCUE_SPAN);
  const next = {};
  let alive = null;
  for (const tab of tabs) {
    if (tab.status !== "complete" || tab.discarded) continue;
    const { state, res } = await hereOrNot(tab.id);
    if (state === "here") {
      // WATCH-HIDDEN: a page that answers and has painted (or is hidden
      // behind another tab, where it cannot paint and its own pings slow
      // to once a minute) is alive: tell the watchdog, with its keep-awake.
      if (res && res.alive && !alive) alive = res;
      continue;
    }
    if (state === "hung" && !hung[tab.id]) { next[tab.id] = 1; continue; }
    if (reloads.length >= RESCUE_MAX) continue;
    reloads.push(now);
    native({ cmd: "ping", awake: false });
    chrome.tabs.reload(tab.id);
  }
  if (alive) native({ cmd: "ping", awake: !!alive.awake, job: !!alive.job });
  await chrome.storage.session.set({ hung: next, reloads });
}

chrome.alarms.onAlarm.addListener(async (a) => {
  if (a.name === "oros-rescue") return rescue();
  if (a.name !== "oros-away") return;
  const s = await chrome.storage.session.get("awayUntil");
  awayUntil = s.awayUntil || 0;
  awayPing();
  if (awayUntil) awayRun();
});

chrome.runtime.onMessage.addListener((msg, sender, send) => {
  if (!sender.url || !sender.url.startsWith("http://localhost:47800/")) return false;
  if (msg && msg.cmd === "watchdog.away") {
    awayStart();
    send({ ok: true });
    return false;
  }
  if (msg && msg.cmd === "ping" && awayUntil) awayStop();
  let job;
  if (msg && msg.cmd === "window.mode") job = windowMode(msg, sender);
  else if (msg && msg.cmd === "session.exit") job = exitAll();
  else if (msg && (msg.cmd === "window.away" || msg.cmd === "window.back")) job = windowAway(sender, msg.cmd === "window.back");
  else job = native(msg);
  job.then(send, (e) => send({ ok: false, error: String(e && e.message || e) }));
  return true;
});

// ADDON-TAB (laptop 2026-12-22, I): an add-on the owner turned on in the
// software center (Privacy Badger) opened its welcome page as a tab in the
// orOS window, over orOS. orOS's window has no toolbar, so a page of
// another extension opened there by itself (no opener) is moved to a
// window of its own behind orOS, where it can still be read.
chrome.tabs.onCreated.addListener(async (tab) => {
  const url = tab.pendingUrl || tab.url || "";
  if (!url.startsWith("chrome-extension://") || url.startsWith("chrome-extension://" + chrome.runtime.id + "/")) return;
  if (tab.openerTabId !== undefined) return;
  try {
    const others = await chrome.tabs.query({ windowId: tab.windowId, url: "http://localhost:47800/*" });
    if (!others.length) return;
    await chrome.windows.create({ tabId: tab.id, focused: false });
    await chrome.tabs.update(others[0].id, { active: true });
    chrome.windows.update(tab.windowId, { focused: true });
  } catch (e) { /* the tab is gone already */ }
});
