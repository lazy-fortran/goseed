// Expressions: names, selectors, elements, literals
package main

var textUsed, functionSlot [maxNames]int32 // functionSlot: place of a function value in the global variables, by symbol
var noLiteral bool                         // in front of a block { does not begin a literal

// ------ Names

func pushVariable(s int) {
	t := int(symType[s])
	if int(symClass[s]) == aVariable {
		useVariable(s)
		pushOperand(int(symType[s]), true, bGlobal, int(symPlace[s]))
		return
	}
	if int(symDepth[s]) < nesting { // of a function around this one
		number := captured(nesting, s)
		emit(iLoad64, 0, 7, 0-16)
		emit(iLoad64, 0, 0, 8+8*number)
		pushOperand(t, true, bValue, 0)
		return
	}
	if int(symPointer[s]) == 1 {
		pushOperand(t, true, bSaved, 0)
		eSlot[top] = int(symPlace[s])
		return
	}
	pushOperand(t, true, int(symState[s]), int(symPlace[s])) // bFrame or bBlock
}

func pushSymbol(s int) {
	class := int(symClass[s])
	if class == aType {
		pushClass(cType, int(symType[s]), 0)
	} else if class == aPackage {
		pushClass(cPackage, tNone, int(symValue[s]))
	} else if class == aBuiltin {
		pushClass(cBuiltin, tNone, int(symName[s]))
	} else if class == aFunction {
		pushClass(cFunction, methodType(s), s)
	} else if class == aConstant {
		evaluateConstant(s)
		pushNumber(int(symType[s]), symValue[s])
		eLarge[top] = int(symLarge[s])
		eObject[top] = int(symPlace[s])
	} else if class == aNil {
		pushNumber(tNil, 0)
	} else {
		pushVariable(s)
	}
}

func functionValue() { // the address of a place that holds the address of the function
	s := eObject[top]
	t := eType[top]
	useFunction(s)
	if int(functionSlot[s]) == 0 {
		functionSlot[s] = int32(newGlobal(8, 8))
	}
	top--
	pushOperand(t, false, bGlobal, int(functionSlot[s]))
}

func methodValue() { // x.Method without a call: a closure with the receiver
	method := eObject[top]
	class := eClass[top]
	t := eType[top]
	eClass[top] = cNormal
	receiver := eSlotType[top]
	eType[top] = receiver
	hold()
	allocate(8 + sizeOf(receiver))
	slot := newSlot(8)
	emit(iStore64, 0, 7, slot)
	storeAt(bSaved, slot, 8, receiver)
	emit(iLoad64, 1, 7, slot)
	outBoundAddress(class, method, receiver)
	emit(iStore64, 0, 1, 0)
	emit(iCopy, 0, 1, 0)
	pushValue(t)
}

var eSlotType [maxOperands]int // of a method: the type of its receiver

// ------ Selectors

func fieldPlace(m int) { // the field m of the last operand, a struct or a pointer to it
	if kindOf(eType[top]) == tPointer {
		follow()
	}
	sizeOf(eType[top])
	if !ePlace[top] {
		toPlace()
	}
	eValue[top] += int(mPlace[m])
	eType[top] = int(mType[m])
}

func selectMember(name int) { // operand.name
	settle()
	inside := scopeOf(name)
	if !findMember(eType[top], name, inside) {
		addTypeName(eType[top])
		addCharacter('.')
		addName(name)
		failAt("unknown field or method", newName(kName))
	}
	member := foundMember
	method := foundMethod
	count := pathLength
	owner := foundOwner
	steps := top + 2 // the path would be lost in a further search
	limit(steps+count, maxOperands)
	for i := 0; i < count; i++ {
		eObject[steps+i] = path[i]
	}
	for i := 0; i < count; i++ {
		step := eObject[top+2+i]
		fieldPlace(step)
	}
	if member > 0 && !isInterface(owner) {
		fieldPlace(member)
		return
	}
	if member > 0 {
		eSlotType[top] = eType[top]
		eType[top] = int(mType[member])
		eClass[top] = cInterfaceMethod
		eObject[top] = member
		return
	}
	if isPointerMethod(method) {
		if kindOf(eType[top]) != tPointer {
			if eBase[top] == bFrame && token != wOpen {
				fail("method of a variable that moves, take its address first")
			}
			addressOf()
		}
	} else if kindOf(eType[top]) == tPointer {
		follow()
	}
	eSlotType[top] = eType[top]
	eType[top] = methodType(method)
	eClass[top] = cMethod
	eObject[top] = method
}

