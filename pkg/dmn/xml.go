package dmn

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
)

/* XML document. Field order follows the sequences of the DMN 1.3 schema. */

type xmlDefinitions struct {
	XMLName   xml.Name       `xml:"definitions"`
	Xmlns     string         `xml:"xmlns,attr"`
	Dmndi     string         `xml:"xmlns:dmndi,attr"`
	Dc        string         `xml:"xmlns:dc,attr"`
	Di        string         `xml:"xmlns:di,attr"`
	Id        string         `xml:"id,attr"`
	Name      string         `xml:"name,attr"`
	Namespace string         `xml:"namespace,attr"`
	Decisions []xmlDecision  `xml:"decision"`
	Inputs    []xmlInputData `xml:"inputData"`
	Notes     []xmlNote      `xml:"textAnnotation"`
	Links     []xmlLink      `xml:"association"`
	Diagram   xmlDI          `xml:"dmndi:DMNDI"`
}

type xmlDecision struct {
	Id           string           `xml:"id,attr"`
	Name         string           `xml:"name,attr"`
	Label        string           `xml:"label,attr"`
	Description  string           `xml:"description,omitempty"`
	Requirements []xmlRequirement `xml:"informationRequirement"`
	Table        xmlTable         `xml:"decisionTable"`
}

type xmlInputData struct {
	Id          string `xml:"id,attr"`
	Name        string `xml:"name,attr"`
	Label       string `xml:"label,attr"`
	Description string `xml:"description,omitempty"`
}

type xmlNote struct {
	Id   string `xml:"id,attr"`
	Text string `xml:"text"`
}

type xmlLink struct {
	Id     string  `xml:"id,attr"`
	Source xmlHref `xml:"sourceRef"`
	Target xmlHref `xml:"targetRef"`
}

type xmlRequirement struct {
	Id       string   `xml:"id,attr"`
	Decision *xmlHref `xml:"requiredDecision"`
	Input    *xmlHref `xml:"requiredInput"`
}

type xmlHref struct {
	Href string `xml:"href,attr"`
}

type xmlTable struct {
	Id        string      `xml:"id,attr"`
	HitPolicy string      `xml:"hitPolicy,attr"`
	Inputs    []xmlInput  `xml:"input"`
	Outputs   []xmlOutput `xml:"output"`
	Rules     []xmlRule   `xml:"rule"`
}

type xmlInput struct {
	Id         string        `xml:"id,attr"`
	Expression xmlExpression `xml:"inputExpression"`
}

type xmlExpression struct {
	Id      string `xml:"id,attr"`
	TypeRef string `xml:"typeRef,attr"`
	Text    string `xml:"text"`
}

type xmlOutput struct {
	Id      string `xml:"id,attr"`
	Name    string `xml:"name,attr"`
	TypeRef string `xml:"typeRef,attr"`
}

type xmlRule struct {
	Id      string     `xml:"id,attr"`
	Body    string     `xml:"description,omitempty"`
	Inputs  []xmlEntry `xml:"inputEntry"`
	Outputs []xmlEntry `xml:"outputEntry"`
}

type xmlEntry struct {
	Id   string `xml:"id,attr"`
	Text string `xml:"text"`
}

type xmlDI struct {
	Diagram struct {
		Shapes []xmlShape `xml:"dmndi:DMNShape"`
		Edges  []xmlEdge  `xml:"dmndi:DMNEdge"`
	} `xml:"dmndi:DMNDiagram"`
}

type xmlShape struct {
	Id      string `xml:"id,attr"`
	Element string `xml:"dmnElementRef,attr"`
	Bounds  struct {
		X      float64 `xml:"x,attr"`
		Y      float64 `xml:"y,attr"`
		Width  float64 `xml:"width,attr"`
		Height float64 `xml:"height,attr"`
	} `xml:"dc:Bounds"`
}

type xmlEdge struct {
	Id        string     `xml:"id,attr"`
	Element   string     `xml:"dmnElementRef,attr"`
	Waypoints []xmlPoint `xml:"di:waypoint"`
}

type xmlPoint struct {
	X float64 `xml:"x,attr"`
	Y float64 `xml:"y,attr"`
}

