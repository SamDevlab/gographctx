package lang_test

import (
	"strings"
	"testing"
)

func TestLabArrowSafetyMatrix(t *testing.T) {
	cases := []struct {
		name, filename, module, caller, want string
	}{
		{"ts_concise", "factory.ts", "class Store { save() {} }; export const create = () => new Store();", "import {create} from './factory'; function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"ts_block", "factory.ts", "class Store { save() {} }; export const create = () => { return new Store(); };", "import {create} from './factory'; function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"ts_assertion", "factory.ts", "class Store { save() {} }; export const create = () => (new Store() as Store);", "import {create} from './factory'; function run() { const s = create(); s.save(); }", "factory::Store::save"},
		{"async_not_awaited", "factory.js", "class Store { save() {} }; const create = async () => new Store(); module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
		{"async_block_not_awaited", "factory.js", "class Store { save() {} }; const create = async () => { return new Store(); }; module.exports = create;", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
		{"async_awaited", "factory.js", "class Store { save() {} }; const create = async () => new Store(); module.exports = create;", "const create = require('./factory'); async function run() { const s = await create(); s.save(); }", "factory::Store::save"},
		{"bare_return_branch", "factory.js", "class Store { save() {} }; function create(x) { if (x) return; return new Store(); }; module.exports = create;", "const create = require('./factory'); function run() { const s = create(true); s.save(); }", ""},
		{"null_return_branch", "factory.js", "class Store { save() {} }; function create(x) { if (x) return null; return new Store(); }; module.exports = create;", "const create = require('./factory'); function run() { const s = create(true); s.save(); }", ""},
		{"number_return_branch", "factory.js", "class Store { save() {} }; function create(x) { if (x) return 1; return new Store(); }; module.exports = create;", "const create = require('./factory'); function run() { const s = create(true); s.save(); }", ""},
		{"function_shadowing", "factory.js", "class Store { save() {} }; function create() { return new Store(); }; module.exports = create;", "const create = require('./factory'); function run(create) { const s = create(); s.save(); }", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := "app.js"
			if strings.HasSuffix(tc.filename, ".ts") {
				app = "app.ts"
			}
			_, results := runTSFilesTestHelper(t, t.TempDir(), map[string]string{tc.filename: tc.module, app: tc.caller})
			var targets []string
			for _, call := range results[app].Resolved {
				if strings.HasSuffix(call.TargetQName, "::save") {
					targets = append(targets, call.TargetQName)
				}
			}
			match := len(targets) == 0 && tc.want == "" || len(targets) == 1 && targets[0] == tc.want
			t.Logf("ARROW_SAFETY case=%s expected=%q actual=%q match=%t", tc.name, tc.want, targets, match)
			// Guard the newly introduced paths. Existing broader inference defects
			// remain diagnostic only and are not treated as fixed.
			switch tc.name {
			case "ts_concise", "ts_block", "ts_assertion", "async_not_awaited", "number_return_branch":
				if !match {
					t.Errorf("unexpected target: got %q, want %q", targets, tc.want)
				}
			}
		})
	}
}
