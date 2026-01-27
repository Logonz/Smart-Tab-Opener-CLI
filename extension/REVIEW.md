# Extension Review Guide

This document explains how the Smart Tab Opener extension works, its security model, and how data flows through the system. It is intended to help Mozilla Add-on reviewers understand the extension.

## Overview

**Smart Tab Opener** is a Firefox extension that exposes a Native Messaging interface for external programs to interact with Firefox tabs. It allows any local application to:

- Open URLs in Firefox
- Focus existing tabs if a matching URL is already open
- Use flexible URL matching rules (path-only, query parameters, regex patterns)

This extension is designed as an **open platform**. Developers can build their own tools that integrate with Firefox using this extension as the bridge. The GitHub repository includes a reference implementation (CLI tool + native host), but users are free to build their own solutions.

## Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                     User's Local Machine                         │
│                                                                  │
│  ┌─────────────────┐         ┌─────────────────┐                │
│  │  Your Tool      │         │  IDE Plugin     │                │
│  │  (build your    │         │  (build your    │    ... etc     │
│  │   own!)         │         │   own!)         │                │
│  └────────┬────────┘         └────────┬────────┘                │
│           │                           │                          │
│           ▼                           ▼                          │
│  ┌────────────────────────────────────────────────┐             │
│  │           Native Messaging Host                 │             │
│  │  (reference implementation on GitHub, or       │             │
│  │   build your own following the protocol)       │             │
│  └────────────────────┬───────────────────────────┘             │
│                       │                                          │
│               Native Messaging Protocol                          │
│                       │                                          │
│  ┌────────────────────▼───────────────────────────┐             │
│  │              Firefox Browser                    │             │
│  │  ┌──────────────────────────────────────────┐  │             │
│  │  │    Smart Tab Opener Extension            │  │             │
│  │  │    (this code - installed from AMO)      │  │             │
│  │  └──────────────────────────────────────────┘  │             │
│  └─────────────────────────────────────────────────┘             │
└──────────────────────────────────────────────────────────────────┘
```

## Open Platform Philosophy

This extension provides the **Firefox-side interface**. What you build on top is up to you:

| Component | Provided? | Notes |
|-----------|-----------|-------|
| Firefox Extension | ✅ Yes (this code) | Install from AMO |
| Native Host | 📖 Reference impl | Build your own or use ours |
| CLI Tool | 📖 Reference impl | Build your own or use ours |
| IDE Plugin | ❌ Build your own | Use native host as inspiration |
| Automation Script | ❌ Build your own | Simple HTTP calls to native host |

The reference implementation on GitHub demonstrates one way to build a native host and CLI. Developers can:
- Use it directly
- Fork and modify it
- Build something completely different that speaks the same protocol

## What This Extension Does

1. **Connects to a native host** using `browser.runtime.connectNative()`
2. **Listens for JSON messages** from the native host
3. **Executes tab operations** based on those messages:
   - Query existing tabs to find URL matches
   - Focus a window and activate a tab
   - Create new tabs
   - Navigate existing tabs to new URLs

## What This Extension Does NOT Do

- ❌ Make network requests
- ❌ Access or modify page content
- ❌ Inject scripts into pages
- ❌ Store user data or browsing history
- ❌ Run any code unless triggered by native host
- ❌ Have any UI or user-facing controls

The extension is entirely passive - it only responds to local native messaging.

## Permissions Explained

```json
{
  "permissions": ["tabs", "nativeMessaging"]
}
```

| Permission | Why Needed |
|------------|------------|
| `tabs` | Query tabs to find matches, focus tabs, create new tabs |
| `nativeMessaging` | Communicate with local native host applications |

No host permissions are requested - the extension cannot access page content.

## Native Messaging Protocol

The extension accepts JSON messages with this structure:

### Request

```json
{
  "cmd": "openOrFocus",
  "url": "https://example.com/page?id=123",
  "id": "optional-correlation-id",
  "matchOptions": {
    "urlPattern": "https://example.com/page",
    "params": {
      "id": { "const": "123", "required": true },
      "view": { "pattern": "^(list|grid)$", "required": false }
    },
    "unmatchedParams": "ignore",
    "onMatch": "focus"
  }
}
```

### Response

```json
{
  "ok": true,
  "action": "focused",
  "tabId": 42,
  "windowId": 1,
  "tabUrl": "https://example.com/page?id=123&view=list",
  "requestedUrl": "https://example.com/page?id=123",
  "id": "optional-correlation-id"
}
```

### Match Options (all optional)

| Field | Description |
|-------|-------------|
| `urlPattern` | URLPattern string for path matching |
| `params` | Object of parameter rules (const/pattern/enum/required) |
| `unmatchedParams` | `"ignore"`, `"exact"`, or `"reject"` |
| `onMatch` | `"focus"`, `"focus-update"`, or `"open"` |
| `matchMode` | `"path"` (ignore all params) or `"exact"` |

Developers building their own native hosts can implement as much or as little of this protocol as they need.

## Code Structure

```
extension/
├── manifest.json       # Extension manifest
├── background.js       # Main logic (~140 lines)
├── lib/
│   └── url-matcher.js  # URL matching utilities (~330 lines)
└── icons/              # Extension icons
```

### background.js

Main extension script:
- `openOrFocus(url, matchOptions)` - Core tab finding/opening logic
- Native messaging listener - Receives commands, returns responses
- Tab prioritization - Prefers tabs in focused window, closest to active tab

### lib/url-matcher.js

URL matching utilities:
- `matchUrls(tabUrl, requestedUrl, options)` - Compare two URLs with rules
- `matchParamValue(value, rule)` - Check param against const/pattern/enum
- `findMatchingTab(tabs, url, options)` - Find first matching tab
- Hash fragment stripping - `#` and `#section` are always ignored

