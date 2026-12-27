// Packages and declarations outside of functions. Everything is translated when it is used for the first time
package main

const (
	maxPackages = 1000
	maxEdges    = 400000
	maxGlobals  = 1073741824
)

const ( // symState of a symbol outside of functions
	isUnknown = iota
	isBusy
	isKnown
	isOutside // a function of the runtime in A2
)

var packages int
var packagePath, packageName, packageFirst, packageLast [maxPackages]int32 // the symbols of its variables
var order, orderCount [maxPackages]int32
var ordered int
var unsafePackage, runtimePackage int
var roots int
var root [100]int

var globals int
var iota1 int // the value of iota

var queue [maxSymbols]int32
var queued, done int
var isQueued, symGroup, symParts, symValuePlace, firstEdge [maxSymbols]int32
var edges int
var edgeTo, edgeNext [maxEdges]int32
var present int // the symbol whose translation runs, it depends on those that are used

var starts int // functions init
var startSymbol [1000]int32

func newGlobal(size int, align int) int {
	globals = roundUp(globals, align)
	place := globals
	globals += size
	limit(globals, maxGlobals)
	return place
}

func dependOn(s int) {
	limit(edges+1, maxEdges)
	edges++
	edgeTo[edges] = int32(s)
	edgeNext[edges] = firstEdge[present]
	firstEdge[present] = int32(edges)
}

func enqueue(s int) {
	if int(isQueued[s]) == 0 {
		isQueued[s] = 1
		queue[queued] = int32(s)
		queued++
	}
}

func useFunction(s int) {
	if int(symState[s]) == isOutside {
		s = aliasOf(s)
	}
	if quiet > 0 || s == 0 {
		return
	}
	dependOn(s)
	enqueue(s)
}

// ------ Constants and variables

func enter(s int) { // the package and file of the symbol. No variable of a function is visible
	scope = int(symScope[s])
	inFile = int(symFile[s])
	hidden = symbols
	symState[s] = isBusy
}

func evaluateConstant(s int) {
	if int(symState[s]) == isKnown {
		return
	}
	if int(symState[s]) == isBusy {
		failAt("constant depends on itself", int(symName[s]))
	}
	if int(symName[s]) == wIota && int(symScope[s]) == 0 {
		symValue[s] = iota1
		symType[s] = tFreeInt
		return
	}
	place := here
	oldScope := scope
	oldFile := inFile
	oldHidden := hidden
	oldIota := iota1
	if int(symDepth[s]) == 0 {
		enter(s)
	}
	iota1 = int(symIota[s])
	goTo(int(symAt[s]))
	t := 0
	if token != wAssign {
		t = readType()
	}
	expect(wAssign)
	quiet++
	oldLarges := larges
	for i := 0; i < int(symIndex[s]); i++ {
		skipExpression()
	}
	expression()
	settle()
	quiet--
	if !isNumber(top) {
		failAt("no constant", int(symName[s]))
	}
	if t > 0 {
		convert(t)
	}
	symType[s] = int32(eType[top])
	symValue[s] = eValue[top]
	if eLarge[top] > 0 {
		symLarge[s] = int32(keepLarge(eLarge[top]))
	}
	larges = oldLarges
	symPlace[s] = int32(eObject[top])
	symState[s] = isKnown
	top--
	scope = oldScope
	inFile = oldFile
	hidden = oldHidden
	iota1 = oldIota
	goTo(place)
}

func skipExpression() { // and the comma behind it
	for token != wComma {
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
		if token == wSemicolon || token == 0 {
			fail("value expected")
		}
	}
	next()
}

func skipDeclaration() { // to the semicolon
	for token != wSemicolon && token != wClose && token != 0 {
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
	}
}

