package bpmn

import (
	"slices"
	"strings"
)

const (
	cellWidth       = 160
	cellHeight      = 120
	labelWidth      = 30 // title strip of pools and lanes
	poolSpacing     = 40
	origin          = 80
	boundarySpacing = 40 // between the events of an activity
	boundaryRoom    = 14 // height needed below an activity, by event
)

// onGrid returns the node that has a cell of its own: a boundary event is
// drawn on its activity.
func (g *generator) onGrid(id string) string {
	if host := g.events.host[id]; host != nil {
		return host.id
	}
	return id
}

// columns gives each node a column on the right of its predecessors. Links
// that close a cycle are ignored. Data goes in the column of a node that uses
// it, the one that writes it if any.
func (g *generator) columns() map[string]int {
	next := map[string][]string{}
	hasPrev := map[string]bool{}
	column := map[string]int{}
	addLink := func(src, trgt string) {
		next[src] = append(next[src], trgt)
		hasPrev[trgt] = true
	}
	for _, link := range g.links {
		if !isData(link.Source(g.nodes)) && !isData(link.Target(g.nodes)) {
			addLink(g.onGrid(link.srcId), g.onGrid(link.trgtId))
		}
	}
	for _, c := range g.events.compensations {
		addLink(c.activity, c.handler)
	}

	var order []string // reverse topological order
	forward := map[string][]string{}
	state := map[string]int{} // 1: in progress, 2: done
	var visit func(id string)
	visit = func(id string) {
		state[id] = 1
		for _, n := range next[id] {
			if state[n] == 1 {
				continue
			}
			forward[id] = append(forward[id], n)
			if state[n] == 0 {
				visit(n)
			}
		}
		state[id] = 2
		order = append(order, id)
	}
	for _, starts := range []bool{true, false} {
		for _, p := range g.processes {
			for _, node := range p.nodes {
				if state[node.Id()] == 0 && hasPrev[node.Id()] != starts {
					visit(node.Id())
				}
			}
		}
	}

	for i := len(order) - 1; i >= 0; i-- {
		for _, n := range forward[order[i]] {
			column[n] = max(column[n], column[order[i]]+1)
		}
	}
	for id, host := range g.events.host {
		column[id] = column[host.id]
	}
	for _, p := range g.processes {
		for _, node := range p.nodes {
			if user := g.dataUser(node, column); user != "" {
				column[node.id] = column[user]
			}
		}
	}
	return column
}

// dataUser returns the node next to which some data is drawn, if any.
func (g *generator) dataUser(data *Node, column map[string]int) string {
	if !isData(data) {
		return ""
	}
	reader := ""
	for _, link := range g.links {
		if link.trgtId == data.id {
			return g.onGrid(link.srcId)
		}
		if id := g.onGrid(link.trgtId); link.srcId == data.id && (reader == "" || column[id] < column[reader]) {
			reader = id
		}
	}
	return reader
}

// rows gives each node a row in its lane, and each lane its number of rows. A
// node follows its predecessor on the same row when it can.
func (g *generator) rows(column map[string]int) (map[string]int, map[*Lane]int) {
	type cell struct {
		p           *process
		lane        *Lane
		column, row int
	}
	taken := map[cell]bool{}
	row := map[string]int{}
	count := map[*Lane]int{}
	rank := map[string]int{} // of the lanes, from top to bottom
	place := func(p *process, node *Node, wanted int) {
		c := cell{p, g.laneOf[node.id], column[node.id], wanted}
		for d := 1; taken[c]; d++ {
			if c.row = wanted - d; c.row < 0 || taken[c] {
				c.row = wanted + d
			}
		}
		taken[c] = true
		row[node.id] = c.row
		if c.lane != nil {
			count[c.lane] = max(count[c.lane], c.row+1)
		}
	}
	var data []*Node
	for i, p := range g.processes {
		nodes := slices.Clone(p.nodes)
		slices.SortStableFunc(nodes, func(a, b *Node) int { return column[a.id] - column[b.id] })
		for _, node := range nodes {
			rank[node.id] = i*(len(g.nodes)+1) + slices.Index(p.lanes, g.laneOf[node.id])
			switch {
			case g.events.host[node.id] != nil:
			case isData(node):
				data = append(data, node)
			default:
				wanted := 0
				for _, link := range g.links {
					src := g.onGrid(link.srcId)
					if g.onGrid(link.trgtId) == node.id && !isData(g.nodes[src]) && g.processOf[src] == p &&
						g.laneOf[src] == g.laneOf[node.id] && column[src] < column[node.id] {
						wanted = row[src]
						break
					}
				}
				place(p, node, wanted)
			}
		}
	}
	// Data goes on the side of the lane which is the closest to its user
	for _, node := range data {
		wanted := 0
		if user := g.dataUser(node, column); user != "" {
			switch {
			case rank[user] == rank[node.id]:
				wanted = row[user]
			case rank[user] > rank[node.id]:
				wanted = max(count[g.laneOf[node.id]]-1, 0)
			}
		}
		place(g.processOf[node.id], node, wanted)
	}
	return row, count
}

