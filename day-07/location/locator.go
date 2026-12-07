package location

import "log"

type Locator struct {
	locations map[string]*Location
}

func CreateLocator() *Locator {
	locations := make(map[string]*Location)
	return &Locator{
		locations: locations,
	}
}

func (locator *Locator) AddLocation(location *Location) {
	locator.locations[location.ID] = location
}

func (locator *Locator) GetLocation(id string) *Location {
	return locator.locations[id]
}

func (locator *Locator) Locate(id string) (*Coordinates, *Location) {
	location := locator.GetLocation(id)
	if location.Kind.Kind() == COORDS {
		coordinates, ok := location.Kind.(Coordinates)
		if !ok {
			log.Fatal("Kind is not coordinates")
		}
		return &coordinates, location
	} else if location.Kind.Kind() == BETWEEN {
		between, ok := location.Kind.(Between)
		if !ok {
			log.Fatal("Kind is not between")
		}
		targetFromCoordinates, _ := locator.Locate(between.FromID)
		targetToCoordinates, _ := locator.Locate(between.ToID)
		location.Kind = Coordinates{
			X: (targetFromCoordinates.X + targetToCoordinates.X) / 2,
			Y: (targetFromCoordinates.Y + targetToCoordinates.Y) / 2,
		}
	} else if location.Kind.Kind() == OFFSET {
		offset, ok := location.Kind.(Offset)
		if !ok {
			log.Fatal("Kind is not coordinates")
		}
		targetCoordinates, _ := locator.Locate(offset.FromID)
		location.Kind = Coordinates{
			X: targetCoordinates.X + offset.XOffset,
			Y: targetCoordinates.Y + offset.YOffset,
		}
	}

	return locator.Locate(location.ID)
}
