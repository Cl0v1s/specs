package bpmn

import (
	"encoding/xml"
	"os"
	"slices"
	"strings"
	"testing"
)

type drawing struct {
	Shapes []struct {
		Element string `xml:"bpmnElement,attr"`
		Bounds  bounds `xml:"Bounds"`
		Label   *struct {
			Bounds bounds `xml:"Bounds"`
		} `xml:"BPMNLabel"`
	} `xml:"BPMNDiagram>BPMNPlane>BPMNShape"`
	Edges []struct {
		Element   string  `xml:"bpmnElement,attr"`
		Waypoints []point `xml:"waypoint"`
	} `xml:"BPMNDiagram>BPMNPlane>BPMNEdge"`
}

func draw(t *testing.T, facts string) (drawing, map[string]bounds) {
	t.Helper()
	out, err := generate(t, facts)
	if err != nil {
		t.Fatal(err)
	}
	var d drawing
	if err := xml.Unmarshal([]byte(out), &d); err != nil {
		t.Fatal(err)
	}
	boxes := map[string]bounds{}
	for _, s := range d.Shapes {
		boxes[s.Element] = s.Bounds
	}
	return d, boxes
}

func example(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../examples/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLanesFollowTheFacts(t *testing.T) {
	_, boxes := draw(t, `pool(p). lane(z). lane(a). memberOf(p, z). memberOf(p, a).
		node(s). node(e). memberOf(z, s). memberOf(a, e). link(s, e).`)
	if boxes["z"].Y > boxes["a"].Y {
		t.Error("the first lane is not at the top")
	}
}

func TestDataIsNextToItsUser(t *testing.T) {
	_, boxes := draw(t, `node(s). task(a). task(b). node(e). dataObject(d). link(s, a). link(a, b). link(b, e). link(d, b).`)
	if boxes["d"].center().X != boxes["b"].center().X {
		t.Error("the data is not in the column of the task that reads it")
	}
}

func TestBranchesLeaveFromDifferentSides(t *testing.T) {
	d, boxes := draw(t, `node(s). xor(x). task(a). task(b). task(c). link(s, x). link(x, a). link(x, b). link(x, c).
		node(e). link(a, e). link(b, e). link(c, e).`)
	starts := map[point]bool{}
	for _, e := range d.Edges {
		for side := range steps {
			if e.Waypoints[0] == boxes["x"].port(side) {
				starts[e.Waypoints[0]] = true
			}
		}
	}
	if len(starts) != 3 {
		t.Errorf("3 branches leave from %d sides", len(starts))
	}
}

func TestLinksAvoidNodes(t *testing.T) {
	for name, facts := range map[string]string{
		"full": fullExample, "simple.pl": example(t, "simple.pl"), "facts.pl": example(t, "facts.pl"), "events.pl": example(t, "events.pl"),
	} {
		d, _ := draw(t, facts)
		var containers []string
		for _, line := range strings.Split(strings.ReplaceAll(facts, ". ", ".\n"), "\n") {
			line = strings.TrimSpace(line)
			for _, kind := range []string{"pool(", "lane("} {
				if rest, ok := strings.CutPrefix(line, kind); ok {
					containers = append(containers, rest[:strings.Index(rest, ")")])
				}
			}
		}
		for _, e := range d.Edges {
			for i := 1; i < len(e.Waypoints); i++ {
				a, b := e.Waypoints[i-1], e.Waypoints[i]
				if a.X != b.X && a.Y != b.Y {
					t.Errorf("%s: %s is not made of straight lines", name, e.Element)
				}
				for _, s := range d.Shapes {
					if !slices.Contains(containers, s.Element) && s.Bounds.grow(-2).overlaps(segment(a, b)) {
						t.Errorf("%s: %s goes through %s", name, e.Element, s.Element)
					}
				}
			}
		}
	}
}

func TestLabelsDoNotOverlap(t *testing.T) {
	d, _ := draw(t, example(t, "simple.pl"))
	var labels []bounds
	for _, s := range d.Shapes {
		if s.Label == nil {
			continue
		}
		if slices.ContainsFunc(labels, s.Label.Bounds.overlaps) {
			t.Errorf("the label of %s hides another one", s.Element)
		}
		labels = append(labels, s.Label.Bounds)
	}
	if len(labels) != 4 {
		t.Errorf("got %d labels, want 4", len(labels))
	}
}
