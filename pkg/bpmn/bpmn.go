package bpmn

import (
	"fmt"
	"maps"
	"math/rand"

	"github.com/Cl0v1s/specs/pkg/parser"
)

const (
	NodeTypeXor = iota
	NodeTypeOr
	NodeTypeAnd
	NodeTypeTask
	NodeTypeSubprocess
	NodeTypeCallActivity
	NodeTypeEventSubprocess
	NodeTypeTransaction
	NodeTypeDataObject
	NodeTypeDataStore
	NodeTypeCatchEvent
	NodeTypeThrowEvent
	NodeTypeLink
	NodeTypeMember
	NodeTypeServiceTask
	NodeTypeUserTask
	NodeTypeReceiveTask
	NodeTypeBusinessRuleTask
	NodeTypeScriptTask
	NodeTypeSendTask
	NodeTypeManualTask
	NodeTypeUndefinedTask
	NodeTypeAttachment
	NodeTypeCompensation
	NodeTypeEventType
	NodeTypeCall
	NodeTypeNonInterrupting
)

const (
	GatewayXor = iota
	GatewayOr
	GatewayAnd
)

const (
	EventStart = iota
	EventEnd
	EventCatch
	EventThrow
)

type INode interface {
	Id() string
	Type() int
}

type Link struct {
	id     string
	t      int
	srcId  string
	trgtId string
	attr   string
	order  int // rank of the fact
}

func (l Link) Id() string {
	return l.id
}

func (l Link) Type() int {
	return l.t
}

func (l *Link) Source(nodes map[string]INode) INode {
	return nodes[l.srcId]
}

func (l *Link) Target(nodes map[string]INode) INode {
	return nodes[l.trgtId]
}

// Property states something about a single node: the type of an event, the
// process of a call activity...
type Property struct {
	id     string
	t      int
	nodeId string
	value  string
	detail string
}

func (p Property) Id() string {
	return p.id
}

func (p Property) Type() int {
	return p.t
}

type Node struct {
	id    string
	t     int
	order int // rank of the first fact about it
}

func (n Node) Id() string {
	return n.id
}

func (n Node) Type() int {
	return n.t
}

type Pool struct {
	id    string
	t     int
	order int
}

func (p Pool) Id() string {
	return p.id
}

func (p Pool) Type() int {
	return p.t
}

func (p *Pool) Children(nodes map[string]INode) ([]*Lane, error) {
	children := make([]*Lane, 0)
	for v := range maps.Values(nodes) {
		link, ok := v.(*Link)
		if !ok || v.Type() != NodeTypeMember || link.srcId != p.Id() {
			continue
		}
		target := link.Target(nodes)
		lane, ok := target.(*Lane)
		if !ok {
			return nil, fmt.Errorf("Bad reference: %s", link.trgtId)
		}
		children = append(children, lane)
	}
	return children, nil
}

type Lane struct {
	id    string
	t     int
	order int
}

func (l Lane) Id() string {
	return l.id
}

func (l Lane) Type() int {
	return l.t
}

