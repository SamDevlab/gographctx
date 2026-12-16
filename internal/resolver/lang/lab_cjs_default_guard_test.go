package lang_test

import (
	"strings"
	"testing"
)

func TestLabCJSNonidentifierDefaultGuard(t *testing.T) {
	cases := []struct {
		name, module, want string
	}{
		{"named_then_objects", "exports.other = function other() {}; module.exports = {}; module.exports = {};", ""},
		{"inline_then_object", "module.exports = function first() {}; module.exports = {};", ""},
		{"object_then_inline", "module.exports = {}; module.exports = function last() {};", ""},
		{"two_barrels", "module.exports = require('./first'); module.exports = require('./second');", ""},
		{"single_inline", "module.exports = function create() {};", "factory::default"},
		{"single_identifier", "function create() {}; module.exports = create;", "factory::create"},
		{"single_barrel", "module.exports = require('./first');", "first::create"},
		{"mixed_assignment", "function create() {}; module.exports = create; module.exports = {};", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, results := runTSFilesTestHelper(t, t.TempDir(), map[string]string{
				"factory.js": tc.module,
				"first.js":   "function create() {}; module.exports = create;",
				"second.js":  "function create() {}; module.exports = create;",
				"app.js":     "const load = require('./factory'); function run() { load(); }",
			})
			var targets []string
			for _, call := range results["app.js"].Resolved {
				if strings.HasPrefix(call.TargetQName, "factory::") || strings.HasPrefix(call.TargetQName, "first::") || strings.HasPrefix(call.TargetQName, "second::") {
					targets = append(targets, call.TargetQName)
				}
			}
			match := len(targets) == 0 && tc.want == "" || len(targets) == 1 && targets[0] == tc.want
			t.Logf("DEFAULT_GUARD case=%s expected=%q actual=%q match=%t", tc.name, tc.want, targets, match)
			if !match {
				t.Errorf("unexpected target: got %q, want %q", targets, tc.want)
			}
		})
	}
}