func methodExpression(t int, name int) { // T.Method: a function with the receiver as its first argument
	if !findMember(t, name, scopeOf(name)) || foundMember > 0 && !isInterface(foundOwner) {
		fail("method of a type")
	}
	m := foundMethod
	isDirectly := m > 0 && pathLength == 0
	method := 0
	if m > 0 {
		isDirectly = isDirectly && isPointerMethod(m) == (kindOf(t) == tPointer)
		method = methodType(m)
	} else {
		method = int(mType[foundMember])
	}
	first := signed
	limit(signed+int(typeMembers[method])+2, maxPlaces)
	sType[signed] = t
	signed++
	count := int(typeMembers[method]) + int(typeResults[method])
	for i := 0; i < count; i++ {
		sType[signed] = int(mType[int(typeFirst[method])+i])
		signed++
	}
	f := startType(tFunction, 0)
	typeMembers[f] = int32(int(typeMembers[method]) + 1)
	typeResults[f] = typeResults[method]
	typeCount[f] = typeCount[method]
	for i := first; i < signed; i++ {
		addMember(0, sType[i])
	}
	signed = first
	f = finishType()
	top--
	if isDirectly {
		pushClass(cFunction, f, m)
		return
	}
	if m > 0 {
		useFunction(m)
	}
	allocate(8)
	emit(iCopy, 1, 0, 0)
	outBoundAddress(cType, name, t)
	emit(iStore64, 0, 1, 0)
	emit(iCopy, 0, 1, 0)
	pushValue(f)
}

func selector() { // behind the point
	if token == wOpen { // .(T)
		next()
		settle()
		if !isInterface(eType[top]) {
			fail("interface expected")
		}
		if token == wType {
			fail("type switch expected")
		}
		eType[top] = readType()
		eClass[top] = cAssertion
		expect(wClose)
		return
	}
	name := takeName()
	if eClass[top] == cPackage {
		if eObject[top] == unsafePackage {
			top--
			if name == wPointer {
				pushClass(cType, tUnsafe, 0)
			} else {
				pushClass(cBuiltin, tNone, name)
			}
			return
		}
		s := symbolIn(eObject[top], name)
		top--
		pushSymbol(s)
		return
	}
	if eClass[top] == cType {
		methodExpression(eType[top], name)
		return
	}
	selectMember(name)
}

// ------ Elements

func multiplyBy(r int, n int) { // changes t2
	if n == 1 {
		return
	}
	if powerOf(n) >= 0 {
		withNumber(iLeft, r, powerOf(n))
	} else {
		withNumber(iMultiply, r, n)
	}
}

func indexValue() { // the index in t0
	settle()
	if isNumber(top) {
		if isFree(eType[top]) {
			convertNumber(tInt)
		}
	} else if !isInteger(eType[top]) {
		fail("whole number as index expected")
	}
	value()
}

func arrayElement(t int) { // the array and its index are the last operands
	size := sizeOf(int(typeElement[t]))
	count := int(typeCount[t])
	if isNumber(top) {
		indexNumber := eValue[top]
		convertNumber(tInt)
		if indexNumber < 0 || indexNumber >= count {
			fail("index outside of the array")
		}
		top--
		eValue[top] += size * indexNumber
		eType[top] = int(typeElement[t])
		return
	}
	indexValue()
	set(1, count)
	jumpOutside(0, 1)
	multiplyBy(0, size)
	top--
	base := baseIn(top, 1)
	emit(iAdd, 0, base, 0)
	eBase[top] = bValue
	eType[top] = int(typeElement[t])
}