func (p *Lane) Children(nodes map[string]INode) ([]*Node, error) {
	children := make([]*Node, 0)
	for v := range maps.Values(nodes) {
		link, ok := v.(*Link)
		if !ok || v.Type() != NodeTypeMember || link.srcId != p.Id() {
			continue
		}
		target := link.Target(nodes)
		node, ok := target.(*Node)
		if !ok {
			return nil, fmt.Errorf("Bad reference: %s", link.trgtId)
		}
		children = append(children, node)
	}
	return children, nil
}

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func randSeq(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func parseLinkFact(fact parser.Fact) (INode, error) {
	if len(fact.Tail.Body) != 2 && len(fact.Tail.Body) != 3 {
		e := fmt.Errorf("Bad format: %s", fact.String())
		return nil, e
	}
	attr := ""
	if len(fact.Tail.Body) == 3 {
		attr = fact.Tail.Body[2].Label()
	}

	srcId := fact.Tail.Body[0].Label()
	targetId := fact.Tail.Body[1].Label()

	return &Link{id: randSeq(10), t: NodeTypeLink, srcId: srcId, trgtId: targetId, attr: attr}, nil

}

// parseRelationFact reads attachedTo/2 and compensates/2.
func parseRelationFact(fact parser.Fact, t int) (INode, error) {
	if len(fact.Tail.Body) != 2 {
		e := fmt.Errorf("Bad format: %s", fact.String())
		return nil, e
	}

	srcId := fact.Tail.Body[0].Label()
	targetId := fact.Tail.Body[1].Label()

	return &Link{id: randSeq(10), t: t, srcId: srcId, trgtId: targetId}, nil

}

func parseNodeFact(fact parser.Fact) (INode, error) {
	head := fact.Head.String()

	// the first argument is the id, a second one the container holding it
	var id string
	atoms := fact.Tail.Body
	if len(atoms) == 1 || len(atoms) == 2 && holdable(head) {
		id = atoms[0].Label()
	} else {
		e := fmt.Errorf("Bad format: %s", fact.String())
		return nil, e
	}

	switch head {
	case "pool":
		return &Pool{id: id}, nil
	case "lane":
		return &Lane{id: id}, nil
	case "nonInterrupting":
		return &Property{id: randSeq(10), t: NodeTypeNonInterrupting, nodeId: id}, nil
	}
	return &Node{id: id, t: nodeTypes[head]}, nil
}

// holdable tells whether a declaration may name the container of its element.
func holdable(head string) bool {
	_, node := nodeTypes[head]
	return node || head == "lane"
}

// membership is the link from a container to the element a declaration puts in
// it. Stating it twice gives a single link.
func membership(term parser.Term) (*Link, bool) {
	fact, ok := term.(parser.Fact)
	if !ok || !holdable(fact.Head.String()) || len(fact.Tail.Body) != 2 {
		return nil, false
	}
	container, element := fact.Tail.Body[1].Label(), fact.Tail.Body[0].Label()
	return &Link{id: "member " + container + " " + element, t: NodeTypeMember, srcId: container, trgtId: element}, true
}

// nodeTypes maps the predicates of bpmn.pl to node types.
var nodeTypes = map[string]int{
	"node":               NodeTypeTask,
	"task":               NodeTypeTask,
	"service_task":       NodeTypeServiceTask,
	"user_task":          NodeTypeUserTask,
	"receive_task":       NodeTypeReceiveTask,
	"business_rule_task": NodeTypeBusinessRuleTask,
	"script_task":        NodeTypeScriptTask,
	"send_task":          NodeTypeSendTask,
	"manual_task":        NodeTypeManualTask,
	"undefined_task":     NodeTypeUndefinedTask,
	"xor":                NodeTypeXor,
	"or":                 NodeTypeOr,
	"and":                NodeTypeAnd,
	"subprocess":         NodeTypeSubprocess,
	"callActivity":       NodeTypeCallActivity,
	"eventSubprocess":    NodeTypeEventSubprocess,
	"transaction":        NodeTypeTransaction,
	"dataObject":         NodeTypeDataObject,
	"dataStore":          NodeTypeDataStore,
	"catchEvent":         NodeTypeCatchEvent,
	"throwEvent":         NodeTypeThrowEvent,
}

// parsePropertyFact reads eventType/2, eventType/3 and calls/2.
func parsePropertyFact(fact parser.Fact, t int, maxArgs int) (INode, error) {
	args := fact.Tail.Body
	if len(args) < 2 || len(args) > maxArgs {
		return nil, fmt.Errorf("Bad format: %s", fact.String())
	}
	p := &Property{id: randSeq(10), t: t, nodeId: args[0].Label(), value: args[1].Label()}
	if len(args) == 3 {
		p.detail = args[2].Label()
	}
	return p, nil
}

func parse(term parser.Term) (INode, error) {
	fact, ok := term.(parser.Fact)
	if !ok {
		// comments, rules and directives are not drawn
		return nil, nil
	}
	head := fact.Head.String()
	switch head {
	case "link":
		return parseLinkFact(fact)
	case "attachedTo":
		return parseRelationFact(fact, NodeTypeAttachment)
	case "compensates":
		return parseRelationFact(fact, NodeTypeCompensation)
	case "eventType":
		return parsePropertyFact(fact, NodeTypeEventType, 3)
	case "calls":
		return parsePropertyFact(fact, NodeTypeCall, 2)
	case "pool", "lane", "nonInterrupting":
		return parseNodeFact(fact)
	}
	if _, ok := nodeTypes[head]; ok {
		return parseNodeFact(fact)
	}
	// any other fact is not part of the diagram
	return nil, nil
}

func validate(nodes map[string]INode) error {
	for v := range maps.Values(nodes) {
		link, ok := v.(*Link)
		if ok {
			if link.Source(nodes) == nil {
				return fmt.Errorf("Bad reference: %s", link.srcId)
			}
			if link.Target(nodes) == nil {
				return fmt.Errorf("Bad reference: %s", link.trgtId)
			}
		}

		property, ok := v.(*Property)
		if ok && nodes[property.nodeId] == nil {
			return fmt.Errorf("Bad reference: %s", property.nodeId)
		}

		pool, ok := v.(*Pool)
		if ok {
			_, e := pool.Children(nodes)
			if e != nil {
				return e
			}
		}

		lane, ok := v.(*Lane)
		if ok {
			_, e := lane.Children(nodes)
			if e != nil {
				return e
			}
		}
	}
	return nil
}

// Build converts the facts of a program into a graph, indexed by node id.
func Build(program parser.Program) (map[string]INode, error) {
	nodes := make(map[string]INode, 0)
	for i := 0; i < len(program.Terms); i++ {
		n, e := parse(program.Terms[i])
		if e != nil {
			return nil, e
		}
		if link, ok := membership(program.Terms[i]); ok {
			link.order = i
			nodes[link.id] = link
		}
		if n != nil {
			// node/1 and task/1 are generic: they never replace what is
			// already known about the node, whatever the order of the facts
			if nodes[n.Id()] != nil && n.Type() == NodeTypeTask {
				continue
			}
			setOrder(n, i)
			if known := nodes[n.Id()]; known != nil {
				setOrder(n, orderOf(known))
			}
			nodes[n.Id()] = n
		}
	}
	e := validate(nodes)
	if e != nil {
		return nil, e
	}
	return nodes, nil
}

// orderOf is the rank of the fact that declares n: the diagram follows it.
func orderOf(n INode) int {
	switch n := n.(type) {
	case *Pool:
		return n.order
	case *Lane:
		return n.order
	case *Node:
		return n.order
	case *Link:
		return n.order
	}
	return 0
}

func setOrder(n INode, order int) {
	switch n := n.(type) {
	case *Pool:
		n.order = order
	case *Lane:
		n.order = order
	case *Node:
		n.order = order
	case *Link:
		n.order = order
	}
}
