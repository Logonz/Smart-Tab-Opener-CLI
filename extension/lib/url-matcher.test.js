/**
 * Unit tests for url-matcher.js
 * Run with: node url-matcher.test.js
 */

// Mock globalThis for Node.js environment
if (typeof globalThis === 'undefined') {
  global.globalThis = global;
}

// Load the module
require('./url-matcher.js');

const { matchUrls, matchParamValue, findMatchingTab, parseUrlParams } = globalThis.UrlMatcher;

// Simple test framework
let passed = 0;
let failed = 0;

function test(name, fn) {
  try {
    fn();
    console.log(`  PASS: ${name}`);
    passed++;
  } catch (e) {
    console.log(`  FAIL: ${name}`);
    console.log(`        ${e.message}`);
    failed++;
  }
}

function assert(condition, message) {
  if (!condition) {
    throw new Error(message || 'Assertion failed');
  }
}

function assertEqual(actual, expected, message) {
  if (actual !== expected) {
    throw new Error(message || `Expected ${expected}, got ${actual}`);
  }
}

// Tests
console.log('\n=== matchParamValue tests ===\n');

test('const match - exact value', () => {
  const result = matchParamValue('831', { const: '831' });
  assertEqual(result.status, 'match');
  assertEqual(result.rule, 'const');
});

test('const mismatch - different value', () => {
  const result = matchParamValue('999', { const: '831' });
  assertEqual(result.status, 'mismatch');
});

test('pattern match - valid regex', () => {
  const result = matchParamValue('PRD-123', { pattern: '^[A-Z]+-\\d+$' });
  assertEqual(result.status, 'match');
  assertEqual(result.rule, 'pattern');
});

test('pattern mismatch - invalid value', () => {
  const result = matchParamValue('invalid', { pattern: '^[A-Z]+-\\d+$' });
  assertEqual(result.status, 'mismatch');
});

test('enum match - value in list', () => {
  const result = matchParamValue('open', { enum: ['open', 'closed', 'pending'] });
  assertEqual(result.status, 'match');
  assertEqual(result.rule, 'enum');
});

test('enum mismatch - value not in list', () => {
  const result = matchParamValue('unknown', { enum: ['open', 'closed'] });
  assertEqual(result.status, 'mismatch');
});

test('required param missing', () => {
  const result = matchParamValue(null, { const: '123', required: true });
  assertEqual(result.status, 'mismatch');
});

test('optional param missing', () => {
  const result = matchParamValue(null, { const: '123', required: false });
  assertEqual(result.status, 'absent');
});

test('optional param present', () => {
  const result = matchParamValue('123', { const: '123', required: false });
  assertEqual(result.status, 'match');
});

console.log('\n=== matchUrls tests ===\n');

test('exact match - same URL', () => {
  const result = matchUrls(
    'https://example.com/page?id=123',
    'https://example.com/page?id=123'
  );
  assert(result.matches, 'Should match identical URLs');
});

test('exact match - different query params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123',
    'https://example.com/page?id=456'
  );
  assert(!result.matches, 'Should not match different params with exact mode');
});

test('path-only match - ignores all params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123&view=detail',
    'https://example.com/page?id=456&other=stuff',
    { matchMode: 'path' }
  );
  assert(result.matches, 'Should match when matchMode is path');
});

test('path-only match - different paths', () => {
  const result = matchUrls(
    'https://example.com/page1',
    'https://example.com/page2',
    { matchMode: 'path' }
  );
  assert(!result.matches, 'Should not match different paths');
});

test('param rules - const match', () => {
  const result = matchUrls(
    'https://example.com/page?id=123&extra=foo',
    'https://example.com/page?id=123',
    {
      params: { id: { const: '123' } },
      unmatchedParams: 'ignore'
    }
  );
  assert(result.matches, 'Should match with const param rule');
});

test('param rules - const mismatch', () => {
  const result = matchUrls(
    'https://example.com/page?id=999',
    'https://example.com/page?id=123',
    {
      params: { id: { const: '123' } },
      unmatchedParams: 'ignore'
    }
  );
  assert(!result.matches, 'Should not match wrong param value');
});

