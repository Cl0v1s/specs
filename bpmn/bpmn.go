package bpmn

import (
	"fmt"
	"maps"
	"math/rand"

	"bdx.town/specs/parser"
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

const (
	EventTypeMessage = iota
	EventTypeTimer
	EventTypeSignal
	EventTypeError
	EventTypeCompensation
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

type Node struct {
	id string
	t  int
}

func (n Node) Id() string {
	return n.id
}

func (n Node) Type() int {
	return n.t
}

type Pool struct {
	id string
	t  int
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
	id string
	t  int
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

func parseMemberOfFact(fact parser.Fact) (INode, error) {
	if len(fact.Tail.Body) != 2 {
		e := fmt.Errorf("Bad format: %s", fact.String())
		return nil, e
	}

	srcId := fact.Tail.Body[0].Label()
	targetId := fact.Tail.Body[1].Label()

	return &Link{id: randSeq(10), t: NodeTypeMember, srcId: srcId, trgtId: targetId}, nil

}

func parseNodeFact(fact parser.Fact) (INode, error) {
	head := fact.Head.String()

	// Get the first atom from the body (tail) to use as ID
	var id string
	atoms := fact.Tail.Body
	if len(atoms) == 1 {
		id = atoms[0].Label()
	} else {
		e := fmt.Errorf("Bad format: %s", fact.String())
		return nil, e
	}

	// Map atoms to node types based on bpmn.pl predicates
	switch head {
	case "xor":
		return &Node{id: id, t: NodeTypeXor}, nil
	case "and":
		return &Node{id: id, t: NodeTypeAnd}, nil
	case "or":
		return &Node{id: id, t: NodeTypeOr}, nil
	case "task":
		return &Node{id: id, t: NodeTypeTask}, nil
	case "subprocess":
		return &Node{id: id, t: NodeTypeSubprocess}, nil
	case "callActivity":
		return &Node{id: id, t: NodeTypeCallActivity}, nil
	case "eventSubprocess":
		return &Node{id: id, t: NodeTypeEventSubprocess}, nil
	case "transaction":
		return &Node{id: id, t: NodeTypeTransaction}, nil
	case "dataObject":
		return &Node{id: id, t: NodeTypeDataObject}, nil
	case "dataStore":
		return &Node{id: id, t: NodeTypeDataStore}, nil
	case "catchEvent":
		return &Node{id: id, t: NodeTypeCatchEvent}, nil
	case "throwEvent":
		return &Node{id: id, t: NodeTypeThrowEvent}, nil
	case "pool":
		return &Pool{id: id}, nil
	case "lane":
		return &Lane{id: id}, nil
	default:
		return &Node{id: id, t: NodeTypeTask}, nil
	}
}

func parse(term parser.Term) (INode, error) {
	fact, ok := term.(parser.Fact)
	if ok {
		head := fact.Head.String()
		switch head {
		case "link":
			return parseLinkFact(fact)
		case "memberOf":
			return parseMemberOfFact(fact)
		case "applies":
			// links a business rule to a task, nothing to draw
			return nil, nil
		default:
			return parseNodeFact(fact)
		}
	}
	// comments, rules and directives are not drawn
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
		if n != nil {
			nodes[n.Id()] = n
		}
	}
	e := validate(nodes)
	if e != nil {
		return nil, e
	}
	return nodes, nil
}
