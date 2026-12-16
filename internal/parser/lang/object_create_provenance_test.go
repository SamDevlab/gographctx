package lang

import (
	"context"
	"testing"

	"github.com/roshankumar0036singh/gographctx/internal/parser"
	"github.com/roshankumar0036singh/gographctx/internal/parser/treesitter"
)

func TestObjectCreateArgumentProvenance(t *testing.T) {
	mgr, err := treesitter.NewManager()
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	reg := parser.NewRegistry()
	if _, err := RegisterJavaScript(reg, mgr); err != nil {
		t.Fatal(err)
	}
	src := []byte(`class Worker { run() {} }
function probe(Object, unknown) {
    const known = Object.create(Worker.prototype);
    const dynamic = Object.create(unknown);
    const empty = Object.create(null);
    const descriptor = Object.create(Worker.prototype, {});
    const unrelated = other.create(Worker.prototype);
    const ordinary = new Worker();
    const optional = Object?.create(Worker.prototype);
    return known.run();
}`)
	pf, err := reg.ParseFile(context.Background(), "provenance.js", src)
	if err != nil || pf == nil || pf.HasErrors() {
		t.Fatalf("parse: %v, %+v", err, pf)
	}
	want := map[string]string{
		"known": "Worker.prototype", "dynamic": "unknown", "empty": "null",
		"descriptor": "", "unrelated": "", "ordinary": "", "optional": "",
	}
	got := map[string]string{}
	for _, lv := range pf.LocalVars {
		if _, ok := want[lv.Name]; ok {
			got[lv.Name] = lv.InitObjectCreateArg
		}
	}
	for name, expected := range want {
		if actual, ok := got[name]; !ok || actual != expected {
			t.Errorf("%s: got %q (present=%v), want %q", name, actual, ok, expected)
		}
	}
}
