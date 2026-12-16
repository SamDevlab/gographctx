package bench

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/roshankumar0036singh/gographctx/internal/config"
	"github.com/roshankumar0036singh/gographctx/internal/pipeline"
)

func TestLabCanonicalGraph(t *testing.T) {
	root := os.Getenv("LAB_CORPUS")
	out := os.Getenv("LAB_OUTPUT")
	if root == "" || out == "" {
		t.Skip("requires explicit lab corpus and output")
	}
	res, err := pipeline.IndexRepository(context.Background(), root, config.DefaultConfig(), pipeline.IndexOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	dump := func(name string, value any) {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var entries []json.RawMessage
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		lines := make([]string, 0, len(entries))
		for _, entry := range entries {
			lines = append(lines, string(entry))
		}
		slices.Sort(lines)
		f, err := os.Create(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range lines {
			if _, err := f.WriteString(line + "\n"); err != nil {
				f.Close()
				t.Fatal(err)
			}
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d records", name, len(lines))
	}
	dump("edges.jsonl", res.Graph.AllEdges())
	dump("callsites.jsonl", res.Graph.GetCallSites())
	stats, err := json.Marshal(res.Graph.Stats())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("GRAPH_STATS %s parse_errors=%d", stats, len(res.Errors))
	if err := os.WriteFile(filepath.Join(out, "stats.json"), stats, 0o600); err != nil {
		t.Fatal(err)
	}
}
