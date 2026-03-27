package math

import (
	"math/rand"
	"slices"

	"github.com/cod3rboy/snakey-go/common"
)

var (
	DirUp    = Point{0, -1}
	DirDown  = Point{0, 1}
	DirLeft  = Point{-1, 0}
	DirRight = Point{1, 0}
)

type Point struct {
	X, Y int
}

func (p Point) Equals(other Point) bool {
	return p.X == other.X && p.Y == other.Y
}

func (p Point) Add(other Point) Point {
	return Point{
		X: p.X + other.X,
		Y: p.Y + other.Y,
	}
}

func (p Point) IsBadCollision(points []Point) bool {
	if p.X < 0 || p.Y < 0 ||
		p.X >= common.ScreenWidth/common.GridSize ||
		p.Y >= common.ScreenHeight/common.GridSize {
		return true
	}

	return slices.Contains(points, p)
}

func (p Point) Distance(p2 Point) int {
	return Abs(p.X-p2.X) + Abs(p.Y-p2.Y)
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func RandomPosition() Point {
	return Point{
		X: rand.Intn(common.ScreenWidth / common.GridSize),
		Y: rand.Intn(common.ScreenHeight / common.GridSize),
	}
}
