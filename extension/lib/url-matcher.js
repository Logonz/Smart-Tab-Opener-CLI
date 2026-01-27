/**
 * URL Matching Engine for Smart Tab Opener
 *
 * Supports:
 * - URLPattern API for path matching (WHATWG standard)
 * - JSON Schema-inspired param matching (const, pattern, enum)
 * - Various unmatched param handling modes
 */

/**
 * Match result for a single parameter
 * @typedef {Object} ParamMatchResult
 * @property {'match'|'mismatch'|'absent'|'unexpected'} status
 * @property {string} [rule] - Which rule matched (const, pattern, enum)
 * @property {string} [expected] - Expected value (for const)
 * @property {string} [pattern] - Regex pattern (for pattern)
 * @property {string[]} [enum] - Allowed values (for enum)
 * @property {string} [actual] - Actual value found
 * @property {boolean} [required] - Whether param was required
 */

/**
 * Full match result
 * @typedef {Object} MatchResult
 * @property {boolean} matches - Whether the URL matches
 * @property {'matched'|'no-match'} urlPattern - URL pattern match status
 * @property {Object<string, ParamMatchResult>} params - Per-param results
 * @property {string[]} [unmatchedParams] - Params not in rules
 * @property {string} [reason] - Why matching failed (if matches=false)
 */

/**
 * Parameter rule definition
 * @typedef {Object} ParamRule
 * @property {string} [const] - Exact value match
 * @property {string} [pattern] - JavaScript regex pattern
 * @property {string[]} [enum] - Allowed values
 * @property {boolean} [required=true] - Whether param must exist
 */

/**
 * Match options passed from CLI/config
 * @typedef {Object} MatchOptions
 * @property {string} [urlPattern] - URLPattern string
 * @property {Object<string, ParamRule>} [params] - Parameter rules
 * @property {'ignore'|'exact'|'reject'} [unmatchedParams='exact'] - How to handle unlisted params
 * @property {'focus'|'focus-update'|'open'} [onMatch='focus'] - Action on match
 * @property {string} [matchMode] - 'path' | 'params' | 'exact'
 * @property {string[]} [matchParams] - For matchMode='params', which params to match
 */

/**
 * Check if a parameter value matches a rule
 * @param {string|null} value - The actual param value (null if absent)
 * @param {ParamRule} rule - The rule to match against
 * @returns {ParamMatchResult}
 */
function matchParamValue(value, rule) {
  const required = rule.required !== false; // default true

  // Handle absent param
  if (value === null || value === undefined) {
    return {
      status: required ? 'mismatch' : 'absent',
      required,
      reason: required ? 'required param is missing' : undefined
    };
  }

  // const: exact value match
  if (rule.const !== undefined) {
    const matches = value === rule.const;
    return {
      status: matches ? 'match' : 'mismatch',
      rule: 'const',
      expected: rule.const,
      actual: value,
      required,
      reason: matches ? undefined : `expected "${rule.const}", got "${value}"`
    };
  }

  // pattern: regex match
  if (rule.pattern !== undefined) {
    try {
      const regex = new RegExp(rule.pattern);
      const matches = regex.test(value);
      return {
        status: matches ? 'match' : 'mismatch',
        rule: 'pattern',
        pattern: rule.pattern,
        actual: value,
        required,
        reason: matches ? undefined : `value "${value}" doesn't match pattern /${rule.pattern}/`
      };
    } catch (e) {
      return {
        status: 'mismatch',
        rule: 'pattern',
        pattern: rule.pattern,
        actual: value,
        required,
        reason: `invalid regex: ${e.message}`
      };
    }
  }

  // enum: value must be one of the allowed values
  if (rule.enum !== undefined && Array.isArray(rule.enum)) {
    const matches = rule.enum.includes(value);
    return {
      status: matches ? 'match' : 'mismatch',
      rule: 'enum',
      enum: rule.enum,
      actual: value,
      required,
      reason: matches ? undefined : `value "${value}" not in enum [${rule.enum.join(', ')}]`
    };
  }

  // No constraint specified - just check existence (required was already handled)
  return {
    status: 'match',
    rule: 'exists',
    actual: value,
    required
  };
}

/**
 * Parse URL and extract query params as an object
 * Hash fragments are stripped (e.g., "page#" or "page#section" become "page")
 * @param {string} urlString - The URL to parse
 * @returns {{url: URL, params: Object<string, string>}}
 */
function parseUrlParams(urlString) {
  const url = new URL(urlString);
  // Strip hash fragment - we never want to match on it
  // This handles both "#section" and trailing "#" from <a href="#">
  url.hash = '';
  const params = {};
  for (const [key, value] of url.searchParams) {
    params[key] = value;
  }
  return { url, params };
}

/**
 * Check if two URLs match based on the given options
 * @param {string} tabUrl - The URL of an existing tab
 * @param {string} requestedUrl - The URL being requested
 * @param {MatchOptions} options - Matching options
 * @returns {MatchResult}
 */
