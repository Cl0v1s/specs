package bpmn

import (
	"container/heap"
	"slices"
)

// Links are drawn on a grid of lines: the middle of the columns and rows, and
// a few tracks in the gaps between them. Each one takes the cheapest path
// around the nodes, given the links already drawn.

// Costs, in pixels: a detour of that length is preferred.
const (
	bendCost    = 40
	crossCost   = 60
	overlapCost = 2000 // on a link that has nothing in common
	forkCost    = 300  // on a link with the same source
	mergeCost   = 1    // on a link with the same target
	portCost    = 150  // leave from a side already used
	branchCost  = 500  // same, for a gateway: its branches must be told apart
	facingCost  = 300  // leave from a side where a link arrives, or the opposite
	eventCost   = 300  // use the side of the boundary events
)

const clearance = 4 // between a node and the links that pass by

// wire is a link to draw.
type wire struct {
	id, name  string
	src, trgt string
	from, to  bounds
	gateway   bool  // starts from a gateway
	data      bool  // starts from or arrives to data
	leave     []int // sides it can start from, any by default
	arrive    []int
	path      []point
}

// canvas is what the links and the labels are drawn on.
type canvas struct {
	left, columns, rowHeight int
	rows                     []int    // top of each row
	boxes                    []bounds // of the nodes
	names                    []string // written outside of their shape
}

const (
	right = iota
	down
	left
	up
)

var steps = [4]point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

func (b bounds) center() point {
	return point{b.X + b.Width/2, b.Y + b.Height/2}
}

// port is the middle of a side.
func (b bounds) port(side int) point {
	c := b.center()
	switch side {
	case right:
		c.X = b.X + b.Width
	case down:
		c.Y = b.Y + b.Height
	case left:
		c.X = b.X
	case up:
		c.Y = b.Y
	}
	return c
}

func (b bounds) grow(margin int) bounds {
	return bounds{b.X - margin, b.Y - margin, b.Width + 2*margin, b.Height + 2*margin}
}

func (b bounds) overlaps(o bounds) bool {
	return b.X < o.X+o.Width && o.X < b.X+b.Width && b.Y < o.Y+o.Height && o.Y < b.Y+b.Height
}

// segment returns the box around a horizontal or vertical line.
func segment(a, b point) bounds {
	return bounds{min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X) - min(a.X, b.X) + 1, max(a.Y, b.Y) - min(a.Y, b.Y) + 1}
}

type spot struct{ x, y int } // indexes of a point of the grid

type router struct {
	boxes  []bounds
	xs, ys []int
	free   map[spot][2]bool    // can go right, down
	used   map[spot][2][]*wire // that go right, down
	ports  map[point][]portUse
}

type portUse struct {
	leaving bool
	node    string
}

func (c *canvas) route(wires []*wire) {
	r := &router{boxes: c.boxes, free: map[spot][2]bool{}, used: map[spot][2][]*wire{}, ports: map[point][]portUse{}}
	for i := range c.columns {
		x := c.left + i*cellWidth
		r.xs = append(r.xs, x-16, x-10, x-4, x, x+4, x+10, x+16, x+cellWidth/2)
	}
	end := c.left + c.columns*cellWidth
	r.xs = append(r.xs, end-16, end-10, end-4)
	for _, y := range c.rows {
		bottom := y + c.rowHeight
		r.ys = append(r.ys, y+4, y+10, y+c.rowHeight/2, bottom-10, bottom-4)
	}
	for _, w := range wires {
		if w.leave != nil || w.arrive != nil {
			r.xs = append(r.xs, w.from.center().X, w.to.center().X)
		}
	}
	slices.Sort(r.xs)
	r.xs = slices.Compact(r.xs)
	slices.Sort(r.ys)
	r.ys = slices.Compact(r.ys)
	for x := range r.xs {
		for y := range r.ys {
			var free [2]bool
			for dir := range free {
				nx, ny := x+steps[dir].X, y+steps[dir].Y
				free[dir] = nx < len(r.xs) && ny < len(r.ys)
				if free[dir] {
					line := segment(point{r.xs[x], r.ys[y]}, point{r.xs[nx], r.ys[ny]})
					free[dir] = !slices.ContainsFunc(c.boxes, func(b bounds) bool { return b.grow(clearance).overlaps(line) })
				}
			}
			r.free[spot{x, y}] = free
		}
	}

	// The shortest links first: the others have to go around them
	order := slices.Clone(wires)
	distance := func(w *wire) int {
		a, b := w.from.center(), w.to.center()
		d := max(a.X-b.X, b.X-a.X) + max(a.Y-b.Y, b.Y-a.Y)
		if b.X < a.X {
			d += 10000 // back to a previous step
		}
		return d
	}
	slices.SortStableFunc(order, func(a, b *wire) int { return distance(a) - distance(b) })
	for _, w := range order {
		if w.path == nil {
			r.draw(w)
		}
	}
}

