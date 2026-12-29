package bpmn

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
)

// events holds what is stated about events, compensation and calls. The rules
// of bpmn.pl explain what each fact means.
type events struct {
	types           map[string][]*Property // by event id
	host            map[string]*Node       // boundary event id -> its activity
	attached        map[string][]string    // activity id -> its boundary events
	nonInterrupting map[string]bool
	handler         map[string]string    // activity id -> what compensates it
	handlers        map[string]bool      // by handler id
	calls           map[string]string    // call activity id -> process
	triggers        map[[2]string]string // tag and name -> XML id
	compensations   []compensation
}

// compensation is the link between a boundary event and a handler.
type compensation struct {
	id       string
	activity string
	handler  string
	event    *xmlElement // nil when the boundary event is in the facts
	eventId  string      // key of the boundary event in the facts
}

const compensationType = "compensation"

// collectEvents sorts the facts about events, compensation and calls.
func (g *generator) collectEvents() error {
	e := &g.events
	*e = events{
		types:           map[string][]*Property{},
		host:            map[string]*Node{},
		attached:        map[string][]string{},
		nonInterrupting: map[string]bool{},
		handler:         map[string]string{},
		handlers:        map[string]bool{},
		calls:           map[string]string{},
		triggers:        map[[2]string]string{},
	}

	for _, n := range g.nodes {
		switch n := n.(type) {
		case *Property:
			node, ok := g.nodes[n.nodeId].(*Node)
			if !ok {
				return fmt.Errorf("%s is not a node", n.nodeId)
			}
			switch n.t {
			case NodeTypeEventType:
				e.types[n.nodeId] = append(e.types[n.nodeId], n)
			case NodeTypeNonInterrupting:
				e.nonInterrupting[n.nodeId] = true
			case NodeTypeCall:
				if node.t != NodeTypeCallActivity {
					return fmt.Errorf("%s is not a call activity", n.nodeId)
				}
				if other, ok := e.calls[n.nodeId]; ok && other != n.value {
					return fmt.Errorf("%s calls several processes", n.nodeId)
				}
				e.calls[n.nodeId] = n.value
			}
		case *Link:
			switch n.t {
			case NodeTypeAttachment:
				event, ok := n.Source(g.nodes).(*Node)
				if !ok || event.t != NodeTypeCatchEvent || !isActivity(n.Target(g.nodes)) {
					return fmt.Errorf("attachedTo(%s, %s): expected a catch event and an activity", n.srcId, n.trgtId)
				}
				if other := e.host[n.srcId]; other != nil && other.id != n.trgtId {
					return fmt.Errorf("event %s is attached to several activities", n.srcId)
				}
				if e.host[n.srcId] == nil {
					e.host[n.srcId] = n.Target(g.nodes).(*Node)
					e.attached[n.trgtId] = append(e.attached[n.trgtId], n.srcId)
				}
			case NodeTypeCompensation:
				if !isActivity(n.Source(g.nodes)) || !isActivity(n.Target(g.nodes)) || n.srcId == n.trgtId {
					return fmt.Errorf("compensates(%s, %s): expected two activities", n.srcId, n.trgtId)
				}
				if other, ok := e.handler[n.trgtId]; ok && other != n.srcId {
					return fmt.Errorf("activity %s is compensated several times", n.trgtId)
				}
				e.handler[n.trgtId] = n.srcId
				e.handlers[n.srcId] = true
			}
		}
	}

	// The map has no order: sort on the content to keep the output stable
	for id, types := range e.types {
		slices.SortFunc(types, func(a, b *Property) int {
			return cmp.Or(cmp.Compare(a.value, b.value), cmp.Compare(a.detail, b.detail))
		})
		e.types[id] = slices.CompactFunc(types, func(a, b *Property) bool {
			return a.value == b.value && a.detail == b.detail
		})
	}
	for _, attached := range e.attached {
		slices.Sort(attached)
	}
	for id := range e.nonInterrupting {
		if e.host[id] == nil {
			return fmt.Errorf("event %s is not attached to an activity, it cannot be non interrupting", id)
		}
	}
	return nil
}

// placeBoundaryEvents puts the boundary events in the lane of their activity.
func (g *generator) placeBoundaryEvents() error {
	for id, host := range g.events.host {
		lane := g.laneOf[host.id]
		if other := g.laneOf[id]; other != nil && other != lane {
			return fmt.Errorf("event %s is not in the lane of %s", id, host.id)
		}
		if lane != nil {
			g.laneOf[id] = lane
			g.processOf[id] = g.processOf[host.id]
		}
	}
	return nil
}

// usedAsActivity tells if a generic node cannot be a start or an end event.
func (g *generator) usedAsActivity(id string) bool {
	_, compensated := g.events.handler[id]
	return compensated || g.events.handlers[id] || len(g.events.attached[id]) > 0
}

