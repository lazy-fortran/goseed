// The whole program
package main

// ------ Types for the running program

func addHalf(n int) { // 4 bytes, the lowest first
	for i := 0; i < 4; i++ {
		outDigit((n >> (8*i + 4)) & 15)
		outDigit((n >> (8 * i)) & 15)
		put_byte(' ')
	}
}

func outText(name int) { // the distance to the characters of a name
	out(">n")
	outDigits(name, 28)
	put_byte(10)
	textUsed[name] = 1
}

func outType(t int) { // the distance to a type
	if t == 0 {
		addHalf(0)
		return
	}
	typeUsed[t] = 1
	out(">y")
	outDigits(t, 28)
	put_byte(10)
}

var nameOfType [maxTypes]int32

// Words of 4 bytes: kind, size, alignment, distance to the name and its length, to the element, to the key, number of elements,
// of fields or arguments, of methods, 1 for a declared type, number of results. Then for each method its number and code, for each field
// its name and length, type, place, 1 if it is embedded, 1 if it is exported, tag and its length, for each argument and result its type
func describe(t int) {
	kind := kindOf(t)
	size := sizeOf(t)
	addTypeName(t)
	name := newName(kText)
	out(":y")
	outDigits(t, 28)
	put_byte(10)
	addHalf(kind)
	addHalf(size)
	addHalf(int(typeAlign[t]))
	outText(name)
	addHalf(int(nLength[name]))
	outType(int(typeElement[t]))
	outType(int(typeKey[t]))
	addHalf(int(typeCount[t]))
	count := 0
	if kind == tStruct || kind == tFunction || kind == tInterface {
		count = int(typeMembers[t])
	}
	addHalf(count)
	addHalf(methodCount)
	addHalf(oneIf(int(typeName[t]) != 0))
	addHalf(int(typeResults[t]))
	put_byte(10)
	for i := 0; i < methodCount; i++ {
		addHalf(methodScope[i]<<20 + methodName[i])
		out(">m")
		outDigits(t, 28)
		put_byte('.')
		outDigits(i, 28)
		put_byte(10)
	}
	for i := 0; i < count; i++ {
		m := int(typeFirst[t]) + i
		if kind == tStruct {
			outText(int(mName[m]))
			addHalf(int(nLength[int(mName[m])]))
			outType(int(mType[m]))
			addHalf(int(mPlace[m]))
			addHalf(int(mEmbedded[m]))
			addHalf(oneIf(isExported(int(mName[m]))))
			if int(mTag[m]) > 0 {
				outText(int(mTag[m]))
				addHalf(int(nLength[int(mTag[m])]))
			} else {
				addHalf(0)
				addHalf(0)
			}
		} else if kind == tInterface {
			addHalf(methodNumber(m))
		} else {
			outType(int(mType[m]))
		}
	}
	if kind == tFunction {
		for i := 0; i < int(typeResults[t]); i++ {
			outType(int(mType[int(typeFirst[t])+count+i]))
		}
	}
	put_byte(10)
}

// ------ Methods that are called through an interface

const maxMethods = 2000

var methodCount int
var methodName, methodScope [maxMethods]int

func addMethodName(name int, inside int) {
	if int(nTag[name]) != 2 {
		return
	}
	for i := 0; i < methodCount; i++ {
		if methodName[i] == name && methodScope[i] == inside {
			return
		}
	}
	limit(methodCount+1, maxMethods)
	methodName[methodCount] = name
	methodScope[methodCount] = inside
	methodCount++
}

func collectMethods(t int, level int) { // the names of all methods, also those of embedded types
	t = pointed(t)
	for m := int(typeMethods[t]); m != 0; m = int(symNext[m]) {
		scope = int(symScope[m])
		addMethodName(int(symName[m]), scopeOf(int(symName[m])))
	}
	kind := kindOf(t)
	if kind == tInterface && level > 0 {
		for i := 0; i < int(typeMembers[t]); i++ {
			m := int(typeFirst[t]) + i
			addMethodName(int(mName[m]), int(mScope[m]))
		}
	}
	if kind != tStruct || level > 6 {
		return
	}
	for i := 0; i < int(typeMembers[t]); i++ {
		m := int(typeFirst[t]) + i
		if int(mEmbedded[m]) == 1 {
			collectMethods(int(mType[m]), level+1)
		}
	}
}

