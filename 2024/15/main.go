package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/samber/lo"
)

type Robot struct {
	x, y int
}

func space(area [][]string, x, y int) bool {
	return area[x][y] == "."
}

func wall(area [][]string, x, y int) bool {
	return area[x][y] == "#"
}

func box(area [][]string, x, y int) bool {
	return area[x][y] == "O"
}

func moveto(area [][]string, px int, py int, dx int, dy int) bool {
	if space(area, px, py) {
		return true
	}

	if wall(area, px, py) {
		return false
	}
	if box(area, px, py) {
		return moveto(area, px+dx, py+dy, dx, dy)
	}
	return false
}

func shove(area [][]string, px int, py int, dx int, dy int, carrying bool) {
	if space(area, px, py) {
		if carrying {
			area[px][py] = "O"
		}
		return
	}
	if box(area, px, py) {
		shove(area, px+dx, py+dy, dx, dy, true)
		if !carrying {
			area[px][py] = "."
		}
	}
}

func one(area [][]string, moves []string, robot *Robot) {
	for _, move := range moves {
		var dx, dy int
		switch move {
		case "^":
			dx, dy = -1, 0
		case "v":
			dx, dy = 1, 0
		case "<":
			dx, dy = 0, -1
		case ">":
			dx, dy = 0, 1
		}

		newX, newY := robot.x+dx, robot.y+dy

		if moveto(area, newX, newY, dx, dy) {
			area[robot.x][robot.y] = "."
			shove(area, newX, newY, dx, dy, false)
			robot.x, robot.y = newX, newY
			area[robot.x][robot.y] = "@"
		}
	}

	for _, row := range area {
		fmt.Println(row)
	}

	total := 0
	for x, row := range area {
		for y, cell := range row {
			if cell == "O" {
				total += (100 * x) + y
			}
		}
	}

	fmt.Println(total)
}

func main() {
	raw, _ := os.ReadFile("data.txt")
	data := lo.Map(strings.Split(string(raw), "\n\n"), func(line string, _ int) string { return line })
	graph := strings.Split(data[0], "\n")
	moves := strings.Split(strings.TrimSpace(data[1]), "")

	area := make([][]string, len(graph))
	for i := range area {
		area[i] = make([]string, len(graph[i]))
	}

	var robot Robot
	for i, row := range graph {
		for j, cell := range row {
			if cell == '@' {
				robot = Robot{i, j}
			}
			area[i][j] = string(cell)
		}
	}

	for _, mat := range area {
		fmt.Println(mat)
	}
	fmt.Println(moves)
	fmt.Println(robot)

	one(area, moves, &robot)
}