test('param rules - pattern match', () => {
  const result = matchUrls(
    'https://example.com/page?issue=PRD-123',
    'https://example.com/page?issue=PRD-456',
    {
      params: { issue: { pattern: '^[A-Z]+-\\d+$' } },
      unmatchedParams: 'ignore'
    }
  );
  assert(result.matches, 'Should match with pattern rule');
});

test('unmatchedParams ignore - allows extra params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123&extra=foo&another=bar',
    'https://example.com/page?id=123',
    {
      params: { id: { const: '123' } },
      unmatchedParams: 'ignore'
    }
  );
  assert(result.matches, 'Should allow extra params with ignore mode');
});

test('unmatchedParams exact - requires same unmatched params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123&view=detail',
    'https://example.com/page?id=123&view=list',
    {
      params: { id: { const: '123' } },
      unmatchedParams: 'exact'
    }
  );
  assert(!result.matches, 'Should not match with different unmatched params');
});

test('unmatchedParams reject - fails with extra params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123&extra=foo',
    'https://example.com/page?id=123',
    {
      params: { id: { const: '123' } },
      unmatchedParams: 'reject'
    }
  );
  assert(!result.matches, 'Should reject tabs with extra params');
});

test('optional param - matches when absent', () => {
  const result = matchUrls(
    'https://example.com/page?id=123',
    'https://example.com/page?id=123&view=detail',
    {
      params: {
        id: { const: '123' },
        view: { pattern: '^\\w+$', required: false }
      },
      unmatchedParams: 'ignore'
    }
  );
  assert(result.matches, 'Should match when optional param is absent');
});

test('optional param - matches when present and valid', () => {
  const result = matchUrls(
    'https://example.com/page?id=123&view=detail',
    'https://example.com/page?id=123',
    {
      params: {
        id: { const: '123' },
        view: { pattern: '^\\w+$', required: false }
      },
      unmatchedParams: 'ignore'
    }
  );
  assert(result.matches, 'Should match when optional param is present and valid');
});

console.log('\n=== Hash fragment handling tests ===\n');

test('trailing hash is ignored', () => {
  const result = matchUrls(
    'https://example.com/page#',
    'https://example.com/page'
  );
  assert(result.matches, 'Should match when tab has trailing #');
});

test('hash fragment is ignored', () => {
  const result = matchUrls(
    'https://example.com/page#section',
    'https://example.com/page'
  );
  assert(result.matches, 'Should match ignoring hash fragment');
});

test('both have different hash fragments', () => {
  const result = matchUrls(
    'https://example.com/page#section1',
    'https://example.com/page#section2'
  );
  assert(result.matches, 'Should match when both have different hashes');
});

test('hash with query params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123#section',
    'https://example.com/page?id=123'
  );
  assert(result.matches, 'Should match with query params and hash');
});

test('trailing hash with query params', () => {
  const result = matchUrls(
    'https://example.com/page?id=123#',
    'https://example.com/page?id=123'
  );
  assert(result.matches, 'Should match with query params and trailing #');
});

console.log('\n=== findMatchingTab tests ===\n');

test('finds matching tab', () => {
  const tabs = [
    { id: 1, windowId: 1, url: 'https://other.com/' },
    { id: 2, windowId: 1, url: 'https://example.com/page?id=123' },
    { id: 3, windowId: 1, url: 'https://another.com/' },
  ];
  const { tab, matchResult } = findMatchingTab(tabs, 'https://example.com/page?id=123');
  assertEqual(tab.id, 2, 'Should find tab with id 2');
  assert(matchResult.matches, 'Should have matching result');
});

test('returns null when no match', () => {
  const tabs = [
    { id: 1, windowId: 1, url: 'https://other.com/' },
  ];
  const { tab, matchResult } = findMatchingTab(tabs, 'https://example.com/page');
  assertEqual(tab, null, 'Should return null when no match');
});

// Summary
console.log('\n=== Summary ===\n');
console.log(`Passed: ${passed}`);
console.log(`Failed: ${failed}`);
console.log('');

if (failed > 0) {
  process.exit(1);
}
