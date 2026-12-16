package lang_test

import (
	"strings"
	"testing"
)

func TestLabNullishReturnBranches(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"bare", "if (x) return; return new Store();", ""},
		{"null", "if (x) return null; return new Store();", ""},
		{"bare_last", "if (x) return new Store(); return;", ""},
		{"null_last", "if (x) return new Store(); return null;", ""},
		{"number_control", "if (x) return 1; return new Store();", ""},
		{"same_type_control", "if (x) return new Store(); return new Store();", "factory::Store::save"},
		{"single_type_control", "return new Store();", "factory::Store::save"},
		{"nested_function_control", "function nested() { return null; } return new Store();", "factory::Store::save"},
		{"null_only_control", "return null;", ""},
		{"bare_only_control", "return;", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, results := runTSFilesTestHelper(t, t.TempDir(), map[string]string{
				"factory.js": "class Store { save() {} }; function create(x) { " + tc.body + " }; module.exports = create;",
				"app.js":     "const create = require('./factory'); function run(x) { const s = create(x); s.save(); }",
			})
			var targets []string
			for _, call := range results["app.js"].Resolved {
				if strings.HasSuffix(call.TargetQName, "::save") {
					targets = append(targets, call.TargetQName)
				}
			}
			match := len(targets) == 0 && tc.want == "" || len(targets) == 1 && targets[0] == tc.want
			t.Logf("NULLISH_RETURN case=%s expected=%q actual=%q match=%t", tc.name, tc.want, targets, match)
			if !match {
				t.Errorf("unexpected target: got %q, want %q", targets, tc.want)
			}
		})
	}
}
