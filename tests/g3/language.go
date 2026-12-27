package main

import "unsafe"

type point struct{ x, y int }

func (p point) sum() int       { return p.x + p.y }
func (p *point) move(d int)    { p.x += d; p.y += d }
func (p point) String() string { return "(" + num(p.x) + "," + num(p.y) + ")" }

type shape interface {
	area() float64
	name() string
}
type square struct{ side float64 }
type circle struct {
	r float64
	point
}

func (s square) area() float64  { return s.side * s.side }
func (s square) name() string   { return "square" }
func (c *circle) area() float64 { return 3.25 * c.r * c.r }
func (c *circle) name() string  { return "circle" }

type stringer interface{ String() string }

func say(s ...string) {
	for i, t := range s {
		if i > 0 {
			put_byte(' ')
		}
		for j := 0; j < len(t); j++ {
			put_byte(int(t[j]))
		}
	}
	put_byte('\n')
}

func num(n int) string {
	if n < 0 {
		return "-" + num(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return num(n/10) + string(rune('0'+n%10))
}

func two(a, b int) (int, int)         { return b, a }
func named(a int) (r int, err string) { r = a * 2; err = "none"; return }
func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

const (
	A = iota
	B
	C
	_
	D = 1 << iota
	E
	big  = 1 << 100
	fine = big >> 98
)

type weekday int

const (
	mon weekday = iota
	tue
	wed
)

func (d weekday) String() string { return [...]string{"mon", "tue", "wed"}[d] }

var table = map[string]int{"one": 1, "two": 2, "three": 3}
var order = initial()
var later = order + 1

func initial() int { return base * 3 }

var base = len(table)

func init() { say("init", num(order), num(later)) }

func try(f func()) (result string) {
	defer func() {
		if r := recover(); r != nil {
			switch v := r.(type) {
			case string:
				result = "text " + v
			case error:
				result = "error " + v.Error()
			case int, int8:
				result = "number"
			default:
				result = "other"
			}
		}
	}()
	f()
	return "fine"
}

type myError struct{ code int }

func (e *myError) Error() string { return "code " + num(e.code) }

func fail(n int) error {
	if n == 0 {
		return nil
	}
	return &myError{n}
}

type node struct {
	left, right *node
	value       int
}

func (n *node) insert(v int) *node {
	if n == nil {
		return &node{value: v}
	}
	if v < n.value {
		n.left = n.left.insert(v)
	} else {
		n.right = n.right.insert(v)
	}
	return n
}
func (n *node) walk(f func(int)) {
	if n != nil {
		n.left.walk(f)
		f(n.value)
		n.right.walk(f)
	}
}

type small struct {
	a int8
	b uint16
	c int32
	d bool
	e float32
	f [3]byte
}

func numbers() {
	var a int8 = 127
	a++
	var b uint8 = 3
	b -= 5
	var c uint16 = 65535
	c += 2
	var d int32 = -7
	e := uint32(d)
	var f uint64 = 1<<64 - 1
	say(num(int(a)), num(int(b)), num(int(c)), num(int(d/2)), num(int(d%2)), num(int(e)), num(int(f/10)), num(int(f%10)), num(int(f>>63)))
	say(num(-7/2), num(-7>>1), num(int(d>>1)), num(7&^2), num(6^3), num(^5), num(1<<uint(b-250)))
	var s uint = 70
	say(num(1<<s), num(-1>>s), num(int(f>>s)), num(int(int32(-5)>>s)))
	x := 1.5
	y := float32(0.1)
	say(num(int(x*4)), num(int(y*1000000000)), num(int(float64(y)*1e12)), num(int(x/3*1000)), num(int(-x)))
	if x > 1 && x < 2 && !(x == 1) || x != x {
		say("real")
	}
	g := small{1, 2, 3, true, 2.5, [3]byte{1, 2, 3}}
	h := g
	h.f[1]++
	h.b--
	say(num(int(h.f[1])), num(int(g.f[1])), num(int(h.b)), num(int(h.e*2)), num(int(unsafe.Sizeof(g))), num(int(unsafe.Offsetof(g.e))))
	if g == h {
		say("wrong")
	}
	h = g
	if g == h {
		say("same")
	}
	z := complex(1, 2)
	say(num(int(real(z))), num(int(imag(z))))
}

func slices() {
	var s []int
	for i := 0; i < 20; i++ {
		s = append(s, i*i)
	}
	t := s[3:6]
	t = append(t, 100, 200)
	say(num(len(s)), num(s[6]), num(s[7]), num(len(t)), num(cap(s[2:4:6])))
	s = append(s[:2], s[4:]...)
	say(num(len(s)), num(s[2]), num(s[17]))
	s = append(s[:0], s[2], s[1], s[0])
	say(num(s[0]), num(s[1]), num(s[2]))
	b := []byte("hello")
	n := copy(b[1:], "EY")
	say(string(b), num(n), string(b[1:3]))
	b = append(b, " world"...)
	say(string(b))
	m := make([][]string, 3)
	m[1] = append(m[1], "a", "b")
	for i, r := range m {
		say(num(i), num(len(r)))
	}
	a := []int{1, 2, 3, 9: 0}[1:3]
	say(num(cap(a)))
	for i, r := range "aé€😀\xff" {
		say(num(i), num(int(r)))
	}
	q := [...]string{2: "c", 0: "a"}
	for i := range q {
		say(num(i), q[i])
	}
	p := &q
	for _, v := range p {
		say(v + ".")
	}
	r := []rune("aé€")
	say(num(len(r)), string(r[1:]))
}

func maps() {
	m := map[point]string{{1, 2}: "a", {3, 4}: "b"}
	m[point{5, 6}] = "c"
	delete(m, point{1, 2})
	v, ok := m[point{1, 2}]
	say(v, num(len(m)))
	if !ok {
		say("gone")
	}
	c := map[int]int{}
	for i := 0; i < 1000; i++ {
		c[i%37] += i
	}
	total := 0
	for k, v := range c {
		total += k * v
	}
	say(num(total), num(len(c)), num(c[36]), num(c[99]))
	n := map[string][]int{}
	n["x"] = append(n["x"], 1, 2)
	n["x"][1]++
	say(num(n["x"][1]))
	i := map[interface{}]int{1: 1, "a": 2, 1.5: 3, point{1, 1}: 4}
	say(num(i[1]), num(i["a"]), num(i[1.5]), num(i[point{1, 1}]), num(i[int8(1)]))
	type key struct {
		a string
		b int
	}
	s := map[key]*point{}
	s[key{"a", 1}] = &point{7, 8}
	s[key{"a", 1}].move(1)
	say(s[key{"a", 1}].String())
}

func control() {
outer:
	for i := 0; i < 5; i++ {
		for j := 0; ; j++ {
			switch {
			case j == 3:
				continue outer
			case i == 3:
				break outer
			case i == 1:
				continue
			}
			say(num(i), num(j))
		}
	}
	switch x := fib(6); x {
	case 1, 2, 3:
		say("no")
	case 8:
		say("eight")
		fallthrough
	case 9:
		say("nine")
	default:
		say("default")
	}
	i := 0
again:
	i++
	if i < 5 {
		goto again
	}
	say(num(i))
	fs := []func() int{}
	for i := 0; i < 3; i++ {
		j := i * 10
		fs = append(fs, func() int { j++; return j })
	}
	for _, f := range fs {
		f()
		say(num(f()))
	}
	for i := 0; i < 3; i++ {
		defer func(n int) { say("deferred", num(n), num(i)) }(i)
	}
}

func main() {
	p := point{1, 2}
	p.move(3)
	q := &p
	say(p.String(), num(q.sum()), q.String())
	shapes := []shape{square{2}, &circle{1, p}}
	for _, s := range shapes {
		say(s.name(), num(int(s.area()*100)))
	}
	a, b := two(1, 2)
	a, b = b, a+b
	r, e := named(4)
	say(num(a), num(b), num(r), e, num(fib(20)))
	say(num(A), num(B), num(C), num(D), num(E), num(fine))
	say(mon.String(), wed.String())
	var st stringer = tue
	say(st.String())
	f := p.sum
	g := (*point).sum
	h := point.String
	k := st.String
	p.x = 100
	say(num(f()), num(g(&p)), h(p), k())
	numbers()
	slices()
	maps()
	control()
	say(try(func() { panic("a") }))
	say(try(func() { panic(fail(3)) }))
	say(try(func() { panic(3) }))
	say(try(func() {}))
	say(try(func() { var s shape = square{1}; _ = s.(*circle) })[:26])
	say(try(func() {
		defer say("inner")
		defer func() { say(try(func() { panic("b") })) }()
		panic("c")
	}))
	if err := fail(0); err == nil {
		say("nil")
	}
	var root *node
	for _, v := range []int{5, 2, 8, 1, 9, 3} {
		root = root.insert(v)
	}
	line := ""
	root.walk(func(v int) { line += num(v) })
	say(line)
	var any interface{} = p
	if s, ok := any.(stringer); ok {
		say(s.String())
	}
	if _, ok := any.(shape); !ok {
		say("no shape")
	}
	c := circle{2, point{3, 4}}
	c.move(1)
	say(num(c.sum()), num(c.x), c.String())
	x, y := any.(point)
	if y {
		say(num(x.y))
	}
	var np *point
	var i2 interface{} = np
	if i2 != nil && i2 == interface{}(np) {
		say("not nil")
	}
	arr := [3][2]int{{1, 2}, {3}, {5, 6}}
	brr := arr
	brr[1][1] = 9
	say(num(arr[1][1]), num(brr[1][1]), num(len(arr[0])))
	stop(0)
}