func methodsOf(t int) { // those that a value of this type has
	methodCount = 0
	if isInterface(t) || kindOf(t) == tPointer && isInterface(int(typeElement[t])) {
		return
	}
	collectMethods(t, 0)
	kept := 0
	for i := 0; i < methodCount; i++ {
		if findMember(t, methodName[i], methodScope[i]) {
			isMethod := foundMethod > 0 || isInterface(foundOwner)
			isBehind := kindOf(t) == tPointer
			for j := 0; j < pathLength; j++ {
				isBehind = isBehind || kindOf(int(mType[path[j]])) == tPointer
			}
			if foundMethod > 0 && isPointerMethod(foundMethod) && !isBehind {
				isMethod = false
			}
			if isMethod {
				methodName[kept] = methodName[i]
				methodScope[kept] = methodScope[i]
				kept++
			}
		}
	}
	methodCount = kept
}

// The code behind the method of a type in an interface: the first argument is the pointer that the interface holds. It becomes the
// receiver, and the other arguments follow it as before
func writeMethod(t int, i int) {
	number := newLabel()
	frame = 16
	frameMost = 40
	hasDefer = false
	returnLabel = newLabel()
	resultStart = 0
	hidden = symbols
	putLabel(number)
	name := methodName[i]
	pushOperand(pointed(t), true, bBlock, 0)
	eType[top] = tUnsafe
	value()
	eType[top] = pointerTo(pointed(t))
	if kindOf(t) != tPointer {
		eType[top] = pointerTo(t)
	}
	saveBase()
	scope = methodScope[i]
	if scope == 0 {
		scope = runtimePackage
	}
	selectMember(name)
	class := eClass[top]
	object := eObject[top]
	f := eType[top]
	receiver := eSlotType[top]
	forward(class, object, receiver, f, 8)
	functionType = newType(tFunction, 0)
	outForward(number)
	out("m")
	outDigits(t, 28)
	put_byte('.')
	outDigits(i, 28)
	outHead(number)
}

func forward(class int, object int, receiver int, f int, from int) { // calls the method with the arguments behind from in the own block
	offset := 8
	if class == cMethod {
		offset = roundUp(sizeOf(receiver), 8)
	}
	size := blockSize(f)
	block := newSlot(offset + size + 8)
	eClass[top] = cNormal
	slot := 0
	kind := directCall
	if class == cMethod {
		eType[top] = receiver
		storeAt(bFrame, 0, block, receiver)
	} else {
		kind = methodCall
		base := baseIn(top, 1)
		slot = newSlot(8)
		emit(iLoad64, 2, base, eValue[top]+8)
		emit(iLoad64, 0, base, eValue[top])
		emit(iStore64, 2, 7, block)
		emit(iStore64, 0, 7, slot)
		top--
	}
	argumentSize := memberPlace(f, int(typeMembers[f]))
	for i := 0; i < argumentSize; i += 8 {
		emit(iLoad64, 0, 5, from+i)
		emit(iStore64, 0, 7, block+offset+i)
	}
	endCall(kind, object, slot, block, offset+size, false)
	for i := argumentSize; i < size; i += 8 {
		emit(iLoad64, 0, 7, block+offset+i)
		emit(iStore64, 0, 5, from+i)
	}
}

func outForward(number int) {
	putLabel(returnLabel)
	plain("stack_from t7\npop t7\nreturn\n")
	writeChecks(0)
	flush()
	put_byte(':')
}

func outHead(number int) {
	out("\npush t7\nstack_to t7\nreserve ")
	outDigits(roundUp(frameMost, 16), 28)
	out("\nstore64 t5 t7 fffffff8\nstore64 t4 t7 fffffff0\njump ")
	outLabel(number)
}

