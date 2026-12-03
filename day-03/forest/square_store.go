package forest

type SquareStore struct {
	squares map[string]*Square
}

func (s *SquareStore) Add(square *Square) {
	// check if square is already in the store by checking strings, then add if not present already
	newSquareKey := square.String()
	if s.squares[newSquareKey] != nil {
		// fmt.Printf("Square already exists %s\n", newSquareKey)
		return
	}
	// fmt.Printf("Adding square %s\n", newSquareKey)
	s.squares[newSquareKey] = square
}

func (s *SquareStore) Count() int {
	return len(s.squares)
}

func CreateSquareStore() *SquareStore {
	return &SquareStore{squares: make(map[string]*Square)}
}
