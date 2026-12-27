package main

type shape interface {
	area() int
}
type point struct{ x int }

func (p *point) area() int { return p.x }

func main() {
	var s shape = point{1}
	put_byte(s.area())
}
