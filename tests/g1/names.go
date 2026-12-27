package main

// aince and ai, ab and bC have the same hash value in first_stage.f90. 9 is the number of the word iota
const (
	nine = 9
	five = 5
)

func main() {
	aince := 97
	ai := 98
	ab := 99
	bC := 100
	put_byte(aince)
	put_byte(ai)
	put_byte(ab)
	put_byte(bC)
	put_byte(48 + nine)
	put_byte(48 + five)
	put_byte(10)
}
