package nesting

func switchInSwitch(a, b int) int {
	switch a {
	case 1:
		switch b {
		case 2:
			return 2
		}
	}
	return 0
}

func typeSwitchThroughIfAndFor(v any, xs []int) int {
	switch v.(type) {
	case int:
		for range xs {
			if len(xs) > 1 {
				switch len(xs) {
				case 2:
					return 2
				}
			}
		}
	}
	return 0
}

func switchThenFor(a int, xs []int) int {
	n := 0
	switch a {
	case 1:
		n++
	}
	for range xs {
		switch n {
		case 1:
			n++
		}
	}
	return n
}
