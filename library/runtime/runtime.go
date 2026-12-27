// What the translated program needs for the language itself: texts, slices, maps, interfaces, panic. G3 calls these functions
package runtime

import . "memory"

func unwind(report func()) // runtime.a2
func isRecovering() bool

// ------ Texts

type text struct {
	start  Pointer
	length int
}

func newText(length int) (string, Pointer) {
	p := Space(length)
	t := text{p, length}
	return *(*string)(Pointer(&t)), p
}

func textAt(p Pointer) *text { return (*text)(p) }

func joinText(a, b string) string {
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}
	s, p := newText(len(a) + len(b))
	Move(p, textAt(Pointer(&a)).start, len(a))
	Move(At(p, len(a)), textAt(Pointer(&b)).start, len(b))
	return s
}

func compareText(a, b string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	p := textAt(Pointer(&a)).start
	q := textAt(Pointer(&b)).start
	if p != q {
		for i := 0; i < n; i++ {
			if d := int(ByteAt(p, i)) - int(ByteAt(q, i)); d != 0 {
				return d
			}
		}
	}
	return len(a) - len(b)
}

func textOfBytes(b []byte) string {
	s, p := newText(len(b))
	Move(p, sliceAt(Pointer(&b)).start, len(b))
	return s
}

func bytesOfText(s string) []byte {
	b := make([]byte, len(s))
	Move(sliceAt(Pointer(&b)).start, textAt(Pointer(&s)).start, len(s))
	return b
}

func addRune(b []byte, r int) []byte {
	if r < 0 || r > 0x10ffff || r >= 0xd800 && r < 0xe000 {
		r = 0xfffd
	}
	if r < 0x80 {
		return append(b, byte(r))
	}
	if r < 0x800 {
		return append(b, byte(0xc0|r>>6), byte(0x80|r&63))
	}
	if r < 0x10000 {
		return append(b, byte(0xe0|r>>12), byte(0x80|r>>6&63), byte(0x80|r&63))
	}
	return append(b, byte(0xf0|r>>18), byte(0x80|r>>12&63), byte(0x80|r>>6&63), byte(0x80|r&63))
}

func textOfRune(r int) string { return textOfBytes(addRune(nil, r)) }

func textOfRunes(runes []rune) string {
	var b []byte
	for _, r := range runes {
		b = addRune(b, int(r))
	}
	return textOfBytes(b)
}

func runesOfText(s string) []rune {
	var runes []rune
	for _, r := range s {
		runes = append(runes, r)
	}
	return runes
}

func decodeRune(s string, i int) (rune, int) { // the character at the place i and its length. A wrong byte is U+FFFD
	first := int(s[i])
	if first < 0x80 {
		return rune(first), 1
	}
	length, least, r := 0, 0, 0
	switch {
	case first >= 0xc2 && first < 0xe0:
		length, least, r = 2, 0x80, first&31
	case first >= 0xe0 && first < 0xf0:
		length, least, r = 3, 0x800, first&15
	case first >= 0xf0 && first < 0xf5:
		length, least, r = 4, 0x10000, first&7
	default:
		return 0xfffd, 1
	}
	if i+length > len(s) {
		return 0xfffd, 1
	}
	for j := i + 1; j < i+length; j++ {
		c := int(s[j])
		if c&0xc0 != 0x80 {
			return 0xfffd, 1
		}
		r = r<<6 | c&63
	}
	if r < least || r > 0x10ffff || r >= 0xd800 && r < 0xe000 {
		return 0xfffd, 1
	}
	return rune(r), length
}

// ------ Slices

type slice struct {
	start            Pointer
	length, capacity int
}

func sliceAt(p Pointer) *slice { return (*slice)(p) }

func makeSlice(length, capacity, size int) slice {
	if length < 0 || length > capacity || size > 0 && capacity > 1<<46/size {
		Fail("runtime error: makeslice: len out of range")
	}
	return slice{Space(capacity * size), length, capacity}
}

func growSlice(s *slice, count, size int) Pointer { // the address of new elements
	old := s.length
	s.length += count
	if s.length > s.capacity {
		s.capacity = 2 * s.length
		if s.capacity*size < 64 && size > 0 {
			s.capacity = 64 / size
		}
		start := Space(s.capacity * size)
		Move(start, s.start, old*size)
		s.start = start
	}
	return At(s.start, old*size)
}

func appendSlice(count int, from Pointer, size int, s *slice) {
	Move(growSlice(s, count, size), from, count*size)
}

func copySlice(to, from *slice, size int) int {
	n := to.length
	if from.length < n {
		n = from.length
	}
	Move(to.start, from.start, n*size)
	return n
}

// ------ Equality and maps: package memory