func constants(isLocal bool) { // behind const
	isGroup := take(wOpen)
	number := 0
	kept := 0
	for !take(wClose) {
		first := top + 1
		count := 0
		for {
			pushNumber(tNone, takeName())
			count++
			if !take(wComma) {
				break
			}
		}
		if token != wSemicolon && token != wClose {
			kept = here
		}
		if kept == 0 {
			fail("value expected")
		}
		before := symbols
		for i := 0; i < count; i++ {
			name := eValue[first+i]
			s := 0
			if isLocal {
				s = newSymbol(name, aConstant)
				symDepth[s] = int32(nesting)
			} else if name == wBlank {
				continue
			} else {
				s = newFixed(name, aConstant, scope)
			}
			symAt[s] = int32(kept)
			symIndex[s] = int32(i)
			symIota[s] = int32(number)
		}
		if isLocal { // visible behind the declaration only
			for s := before + 1; s <= before+count; s++ {
				evaluateConstant(s)
			}
			for s := before + 1; s <= before+count; s++ {
				symNext[s] = nSymbol[int(symName[s])]
				nSymbol[int(symName[s])] = int32(s)
			}
		}
		top = first - 1
		skipDeclaration()
		number++
		if !isGroup {
			return
		}
		if token != wClose {
			expect(wSemicolon)
		}
	}
}

func typeDeclarations(isLocal bool) { // behind type
	isGroup := take(wOpen)
	for !take(wClose) {
		name := takeName()
		if isLocal {
			t := declaredType(name)
			typeNumber[t] = 1
			newLocal(name, aType, t)
			complete(t)
			readType()
		} else {
			s := newFixed(name, aType, scope)
			if int(symType[s]) == 0 {
				symType[s] = int32(declaredType(name))
			}
			t := int(symType[s])
			typeAt[t] = int32(here)
			typeFile[t] = int32(inFile)
			skipDeclaration()
		}
		if !isGroup {
			return
		}
		if token != wClose {
			expect(wSemicolon)
		}
	}
}

func variables() { // behind var, outside of functions
	isGroup := take(wOpen)
	for !take(wClose) {
		first := symbols + 1
		count := 0
		for {
			name := takeName()
			count++
			if name == wBlank {
				symDepth[newSymbol(name, aVariable)] = 0
			} else {
				newFixed(name, aVariable, scope)
			}
			if !take(wComma) {
				break
			}
		}
		if symbols != first+count-1 {
			fail("wrong order of declarations")
		}
		place := here
		isCall := false
		for token != wSemicolon && token != wClose && token != 0 {
			isCall = isCall || token == wOpen
			if token == wOpen || token == wIndex || token == wBegin {
				skipBrackets()
			} else {
				next()
			}
		}
		for s := first; s <= symbols; s++ {
			symAt[s] = int32(place)
			symIndex[s] = int32(s - first)
			symGroup[s] = int32(first)
			symParts[s] = int32(count)
			symDepth[s] = 0
		}
		if int(packageFirst[scope]) == 0 {
			packageFirst[scope] = int32(first)
		}
		packageLast[scope] = int32(symbols)
		if isCall {
			enqueue(first)
		}
		if !isGroup {
			return
		}
		if token != wClose {
			expect(wSemicolon)
		}
	}
}

func findVariableType(s int) {
	if int(symState[s]) == isBusy {
		failAt("type of the variable depends on itself", int(symName[s]))
	}
	place := here
	oldScope := scope
	oldFile := inFile
	oldHidden := hidden
	oldTop := top
	oldLiteral := noLiteral
	noLiteral = false
	enter(s)
	goTo(int(symAt[s]))
	t := 0
	if token != wAssign {
		t = readType()
	} else {
		next()
		quiet++
		if int(symParts[s]) > 1 && countValues() == 1 {
			rightSide(int(symParts[s]))
			t = eType[oldTop+1+int(symIndex[s])]
		} else {
			for i := 0; i < int(symIndex[s]); i++ {
				skipExpression()
			}
			expression()
			settle()
			t = eType[top]
		}
		quiet--
		t = usualType(t)
	}
	symType[s] = int32(t)
	size := sizeOf(t)
	symPlace[s] = int32(newGlobal(size, 8))
	symState[s] = isKnown
	top = oldTop
	scope = oldScope
	inFile = oldFile
	hidden = oldHidden
	noLiteral = oldLiteral
	goTo(place)
}

func countValues() int { // separated by commas
	place := here
	count := 1
	for token != wSemicolon && token != 0 {
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			if token == wComma {
				count++
			}
			next()
		}
	}
	goTo(place)
	return count
}