// compensations links each compensated activity to its handler, through a
// boundary event which is created when the facts have none.
func (g *generator) compensations() (map[*process][]xmlCompensation, error) {
	result := map[*process][]xmlCompensation{}
	for _, p := range g.processes {
		for _, node := range p.nodes {
			handler, ok := g.events.handler[node.id]
			if !ok {
				continue
			}
			if g.processOf[handler] != p {
				return nil, fmt.Errorf("compensates(%s, %s): the activities are in different processes", handler, node.id)
			}
			c := compensation{activity: node.id, handler: handler}
			var source string
			for _, id := range g.events.attached[node.id] {
				if slices.ContainsFunc(g.events.types[id], func(t *Property) bool { return label(t.value) == compensationType }) {
					c.eventId, source = id, g.ids[id]
					break
				}
			}
			if source == "" {
				source = g.newId("Compensation_" + g.ids[node.id])
				c.event = &xmlElement{
					XMLName:       xml.Name{Local: "bpmn:boundaryEvent"},
					Id:            source,
					AttachedToRef: g.ids[node.id],
					EventTypes: []xmlEventType{{
						XMLName: xml.Name{Local: "bpmn:compensateEventDefinition"},
						Id:      g.newId("EventType_" + source),
					}},
				}
			}
			c.id = g.newId("Association_" + source)
			g.events.compensations = append(g.events.compensations, c)
			result[p] = append(result[p], xmlCompensation{
				Id: c.id, Direction: "One", SourceRef: source, TargetRef: g.ids[handler],
			})
		}
	}
	return result, nil
}

// describe completes an element with its event types, activity and process.
func (g *generator) describe(doc *xmlDefinitions, node *Node, el *xmlElement, tag string) error {
	if host := g.events.host[node.id]; host != nil {
		if len(el.Incoming) > 0 {
			return fmt.Errorf("boundary event %s cannot have an incoming sequence", node.id)
		}
		el.AttachedToRef = g.ids[host.id]
		if g.events.nonInterrupting[node.id] {
			el.CancelActivity = "false"
		}
	}
	if g.events.handlers[node.id] {
		if len(el.Incoming) > 0 || len(el.Outgoing) > 0 {
			return fmt.Errorf("%s compensates an activity, it cannot be in a sequence", node.id)
		}
		el.ForCompensation = true
	}
	if process, ok := g.events.calls[node.id]; ok {
		el.CalledElement = g.calledElement(process)
	}
	for _, t := range g.events.types[node.id] {
		if !strings.HasSuffix(tag, "Event") {
			return fmt.Errorf("%s has an event type, but it is not an event", node.id)
		}
		eventType, err := g.eventType(doc, el, t)
		if err != nil {
			return err
		}
		el.EventTypes = append(el.EventTypes, eventType)
	}
	return nil
}

// calledElement is a process of the diagram when there is a pool of that name.
func (g *generator) calledElement(name string) string {
	if p := g.processOf[name]; p != nil && p.pool != nil && p.pool.id == name && len(p.nodes)+len(p.lanes) > 0 {
		return p.id
	}
	return xmlId(label(name))
}

func (g *generator) eventType(doc *xmlDefinitions, el *xmlElement, t *Property) (xmlEventType, error) {
	out := xmlEventType{Id: g.newId("EventType_" + el.Id)}
	detail := label(t.detail)
	expression := func() *xmlExpression {
		doc.Xsi = "http://www.w3.org/2001/XMLSchema-instance"
		return &xmlExpression{Type: "bpmn:tFormalExpression", Text: detail}
	}
	name := label(t.value)
	tag := name
	switch name {
	case "message":
		out.MessageRef = g.trigger(doc, name, detail)
	case "signal":
		out.SignalRef = g.trigger(doc, name, detail)
	case "error":
		out.ErrorRef = g.trigger(doc, name, detail)
	case "escalation":
		out.EscalationRef = g.trigger(doc, name, detail)
	case "timer":
		switch {
		case detail == "":
		case detail[0] == 'R':
			out.TimeCycle = expression()
		case detail[0] >= '0' && detail[0] <= '9':
			out.TimeDate = expression()
		default:
			out.TimeDuration = expression()
		}
	case "conditional":
		out.Condition = expression() // mandatory, even empty
	case compensationType:
		tag = "compensate"
		if t.detail != "" {
			if !isActivity(g.nodes[t.detail]) {
				return out, fmt.Errorf("eventType(%s, compensation, %s): %s is not an activity", t.nodeId, t.detail, t.detail)
			}
			out.ActivityRef = g.ids[t.detail]
		}
	case "terminate", "cancel":
	default:
		return out, fmt.Errorf("unknown event type %s for %s", name, t.nodeId)
	}
	out.XMLName.Local = "bpmn:" + tag + "EventDefinition"
	return out, nil
}

// trigger returns the id of a message, a signal, an error or an escalation.
// Events with the same name share it.
func (g *generator) trigger(doc *xmlDefinitions, tag, name string) string {
	if name == "" {
		return ""
	}
	key := [2]string{tag, name}
	id, ok := g.events.triggers[key]
	if !ok {
		id = g.newId(strings.ToUpper(tag[:1]) + tag[1:] + "_" + name)
		g.events.triggers[key] = id
		doc.Triggers = append(doc.Triggers, xmlElement{XMLName: xml.Name{Local: "bpmn:" + tag}, Id: id, Name: name})
	}
	return id
}
