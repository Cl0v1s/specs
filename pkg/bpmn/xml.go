package bpmn

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"maps"
	"slices"
	"strings"
)

/* XML document. Field order follows the sequences of the BPMN 2.0 schema. */

type xmlDefinitions struct {
	XMLName         xml.Name          `xml:"bpmn:definitions"`
	Bpmn            string            `xml:"xmlns:bpmn,attr"`
	Bpmndi          string            `xml:"xmlns:bpmndi,attr"`
	Dc              string            `xml:"xmlns:dc,attr"`
	Di              string            `xml:"xmlns:di,attr"`
	Xsi             string            `xml:"xmlns:xsi,attr,omitempty"`
	Id              string            `xml:"id,attr"`
	TargetNamespace string            `xml:"targetNamespace,attr"`
	DataStores      []xmlElement      `xml:"bpmn:dataStore"`
	Triggers        []xmlElement      // messages, signals, errors and escalations
	Collaboration   *xmlCollaboration `xml:"bpmn:collaboration"`
	Processes       []*xmlProcess     `xml:"bpmn:process"`
	Diagram         xmlDiagram        `xml:"bpmndi:BPMNDiagram"`
}

type xmlCollaboration struct {
	Id           string           `xml:"id,attr"`
	Participants []xmlParticipant `xml:"bpmn:participant"`
	MessageFlows []xmlFlow        `xml:"bpmn:messageFlow"`
}

type xmlParticipant struct {
	Id         string `xml:"id,attr"`
	Name       string `xml:"name,attr,omitempty"`
	ProcessRef string `xml:"processRef,attr,omitempty"`
}

type xmlProcess struct {
	Id           string      `xml:"id,attr"`
	IsExecutable bool        `xml:"isExecutable,attr"`
	LaneSet      *xmlLaneSet `xml:"bpmn:laneSet"`
	Elements     []*xmlElement
	Flows        []xmlFlow         `xml:"bpmn:sequenceFlow"`
	Associations []xmlCompensation `xml:"bpmn:association"`
}

type xmlLaneSet struct {
	Id    string    `xml:"id,attr"`
	Lanes []xmlLane `xml:"bpmn:lane"`
}

type xmlLane struct {
	Id           string   `xml:"id,attr"`
	Name         string   `xml:"name,attr"`
	FlowNodeRefs []string `xml:"bpmn:flowNodeRef"`
}

type xmlElement struct {
	XMLName          xml.Name
	Id               string `xml:"id,attr"`
	Name             string `xml:"name,attr,omitempty"`
	TriggeredByEvent bool   `xml:"triggeredByEvent,attr,omitempty"`
	DataObjectRef    string `xml:"dataObjectRef,attr,omitempty"`
	DataStoreRef     string `xml:"dataStoreRef,attr,omitempty"`
	CalledElement    string `xml:"calledElement,attr,omitempty"`
	AttachedToRef    string `xml:"attachedToRef,attr,omitempty"`
	CancelActivity   string `xml:"cancelActivity,attr,omitempty"`
	ForCompensation  bool   `xml:"isForCompensation,attr,omitempty"`
	// first child of the element, as the schema requires
	Documentation []string         `xml:"bpmn:documentation"`
	Incoming      []string         `xml:"bpmn:incoming"`
	Outgoing      []string         `xml:"bpmn:outgoing"`
	Property      *xmlProperty     `xml:"bpmn:property"`
	DataInputs    []xmlAssociation `xml:"bpmn:dataInputAssociation"`
	DataOutputs   []xmlAssociation `xml:"bpmn:dataOutputAssociation"`
	EventTypes    []xmlEventType
}

type xmlEventType struct {
	XMLName       xml.Name
	Id            string         `xml:"id,attr"`
	MessageRef    string         `xml:"messageRef,attr,omitempty"`
	SignalRef     string         `xml:"signalRef,attr,omitempty"`
	ErrorRef      string         `xml:"errorRef,attr,omitempty"`
	EscalationRef string         `xml:"escalationRef,attr,omitempty"`
	ActivityRef   string         `xml:"activityRef,attr,omitempty"`
	TimeDate      *xmlExpression `xml:"bpmn:timeDate"`
	TimeDuration  *xmlExpression `xml:"bpmn:timeDuration"`
	TimeCycle     *xmlExpression `xml:"bpmn:timeCycle"`
	Condition     *xmlExpression `xml:"bpmn:condition"`
}

