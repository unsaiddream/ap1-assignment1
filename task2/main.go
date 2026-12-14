package main

import (
	"fmt"
	"strconv"
	"strings"
)

func NewRoom(rows, cols int) [][]bool {
	room := make([][]bool, rows)

	for i := range room {
		room[i] = make([]bool, cols)
	}

	return room
}

func Reserve(room [][]bool, seat string) error {
	if len(seat) < 2 || seat[0] < 'A' || seat[0] > 'Z' {
		return fmt.Errorf("invalid seat %q", seat)
	}

	row := int(seat[0] - 'A')

	number, err := strconv.Atoi(seat[1:])
	if err != nil {
		return fmt.Errorf("invalid seat %q", seat)
	}

	col := number - 1

	if row >= len(room) || col < 0 || col >= len(room[row]) {
		return fmt.Errorf("seat %s does not exist", seat)
	}

	if room[row][col] {
		return fmt.Errorf("seat %s is already taken", seat)
	}

	room[row][col] = true
	return nil
}

func FindBlock(room [][]bool, k int) (string, bool) {
	if k <= 0 {
		return "", false
	}

	for i, row := range room {
		count := 0

		for j, taken := range row {
			if !taken {
				count++
			} else {
				count = 0
			}

			if count == k {
				start := j - k + 1
				seat := fmt.Sprintf("%c%d", 'A'+i, start+1)
				return seat, true
			}
		}
	}

	return "", false
}

func ReserveBlock(room [][]bool, k int) ([]string, error) {
	start, found := FindBlock(room, k)

	if !found {
		return nil, fmt.Errorf("no block of %d free seats", k)
	}

	row := int(start[0] - 'A')
	number, _ := strconv.Atoi(start[1:])
	col := number - 1

	seats := make([]string, 0, k)

	for i := 0; i < k; i++ {
		room[row][col+i] = true

		seat := fmt.Sprintf("%c%d", 'A'+row, col+i+1)
		seats = append(seats, seat)
	}

	return seats, nil
}

func Render(room [][]bool) string {
	if len(room) == 0 {
		return ""
	}

	var result strings.Builder

	result.WriteString(" ")

	for j := range room[0] {
		fmt.Fprintf(&result, " %d", j+1)
	}

	result.WriteString("\n")

	for i, row := range room {
		fmt.Fprintf(&result, "%c", 'A'+i)

		for _, taken := range row {
			if taken {
				result.WriteString(" X")
			} else {
				result.WriteString(" .")
			}
		}

		result.WriteString("\n")
	}

	return result.String()
}

func Occupancy(room [][]bool) float64 {
	total := 0
	taken := 0

	for _, row := range room {
		for _, seat := range row {
			total++

			if seat {
				taken++
			}
		}
	}

	if total == 0 {
		return 0
	}

	return float64(taken) / float64(total) * 100
}

func main() {
	room := NewRoom(4, 8)

	seats := []string{
		"A3", "A4", "B1", "B2", "B3", "B7", "C5", "D2",
		"Z1", "A9", "A3", "B",
	}

	for _, seat := range seats {
		err := Reserve(room, seat)

		if err != nil {
			fmt.Println("error:", err)
		}
	}

	for _, k := range []int{3, 6, 7} {
		block, err := ReserveBlock(room, k)

		if err != nil {
			fmt.Println("block error:", err)
		} else {
			fmt.Printf("block of %d: %v\n", k, block)
		}
	}

	fmt.Print(Render(room))
	fmt.Printf("occupancy: %.1f%%\n", Occupancy(room))

}
