package patterns

func init() {
	logAll("first")
}

func logAll(items ...string) {
	for _, item := range items {
		println(item)
	}
}

func split(sum int) (x, y int) {
	x = sum / 2
	y = sum - x
	return
}
