package main

import (
	"testing"
)

func TestParseParamSpec(t *testing.T) {
	tests := []struct {
		name     string
		spec     string
		wantName string
		wantRule map[string]any
		wantErr  bool
	}{
		{
			name:     "simple const (implicit)",
			spec:     "rapidView=831",
			wantName: "rapidView",
			wantRule: map[string]any{"const": "831"},
		},
		{
			name:     "explicit const",
			spec:     "rapidView:const=831",
			wantName: "rapidView",
			wantRule: map[string]any{"const": "831"},
		},
		{
			name:     "pattern",
			spec:     "issue:pattern=^[A-Z]+-\\d+$",
			wantName: "issue",
			wantRule: map[string]any{"pattern": "^[A-Z]+-\\d+$"},
		},
		{
			name:     "enum",
			spec:     "status:enum=open,closed,pending",
			wantName: "status",
			wantRule: map[string]any{"enum": []string{"open", "closed", "pending"}},
		},
		{
			name:     "optional only",
			spec:     "view:optional",
			wantName: "view",
			wantRule: map[string]any{"required": false},
		},
		{
			name:     "pattern with optional",
			spec:     "view:pattern=^\\w+$:optional",
			wantName: "view",
			wantRule: map[string]any{"pattern": "^\\w+$", "required": false},
		},
		{
			name:     "just param name",
			spec:     "id",
			wantName: "id",
			wantRule: map[string]any{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotRule, err := parseParamSpec(tt.spec)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseParamSpec() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotName != tt.wantName {
				t.Errorf("parseParamSpec() name = %v, want %v", gotName, tt.wantName)
			}

			// Compare rules
			for k, want := range tt.wantRule {
				got, ok := gotRule[k]
				if !ok {
					t.Errorf("parseParamSpec() missing key %s", k)
					continue
				}
				// Special handling for slices
				if wantSlice, ok := want.([]string); ok {
					gotSlice, ok := got.([]string)
					if !ok {
						t.Errorf("parseParamSpec() key %s: expected slice, got %T", k, got)
						continue
					}
					if len(gotSlice) != len(wantSlice) {
						t.Errorf("parseParamSpec() key %s: slice length %d, want %d", k, len(gotSlice), len(wantSlice))
						continue
					}
					for i, v := range wantSlice {
						if gotSlice[i] != v {
							t.Errorf("parseParamSpec() key %s[%d] = %v, want %v", k, i, gotSlice[i], v)
						}
					}
				} else if got != want {
					t.Errorf("parseParamSpec() key %s = %v, want %v", k, got, want)
				}
			}
		})
	}
}

func TestBuildMatchOptions(t *testing.T) {
	tests := []struct {
		name           string
		matchPath      bool
		matchParamsStr string
		ignoreUnlisted bool
		updateURL      bool
		newTab         bool
		paramRulesStr  string
		inlineParams   map[string]map[string]any
		wantNil        bool
		wantMatchMode  string
		wantOnMatch    string
	}{
		{
			name:    "no options returns nil",
			wantNil: true,
		},
		{
			name:          "match-path mode",
			matchPath:     true,
			wantMatchMode: "path",
		},
		{
			name:           "match-params mode",
			matchParamsStr: "id,name",
			wantMatchMode:  "params",
		},
		{
			name:        "update-url sets focus-update",
			updateURL:   true,
			wantOnMatch: "focus-update",
		},
		{
			name:        "new-tab sets open",
			newTab:      true,
			wantOnMatch: "open",
		},
		{
			name: "inline params",
			inlineParams: map[string]map[string]any{
				"id": {"const": "123"},
			},
			wantMatchMode: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildMatchOptions(
				tt.matchPath,
				tt.matchParamsStr,
				false, // matchExact
				tt.ignoreUnlisted,
				tt.updateURL,
				tt.newTab,
				tt.paramRulesStr,
				tt.inlineParams,
				"", // configFile
				"", // ruleName
				false, // autoRule
			)

			if tt.wantNil {
				if got != nil {
					t.Errorf("buildMatchOptions() = %v, want nil", got)
				}
				return
			}

			if got == nil {
				t.Errorf("buildMatchOptions() = nil, want non-nil")
				return
			}

			if tt.wantMatchMode != "" && got.MatchMode != tt.wantMatchMode {
				t.Errorf("buildMatchOptions().MatchMode = %v, want %v", got.MatchMode, tt.wantMatchMode)
			}

			if tt.wantOnMatch != "" && got.OnMatch != tt.wantOnMatch {
				t.Errorf("buildMatchOptions().OnMatch = %v, want %v", got.OnMatch, tt.wantOnMatch)
			}
		})
	}
}
