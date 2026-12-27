package pdf

// unit is what a page break cannot cut: a line, a table row, a signature line with its name.
type unit struct {
	gap, height float64 // gap is the space above, left out at the top of a page
	keep        bool    // stays on the page of the unit after it
	head        *unit   // repeated when this unit starts a page: the head of its table
	draw        func(top float64)
}

type placed struct {
	top  float64
	draw func(top float64)
}

// paginate puts units on pages between top and bottom. A chain of kept units moves to the next page together,
// unless it is longer than a page.
// shortcut: a single unit taller than a page runs off it; names and subjects are far shorter than that.
func paginate(units []unit, top, bottom float64) [][]placed {
	pages := [][]placed{nil}
	y := top
	add := func(u unit) {
		if y > top {
			y += u.gap
		}
		pages[len(pages)-1] = append(pages[len(pages)-1], placed{y, u.draw})
		y += u.height
	}
	for i, u := range units {
		need := u.gap + u.height
		for j := i; units[j].keep && j+1 < len(units); j++ {
			need += units[j+1].gap + units[j+1].height
		}
		// A unit already kept with the one before it stays there.
		chained := i > 0 && units[i-1].keep
		if y > top && (y+u.gap+u.height > bottom || !chained && y+need > bottom && need <= bottom-top) {
			pages = append(pages, nil)
			y = top
			if u.head != nil {
				add(*u.head)
			}
		}
		add(u)
	}
	return pages
}
