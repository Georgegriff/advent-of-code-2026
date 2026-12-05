package microwave

func permsWithRepeatOfLength(buttons []*Button, k int) [][]*Button {
	if k == 0 {
		return [][]*Button{{}}
	}

	var result [][]*Button
	for _, btn := range buttons {
		for _, tail := range permsWithRepeatOfLength(buttons, k-1) {
			seq := append([]*Button{btn}, tail...)
			result = append(result, seq)
		}
	}
	return result
}

func AllPermsWithRepeatUpTo(buttons []*Button, maxLen int) [][]*Button {
	var all [][]*Button
	for k := 1; k <= maxLen; k++ {
		all = append(all, permsWithRepeatOfLength(buttons, k)...)
	}
	return all
}