func index() { // behind [
	if eClass[top] == cType {
		fail("a type has no elements")
	}
	settle()
	if kindOf(eType[top]) == tPointer {
		follow()
	}
	t := eType[top]
	kind := kindOf(t)
	if kind == tMap {
		mapElement(t)
		return
	}
	isConstant := isNumber(top)
	if isConstant || !ePlace[top] {
		toPlace()
	}
	saveBase()
	if token != wColon {
		old := noLiteral
		noLiteral = false
		expression()
		noLiteral = old
	} else {
		pushNumber(tInt, 0)
	}
	if token == wColon {
		section(t)
		return
	}
	expect(wIndexEnd)
	settle()
	if kind == tArray {
		arrayElement(t)
		return
	}
	if kind != tSlice && !isText(t) {
		fail("no elements")
	}
	element := tUint8
	if kind == tSlice {
		element = int(typeElement[t])
	}
	indexValue()
	top--
	base := baseIn(top, 3)
	emit(iLoad64, 1, base, eValue[top]+8)
	jumpOutside(0, 1)
	multiplyBy(0, sizeOf(element))
	emit(iLoad64, 1, base, eValue[top])
	emit(iAdd, 0, 1, 0)
	top--
	pushOperand(element, true, bValue, 0)
}

func bound(slot int) { // the last operand is a bound of a section
	indexValue()
	emit(iStore64, 0, 7, slot)
	top--
}

func section(t int) { // [low:high:most], the low bound was read. The frame gets address, length, capacity, low, high, most, size
	kind := kindOf(t)
	slot := newSlot(56)
	low := isNumber(top) && eValue[top] == 0
	if low {
		top--
		set(0, 0)
		emit(iStore64, 0, 7, slot+24)
	} else {
		bound(slot + 24)
	}
	result := t
	size := 1
	if kind == tArray {
		result = sliceOf(int(typeElement[t]))
		addressIn(top, 0)
		emit(iStore64, 0, 7, slot)
		set(0, int(typeCount[t]))
		emit(iStore64, 0, 7, slot+8)
		emit(iStore64, 0, 7, slot+16)
	} else {
		if kind != tSlice && !isText(t) {
			fail("no elements")
		}
		base := baseIn(top, 3)
		emit(iLoad64, 0, base, eValue[top])
		emit(iStore64, 0, 7, slot)
		emit(iLoad64, 0, base, eValue[top]+8)
		emit(iStore64, 0, 7, slot+8)
		if kind == tSlice {
			emit(iLoad64, 0, base, eValue[top]+16)
		}
		emit(iStore64, 0, 7, slot+16)
	}
	if kind == tArray || kind == tSlice {
		size = sizeOf(int(typeElement[t]))
	}
	top--
	expect(wColon)
	old := noLiteral
	noLiteral = false
	if token != wIndexEnd && token != wColon {
		expression()
		bound(slot + 32)
	} else {
		emit(iLoad64, 0, 7, slot+8)
		emit(iStore64, 0, 7, slot+32)
	}
	if take(wColon) {
		expression()
		bound(slot + 40)
	} else {
		emit(iLoad64, 0, 7, slot+16)
		emit(iStore64, 0, 7, slot+40)
	}
	noLiteral = old
	expect(wIndexEnd)
	set(0, size)
	emit(iStore64, 0, 7, slot+48)
	emit(iCopy, 3, 7, 0)
	addTo(3, slot)
	plain("call x_section\n")
	label := newCheck(sliceCheck)
	if quiet == 0 {
		flush()
		out("jump_is t0 0 ")
		outLabel(label)
	}
	pushOperand(usualType(result), true, bFrame, slot)
}

