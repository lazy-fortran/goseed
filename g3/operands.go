// The stack of operands. An operand is a constant, an address or a value, all of them given as base + distance, or the place in memory
// at this address. Nothing is written for it before it is used, so that constants and variables cost nothing.
package main

const (
	maxOperands = 10000
)

const ( // bases
	bNumber = iota // a constant: eValue, the entry eLarge, or for a text its name in eObject
	bGlobal        // t6 + distance
	bFrame         // t7 + distance
	bBlock         // t5 + distance: arguments and results of the present function
	bValue         // t0 + distance, only one operand at a time
	bSaved         // the address or value stands in the frame at eSlot, distance is added to it
	bText          // the address of the text eObject
)

const ( // classes of operands
	cNormal          = iota
	cType            // eType itself
	cPackage         // the package eObject
	cBuiltin         // the word eObject
	cFunction        // the symbol eObject
	cMethod          // the symbol eObject, the operand is the receiver
	cInterfaceMethod // the member eObject, the operand is the interface
	cMapElement      // eSlot: address of the map and of the key in the frame
	cAssertion       // eType is the wanted type, the operand is the interface
	cBlank           // _ on the left side
)

var top int
var eClass, eType, eBase, eValue, eLarge, eObject, eSlot, eMark [maxOperands]int
var ePlace [maxOperands]bool

var frame, frameMost int // bytes used below t7

func pushOperand(t int, isPlace bool, base int, distance int) {
	top++
	limit(top+2, maxOperands)
	eClass[top] = cNormal
	eType[top] = t
	ePlace[top] = isPlace
	eBase[top] = base
	eValue[top] = distance
	eLarge[top] = 0
	eObject[top] = 0
	eSlot[top] = 0
	eMark[top] = 0
}

func pushNumber(t int, n int) {
	pushOperand(t, false, bNumber, n)
}

func pushValue(t int) { // it stands in t0
	pushOperand(t, false, bValue, 0)
}

func pushClass(class int, t int, object int) {
	pushOperand(t, false, bNumber, 0)
	eClass[top] = class
	eObject[top] = object
}

func copyOperand(from int, to int) {
	eClass[to] = eClass[from]
	eType[to] = eType[from]
	ePlace[to] = ePlace[from]
	eBase[to] = eBase[from]
	eValue[to] = eValue[from]
	eLarge[to] = eLarge[from]
	eObject[to] = eObject[from]
	eSlot[to] = eSlot[from]
	eMark[to] = eMark[from]
}

func isNumber(i int) bool { // a constant, also a text or nil
	return eBase[i] == bNumber && !ePlace[i] && eClass[i] == cNormal
}

func newSlot(size int) int { // in the frame
	frame = roundUp(frame+size, 8)
	if frame > frameMost {
		frameMost = frame
	}
	return 0 - frame
}

// ------ From an operand to a register

func bitsOfNumber(i int) int { // the constant as it stands in a register
	if isReal(eType[i]) {
		if eLarge[i] > 0 {
			return realBits(eLarge[i])
		}
		return realBits(largeOf(eValue[i]))
	}
	if eLarge[i] > 0 {
		return lowBits(eLarge[i])
	}
	return eValue[i]
}

func baseIn(i int, r int) int { // the register that holds the base, r if it is none of the fixed ones
	base := eBase[i]
	if base == bGlobal {
		return 6
	}
	if base == bFrame {
		return 7
	}
	if base == bBlock {
		return 5
	}
	if base == bValue {
		return 0
	}
	if base == bSaved {
		if held == iStore64 && heldB == 7 && heldN == eSlot[i] && heldA == 0 && eMark[i] == emitted && quiet == 0 { // it still stands in t0
			held = 0
			return 0
		}
		emit(iLoad64, r, 7, eSlot[i])
	}
	if base == bNumber {
		set(r, bitsOfNumber(i))
		eValue[i] = 0
	}
	if base == bText {
		emit(iAddressText, r, 0, eObject[i])
		textUsed[eObject[i]] = 1
	}
	return r
}

