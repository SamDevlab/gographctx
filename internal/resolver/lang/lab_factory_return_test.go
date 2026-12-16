package lang_test

import (
    "testing"
    "strings"
)

// Diagnostic only: each file contains one method invocation, so matching the
// qualified target cannot accidentally count a different invocation.
func TestLabCJSFactoryReturnMatrix(t *testing.T) {
    cases := []struct {
        name, module, entry, caller, want string
    }{
        {"direct_class", "class Store { save() {} }; module.exports = Store;", "", "const Store = require('./factory'); function run() { const s = new Store(); s.save(); }", "factory::Store::save"},
        {"factory_new", "class Store { save() {} }; function create() { return new Store(); }; module.exports = create;", "", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
        {"factory_barrel", "class Store { save() {} }; function create() { return new Store(); }; module.exports = create;", "module.exports = require('./factory');", "const create = require('./index'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
        {"factory_named_competitor", "exports.other = function other() {}; class Store { save() {} }; function create() { return new Store(); }; module.exports = create;", "", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::Store::save"},
        {"factory_object", "function save() {}; function create() { return {save}; }; module.exports = create;", "", "const create = require('./factory'); function run() { const s = create(); s.save(); }", "factory::save"},
        {"unknown_return", "class Store { save() {} }; function create() { return external(); }; module.exports = create;", "", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
        {"ambiguous_assignment", "class Store { save() {} }; function create() { return new Store(); }; module.exports = create; module.exports = {};", "", "const create = require('./factory'); function run() { const s = create(); s.save(); }", ""},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            files := map[string]string{"factory.js": tc.module, "app.js": tc.caller}
            if tc.entry != "" { files["index.js"] = tc.entry }
            _, results := runTSFilesTestHelper(t, t.TempDir(), files)
            var targets []string
            for _, call := range results["app.js"].Resolved {
                if strings.HasSuffix(call.TargetQName, "::save") { targets = append(targets, call.TargetQName) }
            }
            ok := len(targets) == 0 && tc.want == "" || len(targets) == 1 && targets[0] == tc.want
            t.Logf("FACTORY_DIAG case=%s expected=%q actual=%q match=%t", tc.name, tc.want, targets, ok)
        })
    }
}
