package dmn

import (
	"cmp"
	"slices"
)

const (
	width  = 130.0
	height = 52.0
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
	for _, n := range nodes {
		if len(n.notes) > 0 {
			below := levels[n] + 1
			if len(rows) <= below {
				rows = append(rows, nil)
			}
			n.note = &node{notes: n.notes, noteOf: n}
			rows[below] = append(rows[below], n.note)
		}
	}
	widest := rowWidth(slices.MaxFunc(rows, func(a, b []*node) int { return cmp.Compare(rowWidth(a), rowWidth(b)) }))
	for level, row := range rows {
		if level > 0 {
			sortByDependents(row, rows[:level])
		}
		x := (widest - rowWidth(row)) / 2
		for _, n := range row {
			n.x = x
			n.y = float64(level) * (height + gapY)
			x += n.room() + gapX
		}
	}
}

func (n *node) noteSize() (float64, float64) {
	longest := 0
	for _, note := range n.notes {
		longest = max(longest, len(note))
	}
	return max(90, 6*float64(longest)+12), 15*float64(len(n.notes)) + 16
}

func (n *node) room() float64 {
	if n.noteOf == nil {
		return width
	}
	note, _ := n.noteSize()
	return note
}

func rowWidth(row []*node) float64 {
	total := -gapX
	for _, n := range row {
		total += n.room() + gapX
	}
	return total
}

func sortByDependents(row []*node, above [][]*node) {
	center := func(required *node) float64 {
		if required.noteOf != nil {
			return required.noteOf.x
		}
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
