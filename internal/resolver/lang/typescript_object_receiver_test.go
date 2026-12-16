package lang_test

import (
	"testing"

	"github.com/roshankumar0036singh/gographctx/internal/graph"
	"github.com/roshankumar0036singh/gographctx/internal/resolver"
)

func TestJSAssignedObjectSelfCalls(t *testing.T) {
	_, results := runTSFilesTestHelper(t, t.TempDir(), map[string]string{
		"objects.js": `
const primary = {};
const secondary = {};
primary.run = function run() { return 1; };
primary.work = function work() { return this.run(); };
secondary.probe = function probe() { return this.run(); };
function unrelated() { return this.run(); }
primary.alias = function alias() { const self = this; return self.run(); };
secondary.aliasProbe = function aliasProbe() { const self = this; return self.run(); };
primary.arrow = () => this.run();
primary.sibling = function sibling() { return this.free(); };
function free() { return 2; }
module.exports = {primary, secondary, unrelated};
`,
	})
	fr := results["objects.js"]
	if fr == nil {
		t.Fatal("missing objects.js resolution")
	}
	for _, tc := range []struct {
		caller, expr string
		wantEdge     bool
	}{
		{"work", "this.run", true},
		{"alias", "self.run", true},
		{"probe", "this.run", false},
		{"aliasProbe", "self.run", false},
		{"unrelated", "this.run", false},
		{"arrow", "this.run", false},
		{"sibling", "this.free", false},
	} {
		t.Run(tc.caller, func(t *testing.T) {
			caller := "objects::" + tc.caller
			seen := 0
			for _, c := range fr.Resolved {
				if c.CallerQName != caller {
					continue
				}
				seen++
				if !tc.wantEdge || c.TargetQName != "objects::run" || c.Tier != resolver.TierSelf || c.EdgeKind != graph.EdgeCalls {
					t.Errorf("unexpected edge from %s to %s (%v)", caller, c.TargetQName, c.Tier)
				}
			}
			for _, c := range fr.Unresolved {
				if c.CallerQName != caller {
					continue
				}
				seen++
				if tc.wantEdge || c.CalleeExpr != tc.expr || c.Status != graph.CallStatusUnresolved {
					t.Errorf("unexpected unresolved call: %+v", c)
				}
			}
			if seen != 1 {
				t.Errorf("got %d observations for %s, want 1", seen, caller)
			}
		})
	}
}
