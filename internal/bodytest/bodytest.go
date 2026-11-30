// Package bodytest builds the decad bodies kinetograph's tests animate and
// checks their bounds. It imports "testing", so only test code may import it.
//
// The bodies come from the real decad producer (a sketch region extruded by
// decad.Extrude), never from a hand-written mesh.
package bodytest

import (
	"math"
	"testing"

	"github.com/lestrrat-3d/decad"
	"github.com/lestrrat-3d/r3"
	"github.com/lestrrat-3d/sketch"
	"github.com/lestrrat-3d/units"
)

// NewSketch returns an empty sketch on a fresh world's XY plane. It fails tb
// rather than returning an error.
func NewSketch(tb testing.TB) *sketch.Sketch {
	tb.Helper()

	w := sketch.NewWorld()
	s, err := w.CreateSketch(w.XY())
	if err != nil {
		tb.Fatalf("bodytest.NewSketch: creating a sketch on the XY plane failed: %v", err)
		return nil
	}
	return s
}

// SolveRegion solves s and returns its single valid closed region. It fails tb
// unless s solves to exactly one valid region. s MUST NOT be nil.
func SolveRegion(tb testing.TB, s *sketch.Sketch) *sketch.Profile {
	tb.Helper()

	if _, err := s.Solve(tb.Context()); err != nil {
		tb.Fatalf("bodytest.SolveRegion: solving the sketch failed: %v", err)
		return nil
	}

	var valid []*sketch.Profile
	for _, p := range s.Profiles() {
		if p.Valid {
			valid = append(valid, p)
		}
	}
	if len(valid) != 1 {
		tb.Fatalf("bodytest.SolveRegion: the sketch holds %d valid region(s), want exactly 1", len(valid))
		return nil
	}
	return valid[0]
}

// NewPrism extrudes p on s by height along the sketch plane's normal. doc, s
// and p MUST NOT be nil. It fails tb on an extrusion failure.
func NewPrism(tb testing.TB, doc *decad.Document, s *sketch.Sketch, p *sketch.Profile, height units.Value) *decad.Body {
	tb.Helper()

	body, err := decad.Extrude(doc, s, p, decad.Distance{D: height, Dir: decad.Along}).Do(tb.Context())
	if err != nil {
		tb.Fatalf("bodytest.NewPrism: extruding by %s failed: %v", height, err)
		return nil
	}
	return body
}

// NewBlock builds a rectangle on a fresh XY sketch between corners (x0, y0)
// and (x1, y1), in millimetres, and extrudes it by height.
func NewBlock(tb testing.TB, doc *decad.Document, x0, y0, x1, y1 float64, height units.Value) *decad.Body {
	tb.Helper()

	s := NewSketch(tb)
	rect := s.CreateRectangle(x0, y0, x1, y1)
	s.Fix(rect.A)
	return NewPrism(tb, doc, s, SolveRegion(tb, s), height)
}

// MeasuresBounds fails tb unless body's bounding box spans lo to hi. The
// slack is the box's own bound plus 1e-9 of the expected diagonal. body MUST
// NOT be nil.
func MeasuresBounds(tb testing.TB, body *decad.Body, lo, hi r3.Vec) {
	tb.Helper()

	box, err := body.Bounds()
	if err != nil {
		tb.Fatalf("reading bounds failed: %v", err)
		return
	}

	tol := box.Bound.Base() + 1e-9*hi.Sub(lo).Len()
	coords := []struct {
		name      string
		got, want float64
	}{
		{"min.X", box.Min.X, lo.X},
		{"min.Y", box.Min.Y, lo.Y},
		{"min.Z", box.Min.Z, lo.Z},
		{"max.X", box.Max.X, hi.X},
		{"max.Y", box.Max.Y, hi.Y},
		{"max.Z", box.Max.Z, hi.Z},
	}
	for _, c := range coords {
		if math.Abs(c.got-c.want) > tol {
			tb.Errorf("bounds %s is %v, want %v (slack %v)", c.name, c.got, c.want, tol)
		}
	}
}
