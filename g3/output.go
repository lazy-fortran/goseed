// Output. The translated program: t6 = global variables, t7 = frame, t5 = arguments and results of the present function, values in t0,
// the right side of an operator in t1. t2 to t4 for steps between them.
//
// A register holds a value in all 64 bits: numbers with sign are filled with the sign, others with zeros. Both kinds of real numbers
// have the bits of a float64 there. Text, slices, interfaces, structs, arrays and complex numbers are never in a register, they stand
// in memory. A text is address and length, a slice also has a capacity, an interface is the address of a type and that of the value.
//
// A call: the caller has a block for receiver, arguments and results in its frame, each at a multiple of 8, and puts its address into
// t5. t4 is the address of the function value if there is one, behind which the variables of a closure stand.
//
// The frame from t7 downwards: t5, t4, then for a function with defer the list of its calls, the frame with defer before it and the
// place where it goes on after recover, then variables. The last instruction is held back, since the next one may replace it.
package main

const (
	noInstruction = iota
	iSet
	iCopy
	iMultiply // in the order of the operators
	iDivide
	iRemainder
	iAnd
	iAndNot
	iLeft
	iRight
	iAdd
	iSubtract
	iOr
	iXor
	iEqual
	iNotEqual
	iLess
	iLessEqual
	iGreater
	iGreaterEqual
	iRightSigned
	iAddNumber
	iLoad8
	iLoad32
	iLoad64
	iStore8
	iStore32
	iStore64
	iPush
	iPop
	iExtend
	iAddressText
	iAddressType
	iCallAddress
)

var quiet int // > 0: nothing is written
var held, heldA, heldB, heldN int
var emitted, labels int

func out(s string) {
	for i := 0; i < len(s); i++ {
		put_byte(int(s[i]))
	}
}

func outDigit(d int) {
	if d > 9 {
		put_byte('a' + d - 10)
	} else {
		put_byte('0' + d)
	}
}

func outDigits(n int, shift int) { // hexadecimal, from the digit at this bit downwards
	for shift > 0 && (n>>shift)&15 == 0 {
		shift -= 4
	}
	for shift >= 0 {
		outDigit((n >> shift) & 15)
		shift -= 4
	}
}

func outName(name int) {
	for i := 0; i < int(nLength[name]); i++ {
		put_byte(int(characters[int(nPlace[name])+i]))
	}
}

func outRegister(r int) {
	out(" t")
	put_byte('0' + r)
}

func outWord(s string, number int) { // the word with this number, each has a blank behind it
	i := 0
	for number > 1 {
		if int(s[i]) == ' ' {
			number--
		}
		i++
	}
	for int(s[i]) != ' ' {
		put_byte(int(s[i]))
		i++
	}
}

func isComparison(op int) bool {
	return op >= iEqual && op <= iGreaterEqual
}

func outComparison(op int) {
	if op == iEqual || op == iNotEqual {
		out("equal t0 t1")
	} else if op == iLess || op == iGreaterEqual {
		out("less t0 t1")
	} else {
		out("less_equal t0 t1")
	}
	if op == iNotEqual || op == iGreater || op == iGreaterEqual {
		out("\nset t1 1\nxor t0 t1")
	}
}

func flush() {
	op := held
	held = 0
	if op == 0 {
		return
	}
	if isComparison(op) {
		outComparison(op)
		put_byte(10)
		return
	}
	if op == iAndNot {
		out("set t2 ffffffffffffffff\nxor t1 t2\nand t0 t1\n")
		return
	}
	if op < iEqual {
		outWord("set copy multiply divide remainder and and_not shift_left shift_right add subtract or xor ", op)
	} else {
		outWord("shift_right_signed add_number load8 load32 load64 store8 store32 store64 push pop extend32 address address call_address ", op-iGreaterEqual)
	}
	outRegister(heldA)
	if op >= iCopy && op <= iRightSigned || op >= iLoad8 && op <= iStore64 {
		outRegister(heldB)
	}
	if op == iSet {
		put_byte(' ')
		outDigits(heldN, 60)
	}
	if op >= iAddNumber && op <= iStore64 {
		put_byte(' ')
		outDigits(heldN, 28)
	}
	if op == iAddressText || op == iAddressType {
		put_byte(' ')
		put_byte('d' + (op-iAddressText)*('y'-'d'))
		outDigits(heldN, 28)
	}
	put_byte(10)
}