func load(r int, t int, base int, distance int) { // changes t2 and t3, a float32 all
	size := sizeOf(t)
	if size == 1 {
		emit(iLoad8, r, base, distance)
	} else if size == 2 {
		emit(iLoad8, 3, base, distance)
		emit(iLoad8, r, base, distance+1)
		withNumber(iLeft, r, 8)
		emit(iOr, r, 3, 0)
	} else if size == 4 {
		emit(iLoad32, r, base, distance)
	} else {
		emit(iLoad64, r, base, distance)
	}
	if kindOf(t) == tFloat32 {
		callNumber(wRealFromSingle)
	} else if size == 4 && isUnsigned(t) || size < 4 && !isUnsigned(t) {
		cutTo(r, t)
	}
}

func fetch(i int, r int) { // the value of a scalar, or the address of an operand that is no place, in the register r, 0 or 1
	base := baseIn(i, r)
	if ePlace[i] {
		load(r, eType[i], base, eValue[i])
		ePlace[i] = false
	} else {
		if base != r {
			emit(iCopy, r, base, 0)
		}
		addTo(r, eValue[i])
	}
	eBase[i] = bValue
	eValue[i] = 0
}

func value() { // the last operand, a scalar, in t0
	settle()
	if !isScalar(eType[top]) && ePlace[top] {
		fail("no single value")
	}
	fetch(top, 0)
}

func addressIn(i int, r int) { // of a place
	base := baseIn(i, r)
	if base != r {
		emit(iCopy, r, base, 0)
	}
	addTo(r, eValue[i])
}

func saveOperand(i int) { // t0 becomes free
	if eBase[i] != bValue {
		return
	}
	eSlot[i] = newSlot(8)
	emit(iStore64, 0, 7, eSlot[i])
	eBase[i] = bSaved
	eMark[i] = emitted
}

func saveBase() {
	saveOperand(top)
}

func hold() { // the last operand stays valid while the next one is calculated
	settle()
	if ePlace[top] && eBase[top] == bValue && isScalar(eType[top]) {
		value()
	}
	saveBase()
}

func addressOf() { // the place becomes a pointer to it
	settle()
	if !ePlace[top] {
		toPlace()
	}
	ePlace[top] = false
	eType[top] = pointerTo(eType[top])
}

func toPlace() { // a constant or value goes to the frame
	settle()
	if ePlace[top] {
		return
	}
	t := usualType(eType[top])
	slot := newSlot(sizeOf(t))
	convert(t)
	storeAt(bFrame, 0, slot, t)
	pushOperand(t, true, bFrame, slot)
}

func follow() { // the place to which the pointer shows
	settle()
	t := eType[top]
	if kindOf(t) != tPointer {
		fail("no pointer")
	}
	if ePlace[top] || eBase[top] == bNumber {
		value()
	}
	ePlace[top] = true
	eType[top] = elementOf(t)
}

// ------ Storing

func storeWords(t int, d int, isZero bool) { // the last operand to the place d, up to four words
	size := sizeOf(t)
	from := 0
	if !isZero {
		from = baseIn(top, 0)
	}
	to := baseIn(d, 1)
	if isZero {
		set(2, 0)
	}
	for i := 0; i < size; i += 8 {
		if !isZero {
			emit(iLoad64, 2, from, eValue[top]+i)
		}
		emit(iStore64, 2, to, eValue[d]+i)
	}
}

func storeScalar(t int, to int, distance int) { // t0. Changes t3
	size := sizeOf(t)
	if size == 1 {
		emit(iStore8, 0, to, distance)
	} else if size == 2 {
		emit(iStore8, 0, to, distance)
		emit(iCopy, 3, 0, 0)
		withNumber(iRight, 3, 8)
		emit(iStore8, 3, to, distance+1)
	} else if size == 4 {
		emit(iStore32, 0, to, distance)
	} else {
		emit(iStore64, 0, to, distance)
	}
}

