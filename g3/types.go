// Types and symbols. The same type has the same number everywhere, except that every declaration of a type makes a new one.
package main

const (
	maxTypes   = 60000
	maxMembers = 200000
	maxSymbols = 200000
	maxPlaces  = 1000 // nested parameters
)

const ( // kinds of types, in the order of the package reflect. The simple types have the number of their kind
	tNone = iota
	tBool
	tInt
	tInt8
	tInt16
	tInt32
	tInt64
	tUint
	tUint8
	tUint16
	tUint32
	tUint64
	tUintptr
	tFloat32
	tFloat64
	tComplex64
	tComplex128
	tArray
	tChan
	tFunction
	tInterface
	tMap
	tPointer
	tSlice
	tString
	tStruct
	tUnsafe
	tFreeBool // constants without a type, the later one decides in an operation
	tFreeInt
	tFreeRune
	tFreeReal
	tFreeText
	tNil
	tTuple // several results
	tEmpty // the interface without methods
	tFirst
)

const ( // classes of symbols
	aUnknown = iota
	aPackage
	aType
	aConstant
	aVariable
	aFunction
	aMethod
	aBuiltin
	aLocal
	aNil
)

var types int
var typeKind, typeElement, typeKey, typeCount, typeSize, typeAlign [maxTypes]int32 // typeCount: elements, or 1 if the last argument is ...
var typeFirst, typeMembers, typeResults [maxTypes]int32                            // members: fields, methods, arguments and results
var typeUnder, typeName, typeScope, typeMethods [maxTypes]int32                    // of a declared type
var typeAt, typeFile, typeNumber, typeUsed [maxTypes]int32
var typeNext [maxTypes]int32
var hashType [maxHashes]int32

var members int
var mName, mType, mPlace, mTag, mScope [maxMembers]int32 // mScope: the package of a name that is not exported, otherwise 0
var mEmbedded [maxMembers]byte

var symbols, fixedSymbols, hidden int // symbols behind hidden are visible
var symName, symClass, symType, symScope, symFile, symToken, symAt, symIndex, symIota [maxSymbols]int32
var symState, symNext, symMethods, symPointer, symLarge, symPlace, symDepth [maxSymbols]int32
var symValue [maxSymbols]int
var hashSymbol [maxHashes]int32

var scope, inFile int // the present package and file

// ------ Symbols

func newSymbol(name int, class int) int {
	symbols++
	limit(symbols, maxSymbols)
	symName[symbols] = int32(name)
	symClass[symbols] = int32(class)
	symType[symbols] = 0
	symScope[symbols] = int32(scope)
	symFile[symbols] = int32(inFile)
	symToken[symbols] = int32(here)
	symNext[symbols] = 0
	symLarge[symbols] = 0
	symState[symbols] = 0
	symValue[symbols] = 0
	symDepth[symbols] = 0
	return symbols
}

func placeOf(name int, inside int) int {
	return (name*31 + inside*7919) & (maxHashes - 1)
}

func find(name int, inside int) int { // a symbol outside of functions. inside: a package, 0 for all, or maxFiles + a file for its imports
	s := int(hashSymbol[placeOf(name, inside)])
	for s != 0 && (int(symName[s]) != name || int(symScope[s]) != inside) {
		s = int(symNext[s])
	}
	return s
}

func newFixed(name int, class int, inside int) int { // or the same one if a method was there before its type
	s := find(name, inside)
	if s != 0 && int(symClass[s]) != aUnknown {
		failAt("declared twice", name)
	}
	if s == 0 {
		s = newSymbol(name, class)
		place := placeOf(name, inside)
		symScope[s] = int32(inside)
		symNext[s] = hashSymbol[place]
		hashSymbol[place] = int32(s)
	}
	symClass[s] = int32(class)
	symFile[s] = int32(inFile)
	symToken[s] = int32(here)
	return s
}

func newLocal(name int, class int, t int) int {
	s := newSymbol(name, class)
	symType[s] = int32(t)
	symDepth[s] = int32(nesting)
	symNext[s] = nSymbol[name]
	nSymbol[name] = int32(s)
	return s
}

func leaveScope(count int) { // the symbols behind this number are no longer known
	for symbols > count {
		nSymbol[int(symName[symbols])] = symNext[symbols]
		symbols--
	}
}