func useVariable(s int) {
	if int(symState[s]) != isKnown {
		findVariableType(s)
	}
	if quiet == 0 {
		dependOn(int(symGroup[s]))
		enqueue(int(symGroup[s]))
	}
}

func hasValue(s int) bool { // of its declaration
	goTo(int(symAt[s]))
	if token == wAssign {
		return true
	}
	readType()
	return token == wAssign
}

func variableBody(s int) { // the function that gives the first values to the variables that are declared together
	first := s
	count := int(symParts[s])
	larges = 0
	for i := first; i < first+count; i++ {
		if int(symState[i]) != isKnown {
			findVariableType(i)
		}
	}
	enter(s)
	symState[s] = isKnown
	if !hasValue(s) {
		return
	}
	next()
	symValue[s] = 1
	hidden = symbols
	number := newLabel()
	returnLabel = newLabel()
	frame = 16
	frameMost = 40
	hasDefer = false
	functionType = newType(tFunction, 0)
	stamp++
	putLabel(number)
	if count == 1 {
		rightSide(1)
		convert(int(symType[s]))
		storeAt(bGlobal, 0, int(symPlace[s]), int(symType[s]))
	} else {
		start := top + 1
		rightSide(count)
		for i := 0; i < count; i++ {
			copyOperand(start+i, top+1)
			top++
			t := int(symType[first+i])
			convert(t)
			storeAt(bGlobal, 0, int(symPlace[first+i]), t)
		}
		top = start - 1
	}
	outEnd(number, s)
	writeChecks(0)
}

// ------ Functions

func functionDeclaration() { // behind func
	receiver := 0
	isPointer := false
	if token == wOpen { // the name of the receiver's type is the last one in the parentheses
		symbolPlace := here
		for token != wClose {
			if token == wMultiply {
				isPointer = true
			}
			if isNameToken() {
				receiver = token
			}
			next()
		}
		next()
		name := token
		owner := find(receiver, scope)
		if owner == 0 {
			owner = newFixed(receiver, aUnknown, scope)
		}
		if int(symType[owner]) == 0 {
			symType[owner] = int32(declaredType(receiver))
		}
		t := int(symType[owner])
		s := newSymbol(name, aMethod)
		symDepth[s] = 0
		symToken[s] = int32(symbolPlace)
		symPointer[s] = int32(oneIf(isPointer))
		symNext[s] = typeMethods[t]
		symGroup[s] = int32(t)
		typeMethods[t] = int32(s)
		skipDeclaration()
		return
	}
	name := takeName()
	place := here
	skipBrackets()
	if token == wOpen { // results
		skipBrackets()
	} else if token != wSemicolon && token != wBegin {
		readResult()
	}
	isMissing := token == wSemicolon || token == 0
	goTo(place)
	s := find(name, scope)
	if s > 0 && int(symClass[s]) == aFunction && name != wInit && (isMissing || int(symState[s]) == isOutside) { // the body stands in another file
		if !isMissing {
			symState[s] = isUnknown
			symToken[s] = int32(here)
			symFile[s] = int32(inFile)
		}
		skipDeclaration()
		return
	}
	if name == wInit || name == wBlank {
		s = newSymbol(name, aFunction)
		symDepth[s] = 0
		if name == wInit {
			limit(starts+1, 1000)
			startSymbol[starts] = int32(s)
			starts++
		}
	} else {
		s = newFixed(name, aFunction, scope)
	}
	symToken[s] = int32(here)
	if isMissing {
		symState[s] = isOutside
	}
	skipDeclaration()
}

func readResult() { // a type without the names in it, which may not be declared yet
	for token != wBegin && token != wSemicolon {
		isStruct := token == wStruct || token == wInterface
		if token == wOpen || token == wIndex {
			skipBrackets()
		} else {
			next()
		}
		if isStruct {
			skipBrackets()
		}
	}
}

func bodyOf(s int) { // translates the function or method
	enter(s)
	symState[s] = isKnown
	gotos = 0
	t := methodType(s)
	goTo(int(symToken[s]))
	functionBody(int(symClass[s]) == aMethod, t, s)
}

