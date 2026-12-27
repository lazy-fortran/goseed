// Everything that G1 knows. The expected output comes from the Go compiler.
package main

const (
	rows    = 3
	columns = 4
	total   = rows
	newline = '\n'
)

const (
	red = iota
	green
	blue
)

var table [12]int
var count, last int
var ready bool
var calls int

func out(s string) {
	for i := 0; i < len(s); i++ {
		put_byte(int(s[i]))
	}
}

func outNumber(n int) {
	if n < 0 {
		out("-")
		outNumber(0 - n)
		return
	}
	if n > 9 {
		outNumber(n / 10)
	}
	put_byte('0' + n%10)
}

func show(what string, n int) {
	out(what)
	out(" ")
	outNumber(n)
	put_byte(newline)
}

func isEven(n int) bool { // used by isOdd before it
	if n == 0 {
		return true
	}
	return isOdd(n - 1)
}

func isOdd(n int) bool {
	if n == 0 {
		return false
	}
	return isEven(n - 1)
}

func note(result bool) bool {
	calls++
	return result
}

func mixed(a int, s string, yes bool, t string, b int) int {
	if yes {
		return a*1000 + len(s)*100 + int(t[1]) - 'a' + b
	} else if len(s) > len(t) {
		return 1
	} else {
		return 2
	}
}

func find(s string, c int) int {
	for i := 0; i < len(s); i++ {
		if int(s[i]) == c {
			return i
		}
	}
	return 0 - 1
}

func pass(s string, c int) int { return find(s, c) }

func truth(b bool) {
	if b {
		out("true\n")
	} else {
		out("false\n")
	}
}

func operators(a int, b int) {
	show("sum", a+b)
	show("difference", a-b)
	show("product", a*b)
	show("quotient", a/b)
	show("remainder", a%b)
	show("and", a&b)
	show("left", a<<3)
	show("right", a>>1)
	truth(a == b)
	truth(a != b)
	truth(a < b)
	truth(a <= b)
	truth(a > b)
	truth(a >= b)
}

func leaves() {
	out("before return\n")
	return
	out("behind return\n")
}

func main() {
	leaves()
	operators(17, 5)
	operators(0-17, 5)
	operators(5, 5)
	show("precedence", 2+3*4-20/3%4<<1+1)
	show("parentheses", (2+3)*(4-20)/3)
	show("left to right", 100-10-1)
	truth(1+1 == 2 && 3 < 2 || !(4 > 5) && 6&3 == 2)
	show("iota", red*100+green*10+blue)
	show("constants", total*columns)

	for r := 0; r < rows; r++ {
		for c := 0; c < columns; c++ {
			table[r*columns+c] = r * c
		}
	}
	sum := 0
	i := 12
	for i > 0 {
		i--
		sum += table[i]
	}
	show("sum of the table", sum)
	table[table[5]+1] = 7
	show("index in an index", table[table[4]+2])

	truth(ready)
	ready = !ready
	truth(ready)
	count = 5
	count += 2 * 3
	count -= 1
	count++
	last = count
	last--
	show("changed", count*100+last)
	big := 1 << 40
	show("large", big+1)
	show("wraps", (big<<22)*2+5)

	truth(note(false) && note(true))
	truth(note(true) || note(false))
	show("calls", calls)
	truth(isEven(10))
	truth(isOdd(10))

	show("arguments", mixed(3, "four", true, "xyz", 9))
	show("arguments", mixed(3, "four", false, "xyz", 9))
	show("arguments", mixed(3, "four", false, "", 9))
	show("place", pass("where is it", 'i'))
	show("no place", pass("", 'i'))
	out("\"quotes\" and \\ // no comment\n")
	put_byte('\'')
	put_byte('\\')
	put_byte('\n')

	if count > 100 {
		out("wrong\n")
	}
	for last := 0; last < 2; last++ { // hides the variable outside of functions
		show("hidden", last)
	}
	show("not hidden", last)
	if true {
		name := 1
		show("scope", name)
	}
	name := false
	truth(name)
	no := false
	yes := true
	truth(no || no)
	truth(yes && no)
	same := count
	show("copy", same)

	c := get_byte()
	for c >= 0 {
		put_byte(c)
		c = get_byte()
	}
	count = 1 // is not the status
}