func lookup(name int) int {
	s := int(nSymbol[name])
	if s > hidden {
		return s
	}
	s = find(name, scope)
	if s == 0 {
		s = find(name, maxFiles+inFile)
	}
	if s == 0 && int(fOpen[inFile]) > 0 && isExported(name) {
		s = find(name, int(fOpen[inFile]))
	}
	if s == 0 {
		s = find(name, 0)
	}
	if s == 0 || int(symClass[s]) == aUnknown {
		failAt("unknown name", name)
	}
	return s
}

func isExported(name int) bool {
	c := int(characters[int(nPlace[name])])
	return c >= 'A' && c <= 'Z'
}

func scopeOf(name int) int {
	if isExported(name) {
		return 0
	}
	return scope
}

// ------ New types

func sameMembers(a int, b int, isStruct bool) bool {
	if typeMembers[a] != typeMembers[b] || typeResults[a] != typeResults[b] {
		return false
	}
	for i := 0; i < int(typeMembers[a])+int(typeResults[a]); i++ {
		m := int(typeFirst[a]) + i
		n := int(typeFirst[b]) + i
		if mType[m] != mType[n] {
			return false
		}
		if int(typeKind[a]) != tFunction && (mName[m] != mName[n] || mScope[m] != mScope[n]) {
			return false
		}
		if isStruct && (mEmbedded[m] != mEmbedded[n] || mTag[m] != mTag[n]) {
			return false
		}
	}
	return true
}

func startType(kind int, element int) int { // a candidate behind the last type
	limit(types+2, maxTypes)
	t := types + 1
	typeKind[t] = int32(kind)
	typeElement[t] = int32(element)
	typeKey[t] = 0
	typeCount[t] = 0
	typeSize[t] = 0 - 1
	typeFirst[t] = int32(members + 1)
	typeMembers[t] = 0
	typeResults[t] = 0
	typeUnder[t] = int32(t)
	typeName[t] = 0
	typeMethods[t] = 0
	return t
}

func finishType() int { // the candidate, or an older type that is the same. Then its members are forgotten
	t := types + 1
	hash := int(typeKind[t])*7 + int(typeElement[t])*31 + int(typeKey[t])*1009 + int(typeCount[t])*131 + int(typeMembers[t])*17
	count := int(typeMembers[t]) + int(typeResults[t])
	for i := 0; i < count; i++ {
		hash = hash*13 + int(mType[int(typeFirst[t])+i])
	}
	hash = hash & (maxHashes - 1)
	for other := int(hashType[hash]); other != 0; other = int(typeNext[other]) {
		if typeKind[other] == typeKind[t] && typeElement[other] == typeElement[t] && typeKey[other] == typeKey[t] &&
			typeCount[other] == typeCount[t] && sameMembers(t, other, int(typeKind[t]) == tStruct) {
			members = int(typeFirst[t]) - 1
			return other
		}
	}
	types = t
	typeNext[t] = hashType[hash]
	hashType[hash] = int32(t)
	return t
}

func newType(kind int, element int) int {
	startType(kind, element)
	return finishType()
}

func pointerTo(t int) int {
	return newType(tPointer, t)
}

func sliceOf(t int) int {
	return newType(tSlice, t)
}

func arrayOf(t int, count int) int {
	typeCount[startType(tArray, t)] = int32(count)
	return finishType()
}

func addMember(name int, t int) int {
	members++
	limit(members, maxMembers)
	mName[members] = int32(name)
	mType[members] = int32(t)
	mScope[members] = 0
	mTag[members] = 0
	mEmbedded[members] = 0
	return members
}

func declaredType(name int) int { // its content follows when it is needed
	t := startType(tNone, 0)
	types = t
	typeUnder[t] = 0
	typeName[t] = int32(name)
	typeScope[t] = int32(scope)
	typeAt[t] = int32(here)
	typeFile[t] = int32(inFile)
	return t
}