// ------ Maps

func mapElement(t int) { // behind map[
	value()
	slot := newSlot(16)
	emit(iStore64, 0, 7, slot)
	old := noLiteral
	noLiteral = false
	expression()
	noLiteral = old
	expect(wIndexEnd)
	convert(int(typeKey[t]))
	toSlot(int(typeKey[t]))
	addressIn(top, 0)
	emit(iStore64, 0, 7, slot+8)
	top -= 2
	pushOperand(int(typeElement[t]), true, bSaved, 0)
	eClass[top] = cMapElement
	eSlot[top] = slot
	eObject[top] = t
}

func pushAddressAt(slot int) { // that stands in the frame
	pushOperand(tUnsafe, true, bFrame, slot)
}

func findElement(word int) { // the last operand becomes the address of the element, 0 if there is none
	slot := eSlot[top]
	top--
	pushAddressAt(slot)
	pushAddressAt(slot + 8)
	callRuntime(word, 2)
}

func readMapElement() { // without the element its type has the value 0
	t := eType[top]
	findElement(wMapFind)
	value()
	top--
	found := newLabel()
	jumpIf(true, found)
	slot := newSlot(sizeOf(t))
	pushOperand(t, true, bFrame, slot)
	clearPlace(top)
	addressIn(top, 0)
	top--
	putLabel(found)
	pushOperand(t, true, bValue, 0)
	if isScalar(t) {
		value()
	}
}

func toStore() { // the last operand will be assigned to: the element of a map is made
	if eClass[top] == cMapElement {
		t := eType[top]
		map1 := eObject[top]
		typeUsed[map1] = 1
		findElement(wMapPlace)
		value()
		eType[top] = t
		ePlace[top] = true
	}
	settle()
	if !ePlace[top] {
		fail("no variable")
	}
}

// ------ Assertions x.(T)

func askType(needs bool) { // the interface and the wanted type to the runtime. The result is a truth value or, if needed, the interface
	t := eType[top]
	eClass[top] = cNormal
	eType[top] = tEmpty
	hold()
	pushTypeAddress(t)
	if isInterface(t) {
		if needs {
			callRuntime(wNeedMethods, 2)
		} else {
			callRuntime(wImplements, 2)
		}
	} else if needs {
		callRuntime(wNeedType, 2)
	} else {
		callRuntime(wIsType, 2)
	}
}

func contentOf(t int) { // the value of type t in the interface that is the last operand
	if isInterface(t) {
		eType[top] = t
		return
	}
	eValue[top] += 8
	if isDirect(t) {
		eType[top] = t
		return
	}
	eType[top] = tUnsafe
	value()
	ePlace[top] = true
	eType[top] = t
}

func checkAssertion() {
	t := eType[top]
	askType(true)
	contentOf(t)
}

// ------ Literals

func skipElement() { // to the comma or the end behind it. True if it has a key
	for token != wComma && token != wEnd {
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
	}
}

func hasKey() bool {
	place := here
	result := false
	for token != wComma && token != wEnd && !result {
		result = token == wColon
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
	}
	goTo(place)
	return result
}

func countElements() int { // behind {. The length that an array needs
	place := here
	count := 0
	at := 0
	for token != wEnd {
		if hasKey() {
			at = constantInt()
		}
		skipElement()
		at++
		if at > count {
			count = at
		}
		take(wComma)
	}
	goTo(place)
	return count
}

func fillElement(t int, base int, slot int, distance int) { // the next value to this place, which holds 0
	if token == wBegin {
		if kindOf(t) == tPointer { // &T is left out
			newLiteral(int(typeElement[t]))
			storeAt(base, slot, distance, t)
			return
		}
		fillLiteral(t, base, slot, distance)
		return
	}
	oldLarges := larges
	expression()
	convert(t)
	storeAt(base, slot, distance, t)
	larges = oldLarges
}