function matchUrls(tabUrl, requestedUrl, options = {}) {
  const result = {
    matches: false,
    urlPattern: 'no-match',
    params: {},
    unmatchedParams: []
  };

  let tabParsed, requestedParsed;
  try {
    tabParsed = parseUrlParams(tabUrl);
    requestedParsed = parseUrlParams(requestedUrl);
  } catch (e) {
    result.reason = `Invalid URL: ${e.message}`;
    return result;
  }

  // Step 1: Match the URL pattern (path matching)
  const urlPatternMatches = matchUrlPattern(tabParsed.url, requestedParsed.url, options);
  if (!urlPatternMatches.matches) {
    result.reason = urlPatternMatches.reason || 'URL pattern does not match';
    return result;
  }
  result.urlPattern = 'matched';

  // Step 2: Match parameters based on options
  const paramRules = options.params || {};
  const unmatchedParamsMode = options.unmatchedParams || 'exact';

  // Get all unique param keys from both URLs
  const tabParams = tabParsed.params;
  const requestedParams = requestedParsed.params;
  const allParamKeys = new Set([
    ...Object.keys(tabParams),
    ...Object.keys(requestedParams),
    ...Object.keys(paramRules)
  ]);

  // For matchMode='params', only match specified params
  let paramsToMatch;
  if (options.matchMode === 'path') {
    // Path-only mode: ignore all params
    paramsToMatch = new Set();
  } else if (options.matchMode === 'params' && options.matchParams) {
    // Match only specified params
    paramsToMatch = new Set(options.matchParams);
  } else {
    // Match all params that have rules
    paramsToMatch = new Set(Object.keys(paramRules));
  }

  // Check each param rule
  for (const [paramName, rule] of Object.entries(paramRules)) {
    if (options.matchMode === 'path') continue; // Skip param matching in path mode

    const tabValue = tabParams[paramName] ?? null;
    const matchResult = matchParamValue(tabValue, rule);
    result.params[paramName] = matchResult;

    if (matchResult.status === 'mismatch') {
      result.reason = `param "${paramName}": ${matchResult.reason}`;
      return result;
    }
  }

  // Handle unmatched params (params in tab URL not in rules)
  const unmatchedInTab = [];
  for (const key of Object.keys(tabParams)) {
    if (!paramRules[key]) {
      unmatchedInTab.push(key);
    }
  }
  result.unmatchedParams = unmatchedInTab;

  // Apply unmatchedParams policy
  if (options.matchMode !== 'path') {
    switch (unmatchedParamsMode) {
      case 'reject':
        if (unmatchedInTab.length > 0) {
          result.reason = `tab has unexpected params: ${unmatchedInTab.join(', ')}`;
          return result;
        }
        break;

      case 'exact':
        // Tab must have same unmatched params as request
        const unmatchedInRequest = [];
        for (const key of Object.keys(requestedParams)) {
          if (!paramRules[key]) {
            unmatchedInRequest.push(key);
          }
        }

        // Check that unmatched params match exactly
        for (const key of unmatchedInTab) {
          if (requestedParams[key] !== tabParams[key]) {
            result.reason = `unmatched param "${key}" differs: tab="${tabParams[key]}", request="${requestedParams[key]}"`;
            return result;
          }
        }
        for (const key of unmatchedInRequest) {
          if (tabParams[key] !== requestedParams[key]) {
            result.reason = `unmatched param "${key}" differs: tab="${tabParams[key]}", request="${requestedParams[key]}"`;
            return result;
          }
        }
        break;

      case 'ignore':
        // Don't care about unmatched params
        break;
    }
  }

  result.matches = true;
  return result;
}

/**
 * Match URL pattern (origin + pathname)
 * @param {URL} tabUrl - The parsed tab URL
 * @param {URL} requestedUrl - The parsed requested URL
 * @param {MatchOptions} options - Matching options
 * @returns {{matches: boolean, reason?: string}}
 */
function matchUrlPattern(tabUrl, requestedUrl, options = {}) {
  // If explicit urlPattern is provided, use URLPattern API
  if (options.urlPattern) {
    try {
      // URLPattern API - use href without hash (hash already stripped in parseUrlParams)
      const pattern = new URLPattern(options.urlPattern);
      const matches = pattern.test(tabUrl.href);
      return {
        matches,
        reason: matches ? undefined : `tab URL doesn't match pattern "${options.urlPattern}"`
      };
    } catch (e) {
      // URLPattern not supported or invalid pattern
      // Fall back to simple matching
      console.warn('URLPattern error:', e.message, '- falling back to simple match');
    }
  }

  // Default: match origin + pathname (hash already stripped in parseUrlParams)
  const tabBase = tabUrl.origin + tabUrl.pathname.replace(/\/$/, '');
  const requestedBase = requestedUrl.origin + requestedUrl.pathname.replace(/\/$/, '');

  const matches = tabBase === requestedBase;
  return {
    matches,
    reason: matches ? undefined : `base URL differs: tab="${tabBase}", request="${requestedBase}"`
  };
}

/**
 * Find a matching tab from a list of tabs
 * @param {Array<{id: number, windowId: number, url: string}>} tabs - List of tabs
 * @param {string} requestedUrl - The URL being requested
 * @param {MatchOptions} options - Matching options
 * @returns {{tab: Object|null, matchResult: MatchResult|null}}
 */
function findMatchingTab(tabs, requestedUrl, options = {}) {
  for (const tab of tabs) {
    if (!tab.url) continue;

    const matchResult = matchUrls(tab.url, requestedUrl, options);
    if (matchResult.matches) {
      return { tab, matchResult };
    }
  }
  return { tab: null, matchResult: null };
}

// Export for use in background.js
// In browser extension context, we attach to globalThis
if (typeof globalThis !== 'undefined') {
  globalThis.UrlMatcher = {
    matchUrls,
    matchParamValue,
    findMatchingTab,
    parseUrlParams
  };
}
