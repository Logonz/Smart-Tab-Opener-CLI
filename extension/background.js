function normalizeUrl(u) {
  try {
    const url = new URL(u);
    url.hash = "";
    let s = url.toString();
    if (s.endsWith("/")) s = s.slice(0, -1);
    return s;
  } catch {
    return u;
  }
}

async function openOrFocus(targetUrl) {
  const wanted = normalizeUrl(targetUrl);
  const tabs = await browser.tabs.query({});

  const match = tabs.find((t) => normalizeUrl(t.url || "") === wanted);

  if (match) {
    await browser.windows.update(match.windowId, { focused: true });
    await browser.tabs.update(match.id, { active: true });
    return {
      ok: true,
      action: "focused",
      tabId: match.id,
      windowId: match.windowId,
    };
  }

  const created = await browser.tabs.create({ url: targetUrl, active: true });
  return {
    ok: true,
    action: "opened",
    tabId: created.id,
    windowId: created.windowId,
  };
}

// Connect to native host and keep it open
const port = browser.runtime.connectNative("com.github.logonz.firefoxbridge");

port.onMessage.addListener(async (msg) => {
  try {
    if (!msg || typeof msg !== "object") {
      port.postMessage({ ok: false, error: "Invalid message" });
      return;
    }

    if (msg.cmd === "openOrFocus" && typeof msg.url === "string") {
      const res = await openOrFocus(msg.url);
      // include correlation id if present
      if (msg.id) res.id = msg.id;
      port.postMessage(res);
      return;
    }

    port.postMessage({
      ok: false,
      error: "Unknown command",
      id: msg.id || undefined,
    });
  } catch (e) {
    port.postMessage({ ok: false, error: String(e), id: msg?.id });
  }
});
