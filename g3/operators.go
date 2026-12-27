// Operators
package main

func largeOfOperand(i int) int {
	if eLarge[i] > 0 {
		return eLarge[i]
	}
	return largeOf(eValue[i])
}

func compares(op int, order int) bool { // order < 0, 0 or > 0
	if op == wEqual {
		return order == 0
	}
	if op == wNotEqual {
		return order != 0
	}
	if op == wLess {
		return order < 0
	}
	if op == wLessEqual {
		return order <= 0
	}
	if op == wGreater {
		return order > 0
	}
	return order >= 0
}

func compareNames(a int, b int) int { // the characters of two constant texts
	for i := 0; i < int(nLength[a]) && i < int(nLength[b]); i++ {
		d := int(characters[int(nPlace[a])+i]) - int(characters[int(nPlace[b])+i])
		if d != 0 {
			return d
		}
	}
	return int(nLength[a]) - int(nLength[b])
}

func isComparisonWord(op int) bool {
	return op >= wEqual && op <= wGreaterEqual
}

func operateTexts(op int) { // two constants
	a := eObject[top-1]
	b := eObject[top]
	t := eType[top-1]
	if t == tFreeText {
		t = eType[top]
	}
	top -= 2
	if isComparisonWord(op) {
		pushNumber(tFreeBool, oneIf(compares(op, compareNames(a, b))))
		return
	}
	if op != wAdd {
		failAt("operator for texts", op)
	}
	addName(a)
	addName(b)
	pushNumber(t, 0)
	eObject[top] = newName(kText)
}

func operateNumbers(op int, t int) { // two constants
	a := largeOfOperand(top - 1)
	b := largeOfOperand(top)
	top -= 2
	if isComparisonWord(op) {
		pushNumber(tFreeBool, oneIf(compares(op, compareLarge(a, b))))
		return
	}
	pushNumber(t, 0)
	if (op == wDivide || op == wRemainder) && isZeroLarge(b) {
		fail("division by zero")
	}
	c := 0
	if op == wAdd {
		c = addLarge(a, b)
	} else if op == wSubtract {
		c = addLarge(a, negative(b))
	} else if op == wMultiply {
		c = multiplyLarge(a, b)
	} else if op == wDivide {
		c = divideLarge(a, b)
		if isInteger(t) {
			c = truncated(c)
		}
	} else if op == wRemainder {
		c = addLarge(a, negative(multiplyLarge(b, truncated(divideLarge(a, b)))))
	} else {
		c = combineBits(op, a, b)
	}
	eLarge[top] = c
	small(top)
	if !isFree(t) && !fitsType(top, t) {
		fail("constant does not fit into its type")
	}
	if isReal(t) && !isFree(t) && eLarge[top] > 0 {
		eLarge[top] = rounded(eLarge[top], 53)
	}
}

func shiftNumber(op int, t int) { // a constant by a constant
	count := eValue[top]
	a := largeOfOperand(top - 1)
	if count < 0 || count > 10000 || !isWhole(a) {
		fail("wrong shift")
	}
	top--
	c := copyLarge(a)
	if !isZeroLarge(a) {
		if op == wLeft {
			lExponent[c] += count
		} else {
			lExponent[c] -= count
			d := truncated(c)
			if lSign[a] < 0 && compareLarge(c, d) != 0 {
				d = addLarge(d, largeOf(0-1))
			}
			c = d
		}
	}
	eLarge[top] = c
	eValue[top] = 0
	if isReal(t) {
		t = tFreeInt
	}
	eType[top] = t
	small(top)
	if !isFree(t) && !fitsType(top, t) {
		fail("constant does not fit into its type")
	}
}

func swap() { // the last two operands
	copyOperand(top, top+1)
	copyOperand(top-1, top)
	copyOperand(top+1, top-1)
}

func bothInRegisters() { // the last two operands, whole numbers or addresses, in t0 and t1
	base := eBase[top]
	isSimple := (base == bNumber || base == bFrame || base == bGlobal || base == bBlock) && kindOf(eType[top]) != tFloat32
	if isSimple {
		fetch(top-1, 0)
		fetch(top, 1)
	} else {
		value()
		emit(iCopy, 1, 0, 0)
		fetch(top-1, 0)
	}
	top -= 2
}