func writeBound(i int) { // the code of x.Method as a value: the receiver stands in the closure. Of T.Method: it is the first argument
	number := newLabel()
	frame = 16
	frameMost = 40
	returnLabel = newLabel()
	putLabel(number)
	receiver := boundReceiver[i]
	method := boundMethod[i]
	if boundClass[i] == cType {
		scope = boundScope[i]
		pushOperand(receiver, true, bBlock, 0)
		selectMember(method)
		forward(eClass[top], eObject[top], eSlotType[top], eType[top], roundUp(sizeOf(receiver), 8))
	} else {
		writeClosure(i, receiver, method)
	}
	outForward(number)
	out("b")
	outDigits(i, 28)
	outHead(number)
}

func writeClosure(i int, receiver int, method int) {
	emit(iLoad64, 0, 7, 0-16)
	pushOperand(receiver, true, bValue, 8)
	saveBase()
	f := 0
	if boundClass[i] == cMethod {
		f = methodType(method)
	} else {
		f = int(mType[method])
	}
	forward(boundClass[i], method, receiver, f, 0)
}

// ------ The order of the first values

var visited [maxSymbols]byte

func initialize(s int) { // the variables that s depends on, then s itself
	if int(visited[s]) == 1 {
		return
	}
	visited[s] = 1
	for e := int(firstEdge[s]); e != 0; e = int(edgeNext[e]) {
		initialize(int(edgeTo[e]))
	}
	if int(symClass[s]) == aVariable && symValue[s] == 1 {
		out("call ")
		outFunction(s)
		put_byte(10)
	}
}

func writeStart() {
	out(":memory\nset t1 ")
	outDigits(roundUp(globals, 8), 28)
	out("\ncall x_start\n")
	for s := 1; s <= symbols; s++ {
		if int(functionSlot[s]) > 0 {
			out("address t0 ")
			outFunction(s)
			out("\nstore64 t0 t6 ")
			outDigits(int(functionSlot[s]), 28)
			put_byte(10)
		}
	}
	for i := 0; i < ordered; i++ {
		p := int(order[i])
		for s := int(packageFirst[p]); s != 0 && s <= int(packageLast[p]); s++ {
			if int(symClass[s]) == aVariable && int(isQueued[s]) == 1 {
				initialize(s)
			}
		}
		for j := 0; j < starts; j++ {
			if int(symScope[int(startSymbol[j])]) == p {
				out("call ")
				outFunction(int(startSymbol[j]))
				put_byte(10)
			}
		}
	}
	s := find(wMain, scope)
	if s == 0 || int(symClass[s]) != aFunction {
		failAt("no function", wMain)
	}
	out("call ")
	outFunction(s)
	if find(wFinish, runtimePackage) != 0 {
		out("\ncall ")
		outFunction(find(wFinish, runtimePackage))
	}
	out("\nset t0 0\njump x_stop\n")
}

func writeTexts() {
	for name := 1; name <= names; name++ {
		if int(textUsed[name]) == 1 {
			out(":d")
			outDigits(name, 28)
			out("\n:n")
			outDigits(name, 28)
			put_byte(10)
			for i := 0; i < int(nLength[name]); i++ {
				c := int(characters[int(nPlace[name])+i])
				outDigit(c >> 4)
				outDigit(c & 15)
				put_byte(' ')
			}
			put_byte(10)
		}
	}
	for f := 1; f <= files; f++ {
		if int(fileUsed[f]) == 1 && int(textUsed[int(fName[f])]) == 0 {
			textUsed[int(fName[f])] = 1
			name := int(fName[f])
			out(":n")
			outDigits(name, 28)
			put_byte(10)
			for i := 0; i < int(nLength[name]); i++ {
				c := int(characters[int(nPlace[name])+i])
				outDigit(c >> 4)
				outDigit(c & 15)
				put_byte(' ')
			}
			out("00\n")
		}
	}
}

// ------ Input

var commandAt, commandEnd int

func nextCommand() int { // a word of the first file, 0 at the end
	for commandAt < commandEnd && int(source[commandAt]) <= ' ' {
		commandAt++
	}
	for commandAt < commandEnd && int(source[commandAt]) > ' ' {
		addCharacter(int(source[commandAt]))
		commandAt++
	}
	if spellLength == 0 {
		return 0
	}
	return newName(kName)
}