func aliasOf(s int) int { // a function without a body stands for the one whose name begins with a small letter, as in the package math
	name := int(symName[s])
	addName(name)
	if int(spell[0]) >= 'A' && int(spell[0]) <= 'Z' {
		spell[0] = byte(int(spell[0]) + 32)
	}
	other := find(newName(kName), int(symScope[s]))
	if other == 0 || other == s || int(symClass[other]) != aFunction {
		return 0
	}
	return other
}

// ------ Packages

func findPackage(path int) int {
	for p := 1; p <= packages; p++ {
		if int(packagePath[p]) == path {
			return p
		}
	}
	return 0
}

func isInFolder(f int, folder int, path int) bool { // the name of the file is folder/path/NAME
	for i := 0; i < 2; i++ {
		spellLength = 0
	}
	if folder != 0 {
		addName(folder)
		addCharacter('/')
	}
	addName(path)
	addCharacter('/')
	name := int(fName[f])
	if int(nLength[name]) <= spellLength {
		spellLength = 0
		return false
	}
	result := true
	for i := 0; i < spellLength; i++ {
		result = result && characters[int(nPlace[name])+i] == spell[i]
	}
	for i := spellLength; i < int(nLength[name]); i++ {
		result = result && int(characters[int(nPlace[name])+i]) != '/'
	}
	spellLength = 0
	return result
}

func loadPackage(path int) int { // with all that it imports
	p := findPackage(path)
	if p != 0 {
		if int(packageName[p]) == 0 {
			failAt("package imports itself", path)
		}
		return p
	}
	packages++
	limit(packages, maxPackages)
	p = packages
	packagePath[p] = int32(path)
	firstFile := files + 1
	lastFile := 0
	for r := 0; r <= roots && lastFile == 0; r++ {
		folder := 0
		if r < roots {
			folder = root[r]
		}
		for f := 1; f <= files; f++ {
			if isInFolder(f, folder, path) && belongs(f) {
				fPackage[f] = int32(p)
				lastFile = f
				if f < firstFile {
					firstFile = f
				}
			}
		}
	}
	if lastFile == 0 {
		failAt("package not found", path)
	}
	name := 0
	for f := firstFile; f <= lastFile; f++ {
		if int(fPackage[f]) == p {
			readTokens(f)
			name = imports(f)
		}
	}
	packageName[p] = int32(name)
	readPackage(p, firstFile, lastFile)
	return p
}

func imports(f int) int { // returns the name of the package
	goTo(int(fFirst[f]))
	expect(wPackage)
	name := takeName()
	expect(wSemicolon)
	for take(wImport) {
		if take(wOpen) {
			for !take(wClose) {
				importOne(f)
				if token != wClose {
					expect(wSemicolon)
				}
			}
		} else {
			importOne(f)
		}
		expect(wSemicolon)
	}
	return name
}

func importOne(f int) {
	name := 0
	isOpen := take(wPoint) // its names are used like those of this package
	if int(nKind[token]) == kName {
		name = takeName()
	}
	path := token
	if int(nKind[path]) != kText {
		fail("path of a package expected")
	}
	place := here
	addName(path)
	p := loadPackage(newName(kName))
	file = f
	goTo(place)
	if name == 0 {
		name = int(packageName[p])
	}
	inFile = f
	if isOpen {
		fOpen[f] = int32(p)
	} else if name != wBlank {
		s := newFixed(name, aPackage, maxFiles+f)
		symValue[s] = p
	}
	next()
}

func readPackage(p int, firstFile int, lastFile int) { // its declarations
	order[ordered] = int32(p)
	ordered++
	for f := firstFile; f <= lastFile; f++ {
		if int(fPackage[f]) == p {
			scope = p
			inFile = f
			goTo(int(fFirst[f]))
			for token == wPackage || token == wImport {
				skipDeclaration()
				next()
			}
			for token != 0 {
				declaration()
				if token != 0 {
					expect(wSemicolon)
				}
			}
		}
	}
}

func declaration() {
	if take(wPackage) { // several files in one
		takeName()
	} else if take(wConst) {
		constants(false)
	} else if take(wVar) {
		variables()
	} else if take(wType) {
		typeDeclarations(false)
	} else if take(wFunc) {
		functionDeclaration()
	} else {
		fail("declaration expected")
	}
}
