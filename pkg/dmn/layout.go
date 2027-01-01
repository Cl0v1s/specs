package dmn

import "slices"

const (
	width  = 180.0
	height = 80.0
	gapX   = 30.0
	gapY   = 70.0
)

// layout puts each node above everything it requires, level by level.
func layout(nodes []*node) {
	levels := map[*node]int{}
	var visit func(n *node, level int)
	visit = func(n *node, level int) {
		if current, ok := levels[n]; ok && level <= current {
			return
		}
		levels[n] = level
		for _, required := range n.requires {
			visit(required, level+1)
		}
	}
	for _, n := range nodes {
		if len(n.fixed) > 0 {
			visit(n, 0)
		}
	}
	rows := [][]*node{}
	for _, n := range nodes {
		for len(rows) <= levels[n] {
			rows = append(rows, nil)
		}
		rows[levels[n]] = append(rows[levels[n]], n)
	}
	widest := len(slices.MaxFunc(rows, func(a, b []*node) int { return len(a) - len(b) }))
	for level, row := range rows {
		offset := float64(widest-len(row)) * (width + gapX) / 2
		for i, n := range row {
			n.x = offset + float64(i)*(width+gapX)
			n.y = float64(level) * (height + gapY)
		}
	}
}