func isOption(name int, letter int) bool {
	place := int(nPlace[name])
	return int(nLength[name]) == 2 && int(characters[place]) == '-' && int(characters[place+1]) == letter
}

func translateCommands() {
	commandAt = int(fPlace[1])
	commandEnd = int(fEnd[1])
	program := 0
	for {
		name := nextCommand()
		if name == 0 {
			break
		}
		if isOption(name, 'I') {
			limit(roots+1, 100)
			root[roots] = nextCommand()
			roots++
		} else if isOption(name, 'D') {
			nTag[nextCommand()] = 1
		} else {
			program = name
		}
	}
	if program == 0 {
		failAt("the folder of the program is missing", 0)
	}
	addText("runtime")
	runtimePackage = loadPackage(newName(kName))
	scope = loadPackage(program)
}

func translateFile() { // one file: the functions of the starter are known without a package
	packages++
	packageName[packages] = wMain
	runtimePackage = packages
	scope = packages
	fPackage[1] = int32(packages)
	readTokens(1)
	readPackage(packages, 1, 1)
	scope = runtimePackage
}

func outsideFunction(name int, argument int, result int) { // of the starter
	s := newFixed(name, aFunction, 0)
	symState[s] = isOutside
	f := startType(tFunction, 0)
	typeMembers[f] = int32(oneIf(argument > 0))
	typeResults[f] = int32(oneIf(result > 0))
	if argument > 0 {
		addMember(0, argument)
	}
	if result > 0 {
		addMember(0, result)
	}
	symType[s] = int32(finishType())
}

func basicTypes() {
	for t := 1; t < tFirst; t++ {
		types = t - 1
		startType(t, 0)
		typeSize[t] = 8
		typeAlign[t] = 8
		types = t
	}
	for t := tBool; t <= tComplex128; t++ {
		size := 8
		if t == tBool || t == tInt8 || t == tUint8 {
			size = 1
		} else if t == tInt16 || t == tUint16 {
			size = 2
		} else if t == tInt32 || t == tUint32 || t == tFloat32 {
			size = 4
		}
		typeAlign[t] = int32(size)
		if t == tComplex64 {
			typeAlign[t] = 4
		}
		if t == tComplex128 {
			size = 16
		}
		typeSize[t] = int32(size)
		symType[newFixed(wBool+t-tBool, aType, 0)] = int32(t)
		typeName[t] = int32(wBool + t - tBool)
	}
	typeSize[tString] = 16
	typeName[tString] = wString
	symType[newFixed(wString, aType, 0)] = tString
	symType[newFixed(wByte, aType, 0)] = tUint8
	symType[newFixed(wRune, aType, 0)] = tInt32
	addText("unsafe.Pointer")
	typeName[tUnsafe] = int32(newName(kName))
	typeKind[tEmpty] = tInterface
	typeSize[tEmpty] = 16
	place := tEmpty*7 - tEmpty*7 + (tInterface*7)&(maxHashes-1)
	typeNext[tEmpty] = hashType[place]
	hashType[place] = tEmpty
	f := startType(tFunction, 0)
	typeResults[f] = 1
	addMember(0, tString)
	f = finishType()
	u := startType(tInterface, 0)
	typeMembers[u] = 1
	addMember(wError, f)
	u = finishType()
	nTag[wError] = 2
	t := startType(tInterface, 0)
	types = t
	typeName[t] = wErrorType
	typeUnder[t] = int32(u)
	typeFirst[t] = typeFirst[u]
	typeMembers[t] = 1
	symType[newFixed(wErrorType, aType, 0)] = int32(t)
}

func predeclare() {
	for name := wAppend; name <= wRecover; name++ {
		newFixed(name, aBuiltin, 0)
	}
	newFixed(wNil, aNil, 0)
	newFixed(wIota, aConstant, 0)
	s := newFixed(wTrue, aConstant, 0)
	symType[s] = tFreeBool
	symValue[s] = 1
	symState[s] = isKnown
	s = newFixed(wFalse, aConstant, 0)
	symType[s] = tFreeBool
	symState[s] = isKnown
	outsideFunction(wGetByte, 0, tInt)
	outsideFunction(wPutByte, tInt, 0)
	outsideFunction(wPutErrorByte, tInt, 0)
	outsideFunction(wStop, tInt, 0)
	packages = 1
	unsafePackage = 1
	packagePath[1] = wUnsafe
	packageName[1] = wUnsafe
}

