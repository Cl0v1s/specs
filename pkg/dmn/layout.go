package dmn

import (
	"cmp"
	"slices"
)

const (
	width  = 130.0
	height = 44.0
	gapX   = 14.0
	gapY   = 56.0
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
		if level > 0 {
			sortByDependents(row, rows[:level])
		}
		offset := float64(widest-len(row)) * (width + gapX) / 2
		for i, n := range row {
			n.x = offset + float64(i)*(width+gapX)
			n.y = float64(level) * (height + gapY)
		}
	}
}

// sortByDependents orders a level after the places of the nodes requiring each
// one, which are already laid out: the arrows cross less.
func sortByDependents(row []*node, above [][]*node) {
	center := func(required *node) float64 {
		sum, count := 0.0, 0
		for _, level := range above {
			for _, n := range level {
				if slices.Contains(n.requires, required) {
					sum += n.x
					count++
				}
			}
		}
		return sum / float64(count)
	}
	slices.SortStableFunc(row, func(a, b *node) int { return cmp.Compare(center(a), center(b)) })
}
