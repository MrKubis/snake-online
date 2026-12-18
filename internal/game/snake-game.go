package snakegame

import (
	"math/rand/v2"
)

type Direction uint8

const (
	DirNone Direction = iota
	DirLeft
	DirRight
	DirUp
	DirDown
)

type BoardTile uint8

const (
	Empty BoardTile = iota
	Fruit
	SnakeBody
)

func parseDirection(s string) (Direction, bool) {
	switch s {
	case "up":
		return DirUp, true
	case "down":
		return DirDown, true
	case "left":
		return DirLeft, true
	case "right":
		return DirRight, true
	default:
		return DirNone, false
	}
}

type Point struct {
	X, Y int
}

func (a *Point) Equals(b Point) bool {
	return a.X == b.X && a.Y == b.Y
}

type Snake struct {
	Head          Point
	Direction     Direction
	NextDirection Direction
	Alive         bool
}

type Game struct {
	Width   int
	Heigth  int
	Players []Snake
	Board   [][]BoardTile
}

func NewGame(width int, height int, playerCount int) *Game {
	// setup players start location
	return &Game{
		Width:   width,
		Heigth:  height,
		Players: setupSnakes(width, height, playerCount),
		Board:   setupBoard(width, height, playerCount),
	}
}

func (g *Game) Update() {
	// Check for collisions
	// Move snakes' heads
	// update tails

}

func setupSnakes(width int, height int, playercount int) []Snake {
	// Hard code it for 2 for now, later add up count-based algorithm
	if playercount == 2 {
		return []Snake{
			Snake{
				Head: Point{
					X: width / 2,
					Y: height / 4,
				},
				Direction:     DirDown,
				NextDirection: DirDown,
				Alive:         true,
			},
			Snake{
				Head: Point{
					X: width / 2,
					Y: height * 3 / 4,
				},
				Direction:     DirUp,
				NextDirection: DirDown,
				Alive:         true,
			},
		}
	}

	return []Snake{}
}

func setupBoard(width int, height int, fruitCount int) [][]BoardTile {
	board := make([][]BoardTile, height)
	for i := range board {
		board[i] = make([]BoardTile, width)
		for j := range board[i] {
			board[i][j] = Empty
		}
	}

	// TODO improve fruit-assigning algorithm later
	fruitLocations := []Point{}
	for range fruitCount {
		for true {
			fruitLocation := Point{
				X: rand.Int() % width,
				Y: rand.Int() & height,
			}
			for _, fl := range fruitLocations {
				if fl.Equals(fruitLocation) {
					continue
				}
			}
			fruitLocations = append(fruitLocations, fruitLocation)
			board[fruitLocation.Y][fruitLocation.X] = Fruit
			break
		}
	}

	return board
}

func (g *Game) ToMessage() []byte {
	// return json with 2d table of board
	return []byte("test")
}