func fillStruct(t int, base int, slot int, distance int) {
	sizeOf(t)
	m := int(typeFirst[t])
	for !take(wEnd) {
		if nameBehind(1) == wColon {
			name := takeName()
			next()
			inside := scopeOf(name)
			m = int(typeFirst[t])
			last := m + int(typeMembers[t])
			for m < last && (int(mName[m]) != name || int(mScope[m]) != inside) {
				m++
			}
			if m == last {
				failAt("unknown field", name)
			}
		}
		fillElement(int(mType[m]), base, slot, distance+int(mPlace[m]))
		m++
		if token != wEnd {
			expect(wComma)
		}
	}
}

func fillArray(t int, base int, slot int, distance int) {
	element := int(typeElement[t])
	size := sizeOf(element)
	at := 0
	for !take(wEnd) {
		if hasKey() {
			at = constantInt()
			expect(wColon)
		}
		oldFrame := frame
		fillElement(element, base, slot, distance+at*size)
		frame = oldFrame
		at++
		if token != wEnd {
			expect(wComma)
		}
	}
}

func fillMap(t int, base int, slot int, distance int) {
	typeUsed[t] = 1
	element := int(typeElement[t])
	pushTypeAddress(t)
	callRuntime(wNewMap, 1)
	storeAt(base, slot, distance, tUnsafe)
	for !take(wEnd) {
		oldFrame := frame
		block := newSlot(16)
		pushOperand(tUnsafe, true, base, distance)
		eSlot[top] = slot
		storeAt(bFrame, 0, block, tUnsafe)
		keySlot := newSlot(sizeOf(int(typeKey[t])))
		pushOperand(int(typeKey[t]), true, bFrame, keySlot)
		clearPlace(top)
		top--
		fillElement(int(typeKey[t]), bFrame, 0, keySlot)
		expect(wColon)
		pushOperand(tUnsafe, false, bFrame, keySlot)
		storeAt(bFrame, 0, block+8, tUnsafe)
		valueSlot := newSlot(sizeOf(element))
		pushOperand(element, true, bFrame, valueSlot)
		clearPlace(top)
		top--
		fillElement(element, bFrame, 0, valueSlot)
		pushOperand(element, true, bSaved, 0)
		eSlot[top] = block
		eClass[top] = cMapElement
		eObject[top] = t
		toStore()
		saveBase()
		pushOperand(element, true, bFrame, valueSlot)
		store()
		frame = oldFrame
		if token != wEnd {
			expect(wComma)
		}
	}
}

func fillLiteral(t int, base int, slot int, distance int) { // from { on
	old := noLiteral
	noLiteral = false
	kind := kindOf(t)
	expect(wBegin)
	if kind == tStruct {
		fillStruct(t, base, slot, distance)
	} else if kind == tArray {
		fillArray(t, base, slot, distance)
	} else if kind == tMap {
		fillMap(t, base, slot, distance)
	} else if kind == tSlice {
		count := countElements()
		array := arrayOf(int(typeElement[t]), count)
		allocate(sizeOf(array))
		block := newSlot(8)
		emit(iStore64, 0, 7, block)
		pushOperand(tUnsafe, true, bFrame, block)
		storeAt(base, slot, distance, tUnsafe)
		pushNumber(tInt, count)
		storeAt(base, slot, distance+8, tInt)
		pushNumber(tInt, count)
		storeAt(base, slot, distance+16, tInt)
		fillArray(array, bSaved, block, 0)
	} else {
		fail("no literal of this type")
	}
	noLiteral = old
}

func newLiteral(t int) { // &T{ }: a pointer
	allocate(sizeOf(t))
	slot := newSlot(8)
	emit(iStore64, 0, 7, slot)
	fillLiteral(t, bSaved, slot, 0)
	pushOperand(pointerTo(t), true, bFrame, slot)
}

