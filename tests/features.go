package main

const (
	size  = 100
	third = 2
)

type pair struct {
	number int
	letter byte
	list   [5]int32
}

var numbers [size]int
var line [20]byte
var pairs [4]pair

func put_number(n int) {
	if n < 0 {
		put_byte('-')
		n = -n
	}
	if n > 9 {
		put_number(n / 10)
	}
	put_byte('0' + n%10)
}

func put_text(text string) {
	for i := 0; i < len(text); i++ {
		put_byte(int(text[i]))
	}
}

func sum(a []int) int {
	s := 0
	for i := 0; i < len(a); i++ {
		s += a[i]
	}
	return s
}

func main() {
	length := 0
	for {
		b := get_byte()
		if b < 0 || b == '\n' {
			break
		}
		line[length] = byte(b)
		length++
	}
	for i := 0; i < length; i++ {
		for j := i + 1; j < length; j++ {
			if line[j] < line[i] {
				before := line[i]
				line[i] = line[j]
				line[j] = before
			}
		}
	}
	for i := 0; i < length; i++ {
		put_byte(int(line[i]))
	}
	for i := 0; i < size; i++ {
		numbers[i] = i*i - 50
	}
	put_byte(' ')
	put_number(sum(numbers[:]))
	put_byte(' ')
	put_number(-7 / 2)
	put_number(-7 % 3)
	pairs[third].number = 12
	pairs[2].letter = 'z'
	pairs[2].list[4] = 5
	put_number(pairs[2].number + int(pairs[2].list[4]))
	put_byte(int(pairs[2].letter))
	switch length {
	case 0:
		put_text("empty")
	case 7:
		put_text(" seven ")
	default:
		put_text("other")
	}
	put_number(3000000000 * 3)
	put_byte('\n')
	small := -17
	for i := 0; i < 7; i += 3 {
		put_number(small >> i)
		put_number(small << i)
		put_number(1000 >> i)
	}
	put_number(small >> 1)
	put_byte('\n')
	stop(0)
}
