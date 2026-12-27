// Statements
package main

const (
	maxLoops = 200
	maxGotos = 2000
)

var loops, loopStart int // loops and switches around this place, those of the present function behind loopStart
var loopName, loopBreak, loopContinue [maxLoops]int
var gotos, gotoStart int
var gotoName, gotoLabel [maxGotos]int
var nextBody int  // label of the next case in the present switch
var labelName int // the label in front of the present statement

func enterLoop(breakLabel int, continueLabel int) { // continueLabel is 0 for a switch
	limit(loops, maxLoops)
	loopName[loops] = labelName
	loopBreak[loops] = breakLabel
	loopContinue[loops] = continueLabel
	loops++
	labelName = 0
}

func labelOf(name int) int { // for goto
	for i := gotoStart; i < gotos; i++ {
		if gotoName[i] == name {
			return gotoLabel[i]
		}
	}
	limit(gotos, maxGotos)
	gotoName[gotos] = name
	gotoLabel[gotos] = newLabel()
	gotos++
	return gotoLabel[gotos-1]
}

func leaveLoop(isContinue bool) { // break and continue
	next()
	name := 0
	if isNameToken() {
		name = takeName()
	}
	for i := loops - 1; i >= loopStart; i-- {
		if (name == 0 || loopName[i] == name) && (!isContinue || loopContinue[i] > 0) {
			if isContinue {
				jump(loopContinue[i])
			} else {
				jump(loopBreak[i])
			}
			return
		}
	}
	fail("no loop here")
}

// ------ Assignments

func settleTwo() { // v, ok = m[k] or x.(T): the value and whether there is one
	class := eClass[top]
	t := eType[top]
	if class == cMapElement {
		findElement(wMapFind)
		value()
		saveBase()
		found := newLabel()
		behind := newLabel()
		slot := newSlot(sizeOf(t))
		address := eSlot[top]
		top--
		emit(iLoad64, 0, 7, address)
		jumpIf(true, found)
		pushOperand(t, true, bFrame, slot)
		clearPlace(top)
		top--
		jump(behind)
		putLabel(found)
		pushOperand(t, true, bSaved, 0)
		eSlot[top] = address
		storeAt(bFrame, 0, slot, t)
		putLabel(behind)
		pushOperand(t, true, bFrame, slot)
		pushOperand(tUnsafe, true, bFrame, address)
		value()
		set(1, 0)
		emit(iNotEqual, 0, 1, 0)
		eType[top] = tFreeBool
		saveBase()
		return
	}
	if class != cAssertion {
		fail("only one value")
	}
	eClass[top] = cNormal
	eType[top] = tEmpty
	hold()
	copyOperand(top, top+1)
	top++
	eMark[top] = 0
	eMark[top-1] = 0
	eType[top] = t
	eClass[top] = cAssertion
	askType(false)
	value()
	saveBase()
	slot := newSlot(sizeOf(t))
	pushOperand(t, true, bFrame, slot)
	clearPlace(top)
	top--
	behind := newLabel()
	emit(iLoad64, 0, 7, eSlot[top])
	jumpIf(false, behind)
	copyOperand(top-1, top+1)
	top++
	contentOf(t)
	storeAt(bFrame, 0, slot, t)
	putLabel(behind)
	eMark[top] = 0
	eType[top] = tFreeBool
	pushOperand(t, true, bFrame, slot)
	copyOperand(top, top-2)
	top--
}

func rightSide(count int) { // so many values, each in a place that nothing changes
	expression()
	if count == 1 {
		return
	}
	if token == wComma {
		for i := 1; i <= count; i++ {
			settle()
			if eType[top] != tNil && !isNumber(top) {
				if isFree(eType[top]) {
					convert(usualType(eType[top]))
				}
				toSlot(eType[top])
			}
			if i < count {
				expect(wComma)
				expression()
			}
		}
		return
	}
	if eClass[top] == cNormal && kindOf(eType[top]) == tTuple {
		tuple := eType[top]
		start := eValue[top]
		if partsOf(tuple) != count {
			fail("wrong number of values")
		}
		top--
		for i := 0; i < count; i++ {
			pushPart(tuple, start, i)
		}
		return
	}
	if count != 2 {
		fail("wrong number of values")
	}
	settleTwo()
}