func operateShift(op int) { // Go: a shift by 64 or more gives 0 or the sign
	t := eType[top-1]
	if isNumber(top) {
		convertNumber(tUint)
	} else if !isInteger(eType[top]) {
		fail("shift by a whole number")
	}
	if isNumber(top) && isNumber(top-1) {
		shiftNumber(op, t)
		return
	}
	if isNumber(top - 1) {
		if isReal(t) {
			t = tFreeInt
			eType[top-1] = t
		}
	} else if !isInteger(t) {
		fail("whole number expected")
	}
	bits := 8 * sizeOf(usualType(t))
	count := eValue[top]
	isKnown := isNumber(top) && eLarge[top] == 0 && count < 64
	bothInRegisters()
	if op == wLeft {
		if isKnown {
			emit(iLeft, 0, 1, 0)
		} else {
			plain("call x_shift_left\n")
		}
		if bits < 64 || t == tFreeInt {
			cutTo(0, t)
		}
	} else if isUnsigned(t) {
		if isKnown {
			emit(iRight, 0, 1, 0)
		} else {
			plain("call x_shift_right\n")
		}
	} else if isKnown {
		emit(iRightSigned, 0, 1, 0)
	} else {
		plain("call x_shift_right_signed\n")
	}
	pushValue(t)
}

func operateReal(op int, t int) {
	word := wRealAdd
	if op == wSubtract {
		word = wRealSubtract
	} else if op == wMultiply {
		word = wRealMultiply
	} else if op == wDivide {
		word = wRealDivide
	} else if op == wLess || op == wGreater {
		word = wRealLess
	} else if op == wLessEqual || op == wGreaterEqual {
		word = wRealLessEqual
	} else if op == wEqual || op == wNotEqual {
		word = wRealEqual
	} else if op != wAdd {
		failAt("operator for real numbers", op)
	}
	if op == wGreater || op == wGreaterEqual { // the operands change their places
		swap()
	}
	callRuntime(word, 2)
	if isComparisonWord(op) {
		value()
		if op == wNotEqual {
			set(1, 0)
			emit(iEqual, 0, 1, 0)
		}
		eType[top] = tFreeBool
		return
	}
	if kindOf(t) == tFloat32 {
		value()
		callNumber(wRealRound)
	}
	eType[top] = t
}

func powerOf(n int) int { // the exponent if n is a power of 2, otherwise -1
	i := 0
	for i < 62 && 1<<i != n {
		i++
	}
	if i == 62 {
		return 0 - 1
	}
	return i
}

func divide(op int, t int) { // whole numbers
	isKnown := isNumber(top) && eLarge[top] == 0 && eValue[top] != 0 && eValue[top] != 0-1
	if isKnown && isUnsigned(t) && powerOf(eValue[top]) >= 0 {
		n := eValue[top]
		top--
		value()
		if op == wDivide {
			withNumber(iRight, 0, powerOf(n))
		} else {
			withNumber(iAnd, 0, n-1)
		}
		eType[top] = t
		return
	}
	if isUnsigned(t) && sizeOf(t) == 8 {
		if !isNumber(top) {
			checkDivisor()
		}
		if op == wDivide {
			callRuntime(wDivideUnsigned, 2)
		} else {
			callRuntime(wRemainderUnsigned, 2)
		}
		eType[top] = t
		return
	}
	bothInRegisters()
	if isKnown {
		emit(op-wMultiply+iMultiply, 0, 1, 0)
	} else {
		label := newCheck(divideCheck)
		if quiet == 0 {
			flush()
			out("jump_is t1 0 ")
			outLabel(label)
		}
		if op == wDivide {
			plain("call x_divide\n")
		} else {
			plain("call x_remainder\n")
		}
	}
	cutTo(0, t)
	pushValue(t)
}

func checkDivisor() { // the last operand is not 0. It stays
	value()
	label := newCheck(divideCheck)
	if quiet == 0 {
		flush()
		out("jump_is t0 0 ")
		outLabel(label)
	}
	saveBase()
}

