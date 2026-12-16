package lang_test

import (
	"strings"
	"testing"
)

func TestLabObjectDefaultPrecision(t *testing.T) {
	cases := []struct {
		name, module, caller, want string
	}{
		{"object_direct", "function save() {}; module.exports = {save};", "const api = require('./factory'); function run() { api(); }", ""},
		{"object_member", "function save() {}; module.exports = {save};", "const api = require('./factory'); function run() { api.save(); }", "factory::save"},
		{"object_destructured", "function save() {}; module.exports = {save};", "const {save} = require('./factory'); function run() { save(); }", "factory::save"},
		{"object_named_function", "module.exports = {save: function save() {}};", "const api = require('./factory'); function run() { api.save(); }", "factory::save"},
		{"object_named_competitor", "exports.other = function other() {}; module.exports = {};", "const api = require('./factory'); function run() { api(); }", ""},
		{"function_control", "function save() {}; module.exports = save;", "const api = require('./factory'); function run() { api(); }", "factory::save"},
		{"inline_control", "module.exports = function save() {};", "const api = require('./factory'); function run() { api(); }", "factory::default"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, results := runTSFilesTestHelper(t, t.TempDir(), map[string]string{"factory.js": tc.module, "app.js": tc.caller})
			var targets []string
			for _, call := range results["app.js"].Resolved {
				if strings.HasPrefix(call.TargetQName, "factory::") {
					targets = append(targets, call.TargetQName)
				}
			}
			match := len(targets) == 0 && tc.want == "" || len(targets) == 1 && targets[0] == tc.want
			t.Logf("OBJECT_DEFAULT case=%s expected=%q actual=%q match=%t", tc.name, tc.want, targets, match)
			if !match {
				t.Errorf("unexpected target: got %q, want %q", targets, tc.want)
			}
		})
	}
}
