package colkit

// JoinBy returns merged pairs with equal selected keys in stable input order
func JoinBy[L any, R any, K comparable, O any](
	left []L,
	right []R,
	leftKey func(L) K,
	rightKey func(R) K,
	merge func(L, R) O,
) []O {
	joined := make([]O, 0)
	if len(left) == 0 {
		return joined
	}

	rightByKey := make(map[K][]R)
	for _, rightItem := range right {
		key := rightKey(rightItem)
		rightByKey[key] = append(rightByKey[key], rightItem)
	}

	for _, leftItem := range left {
		key := leftKey(leftItem)
		for _, rightItem := range rightByKey[key] {
			joined = append(joined, merge(leftItem, rightItem))
		}
	}

	return joined
}
