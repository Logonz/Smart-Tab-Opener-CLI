// Import URL matcher (loaded via manifest.json background scripts)
// UrlMatcher is available on globalThis after lib/url-matcher.js loads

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

/**
 * Open or focus a tab with optional advanced matching
 * @param {string} targetUrl - The URL to open or focus
 * @param {Object} [matchOptions] - Optional matching options
 * @param {string} [matchOptions.urlPattern] - URLPattern string for path matching
 * @param {Object} [matchOptions.params] - Parameter matching rules
 * @param {'ignore'|'exact'|'reject'} [matchOptions.unmatchedParams] - How to handle unlisted params
 * @param {'focus'|'focus-update'|'open'} [matchOptions.onMatch] - Action on match
 * @param {'path'|'params'|'exact'} [matchOptions.matchMode] - Matching mode
 * @param {string[]} [matchOptions.matchParams] - Specific params to match
 * @returns {Promise<Object>} Result object
 */
async function openOrFocus(targetUrl, matchOptions = null) {
  // Get all tabs and the last focused window
  const [tabs, lastFocusedWindow] = await Promise.all([
    browser.tabs.query({}),
    browser.windows.getLastFocused()
  ]);

  // Build a map of active tab index per window for distance calculation
  const activeTabIndex = {};
  for (const tab of tabs) {
    if (tab.active) {
      activeTabIndex[tab.windowId] = tab.index;
    }
  }

  // Sort tabs to prioritize:
  // 1. Tabs in the last focused window
  // 2. Tabs closest to the active tab within the same window
  const sortedTabs = [...tabs].sort((a, b) => {
    const aInFocused = a.windowId === lastFocusedWindow.id;
    const bInFocused = b.windowId === lastFocusedWindow.id;

    // First: prioritize focused window
    if (aInFocused && !bInFocused) return -1;
    if (!aInFocused && bInFocused) return 1;

    // Within the same window, sort by distance from active tab
    if (a.windowId === b.windowId) {
      const activeIdx = activeTabIndex[a.windowId] ?? 0;
      const aDist = Math.abs(a.index - activeIdx);
      const bDist = Math.abs(b.index - activeIdx);
      return aDist - bDist;
    }

    return 0;
  });

  // Determine if we should use advanced matching
  const useAdvancedMatching = matchOptions && (
    matchOptions.urlPattern ||
    matchOptions.params ||
    matchOptions.matchMode ||
    matchOptions.unmatchedParams
  );

  let matchedTab = null;
  let matchDetails = null;

  if (useAdvancedMatching && globalThis.UrlMatcher) {
    // Use advanced URL matcher
    const result = globalThis.UrlMatcher.findMatchingTab(sortedTabs, targetUrl, matchOptions);
    matchedTab = result.tab;
    matchDetails = result.matchResult;
  } else {
    // Fall back to simple exact matching (original behavior)
    const wanted = normalizeUrl(targetUrl);
    matchedTab = sortedTabs.find((t) => normalizeUrl(t.url || "") === wanted);
  }

  // Handle onMatch='open' - always open new tab
  if (matchOptions?.onMatch === 'open') {
    matchedTab = null;
  }

  if (matchedTab) {
    // Focus the window and tab
    await browser.windows.update(matchedTab.windowId, { focused: true });
    await browser.tabs.update(matchedTab.id, { active: true });

    // Handle focus-update: navigate existing tab to requested URL
    if (matchOptions?.onMatch === 'focus-update') {
      await browser.tabs.update(matchedTab.id, { url: targetUrl });
      return {
        ok: true,
        action: "focused-updated",
        tabId: matchedTab.id,
        windowId: matchedTab.windowId,
        tabUrl: matchedTab.url,
        requestedUrl: targetUrl,
        matchDetails: matchDetails || undefined,
      };
    }

    return {
      ok: true,
      action: "focused",
      tabId: matchedTab.id,
      windowId: matchedTab.windowId,
      tabUrl: matchedTab.url,
      requestedUrl: targetUrl,
      matchDetails: matchDetails || undefined,
    };
  }

  // No match found - create new tab
  const created = await browser.tabs.create({ url: targetUrl, active: true });
  return {
    ok: true,
    action: "opened",
    tabId: created.id,
    windowId: created.windowId,
    requestedUrl: targetUrl,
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
      // Extract match options if provided
      const matchOptions = msg.matchOptions || null;
      const res = await openOrFocus(msg.url, matchOptions);

      // Include rule name if it was specified
      if (msg.rule) {
        res.rule = msg.rule;
      }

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
