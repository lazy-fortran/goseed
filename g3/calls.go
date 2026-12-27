// Calls, functions of the language, closures
package main

// ------ Functions as names in the output

func outFunction(s int) {
	if int(symState[s]) == isOutside {
		other := aliasOf(s)
		if other == 0 {
			out("f_")
			outName(int(symName[s]))
			return
		}
		s = other
	}
	out("f_")
	if int(symScope[s]) > 0 {
		outName(int(packageName[int(symScope[s])]))
		put_byte('.')
	}
	outName(int(symName[s]))
	put_byte('.')
	outDigits(s, 28)
}

func runtimeFunction(word int) int {
	s := find(word, runtimePackage)
	if s == 0 {
		failAt("our package runtime is missing, or its function", word)
	}
	return s
}

func setBlock(block int) {
	emit(iCopy, 5, 7, 0)
	addTo(5, block)
}

func ownBlock() { // behind a call
	emit(iLoad64, 5, 7, 0-8)
}

func callSymbol(s int, block int) {
	useFunction(s)
	setBlock(block)
	if quiet == 0 {
		plain("call ")
		outFunction(s)
		put_byte(10)
	}
	ownBlock()
}

func outBoundAddress(class int, method int, receiver int) { // to t0: code that puts the receiver of a closure before the arguments
	if class == cMethod {
		useFunction(method)
	}
	limit(bounds+1, 10000)
	boundClass[bounds] = class
	boundMethod[bounds] = method
	boundReceiver[bounds] = receiver
	boundScope[bounds] = scope
	if quiet == 0 {
		plain("address t0 b")
		outDigits(bounds, 28)
		put_byte(10)
		bounds++
	}
}

var bounds int
var boundClass, boundMethod, boundReceiver, boundScope [10000]int

// ------ Calls

const (
	directCall = iota
	valueCall  // the function value stands in a slot
	methodCall // the type stands in a slot, the interface method is known
)

var deferAt int // token of the parenthesis whose call is deferred

func methodNumber(m int) int { // of a member of an interface, the same for all interfaces
	return int(mScope[m])<<20 + int(mName[m])
}

func endCall(kind int, object int, slot int, block int, size int, isDeferred bool) {
	if quiet > 0 {
		return
	}
	if kind == directCall {
		useFunction(object)
		if !isDeferred {
			setBlock(block)
			plain("call ")
			outFunction(object)
			put_byte(10)
			ownBlock()
			return
		}
		set(4, 0)
		plain("address t0 ")
		outFunction(object)
		put_byte(10)
	} else if kind == valueCall {
		emit(iLoad64, 4, 7, slot)
		emit(iLoad64, 0, 4, 0)
	} else {
		emit(iLoad64, 0, 7, slot)
		label := newCheck(methodCheck)
		flush()
		out("jump_is t0 0 ")
		outLabel(label)
		set(1, methodNumber(object))
		plain("call x_method\n")
		set(4, 0)
	}
	if isDeferred {
		emit(iCopy, 1, 7, 0)
		addTo(1, block)
		set(2, size)
		plain("call x_defer\n")
		return
	}
	setBlock(block)
	emit(iCallAddress, 0, 0, 0)
	ownBlock()
}

func pushResults(t int, start int) { // start: of the arguments without the receiver
	count := int(typeMembers[t])
	results := int(typeResults[t])
	if results == 0 {
		pushOperand(tNone, false, bNumber, 0)
	} else if results == 1 {
		pushOperand(int(mType[int(typeFirst[t])+count]), true, bFrame, start+memberPlace(t, count))
	} else {
		typeKey[startType(tTuple, 0)] = int32(t)
		pushOperand(finishType(), true, bFrame, start)
	}
}

func partsOf(tuple int) int {
	return int(typeResults[int(typeKey[tuple])])
}

func pushPart(tuple int, start int, number int) { // one of several results
	t := int(typeKey[tuple])
	count := int(typeMembers[t]) + number
	pushOperand(int(mType[int(typeFirst[t])+count]), true, bFrame, start+memberPlace(t, count))
}

