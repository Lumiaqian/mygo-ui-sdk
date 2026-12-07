package uitest

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type ClipKind string

const (
	ClipHidden    ClipKind = "hidden"
	ClipShrunk    ClipKind = "shrunk"
	ClipTruncated ClipKind = "truncated"
)

// ClipTarget identifies a node in accessibility order when a label repeats.
type ClipTarget struct {
	Role       ui.AccessRole
	Name       string
	Occurrence int // zero-based among nodes of the same role and name
}

// ClipProbe checks a retained element's text, including text inside a control
// which accessibility exposes as a single node. Get the reader once in the
// view with Element.Truncated().
type ClipProbe struct {
	Target    ClipTarget
	Truncated ui.Reader[bool]
}

type ClipOptions struct {
	// Viewport is the live size in DIPs. Set it to enable Resize-based
	// comparison when CheckNoClip is called with no reference tester.
	Viewport  ui.Size
	Reference ui.Size // default: twice Viewport on both axes

	// IgnoreClip exempts exact targets, such as rows intentionally below a
	// scroll viewport. AllowTruncation exempts only an intentional ellipsis.
	IgnoreClip      []ClipTarget
	AllowTruncation []ClipTarget
	Text            []ClipProbe
}

type ClipFinding struct {
	Kind    ClipKind
	Target  ClipTarget
	Visible ui.Rect
	Wanted  ui.Rect
}

func (f ClipFinding) String() string {
	return fmt.Sprintf("%s: %q (role=%d index=%d) visible=%+v wanted=%+v",
		f.Kind, f.Target.Name, f.Target.Role, f.Target.Occurrence, f.Visible, f.Wanted)
}

type clipNode struct {
	target ClipTarget
	seen   ui.AccessInfo
	full   ui.Rect
}

func clipNodes(t *ui.Tester) []clipNode {
	visible := t.AccessAll()
	fullByName := make(map[ClipTarget][]ui.Rect)
	for _, n := range t.Access().Nodes {
		if n.Label != "" {
			key := ClipTarget{Role: n.Role, Name: n.Label}
			b := n.Bounds
			fullByName[key] = append(fullByName[key], ui.Rect{X: float32(b.X), Y: float32(b.Y), W: float32(b.W), H: float32(b.H)})
		}
	}
	counts := make(map[ClipTarget]int)
	nodes := make([]clipNode, 0, len(visible))
	for _, n := range visible {
		if n.Name == "" {
			continue
		}
		target := ClipTarget{Role: n.Role, Name: n.Name}
		occurrence := counts[target]
		counts[target]++
		if !(InteractiveRole(n.Role) || n.Focusable || n.Role == ui.RoleText || n.Role == ui.RoleHeading) {
			continue
		}
		boxes := fullByName[target]
		target.Occurrence = occurrence
		node := clipNode{target: target, seen: n, full: n.Bounds}
		// AccessAll describes the visible intersection. The same tree's
		// public native nodes describe the box before that intersection.
		if occurrence < len(boxes) {
			node.full = boxes[occurrence]
		}
		nodes = append(nodes, node)
	}
	return nodes
}

// CheckNoClip inspects a settled viewport and, if provided, a settled
// expanded reference in the same state. Without a reference tester, giving
// Viewport measures the mounted view at an expanded size and restores it.
// Responsive reflow/shrinking is allowed when the laid-out box is visible;
// pass Element.Truncated readers to also detect ellipsis and cut glyphs.
func CheckNoClip(viewport, unconstrained *ui.Tester, opts ClipOptions) []ClipFinding {
	current := clipNodes(viewport)
	var findings []ClipFinding
	for _, probe := range opts.Text {
		if probe.Truncated != nil && probe.Truncated.Peek() && !slices.Contains(opts.AllowTruncation, probe.Target) {
			findings = append(findings, ClipFinding{Kind: ClipTruncated, Target: probe.Target})
		}
	}

	var reference []clipNode
	if unconstrained != nil {
		reference = clipNodes(unconstrained)
	} else if opts.Viewport.Width > 0 && opts.Viewport.Height > 0 {
		w, h := opts.Reference.Width, opts.Reference.Height
		if w <= 0 {
			w = opts.Viewport.Width * 2
		}
		if h <= 0 {
			h = opts.Viewport.Height * 2
		}
		viewport.Resize(max(w, opts.Viewport.Width), max(h, opts.Viewport.Height))
		settleLayout(viewport)
		reference = clipNodes(viewport)
		viewport.Resize(opts.Viewport.Width, opts.Viewport.Height)
		settleLayout(viewport)
	}
	original := make(map[ClipTarget]clipNode, len(current))
	for _, n := range current {
		original[n.target] = n
		if slices.Contains(opts.IgnoreClip, n.target) {
			continue
		}
		b := n.seen.Bounds
		if n.full.W > 1 && n.full.H > 1 && (n.seen.Offscreen || b.W <= 0 || b.H <= 0) {
			findings = append(findings, ClipFinding{ClipHidden, n.target, b, n.full})
		} else if b.W+1 < n.full.W || b.H+1 < n.full.H {
			findings = append(findings, ClipFinding{ClipShrunk, n.target, b, n.full})
		}
	}
	for _, ref := range reference {
		if ref.seen.Offscreen || ref.seen.Bounds.W <= 1 || ref.seen.Bounds.H <= 1 || slices.Contains(opts.IgnoreClip, ref.target) {
			continue
		}
		node, ok := original[ref.target]
		if !ok || node.full.W <= 0 || node.full.H <= 0 {
			findings = append(findings, ClipFinding{ClipHidden, ref.target, node.seen.Bounds, ref.seen.Bounds})
		}
	}
	return findings
}

func AssertNoClip(t testing.TB, viewport, unconstrained *ui.Tester, opts ClipOptions) {
	t.Helper()
	for _, finding := range CheckNoClip(viewport, unconstrained, opts) {
		t.Error(finding)
	}
}

func settleLayout(t *ui.Tester) {
	t.Frame()
	t.Advance(time.Second)
	t.Frame()
}
