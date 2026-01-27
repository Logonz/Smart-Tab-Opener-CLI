# Smart Tab Opener (CLI Bridge)

A Firefox extension with native messaging bridge that allows opening or focusing browser tabs from the command line. Supports flexible URL matching with query parameter rules.

## Features

- **Open or Focus**: Opens a URL in a new tab, or focuses an existing tab if one matches
- **Flexible URL Matching**: Match by path only, specific parameters, or exact URL
- **Query Parameter Rules**: Define which parameters identify a page vs. which represent UI state
- **Config File Support**: Define reusable matching rules in a JSON config file
- **CLI Flags**: Override matching behavior from the command line

## Installation

### 1. Build the Native Host and CLI

```bash
cd ffbridge-host
go build -o ffbridge-host.exe ./ffbridge-host
go build -o ff-open-or-focus.exe ./open-or-focus
```

### 2. Install the Native Host Manifest

Create the native messaging manifest at one of these locations:

**Windows (per-user):**
```
%APPDATA%\Mozilla\NativeMessagingHosts\com.github.logonz.firefoxbridge.json
```

**Linux:**
```
~/.mozilla/native-messaging-hosts/com.github.logonz.firefoxbridge.json
```

**macOS:**
```
~/Library/Application Support/Mozilla/NativeMessagingHosts/com.github.logonz.firefoxbridge.json
```

Manifest content:
```json
{
  "name": "com.github.logonz.firefoxbridge",
  "description": "Smart Tab Opener native host",
  "path": "C:\\path\\to\\ffbridge-host.exe",
  "type": "stdio",
  "allowed_extensions": ["firefoxbridge@github.logonz"]
}
```

### 3. Load the Extension

1. Open Firefox and navigate to `about:debugging#/runtime/this-firefox`
2. Click "Load Temporary Add-on"
3. Select the `extension/manifest.json` file

## Usage

### Basic Usage

```bash
# Simple URL - uses exact matching (minus hash fragments)
ff-open-or-focus --url "https://example.com/page"

# Focus existing tab or open new one
ff-open-or-focus --url "https://github.com/user/repo"
```

### Match Mode Options

```bash
# Match URL path only, ignore all query params
ff-open-or-focus --url "https://example.com/search?q=test" --match-path

# Match path + specific params only (ignore others)
ff-open-or-focus --url "https://jira.example.com/board?id=123&view=detail" \
                 --match-params "id"

# Ignore unlisted query parameters when matching
ff-open-or-focus --url "https://example.com?id=123&state=foo" \
                 --param id=123 --ignore-unlisted
```

### Inline Parameter Rules

```bash
# Match param with exact value (required by default)
ff-open-or-focus --url "https://example.com?id=123" --param id=123

# Match param with regex pattern
ff-open-or-focus --url "https://example.com?id=ABC-123" --param "id:pattern=^[A-Z]+-\d+$"

# Match param from a list of allowed values
ff-open-or-focus --url "https://example.com?status=open" --param "status:enum=open,closed,pending"

# Optional param (won't fail if missing)
ff-open-or-focus --url "https://example.com?id=123" --param "view:optional"

# Combine modifiers
ff-open-or-focus --url "https://example.com?id=123&view=detail" \
                 --param id=123 \
                 --param "view:pattern=^(detail|list)$:optional" \
                 --ignore-unlisted
```

### Config File Rules

Create a config file at:
- Windows: `%USERPROFILE%\.smart-tab-opener\rules.json`
- Linux/macOS: `~/.config/smart-tab-opener/rules.json`

Example config:
```json
{
  "version": 1,
  "rules": [
    {
      "name": "jira-board",
      "description": "Jira boards - match by board ID, ignore view state",
      "urlPattern": "https://jira.example.com/secure/RapidBoard.jspa",
      "params": {
        "rapidView": { "const": "831", "required": true },
        "projectKey": { "const": "PRD", "required": true },
        "view": { "pattern": "^(detail|planning)$", "required": false }
      },
      "unmatchedParams": "ignore",
      "onMatch": "focus"
    }
  ]
}
```

Use a named rule:
```bash
ff-open-or-focus --url "https://jira.example.com/secure/RapidBoard.jspa?rapidView=831&projectKey=PRD&view=detail&selectedIssue=PRD-123" \
                 --rule jira-board
```

Auto-detect rule from URL:
```bash
ff-open-or-focus --url "https://jira.example.com/secure/RapidBoard.jspa?rapidView=831" \
                 --auto
```

### Behavior Options

```bash
# Focus existing tab AND navigate it to the requested URL
ff-open-or-focus --url "https://example.com/page?updated=true" --update-url

# Always open a new tab (skip matching)
ff-open-or-focus --url "https://example.com" --new-tab

# Dry run - show what would happen without doing it
ff-open-or-focus --url "https://example.com" --param id=123 --dry-run
```

## Response Format

The CLI outputs JSON with details about what action was taken:

```json
{
  "ok": true,
  "action": "focused",
  "tabId": 142,
  "windowId": 1,
  "tabUrl": "https://example.com?id=123&view=detail",
  "requestedUrl": "https://example.com?id=123",
  "rule": "my-rule",
  "matchDetails": {
    "urlPattern": "matched",
    "params": {
      "id": { "status": "match", "rule": "const", "expected": "123", "actual": "123" }
    }
  }
}
```

Possible `action` values:
- `"focused"` - Focused an existing matching tab
- `"focused-updated"` - Focused an existing tab and navigated it to the requested URL
- `"opened"` - Opened a new tab (no match found)

## Config Schema

See `config/rules.schema.json` for the full JSON Schema, or `examples/rules.example.json` for example rules.

### Parameter Rules

| Keyword | Type | Description |
|---------|------|-------------|
| `const` | string | Exact value match |
| `pattern` | string | JavaScript regex (without delimiters) |
| `enum` | string[] | Value must be one of these |
| `required` | boolean | Must param exist? Default: `true` |

### Unmatched Params Policy

| Value | Behavior |
|-------|----------|
| `"ignore"` | Don't care about unlisted params |
| `"exact"` | Tab must have same unlisted params as request |
| `"reject"` | Fail if tab has any unlisted params |

### On Match Action

| Value | Behavior |
|-------|----------|
| `"focus"` | Focus existing tab (default) |
| `"focus-update"` | Focus and navigate to requested URL |
| `"open"` | Always open new tab |

## Architecture

```
┌─────────────┐     HTTP      ┌─────────────────┐    Native     ┌───────────────┐
│  CLI Tool   │ ─────────────>│  Native Host    │ ─────────────>│   Firefox     │
│ open-or-focus│  localhost    │  ffbridge-host  │  Messaging    │   Extension   │
└─────────────┘   :8765       └─────────────────┘               └───────────────┘
```

1. **CLI** sends HTTP request to native host with URL and match options
2. **Native Host** forwards to Firefox extension via Native Messaging
3. **Extension** searches tabs, applies matching rules, and focuses/opens
4. Response flows back through the same path

## Developer Notes

### Loading the Extension for Development

1. Open `about:debugging#/runtime/this-firefox`
2. Click "Load Temporary Add-on"
3. Select `extension/manifest.json`

### Environment Variables

- `FFBRIDGE_CONFIG`: Override the config file path for the native host

### Log Files

The native host logs to `%TEMP%\ffbridge-host.log` (Windows).