func countArguments() int { // up to the closing parenthesis
	place := here
	count := 0
	for token != wClose {
		count++
		for token != wComma && token != wClose {
			if token == wOpen || token == wIndex || token == wBegin {
				skipBrackets()
			} else {
				next()
			}
		}
		take(wComma)
	}
	goTo(place)
	return count
}

func isSpread() bool { // the last argument is x...
	place := here
	result := false
	for token != wClose {
		result = token == wMore
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
	}
	goTo(place)
	return result
}

func pushArgument(tuple int, start int, number int) {
	if tuple > 0 {
		pushPart(tuple, start, number)
		return
	}
	expression()
	if token != wMore {
		if token != wClose {
			expect(wComma)
		}
	}
}

func arguments(t int, start int) { // behind ( up to behind ). They go to the frame from start on
	old := noLiteral
	noLiteral = false
	count := int(typeMembers[t])
	isMore := int(typeCount[t]) == 1
	given := countArguments()
	spread := isSpread()
	tuple := 0
	tupleStart := 0
	if given == 1 && (count != 1 || isMore) && !spread {
		expression()
		settle()
		if kindOf(eType[top]) == tTuple {
			tuple = eType[top]
			tupleStart = eValue[top]
			given = partsOf(tuple)
			top--
		}
	}
	if given < count-oneIf(isMore) || given > count && !isMore {
		fail("wrong number of arguments")
	}
	isRead := given == 1 && (count != 1 || isMore) && !spread && tuple == 0 // the only argument is on the stack
	fixed := count
	if isMore && !spread {
		fixed = count - 1
	}
	for i := 0; i < fixed; i++ {
		if !isRead {
			pushArgument(tuple, tupleStart, i)
		} else {
			take(wComma)
		}
		isRead = false
		part := int(mType[int(typeFirst[t])+i])
		convert(part)
		storeAt(bFrame, 0, start+memberPlace(t, i), part)
	}
	if spread {
		expect(wMore)
		take(wComma)
	} else if isMore {
		moreArguments(t, start, given-fixed, tuple, tupleStart, isRead)
	}
	noLiteral = old
	expect(wClose)
}

func moreArguments(t int, start int, count int, tuple int, tupleStart int, isRead bool) { // for ... as a slice
	last := int(typeMembers[t]) - 1
	slice := int(mType[int(typeFirst[t])+last])
	place := start + memberPlace(t, last)
	if count == 0 {
		pushNumber(tNil, 0)
		storeAt(bFrame, 0, place, slice)
		return
	}
	element := int(typeElement[slice])
	size := sizeOf(element)
	if isRead {
		convert(element)
		hold()
	}
	allocate(size * count)
	slot := newSlot(8)
	emit(iStore64, 0, 7, slot)
	for i := 0; i < count; i++ {
		if !isRead {
			pushArgument(tuple, tupleStart, last+i)
			convert(element)
		} else {
			take(wComma)
		}
		isRead = false
		storeAt(bSaved, slot, i*size, element)
	}
	pushOperand(tUnsafe, true, bFrame, slot)
	storeAt(bFrame, 0, place, tUnsafe)
	pushNumber(tInt, count)
	storeAt(bFrame, 0, place+8, tInt)
	pushNumber(tInt, count)
	storeAt(bFrame, 0, place+16, tInt)
}

