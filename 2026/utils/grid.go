package utils

type Grid []string
type Coordinate struct{ X, Y int }

func (c Coordinate) Offset(x, y int) Coordinate {
	return Coordinate{c.X + x, c.Y + y}
}

func (c Coordinate) In(g Grid) bool {
	return c.X >= 0 && c.X < len(g[0]) && c.Y >= 0 && c.Y < len(g)
}

func (g Grid) At(c Coordinate) byte {
	return g[c.Y][c.X]
}