func complete(t int) { // reads the declaration of the type
	place := here
	oldScope := scope
	oldFile := inFile
	oldHidden := hidden
	scope = int(typeScope[t])
	inFile = int(typeFile[t])
	if scope != 0 && int(typeNumber[t]) == 0 { // not declared inside of a function
		hidden = symbols
	}
	goTo(int(typeAt[t]))
	typeUnder[t] = 0 - 1
	u := readType()
	kindOf(u)
	u = int(typeUnder[u])
	typeUnder[t] = int32(u)
	typeKind[t] = typeKind[u]
	typeElement[t] = typeElement[u]
	typeKey[t] = typeKey[u]
	typeCount[t] = typeCount[u]
	typeFirst[t] = typeFirst[u]
	typeMembers[t] = typeMembers[u]
	typeResults[t] = typeResults[u]
	scope = oldScope
	inFile = oldFile
	hidden = oldHidden
	goTo(place)
}

func kindOf(t int) int {
	if int(typeUnder[t]) == 0 {
		complete(t)
	}
	if int(typeUnder[t]) < 0 {
		failAt("type contains itself", int(typeName[t]))
	}
	return int(typeKind[t])
}

func elementOf(t int) int {
	kindOf(t)
	return int(typeElement[t])
}

func roundUp(n int, part int) int {
	return (n + part - 1) / part * part
}

func sizeOf(t int) int { // in bytes, and typeAlign. The places of the fields of a struct
	kind := kindOf(t)
	if int(typeSize[t]) >= 0 {
		return int(typeSize[t])
	}
	size := 0
	align := 1
	if kind == tArray {
		size = sizeOf(int(typeElement[t])) * int(typeCount[t])
		align = int(typeAlign[int(typeElement[t])])
	} else if kind == tStruct || kind == tTuple {
		last := int(typeFirst[t]) + int(typeMembers[t]) - 1
		for m := int(typeFirst[t]); m <= last; m++ {
			part := sizeOf(int(mType[m]))
			step := int(typeAlign[int(mType[m])])
			if step > align {
				align = step
			}
			size = roundUp(size, step)
			mPlace[m] = int32(size)
			size += part
		}
		size = roundUp(size, align)
	} else {
		align = 8
		size = 8
		if kind == tString || kind == tInterface {
			size = 16
		}
		if kind == tSlice {
			size = 24
		}
		if kind <= tComplex128 {
			size = int(typeSize[kind])
			align = int(typeAlign[kind])
		}
	}
	typeSize[t] = int32(size)
	typeAlign[t] = int32(align)
	return size
}

// ------ Properties

func isFree(t int) bool { // a constant or comparison without a type
	return t >= tFreeBool && t <= tNil
}

func isUnsigned(t int) bool {
	kind := kindOf(t)
	return kind >= tUint && kind <= tUintptr || kind >= tPointer && kind <= tUnsafe || kind == tBool
}

func isInteger(t int) bool {
	kind := kindOf(t)
	return kind >= tInt && kind <= tUintptr || kind == tFreeInt || kind == tFreeRune
}

func isReal(t int) bool {
	kind := kindOf(t)
	return kind == tFloat32 || kind == tFloat64 || kind == tFreeReal
}

func isComplex(t int) bool {
	kind := kindOf(t)
	return kind == tComplex64 || kind == tComplex128
}

func isText(t int) bool {
	kind := kindOf(t)
	return kind == tString || kind == tFreeText
}

func isTruth(t int) bool {
	kind := kindOf(t)
	return kind == tBool || kind == tFreeBool
}

func isInterface(t int) bool {
	return kindOf(t) == tInterface
}

func isScalar(t int) bool { // its value stands in a register
	kind := kindOf(t)
	return kind <= tFloat64 || kind == tChan || kind == tFunction || kind == tMap || kind == tPointer || kind == tUnsafe ||
		kind == tFreeBool || kind == tFreeInt || kind == tFreeRune || kind == tFreeReal
}

func isDirect(t int) bool { // an interface holds the pointer itself, of all others the address of a copy
	return kindOf(t) == tPointer
}

func pointed(t int) int { // the type behind a pointer, otherwise the type itself
	if kindOf(t) == tPointer {
		return int(typeElement[t])
	}
	return t
}

func usualType(t int) int { // of a constant without a type
	if t == tFreeBool {
		return tBool
	}
	if t == tFreeInt {
		return tInt
	}
	if t == tFreeRune {
		return tInt32
	}
	if t == tFreeReal {
		return tFloat64
	}
	if t == tFreeText {
		return tString
	}
	return t
}

