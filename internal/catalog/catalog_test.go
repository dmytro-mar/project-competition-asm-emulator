package catalog_test

import (
	"strings"
	"testing"

	"github.com/dmytro-mar/project-competition/internal/catalog"
)

func TestCatalogLoads(t *testing.T) {
	parts, err := catalog.All()
	if err != nil {
		t.Fatal(err)
	}

	if n := len(parts); n < 8 || n > 12 {
		t.Fatalf("%d parts, want 8-12", n)
	}

	kinds := map[catalog.Kind]int{}
	for _, p := range parts {
		kinds[p.Kind]++
	}

	for _, k := range catalog.Kinds {
		if kinds[k] < 2 {
			t.Errorf("%d %s parts, want an upgrade path", kinds[k], k)
		}
	}
}

func TestParseRejectsBadCatalogs(t *testing.T) {
	const starters = `{"id":"c","kind":"cpu","name":"C","description":"d","price":0,"clockHz":1},
		{"id":"r","kind":"ram","name":"R","description":"d","price":0,"words":1},
		{"id":"m","kind":"monitor","name":"M","description":"d","price":0,"display":"text"}`

	for _, tc := range []struct{ extra, want string }{
		{`{"id":"c2","kind":"cpu","name":"C2","description":"d","price":0,"clockHz":2}`, "cpu needs exactly one starter part, found 2"},
		{`{"id":"c","kind":"cpu","name":"C","description":"d","price":5,"requires":"c","clockHz":1}`, "listed twice"},
		{`{"id":"x","kind":"gpu","name":"X","description":"d","price":1,"requires":"c","clockHz":1}`, `unknown kind "gpu"`},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":1,"requires":"c"}`, "exactly one effect"},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":1,"requires":"c","clockHz":1,"words":2}`, "exactly one effect"},
		{`{"id":"x","kind":"ram","name":"X","description":"d","price":1,"requires":"r","words":99999}`, "ram needs words"},
		{`{"id":"x","kind":"monitor","name":"X","description":"d","price":1,"requires":"m","display":"3d"}`, "display text, mono or colour"},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":1,"requires":"nope","clockHz":1}`, `unknown part "nope"`},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":1,"requires":"r","clockHz":1}`, "which is a ram"},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":1,"requires":"y","clockHz":1},
		  {"id":"y","kind":"cpu","name":"Y","description":"d","price":1,"requires":"x","clockHz":2}`, "loop"},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":-1,"requires":"c","clockHz":1}`, "negative price"},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":3,"clockHz":1}`, "must be a free starter"},
		{`{"id":"x","kind":"cpu","name":"X","description":"d","price":1,"requires":"c","clockHz":1,"colour":"red"}`, "unknown field"},
	} {
		_, err := catalog.Parse([]byte(`{"parts":[` + starters + "," + tc.extra + `]}`))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("with %s: err = %v, want it to mention %q", tc.extra, err, tc.want)
		}
	}

	if _, err := catalog.Parse([]byte(`{"parts":[` + starters + `]}`)); err != nil {
		t.Fatalf("the starters alone: %v", err)
	}

	_, err := catalog.Parse([]byte(`{"parts":[{"id":"r","kind":"ram","name":"R","description":"d","price":0,"words":1}]}`))
	if err == nil || !strings.Contains(err.Error(), "cpu needs exactly one starter part, found 0") {
		t.Errorf("no cpu: err = %v", err)
	}
}

func TestAssembleMapsPartsToTheirEffects(t *testing.T) {
	b, err := catalog.Assemble([]string{"monitor-mono", "cpu-10khz", "ram-8k"})
	if err != nil {
		t.Fatal(err)
	}

	want := catalog.Build{ClockHz: 10_000, RAMWords: 8192, Display: catalog.Mono}
	if b != want {
		t.Fatalf("build = %+v, want %+v", b, want)
	}
}

func TestAssembleRejectsBadBuilds(t *testing.T) {
	for _, tc := range []struct {
		ids  []string
		want string
	}{
		{[]string{"cpu-1khz", "ram-4k"}, "no monitor installed"},
		{[]string{"cpu-1khz", "cpu-1mhz", "ram-4k", "monitor-text"}, "two cpu parts"},
		{[]string{"cpu-1khz", "ram-4k", "monitor-text", "gpu-9000"}, `unknown part "gpu-9000"`},
	} {
		if _, err := catalog.Assemble(tc.ids); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Assemble(%v) err = %v, want it to mention %q", tc.ids, err, tc.want)
		}
	}
}
