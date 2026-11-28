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
chrome.alarms.onAlarm.addListener(async (a) => {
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