// ------ Fields and methods, also those of embedded types

var pathLength int
var path [100]int // members through which the result is reached
var foundMember, foundMethod int
var foundOwner int // the type to which the result belongs

func searchMember(t int, name int, inside int, level int) bool {
	t = pointed(t)
	for m := int(typeMethods[t]); m != 0 && level == 0; m = int(symNext[m]) {
		if int(symName[m]) == name && (inside == 0 || int(symScope[m]) == inside) {
			foundMethod = m
			foundOwner = t
			return true
		}
	}
	kind := kindOf(t)
	if kind != tStruct && kind != tInterface {
		return false
	}
	last := int(typeFirst[t]) + int(typeMembers[t]) - 1
	for m := int(typeFirst[t]); m <= last; m++ {
		if level == 0 {
			if int(mName[m]) == name && int(mScope[m]) == inside {
				foundMember = m
				foundOwner = t
				return true
			}
		} else if int(mEmbedded[m]) == 1 {
			path[pathLength] = m
			pathLength++
			if searchMember(int(mType[m]), name, inside, level-1) {
				return true
			}
			pathLength--
		}
	}
	return false
}

func findMember(t int, name int, inside int) bool { // the one with the shortest path
	foundMember = 0
	foundMethod = 0
	pathLength = 0
	for level := 0; level < 8; level++ {
		if searchMember(t, name, inside, level) {
			return true
		}
	}
	return false
}

func methodType(m int) int { // of the symbol of a method or function, without the receiver
	if int(symType[m]) == 0 {
		place := here
		oldScope := scope
		oldFile := inFile
		oldHidden := hidden
		scope = int(symScope[m])
		inFile = int(symFile[m])
		hidden = symbols
		goTo(int(symToken[m]))
		if int(symClass[m]) == aMethod {
			skipBrackets()
			next()
		}
		symType[m] = int32(signature())
		scope = oldScope
		inFile = oldFile
		hidden = oldHidden
		goTo(place)
	}
	return int(symType[m])
}

func isPointerMethod(m int) bool { // the receiver is a pointer
	return int(symPointer[m]) == 1
}

// The methods that a value of the type has: those of a pointer receiver only for a pointer, or behind an embedded pointer
func hasMethod(t int, name int, inside int, wanted int) bool {
	if !findMember(t, name, inside) {
		return false
	}
	if foundMember > 0 {
		return isInterface(foundOwner) && int(mType[foundMember]) == wanted
	}
	isBehind := kindOf(t) == tPointer
	for i := 0; i < pathLength; i++ {
		isBehind = isBehind || kindOf(int(mType[path[i]])) == tPointer
	}
	if isPointerMethod(foundMethod) && !isBehind {
		return false
	}
	return methodType(foundMethod) == wanted
}

func implements(t int, wanted int) bool { // t has all methods of the interface
	if kindOf(t) == tPointer && isInterface(int(typeElement[t])) {
		return int(typeMembers[wanted]) == 0
	}
	kindOf(wanted)
	last := int(typeFirst[wanted]) + int(typeMembers[wanted]) - 1
	for m := int(typeFirst[wanted]); m <= last; m++ {
		if !hasMethod(t, int(mName[m]), int(mScope[m]), int(mType[m])) {
			return false
		}
	}
	return true
}

// ------ Types as they are written

var sName, sType [maxPlaces]int // names and types of the arguments and results that were read last, nested ones behind
var signed int

func isNamed() bool { // the arguments behind ( have names: one of them is followed by a type
	place := here
	isStart := true
	result := false
	for token != wClose {
		if isStart && isNameToken() {
			behind := nameBehind(1)
			result = result || behind != wComma && behind != wClose && behind != wPoint
		}
		isStart = token == wComma
		if token == wOpen || token == wIndex || token == wBegin {
			skipBrackets()
		} else {
			next()
		}
	}
	goTo(place)
	return result
}

var isOpen bool // the last argument of the list was ...

