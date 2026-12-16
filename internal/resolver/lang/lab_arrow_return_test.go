package lang_test

import (
	"strings"
	"testing"
)

func TestLabConciseArrowReturn(t *testing.T) {
	cases := []struct {
		name, module, caller, want string
	}{
		{"concise_constructor", "class Store { save() {} }; const create = () => new Store(); module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"parenthesized_constructor", "class Store { save() {} }; const create = () => (new Store()); module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"concise_call", "class Store { save() {} }; function build() { return new Store(); }; const create = () => build(); module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"block_control", "class Store { save() {} }; const create = () => { return new Store(); }; module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"unknown_control", "class Store { save() {} }; const create = () => unknown(); module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
		{"nested_function_control", "class Store { save() {} }; const create = () => () => { return new Store(); }; module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
		{"conditional_control", "class Store { save() {} }; const create = x => x ? new Store() : null; module.exports = create;", "const create = require('./factory'); function run() { const s = create(true); s.save(); }", ""},
		{"object_control", "class Store { save() {} }; const create = () => ({x: new Store()}); module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, results := runTSFilesTestHelper(t, t.TempDir(), map[string]string{"factory.js": tc.module, "app.js": tc.caller})
			var targets []string
			for _, call := range results["app.js"].Resolved {
				if strings.HasSuffix(call.TargetQName, "::save") {
					targets = append(targets, call.TargetQName)
				}
			}
			match := len(targets) == 0 && tc.want == "" || len(targets) == 1 && targets[0] == tc.want
			t.Logf("ARROW_RETURN case=%s expected=%q actual=%q match=%t", tc.name, tc.want, targets, match)
			if !match {
				t.Errorf("unexpected target: got %q, want %q", targets, tc.want)
			}
		})
	}
}