// step is a position of the search: a point, and the direction it was reached
// from.
type step struct {
	at  spot
	dir int
}

type candidate struct {
	step
	cost, rank int
}

type queue []candidate

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].cost != q[j].cost {
		return q[i].cost < q[j].cost
	}
	return q[i].rank < q[j].rank // keeps the output stable
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(candidate)) }
func (q *queue) Pop() any {
	last := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return last
}

// outside returns the first point of the grid in front of a side.
func (r *router) outside(b bounds, side int) (spot, bool) {
	p := b.port(side)
	x, okX := slices.BinarySearch(r.xs, p.X)
	y, okY := slices.BinarySearch(r.ys, p.Y)
	switch side {
	case right:
		x, okX = slices.BinarySearch(r.xs, p.X+clearance+1)
		okX = x < len(r.xs)
	case left:
		x, _ = slices.BinarySearch(r.xs, p.X-clearance)
		x--
		okX = x >= 0
	case down:
		y, _ = slices.BinarySearch(r.ys, p.Y+clearance+1)
		okY = y < len(r.ys)
	case up:
		y, _ = slices.BinarySearch(r.ys, p.Y-clearance)
		y--
		okY = y >= 0
	}
	return spot{x, y}, okX && okY
}

// sideCost makes the flow go from left to right.
func (r *router) sideCost(w *wire, side int, leaving bool) int {
	b, node, natural := w.to, w.trgt, left
	if leaving {
		b, node, natural = w.from, w.src, right
	}
	cost := 0
	if !w.data && side != natural {
		cost = 40
		if side == (natural+2)%4 {
			cost = 80
		} else if leaving && w.gateway {
			cost = 5
		}
	}
	for _, use := range r.ports[b.port(side)] {
		switch {
		case use.node != node:
		case use.leaving != leaving:
			cost += facingCost
		case leaving && w.gateway:
			cost += branchCost
		case leaving && !w.data:
			cost += portCost
		}
	}
	if side == down && slices.ContainsFunc(r.boxes, func(o bounds) bool { return o.Y > b.Y && o.overlaps(b) }) {
		cost += eventCost
	}
	return cost
}

// taken is the cost of a line of the grid given the links already on it.
func (r *router) taken(w *wire, at spot, axis int) int {
	cost := 0
	for _, other := range r.used[at][axis] {
		switch {
		case other.trgt == w.trgt, other.src == w.src && w.data && other.data:
			cost += mergeCost
		case other.src == w.src:
			cost += forkCost
		default:
			cost += overlapCost
		}
	}
	return cost
}

// crossings counts the links that a line going along axis meets at a point.
func (r *router) crossings(w *wire, at spot, axis int) int {
	met := map[*wire]bool{}
	before := at
	if axis == right {
		before.y--
	} else {
		before.x--
	}
	for _, p := range []spot{at, before} {
		for _, other := range r.used[p][1-axis] {
			if other.trgt != w.trgt {
				met[other] = true
			}
		}
	}
	return len(met)
}