func assign(left int) { // the last operand to the operand left, which stays on the stack
	class := eClass[left]
	if class == cBlank {
		settle()
		if isFree(eType[top]) && eType[top] != tNil {
			convert(usualType(eType[top]))
		}
		if isScalar(eType[top]) {
			value()
		}
		top--
		return
	}
	t := eType[left]
	convert(t)
	if class == cMapElement {
		if !isNumber(top) {
			toSlot(t)
		}
		copyOperand(left, top+1)
		top++
		toStore()
		saveBase()
		swap()
		store()
		return
	}
	storeInto(left)
}

func leftSide() { // an operand to which a value will be assigned
	if token == wBlank {
		next()
		pushClass(cBlank, tNone, 0)
		return
	}
	expression()
	prepareLeft()
}

func prepareLeft() {
	if eClass[top] != cMapElement {
		toStore()
		saveBase()
	}
}

func assignment() { // the left side was read up to = or a comma
	count := 1
	for take(wComma) {
		leftSide()
		count++
	}
	expect(wAssign)
	first := top - count + 1
	rightSide(count)
	if count == 1 {
		assign(first)
		top--
		return
	}
	for i := 0; i < count; i++ {
		copyOperand(first+count+i, top+1)
		top++
		assign(first + i)
	}
	top -= 2 * count
}

func operation(op int, isStep bool) { // x op= value, or x++
	if eClass[top] == cBlank {
		fail("no value")
	}
	left := top
	t := eType[top]
	eMark[top] = 0
	copyOperand(top, top+1)
	top++
	if isStep {
		settle()
		pushNumber(tFreeInt, 1)
	} else {
		hold()
		expression()
	}
	operate(op)
	convert(t)
	assign(left)
	top--
}

func isDefinition() bool { // names and :=
	place := here
	for isNameToken() {
		next()
		if token == wDefine {
			goTo(place)
			return true
		}
		if token != wComma {
			break
		}
		next()
	}
	goTo(place)
	return false
}

var definedName [100]int

func definition() { // a, b := values. A name that this block has already keeps its variable
	count := 0
	for {
		definedName[count] = takeName()
		count++
		if !take(wComma) {
			break
		}
	}
	expect(wDefine)
	first := top + 1
	kept := here
	names1 := count
	for i := 0; i < names1; i++ { // closures on the right side use this list too
		pushNumber(tNone, definedName[i])
	}
	rightSide(count)
	if here == kept {
		fail("value expected")
	}
	if count == 1 {
		defineVariable(eValue[first])
		top--
		return
	}
	for i := 0; i < count; i++ {
		copyOperand(first+count+i, top+1)
		top++
		defineVariable(eValue[first+i])
	}
	top -= 2 * count
}

func defineVariable(name int) { // with the last operand as its value, which is taken from the stack
	s := int(nSymbol[name])
	if name == wBlank {
		pushClass(cBlank, tNone, 0)
		swap()
		assign(top - 1)
		top--
		return
	}
	if s > blockStart && s > hidden {
		pushVariable(s)
		swap()
		assign(top - 1)
		top--
		return
	}
	settle()
	if eType[top] == tNil || eType[top] == tNone {
		fail("no value")
	}
	if isFree(eType[top]) {
		convert(usualType(eType[top]))
	}
	t := eType[top]
	hold()
	newVariable(name, t)
	swap()
	store()
}

func simpleStatement() {
	if isDefinition() {
		definition()
		return
	}
	if token == wBlank {
		leftSide()
	} else {
		expression()
	}
	if token == wAssign || token == wComma {
		if eClass[top] != cBlank {
			prepareLeft()
		}
		assignment()
	} else if token == wIncrease || token == wDecrease {
		prepareLeft()
		op := token - wIncrease
		next()
		if op == 0 {
			operation(wAdd, true)
		} else {
			operation(wSubtract, true)
		}
	} else if token >= wAssignMultiply && token <= wAssignXor {
		prepareLeft()
		op := token - wAssignMultiply + wMultiply
		next()
		operation(op, false)
	} else {
		if eClass[top] != cNormal {
			settle()
		}
		top--
	}
}