func readList() { // ( ... ) to sName and sType
	expect(wOpen)
	named := isNamed()
	isOpen = false
	for !take(wClose) {
		first := signed
		if named {
			for {
				limit(signed+1, maxPlaces)
				sName[signed] = takeName()
				signed++
				if !take(wComma) {
					break
				}
			}
		} else {
			sName[signed] = 0
			signed++
		}
		isLast := take(wMore)
		t := readType()
		if isLast {
			t = sliceOf(t)
		}
		isOpen = isLast
		for i := first; i < signed; i++ {
			sType[i] = t
		}
		if token != wClose {
			expect(wComma)
		}
	}
}

func signature() int { // the type of a function from its ( on
	first := signed
	readList()
	last := signed
	open := isOpen
	if token == wOpen {
		readList()
	} else if startsType() {
		limit(signed+1, maxPlaces)
		t := readType()
		sName[signed] = 0
		sType[signed] = t
		signed++
	}
	function := startType(tFunction, 0)
	typeMembers[function] = int32(last - first)
	typeResults[function] = int32(signed - last)
	typeCount[function] = int32(oneIf(open))
	for i := first; i < signed; i++ {
		addMember(0, sType[i])
	}
	signed = first
	return finishType()
}

func startsType() bool {
	return isNameToken() || token == wMultiply || token == wIndex || token == wFunc || token == wStruct || token == wInterface ||
		token == wMap || token == wChan || token == wArrow || token == wOpen
}

func readField(first int) { // adds fields to the stack of names. A field without a name has the name of its type and is negative
	if isNameToken() && nameBehind(1) != wPoint && nameBehind(1) != wSemicolon && nameBehind(1) != wEnd && int(nKind[nameBehind(1)]) != kText {
		for {
			limit(signed+1, maxPlaces)
			sName[signed] = takeName()
			signed++
			if !take(wComma) {
				break
			}
		}
		t := readType()
		for i := first; i < signed; i++ {
			sType[i] = t
		}
		return
	}
	place := here
	take(wMultiply)
	if nameBehind(1) == wPoint {
		next()
		next()
	}
	name := token
	goTo(place)
	sType[signed] = readType()
	sName[signed] = 0 - name
	signed++
}

var tags [maxPlaces]int

func structType() int {
	first := signed
	expect(wBegin)
	for !take(wEnd) {
		start := signed
		readField(start)
		tag := 0
		if int(nKind[token]) == kText {
			tag = token
			next()
		}
		for i := start; i < signed; i++ {
			tags[i] = tag
		}
		if token != wEnd {
			expect(wSemicolon)
		}
	}
	t := startType(tStruct, 0)
	typeMembers[t] = int32(signed - first)
	for i := first; i < signed; i++ {
		name := sName[i]
		if name < 0 {
			name = 0 - name
		}
		m := addMember(name, sType[i])
		mScope[m] = int32(scopeOf(name))
		mTag[m] = int32(tags[i])
		if sName[i] < 0 {
			mEmbedded[m] = 1
		}
	}
	signed = first
	return finishType()
}

func addMethod(first int, name int, t int, inside int) { // sorted by name, so that the order of the source does not count
	i := first
	for i < signed && (sName[i] < name || sName[i] == name && tags[i] < inside) {
		i++
	}
	if i < signed && sName[i] == name && tags[i] == inside {
		return
	}
	limit(signed+1, maxPlaces)
	for j := signed; j > i; j-- {
		sName[j] = sName[j-1]
		sType[j] = sType[j-1]
		tags[j] = tags[j-1]
	}
	sName[i] = name
	sType[i] = t
	tags[i] = inside
	signed++
	nTag[name] = 2 // a method that can be called through an interface
}

func interfaceType() int {
	first := signed
	expect(wBegin)
	for !take(wEnd) {
		if nameBehind(1) == wOpen {
			name := takeName()
			t := signature()
			addMethod(first, name, t, scopeOf(name))
		} else {
			t := readType()
			if !isInterface(t) {
				fail("interface expected")
			}
			for i := 0; i < int(typeMembers[t]); i++ {
				m := int(typeFirst[t]) + i
				addMethod(first, int(mName[m]), int(mType[m]), int(mScope[m]))
			}
		}
		if token != wEnd {
			expect(wSemicolon)
		}
	}
	t := startType(tInterface, 0)
	typeMembers[t] = int32(signed - first)
	for i := first; i < signed; i++ {
		mScope[addMember(sName[i], sType[i])] = int32(tags[i])
	}
	signed = first
	return finishType()
}