func document(nodes []*node, documentation map[string][]string) ([]byte, error) {
	result := xmlDefinitions{
		Xmlns:     "https://www.omg.org/spec/DMN/20191111/MODEL/",
		Dmndi:     "https://www.omg.org/spec/DMN/20191111/DMNDI/",
		Dc:        "http://www.omg.org/spec/DMN/20180521/DC/",
		Di:        "http://www.omg.org/spec/DMN/20180521/DI/",
		Id:        "definitions",
		Name:      "business rules",
		Namespace: "https://github.com/Cl0v1s/specs",
	}
	for _, n := range nodes {
		shape := xmlShape{Id: "shape_" + n.id, Element: n.id}
		shape.Bounds.X, shape.Bounds.Y, shape.Bounds.Width, shape.Bounds.Height = n.x, n.y, width, height
		result.Diagram.Diagram.Shapes = append(result.Diagram.Diagram.Shapes, shape)
		description := strings.Join(documentation[n.name], "\n")
		if !n.decision {
			result.Inputs = append(result.Inputs, xmlInputData{n.id, n.name, n.label(), description})
			continue
		}
		decision := xmlDecision{Id: n.id, Name: n.name, Label: n.label(), Description: description}
		// the arrows arrive side by side, in the order of what they come from
		below := slices.Clone(n.requires)
		if n.note != nil {
			below = append(below, n.note)
		}
		slices.SortStableFunc(below, func(a, b *node) int { return cmp.Compare(a.x, b.x) })
		arrival := func(from *node) float64 {
			return n.x + width*float64(slices.Index(below, from)+1)/float64(len(below)+1)
		}
		if n.note != nil {
			result.annotate(n, arrival(n.note))
		}
		for _, required := range n.requires {
			requirement := xmlRequirement{Id: fmt.Sprintf("requirement_%s_%s", n.id, required.id)}
			if required.decision {
				requirement.Decision = &xmlHref{"#" + required.id}
			} else {
				requirement.Input = &xmlHref{"#" + required.id}
			}
			decision.Requirements = append(decision.Requirements, requirement)
			result.Diagram.Diagram.Edges = append(result.Diagram.Diagram.Edges, xmlEdge{
				Id:      "edge_" + requirement.Id,
				Element: requirement.Id,
				// from the top of what is required to the bottom of what requires it
				Waypoints: []xmlPoint{{required.x + width/2, required.y}, {arrival(required), n.y + height}},
			})
		}
		decision.Table = table(n)
		result.Decisions = append(result.Decisions, decision)
	}
	body, err := xml.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func (result *xmlDefinitions) annotate(n *node, x float64) {
	note := xmlNote{"note_" + n.id, strings.Join(n.notes, "\n")}
	link := xmlLink{"association_" + n.id, xmlHref{"#" + n.id}, xmlHref{"#" + note.Id}}
	result.Notes = append(result.Notes, note)
	result.Links = append(result.Links, link)

	shape := xmlShape{Id: "shape_" + note.Id, Element: note.Id}
	shape.Bounds.Width, shape.Bounds.Height = n.note.noteSize()
	shape.Bounds.X, shape.Bounds.Y = n.note.x, n.note.y
	result.Diagram.Diagram.Shapes = append(result.Diagram.Diagram.Shapes, shape)
	result.Diagram.Diagram.Edges = append(result.Diagram.Diagram.Edges, xmlEdge{
		Id:        "edge_" + link.Id,
		Element:   link.Id,
		Waypoints: []xmlPoint{{x, n.y + height}, {n.note.x, n.note.y}},
	})
}

func table(n *node) xmlTable {
	// clauses are alternatives: they all say "true", or each one adds its values
	result := xmlTable{Id: "table_" + n.id, HitPolicy: "ANY"}
	for i, column := range n.columns {
		id := fmt.Sprintf("input_%s_%d", n.id, i)
		kind := "boolean"
		if column.test {
			kind = "string"
		}
		result.Inputs = append(result.Inputs, xmlInput{id, xmlExpression{"expression_" + id, kind, column.text}})
	}
	for _, i := range n.outputs {
		result.HitPolicy = "COLLECT"
		result.Outputs = append(result.Outputs, xmlOutput{fmt.Sprintf("output_%s_%d", n.id, i), n.params[i], "string"})
	}
	if len(n.outputs) == 0 {
		result.Outputs = []xmlOutput{{"output_" + n.id, "holds", "boolean"}}
	}
	for r, line := range n.rows {
		rule := xmlRule{Id: fmt.Sprintf("row_%s_%d", n.id, r), Body: strings.Join(line.body, "\n")}
		for i, entry := range line.entries {
			rule.Inputs = append(rule.Inputs, xmlEntry{fmt.Sprintf("entry_%s_%d_%d", n.id, r, i), entry})
		}
		values := line.outputs
		if len(n.outputs) == 0 {
			values = []string{"true"}
		}
		for i, value := range values {
			rule.Outputs = append(rule.Outputs, xmlEntry{fmt.Sprintf("value_%s_%d_%d", n.id, r, i), value})
		}
		result.Rules = append(result.Rules, rule)
	}
	return result
}