// ------ if, for, switch

func block() { // { statements }
	oldStart := blockStart
	oldFrame := frame
	blockStart = symbols
	expect(wBegin)
	goTo(here - 1)
	statements()
	leaveScope(blockStart)
	blockStart = oldStart
	frame = oldFrame
}

func statements() { // { ... } without a scope of its own
	expect(wBegin)
	for token != wEnd {
		statement()
		if token != wEnd {
			expect(wSemicolon)
		}
	}
	next()
}

func hasSemicolon() bool { // in the head of if, for or switch
	place := here
	for token != wBegin && token != wSemicolon {
		if token == wFunc {
			next()
			signature()
			if token == wBegin {
				skipBrackets()
			}
		} else if token == wOpen || token == wIndex {
			skipBrackets()
		} else {
			next()
		}
		if token == 0 {
			fail("{ expected")
		}
	}
	result := token == wSemicolon
	goTo(place)
	return result
}

func condition() { // to t0 or the held comparison
	expression()
	settle()
	if !isTruth(eType[top]) {
		fail("no truth value")
	}
	value()
	top--
}

func head() bool { // the statement in front of ; if there is one
	noLiteral = true
	if hasSemicolon() {
		if token != wSemicolon {
			simpleStatement()
		}
		expect(wSemicolon)
		return true
	}
	return false
}

func ifStatement() {
	oldStart := blockStart
	oldFrame := frame
	oldLiteral := noLiteral
	blockStart = symbols
	next()
	head()
	condition()
	noLiteral = oldLiteral
	otherwise := newLabel()
	jumpIf(false, otherwise)
	block()
	if take(wElse) {
		behind := newLabel()
		jump(behind)
		putLabel(otherwise)
		if token == wIf {
			ifStatement()
		} else {
			block()
		}
		putLabel(behind)
	} else {
		putLabel(otherwise)
	}
	leaveScope(blockStart)
	blockStart = oldStart
	frame = oldFrame
}

func isRange() bool { // range in the head
	place := here
	for token != wBegin && token != wSemicolon && token != wRange && token != 0 {
		if token == wOpen || token == wIndex {
			skipBrackets()
		} else {
			next()
		}
	}
	result := token == wRange
	goTo(place)
	return result
}

func skipHead() { // to the { of the body
	for token != wBegin {
		if token == wOpen || token == wIndex {
			skipBrackets()
		} else {
			next()
		}
	}
}

func forStatement() {
	oldStart := blockStart
	oldFrame := frame
	oldLiteral := noLiteral
	blockStart = symbols
	next()
	noLiteral = true
	begin := newLabel()
	step := newLabel()
	end := newLabel()
	if isRange() {
		rangeStatement(begin, step, end)
	} else {
		name := labelName
		labelName = 0
		isLong := token != wBegin && head()
		putLabel(begin)
		if token != wBegin && token != wSemicolon {
			condition()
			jumpIf(false, end)
		}
		stepPlace := 0
		if isLong {
			expect(wSemicolon)
			if token != wBegin {
				stepPlace = here
			}
			skipHead()
		}
		noLiteral = false
		labelName = name
		enterLoop(end, step)
		block()
		loops--
		place := here
		putLabel(step)
		if stepPlace > 0 {
			goTo(stepPlace)
			noLiteral = true
			simpleStatement()
			goTo(place)
		}
		jump(begin)
	}
	putLabel(end)
	noLiteral = oldLiteral
	leaveScope(blockStart)
	blockStart = oldStart
	frame = oldFrame
}

func rangeVariable(isNew bool, place int, t int) { // the last operand is the next key or value
	if place == 0 {
		top--
		return
	}
	body := here
	goTo(place)
	if isNew {
		name := takeName()
		if name == wBlank {
			top--
		} else {
			s := int(nSymbol[name])
			pushVariable(s)
			swap()
			assign(top - 1)
			top--
		}
	} else {
		toSlot(eType[top])
		leftSide()
		swap()
		assign(top - 1)
		top--
	}
	goTo(body)
}

