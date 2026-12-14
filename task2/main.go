package main

func NewRoom(rows, cols int) [][]bool {
	room := make([][]bool, rows)

	for i := range room {
		room[i] = make([]bool, cols)
	}

	return room
}

func Reserve(room [][]bool, seat string) error {

}

func FindBlock(room [][]bool, k int) (string, bool) {

}

func ReserveBlock(room [][]bool, k int) ([]string, error) {

}

func Render(room [][]bool) string {

}

func Occupancy(room [][]bool) float64 {

}

func main() {}