func shapeSize(tag string) (int, int) {
	switch {
	case strings.HasSuffix(tag, "Event"):
		return 36, 36
	case strings.HasSuffix(tag, "Gateway"):
		return 50, 50
	case tag == "bpmn:dataObjectReference":
		return 36, 50
	case tag == "bpmn:dataStoreReference":
		return 50, 50
	}
	return 100, 80
}

// diagram places every process one below the other, with at least a row per
// lane, then draws the links around the nodes and the labels around both.
func (g *generator) diagram(elements map[string]*xmlElement, participants map[*process]string) xmlDiagram {
	plane := xmlPlane{Id: g.newId("BPMNPlane")}
	column := g.columns()
	row, rowCount := g.rows(column)
	columnCount := 1
	for _, c := range column {
		columnCount = max(columnCount, c+1)
	}
	left := origin + 2*labelWidth
	width := columnCount*cellWidth + 2*labelWidth

	// Boundary events stick out of their activity and need more space
	rowHeight := cellHeight
	most := 0
	for _, p := range g.processes {
		for _, node := range p.nodes {
			attached := len(g.events.attached[node.Id()])
			if g.createdCompensation(node.Id()) != nil {
				attached++
			}
			most = max(most, attached)
		}
	}
	if most > 0 {
		rowHeight += 6 + boundaryRoom*most
	}

	c := canvas{left: left, columns: columnCount, rowHeight: rowHeight}
	boxes := map[string]bounds{}             // by node or pool id
	compensationBoxes := map[string]bounds{} // by activity id
	var named []int                          // shapes with a label outside, by index
	addShape := func(id string, horizontal bool, b bounds) {
		plane.Shapes = append(plane.Shapes, xmlShape{Id: g.newId(id + "_di"), BpmnElement: id, IsHorizontal: horizontal, Bounds: b})
	}
	addNode := func(id, tag, name string, b bounds) {
		if !strings.HasSuffix(strings.ToLower(tag), "task") && !isExpanded(tag) && name != "" {
			named = append(named, len(plane.Shapes))
			c.names = append(c.names, name)
		}
		c.boxes = append(c.boxes, b)
		addShape(id, false, b)
	}

	y := origin
	for _, p := range g.processes {
		top := y
		var lanes, nodes []func()
		// Nodes outside of any lane (nil) get their own rows
		for _, lane := range append([]*Lane{nil}, p.lanes...) {
			rows := rowCount[lane]
			for _, node := range p.nodes {
				if g.laneOf[node.Id()] != lane || g.events.host[node.Id()] != nil {
					continue
				}
				el := elements[node.Id()]
				w, h := shapeSize(el.XMLName.Local)
				attached := slices.Clone(g.events.attached[node.Id()])
				created := g.createdCompensation(node.Id())
				if created != nil {
					attached = append(attached, "")
				}
				spacing := boundarySpacing
				if n := len(attached); n > 1 {
					// leave room for the next column, even if events overlap
					spacing = min(spacing, (cellWidth-40)/(n-1))
					w = max(w, spacing*(n-1)+20)
				}
				b := bounds{
					X:      left + column[node.Id()]*cellWidth + (cellWidth-w)/2,
					Y:      y + row[node.Id()]*rowHeight + (rowHeight-h)/2,
					Width:  w,
					Height: h,
				}
				rows = max(rows, row[node.Id()]+1)
				boxes[node.Id()] = b
				nodes = append(nodes, func() { addNode(el.Id, el.XMLName.Local, el.Name, b) })

				for i, id := range attached {
					// centered on the bottom border
					eventBox := bounds{X: b.X + b.Width/2 + spacing*(2*i-len(attached)+1)/2 - 18, Y: b.Y + b.Height - 18, Width: 36, Height: 36}
					xmlId, name := "", ""
					if id == "" {
						xmlId = created.Id
						compensationBoxes[node.Id()] = eventBox
					} else {
						xmlId, name = g.ids[id], elements[id].Name
						boxes[id] = eventBox
					}
					nodes = append(nodes, func() { addNode(xmlId, "bpmn:boundaryEvent", name, eventBox) })
				}
			}
			if lane != nil {
				rows = max(rows, 1)
				b := bounds{X: origin + labelWidth, Y: y, Width: width - labelWidth, Height: rows * rowHeight}
				lanes = append(lanes, func() { addShape(g.ids[lane.Id()], true, b) })
			}
			for i := range rows {
				c.rows = append(c.rows, y+i*rowHeight)
			}
			y += rows * rowHeight
		}
		if y == top {
			c.rows = append(c.rows, y)
			y += rowHeight
		}
		if id, ok := participants[p]; ok {
			b := bounds{X: origin, Y: top, Width: width, Height: y - top}
			if p.pool != nil {
				boxes[p.pool.Id()] = b
			}
			addShape(id, true, b)
		}
		// Containers first: later shapes are drawn on top
		for _, draw := range append(lanes, nodes...) {
			draw()
		}
		y += poolSpacing
	}

	var wires []*wire
	for _, link := range g.links {
		w := &wire{
			id: g.linkIds[link], name: label(link.attr), src: link.srcId, trgt: link.trgtId,
			from: boxes[link.srcId], to: boxes[link.trgtId],
			gateway: isGateway(link.Source(g.nodes)), data: isData(link.Source(g.nodes)) || isData(link.Target(g.nodes)),
		}
		if g.events.host[link.srcId] != nil {
			w.leave = []int{down}
		}
		_, srcPool := link.Source(g.nodes).(*Pool)
		_, trgtPool := link.Target(g.nodes).(*Pool)
		switch {
		case srcPool && trgtPool:
			w.path = betweenPools(w.from, w.to)
		case srcPool:
			w.from, w.leave = poolGate(w.from, w.to)
		case trgtPool:
			w.to, w.arrive = poolGate(w.to, w.from)
		}
		wires = append(wires, w)
	}
	for _, comp := range g.events.compensations {
		from, ok := compensationBoxes[comp.activity]
		if !ok {
			from = boxes[comp.eventId]
		}
		wires = append(wires, &wire{id: comp.id, src: comp.id, trgt: comp.handler, from: from, to: boxes[comp.handler], leave: []int{down}})
	}
	c.route(wires)
	shapeLabels, wireLabels := c.placeLabels(named, plane.Shapes, wires)
	for i, shape := range named {
		plane.Shapes[shape].Label = &xmlLabel{Bounds: shapeLabels[i]}
	}
	for i, w := range wires {
		edge := xmlEdge{Id: g.newId(w.id + "_di"), BpmnElement: w.id, Waypoints: w.path}
		if w.name != "" {
			edge.Label = &xmlLabel{Bounds: wireLabels[i]}
		}
		plane.Edges = append(plane.Edges, edge)
	}
	return xmlDiagram{Id: g.newId("BPMNDiagram"), Plane: plane}
}

// isExpanded tells if the name of an element is written inside of it.
func isExpanded(tag string) bool {
	return tag == "bpmn:subProcess" || tag == "bpmn:callActivity" || tag == "bpmn:transaction"
}

// createdCompensation returns the boundary event added to an activity, if any.
func (g *generator) createdCompensation(activity string) *xmlElement {
	for _, c := range g.events.compensations {
		if c.activity == activity {
			return c.event
		}
	}
	return nil
}

// betweenPools links two pools.
func betweenPools(src, trgt bounds) []point {
	x := src.X + src.Width/2
	if src.Y < trgt.Y {
		return []point{{x, src.Y + src.Height}, {x, trgt.Y}}
	}
	return []point{{x, src.Y}, {x, trgt.Y + trgt.Height}}
}

// poolGate is the point of the border of a pool in front of a node, and the
// side it is on.
func poolGate(pool, node bounds) (bounds, []int) {
	x := node.X + node.Width/2
	if pool.Y < node.Y {
		return bounds{X: x, Y: pool.Y + pool.Height}, []int{down}
	}
	return bounds{X: x, Y: pool.Y}, []int{up}
}