func call() { // behind (
	isDeferred := here-1 == deferAt
	class := eClass[top]
	t := eType[top]
	object := eObject[top]
	if class == cType {
		top--
		old := noLiteral
		noLiteral = false
		expression()
		noLiteral = old
		take(wComma)
		expect(wClose)
		conversion(t)
		return
	}
	if class == cBuiltin {
		top--
		if isDeferred {
			fail("defer of a function of the language")
		}
		old := noLiteral
		noLiteral = false
		builtin(object)
		noLiteral = old
		return
	}
	offset := 0
	kind := directCall
	slot := 0
	if class == cMethod {
		offset = roundUp(sizeOf(eSlotType[top]), 8)
	} else if class == cInterfaceMethod {
		offset = 8
	}
	size := 0
	block := 0
	if class == cNormal || class == cMapElement || class == cAssertion {
		settle()
		t = eType[top]
		if kindOf(t) != tFunction {
			fail("no function")
		}
		kind = valueCall
		value()
		slot = newSlot(8)
		emit(iStore64, 0, 7, slot)
		top--
	}
	kindOf(t)
	size = blockSize(t) + offset
	block = newSlot(size)
	if class == cMethod {
		eClass[top] = cNormal
		eType[top] = eSlotType[top]
		storeAt(bFrame, 0, block, eSlotType[top])
	} else if class == cInterfaceMethod {
		kind = methodCall
		eClass[top] = cNormal
		base := baseIn(top, 1)
		slot = newSlot(8)
		emit(iLoad64, 2, base, eValue[top]+8)
		emit(iLoad64, 0, base, eValue[top])
		emit(iStore64, 2, 7, block)
		emit(iStore64, 0, 7, slot)
		top--
	} else if class == cFunction {
		top--
	}
	arguments(t, block+offset)
	endCall(kind, object, slot, block, size, isDeferred)
	pushResults(t, block+offset)
}

// ------ Functions of the language

func readArgument() { // and the comma behind it
	expression()
	settle()
	if token != wClose {
		expect(wComma)
	}
}

func lengthOf(word int) {
	readArgument()
	expect(wClose)
	t := pointed(eType[top])
	kind := kindOf(t)
	if kind == tArray {
		top--
		pushNumber(tInt, int(typeCount[t]))
	} else if kind == tMap {
		value()
		eType[top] = tUnsafe
		callRuntime(wMapLength, 1)
	} else if isNumber(top) && isText(t) {
		n := int(nLength[eObject[top]])
		top--
		pushNumber(tInt, n)
	} else if kind == tSlice || kind == tString && word == wLen {
		eValue[top] += 8 + 8*oneIf(word == wCap)
		eType[top] = tInt
	} else {
		fail("no length")
	}
}

func appendCall() {
	readArgument()
	t := eType[top]
	if kindOf(t) != tSlice {
		fail("slice expected")
	}
	toSlot(t)
	slot := eValue[top]
	top--
	element := int(typeElement[t])
	size := sizeOf(element)
	given := countArguments()
	if isSpread() {
		expression()
		settle()
		expect(wMore)
		take(wComma)
		if eType[top] != tNil {
			toPlace()
			saveBase()
			copyOperand(top, top+1)
			top++
			eValue[top-1] += 8
			eType[top-1] = tInt
			eType[top] = tUnsafe
			pushNumber(tInt, size)
			pushOperand(tUnsafe, false, bFrame, slot)
			callRuntime(wAppendSlice, 4)
		} else {
			top--
		}
	} else if given > 0 {
		first := top + 1
		for i := 0; i < given; i++ {
			readArgument()
			convert(element)
			if given > 1 && !isNumber(top) {
				toSlot(element)
			}
		}
		if given == 1 {
			hold()
		}
		pushOperand(tUnsafe, false, bFrame, slot)
		pushNumber(tInt, given)
		pushNumber(tInt, size)
		callRuntime(wGrowSlice, 3)
		value()
		saveBase()
		place := eSlot[top]
		top--
		for i := 0; i < given; i++ {
			copyOperand(first+i, top+1)
			top++
			storeAt(bSaved, place, i*size, element)
		}
		top = first - 1
	}
	expect(wClose)
	pushOperand(t, true, bFrame, slot)
}

func copyCall() {
	readArgument()
	size := sizeOf(elementOf(eType[top]))
	toPlace()
	saveBase()
	ePlace[top] = false
	eType[top] = tUnsafe
	readArgument()
	toPlace()
	saveBase()
	ePlace[top] = false
	eType[top] = tUnsafe
	pushNumber(tInt, size)
	expect(wClose)
	callRuntime(wCopySlice, 3)
}