func rangeStatement(begin int, step int, end int) { // for key, value := range x
	name := labelName
	labelName = 0
	keyPlace := 0
	valuePlace := 0
	isNew := false
	if token != wRange {
		keyPlace = here
		for token != wComma && token != wDefine && token != wAssign {
			if token == wIndex || token == wOpen {
				skipBrackets()
			} else {
				next()
			}
		}
		if take(wComma) {
			valuePlace = here
			for token != wDefine && token != wAssign {
				if token == wIndex || token == wOpen {
					skipBrackets()
				} else {
					next()
				}
			}
		}
		isNew = token == wDefine
		next()
	}
	expect(wRange)
	expression()
	settle()
	if isNumber(top) {
		toPlace()
	}
	if kindOf(eType[top]) == tPointer {
		follow()
		saveBase()
	}
	t := eType[top]
	kind := kindOf(t)
	if isScalar(t) && kind != tMap {
		fail("nothing to go through")
	}
	if kind == tSlice || kind == tString || kind == tMap || kind == tArray && valuePlace > 0 && eBase[top] != bSaved {
		toSlot(t)
	} else {
		saveBase()
	}
	x := top
	eMark[x] = 0
	key := tInt
	element := tInt32
	if kind == tMap {
		key = int(typeKey[t])
		element = int(typeElement[t])
	} else if kind != tString {
		element = int(typeElement[t])
	}
	if isNew {
		body := here
		goTo(keyPlace)
		newRangeVariable(takeName(), key)
		if valuePlace > 0 {
			goTo(valuePlace)
			newRangeVariable(takeName(), element)
		}
		goTo(body)
	}
	count := newSlot(8) // the next index, and the length or the present entry or character
	other := newSlot(8)
	character := newSlot(8) // of a text, and its length
	length := newSlot(8)
	set(0, 0)
	emit(iStore64, 0, 7, count)
	if kind == tArray {
		set(0, int(typeCount[t]))
		emit(iStore64, 0, 7, other)
	} else if kind == tSlice || kind == tString {
		emit(iLoad64, 0, 7, eValue[x]+8)
		emit(iStore64, 0, 7, other)
	}
	putLabel(begin)
	if kind == tMap {
		copyOperand(x, top+1)
		top++
		eType[top] = tUnsafe
		pushOperand(tInt, true, bFrame, count)
		callRuntime(wMapNext, 2)
		value()
		emit(iStore64, 0, 7, count)
		top--
		set(1, 0)
		emit(iLess, 0, 1, 0)
		jumpIf(true, end)
		if keyPlace > 0 {
			pushEntry(x, count, wMapKey, key)
			rangeVariable(isNew, keyPlace, key)
		}
		if valuePlace > 0 {
			pushEntry(x, count, wMapValue, element)
			rangeVariable(isNew, valuePlace, element)
		}
	} else {
		emit(iLoad64, 0, 7, count)
		emit(iLoad64, 1, 7, other)
		emit(iLess, 0, 1, 0)
		jumpIf(false, end)
		if kind == tString {
			copyOperand(x, top+1)
			top++
			pushOperand(tInt, true, bFrame, count)
			callRuntime(wDecodeRune, 2)
			tuple := eType[top]
			start := eValue[top]
			top--
			pushPart(tuple, start, 0)
			storeAt(bFrame, 0, character, tInt32)
			pushPart(tuple, start, 1)
			storeAt(bFrame, 0, length, tInt)
		}
		pushOperand(tInt, true, bFrame, count)
		rangeVariable(isNew, keyPlace, tInt)
		if valuePlace > 0 {
			if kind == tString {
				pushOperand(tInt32, true, bFrame, character)
			} else {
				emit(iLoad64, 0, 7, count)
				multiplyBy(0, sizeOf(element))
				copyOperand(x, top+1)
				top++
				if kind == tSlice {
					emit(iLoad64, 1, 7, eValue[x])
					emit(iAdd, 0, 1, 0)
					eValue[top] = 0
				} else {
					base := baseIn(top, 1)
					emit(iAdd, 0, base, 0)
				}
				eBase[top] = bValue
				eType[top] = element
			}
			rangeVariable(isNew, valuePlace, element)
		}
	}
	noLiteral = false
	labelName = name
	enterLoop(end, step)
	block()
	loops--
	putLabel(step)
	emit(iLoad64, 0, 7, count)
	if kind == tString {
		emit(iLoad64, 1, 7, length)
		emit(iAdd, 0, 1, 0)
	} else {
		addTo(0, 1)
	}
	emit(iStore64, 0, 7, count)
	jump(begin)
	top = x - 1
}