func isEqual(op int, t int) { // two operands of the same type that are not scalar
	kind := kindOf(t)
	if kind == tString {
		if isNumber(top) && int(nLength[eObject[top]]) == 0 && (op == wEqual || op == wNotEqual) { // s == ""
			top--
			eType[top] = tInt
			if isNumber(top) {
				fail("constant comparison")
			}
			eValue[top] += 8
			value()
			set(1, 0)
			top--
			emit(op-wMultiply+iMultiply, 0, 1, 0)
			pushValue(tFreeBool)
			return
		}
		callRuntime(wCompareText, 2)
		value()
		set(1, 0)
		top--
		emit(op-wMultiply+iMultiply, 0, 1, 0)
		pushValue(tFreeBool)
		return
	}
	if op != wEqual && op != wNotEqual {
		failAt("operator for this type", op)
	}
	if kind == tInterface {
		callRuntime(wEqualInterfaces, 2)
	} else if kind == tStruct || kind == tArray || isComplex(t) {
		for i := top - 1; i <= top; i++ { // their addresses
			ePlace[i] = false
			eType[i] = tUnsafe
		}
		pushTypeAddress(t)
		callRuntime(wEqualValues, 3)
	} else {
		fail("these values cannot be compared")
	}
	value()
	if op == wNotEqual {
		set(1, 0)
		emit(iEqual, 0, 1, 0)
	}
	eType[top] = tFreeBool
}

func pushTypeAddress(t int) { // as a value for our runtime
	typeUsed[t] = 1
	slot := newSlot(8)
	emit(iAddressType, 0, 0, t)
	emit(iStore64, 0, 7, slot)
	pushOperand(tUnsafe, true, bFrame, slot)
}

func compareNil(op int) { // the operand before nil
	top--
	kind := kindOf(eType[top])
	settle()
	if kind == tSlice || kind == tInterface {
		eType[top] = tUnsafe // the first word decides
	}
	value()
	top--
	set(1, 0)
	emit(op-wMultiply+iMultiply, 0, 1, 0)
	pushValue(tFreeBool)
}

func sameTypes(op int) int { // the last two operands get the same type
	left := eType[top-1]
	right := eType[top]
	if left == right {
		return left
	}
	if isFree(left) && isFree(right) {
		if left == tNil || right == tNil {
			fail("nil without a type")
		}
		if left > right {
			return left
		}
		return right
	}
	if isComparisonWord(op) && isInterface(left) != isInterface(right) && left != tNil && right != tNil {
		if isInterface(left) {
			convert(left)
			return left
		}
		swap()
		convert(right)
		hold()
		swap()
		return right
	}
	if isFree(right) {
		convert(left)
		return left
	}
	if isFree(left) {
		top--
		if isNumber(top) {
			convert(right)
		} else {
			value()
			cutTo(0, right)
			eType[top] = right
			saveBase()
		}
		top++
		return right
	}
	if isInterface(left) && isInterface(right) {
		return left
	}
	if !isAssignable(left, right) {
		addTypeName(left)
		addText(" and ")
		addTypeName(right)
		failAt("operands of two types", newName(kName))
	}
	return left
}

func operate(op int) { // the last two operands. Neither is an element of a map any more
	settle()
	if op == wLeft || op == wRight {
		operateShift(op)
		return
	}
	if isComparisonWord(op) && eType[top] == tNil {
		compareNil(op)
		return
	}
	if isComparisonWord(op) && eType[top-1] == tNil {
		copyOperand(top, top-1)
		compareNil(op)
		return
	}
	if eBase[top] == bValue && isFree(eType[top-1]) && !isNumber(top-1) || !isScalar(eType[top]) {
		saveBase()
	}
	if isInterface(eType[top]) && !isInterface(eType[top-1]) || isInterface(eType[top-1]) && !isInterface(eType[top]) {
		saveBase()
	}
	t := sameTypes(op)
	if isNumber(top) && isNumber(top-1) && !isTruth(t) {
		if isText(t) {
			operateTexts(op)
		} else {
			operateNumbers(op, t)
		}
		return
	}
	if isComplex(t) && !isComparisonWord(op) {
		fail("complex numbers cannot be calculated")
	}
	if isReal(t) {
		operateReal(op, t)
		return
	}
	if isText(t) && op == wAdd {
		callRuntime(wJoinText, 2)
		eType[top] = usualType(t)
		return
	}
	if !isScalar(t) {
		isEqual(op, usualType(t))
		return
	}
	if isInteger(t) && (op == wDivide || op == wRemainder) {
		divide(op, t)
		return
	}
	if !isInteger(t) && op != wEqual && op != wNotEqual {
		failAt("operator for this type", op)
	}
	if isNumber(top) && eLarge[top] == 0 && (op == wAdd || op == wSubtract) && fits(eValue[top]) {
		n := eValue[top]
		if op == wSubtract {
			n = 0 - n
		}
		top--
		fetch(top, 0)
		addTo(0, n)
	} else {
		isBig := isUnsigned(t) && sizeOf(t) == 8
		bothInRegisters()
		if isBig && op >= wLess && op <= wGreaterEqual { // the order with sign
			set(2, highBit())
			emit(iXor, 0, 2, 0)
			emit(iXor, 1, 2, 0)
		}
		emit(op-wMultiply+iMultiply, 0, 1, 0)
		top++
	}
	if isComparisonWord(op) {
		t = tFreeBool
	} else if t != tFreeInt && t != tFreeRune {
		cutTo(0, t)
	}
	top--
	pushValue(t)
}