type xmlExpression struct {
	Type string `xml:"xsi:type,attr"`
	Text string `xml:",chardata"`
}

// xmlCompensation goes from a boundary event to a compensation handler.
type xmlCompensation struct {
	Id        string `xml:"id,attr"`
	Direction string `xml:"associationDirection,attr"`
	SourceRef string `xml:"sourceRef,attr"`
	TargetRef string `xml:"targetRef,attr"`
}

type xmlProperty struct {
	Id   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

type xmlAssociation struct {
	Id        string `xml:"id,attr"`
	SourceRef string `xml:"bpmn:sourceRef,omitempty"`
	TargetRef string `xml:"bpmn:targetRef"`
}

type xmlFlow struct {
	Id        string `xml:"id,attr"`
	Name      string `xml:"name,attr,omitempty"`
	SourceRef string `xml:"sourceRef,attr"`
	TargetRef string `xml:"targetRef,attr"`
}

type xmlDiagram struct {
	Id    string   `xml:"id,attr"`
	Plane xmlPlane `xml:"bpmndi:BPMNPlane"`
}

type xmlPlane struct {
	Id          string     `xml:"id,attr"`
	BpmnElement string     `xml:"bpmnElement,attr"`
	Shapes      []xmlShape `xml:"bpmndi:BPMNShape"`
	Edges       []xmlEdge  `xml:"bpmndi:BPMNEdge"`
}

type xmlShape struct {
	Id           string `xml:"id,attr"`
	BpmnElement  string `xml:"bpmnElement,attr"`
	IsHorizontal bool   `xml:"isHorizontal,attr,omitempty"`
	Bounds       bounds `xml:"dc:Bounds"`
	Label        *xmlLabel
}

type xmlEdge struct {
	Id          string  `xml:"id,attr"`
	BpmnElement string  `xml:"bpmnElement,attr"`
	Waypoints   []point `xml:"di:waypoint"`
	Label       *xmlLabel
}

type xmlLabel struct {
	XMLName xml.Name `xml:"bpmndi:BPMNLabel"`
	Bounds  bounds   `xml:"dc:Bounds"`
}

type bounds struct {
	X      int `xml:"x,attr"`
	Y      int `xml:"y,attr"`
	Width  int `xml:"width,attr"`
	Height int `xml:"height,attr"`
}

type point struct {
	X int `xml:"x,attr"`
	Y int `xml:"y,attr"`
}

/* Generation */

// process groups the nodes of a pool. pool is nil for the default process,
// which holds everything that belongs to no pool.
type process struct {
	id    string
	pool  *Pool
	lanes []*Lane
	nodes []*Node // in the order of the facts
}

type generator struct {
	nodes     map[string]INode
	links     []*Link // sorted, without duplicates nor memberOf
	processes []*process
	processOf map[string]*process // by node or pool id
	laneOf    map[string]*Lane    // by node id
	ids       map[string]string   // node id -> XML id
	used      map[string]bool     // XML ids already taken
	linkIds   map[*Link]string
	events    events
	// texts documenting the nodes, by name
	documentation map[string][]string
}

// GenerateXML renders the nodes returned by Build as a BPMN 2.0 document,
// diagram included. The output is the same for the same facts.
// documentation holds the texts documenting the nodes, by unquoted name.
func GenerateXML(nodes map[string]INode, documentation map[string][]string) ([]byte, error) {
	g := &generator{
		documentation: documentation,
		nodes:         nodes,
		processOf:     map[string]*process{},
		laneOf:        map[string]*Lane{},
		ids:           map[string]string{},
		used:          map[string]bool{},
		linkIds:       map[*Link]string{},
	}
	if err := g.collectEvents(); err != nil {
		return nil, err
	}
	if err := g.collect(); err != nil {
		return nil, err
	}
	doc, err := g.document()
	if err != nil {
		return nil, err
	}
	out, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(out, '\n')...), nil
}