func newRangeVariable(name int, t int) {
	if name == wBlank {
		return
	}
	newVariable(name, t)
	top--
}

func pushEntry(x int, count int, word int, t int) { // the key or value of an entry in a map
	copyOperand(x, top+1)
	top++
	eType[top] = tUnsafe
	pushOperand(tInt, true, bFrame, count)
	callRuntime(word, 2)
	value()
	ePlace[top] = true
	eType[top] = t
}

func isTypeSwitch() bool { // .(type) in the head
	place := here
	result := false
	for token != wBegin {
		if token == wPoint && nameBehind(1) == wOpen && nameBehind(2) == wType {
			result = true
		}
		if token == wOpen || token == wIndex {
			skipBrackets()
		} else {
			next()
		}
	}
	goTo(place)
	return result
}

func switchStatement() {
	oldStart := blockStart
	oldFrame := frame
	oldLiteral := noLiteral
	oldTop := top
	name := labelName
	labelName = 0
	blockStart = symbols
	next()
	head()
	isType := isTypeSwitch()
	variable := 0
	hasTag := token != wBegin
	if isType {
		if nameBehind(1) == wDefine {
			variable = takeName()
			next()
		}
		operandOfSwitch()
	} else if hasTag {
		expression()
		settle()
		if isFree(eType[top]) {
			convert(usualType(eType[top]))
		}
		toSlot(eType[top])
	}
	noLiteral = false
	expect(wBegin)
	end := newLabel()
	labelName = name
	enterLoop(end, 0)
	defaultLabel := 0
	body := newLabel()
	for !take(wEnd) {
		nextTest := newLabel()
		oldInner := blockStart
		blockStart = symbols
		caseFrame := frame
		if take(wDefault) {
			defaultLabel = body
			if variable > 0 {
				copyOperand(top, top+1)
				top++
				defineLater(variable, body, nextTest)
			} else {
				jump(nextTest)
				putLabel(body)
			}
		} else {
			expect(wCase)
			if isType {
				typeCases(variable, body, nextTest)
			} else {
				valueCases(hasTag, body)
				jump(nextTest)
				putLabel(body)
			}
		}
		expect(wColon)
		body = newLabel()
		for token != wCase && token != wDefault && token != wEnd {
			nextBody = body
			statement()
			if token != wEnd {
				expect(wSemicolon)
			}
		}
		jump(end)
		putLabel(nextTest)
		leaveScope(blockStart)
		blockStart = oldInner
		frame = caseFrame
	}
	if defaultLabel > 0 {
		jump(defaultLabel)
	}
	putLabel(end)
	loops--
	top = oldTop
	noLiteral = oldLiteral
	leaveScope(blockStart)
	blockStart = oldStart
	frame = oldFrame
}

func operandOfSwitch() { // x.(type)
	unaryUpToType()
	if !isInterface(eType[top]) {
		fail("interface expected")
	}
	toSlot(eType[top])
}

func unaryUpToType() { // like operand, but it ends in front of .(type)
	primary()
	for token != wPoint || nameBehind(1) != wOpen || nameBehind(2) != wType {
		if take(wPoint) {
			selector()
		} else if take(wIndex) {
			index()
		} else if take(wOpen) {
			call()
		} else {
			fail(".(type) expected")
		}
	}
	settle()
	for i := 0; i < 4; i++ {
		next()
	}
}

func defineLater(variable int, body int, nextTest int) { // the last operand becomes the variable of this case
	jump(nextTest)
	putLabel(body)
	defineVariable(variable)
}

func valueCases(hasTag bool, body int) {
	for {
		if hasTag {
			copyOperand(top, top+1)
			top++
		}
		expression()
		if hasTag {
			operate(wEqual)
		}
		settle()
		value()
		top--
		jumpIf(true, body)
		if !take(wComma) {
			return
		}
	}
}