func makeCall() {
	t := readType()
	take(wComma)
	kind := kindOf(t)
	if kind == tMap {
		if token != wClose { // the expected number of elements
			readArgument()
			top--
		}
		pushTypeAddress(t)
		callRuntime(wNewMap, 1)
	} else if kind == tSlice {
		readArgument()
		indexValue()
		eType[top] = tInt
		if token == wClose {
			slot := newSlot(8)
			emit(iStore64, 0, 7, slot)
			top--
			pushOperand(tInt, true, bFrame, slot)
			pushOperand(tInt, true, bFrame, slot)
		} else {
			saveBase()
			readArgument()
			indexValue()
			eType[top] = tInt
		}
		pushNumber(tInt, sizeOf(int(typeElement[t])))
		callRuntime(wMakeSlice, 3)
	} else {
		fail("make of this type")
	}
	expect(wClose)
	eType[top] = t
}

func complexCall() {
	readArgument()
	hold()
	readArgument()
	expect(wClose)
	part := eType[top]
	if isFree(part) {
		part = eType[top-1]
	}
	if isFree(part) {
		part = tFloat64
	}
	t := tComplex128
	if kindOf(part) == tFloat32 {
		t = tComplex64
	}
	slot := newSlot(16)
	convert(part)
	storeAt(bFrame, 0, slot+sizeOf(part), part)
	convert(part)
	storeAt(bFrame, 0, slot, part)
	pushOperand(t, true, bFrame, slot)
}

func partCall(word int) { // real and imag
	readArgument()
	expect(wClose)
	toPlace()
	part := tFloat64
	if kindOf(eType[top]) == tComplex64 {
		part = tFloat32
	}
	eType[top] = part
	if word == wImag {
		eValue[top] += sizeOf(part)
	}
}

func printCall(isLine bool) {
	for i := 0; token != wClose; i++ {
		if isLine && i > 0 {
			pushNumber(tString, 0)
			addCharacter(' ')
			eObject[top] = newName(kText)
			callRuntime(wPrintText, 1)
		}
		readArgument()
		t := usualType(eType[top])
		if isFree(eType[top]) {
			convert(t)
		}
		word := wPrintPointer
		wanted := tUnsafe
		if isText(t) {
			word = wPrintText
			wanted = tString
		} else if isInteger(t) {
			word = wPrintWhole
			wanted = tInt
			if isUnsigned(t) {
				word = wPrintUnsigned
				wanted = tUint
			}
		} else if isReal(t) {
			word = wPrintReal
			wanted = tFloat64
		} else if isTruth(t) {
			word = wPrintTruth
			wanted = tBool
		} else if isInterface(t) {
			word = wPrintInterface
			wanted = tEmpty
		}
		if isScalar(t) {
			value()
		}
		eType[top] = wanted
		callRuntime(word, 1)
	}
	if isLine {
		pushNumber(tString, 0)
		addCharacter(10)
		eObject[top] = newName(kText)
		callRuntime(wPrintText, 1)
	}
	expect(wClose)
	pushOperand(tNone, false, bNumber, 0)
}