// collect sorts the graph into processes, lanes and links.
func (g *generator) collect() error {
	var pools []*Pool
	var lanes []*Lane
	var flowNodes []*Node
	type linkKey struct{ src, trgt, attr string }
	seen := map[linkKey]bool{}

	// The diagram follows the order of the facts
	byFact := func(a, b string) int {
		return cmp.Or(cmp.Compare(orderOf(g.nodes[a]), orderOf(g.nodes[b])), cmp.Compare(a, b))
	}
	for _, key := range slices.SortedFunc(maps.Keys(g.nodes), byFact) {
		switch n := g.nodes[key].(type) {
		case *Pool:
			pools = append(pools, n)
		case *Lane:
			lanes = append(lanes, n)
		case *Node:
			flowNodes = append(flowNodes, n)
		case *Property:
			continue
		case *Link:
			if n.Type() == NodeTypeAttachment || n.Type() == NodeTypeCompensation {
				continue
			}
			if n.Type() == NodeTypeMember {
				if _, ok := n.Source(g.nodes).(*Node); ok {
					return fmt.Errorf("memberOf(%s, %s): %s must be a pool or a lane", n.srcId, n.trgtId, n.srcId)
				}
				continue
			}
			// The same fact stated twice is a single link
			k := linkKey{n.srcId, n.trgtId, n.attr}
			if !seen[k] {
				seen[k] = true
				g.links = append(g.links, n)
			}
			continue
		}
		g.ids[key] = g.newId(label(key))
	}

	poolOf := map[string]*process{}
	for _, pool := range pools {
		p := &process{id: g.newId("Process_" + label(pool.Id())), pool: pool}
		g.processes = append(g.processes, p)
		g.processOf[pool.Id()] = p
		children, err := pool.Children(g.nodes)
		if err != nil {
			return err
		}
		for _, lane := range children {
			if other := poolOf[lane.Id()]; other != nil && other != p {
				return fmt.Errorf("lane %s belongs to several pools", lane.Id())
			}
			poolOf[lane.Id()] = p
		}
	}

	def := &process{}
	for _, lane := range lanes {
		p := poolOf[lane.Id()]
		if p == nil {
			p = def
		}
		p.lanes = append(p.lanes, lane)
		children, err := lane.Children(g.nodes)
		if err != nil {
			return err
		}
		for _, node := range children {
			if other := g.laneOf[node.Id()]; other != nil && other != lane {
				return fmt.Errorf("node %s belongs to several lanes", node.Id())
			}
			g.laneOf[node.Id()] = lane
			g.processOf[node.Id()] = p
		}
	}
	if err := g.placeBoundaryEvents(); err != nil {
		return err
	}
	for _, node := range flowNodes {
		p := g.processOf[node.Id()]
		if p == nil {
			p = def
			g.processOf[node.Id()] = p
		}
		p.nodes = append(p.nodes, node)
	}
	if len(def.nodes) > 0 || len(def.lanes) > 0 || len(pools) == 0 {
		def.id = g.newId("Process_default")
		g.processes = append(g.processes, def)
	}
	return nil
}

