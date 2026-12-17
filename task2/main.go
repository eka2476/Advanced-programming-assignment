package main

import (
	"fmt"
	"strconv"
	"strings"
)

func NewRoom(rows, cols int) [][]bool {
	if rows < 0 || cols < 0 {
		return nil
	}
	room := make([][]bool, rows)
	for i := range room {
		room[i] = make([]bool, cols)
	}
	return room
}

func seatName(row, col int) string {
	return fmt.Sprintf("%c%d", 'A'+row, col+1)
}

func parseSeat(seat string) (int, int, error) {
	if len(seat) < 2 || seat[0] < 'A' || seat[0] > 'Z' {
		return 0, 0, fmt.Errorf("invalid seat %q", seat)
	}
	for _, digit := range seat[1:] {
		if digit < '0' || digit > '9' {
			return 0, 0, fmt.Errorf("invalid seat %q", seat)
		}
	}
	col, err := strconv.Atoi(seat[1:])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid seat %q", seat)
	}
	return int(seat[0]-'A'), col-1, nil
}

func Reserve(room [][]bool, seat string) error {
	row, col, err := parseSeat(seat)
	if err != nil {
		return err
	}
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
	for row, seats := range room {
		free := 0
		for col, taken := range seats {
			if taken {
				free = 0
			} else {
				free++
				if free == k {
					return seatName(row, col-k+1), true
				}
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
	row, col, err := parseSeat(start)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, k)
	for i := 0; i < k; i++ {
		room[row][col+i] = true
		names = append(names, seatName(row, col+i))
	}
	return names, nil
}

func Render(room [][]bool) string {
	if len(room) == 0 {
		return ""
	}
	var output strings.Builder
	width := len(strconv.Itoa(len(room[0])))
	fmt.Fprint(&output, " ")
	for col := range room[0] {
		fmt.Fprintf(&output, " %*d", width, col+1)
	}
	for row, seats := range room {
		fmt.Fprintf(&output, "\n%c", 'A'+row)
		for _, taken := range seats {
			symbol := "."
			if taken {
				symbol = "X"
			}
			fmt.Fprintf(&output, " %*s", width, symbol)
		}
	}
	return output.String()
}

func Occupancy(room [][]bool) float64 {
	total, taken := 0, 0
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
	for _, seat := range []string{"A3", "A4", "B1", "B2", "B3", "B7", "C5", "D2", "Z1", "A9", "A3", "B"} {
		if err := Reserve(room, seat); err != nil {
			fmt.Println("error:", err)
		}
	}
	for _, k := range []int{3, 6, 7} {
		seats, err := ReserveBlock(room, k)
		if err != nil {
			fmt.Println("block error:", err)
		} else {
			fmt.Printf("block of %d: %v\n", k, seats)
		}
	}
	fmt.Println(Render(room))
	fmt.Printf("occupancy: %.1f%%\n", Occupancy(room))
}