func builtin(word int) { // behind (
	if word == wLen || word == wCap {
		lengthOf(word)
	} else if word == wAppend {
		appendCall()
	} else if word == wCopy {
		copyCall()
	} else if word == wMake {
		makeCall()
	} else if word == wNew {
		t := readType()
		expect(wClose)
		allocate(sizeOf(t))
		pushValue(pointerTo(t))
	} else if word == wDelete {
		readArgument()
		t := eType[top]
		value()
		eType[top] = tUnsafe
		saveBase()
		readArgument()
		convert(int(typeKey[t]))
		toSlot(int(typeKey[t]))
		ePlace[top] = false
		eType[top] = tUnsafe
		callRuntime(wMapDelete, 2)
		expect(wClose)
		pushOperand(tNone, false, bNumber, 0)
	} else if word == wPanic {
		readArgument()
		convert(tEmpty)
		callRuntime(wPanicValue, 1)
		expect(wClose)
		pushOperand(tNone, false, bNumber, 0)
	} else if word == wRecover {
		expect(wClose)
		callRuntime(wRecoverValue, 0)
	} else if word == wComplex {
		complexCall()
	} else if word == wReal || word == wImag {
		partCall(word)
	} else if word == wPrint || word == wPrintln {
		printCall(word == wPrintln)
	} else if word == wSizeof || word == wAlignof {
		quiet++
		readArgument()
		quiet--
		expect(wClose)
		n := sizeOf(usualType(eType[top]))
		if word == wAlignof {
			n = int(typeAlign[usualType(eType[top])])
		}
		top--
		pushNumber(tUintptr, n)
	} else if word == wOffsetof {
		quiet++
		operand()
		quiet--
		expect(wClose)
		n := int(mPlace[foundMember])
		top--
		pushNumber(tUintptr, n)
	} else {
		failAt("function not known", word)
	}
}

// ------ Bodies of functions

const (
	maxNesting  = 50
	maxCaptured = 200
)

var nesting int // functions around the present place, 1 for one outside of all others
var captureCount [maxNesting]int
var capture [10000]int // maxNesting * maxCaptured
var functionType, resultStart, returnLabel int
var hasDefer, hasNames bool // the results have names
var stamp int               // number of the present function outside of all others
var nMoved, nTouched [maxNames]int32
var blockStart int // the symbols of the present block follow it

func captured(level int, s int) int { // the place of the variable in the closure
	first := level * maxCaptured
	for i := 0; i < captureCount[level]; i++ {
		if capture[first+i] == s {
			return i
		}
	}
	limit(captureCount[level]+1, maxCaptured)
	if int(symPointer[s]) != 1 {
		failAt("variable of the outer function is not in memory", int(symName[s]))
	}
	capture[first+captureCount[level]] = s
	captureCount[level]++
	return captureCount[level] - 1
}

// Marks the names whose variables have to stay when the function has ended: those behind &, those that a closure uses, and for
// structs and arrays those with a method call or a section. The variables of such names get memory of their own
func findMoved() { // here is the { of a function
	stamp++
	depth := 0
	closureEnd := 0 // tokens before it belong to a closure
	before := 0
	for i := here; depth > 0 || i == here; i++ {
		name := int(tName[i])
		kind := int(nKind[name])
		if name == wBegin {
			depth++
		} else if name == wEnd {
			depth--
		} else if name == wFunc && i > closureEnd {
			place := here
			goTo(i + 1)
			signature()
			if token == wBegin {
				skipBrackets()
				closureEnd = here
			}
			goTo(place)
		} else if name == wAnd && int(nKind[before]) == kOther && before != wClose && before != wIndexEnd && before != wEnd || name == wAnd && (before == wReturn || before == wCase) {
			j := i + 1
			for int(tName[j]) == wOpen {
				j++
			}
			nMoved[int(tName[j])] = int32(stamp)
		} else if kind == kName && (name < wBreak || name > wVar) && before != wPoint {
			if i < closureEnd {
				nMoved[name] = int32(stamp)
			}
			findTouched(i)
		}
		before = name
		if name == 0 {
			fail("function does not end")
		}
	}
}

func findTouched(i int) {
	name := int(tName[i])
	place := here
	goTo(i + 1)
	points := 0
	for token == wPoint || token == wIndex {
		if token == wPoint {
			next()
			next()
			points++
		} else {
			depth := 0
			for {
				if token == wIndex || token == wOpen || token == wBegin {
					depth++
				}
				if token == wIndexEnd || token == wClose || token == wEnd {
					depth--
				}
				if token == wColon && depth == 1 {
					nTouched[name] = int32(stamp)
				}
				next()
				if depth == 0 || token == 0 {
					break
				}
			}
		}
	}
	if token == wOpen && points > 0 {
		nTouched[name] = int32(stamp)
	}
	goTo(place)
}

