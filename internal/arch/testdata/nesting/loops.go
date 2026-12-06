package nesting

func direct(grid [][]int) int {
	n := 0
	for _, row := range grid {
		for _, v := range row {
			n += v
		}
	}
	return n
}

func throughIf(xs []int, on bool) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		if on {
			for range xs {
				n++
			}
		}
	}
	return n
}

func triple(xs []int) int {
	n := 0
	for range xs {
		for range xs {
			for range xs {
				n++
			}
		}
	}
	return n
}

func sequential(xs []int) int {
	n := 0
	for range xs {
		n++
	}
	for range xs {
		n++
	}
	return n
}

func closure(xs []int) int {
	n := 0
	for range xs {
		func() {
			for range xs {
				n++
			}
		}()
	}
	return n
}
