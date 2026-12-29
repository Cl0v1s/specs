package bpmn

import "strings"

const (
	cellWidth   = 160
	cellHeight  = 120
	labelWidth  = 30 // title strip of pools and lanes
	poolSpacing = 40
	origin      = 80
)

// columns gives each node a column on the right of its predecessors. Links
// that close a cycle are ignored.
func (g *generator) columns() map[string]int {
	next := map[string][]string{}
	hasPrev := map[string]bool{}
	for _, link := range g.links {
		next[link.srcId] = append(next[link.srcId], link.trgtId)
		hasPrev[link.trgtId] = true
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

	column := map[string]int{}
	for i := len(order) - 1; i >= 0; i-- {
		for _, n := range forward[order[i]] {
			column[n] = max(column[n], column[order[i]]+1)
		}
	}
	return column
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

// diagram places every process one below the other, with a row per lane.
func (g *generator) diagram(elements map[string]*xmlElement, participants map[*process]string) xmlDiagram {
	plane := xmlPlane{Id: g.newId("BPMNPlane")}
	addShape := func(id string, horizontal bool, b bounds) {
		plane.Shapes = append(plane.Shapes, xmlShape{Id: g.newId(id + "_di"), BpmnElement: id, IsHorizontal: horizontal, Bounds: b})
	}

	column := g.columns()
	columnCount := 1
	for _, p := range g.processes {
		for _, node := range p.nodes {
			columnCount = max(columnCount, column[node.Id()]+1)
		}
	}
	left := origin + 2*labelWidth
	width := columnCount*cellWidth + 2*labelWidth

	boxes := map[string]bounds{} // by node or pool id
	y := origin
	for _, p := range g.processes {
		top := y
		var lanes, nodes []func()
		// Nodes outside of any lane (nil) get their own row
		for _, lane := range append([]*Lane{nil}, p.lanes...) {
			stacked := map[int]int{} // nodes by column
			rows := 0
			for _, node := range p.nodes {
				if g.laneOf[node.Id()] != lane {
					continue
				}
				el, col := elements[node.Id()], column[node.Id()]
				w, h := shapeSize(el.XMLName.Local)
				b := bounds{
					X:      left + col*cellWidth + (cellWidth-w)/2,
					Y:      y + stacked[col]*cellHeight + (cellHeight-h)/2,
					Width:  w,
					Height: h,
				}
				stacked[col]++
				rows = max(rows, stacked[col])
				boxes[node.Id()] = b
				nodes = append(nodes, func() { addShape(el.Id, false, b) })
			}
			if lane != nil {
				rows = max(rows, 1)
				b := bounds{X: origin + labelWidth, Y: y, Width: width - labelWidth, Height: rows * cellHeight}
				lanes = append(lanes, func() { addShape(g.ids[lane.Id()], true, b) })
			}
			y += rows * cellHeight
		}
		y = max(y, top+cellHeight)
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

	for _, link := range g.links {
		src, trgt := boxes[link.srcId], boxes[link.trgtId]
		var waypoints []point
		_, srcPool := link.Source(g.nodes).(*Pool)
		_, trgtPool := link.Target(g.nodes).(*Pool)
		if srcPool || trgtPool {
			waypoints = routeVertical(src, trgt, srcPool)
		} else {
			waypoints = route(src, trgt, column[link.trgtId]-column[link.srcId])
		}
		id := g.linkIds[link]
		plane.Edges = append(plane.Edges, xmlEdge{Id: g.newId(id + "_di"), BpmnElement: id, Waypoints: waypoints})
	}
	return xmlDiagram{Id: g.newId("BPMNDiagram"), Plane: plane}
}

// route goes from the right of src to the left of trgt. Links that do not
// reach the next column run below the row of src to avoid the other nodes.
func route(src, trgt bounds, span int) []point {
	start := point{src.X + src.Width, src.Y + src.Height/2}
	end := point{trgt.X, trgt.Y + trgt.Height/2}
	const gutter = 10
	before := trgt.X + trgt.Width/2 - cellWidth/2 + gutter
	if span == 1 {
		if start.Y == end.Y {
			return []point{start, end}
		}
		return []point{start, {before, start.Y}, {before, end.Y}, end}
	}
	after := src.X + src.Width/2 + cellWidth/2 - gutter
	below := start.Y + cellHeight/2 - gutter/2
	return []point{start, {after, start.Y}, {after, below}, {before, below}, {before, end.Y}, end}
}

// routeVertical links a pool to a node or to another pool.
func routeVertical(src, trgt bounds, srcPool bool) []point {
	x := src.X + src.Width/2
	if srcPool {
		x = trgt.X + trgt.Width/2
	}
	if src.Y < trgt.Y {
		return []point{{x, src.Y + src.Height}, {x, trgt.Y}}
	}
	return []point{{x, src.Y}, {x, trgt.Y + trgt.Height}}
}