func translateUsed() { // until nothing new is used
	typesDone := 0
	for done < queued || typesDone < 2 {
		for done < queued {
			s := int(queue[done])
			done++
			present = s
			nesting = 1
			if int(symClass[s]) == aVariable {
				variableBody(s)
			} else {
				bodyOf(s)
			}
		}
		present = 0
		typesDone++
		for t := 1; t <= types; t++ {
			if int(typeUsed[t]) == 1 && int(nameOfType[t]) == 0 {
				nameOfType[t] = 1
				typesDone = 0
				if int(typeElement[t]) > 0 {
					typeUsed[int(typeElement[t])] = 1
				}
				if int(typeKey[t]) > 0 {
					typeUsed[int(typeKey[t])] = 1
				}
				kind := kindOf(t)
				if kind == tStruct || kind == tFunction {
					for i := 0; i < int(typeMembers[t])+int(typeResults[t]); i++ {
						typeUsed[int(mType[int(typeFirst[t])+i])] = 1
					}
				}
			}
			if int(typeUsed[t]) == 1 {
				useMethods(t)
			}
		}
	}
}

func useMethods(t int) {
	methodsOf(t)
	for i := 0; i < methodCount; i++ {
		if findMember(t, methodName[i], methodScope[i]) && foundMethod > 0 {
			useFunction(foundMethod)
		}
	}
}

func main() {
	enterWords("( ) [ ] { } , ; : . ... ! <- ++ -- * / % & &^ << >> + - | ^ == != < <= > >= && || = := *= /= %= &= &^= <<= >>= += -= |= ^= ", kOther)
	enterWords("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var ", kName)
	enterWords("bool int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 uintptr float32 float64 complex64 complex128 string byte rune error ", kName)
	enterWords("true false iota nil append cap close complex copy delete imag len make new panic print println real recover Sizeof Offsetof Alignof ", kName)
	enterWords("_ init main unsafe runtime Pointer Error get_byte put_byte put_error_byte stop ", kName)
	enterWords("realAdd realSubtract realMultiply realDivide realLess realLessEqual realEqual realFromWhole realFromUnsigned realToWhole realToUnsigned realRound realFromSingle realToSingle ", kName)
	enterWords("divideUnsigned remainderUnsigned joinText compareText equalValues equalInterfaces textOfBytes bytesOfText textOfRunes runesOfText textOfRune decodeRune ", kName)
	enterWords("growSlice makeSlice appendSlice copySlice newMap mapFind mapPlace mapDelete mapNext mapKey mapValue mapLength isType needType implements needMethods panicValue recoverValue ", kName)
	enterWords("printText printWhole printUnsigned printReal printTruth printPointer printInterface finish ", kName)
	names++ // wLast
	enterWords("windows darwin freebsd netbsd openbsd dragonfly plan9 solaris nacl android linux 386 amd64 arm arm64 ppc64 ppc64le test ", kName)
	systemWords = names
	globals = 512 // the table of operations and memory of the runtime
	basicTypes()
	predeclare()
	readInput()
	out("jump memory\n")
	if files == 1 {
		translateFile()
	} else {
		translateCommands()
	}
	program := scope
	if find(wMain, program) != 0 {
		present = 0
		useFunction(find(wMain, program))
	}
	if find(wFinish, runtimePackage) != 0 {
		useFunction(find(wFinish, runtimePackage))
	}
	for i := 0; i < starts; i++ {
		enqueue(int(startSymbol[i]))
	}
	translateUsed()
	for t := 1; t <= types; t++ {
		if int(typeUsed[t]) == 1 {
			methodsOf(t)
			flush()
			describe(t)
			for i := 0; i < methodCount; i++ {
				writeMethod(t, i)
			}
		}
	}
	for i := 0; i < bounds; i++ {
		writeBound(i)
	}
	flush()
	scope = program
	writeStart()
	writeTexts()
	stop(0)
}
