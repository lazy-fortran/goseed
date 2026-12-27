// G2: translates a subset of Go to A2. Written in this subset.
//
// In the subset: int, int32 and byte as elements, bool, string, arrays, slices as arguments, structs, functions with at most one
// result, constants, if, for, switch. Without: heap, pointers, maps, interfaces, closures, goroutines, packages. A slice exists only
// as an argument, so it cannot outlive its array. Every index and every division is checked, as Go demands.
//
// The translated program: t6 = global variables, t7 = frame, values in t0, right side of an operator in t1. A slice or string is a
// pair: address in t0, length in t2. Arguments are pushed from left to right, 8 bytes each, a pair as address and length.
package main

const (
	maxSource  = 4000000
	maxNames   = 20000
	maxSymbols = 40000
	maxHashes  = 16384
	maxTexts   = 200000
	window     = 6
)

const ( // tokens. A character c is c + 256, two characters c and d are c + 256 + 256*d
	tokenEnd = iota
	tokenNumber
	tokenText
	tokenName
)

const ( // classes of symbols
	noClass = iota
	aGlobal
	aLocal
	aFunction
	aConstant
	aType
	aField
)

const ( // types, and kinds of types. A type behind tString has its kind in typeKind
	tNone = iota
	tInt
	tInt32
	tByte
	tBool
	tUntyped
	tString
	tArray
	tSlice
	tStruct
)

const ( // words in the order in which they are entered
	noWord = iota
	wPackage
	wConst
	wVar
	wType
	wFunc
	wStruct
	wIf
	wElse
	wFor
	wSwitch
	wCase
	wDefault
	wBreak
	wContinue
	wReturn
	wIota
	wLen
	wTrue
	wFalse
	wInt
	wInt32
	wByte
	wBool
	wString
	wLast
)

const ( // instructions of A2
	noInstruction = iota
	iSet
	iCopy
	iAdd
	iSubtract
	iMultiply
	iDivide
	iRemainder
	iAnd
	iOr
	iXor
	iLeft
	iRight
	iEqual
	iNotEqual
	iLess
	iLessEqual
	iGreater
	iGreaterEqual
	iAddNumber
	iLoad8
	iLoad32
	iLoad64
	iStore8
	iStore32
	iStore64
	iPush
	iPop
	iAddress
	iStack
)

var source [maxSource]int
var length, at, line int
var namePlace, nameLength, nameNext, nameSymbol [maxNames]int
var hashName [maxHashes]int
var names int

var symbols int
var symName, symClass, symType, symPlace, symNext, symBefore [maxSymbols]int

var types int
var typeKind, typeElement, typeCount, typeSize, typeField [maxSymbols]int

var kind, value, textLength int // present token
var text [maxTexts]int
var texts, textBytes int
var textFirst, textSize [maxSymbols]int

var xPlace bool // expression: a place, or a value in t0
var xType, xBase, xDistance int

var globals, frame, labels, returnLabel, breakLabel, continueLabel, resultType int
var hasBreak bool
var waiting int
var wOp, wA, wB, wN [window]int
var checks int
var checkLine, checkLabel [maxSymbols]int

func say(s string) {
	for i := 0; i < len(s); i++ {
		put_error_byte(int(s[i]))
	}
}

func sayNumber(n int) {
	if n > 9 {
		sayNumber(n / 10)
	}
	put_error_byte('0' + n%10)
}

func fail(s string) {
	say("line ")
	sayNumber(line)
	say(": ")
	say(s)
	say(", near: ")
	for i := at; i < length && source[i] != 10; i++ {
		put_error_byte(source[i])
	}
	put_error_byte(10)
	stop(1)
}

func limit(n int, most int) {
	if n >= most {
		fail("program too large")
	}
}

// ------ Output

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

