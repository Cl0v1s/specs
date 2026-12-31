package bpmn

import (
	"strings"
	"unicode/utf8"
)

const (
	charWidth     = 6
	lineHeight    = 15
	maxLabelWidth = 90 // where bpmn.io wraps the text
)

// textSize estimates the size of a label. Once wrapped, it may be as wide as
// allowed.
func textSize(text string) (int, int) {
	lines, width := 1, 0
	for _, word := range strings.Fields(text) {
		w := utf8.RuneCountInString(word) * charWidth
		if width > 0 && width+charWidth+w > maxLabelWidth {
			lines++
			width = 0
		}
		if width > 0 {
			width += charWidth
		}
		width += w
	}
	if lines > 1 {
		width = maxLabelWidth
	}
	return min(width, maxLabelWidth), lines * lineHeight
}

// placeLabels puts each label close to its shape or to the start of its link,
// where it hides the least. It returns the boxes of the labels of the shapes,
// then of the links.
func (c *canvas) placeLabels(named []int, shapes []xmlShape, wires []*wire) ([]bounds, []bounds) {
	var lines, labels []bounds
	for _, w := range wires {
		for i := 1; i < len(w.path); i++ {
			lines = append(lines, segment(w.path[i-1], w.path[i]))
		}
	}
	// The first candidates are preferred
	place := func(candidates []bounds) bounds {
		var best bounds
		bestCost := -1
		for i, b := range candidates {
			cost := i
			for _, box := range c.boxes {
				if b.overlaps(box) {
					cost += 1000
				}
			}
			for _, other := range labels {
				if b.overlaps(other) {
					cost += 1000
				}
			}
			for _, line := range lines {
				if b.overlaps(line) {
					cost += 300
				}
			}
			for _, y := range c.rows {
				if b.overlaps(bounds{X: c.left, Y: y, Width: c.columns * cellWidth, Height: 1}) {
					cost += 20 // may be the border of a lane
				}
			}
			if bestCost < 0 || cost < bestCost {
				best, bestCost = b, cost
			}
		}
		labels = append(labels, best)
		return best
	}

	shapeLabels := make([]bounds, len(named))
	for i, index := range named {
		w, h := textSize(c.names[i])
		b := shapes[index].Bounds
		m := b.center()
		below, above := b.Y+b.Height+4, b.Y-h-4
		shapeLabels[i] = place([]bounds{
			{m.X - w/2, below, w, h},
			{m.X - w/2, above, w, h},
			{b.X + b.Width + 4, m.Y - h/2, w, h},
			{m.X + 6, below, w, h},
			{m.X - w - 6, below, w, h},
			{m.X - w - 6, above, w, h},
			{m.X + 6, above, w, h},
			{b.X - w - 4, m.Y - h/2, w, h},
		})
	}
	wireLabels := make([]bounds, len(wires))
	for i, wire := range wires {
		if wire.name == "" {
			continue
		}
		w, h := textSize(wire.name)
		var candidates []bounds
		for j := 1; j < len(wire.path); j++ {
			a, b := wire.path[j-1], wire.path[j]
			if a.Y == b.Y {
				near, middle := a.X+6, (a.X+b.X-w)/2
				if b.X < a.X {
					near = a.X - w - 6
				}
				for _, x := range []int{near, middle} {
					candidates = append(candidates, bounds{x, a.Y - h - 2, w, h}, bounds{x, a.Y + 3, w, h})
				}
			} else {
				near, middle := a.Y+5, (a.Y+b.Y-h)/2
				if b.Y < a.Y {
					near = a.Y - h - 5
				}
				for _, y := range []int{near, middle} {
					candidates = append(candidates, bounds{a.X + 5, y, w, h}, bounds{a.X - w - 5, y, w, h})
				}
			}
		}
		wireLabels[i] = place(candidates)
	}
	return shapeLabels, wireLabels
}