func literal(t int) { // from { on
	slot := newSlot(sizeOf(t))
	pushOperand(t, true, bFrame, slot)
	clearPlace(top)
	fillLiteral(t, bFrame, 0, slot)
}

func openArray() bool { // [...]T{
	if token != wIndex || nameBehind(1) != wMore {
		return false
	}
	next()
	next()
	expect(wIndexEnd)
	element := readType()
	next()
	count := countElements()
	goTo(here - 1)
	pushClass(cType, arrayOf(element, count), 0)
	return true
}

// ------ Operands

func primary() {
	kind := int(nKind[token])
	if kind == kNumber {
		if isRealToken(token) {
			pushNumber(tFreeReal, 0)
		} else {
			pushNumber(tFreeInt, 0)
		}
		eLarge[top] = numberOfToken(token)
		small(top)
		next()
	} else if kind == kCharacter {
		n := 0
		for i := 0; i < int(nLength[token]); i++ {
			n = n*10 + int(characters[int(nPlace[token])+i]) - '0'
		}
		pushNumber(tFreeRune, n)
		next()
	} else if kind == kText {
		pushNumber(tFreeText, 0)
		eObject[top] = token
		next()
	} else if token == wOpen {
		next()
		old := noLiteral
		noLiteral = false
		expression()
		noLiteral = old
		expect(wClose)
	} else if token == wFunc {
		place := here
		next()
		t := signature()
		if token == wBegin {
			goTo(place + 1)
			functionLiteral(t)
		} else {
			pushClass(cType, t, 0)
		}
	} else if isNameToken() {
		pushSymbol(lookup(takeName()))
	} else if !openArray() {
		if token != wIndex && token != wStruct && token != wMap && token != wChan && token != wInterface && token != wArrow {
			fail("expression expected")
		}
		pushClass(cType, readType(), 0)
	}
}

func isLiteralHere() bool {
	if token != wBegin || eClass[top] != cType {
		return false
	}
	return !noLiteral || int(typeName[eType[top]]) == 0
}

func operand() {
	primary()
	for {
		if isLiteralHere() {
			t := eType[top]
			top--
			literal(t)
		} else if token == wPoint {
			next()
			selector()
		} else if token == wIndex {
			next()
			index()
		} else if token == wOpen {
			next()
			call()
		} else {
			return
		}
	}
}

func unary() {
	op := token
	if op == wAdd || op == wSubtract || op == wXor {
		next()
		unary()
		negate(op)
	} else if op == wNot {
		next()
		unary()
		not()
	} else if op == wMultiply {
		next()
		unary()
		if eClass[top] == cType {
			eType[top] = pointerTo(eType[top])
		} else {
			follow()
		}
	} else if op == wAnd {
		next()
		reference()
	} else if op == wArrow {
		fail("channels are not known")
	} else {
		operand()
	}
}

func reference() { // behind &
	for token == wOpen && int(nKind[nameBehind(1)]) == kName && isLiteralBehind() {
		next()
		reference()
		expect(wClose)
		return
	}
	if isLiteralBehind() {
		if !openArray() {
			pushClass(cType, readType(), 0)
		}
		t := eType[top]
		top--
		newLiteral(t)
		return
	}
	operand()
	settle()
	if !ePlace[top] {
		fail("no variable")
	}
	addressOf()
}

func isLiteralBehind() bool { // T{ stands here, and not an operand that only begins like that
	if token == wIndex || token == wMap || token == wStruct {
		return true
	}
	at := here
	if token == wOpen {
		at++
	} else if noLiteral {
		return false
	}
	name := int(tName[at])
	behind := int(tName[at+1])
	if int(nKind[name]) != kName || behind != wBegin && behind != wPoint {
		return false
	}
	s := lookup(name)
	if behind == wPoint {
		if int(symClass[s]) != aPackage || int(tName[at+3]) != wBegin {
			return false
		}
		s = symbolIn(int(symValue[s]), int(tName[at+2]))
	}
	return int(symClass[s]) == aType
}
