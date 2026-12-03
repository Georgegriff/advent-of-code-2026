package main

import "strings"

func PrintGrid(byXY map[int]map[int]*Tree, xMax, yMax int) string {
	var printer strings.Builder
	printer.WriteByte('\n')
	for y := 0; y <= yMax; y++ {
		for x := 0; x <= xMax; x++ {
			if byXY[x][y] != nil {
				printer.WriteByte('#')
			} else {
				printer.WriteByte('.')
			}
		}
		if y != yMax {
			printer.WriteByte('\n')
		}
	}
	return printer.String()
}
