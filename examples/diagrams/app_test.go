package main

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// canvases are the diagrams under v, and the colors they fill and stroke with.
func canvases(v *nsgotest.View) (ids []core.NodeID, colors map[core.Color]bool) {
	colors = map[core.Color]bool{}
	var visit func(*nsgotest.View)
	visit = func(v *nsgotest.View) {
		if v.Kind == nsgotest.KindCanvas {
			ids = append(ids, v.ID)
			for _, op := range v.Ops {
				if op.Kind == core.DrawFillColor || op.Kind == core.DrawStrokeColor {
					colors[op.Color] = true
				}
			}
		}
		for _, child := range v.Children {
			visit(child)
		}
	}
	visit(v)
	return ids, colors
}

// The document's diagrams draw in ui's palette, and changing the palette recolors them in place.
func TestDocumentDiagramsFollowThePalette(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(760, 1400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	check := func(p core.Palette) []core.NodeID {
		t.Helper()
		ids, colors := canvases(app.Find("id:document"))
		if len(ids) != 3 {
			t.Fatalf("the document has %d diagrams, want 3", len(ids))
		}
		for _, want := range []core.Color{p.Text, p.Surface, p.Border, p.Accent} {
			if !colors[want] {
				t.Errorf("the diagrams do not paint the palette's %v", want)
			}
		}
		return ids
	}
	before := check(core.DefaultTheme().Light)
	if os.Getenv("NSGO_TEST_TARGET") != "" {
		app.Screenshot("diagrams")
	}
	app.Press("id:palette")
	if after := check(warmTheme().Light); !slices.Equal(before, after) {
		t.Fatalf("changing the palette replaced the diagrams: %v, then %v", before, after)
	}
}

// A streamed reply shows its diagram as code until the block is complete, then draws it.
func TestReplyStreamsADiagramIn(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(760, 1400))
	app.Press("id:stream")
	app.WaitUntil(10*time.Second, func() bool { return app.Exists("text:flowchart TD") })
	if ids, _ := canvases(app.Find("id:reply")); len(ids) != 0 {
		t.Fatal("the reply draws its diagram before the block is complete")
	}
	app.WaitUntil(10*time.Second, func() bool { return app.Exists("text:The diagram draws once its block is complete.") })
	if ids, _ := canvases(app.Find("id:reply")); len(ids) != 1 {
		t.Errorf("the finished reply draws %d diagrams, want 1", len(ids))
	}
}