func storeInto(d int) { // the last operand, already converted, to the place d. It is taken from the stack
	t := eType[d]
	settle()
	if isScalar(t) {
		value()
		if kindOf(t) == tFloat32 {
			callNumber(wRealToSingle)
		}
		to := baseIn(d, 1)
		storeScalar(t, to, eValue[d])
	} else if isNumber(top) && kindOf(t) == tString {
		length := int(nLength[eObject[top]])
		to := baseIn(d, 1)
		if to == 0 {
			emit(iCopy, 1, 0, 0)
			to = 1
		}
		if length > 0 {
			emit(iAddressText, 0, 0, eObject[top])
			textUsed[eObject[top]] = 1
		} else {
			set(0, 0)
		}
		emit(iStore64, 0, to, eValue[d])
		set(0, length)
		emit(iStore64, 0, to, eValue[d]+8)
	} else if isNumber(top) && isComplex(t) {
		part := tFloat64
		if kindOf(t) == tComplex64 {
			part = tFloat32
		}
		large := eLarge[top]
		n := eValue[top]
		top--
		pushNumber(part, n)
		eLarge[top] = large
		copyOperand(d, top+1)
		eType[top+1] = part
		storeInto(top + 1)
		pushNumber(part, 0)
		copyOperand(d, top+1)
		eType[top+1] = part
		eValue[top+1] += sizeOf(part)
		storeInto(top + 1)
		return
	} else if isNumber(top) { // nil
		storeWords(t, d, true)
	} else {
		size := sizeOf(t)
		if size <= 32 && size%8 == 0 {
			storeWords(t, d, false)
		} else {
			addressIn(top, 0)
			addressIn(d, 1)
			set(2, size)
			plain("call x_copy\n")
		}
	}
	top--
}

func storeAt(base int, slot int, distance int, t int) { // the last operand to this place
	d := top + 1
	eClass[d] = cNormal
	eType[d] = t
	ePlace[d] = true
	eBase[d] = base
	eValue[d] = distance
	eSlot[d] = slot
	eMark[d] = 0
	storeInto(d)
}

func store() { // the last operand to the place before it. Both are taken from the stack
	storeInto(top - 1)
	top--
}

func toSlot(t int) { // the last operand becomes a copy in the frame that nothing else changes
	slot := newSlot(sizeOf(t))
	storeAt(bFrame, 0, slot, t)
	pushOperand(t, true, bFrame, slot)
}

func clearPlace(i int) { // the place gets the value 0
	size := sizeOf(eType[i])
	if size <= 32 && size%8 == 0 {
		to := baseIn(i, 1)
		set(2, 0)
		for at := 0; at < size; at += 8 {
			emit(iStore64, 2, to, eValue[i]+at)
		}
	} else {
		addressIn(i, 1)
		set(2, size)
		plain("call x_clear\n")
	}
}

func allocate(size int) { // the address of new memory in t0. Changes t1 to t3
	set(0, size)
	plain("call x_new\n")
}

// ------ Calls of our own runtime

func callNumber(word int) { // a function with one number, in t0, and one result there. It may change all others
	slot := newSlot(16)
	emit(iStore64, 0, 7, slot)
	callSymbol(runtimeFunction(word), slot)
	emit(iLoad64, 0, 7, slot+8)
}

func callRuntime(word int, count int) { // with the last operands as arguments. The result takes their place
	s := runtimeFunction(word)
	t := methodType(s)
	if int(typeMembers[t]) != count {
		failAt("arguments of", word)
	}
	block := newSlot(blockSize(t))
	for i := top - count + 1; i < top; i++ {
		saveOperand(i)
	}
	for i := count - 1; i >= 0; i-- {
		part := int(mType[int(typeFirst[t])+i])
		if isScalar(part) && (ePlace[top] || isReal(eType[top])) {
			value()
		}
		eType[top] = part
		storeAt(bFrame, 0, block+memberPlace(t, i), part)
	}
	callSymbol(s, block)
	if int(typeResults[t]) > 0 {
		pushResults(t, block)
	}
}

