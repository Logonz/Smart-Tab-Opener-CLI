package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// MatchOptions represents the match configuration sent to the extension
type MatchOptions struct {
	URLPattern      string                    `json:"urlPattern,omitempty"`
	Params          map[string]map[string]any `json:"params,omitempty"`
	UnmatchedParams string                    `json:"unmatchedParams,omitempty"`
	OnMatch         string                    `json:"onMatch,omitempty"`
	MatchMode       string                    `json:"matchMode,omitempty"`
	MatchParams     []string                  `json:"matchParams,omitempty"`
}

// paramFlag is a custom flag type that collects multiple --param flags
type paramFlag struct {
	params []string
}

func (p *paramFlag) String() string {
	return strings.Join(p.params, ", ")
}

func (p *paramFlag) Set(value string) error {
	p.params = append(p.params, value)
	return nil
}

// parseParamSpec parses a param specification string like:
//   "name=value" or "name:const=value" or "name:pattern=regex" or "name:optional" or "name:enum=a,b,c"
// Examples:
//   "rapidView=831"           -> {"rapidView": {"const": "831"}}
//   "rapidView:const=831"     -> {"rapidView": {"const": "831"}}
//   "view:pattern=^detail$"   -> {"view": {"pattern": "^detail$"}}
//   "view:optional"           -> {"view": {"required": false}}
//   "status:enum=open,closed" -> {"status": {"enum": ["open", "closed"]}}
//   "view:pattern=^\w+$:optional" -> {"view": {"pattern": "^\w+$", "required": false}}
func parseParamSpec(spec string) (string, map[string]any, error) {
	rule := make(map[string]any)

	// Split on first = to get param name and rest
	parts := strings.SplitN(spec, "=", 2)
	namePart := parts[0]
	var valuePart string
	if len(parts) > 1 {
		valuePart = parts[1]
	}

	// Parse name part for modifiers (name or name:modifier)
	nameParts := strings.Split(namePart, ":")
	paramName := nameParts[0]

	// Check for trailing modifiers in the value part (e.g., "value:optional")
	// Only check for known trailing modifiers
	trailingModifiers := []string{}
	if valuePart != "" {
		// Check for :optional at the end
		if strings.HasSuffix(valuePart, ":optional") {
			valuePart = strings.TrimSuffix(valuePart, ":optional")
			trailingModifiers = append(trailingModifiers, "optional")
		}
	}

	// Track if we've set a constraint
	hasConstraint := false

	// Process modifiers from name part
	for i := 1; i < len(nameParts); i++ {
		mod := nameParts[i]
		switch mod {
		case "const":
			if valuePart != "" {
				rule["const"] = valuePart
				hasConstraint = true
			}
		case "pattern":
			if valuePart != "" {
				rule["pattern"] = valuePart
				hasConstraint = true
			}
		case "enum":
			if valuePart != "" {
				rule["enum"] = strings.Split(valuePart, ",")
				hasConstraint = true
			}
		case "optional":
			rule["required"] = false
		default:
			return "", nil, fmt.Errorf("unknown modifier: %s", mod)
		}
	}

	// Process trailing modifiers
	for _, mod := range trailingModifiers {
		switch mod {
		case "optional":
			rule["required"] = false
		}
	}

	// If no modifier was specified but we have a value, default to const
	if len(nameParts) == 1 && valuePart != "" {
		rule["const"] = valuePart
		hasConstraint = true
	}

	// If no constraint specified and not optional, it just checks existence
	if !hasConstraint && rule["required"] == nil {
		// Default: param must exist (required=true is default)
	}

	return paramName, rule, nil
}

