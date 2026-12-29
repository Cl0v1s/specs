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
	trackGap        = 7  // between their links
)

// columns gives each node a column on the right of its predecessors. Links
// that close a cycle are ignored.
func (g *generator) columns() map[string]int {
	next := map[string][]string{}
	hasPrev := map[string]bool{}
	// A boundary event is drawn on its activity: it shares its column
	column := map[string]int{}
	onGrid := func(id string) string {
		if host := g.events.host[id]; host != nil {
			return host.id
		}
		return id
	}
	addLink := func(src, trgt string) {
		next[src] = append(next[src], trgt)
		hasPrev[trgt] = true
	}
	for _, link := range g.links {
		addLink(onGrid(link.srcId), onGrid(link.trgtId))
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
		rowHeight += 6 + 2*trackGap*most
	}

	boxes := map[string]bounds{}             // by node or pool id
	compensationBoxes := map[string]bounds{} // by activity id
	tracks := map[bounds]track{}             // by box of boundary event
	y := origin
	for _, p := range g.processes {
		top := y
		var lanes, nodes []func()
		// Nodes outside of any lane (nil) get their own row
		for _, lane := range append([]*Lane{nil}, p.lanes...) {
			stacked := map[int]int{} // nodes by column
			rows := 0
			for _, node := range p.nodes {
				if g.laneOf[node.Id()] != lane || g.events.host[node.Id()] != nil {
					continue
				}
				el, col := elements[node.Id()], column[node.Id()]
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
					X:      left + col*cellWidth + (cellWidth-w)/2,
					Y:      y + stacked[col]*rowHeight + (rowHeight-h)/2,
					Width:  w,
					Height: h,
				}
				stacked[col]++
				rows = max(rows, stacked[col])
				boxes[node.Id()] = b
				nodes = append(nodes, func() { addShape(el.Id, false, b) })

				for i, id := range attached {
					// centered on the bottom border
					eventBox := bounds{X: b.X + b.Width/2 + spacing*(2*i-len(attached)+1)/2 - 18, Y: b.Y + b.Height - 18, Width: 36, Height: 36}
					tracks[eventBox] = track{index: i, count: len(attached)}
					xmlId := ""
					if id == "" {
						xmlId = created.Id
						compensationBoxes[node.Id()] = eventBox
					} else {
						xmlId = g.ids[id]
						boxes[id] = eventBox
					}
					nodes = append(nodes, func() { addShape(xmlId, false, eventBox) })
				}
			}
			if lane != nil {
				rows = max(rows, 1)
				b := bounds{X: origin + labelWidth, Y: y, Width: width - labelWidth, Height: rows * rowHeight}
				lanes = append(lanes, func() { addShape(g.ids[lane.Id()], true, b) })
			}
			y += rows * rowHeight
		}
		y = max(y, top+rowHeight)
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
		} else if g.events.host[link.srcId] != nil {
			waypoints = routeBoundary(src, trgt, tracks[src])
		} else {
			waypoints = route(src, trgt, column[link.trgtId]-column[link.srcId], rowHeight)
		}
		id := g.linkIds[link]
		plane.Edges = append(plane.Edges, xmlEdge{Id: g.newId(id + "_di"), BpmnElement: id, Waypoints: waypoints})
	}
	for _, c := range g.events.compensations {
		src, ok := compensationBoxes[c.activity]
		if !ok {
			src = boxes[c.eventId]
		}
		plane.Edges = append(plane.Edges, xmlEdge{Id: g.newId(c.id + "_di"), BpmnElement: c.id, Waypoints: routeBoundary(src, boxes[c.handler], tracks[src])})
	}
	return xmlDiagram{Id: g.newId("BPMNDiagram"), Plane: plane}
}

// route goes from the right of src to the left of trgt. Links that do not
// reach the next column run below the row of src to avoid the other nodes.
func route(src, trgt bounds, span, rowHeight int) []point {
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
	below := start.Y + rowHeight/2 - gutter/2
	return []point{start, {after, start.Y}, {after, below}, {before, below}, {before, end.Y}, end}
}

// track is the rank of a boundary event among those of its activity.
type track struct{ index, count int }

// createdCompensation returns the boundary event added to an activity, if any.
func (g *generator) createdCompensation(activity string) *xmlElement {
	for _, c := range g.events.compensations {
		if c.activity == activity {
			return c.event
		}
	}
	return nil
}

// routeBoundary goes from the bottom of a boundary event to the left of trgt.
// Each event of an activity has its own track, so that the links stay apart.
func routeBoundary(src, trgt bounds, t track) []point {
	x := src.X + src.Width/2
	bottom := src.Y + src.Height
	below := bottom + trackGap*(t.count-t.index)
	before := trgt.X + trgt.Width/2 - cellWidth/2 + 2 + min(5*t.index, 20)
	y := trgt.Y + trgt.Height/2
	return []point{{x, bottom}, {x, below}, {before, below}, {before, y}, {trgt.X, y}}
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