func (r *router) draw(w *wire) {
	best := map[step]int{}
	previous := map[step]step{}
	q := &queue{}
	rank := 0
	push := func(s step, cost int) bool {
		if known, ok := best[s]; ok && known <= cost {
			return false
		}
		best[s] = cost
		rank++
		heap.Push(q, candidate{s, cost, rank})
		return true
	}
	for side := range steps {
		if w.leave != nil && !slices.Contains(w.leave, side) {
			continue
		}
		if at, ok := r.outside(w.from, side); ok {
			push(step{at, side}, r.sideCost(w, side, true))
		}
	}
	arrivals := map[step]int{} // cost of the last line, by side
	for side := range steps {
		if w.arrive != nil && !slices.Contains(w.arrive, side) {
			continue
		}
		if at, ok := r.outside(w.to, side); ok {
			arrivals[step{at, side}] = r.sideCost(w, side, false)
		}
	}

	var last step
	lastSide, total := -1, 0
	for q.Len() > 0 {
		c := heap.Pop(q).(candidate)
		if c.cost > best[c.step] {
			continue
		}
		if lastSide >= 0 && c.cost >= total {
			break
		}
		for side := range steps {
			extra, ok := arrivals[step{c.at, side}]
			entering := (side + 2) % 4
			if !ok || c.dir == side {
				continue
			}
			cost := c.cost + extra
			if c.dir != entering {
				cost += bendCost
			}
			if lastSide < 0 || cost < total {
				last, lastSide, total = c.step, side, cost
			}
		}
		for dir, d := range steps {
			if dir == (c.dir+2)%4 {
				continue
			}
			to := spot{c.at.x + d.X, c.at.y + d.Y}
			line, axis := c.at, dir%2
			if dir == left || dir == up {
				line = to
			}
			if !r.free[line][axis] {
				continue
			}
			cost := c.cost + max(r.xs[to.x]-r.xs[c.at.x], r.xs[c.at.x]-r.xs[to.x]) + max(r.ys[to.y]-r.ys[c.at.y], r.ys[c.at.y]-r.ys[to.y])
			if dir != c.dir {
				cost += bendCost
			}
			cost += r.taken(w, line, axis) + crossCost*r.crossings(w, to, axis)
			if s := (step{to, dir}); push(s, cost) {
				previous[s] = c.step
			}
		}
	}
	if lastSide < 0 {
		w.path = []point{w.from.center(), w.to.center()} // enclosed by nodes
		return
	}

	path := []point{w.to.port(lastSide)}
	first := last
	for s, ok := last, true; ok; s, ok = previous[s] {
		first = s
		path = append(path, point{r.xs[s.at.x], r.ys[s.at.y]})
		if from, ok := previous[s]; ok {
			line := s.at
			if s.dir == right || s.dir == down {
				line = from.at
			}
			used := r.used[line]
			used[s.dir%2] = append(used[s.dir%2], w)
			r.used[line] = used
		}
	}
	path = append(path, w.from.port(first.dir))
	slices.Reverse(path)
	w.path = straighten(path)
	r.ports[w.from.port(first.dir)] = append(r.ports[w.from.port(first.dir)], portUse{true, w.src})
	r.ports[w.to.port(lastSide)] = append(r.ports[w.to.port(lastSide)], portUse{false, w.trgt})
}

// straighten removes the points in the middle of a line.
func straighten(path []point) []point {
	out := path[:1:1]
	for i := 1; i < len(path); i++ {
		if path[i] == out[len(out)-1] {
			continue
		}
		if n := len(out); n > 1 && (out[n-2].X == out[n-1].X && out[n-1].X == path[i].X || out[n-2].Y == out[n-1].Y && out[n-1].Y == path[i].Y) {
			out[n-1] = path[i]
			continue
		}
		out = append(out, path[i])
	}
	return out
}