func isMoved(name int, t int) bool {
	if int(nMoved[name]) == stamp {
		return true
	}
	kind := kindOf(t)
	return int(nTouched[name]) == stamp && (kind == tArray || kind == tStruct || int(typeMethods[t]) != 0 && kind != tPointer)
}

func newVariable(name int, t int) int { // without a value. Its place becomes an operand
	sizeOf(t)
	if name == wBlank {
		pushOperand(t, true, bFrame, newSlot(sizeOf(t)))
		return 0
	}
	if isMoved(name, t) {
		allocate(sizeOf(t))
		slot := newSlot(8)
		emit(iStore64, 0, 7, slot)
		s := newLocal(name, aLocal, t)
		symPointer[s] = 1
		symPlace[s] = int32(slot)
		pushVariable(s)
		return s
	}
	slot := newSlot(sizeOf(t))
	s := newLocal(name, aLocal, t)
	symPointer[s] = 0
	symState[s] = bFrame
	symPlace[s] = int32(slot)
	pushVariable(s)
	return s
}

func declareArgument(name int, t int, place int) int { // returns the symbol, 0 without a name
	if name == 0 || name == wBlank {
		return 0
	}
	if isMoved(name, t) {
		pushOperand(t, true, bBlock, place)
		s := newVariable(name, t)
		swap()
		store()
		return s
	}
	s := newLocal(name, aLocal, t)
	symPointer[s] = 0
	symState[s] = bBlock
	symPlace[s] = int32(place)
	return s
}

const maxResults = 20

var resultSymbol [1000]int // maxNesting * maxResults: 0 for a result without a name

func readArguments(isMethod bool) { // from the ( of the receiver or of the arguments on. The body begins behind
	first := signed
	if isMethod {
		readList()
		next()
	}
	readList()
	last := signed
	if token == wOpen {
		readList()
	} else if token != wBegin {
		sType[signed] = readType()
		sName[signed] = 0
		signed++
	}
	limit(signed-last, maxResults)
	hasNames = signed > last && sName[last] != 0
	hasDefer = usesDefer()
	if hasDefer {
		frame = 40
	}
	if nesting == 1 {
		findMoved()
	}
	block := 0
	for i := first; i < signed; i++ {
		if i == last {
			resultStart = block
		}
		if i >= last && (hasNames || hasDefer) {
			pushOperand(sType[i], true, bBlock, block)
			clearPlace(top)
			top--
		}
		s := declareArgument(sName[i], sType[i], block)
		if i >= last {
			resultSymbol[nesting*maxResults+i-last] = s
		}
		block += roundUp(sizeOf(sType[i]), 8)
	}
	signed = first
}

func usesDefer() bool { // the function whose { stands here, without closures in it
	place := here
	depth := 0
	result := false
	for {
		if token == wBegin {
			depth++
		}
		if token == wEnd {
			depth--
		}
		result = result || token == wDefer
		if token == wFunc {
			next()
			if token == wOpen {
				signature()
			}
			if token == wBegin {
				skipBrackets()
			}
		} else {
			next()
		}
		if depth == 0 || result {
			goTo(place)
			return result
		}
	}
}

func resultPlace(i int) int { // in the block
	return resultStart + memberPlace(functionType, int(typeMembers[functionType])+i) - memberPlace(functionType, int(typeMembers[functionType]))
}

func resultType(i int) int {
	return int(mType[int(typeFirst[functionType])+int(typeMembers[functionType])+i])
}

func storeResult(i int) { // the last operand becomes this result
	t := resultType(i)
	convert(t)
	s := resultSymbol[nesting*maxResults+i]
	if s > 0 && int(symPointer[s]) == 1 {
		pushVariable(s)
		swap()
		store()
	} else {
		storeAt(bBlock, 0, resultPlace(i), t)
	}
}

func copyResults() { // those with a name that have memory of their own
	for i := 0; i < int(typeResults[functionType]); i++ {
		s := resultSymbol[nesting*maxResults+i]
		if s > 0 && int(symPointer[s]) == 1 {
			pushVariable(s)
			storeAt(bBlock, 0, resultPlace(i), resultType(i))
		}
	}
}