## Security Model

### Trust Boundary

The extension trusts the native host. This is secure because:

1. **User must explicitly install native host** - Requires manual file placement and manifest registration
2. **Native host runs locally** - Only local programs can connect
3. **Firefox validates the connection** - Native host manifest must declare this extension's ID

### Threat Analysis

| Threat | Mitigated? | How |
|--------|------------|-----|
| Remote attacker sends commands | ✅ Yes | Native messaging is local-only |
| Malicious website triggers action | ✅ Yes | Web pages cannot access native messaging |
| Malicious native host opens URLs | ⚠️ Limited | Equivalent to user clicking links |
| Extension reads page content | ✅ N/A | No host permissions requested |

A malicious native host could open arbitrary URLs, but cannot read page content, cookies, or credentials. This is equivalent to the user clicking links.

## Reference Implementation

The GitHub repository includes a complete working implementation:

**https://github.com/Logonz/Smart-Tab-Opener-CLI**

```
Repository Structure:
├── extension/          # This extension (what you're reviewing)
├── ffbridge-host/      # Native host in Go (reference implementation)
├── open-or-focus/      # CLI tool in Go (reference implementation)
├── config/             # JSON Schema for config files
└── examples/           # Example configuration files
```

Developers can:
- **Use directly**: Build the Go tools and use them
- **Learn from it**: Understand the protocol and build their own
- **Integrate**: Call the native host's HTTP endpoint from any language

### Example: Building Your Own Integration

The reference native host exposes a simple HTTP endpoint:

```bash
# Any tool can make this call
curl "http://127.0.0.1:8765/open?token=XXX&url=https://example.com"
```

This makes it easy to integrate from any language or tool - shell scripts, Python, Node.js, IDE plugins, etc.

## Testing the Extension

Without a native host, the extension is dormant. To test the full flow:

1. Clone https://github.com/Logonz/Smart-Tab-Opener-CLI
2. Build and install the native host (see repository README)
3. Run: `./open-or-focus --url "https://example.com"`
4. Observe: Firefox opens or focuses the tab

To test the extension code in isolation, you can use the Browser Console to simulate a native message (though this won't test the actual native messaging path).

## Questions?

If you have questions during review, please open an issue on GitHub or reach out directly. Happy to provide additional context or clarification.
