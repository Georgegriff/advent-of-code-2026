package location

import (
	"aoc/utils"
	"log"
	"strings"
)

func parseCoordinateString(input string) (int, int) {
	parts := strings.Split(input, ",")
	if len(parts) < 2 {
		log.Fatal("Invalid coordinate string")
	}
	x := utils.Atoi(parts[0])
	y := utils.Atoi(parts[1])
	return x, y
}

func ParseLocation(input string) *Location {
	// should probably tokenize and parse but lazy today
	initialSplit := strings.Split(input, " is ")
	if len(initialSplit) < 2 {
		log.Fatal("Invalid location format, location not found")
	}
	id := initialSplit[0]
	kindStr := initialSplit[1]
	if strings.Contains(kindStr, "between") {
		betweenParts := strings.Split(kindStr, "between ")
		if len(betweenParts) < 2 {
			log.Fatal("Invalid between string format")
		}
		locationStr := strings.Split(betweenParts[1], " and ")
		if len(locationStr) < 2 {
			log.Fatal("Invalid between location string")
		}
		return &Location{
			ID: id,
			Kind: Between{
				FromLabel: locationStr[0],
				ToLabel:   locationStr[1],
			},
		}
	} else if strings.Contains(kindStr, "from") {
		offsetParts := strings.Split(kindStr, " from ")
		if len(offsetParts) < 2 {
			log.Fatal("Invalid offset string format")
		}
		x, y := parseCoordinateString(offsetParts[0])
		fromId := offsetParts[1]
		return &Location{
			ID: id,
			Kind: Offset{
				FromID:  fromId,
				XOffset: x,
				YOffset: y,
			},
		}
	} else if strings.Contains(kindStr, "at") {
		coordStrParts := strings.Split(kindStr, "at ")
		if len(coordStrParts) > 2 {
			log.Fatal("Invalid coordinate string format")
		}
		x, y := parseCoordinateString(coordStrParts[1])

		return &Location{
			ID: id,
			Kind: Coordinates{
				x: x, y: y,
			},
		}
	} else {
		log.Fatal("Unsupported string format")
	}

	return nil
}