func (g *generator) document() (*xmlDefinitions, error) {
	doc := &xmlDefinitions{
		Bpmn:            "http://www.omg.org/spec/BPMN/20100524/MODEL",
		Bpmndi:          "http://www.omg.org/spec/BPMN/20100524/DI",
		Dc:              "http://www.omg.org/spec/DD/20100524/DC",
		Di:              "http://www.omg.org/spec/DD/20100524/DI",
		Id:              g.newId("Definitions"),
		TargetNamespace: "http://bdx.town/specs/bpmn",
	}

	// Lanes are only drawn inside a participant, so they need one even
	// without a pool
	participants := map[*process]string{}
	if slices.ContainsFunc(g.processes, func(p *process) bool { return p.pool != nil || len(p.lanes) > 0 }) {
		doc.Collaboration = &xmlCollaboration{Id: g.newId("Collaboration")}
		for _, p := range g.processes {
			part := xmlParticipant{ProcessRef: p.id}
			if p.pool != nil {
				part.Id, part.Name = g.ids[p.pool.Id()], label(p.pool.Id())
			} else {
				part.Id = g.newId("Participant_default")
			}
			if len(p.nodes) == 0 && len(p.lanes) == 0 {
				part.ProcessRef = "" // black box pool
			}
			participants[p] = part.Id
			doc.Collaboration.Participants = append(doc.Collaboration.Participants, part)
		}
	}

	elements := map[string]*xmlElement{}
	for id, n := range g.nodes {
		if node, ok := n.(*Node); ok {
			name := label(node.Id())
			elements[id] = &xmlElement{Id: g.ids[id], Name: name, Documentation: g.documentation[name]}
		}
	}

	flows := map[*process][]xmlFlow{}
	hasData := map[string]bool{}
	for i, link := range g.links {
		if err := g.checkLink(link); err != nil {
			return nil, err
		}
		id := g.newId(fmt.Sprintf("Flow_%d", i+1))
		g.linkIds[link] = id
		src, trgt := elements[link.srcId], elements[link.trgtId]
		flow := xmlFlow{Id: id, Name: label(link.attr), SourceRef: g.ids[link.srcId], TargetRef: g.ids[link.trgtId]}
		switch {
		case isData(link.Source(g.nodes)):
			// targetRef is mandatory: a property stands for the input
			if trgt.Property == nil {
				trgt.Property = &xmlProperty{Id: g.newId("Property_" + trgt.Id), Name: "__targetRef_placeholder"}
			}
			trgt.DataInputs = append(trgt.DataInputs, xmlAssociation{Id: id, SourceRef: src.Id, TargetRef: trgt.Property.Id})
			hasData[link.trgtId] = true
		case isData(link.Target(g.nodes)):
			src.DataOutputs = append(src.DataOutputs, xmlAssociation{Id: id, TargetRef: trgt.Id})
			hasData[link.srcId] = true
		case g.processOf[link.srcId] != g.processOf[link.trgtId]:
			doc.Collaboration.MessageFlows = append(doc.Collaboration.MessageFlows, flow)
		default:
			src.Outgoing = append(src.Outgoing, id)
			trgt.Incoming = append(trgt.Incoming, id)
			p := g.processOf[link.srcId]
			flows[p] = append(flows[p], flow)
		}
	}

	compensations, err := g.compensations()
	if err != nil {
		return nil, err
	}
	for _, p := range g.processes {
		if p.pool != nil && len(p.nodes) == 0 && len(p.lanes) == 0 {
			continue
		}
		out := &xmlProcess{Id: p.id, Flows: flows[p], Associations: compensations[p]}
		if len(p.lanes) > 0 {
			out.LaneSet = &xmlLaneSet{Id: g.newId("LaneSet_" + p.id)}
			for _, lane := range p.lanes {
				l := xmlLane{Id: g.ids[lane.Id()], Name: label(lane.Id())}
				for _, node := range p.nodes {
					if g.laneOf[node.Id()] == lane && !isData(node) {
						l.FlowNodeRefs = append(l.FlowNodeRefs, g.ids[node.Id()])
					}
				}
				out.LaneSet.Lanes = append(out.LaneSet.Lanes, l)
			}
		}
		for _, node := range p.nodes {
			el := elements[node.Id()]
			tag := g.elementTag(node, el, hasData[node.Id()])
			el.XMLName.Local = "bpmn:" + tag
			switch node.Type() {
			case NodeTypeEventSubprocess:
				el.TriggeredByEvent = true
			case NodeTypeDataObject:
				el.DataObjectRef = g.newId("DataObject_" + el.Id)
				out.Elements = append(out.Elements, &xmlElement{XMLName: xml.Name{Local: "bpmn:dataObject"}, Id: el.DataObjectRef})
			case NodeTypeDataStore:
				el.DataStoreRef = g.newId("DataStore_" + el.Id)
				doc.DataStores = append(doc.DataStores, xmlElement{XMLName: xml.Name{Local: "bpmn:dataStore"}, Id: el.DataStoreRef, Name: el.Name})
			}
			if err := g.describe(doc, node, el, tag); err != nil {
				return nil, err
			}
			if err := checkEventData(node, el, tag); err != nil {
				return nil, err
			}
			out.Elements = append(out.Elements, el)
		}
		for _, c := range g.events.compensations {
			if c.event != nil && g.processOf[c.activity] == p {
				out.Elements = append(out.Elements, c.event)
			}
		}
		doc.Processes = append(doc.Processes, out)
	}

	doc.Diagram = g.diagram(elements, participants)
	if doc.Collaboration != nil {
		doc.Diagram.Plane.BpmnElement = doc.Collaboration.Id
	} else {
		doc.Diagram.Plane.BpmnElement = doc.Processes[0].Id
	}
	return doc, nil
}

// checkLink rejects the links BPMN has no representation for.
func (g *generator) checkLink(link *Link) error {
	src, trgt := link.Source(g.nodes), link.Target(g.nodes)
	fail := func(reason string) error {
		return fmt.Errorf("link(%s, %s): %s", link.srcId, link.trgtId, reason)
	}
	for _, n := range []INode{src, trgt} {
		switch n.(type) {
		case *Node, *Pool:
		default:
			return fail("only nodes and pools can be linked")
		}
	}
	_, srcPool := src.(*Pool)
	_, trgtPool := trgt.(*Pool)
	if isData(src) || isData(trgt) {
		if isData(src) && isData(trgt) || srcPool || trgtPool || isGateway(src) || isGateway(trgt) {
			return fail("data can only be linked to an activity or an event")
		}
		return nil
	}
	if g.processOf[link.srcId] != g.processOf[link.trgtId] {
		if isGateway(src) || isGateway(trgt) {
			return fail("a gateway cannot be linked to another pool")
		}
		return nil
	}
	if srcPool || trgtPool {
		return fail("a pool cannot be linked to its own content")
	}
	return nil
}