func emit(op int, a int, b int, n int) {
	if quiet > 0 {
		return
	}
	flush()
	held = op
	heldA = a
	heldB = b
	heldN = n
	emitted++
}

func plain(s string) { // lines of A2
	if quiet > 0 {
		return
	}
	flush()
	emitted++
	out(s)
}

func fits(n int) bool { // in 32 bits
	return n >= 0-2147483647 && n <= 2147483647
}

func set(r int, n int) {
	emit(iSet, r, 0, n)
}

func addTo(r int, n int) { // may change t2
	if n == 0 {
		return
	}
	if fits(n) {
		emit(iAddNumber, r, 0, n)
	} else {
		set(2, n)
		emit(iAdd, r, 2, 0)
	}
}

func withNumber(op int, r int, n int) { // changes t2
	set(2, n)
	emit(op, r, 2, 0)
}

func newLabel() int {
	labels++
	return labels
}

func outLabel(label int) {
	put_byte('l')
	outDigits(label, 28)
	put_byte(10)
}

func putLabel(label int) {
	if quiet > 0 {
		return
	}
	plain(":")
	outLabel(label)
}

func jump(label int) {
	if quiet > 0 {
		return
	}
	plain("jump ")
	outLabel(label)
}

func opposite(op int) int { // of a comparison
	if op == iLess {
		return iGreaterEqual
	}
	if op == iGreater {
		return iLessEqual
	}
	if op == iLessEqual {
		return iGreater
	}
	if op == iGreaterEqual {
		return iLess
	}
	if op == iEqual {
		return iNotEqual
	}
	return iEqual
}

func jumpIf(isTrue bool, label int) { // t0 decides
	if quiet > 0 {
		return
	}
	op := held
	if isComparison(op) {
		held = 0
		if !isTrue {
			op = opposite(op)
		}
	}
	flush()
	if op == iEqual {
		out("jump_equal t0 t1 ")
	} else if op == iNotEqual {
		out("jump_not_equal t0 t1 ")
	} else if op == iLess {
		out("jump_less t0 t1 ")
	} else if op == iLessEqual {
		out("jump_less_equal t0 t1 ")
	} else if op == iGreater {
		out("jump_less t1 t0 ")
	} else if op == iGreaterEqual {
		out("jump_less_equal t1 t0 ")
	} else if isTrue {
		out("jump_is_not t0 0 ")
	} else {
		out("jump_is t0 0 ")
	}
	emitted++
	outLabel(label)
}

func cut(r int, bits int, withSign bool) { // the low bits of a register, changes t2
	if bits == 64 {
		return
	}
	if bits == 32 && withSign {
		emit(iExtend, r, 0, 0)
	} else if withSign {
		withNumber(iLeft, r, 64-bits)
		emit(iRightSigned, r, 2, 0)
	} else {
		withNumber(iAnd, r, 1<<bits-1)
	}
}

func cutTo(r int, t int) { // the low bits of a register as a value of this type
	if isInteger(t) && !isFree(t) {
		cut(r, 8*sizeOf(t), !isUnsigned(t))
	}
}

// ------ Checks. The message with the line stands behind the function

const (
	indexCheck = iota
	sliceCheck
	divideCheck
	typeCheck
	methodCheck
)

var checks int
var checkLine, checkLabel, checkKind [10000]int

func newCheck(kind int) int {
	line := int(tLine[here])
	for i := checks - 1; i >= 0 && checkLine[i] == line; i-- {
		if checkKind[i] == kind {
			return checkLabel[i]
		}
	}
	limit(checks+1, 10000)
	checkLine[checks] = line
	checkKind[checks] = kind
	checkLabel[checks] = newLabel()
	checks++
	return checkLabel[checks-1]
}

func jumpOutside(a int, b int) { // unless 0 <= a < b
	if quiet > 0 {
		return
	}
	label := newCheck(indexCheck)
	flush()
	out("jump_outside")
	outRegister(a)
	outRegister(b)
	put_byte(' ')
	outLabel(label)
	emitted++
}