func main() {
	// Basic flags
	target := flag.String("url", "", "URL to open or focus in Firefox")

	// Match mode flags
	matchPath := flag.Bool("match-path", false, "Match URL path only, ignore all query params")
	matchParamsStr := flag.String("match-params", "", "Match only specified params (comma-separated), ignore others")
	matchExact := flag.Bool("match-exact", false, "Exact URL match (default behavior)")
	ignoreUnlisted := flag.Bool("ignore-unlisted", false, "Ignore unlisted query parameters")

	// Behavior flags
	updateURL := flag.Bool("update-url", false, "Focus and update tab URL to requested URL")
	newTab := flag.Bool("new-tab", false, "Always open new tab, skip matching")
	dryRun := flag.Bool("dry-run", false, "Show what would match without doing it")

	// Config/rule flags
	configFile := flag.String("config", "", "Path to rules config file")
	ruleName := flag.String("rule", "", "Use a named rule from config")
	autoRule := flag.Bool("auto", false, "Auto-detect rule from config based on URL")

	// Inline param rules - two ways to specify:
	// 1. JSON object (original)
	paramRulesStr := flag.String("param-rules", "", "JSON object with param rules")

	// 2. Repeated --param flags (more ergonomic)
	var paramFlags paramFlag
	flag.Var(&paramFlags, "param", "Param rule: name=value, name:pattern=regex, name:enum=a,b, name:optional")

	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "Usage: ff-open-or-focus -url https://example.com [options]")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Match mode options:")
		fmt.Fprintln(os.Stderr, "  --match-path          Match URL path only, ignore all query params")
		fmt.Fprintln(os.Stderr, "  --match-params a,b    Match only specified params (comma-separated)")
		fmt.Fprintln(os.Stderr, "  --match-exact         Exact URL match (default)")
		fmt.Fprintln(os.Stderr, "  --ignore-unlisted     Ignore query params not in rules")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Behavior options:")
		fmt.Fprintln(os.Stderr, "  --update-url          Focus and navigate tab to requested URL")
		fmt.Fprintln(os.Stderr, "  --new-tab             Always open new tab, skip matching")
		fmt.Fprintln(os.Stderr, "  --dry-run             Show what would match without doing it")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Config options:")
		fmt.Fprintln(os.Stderr, "  --config PATH         Path to rules config file (requires host restart)")
		fmt.Fprintln(os.Stderr, "  --rule NAME           Use a named rule from config")
		fmt.Fprintln(os.Stderr, "  --auto                Auto-detect rule from config")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Inline param rules (can be repeated):")
		fmt.Fprintln(os.Stderr, "  --param name=value              Exact value match (required)")
		fmt.Fprintln(os.Stderr, "  --param name:const=value        Exact value match (explicit)")
		fmt.Fprintln(os.Stderr, "  --param name:pattern=regex      Regex pattern match")
		fmt.Fprintln(os.Stderr, "  --param name:enum=a,b,c         Value must be one of listed")
		fmt.Fprintln(os.Stderr, "  --param name:optional           Param is optional")
		fmt.Fprintln(os.Stderr, "  --param name:pattern=^\\w+$:optional  Combined modifiers")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "  --param-rules JSON    JSON object (alternative to --param)")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  ff-open-or-focus --url https://example.com/page --match-path")
		fmt.Fprintln(os.Stderr, "  ff-open-or-focus --url https://jira.example.com/board?id=123 --rule jira-board")
		fmt.Fprintln(os.Stderr, "  ff-open-or-focus --url https://example.com?id=123 --param id=123 --ignore-unlisted")
		os.Exit(2)
	}

	// Read token
	tokenFile := os.Getenv("TEMP") + `\ffbridge-token.txt`
	tokenBytes, err := os.ReadFile(tokenFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Bridge token not found. Is Firefox running with the extension loaded?")
		os.Exit(1)
	}
	token := strings.TrimSpace(string(tokenBytes))

	// Parse --param flags into param rules
	var inlineParams map[string]map[string]any
	if len(paramFlags.params) > 0 {
		inlineParams = make(map[string]map[string]any)
		for _, spec := range paramFlags.params {
			name, rule, err := parseParamSpec(spec)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Invalid --param spec '%s': %v\n", spec, err)
				os.Exit(2)
			}
			inlineParams[name] = rule
		}
	}

	// Build match options
	matchOptions := buildMatchOptions(
		*matchPath,
		*matchParamsStr,
		*matchExact,
		*ignoreUnlisted,
		*updateURL,
		*newTab,
		*paramRulesStr,
		inlineParams,
		*configFile,
		*ruleName,
		*autoRule,
	)

	// Build request URL
	reqURL := "http://127.0.0.1:8765/open?token=" + url.QueryEscape(token) + "&url=" + url.QueryEscape(*target)

	// Add match options if any
	if matchOptions != nil {
		matchOptionsJSON, err := json.Marshal(matchOptions)
		if err == nil {
			reqURL += "&matchOptions=" + url.QueryEscape(string(matchOptionsJSON))
		}
	}

	// Add rule name if specified (native host will look it up from config)
	if *ruleName != "" {
		reqURL += "&rule=" + url.QueryEscape(*ruleName)
	}

	// Add auto-detect flag
	if *autoRule {
		reqURL += "&auto=true"
	}

	// Pass config file path via environment variable if specified
	if *configFile != "" {
		fmt.Fprintf(os.Stderr, "Note: --config requires the native host to be restarted with FFBRIDGE_CONFIG=%s\n", *configFile)
	}

	// Handle dry-run
	if *dryRun {
		fmt.Println("Dry run mode - would send request:")
		fmt.Printf("  URL: %s\n", *target)
		if *ruleName != "" {
			fmt.Printf("  Rule: %s\n", *ruleName)
		}
		if *autoRule {
			fmt.Println("  Auto-detect: true")
		}
		if matchOptions != nil {
			optionsJSON, _ := json.MarshalIndent(matchOptions, "  ", "  ")
			fmt.Printf("  Match options:\n  %s\n", string(optionsJSON))
		} else {
			fmt.Println("  Match options: (default exact matching)")
		}
		return
	}

	// Send request
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(reqURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to reach bridge. Is Firefox running with the extension loaded?")
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "Error: %s\n%s\n", resp.Status, string(body))
		os.Exit(1)
	}

	// Pretty print JSON reply
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		fmt.Println(string(body))
		return
	}
	pretty, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(pretty))
}