func not() {
	settle()
	if !isTruth(eType[top]) {
		fail("no truth value")
	}
	if isNumber(top) {
		eValue[top] = 1 - eValue[top]
		return
	}
	value()
	set(1, 0)
	emit(iEqual, 0, 1, 0)
}

func negate(op int) { // - + and ^ in front of an operand
	settle()
	t := eType[top]
	if isComplex(t) || !isInteger(t) && !isReal(t) {
		failAt("operator for this type", op)
	}
	if op == wAdd {
		return
	}
	if isNumber(top) {
		a := largeOfOperand(top)
		if op == wSubtract {
			a = negative(a)
		} else if isUnsigned(t) && !isFree(t) {
			eLarge[top] = 0
			eValue[top] = 0
			m := largeOf(1)
			lExponent[m] += 8 * sizeOf(t)
			a = addLarge(addLarge(m, largeOf(0-1)), negative(a))
		} else {
			a = addLarge(negative(a), largeOf(0-1))
		}
		eLarge[top] = a
		eValue[top] = 0
		small(top)
		if !isFree(t) && !fitsType(top, t) {
			fail("constant does not fit into its type")
		}
		return
	}
	value()
	if isReal(t) {
		set(1, highBit())
		emit(iXor, 0, 1, 0)
		return
	}
	if op == wSubtract {
		emit(iCopy, 1, 0, 0)
		set(0, 0)
		emit(iSubtract, 0, 1, 0)
	} else {
		set(1, 0-1)
		emit(iXor, 0, 1, 0)
	}
	cutTo(0, t)
}

func level(op int) int { // 0 if it is none
	if op >= wMultiply && op <= wRight {
		return 5
	}
	if op >= wAdd && op <= wXor {
		return 4
	}
	if op >= wEqual && op <= wGreaterEqual {
		return 3
	}
	if op == wBoth {
		return 2
	}
	if op == wEither {
		return 1
	}
	return 0
}

func shortcut(isOr bool) { // && and ||: the second one only if the first one does not decide
	settle()
	t := eType[top]
	if !isTruth(t) {
		fail("no truth value")
	}
	if isNumber(top) {
		decided := (eValue[top] == 1) == isOr
		top--
		if decided {
			quiet++
		}
		binary(2 + oneIf(!isOr))
		settle()
		if decided {
			quiet--
			t = eType[top]
			top--
			pushNumber(t, oneIf(isOr))
		}
		return
	}
	decidedLabel := newLabel()
	value()
	if held == 0 || !isComparison(held) {
		jumpIf(isOr, decidedLabel)
	} else {
		plainJump := newLabel()
		jumpIf(!isOr, plainJump)
		set(0, oneIf(isOr))
		jump(decidedLabel)
		putLabel(plainJump)
	}
	top--
	binary(2 + oneIf(!isOr))
	settle()
	if !isTruth(eType[top]) {
		fail("no truth value")
	}
	if isFree(t) {
		t = eType[top]
	}
	value()
	flush()
	putLabel(decidedLabel)
	eType[top] = t
}

func binary(least int) {
	unary()
	for level(token) >= least {
		op := token
		next()
		if op == wBoth || op == wEither {
			shortcut(op == wEither)
		} else {
			hold()
			binary(level(op) + 1)
			operate(op)
		}
	}
}

func expression() {
	binary(1)
}

func constantInt() int { // for the length of an array or the key in a literal
	quiet++
	expression()
	quiet--
	if !isNumber(top) || eLarge[top] > 0 && !isWhole(eLarge[top]) || isText(eType[top]) || isTruth(eType[top]) || eType[top] == tNil {
		fail("constant whole number expected")
	}
	small(top)
	top--
	return eValue[top+1]
}