func typeOfSymbol(s int) int {
	if int(symClass[s]) != aType {
		failAt("no type", int(symName[s]))
	}
	return int(symType[s])
}

func namedType() int {
	s := lookup(takeName())
	if int(symClass[s]) == aPackage {
		expect(wPoint)
		if int(symValue[s]) == unsafePackage {
			expect(wPointer)
			return tUnsafe
		}
		s = symbolIn(int(symValue[s]), takeName())
	}
	return typeOfSymbol(s)
}

func symbolIn(inside int, name int) int { // of another package
	s := find(name, inside)
	if s == 0 || int(symClass[s]) == aUnknown || !isExported(name) {
		failAt("unknown name", name)
	}
	return s
}

func readType() int {
	if isNameToken() {
		return namedType()
	}
	if take(wMultiply) {
		return pointerTo(readType())
	}
	if take(wOpen) {
		t := readType()
		expect(wClose)
		return t
	}
	if take(wIndex) {
		if take(wIndexEnd) {
			return sliceOf(readType())
		}
		count := constantInt()
		expect(wIndexEnd)
		if count < 0 {
			fail("length below 0")
		}
		return arrayOf(readType(), count)
	}
	if take(wStruct) {
		return structType()
	}
	if take(wInterface) {
		return interfaceType()
	}
	if take(wFunc) {
		return signature()
	}
	if take(wMap) {
		expect(wIndex)
		key := readType()
		expect(wIndexEnd)
		element := readType()
		typeKey[startType(tMap, element)] = int32(key)
		return finishType()
	}
	if take(wArrow) {
		expect(wChan)
		return newType(tChan, readType())
	}
	if take(wChan) {
		take(wArrow)
		return newType(tChan, readType())
	}
	fail("type expected")
	return 0
}

// ------ The name of a type, to spell

func addTypeName(t int) {
	if int(typeName[t]) != 0 {
		if int(typeScope[t]) != 0 {
			addName(int(packageName[int(typeScope[t])]))
			addCharacter('.')
		}
		addName(int(typeName[t]))
		return
	}
	kind := kindOf(t)
	if kind == tPointer {
		addCharacter('*')
	} else if kind == tSlice {
		addText("[]")
	} else if kind == tArray {
		addCharacter('[')
		addNumber(int(typeCount[t]))
		addCharacter(']')
	} else if kind == tMap {
		addText("map[")
		addTypeName(int(typeKey[t]))
		addCharacter(']')
	} else if kind == tChan {
		addText("chan ")
	} else if kind == tFunction {
		addText("func")
		addMembers(t)
		return
	} else if kind == tStruct {
		addText("struct {")
		addFields(t)
		return
	} else if kind == tInterface {
		addText("interface {")
		addFields(t)
		return
	}
	addTypeName(int(typeElement[t]))
}

func addMembers(t int) { // (int, string) bool
	addCharacter('(')
	count := int(typeMembers[t])
	first := int(typeFirst[t])
	for i := 0; i < count+int(typeResults[t]); i++ {
		if i == count {
			addText(") ")
			if int(typeResults[t]) > 1 {
				addCharacter('(')
			}
		} else if i > 0 {
			addText(", ")
		}
		if i == count-1 && int(typeCount[t]) == 1 {
			addText("...")
			addTypeName(int(typeElement[int(mType[first+i])]))
		} else {
			addTypeName(int(mType[first+i]))
		}
	}
	if int(typeResults[t]) != 1 {
		addCharacter(')')
	}
}

func addFields(t int) {
	kind := kindOf(t)
	for i := 0; i < int(typeMembers[t]); i++ {
		m := int(typeFirst[t]) + i
		if i > 0 {
			addCharacter(';')
		}
		addCharacter(' ')
		if int(mEmbedded[m]) == 0 {
			addName(int(mName[m]))
			if kind == tStruct {
				addCharacter(' ')
			}
		}
		if kind == tInterface {
			addMembers(int(mType[m]))
		} else {
			addTypeName(int(mType[m]))
		}
	}
	if int(typeMembers[t]) > 0 {
		addCharacter(' ')
	}
	addCharacter('}')
}