func memberPlace(t int, count int) int { // of an argument or result in the block of a call
	place := 0
	for i := 0; i < count; i++ {
		place += roundUp(sizeOf(int(mType[int(typeFirst[t])+i])), 8)
	}
	return place
}

func blockSize(t int) int {
	return memberPlace(t, int(typeMembers[t])+int(typeResults[t]))
}

// ------ Conversions

func settle() { // an element of a map, a checked type or a function as a value
	class := eClass[top]
	if class == cNormal {
		return
	}
	if class == cMapElement {
		readMapElement()
	} else if class == cAssertion {
		checkAssertion()
	} else if class == cFunction {
		functionValue()
	} else if class == cMethod || class == cInterfaceMethod {
		methodValue()
	} else if class == cType {
		fail("a type is no value")
	} else {
		fail("no value")
	}
}

func fitsType(i int, t int) bool { // the constant is a number of this type
	kind := kindOf(t)
	if isReal(t) || isComplex(t) {
		return true
	}
	large := eLarge[i]
	if large > 0 && !isWhole(large) {
		return false
	}
	n := eValue[i]
	bits := 8 * sizeOf(t)
	if kind >= tUint && kind <= tUintptr {
		if large > 0 {
			return lSign[large] > 0 && bitsOf(large) <= bits
		}
		return n >= 0 && (bits == 64 || n>>bits == 0)
	}
	if large > 0 {
		return false
	}
	return bits == 64 || n>>(bits-1) == 0 || n>>(bits-1) == 0-1
}

func small(i int) { // a constant that is an int again has no entry
	if eLarge[i] > 0 && isSmall(eLarge[i]) {
		eValue[i] = lowBits(eLarge[i])
		eLarge[i] = 0
	}
}

func convertNumber(t int) { // a constant gets this type
	from := eType[top]
	if from == tNil {
		kind := kindOf(t)
		if kind < tChan || kind == tString || kind == tStruct || kind == tArray {
			fail("nil for a type without it")
		}
	} else if isText(from) != isText(t) || isTruth(from) != isTruth(t) {
		fail("constant of another type")
	} else if !isText(from) && !isTruth(from) && !isFree(t) {
		if isInteger(t) && eLarge[top] > 0 { // 365.2425 * 400: the last bits of a fraction do not count
			eLarge[top] = rounded(eLarge[top], 500)
			small(top)
		}
		if !fitsType(top, t) {
			fail("constant does not fit into its type")
		}
		if isReal(t) && eLarge[top] > 0 {
			if kindOf(t) == tFloat32 {
				eLarge[top] = rounded(eLarge[top], 24)
			} else {
				eLarge[top] = rounded(eLarge[top], 53)
			}
		}
		small(top)
	}
	eType[top] = t
}

func makeInterface(t int) { // the last operand becomes this interface
	from := usualType(eType[top])
	if eType[top] == tNil {
		eType[top] = t
		return
	}
	if isFree(eType[top]) {
		convert(from)
	}
	if !implements(from, t) {
		addTypeName(from)
		say("without the methods of ")
		addTypeName(t)
		failAt("the interface", newName(kName))
	}
	typeUsed[from] = 1
	if !isDirect(from) {
		hold()
		size := sizeOf(from)
		allocate(size)
		slot := newSlot(8)
		emit(iStore64, 0, 7, slot)
		storeAt(bSaved, slot, 0, from)
		pushOperand(tUnsafe, true, bFrame, slot)
	}
	value()
	slot := newSlot(16)
	emit(iStore64, 0, 7, slot+8)
	emit(iAddressType, 0, 0, from)
	emit(iStore64, 0, 7, slot)
	top--
	pushOperand(t, true, bFrame, slot)
}

func isAssignable(from int, t int) bool {
	if from == t || int(typeUnder[from]) == int(typeUnder[t]) && (int(typeName[from]) == 0 || int(typeName[t]) == 0) {
		return true
	}
	return from == tFreeBool && isTruth(t)
}