func outHex(n int) {
	outDigits(n, 60)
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

func outRegister(r int) {
	out(" t")
	put_byte('0' + r)
}

func outLabel(n int) {
	out(" l")
	outHex(n)
}

func outName(name int) {
	out("f_")
	for i := 0; i < nameLength[name]; i++ {
		put_byte(source[namePlace[name]+i])
	}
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

func outOp(op int) { // in the order of i..., comparisons have no word here
	if op > iRight {
		op = op - iGreaterEqual + iRight
	}
	outWord("set copy add subtract multiply divide remainder and or xor shift_left shift_right add_number load8 load32 load64 store8 store32 store64 push pop address stack_to ", op)
}

func outComparison(op int) {
	if op == iEqual || op == iNotEqual {
		out("equal t0 t1")
	} else if op == iLess || op == iGreaterEqual {
		out("less t0 t1")
	} else {
		out("less t1 t0\ncopy t0 t1")
	}
	if op == iNotEqual || op == iLessEqual || op == iGreaterEqual {
		out("\nset t1 1\nxor t0 t1")
	}
}

func outInstruction(i int) {
	op := wOp[i]
	if op >= iEqual && op <= iGreaterEqual {
		outComparison(op)
	} else {
		outOp(op)
		outRegister(wA[i])
		if op >= iCopy && op <= iRight || op >= iLoad8 && op <= iStore64 {
			outRegister(wB[i])
		}
		if op == iAddress {
			out(" d")
			outHex(wN[i])
		}
		if op == iSet {
			put_byte(' ')
			outHex(wN[i])
		}
		if op == iAddNumber || op >= iLoad8 && op <= iStore64 {
			put_byte(' ')
			outDigits(wN[i], 28)
		}
	}
	put_byte(10)
}

func flush() {
	for i := 0; i < waiting; i++ {
		outInstruction(i)
	}
	waiting = 0
}

func instruction(op int, a int, b int, n int) {
	last := waiting - 1
	if waiting > 0 && a == 0 && b == 1 && (op == iAdd || op == iSubtract) {
		if wOp[last] == iSet && wA[last] == 1 { // a constant on the right
			wOp[last] = iAddNumber
			wA[last] = 0
			if op == iSubtract {
				wN[last] = 0 - wN[last]
			}
			return
		}
	}
	if waiting == window {
		outInstruction(0)
		waiting = window - 1
		for i := 0; i < waiting; i++ {
			wOp[i] = wOp[i+1]
			wA[i] = wA[i+1]
			wB[i] = wB[i+1]
			wN[i] = wN[i+1]
		}
	}
	wOp[waiting] = op
	wA[waiting] = a
	wB[waiting] = b
	wN[waiting] = n
	waiting++
}

// A value was pushed, another one computed in t0: first to t0, second to t1. No push if the second one is simple
func takeLeft() {
	last := waiting - 1
	if waiting > 1 && wOp[last-1] == iPush && wA[last-1] == 0 && wA[last] == 0 {
		if wOp[last] == iSet || wOp[last] >= iLoad8 && wOp[last] <= iLoad64 && wB[last] >= 6 {
			wOp[last-1] = wOp[last]
			wA[last-1] = 1
			wB[last-1] = wB[last]
			wN[last-1] = wN[last]
			waiting = last
			return
		}
	}
	instruction(iCopy, 1, 0, 0)
	instruction(iPop, 0, 0, 0)
}

func newLabel() int {
	labels++
	return labels
}

func putLabel(label int) {
	flush()
	out(":l")
	outHex(label)
	put_byte(10)
}

func jump(label int) {
	flush()
	out("jump")
	outLabel(label)
	put_byte(10)
}

func jumpIfZero(label int) {
	op := 0
	if waiting > 0 {
		op = wOp[waiting-1]
	}
	if op >= iEqual && op <= iGreaterEqual {
		waiting--
	}
	flush()
	if op == iEqual {
		out("jump_not_equal t0 t1")
	} else if op == iNotEqual {
		out("jump_equal t0 t1")
	} else if op == iLess {
		out("jump_less_equal t1 t0")
	} else if op == iLessEqual {
		out("jump_less t1 t0")
	} else if op == iGreater {
		out("jump_less_equal t0 t1")
	} else if op == iGreaterEqual {
		out("jump_less t0 t1")
	} else {
		out("jump_is t0 0")
	}
	outLabel(label)
	put_byte(10)
}

// ------ Tokens

func isLetter(c int) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isDigit(c int) bool {
	return c >= '0' && c <= '9'
}

func same(a int, b int, count int) bool {
	for i := 0; i < count; i++ {
		if source[a+i] != source[b+i] {
			return false
		}
	}
	return true
}

func findName(place int, count int) int { // the same number for the same name
	hash := 0
	for i := 0; i < count; i++ {
		hash = (hash*31 + source[place+i]) & (maxHashes - 1)
	}
	name := hashName[hash]
	for name != 0 {
		if nameLength[name] == count && same(namePlace[name], place, count) {
			return name
		}
		name = nameNext[name]
	}
	names++
	limit(names, maxNames)
	namePlace[names] = place
	nameLength[names] = count
	nameNext[names] = hashName[hash]
	hashName[hash] = names
	return names
}

func character() int { // in quotes, at is on it
	c := source[at]
	at++
	if c != '\\' {
		return c
	}
	c = source[at]
	at++
	if c == 'n' {
		return 10
	}
	if c == 't' {
		return 9
	}
	return c
}

func endsStatement() bool { // a line that ends with this token ends a statement
	if kind == tokenName {
		return value > wLast || value >= wBreak && value <= wReturn || value >= wIota
	}
	return kind == tokenNumber || kind == tokenText || kind == ')'+256 || kind == ']'+256 || kind == '}'+256 ||
		kind == '+'+256+256*'+' || kind == '-'+256+256*'-'
}

func skip() bool { // blanks and comments. True if a statement ended with the line
	ends := endsStatement()
	for at < length {
		c := source[at]
		if c == '/' && source[at+1] == '/' {
			for source[at] != 10 {
				at++
			}
		} else if c == 10 {
			line++
			at++
			if ends {
				return true
			}
		} else if c == ' ' || c == 9 || c == 13 {
			at++
		} else {
			return false
		}
	}
	return false
}

func isPair(c int, d int) bool { // two characters that are one token
	if d == '=' {
		return c == '=' || c == '!' || c == '<' || c == '>' || c == ':' || c == '+' || c == '-'
	}
	return c == d && (c == '&' || c == '|' || c == '<' || c == '>' || c == '+' || c == '-')
}

func next() {
	if skip() {
		kind = ';' + 256
		return
	}
	kind = tokenEnd
	value = 0
	if at >= length {
		return
	}
	c := source[at]
	first := at
	if isLetter(c) {
		for isLetter(source[at]) || isDigit(source[at]) {
			at++
		}
		kind = tokenName
		value = findName(first, at-first)
	} else if isDigit(c) {
		kind = tokenNumber
		for isDigit(source[at]) {
			value = value*10 + source[at] - '0'
			at++
		}
	} else if c == '\'' {
		at++
		kind = tokenNumber
		value = character()
		at++
	} else if c == '"' {
		at++
		kind = tokenText
		value = textBytes
		for source[at] != '"' {
			limit(textBytes+1, maxTexts)
			text[textBytes] = character()
			textBytes++
		}
		at++
		textLength = textBytes - value
	} else {
		at++
		kind = c + 256
		if isPair(c, source[at]) {
			kind = kind + 256*source[at]
			at++
		}
	}
}

func is(c int) bool {
	return kind == c+256
}

func isTwo(c int, d int) bool {
	return kind == c+256+256*d
}

func isWord(word int) bool {
	return kind == tokenName && value == word
}

func take(c int) bool { // true if this character stood here
	if kind != c+256 {
		return false
	}
	next()
	return true
}

func expect(c int) {
	if !take(c) {
		say("missing: ")
		put_error_byte(c)
		put_error_byte(10)
		fail("syntax")
	}
}

func takeName() int {
	name := value
	if kind != tokenName || name <= wLast {
		fail("name expected")
	}
	next()
	return name
}

// ------ Symbols and types

func newSymbol(name int, class int, t int) int {
	symbols++
	limit(symbols, maxSymbols)
	symName[symbols] = name
	symClass[symbols] = class
	symType[symbols] = t
	symPlace[symbols] = 0
	symNext[symbols] = 0
	symBefore[symbols] = 0
	if class != aField {
		symBefore[symbols] = nameSymbol[name]
		nameSymbol[name] = symbols
	}
	return symbols
}

func leaveScope(count int) { // the symbols behind this number are no longer known
	for s := symbols; s > count; s-- {
		if symClass[s] == aLocal {
			nameSymbol[symName[s]] = symBefore[s]
		}
	}
}

func newType(k int, element int, count int, size int) int { // the same number for the same type
	if k != tStruct {
		for t := tString; t <= types; t++ {
			if typeKind[t] == k && typeElement[t] == element && typeCount[t] == count {
				return t
			}
		}
	}
	types++
	limit(types, maxSymbols)
	typeKind[types] = k
	typeElement[types] = element
	typeCount[types] = count
	typeSize[types] = size
	return types
}

func aligned(n int, t int) int {
	size := typeSize[t]
	if size > 4 {
		size = 8
	}
	return (n + size - 1) / size * size
}

func constant() int { // sums and products from left to right, enough for the length of an array
	minus := take('-')
	n := value
	if kind == tokenName {
		s := nameSymbol[value]
		if symClass[s] != aConstant {
			fail("constant expected")
		}
		n = symPlace[s]
	} else if kind != tokenNumber {
		fail("constant expected")
	}
	next()
	if minus {
		n = 0 - n
	}
	if take('*') {
		return n * constant()
	}
	if take('+') {
		return n + constant()
	}
	return n
}

func readType() int {
	if take('[') {
		if take(']') {
			return newType(tSlice, readType(), 0, 16)
		}
		count := constant()
		expect(']')
		element := readType()
		if element == tString || typeKind[element] == tSlice {
			fail("strings and slices exist only as arguments")
		}
		return newType(tArray, element, count, count*typeSize[element])
	}
	if kind != tokenName {
		fail("type expected")
	}
	word := value
	if word >= wInt && word <= wString {
		next()
		if word == wInt {
			return tInt
		} else if word == wInt32 {
			return tInt32
		} else if word == wByte {
			return tByte
		} else if word == wBool {
			return tBool
		}
		return tString
	}
	if word == wStruct {
		next()
		return structType()
	}
	s := nameSymbol[word]
	if symClass[s] != aType {
		fail("type expected")
	}
	next()
	return symType[s]
}

func structType() int {
	t := newType(tStruct, 0, 0, 0)
	size := 0
	last := 0
	expect('{')
	for !take('}') {
		first := newSymbol(takeName(), aField, 0)
		for take(',') {
			newSymbol(takeName(), aField, 0)
		}
		end := symbols
		fieldType := readType()
		if fieldType == tString || typeKind[fieldType] == tSlice {
			fail("strings and slices exist only as arguments")
		}
		for f := first; f <= end; f++ {
			size = aligned(size, fieldType)
			symType[f] = fieldType
			symPlace[f] = size
			size += typeSize[fieldType]
			if last == 0 {
				typeField[t] = f
			} else {
				symNext[last] = f
			}
			last = f
		}
		if !is('}') {
			expect(';')
		}
	}
	typeSize[t] = (size + 7) / 8 * 8
	return t
}

// ------ Expressions

func valueOf(t int) {
	xPlace = false
	xType = t
}

func load(r int, t int, base int, distance int) {
	if t == tByte || t == tBool {
		instruction(iLoad8, r, base, distance)
	} else if t == tInt32 {
		instruction(iLoad32, r, base, distance)
	} else {
		instruction(iLoad64, r, base, distance)
	}
}

func isScalar(t int) bool {
	return t < tString
}

func isPairType(t int) bool {
	return t == tString || typeKind[t] == tSlice
}

func toValue() {
	if !xPlace {
		return
	}
	if isPairType(xType) {
		instruction(iLoad64, 2, xBase, xDistance)
		instruction(iLoad64, 0, xBase, xDistance+8)
	} else if isScalar(xType) {
		load(0, xType, xBase, xDistance)
	} else {
		fail("an array or struct has no value here")
	}
	xPlace = false
}

func newCheck() int {
	if checks > 0 && checkLine[checks-1] == line {
		return checkLabel[checks-1]
	}
	limit(checks, maxSymbols)
	checkLine[checks] = line
	checkLabel[checks] = newLabel()
	checks++
	return checkLabel[checks-1]
}

func jumpOutside(a int, b int) { // unless 0 <= a < b
	label := newCheck()
	flush()
	out("jump_outside")
	outRegister(a)
	outRegister(b)
	outLabel(label)
	put_byte(10)
}

func scale(size int) {
	shift := 0
	for 1<<shift < size {
		shift++
	}
	if 1<<shift != size {
		instruction(iSet, 1, 0, size)
		instruction(iMultiply, 0, 1, 0)
	} else if shift > 0 {
		instruction(iSet, 1, 0, shift)
		instruction(iLeft, 0, 1, 0)
	}
}

func needsInt() { // the value of the expression is a number
	toValue()
	if xType != tInt && xType != tUntyped {
		fail("int expected")
	}
}

func element() { // [index] behind an array, a slice or a string
	base := xBase
	distance := xDistance
	t := xType
	pair := isPairType(t)
	count := typeCount[t]
	if !xPlace || typeKind[t] != tArray && !pair {
		fail("no array")
	}
	if base == 0 {
		instruction(iPush, 0, 0, 0)
	}
	expression()
	toValue()
	if xType != tInt && xType != tUntyped && xType != tInt32 && xType != tByte {
		fail("int expected")
	}
	expect(']')
	of := typeElement[t]
	if t == tString {
		of = tByte
	}
	last := waiting - 1
	if !pair && base > 0 && waiting > 0 && wOp[last] == iSet && wA[last] == 0 { // a constant
		if wN[last] < 0 || wN[last] >= count {
			fail("index outside the array")
		}
		xDistance = distance + wN[last]*typeSize[of]
		waiting = last
	} else {
		if base == 0 {
			instruction(iPop, 3, 0, 0)
			base = 3
		}
		if pair {
			instruction(iLoad64, 1, base, distance)
		} else {
			instruction(iSet, 1, 0, count)
		}
		jumpOutside(0, 1)
		scale(typeSize[of])
		if pair {
			instruction(iLoad64, 1, base, distance+8)
			instruction(iAdd, 0, 1, 0)
			distance = 0
		} else {
			instruction(iAdd, 0, base, 0)
		}
		base = 0
		xDistance = distance
	}
	xPlace = true
	xType = of
	xBase = base
}

func hasColon() bool { // a[i:j] and not a[i]
	depth := 0
	if is(':') {
		return true
	}
	for i := at; i < length; i++ {
		c := source[i]
		if c == '[' || c == '(' {
			depth++
		}
		if c == ']' || c == ')' {
			if depth == 0 {
				return false
			}
			depth--
		}
		if c == ':' && depth == 0 {
			return true
		}
	}
	return false
}

func section() { // [low:high] behind an array, a slice or a string: a pair
	t := xType
	of := typeElement[t]
	if isPairType(t) {
		toValue()
	} else {
		if !xPlace || typeKind[t] != tArray {
			fail("no array")
		}
		if xBase != 0 {
			instruction(iCopy, 0, xBase, 0)
		}
		if xDistance != 0 {
			instruction(iAddNumber, 0, 0, xDistance)
		}
		instruction(iSet, 2, 0, typeCount[t])
		t = newType(tSlice, of, 0, 16)
	}
	instruction(iPush, 0, 0, 0)
	instruction(iPush, 2, 0, 0)
	if is(':') {
		instruction(iSet, 0, 0, 0)
	} else {
		expression()
		needsInt()
	}
	expect(':')
	if is(']') {
		instruction(iCopy, 3, 0, 0)
		instruction(iPop, 0, 0, 0)
		instruction(iCopy, 4, 0, 0)
	} else {
		instruction(iPush, 0, 0, 0)
		expression()
		needsInt()
		instruction(iPop, 3, 0, 0)
		instruction(iPop, 4, 0, 0)
	}
	expect(']')
	instruction(iAddNumber, 4, 0, 1)
	jumpOutside(0, 4)
	instruction(iCopy, 2, 0, 0)
	instruction(iAddNumber, 0, 0, 1)
	jumpOutside(3, 0)
	instruction(iSubtract, 2, 3, 0)
	instruction(iCopy, 0, 3, 0)
	if t != tString {
		scale(typeSize[of])
	}
	instruction(iPop, 1, 0, 0)
	instruction(iAdd, 0, 1, 0)
	valueOf(t)
}

func field() {
	if !xPlace || typeKind[xType] != tStruct {
		fail("no struct")
	}
	f := typeField[xType]
	for f != 0 && symName[f] != value {
		f = symNext[f]
	}
	if f == 0 {
		fail("unknown field")
	}
	next()
	xType = symType[f]
	xDistance += symPlace[f]
}

func call(s int) {
	name := symName[s]
	argument := symNext[s]
	bytes := 0
	for !take(')') {
		if argument == 0 {
			fail("too many arguments")
		}
		expression()
		toValue()
		assignable(symType[argument])
		instruction(iPush, 0, 0, 0)
		bytes += 8
		if isPairType(xType) {
			instruction(iPush, 2, 0, 0)
			bytes += 8
		}
		argument = symNext[argument]
		if !is(')') {
			expect(',')
		}
	}
	if argument != 0 {
		fail("argument missing")
	}
	flush()
	out("call ")
	outName(name)
	put_byte(10)
	if bytes > 0 {
		out("drop ")
		outHex(bytes)
		put_byte(10)
	}
	valueOf(symType[s])
}

func assignable(t int) { // the value of the expression to a variable of this type
	if xType == tUntyped && t >= tInt && t <= tByte {
		return
	}
	if xType != t {
		fail("wrong type")
	}
}

func conversion(t int) {
	expect('(')
	expression()
	toValue()
	if xType == tBool || !isScalar(xType) {
		fail("number expected")
	}
	if t == tByte && xType != tByte {
		instruction(iSet, 1, 0, 255)
		instruction(iAnd, 0, 1, 0)
	}
	if t == tInt32 && xType != tInt32 && xType != tByte { // the low half with its sign
		flush()
		out("push t0\nstack_to t1\nload32 t0 t1 0\ndrop 8\n")
	}
	expect(')')
	valueOf(t)
}

func named(name int) {
	s := nameSymbol[name]
	if s == 0 {
		fail("unknown name")
	}
	if symClass[s] == aConstant {
		instruction(iSet, 0, 0, symPlace[s])
		valueOf(tUntyped)
	} else if symClass[s] == aFunction {
		expect('(')
		call(s)
	} else if symClass[s] == aType {
		fail("a type has no value")
	} else {
		xPlace = true
		xType = symType[s]
		xDistance = symPlace[s]
		xBase = 7
		if symClass[s] == aGlobal {
			xBase = 6
		}
	}
}

func primary() {
	if kind == tokenNumber {
		instruction(iSet, 0, 0, value)
		next()
		valueOf(tUntyped)
	} else if kind == tokenText {
		textFirst[texts] = value
		textSize[texts] = textLength
		instruction(iAddress, 0, 0, texts)
		instruction(iSet, 2, 0, textLength)
		texts++
		limit(texts, maxSymbols)
		next()
		valueOf(tString)
	} else if take('(') {
		expression()
		expect(')')
	} else if kind != tokenName {
		fail("expression expected")
	} else {
		word := value
		next()
		if word == wTrue || word == wFalse {
			instruction(iSet, 0, 0, wFalse-word)
			valueOf(tBool)
		} else if word == wInt {
			conversion(tInt)
		} else if word == wInt32 {
			conversion(tInt32)
		} else if word == wByte {
			conversion(tByte)
		} else if word == wLen {
			lengthOf()
		} else {
			named(word)
		}
	}
	for is('[') || is('.') {
		if take('.') {
			field()
		} else {
			next()
			if hasColon() {
				section()
			} else {
				element()
			}
		}
	}
}

func lengthOf() {
	expect('(')
	expression()
	if typeKind[xType] == tArray {
		instruction(iSet, 0, 0, typeCount[xType])
	} else {
		if !isPairType(xType) {
			fail("no length")
		}
		if xPlace {
			instruction(iLoad64, 0, xBase, xDistance)
		} else {
			instruction(iCopy, 0, 2, 0)
		}
	}
	expect(')')
	valueOf(tInt)
}

func unary() {
	if take('-') {
		if kind == tokenNumber {
			value = 0 - value
			primary()
			return
		}
		unary()
		needsInt()
		instruction(iCopy, 1, 0, 0)
		instruction(iSet, 0, 0, 0)
		instruction(iSubtract, 0, 1, 0)
		valueOf(tInt)
	} else if take('!') {
		unary()
		needsBool()
		instruction(iSet, 1, 0, 0)
		instruction(iEqual, 0, 1, 0)
	} else {
		primary()
	}
}

func needsBool() {
	toValue()
	if xType != tBool {
		fail("bool expected")
	}
}

func level() int { // of the operator that stands here, 0 if there is none
	if is('*') || is('/') || is('%') || is('&') || isTwo('<', '<') || isTwo('>', '>') {
		return 5
	}
	if is('+') || is('-') || is('|') || is('^') {
		return 4
	}
	if isTwo('=', '=') || isTwo('!', '=') || is('<') || isTwo('<', '=') || is('>') || isTwo('>', '=') {
		return 3
	}
	if isTwo('&', '&') {
		return 2
	}
	if isTwo('|', '|') {
		return 1
	}
	return 0
}

func operator() int {
	op := iGreaterEqual
	if is('*') {
		op = iMultiply
	} else if is('/') {
		op = iDivide
	} else if is('%') {
		op = iRemainder
	} else if is('&') {
		op = iAnd
	} else if is('+') {
		op = iAdd
	} else if is('-') {
		op = iSubtract
	} else if is('|') {
		op = iOr
	} else if is('^') {
		op = iXor
	} else if is('<') {
		op = iLess
	} else if is('>') {
		op = iGreater
	} else if isTwo('<', '<') {
		op = iLeft
	} else if isTwo('>', '>') {
		op = iRight
	} else if isTwo('<', '=') {
		op = iLessEqual
	} else if isTwo('=', '=') {
		op = iEqual
	} else if isTwo('!', '=') {
		op = iNotEqual
	}
	next()
	return op
}

func shortcut(least int) { // && and ||: the second one only if the first one does not decide
	behind := newLabel()
	needsBool()
	next()
	if least == 2 {
		second := newLabel()
		jumpIfZero(second)
		binary(3)
		needsBool()
		jump(behind)
		putLabel(second)
		instruction(iSet, 0, 0, 0)
	} else {
		second := newLabel()
		jumpIfZero(second)
		instruction(iSet, 0, 0, 1)
		jump(behind)
		putLabel(second)
		binary(2)
		needsBool()
	}
	putLabel(behind)
}

func operate(op int, left int) { // left was pushed, the right value stands in t0
	right := xType
	if op == iLeft || op == iRight {
		right = tInt
	}
	t := left
	if t == tUntyped {
		t = right
	} else if right != tUntyped && right != t {
		fail("different types")
	}
	comparison := op >= iEqual && op <= iGreaterEqual
	if t == tBool && op != iEqual && op != iNotEqual || !isScalar(t) {
		fail("no operator for this type")
	}
	if !comparison && t != tInt && t != tUntyped {
		fail("in this subset only int has arithmetic")
	}
	takeLeft()
	if op == iDivide || op == iRemainder {
		last := waiting - 1
		if wOp[last] != iSet || wN[last] == 0 {
			label := newCheck()
			flush()
			out("jump_is t1 0")
			outLabel(label)
			put_byte(10)
		}
	}
	if op == iLeft || op == iRight {
		last := waiting - 1
		if wOp[last] != iSet || wN[last] < 0 || wN[last] > 63 {
			instruction(iSet, 2, 0, 64)
			jumpOutside(1, 2)
		}
	}
	if op == iRight { // it fills with zeros, so a negative number is inverted before and after
		instruction(iCopy, 3, 0, 0)
		instruction(iSet, 2, 0, 63)
		instruction(iRight, 3, 2, 0)
		instruction(iSet, 2, 0, 0)
		instruction(iSubtract, 2, 3, 0)
		instruction(iXor, 0, 2, 0)
	}
	instruction(op, 0, 1, 0)
	if op == iRight {
		instruction(iXor, 0, 2, 0)
	}
	if comparison {
		t = tBool
	}
	valueOf(t)
}

func binary(least int) {
	unary()
	l := level()
	for l >= least && l > 0 {
		if l < 3 {
			shortcut(l)
		} else {
			toValue()
			left := xType
			op := operator()
			instruction(iPush, 0, 0, 0)
			binary(l + 1)
			toValue()
			operate(op, left)
		}
		l = level()
	}
}

func expression() {
	binary(1)
}

// ------ Statements

func newVariable(name int, t int) int { // with the value 0
	s := newSymbol(name, aLocal, t)
	size := typeSize[t]
	frame = (frame + size + 7) / 8 * 8
	symPlace[s] = 0 - frame
	if frame > 1000000 {
		fail("too many bytes of local variables")
	}
	return s
}

func clear(s int) {
	size := typeSize[symType[s]]
	if size <= 8 {
		instruction(iSet, 0, 0, 0)
		instruction(iStore64, 0, 7, symPlace[s])
		return
	}
	top := newLabel()
	behind := newLabel()
	instruction(iCopy, 0, 7, 0)
	instruction(iAddNumber, 0, 0, symPlace[s])
	instruction(iSet, 1, 0, (size+7)/8)
	instruction(iSet, 2, 0, 0)
	putLabel(top)
	out("jump_is t1 0")
	outLabel(behind)
	put_byte(10)
	instruction(iStore64, 2, 0, 0)
	instruction(iAddNumber, 0, 0, 8)
	instruction(iAddNumber, 1, 0, 0-1)
	jump(top)
	putLabel(behind)
}

func localVariables() { // var a, b int
	first := symbols + 1
	newSymbol(takeName(), aLocal, tInt)
	for take(',') {
		newSymbol(takeName(), aLocal, tInt)
	}
	end := symbols
	t := readType()
	if isPairType(t) {
		fail("strings and slices exist only as arguments")
	}
	for s := first; s <= end; s++ {
		frame = (frame + typeSize[t] + 7) / 8 * 8
		symPlace[s] = 0 - frame
		symType[s] = t
		clear(s)
	}
	if frame > 1000000 {
		fail("too many bytes of local variables")
	}
}

func store(t int, base int, distance int) {
	if t == tByte || t == tBool {
		instruction(iStore8, 0, base, distance)
	} else if t == tInt32 {
		instruction(iStore32, 0, base, distance)
	} else {
		instruction(iStore64, 0, base, distance)
	}
}

func assign(op int) { // to the place in x. op = 0: =, otherwise += and so on
	t := xType
	base := xBase
	distance := xDistance
	if !xPlace || !isScalar(t) {
		fail("no variable with a single value")
	}
	if base == 0 {
		instruction(iPush, 0, 0, 0)
	}
	if op != 0 {
		toValue()
		instruction(iPush, 0, 0, 0)
	}
	if isTwo('+', '+') || isTwo('-', '-') {
		next()
		instruction(iSet, 0, 0, 1)
		valueOf(tUntyped)
	} else {
		next()
		expression()
		toValue()
	}
	if op != 0 {
		operate(op, t)
	}
	assignable(t)
	if base == 0 {
		instruction(iPop, 1, 0, 0)
		base = 1
	}
	store(t, base, distance)
}

func newValue(name int) { // name := expression
	next()
	expression()
	toValue()
	t := xType
	if t == tUntyped {
		t = tInt
	}
	if !isScalar(t) || t == tNone {
		fail("in this subset a new variable has a single value")
	}
	s := newVariable(name, t)
	store(t, 7, symPlace[s])
}

func simpleStatement() {
	if kind == tokenName && value > wLast {
		i := at
		for source[i] == ' ' {
			i++
		}
		if source[i] == ':' && source[i+1] == '=' {
			name := takeName()
			newValue(name)
			return
		}
	}
	expression()
	if is('=') {
		assign(0)
	} else if isTwo('+', '=') || isTwo('+', '+') {
		assign(iAdd)
	} else if isTwo('-', '=') || isTwo('-', '-') {
		assign(iSubtract)
	}
}

func block() bool { // true if its end is never reached
	count := symbols
	ended := false
	expect('{')
	for !is('}') {
		if kind == tokenEnd {
			fail("} expected")
		}
		if is(';') {
			next()
		} else {
			ended = statement()
		}
	}
	next()
	leaveScope(count)
	return ended
}

func condition(label int) {
	needsBool()
	jumpIfZero(label)
}

func ifStatement() bool {
	behind := newLabel()
	expression()
	condition(behind)
	ended := block()
	if !isWord(wElse) {
		putLabel(behind)
		return false
	}
	next()
	other := behind
	behind = newLabel()
	jump(behind)
	putLabel(other)
	otherEnded := false
	if isWord(wIf) {
		next()
		otherEnded = ifStatement()
	} else {
		otherEnded = block()
	}
	putLabel(behind)
	return ended && otherEnded
}

func forStatement() bool {
	count := symbols
	oldBreak := breakLabel
	oldContinue := continueLabel
	oldHas := hasBreak
	hasBreak = false
	top := newLabel()
	step := top
	behind := newLabel()
	endless := is('{')
	if endless {
		putLabel(top)
	} else {
		if !hasSemicolon() {
			putLabel(top)
			expression()
			condition(behind)
		} else {
			simpleStatement()
			expect(';')
			step = newLabel()
			body := newLabel()
			putLabel(top)
			expression()
			condition(behind)
			jump(body)
			expect(';')
			putLabel(step)
			simpleStatement()
			jump(top)
			putLabel(body)
		}
	}
	breakLabel = behind
	continueLabel = step
	block()
	jump(step)
	putLabel(behind)
	ended := endless && !hasBreak
	breakLabel = oldBreak
	continueLabel = oldContinue
	hasBreak = oldHas
	leaveScope(count)
	return ended
}

func hasSemicolon() bool { // in this line, outside of quotes: the long form of for
	i := at
	for source[i] != 10 {
		if source[i] == '\'' {
			i += 2
		} else if source[i] == ';' {
			return true
		}
		i++
	}
	return false
}

func switchStatement() bool { // the value stands in the frame
	oldBreak := breakLabel
	oldHas := hasBreak
	hasBreak = false
	behind := newLabel()
	breakLabel = behind
	expression()
	toValue()
	t := xType
	if t == tUntyped {
		t = tInt
	}
	if !isScalar(t) || t == tBool {
		fail("number expected")
	}
	frame += 8
	slot := 0 - frame
	instruction(iStore64, 0, 7, slot)
	expect('{')
	ended := true
	hasDefault := false
	for !take('}') {
		nextCase := newLabel()
		if isWord(wDefault) {
			next()
			hasDefault = true
		} else {
			if !isWord(wCase) || hasDefault {
				fail("case expected, default is the last one")
			}
			caseValues(slot, t, nextCase)
		}
		expect(':')
		count := symbols
		bodyEnded := false
		for !isWord(wCase) && !isWord(wDefault) && !is('}') {
			if is(';') {
				next()
			} else {
				bodyEnded = statement()
			}
		}
		leaveScope(count)
		ended = ended && bodyEnded
		jump(behind)
		putLabel(nextCase)
	}
	putLabel(behind)
	ended = ended && hasDefault && !hasBreak
	breakLabel = oldBreak
	hasBreak = oldHas
	return ended
}

func caseValues(slot int, t int, nextCase int) {
	body := newLabel()
	caseValue(slot, t)
	for is(',') {
		other := newLabel()
		jumpIfZero(other)
		jump(body)
		putLabel(other)
		caseValue(slot, t)
	}
	jumpIfZero(nextCase)
	putLabel(body)
}

func caseValue(slot int, t int) { // behind case or a comma
	next()
	expression()
	toValue()
	instruction(iPush, 0, 0, 0)
	left := xType
	instruction(iLoad64, 0, 7, slot)
	valueOf(t)
	operate(iEqual, left)
}

func returnStatement() {
	if resultType != tNone {
		expression()
		toValue()
		assignable(resultType)
	}
	jump(returnLabel)
}

func statement() bool { // true if what stands behind it is never reached
	word := 0
	if kind == tokenName {
		word = value
	}
	ended := false
	if word == wVar {
		next()
		localVariables()
	} else if word == wIf {
		next()
		ended = ifStatement()
	} else if word == wFor {
		next()
		ended = forStatement()
	} else if word == wSwitch {
		next()
		ended = switchStatement()
	} else if word == wBreak {
		next()
		hasBreak = true
		jump(breakLabel)
	} else if word == wContinue {
		next()
		jump(continueLabel)
	} else if word == wReturn {
		next()
		returnStatement()
		ended = true
	} else {
		if is('{') {
			ended = block()
		} else {
			simpleStatement()
		}
	}
	if !is('}') {
		expect(';')
	}
	return ended
}

// ------ Program

func writeChecks() {
	for i := 0; i < checks; i++ {
		putLabel(checkLabel[i])
		instruction(iSet, 3, 0, checkLine[i])
		flush()
		out("call x_outside\n")
	}
	checks = 0
}

func writeTexts(first int) {
	for i := first; i < texts; i++ {
		out(":d")
		outHex(i)
		put_byte(10)
		for j := 0; j < textSize[i]; j++ {
			c := text[textFirst[i]+j]
			outDigit(c >> 4)
			outDigit(c & 15)
			put_byte(' ')
		}
		out("00\n")
	}
}

func signature(function int, class int) { // the arguments become symbols of this class
	last := function
	words := 0
	first := symbols + 1
	expect('(')
	for !take(')') {
		s := newSymbol(takeName(), class, 0)
		t := readType()
		if !isPairType(t) && !isScalar(t) {
			fail("an array is passed as a slice")
		}
		symType[s] = t
		symNext[last] = s
		last = s
		words++
		if isPairType(t) {
			words++
		}
		if !is(')') {
			expect(',')
		}
	}
	for s := first; s <= symbols; s++ { // the last word stands at t7 + 16
		words--
		if isPairType(symType[s]) {
			words--
		}
		symPlace[s] = 16 + 8*words
	}
	symType[function] = 0
	if !is('{') {
		t := readType()
		if !isScalar(t) {
			fail("in this subset a result is a single value")
		}
		symType[function] = t
	}
}

func functionBody(s int) {
	at = symPlace[s]
	line = symBefore[s]
	kind = '{' + 256
	next()
	count := symbols
	arguments := newSymbol(0, aField, 0)
	signature(arguments, aLocal)
	resultType = symType[arguments]
	frame = 0
	firstText := texts
	body := newLabel()
	returnLabel = newLabel()
	putLabel(body)
	ended := block()
	if resultType != tNone && !ended {
		fail("return is missing")
	}
	putLabel(returnLabel)
	out("stack_from t7\npop t7\nreturn\n:")
	outName(symName[s])
	out("\npush t7\nstack_to t7\nreserve ")
	outHex(frame)
	put_byte(10)
	jump(body)
	writeChecks()
	writeTexts(firstText)
	leaveScope(count)
}

func constants() { // const NAME = value or const ( ... ) with iota
	if !take('(') {
		name := takeName()
		expect('=')
		s := newSymbol(name, aConstant, tUntyped)
		symPlace[s] = constant()
		return
	}
	i := 0
	counting := false
	for !take(')') {
		s := newSymbol(takeName(), aConstant, tUntyped)
		if take('=') {
			counting = isWord(wIota)
			if counting {
				next()
			} else {
				symPlace[s] = constant()
			}
		} else if !counting {
			fail("value expected")
		}
		if counting {
			symPlace[s] = i
		}
		i++
		expect(';')
	}
}

func globalVariables() {
	first := newSymbol(takeName(), aGlobal, 0)
	for take(',') {
		newSymbol(takeName(), aGlobal, 0)
	}
	end := symbols
	t := readType()
	if isPairType(t) {
		fail("strings and slices exist only as arguments")
	}
	for s := first; s <= end; s++ {
		globals = aligned(globals, t)
		symType[s] = t
		symPlace[s] = globals
		globals += typeSize[t]
	}
}

func skipBlock() {
	depth := 1
	expect('{')
	for depth > 0 {
		if is('{') {
			depth++
		} else if is('}') {
			depth--
		} else if kind == tokenEnd {
			fail("} expected")
		}
		next()
	}
}

func function() { // only the arguments. The bodies follow when all functions are known
	name := takeName()
	s := newSymbol(name, aFunction, 0)
	symPlace[s] = at - 1
	symBefore[s] = line
	signature(s, aField)
	usedTexts := textBytes
	skipBlock()
	textBytes = usedTexts
}

func declaration() {
	word := 0
	if kind == tokenName {
		word = value
	}
	next()
	if word == wPackage {
		next()
	} else if word == wConst {
		constants()
	} else if word == wVar {
		globalVariables()
	} else if word == wType {
		s := newSymbol(takeName(), aType, 0)
		symType[s] = readType()
	} else if word == wFunc {
		function()
	} else {
		fail("declaration expected")
	}
	expect(';')
}

func enterWords(s string) { // in the order of the constants, a blank behind each
	place := maxSource - 300
	first := place
	for i := 0; i < len(s); i++ {
		source[place] = int(s[i])
		if int(s[i]) == ' ' {
			findName(first, place-first)
			first = place + 1
		}
		place++
	}
}

func outsideFunction(s string, arguments int, result int) { // of the host
	place := maxSource - 150 + 20*symbols
	for i := 0; i < len(s); i++ {
		source[place+i] = int(s[i])
	}
	f := newSymbol(findName(place, len(s)), aFunction, result)
	if arguments == 1 {
		symNext[f] = newSymbol(0, aField, tInt)
	}
	symPlace[f] = 0 - 1
}

func main() {
	c := get_byte()
	for c >= 0 {
		limit(length, maxSource-400)
		source[length] = c
		length++
		c = get_byte()
	}
	source[length] = 10
	line = 1
	globals = 512 // table of operations and memory of the runtime
	enterWords("package const var type func struct if else for switch case default break continue return iota len true false int int32 byte bool string ")
	names++ // wLast
	types = tString
	typeSize[tInt] = 8
	typeSize[tInt32] = 4
	typeSize[tByte] = 1
	typeSize[tBool] = 1
	typeSize[tString] = 16
	outsideFunction("get_byte", 0, tInt)
	outsideFunction("put_byte", 1, tNone)
	outsideFunction("put_error_byte", 1, tNone)
	outsideFunction("stop", 1, tNone)
	out("jump memory\n:start\ncall f_main\nset t0 0\nload64 t1 t6 0\nload64 t1 t1 20\ncall_address t1\n")
	kind = tokenEnd
	next()
	for kind != tokenEnd {
		declaration()
	}
	for s := 1; s <= symbols; s++ {
		if symClass[s] == aFunction && symPlace[s] >= 0 {
			functionBody(s)
		}
	}
	flush()
	out(":memory\ncopy t5 t0\nset t0 ")
	outHex(globals)
	out("\nload64 t1 t5 18\ncall_address t1\ncopy t6 t0\nstore64 t5 t6 0\njump start\n")
	stop(0)
}