func outEnd(number int, s int) { // the end of a body, and the beginning of the function: symbol s, or the closure with this number
	putLabel(returnLabel)
	if hasDefer {
		plain("call x_run_deferred\n")
		ownBlock()
	}
	copyResults()
	plain("stack_from t7\npop t7\nreturn\n")
	if quiet > 0 {
		return
	}
	flush()
	put_byte(':')
	if s > 0 {
		outFunction(s)
	} else {
		put_byte('c')
		outDigits(number, 28)
	}
	out("\npush t7\nstack_to t7\nreserve ")
	outDigits(roundUp(frameMost, 16), 28)
	out("\nstore64 t5 t7 fffffff8\nstore64 t4 t7 fffffff0\n")
	if hasDefer {
		out("address t0 ")
		outLabel(returnLabel)
		out("call x_enter\n")
	}
	out("jump ")
	outLabel(number)
}

func functionBody(isMethod bool, t int, s int) int { // from the first ( on. Returns the number of the function
	functionType = t
	number := newLabel()
	returnLabel = newLabel()
	hasDefer = false
	frame = 16
	frameMost = 40
	firstCheck := checks
	oldStart := blockStart
	blockStart = symbols
	putLabel(number)
	readArguments(isMethod)
	statements()
	outEnd(number, s)
	writeChecks(firstCheck)
	leaveScope(blockStart)
	blockStart = oldStart
	return number
}

func functionLiteral(t int) { // here is the ( of its arguments. A closure: address of the code, then addresses of the variables
	if quiet > 0 { // only its type is wanted
		signature()
		skipBrackets()
		pushNumber(t, 0)
		return
	}
	oldType := functionType
	oldStart := resultStart
	oldReturn := returnLabel
	oldDefer := hasDefer
	oldNames := hasNames
	oldFrame := frame
	oldMost := frameMost
	oldLoops := loopStart
	oldGotos := gotoStart
	oldLiteral := noLiteral
	oldDeferAt := deferAt
	noLiteral = false
	loopStart = loops
	gotoStart = gotos
	over := newLabel()
	jump(over)
	nesting++
	limit(nesting+1, maxNesting)
	captureCount[nesting] = 0
	number := functionBody(false, t, 0)
	gotos = gotoStart
	nesting--
	functionType = oldType
	resultStart = oldStart
	returnLabel = oldReturn
	hasDefer = oldDefer
	hasNames = oldNames
	frame = oldFrame
	frameMost = oldMost
	loopStart = oldLoops
	gotoStart = oldGotos
	noLiteral = oldLiteral
	deferAt = oldDeferAt
	putLabel(over)
	count := captureCount[nesting+1]
	allocate(8 + 8*count)
	slot := newSlot(8)
	emit(iStore64, 0, 7, slot)
	for i := 0; i < count; i++ {
		s := capture[(nesting+1)*maxCaptured+i]
		if int(symDepth[s]) == nesting {
			emit(iLoad64, 0, 7, int(symPlace[s]))
		} else {
			place := captured(nesting, s)
			emit(iLoad64, 0, 7, 0-16)
			emit(iLoad64, 0, 0, 8+8*place)
		}
		emit(iLoad64, 1, 7, slot)
		emit(iStore64, 0, 1, 8+8*i)
	}
	plain("address t0 c")
	outDigits(number, 28)
	put_byte(10)
	emit(iLoad64, 1, 7, slot)
	emit(iStore64, 0, 1, 0)
	pushOperand(t, true, bFrame, slot)
}

func writeChecks(first int) {
	for i := first; i < checks; i++ {
		putLabel(checkLabel[i])
		set(0, checkKind[i])
		set(1, checkLine[i])
		plain("address t2 n")
		outDigits(int(fName[inFile]), 28)
		fileUsed[inFile] = 1
		out("\ncall x_check\n")
	}
	checks = first
}

var fileUsed [maxFiles]int32