func checkEventData(node *Node, el *xmlElement, tag string) error {
	if (tag == "startEvent" || tag == "intermediateCatchEvent" || tag == "boundaryEvent") && len(el.DataInputs) > 0 {
		return fmt.Errorf("catch event %s cannot read data", node.Id())
	}
	if (tag == "endEvent" || tag == "intermediateThrowEvent") && len(el.DataOutputs) > 0 {
		return fmt.Errorf("throw event %s cannot write data", node.Id())
	}
	return nil
}

// elementTag maps a node type to its BPMN element. Start and end events are
// deduced from the links, like startEvent/1 and endEvent/1 in bpmn.pl.
func (g *generator) elementTag(node *Node, el *xmlElement, hasData bool) string {
	first := len(el.Incoming) == 0 && len(el.Outgoing) > 0
	last := len(el.Outgoing) == 0 && len(el.Incoming) > 0
	switch node.Type() {
	case NodeTypeXor:
		return "exclusiveGateway"
	case NodeTypeOr:
		return "inclusiveGateway"
	case NodeTypeAnd:
		return "parallelGateway"
	case NodeTypeSubprocess, NodeTypeEventSubprocess:
		return "subProcess"
	case NodeTypeCallActivity:
		return "callActivity"
	case NodeTypeTransaction:
		return "transaction"
	case NodeTypeDataObject:
		return "dataObjectReference"
	case NodeTypeDataStore:
		return "dataStoreReference"
	case NodeTypeCatchEvent:
		if g.events.host[node.Id()] != nil {
			return "boundaryEvent"
		}
		if first {
			return "startEvent"
		}
		return "intermediateCatchEvent"
	case NodeTypeThrowEvent:
		if last {
			return "endEvent"
		}
		return "intermediateThrowEvent"
	}
	if tag, ok := taskTags[node.Type()]; ok {
		return tag
	}
	// A generic node: data hints at a task, unless an event type is stated
	isEvent := !g.usedAsActivity(node.Id()) && (!hasData || len(g.events.types[node.Id()]) > 0)
	switch {
	case first && isEvent:
		return "startEvent"
	case last && isEvent:
		return "endEvent"
	}
	return "task"
}

var taskTags = map[int]string{
	NodeTypeServiceTask:      "serviceTask",
	NodeTypeUserTask:         "userTask",
	NodeTypeReceiveTask:      "receiveTask",
	NodeTypeBusinessRuleTask: "businessRuleTask",
	NodeTypeScriptTask:       "scriptTask",
	NodeTypeSendTask:         "sendTask",
	NodeTypeManualTask:       "manualTask",
	NodeTypeUndefinedTask:    "task",
}

func isData(n INode) bool {
	node, ok := n.(*Node)
	return ok && (node.t == NodeTypeDataObject || node.t == NodeTypeDataStore)
}

func isActivity(n INode) bool {
	node, ok := n.(*Node)
	return ok && !isData(n) && !isGateway(n) && node.t != NodeTypeCatchEvent && node.t != NodeTypeThrowEvent
}

func isGateway(n INode) bool {
	node, ok := n.(*Node)
	return ok && (node.t == NodeTypeXor || node.t == NodeTypeOr || node.t == NodeTypeAnd)
}

// label removes the quotes of a Prolog quoted atom.
func label(s string) string {
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		q := s[:1]
		return strings.ReplaceAll(s[1:len(s)-1], `\`+q, q)
	}
	return s
}

// xmlId returns a valid XML id close to s.
func xmlId(s string) string {
	id := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.' {
			return r
		}
		return '_'
	}, s)
	if id == "" || id[0] >= '0' && id[0] <= '9' || id[0] == '-' || id[0] == '.' {
		id = "_" + id
	}
	return id
}

// newId returns a unique and valid XML id close to s.
func (g *generator) newId(s string) string {
	id := xmlId(s)
	unique := id
	for i := 2; g.used[unique]; i++ {
		unique = fmt.Sprintf("%s_%d", id, i)
	}
	g.used[unique] = true
	return unique
}