func convert(t int) { // for an assignment
	settle()
	from := eType[top]
	if from == t {
		return
	}
	kindOf(from)
	if isInterface(t) {
		if isInterface(from) {
			if !implements(from, t) {
				fail("interface without these methods")
			}
			eType[top] = t
			return
		}
		makeInterface(t)
		return
	}
	if isNumber(top) && isFree(from) {
		convertNumber(t)
		return
	}
	kindOf(t)
	if from == tFreeInt && isInteger(t) { // 1 << n
		value()
		cutTo(0, t)
		eType[top] = t
		return
	}
	if !isAssignable(from, t) {
		addTypeName(from)
		addText(" as ")
		addTypeName(t)
		failAt("wrong type", newName(kName))
	}
	eType[top] = t
}

func isBytes(t int) bool {
	return kindOf(t) == tSlice && kindOf(int(typeElement[t])) == tUint8
}

func isRunes(t int) bool {
	return kindOf(t) == tSlice && kindOf(int(typeElement[t])) == tInt32
}

func convertWhole(from int, t int) { // the last operand in t0
	a := sizeOf(from)
	b := sizeOf(t)
	if b == 8 || isUnsigned(from) && a < b || isUnsigned(from) == isUnsigned(t) && a <= b {
		return
	}
	cutTo(0, t)
}

func convertReal(from int, t int) { // the last operand, one of both types is real
	value()
	if isReal(from) && !isReal(t) {
		if isUnsigned(t) && sizeOf(t) == 8 {
			callNumber(wRealToUnsigned)
		} else {
			callNumber(wRealToWhole)
		}
		cutTo(0, t)
	} else if !isReal(from) {
		if isUnsigned(from) && sizeOf(from) == 8 {
			callNumber(wRealFromUnsigned)
		} else {
			callNumber(wRealFromWhole)
		}
	}
	if kindOf(t) == tFloat32 && kindOf(from) != tFloat32 {
		callNumber(wRealRound)
	}
}

func conversion(t int) { // T(x)
	settle()
	from := eType[top]
	if isNumber(top) && from != tNil && !isInterface(t) {
		if isText(t) && isInteger(from) { // a character
			addRune(eValue[top])
			eObject[top] = newName(kText)
			eType[top] = t
			return
		}
		if isTruth(t) || isText(t) || isInteger(t) || isReal(t) || isComplex(t) {
			if isReal(from) && !isFree(from) && isInteger(t) && eLarge[top] > 0 {
				eLarge[top] = truncated(eLarge[top])
			}
			convertNumber(t)
			return
		}
	}
	if isFree(from) && from != tNil && !isInterface(t) {
		convert(usualTypeFor(from, t))
		from = eType[top]
	}
	if isText(t) && isBytes(from) {
		callRuntime(wTextOfBytes, 1)
	} else if isText(t) && isRunes(from) {
		callRuntime(wTextOfRunes, 1)
	} else if isText(t) && isInteger(from) {
		value()
		callRuntime(wTextOfRune, 1)
	} else if isBytes(t) && isText(from) {
		callRuntime(wBytesOfText, 1)
	} else if isRunes(t) && isText(from) {
		callRuntime(wRunesOfText, 1)
	} else if isInteger(t) && isInteger(from) {
		value()
		convertWhole(from, t)
	} else if (isInteger(t) || isReal(t)) && (isInteger(from) || isReal(from)) {
		if kindOf(t) != kindOf(from) {
			convertReal(from, t)
		}
	} else if isInterface(t) {
		convert(t)
		return
	} else {
		kind := kindOf(t)
		other := kindOf(from)
		isAddress := (kind == tPointer || kind == tUnsafe || kind == tUintptr) && (other == tPointer || other == tUnsafe || other == tUintptr)
		if !isAddress && int(typeUnder[from]) != int(typeUnder[t]) && from != tNil && !isComplex(t) {
			addTypeName(from)
			addText(" to ")
			addTypeName(t)
			failAt("conversion from", newName(kName))
		}
	}
	eType[top] = t
}

func usualTypeFor(from int, t int) int { // a shift without a type gets that of the conversion
	if from == tFreeInt && isInteger(t) {
		return t
	}
	return usualType(from)
}