func typeCases(variable int, body int, nextTest int) {
	count := 0
	wanted := 0
	for {
		count++
		copyOperand(top, top+1)
		top++
		if token == wNil {
			next()
			eType[top] = tUnsafe
			value()
			top--
			set(1, 0)
			emit(iEqual, 0, 1, 0)
			wanted = 0
		} else {
			wanted = readType()
			eType[top] = wanted
			eClass[top] = cAssertion
			askType(false)
			value()
			top--
		}
		jumpIf(true, body)
		if !take(wComma) {
			break
		}
	}
	jump(nextTest)
	putLabel(body)
	if variable == 0 {
		return
	}
	copyOperand(top, top+1)
	top++
	if count == 1 && wanted > 0 {
		contentOf(wanted)
	}
	defineVariable(variable)
}

// ------ The others

func returnStatement() {
	next()
	count := int(typeResults[functionType])
	if token != wSemicolon && token != wEnd {
		first := top + 1
		rightSide(count)
		if count == 1 {
			storeResult(0)
		} else {
			for i := 0; i < count; i++ {
				copyOperand(first+i, top+1)
				top++
				storeResult(i)
			}
			top = first - 1
		}
	} else if count > 0 && !hasNames {
		fail("values expected")
	}
	jump(returnLabel)
}

func deferStatement() {
	next()
	place := here
	last := 0
	for token != wSemicolon && token != wEnd { // the last parenthesis on this level
		if token == wOpen {
			last = here
		}
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
	}
	goTo(place)
	deferAt = last
	expression()
	deferAt = 0
	top--
}

func statement() {
	oldFrame := frame
	oldSymbols := symbols
	oldTop := top
	oldLarges := larges
	if isNameToken() && nameBehind(1) == wColon {
		labelName = takeName()
		next()
		putLabel(labelOf(labelName))
		if token != wEnd && token != wSemicolon {
			statement()
		}
		labelName = 0
		return
	}
	if token != wFor && token != wSwitch {
		labelName = 0
	}
	if token == wSemicolon {
		return
	}
	if token == wIf {
		ifStatement()
	} else if token == wFor {
		forStatement()
	} else if token == wSwitch {
		switchStatement()
	} else if token == wBegin {
		block()
	} else if token == wReturn {
		returnStatement()
	} else if token == wBreak {
		leaveLoop(false)
	} else if token == wContinue {
		leaveLoop(true)
	} else if token == wFallthrough {
		next()
		jump(nextBody)
	} else if token == wGoto {
		next()
		jump(labelOf(takeName()))
	} else if token == wVar {
		next()
		localVariables()
	} else if token == wConst {
		next()
		constants(true)
	} else if token == wType {
		next()
		typeDeclarations(true)
	} else if token == wDefer {
		deferStatement()
	} else if token == wGo || token == wSelect {
		fail("goroutines are not known")
	} else {
		simpleStatement()
	}
	if symbols == oldSymbols {
		frame = oldFrame
	}
	larges = oldLarges
	if top != oldTop {
		fail("operands are left")
	}
}

func localVariables() { // behind var
	if take(wOpen) {
		for !take(wClose) {
			localVariable()
			if token != wClose {
				expect(wSemicolon)
			}
		}
		return
	}
	localVariable()
}

func localVariable() {
	count := 0
	first := top + 1
	for {
		pushNumber(tNone, takeName())
		count++
		if !take(wComma) {
			break
		}
	}
	t := 0
	if token != wAssign {
		t = readType()
	}
	if !take(wAssign) {
		for i := 0; i < count; i++ {
			newVariable(eValue[first+i], t)
			clearPlace(top)
			top--
		}
		top = first - 1
		return
	}
	rightSide(count)
	for i := 0; i < count; i++ {
		if count > 1 {
			copyOperand(first+count+i, top+1)
			top++
		}
		if t == 0 {
			defineVariable(eValue[first+i])
			continue
		}
		convert(t)
		hold()
		newVariable(eValue[first+i], t)
		swap()
		store()
	}
	top = first - 1
}