func equalInterfaces(a, b interface{}) bool   { return EqualInterfaces(a, b) }
func equalValues(p, q, t Pointer) bool        { return EqualValues(p, q, t) }
func newMap(t Pointer) *Table                 { return NewMap(t) }
func mapFind(m *Table, key Pointer) Pointer   { return m.Find(key) }
func mapPlace(m *Table, key Pointer) Pointer  { return m.Place(key) }
func mapDelete(m *Table, key Pointer)         { m.Delete(key) }
func mapNext(m *Table, position int) int      { return m.Next(position) }
func mapKey(m *Table, position int) Pointer   { return m.Key(position) }
func mapValue(m *Table, position int) Pointer { return m.Value(position) }
func mapLength(m *Table) int                  { return m.Len() }

// ------ Interfaces

func isType(x interface{}, t Pointer) bool { return Opened(&x).Of == t }

func missingMethod(of, wanted Pointer) bool {
	for i := 0; i < HalfAt(wanted, TypeFields); i++ {
		found := false
		for j := 0; j < HalfAt(of, TypeMethods) && !found; j++ {
			found = HalfAt(of, TypeEnd+8*j) == HalfAt(wanted, TypeEnd+4*i)
		}
		if !found {
			return true
		}
	}
	return false
}

func implements(x interface{}, t Pointer) bool {
	of := Opened(&x).Of
	return of != nil && !missingMethod(of, t)
}

func needType(x interface{}, t Pointer) interface{} {
	if !isType(x, t) {
		wrongType(Opened(&x).Of, t)
	}
	return x
}

func needMethods(x interface{}, t Pointer) interface{} {
	if !implements(x, t) {
		wrongType(Opened(&x).Of, t)
	}
	return x
}

func wrongType(of, wanted Pointer) {
	name := "nil"
	if of != nil {
		name = NameOf(of)
	}
	Fail("interface conversion: interface is " + name + ", not " + NameOf(wanted))
}

// ------ panic

type Error interface {
	error
	RuntimeError()
}

var panics []interface{} // those that nothing has recovered yet

func panicValue(x interface{}) {
	panics = append(panics, x)
	unwind(report)
}

func recoverValue() interface{} {
	if !isRecovering() {
		return nil
	}
	x := panics[len(panics)-1]
	panics = panics[:len(panics)-1]
	return x
}

func report() {
	x := panics[len(panics)-1]
	printText("panic: ")
	switch v := x.(type) {
	case error:
		printText(v.Error())
	case interface {
		String() string
	}:
		printText(v.String())
	default:
		printInterface(x)
	}
	printText("\n")
	End(2)
}

func finish() { End(0) } // behind main

// ------ print

func printText(s string) {
	for i := 0; i < len(s); i++ {
		put_error_byte(int(s[i]))
	}
}

func printUnsigned(n uint) {
	if n > 9 {
		printUnsigned(n / 10)
	}
	put_error_byte(int(n%10) + '0')
}

func printWhole(n int) {
	if n < 0 {
		printText("-")
		n = -n
	}
	printUnsigned(uint(n))
}

func printTruth(x bool) {
	if x {
		printText("true")
	} else {
		printText("false")
	}
}

func printPointer(p Pointer) {
	printText("0x")
	for shift := uint(64); shift > 0; {
		shift -= 4
		if d := uintptr(p) >> shift; d > 0 || shift == 0 {
			put_error_byte(int("0123456789abcdef"[d&15]))
		}
	}
}

func printReal(x float64) { // like +1.500000e+000
	if x != x {
		printText("NaN")
		return
	}
	if x < 0 {
		printText("-")
		x = -x
	} else {
		printText("+")
	}
	if x > 1.7976931348623157e308 {
		printText("Inf")
		return
	}
	exponent := 0
	if x != 0 {
		for x >= 10 {
			x /= 10
			exponent++
		}
		for x < 1 {
			x *= 10
			exponent--
		}
		x += 0.0000005
		if x >= 10 {
			x /= 10
			exponent++
		}
	}
	for i := 0; i < 7; i++ {
		digit := int(x)
		put_error_byte('0' + digit)
		if i == 0 {
			printText(".")
		}
		x = (x - float64(digit)) * 10
	}
	printText("e")
	if exponent < 0 {
		printText("-")
		exponent = -exponent
	} else {
		printText("+")
	}
	put_error_byte('0' + exponent/100)
	put_error_byte('0' + exponent/10%10)
	put_error_byte('0' + exponent%10)
}

func printInterface(x interface{}) {
	switch v := x.(type) {
	case nil:
		printText("nil")
	case string:
		printText(v)
	case int:
		printWhole(v)
	case bool:
		printTruth(v)
	case float64:
		printReal(v)
	default:
		c := Opened(&x)
		printText("(" + NameOf(c.Of) + ") ")
		printPointer(c.Value)
	}
}