// buildMatchOptions constructs MatchOptions from CLI flags
func buildMatchOptions(
	matchPath bool,
	matchParamsStr string,
	matchExact bool,
	ignoreUnlisted bool,
	updateURL bool,
	newTab bool,
	paramRulesStr string,
	inlineParams map[string]map[string]any,
	configFile string,
	ruleName string,
	autoRule bool,
) *MatchOptions {
	// If no options specified, return nil (use default exact matching)
	// Note: ruleName and autoRule are handled by the native host, not here
	// We only build matchOptions for CLI-specified matching options
	hasInlineParams := len(inlineParams) > 0
	if !matchPath && matchParamsStr == "" && !ignoreUnlisted && !updateURL && !newTab && paramRulesStr == "" && !hasInlineParams {
		return nil
	}

	options := &MatchOptions{}

	// Match mode
	if matchPath {
		options.MatchMode = "path"
	} else if matchParamsStr != "" {
		options.MatchMode = "params"
		options.MatchParams = strings.Split(matchParamsStr, ",")
		// Trim whitespace from each param name
		for i, p := range options.MatchParams {
			options.MatchParams[i] = strings.TrimSpace(p)
		}
	}

	// Unmatched params handling
	if ignoreUnlisted {
		options.UnmatchedParams = "ignore"
	}

	// On match action
	if newTab {
		options.OnMatch = "open"
	} else if updateURL {
		options.OnMatch = "focus-update"
	}

	// Merge param rules: JSON takes precedence over --param flags
	if hasInlineParams {
		options.Params = inlineParams
	}

	// Parse JSON param rules (overwrites inline params if both specified)
	if paramRulesStr != "" {
		var params map[string]map[string]any
		if err := json.Unmarshal([]byte(paramRulesStr), &params); err == nil {
			options.Params = params
		} else {
			fmt.Fprintf(os.Stderr, "Warning: could not parse --param-rules JSON: %v\n", err)
		}
	}

	// Note: Rule lookup and auto-detection are handled by the native host,
	// which has access to the config file. The CLI just passes the flags.

	return options
}
