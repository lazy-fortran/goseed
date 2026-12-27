// G3: translates Go 1.4 without goroutines to A2. Written in the Go of G2.
//
// Input: one file, or a tar archive whose first file holds the commands: -I FOLDER for a place of packages, -D TAG for a word of the
// build constraints, and the folder of the main package. This file: input, names and tokens.
package main

const (
	maxSource     = 32000000
	maxCharacters = 12000000
	maxNames      = 400000
	maxHashes     = 65536
	maxTokens     = 4000000
	maxFiles      = 4000
	maxSpell      = 300000
)

const ( // kinds of names, that is of tokens
	kNone = iota
	kName
	kNumber
	kText      // its characters without quotes
	kCharacter // its number in decimal digits
	kOther
)

const ( // words in the order of enterWords in main
	wNone = iota
	wOpen
	wClose
	wIndex
	wIndexEnd
	wBegin
	wEnd
	wComma
	wSemicolon
	wColon
	wPoint
	wMore
	wNot
	wArrow
	wIncrease
	wDecrease
	wMultiply // operators, those with = behind them in the same order
	wDivide
	wRemainder
	wAnd
	wAndNot
	wLeft
	wRight
	wAdd
	wSubtract
	wOr
	wXor
	wEqual
	wNotEqual
	wLess
	wLessEqual
	wGreater
	wGreaterEqual
	wBoth
	wEither
	wAssign
	wDefine
	wAssignMultiply
	wAssignDivide
	wAssignRemainder
	wAssignAnd
	wAssignAndNot
	wAssignLeft
	wAssignRight
	wAssignAdd
	wAssignSubtract
	wAssignOr
	wAssignXor
	wBreak // keywords
	wCase
	wChan
	wConst
	wContinue
	wDefault
	wDefer
	wElse
	wFallthrough
	wFor
	wFunc
	wGo
	wGoto
	wIf
	wImport
	wInterface
	wMap
	wPackage
	wRange
	wReturn
	wSelect
	wStruct
	wSwitch
	wType
	wVar
	wBool // types in the order of their numbers
	wInt
	wInt8
	wInt16
	wInt32
	wInt64
	wUint
	wUint8
	wUint16
	wUint32
	wUint64
	wUintptr
	wFloat32
	wFloat64
	wComplex64
	wComplex128
	wString
	wByte
	wRune
	wErrorType
	wTrue // constants
	wFalse
	wIota
	wNil
	wAppend // functions
	wCap
	wClosing
	wComplex
	wCopy
	wDelete
	wImag
	wLen
	wMake
	wNew
	wPanic
	wPrint
	wPrintln
	wReal
	wRecover
	wSizeof
	wOffsetof
	wAlignof
	wBlank // other names with a meaning
	wInit
	wMain
	wUnsafe
	wRuntime
	wPointer
	wError
	wGetByte
	wPutByte
	wPutErrorByte
	wStop
	wRealAdd // functions of our package runtime
	wRealSubtract
	wRealMultiply
	wRealDivide
	wRealLess
	wRealLessEqual
	wRealEqual
	wRealFromWhole
	wRealFromUnsigned
	wRealToWhole
	wRealToUnsigned
	wRealRound
	wRealFromSingle
	wRealToSingle
	wDivideUnsigned
	wRemainderUnsigned
	wJoinText
	wCompareText
	wEqualValues
	wEqualInterfaces
	wTextOfBytes
	wBytesOfText
	wTextOfRunes
	wRunesOfText
	wTextOfRune
	wDecodeRune
	wGrowSlice
	wMakeSlice
	wAppendSlice
	wCopySlice
	wNewMap
	wMapFind
	wMapPlace
	wMapDelete
	wMapNext
	wMapKey
	wMapValue
	wMapLength
	wIsType
	wNeedType
	wImplements
	wNeedMethods
	wPanicValue
	wRecoverValue
	wPrintText
	wPrintWhole
	wPrintUnsigned
	wPrintReal
	wPrintTruth
	wPrintPointer
	wPrintInterface
	wFinish
	wLast
)

var source [maxSource]byte
var length int

var characters [maxCharacters]byte
var characterCount, names int
var nPlace, nLength, nNext, nKind, nSymbol, nTag [maxNames]int32
var hashName [maxHashes]int32
var spell [maxSpell]byte
var spellLength int

var files, file int
var fPlace, fEnd, fName, fFirst, fPackage, fOpen [maxFiles]int32 // fFirst: its first token, fOpen: package imported as .

var tokens int
var tName, tLine [maxTokens]int32
var here, token int // the present token: its place and its name

var scanAt, scanEnd, scanLine int // while the tokens of a file are read

// ------ Errors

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

func sayName(name int) {
	for i := 0; i < int(nLength[name]); i++ {
		put_error_byte(int(characters[int(nPlace[name])+i]))
	}
}

func failAt(s string, name int) {
	line := scanLine
	f := file
	if scanLine == 0 { // not while tokens are read
		line = int(tLine[here])
		f = 1
		for i := 1; i <= files; i++ { // the last one that begins before this token
			if int(fFirst[i]) <= here && int(fFirst[i]) > int(fFirst[f]) {
				f = i
			}
		}
	}
	sayName(int(fName[f]))
	put_error_byte(':')
	sayNumber(line)
	say(": ")
	say(s)
	if name > 0 {
		say(": ")
		sayName(name)
	}
	put_error_byte(10)
	stop(1)
}

func fail(s string) {
	failAt(s, token)
}

func limit(n int, most int) {
	if n >= most {
		fail("program too large")
	}
}

// ------ Names

func addCharacter(c int) {
	limit(spellLength, maxSpell)
	spell[spellLength] = byte(c)
	spellLength++
}

func addText(s string) {
	for i := 0; i < len(s); i++ {
		addCharacter(int(s[i]))
	}
}

func addName(name int) {
	for i := 0; i < int(nLength[name]); i++ {
		addCharacter(int(characters[int(nPlace[name])+i]))
	}
}

func byteOf(s string, i int) int {
	return int(s[i])
}

func addNumber(n int) {
	if n < 0 {
		addCharacter('-')
		n = 0 - n
	}
	if n > 9 {
		addNumber(n / 10)
	}
	addCharacter('0' + n%10)
}

func hashOfSpell() int {
	hash := 0
	for i := 0; i < spellLength; i++ {
		hash = (hash*31 + int(spell[i])) & (maxHashes - 1)
	}
	return hash
}

func isSpelled(name int) bool {
	if int(nLength[name]) != spellLength {
		return false
	}
	place := int(nPlace[name])
	for i := 0; i < spellLength; i++ {
		if characters[place+i] != spell[i] {
			return false
		}
	}
	return true
}

func knownName(kind int) int { // the name in spell if there is one, otherwise 0
	name := int(hashName[hashOfSpell()])
	for name != 0 {
		if int(nKind[name]) == kind && isSpelled(name) {
			return name
		}
		name = int(nNext[name])
	}
	return 0
}

func newName(kind int) int { // the same number for the same spelling and kind. spell is empty afterwards
	name := knownName(kind)
	if name == 0 {
		hash := hashOfSpell()
		names++
		limit(names, maxNames)
		limit(characterCount+spellLength, maxCharacters)
		name = names
		nKind[name] = int32(kind)
		nPlace[name] = int32(characterCount)
		nLength[name] = int32(spellLength)
		nNext[name] = hashName[hash]
		hashName[hash] = int32(name)
		for i := 0; i < spellLength; i++ {
			characters[characterCount+i] = spell[i]
		}
		characterCount += spellLength
	}
	spellLength = 0
	return name
}

func enterWords(s string, kind int) { // a blank behind each
	for i := 0; i < len(s); i++ {
		if int(s[i]) == ' ' {
			newName(kind)
		} else {
			addCharacter(int(s[i]))
		}
	}
}

// ------ Tokens

func isLetter(c int) bool { // letters beyond ASCII too
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c >= 128
}

func isDigit(c int) bool {
	return c >= '0' && c <= '9'
}

func character(i int) int { // of the file, 0 behind its end
	if scanAt+i >= scanEnd {
		return 0
	}
	return int(source[scanAt+i])
}

func digitOf(c int) int { // 0 to 15, or 99
	if isDigit(c) {
		return c - '0'
	}
	if c >= 'a' && c <= 'f' {
		return c - 'a' + 10
	}
	if c >= 'A' && c <= 'F' {
		return c - 'A' + 10
	}
	return 99
}

func addRune(c int) { // in UTF-8
	if c < 128 {
		addCharacter(c)
	} else if c < 2048 {
		addCharacter(192 + c>>6)
		addCharacter(128 + c&63)
	} else if c < 65536 {
		addCharacter(224 + c>>12)
		addCharacter(128 + (c>>6)&63)
		addCharacter(128 + c&63)
	} else {
		addCharacter(240 + c>>18)
		addCharacter(128 + (c>>12)&63)
		addCharacter(128 + (c>>6)&63)
		addCharacter(128 + c&63)
	}
}

func scanDigits(base int, count int) int {
	n := 0
	for i := 0; i < count; i++ {
		if digitOf(character(0)) >= base {
			failAt("wrong escape", 0)
		}
		n = n*base + digitOf(character(0))
		scanAt++
	}
	return n
}

var isByte bool // the last escape gave a byte and not a character

func scanEscape() int { // behind the \
	c := character(0)
	scanAt++
	isByte = false
	if c == 'x' {
		isByte = true
		return scanDigits(16, 2)
	}
	if c >= '0' && c <= '7' {
		isByte = true
		scanAt--
		return scanDigits(8, 3)
	}
	if c == 'u' {
		return scanDigits(16, 4)
	}
	if c == 'U' {
		return scanDigits(16, 8)
	}
	for i := 0; i < 7; i++ {
		if byteOf("abtnvfr", i) == c {
			return 7 + i
		}
	}
	return c
}

func oneIf(condition bool) int {
	if condition {
		return 1
	}
	return 0
}

func scanText(quote int) int {
	scanAt++
	for character(0) != quote {
		c := character(0)
		if scanAt >= scanEnd || c == 10 && quote != '`' {
			failAt("quote is missing", 0)
		}
		scanAt++
		if c == 10 {
			scanLine++
		}
		if c == '\\' && quote != '`' {
			c = scanEscape()
			if isByte {
				addCharacter(c)
			} else {
				addRune(c)
			}
		} else if c != 13 || quote != '`' {
			addCharacter(c)
		}
	}
	scanAt++
	return newName(kText)
}

func scanCharacter() int {
	scanAt++
	c := character(0)
	scanAt++
	if c == '\\' {
		c = scanEscape()
	} else if c >= 128 { // UTF-8
		more := oneIf(c >= 192) + oneIf(c >= 224) + oneIf(c >= 240)
		c = c & (63 >> more)
		for more > 0 {
			c = c<<6 + character(0)&63
			scanAt++
			more--
		}
	}
	if character(0) != '\'' {
		failAt("quote is missing", 0)
	}
	scanAt++
	addNumber(c)
	return newName(kCharacter)
}

func scanNumber() int {
	isHex := character(0) == '0' && (character(1) == 'x' || character(1) == 'X')
	last := 0
	for isLetter(character(0)) || isDigit(character(0)) || character(0) == '.' ||
		!isHex && (last == 'e' || last == 'E') && (character(0) == '+' || character(0) == '-') {
		last = character(0)
		addCharacter(last)
		scanAt++
	}
	return newName(kNumber)
}

func scanOther() int { // the longest operator
	addCharacter(character(0))
	scanAt++
	if int(spell[0]) == '.' && character(0) == '.' && character(1) == '.' {
		addText("..")
		scanAt += 2
	}
	for {
		addCharacter(character(0))
		if knownName(kOther) == 0 {
			spellLength--
			name := knownName(kOther)
			spellLength = 0
			if name == 0 {
				failAt("unknown character", 0)
			}
			return name
		}
		scanAt++
	}
}

func scanName() int {
	for isLetter(character(0)) || isDigit(character(0)) {
		addCharacter(character(0))
		scanAt++
	}
	return newName(kName)
}

func endsStatement(name int) bool { // a line that ends with this token ends a statement
	kind := int(nKind[name])
	if kind == kOther {
		return name == wClose || name == wIndexEnd || name == wEnd || name == wIncrease || name == wDecrease
	}
	return name < wBreak || name > wVar || name == wBreak || name == wContinue || name == wFallthrough || name == wReturn
}

func skipComment() bool { // from /* to */. True if it has more than one line
	first := scanLine
	scanAt += 2
	for character(0) != '*' || character(1) != '/' {
		if character(0) == 10 {
			scanLine++
		}
		if scanAt >= scanEnd {
			failAt("comment does not end", 0)
		}
		scanAt++
	}
	scanAt += 2
	return scanLine > first
}

func newToken(name int) {
	limit(tokens+2, maxTokens)
	tName[tokens] = int32(name)
	tLine[tokens] = int32(scanLine)
	tokens++
}

func readTokens(f int) {
	file = f
	scanAt = int(fPlace[f])
	scanEnd = int(fEnd[f])
	scanLine = 1
	fFirst[f] = int32(tokens)
	last := 0
	for scanAt < scanEnd {
		c := character(0)
		isEnd := c == 10
		if c == '/' && character(1) == '/' {
			for scanAt < scanEnd && character(0) != 10 {
				scanAt++
			}
		} else if c == '/' && character(1) == '*' {
			isEnd = skipComment()
		} else if c == 10 || c == ' ' || c == 9 || c == 13 {
			scanAt++
		} else {
			if isLetter(c) {
				last = scanName()
			} else if isDigit(c) || c == '.' && isDigit(character(1)) {
				last = scanNumber()
			} else if c == '"' || c == '`' {
				last = scanText(c)
			} else if c == '\'' {
				last = scanCharacter()
			} else {
				last = scanOther()
			}
			newToken(last)
		}
		if isEnd && last > 0 && endsStatement(last) {
			newToken(wSemicolon)
			last = 0
		}
		if c == 10 {
			scanLine++
		}
	}
	if last > 0 && endsStatement(last) {
		newToken(wSemicolon)
	}
	newToken(0)
	scanLine = 0
}

func goTo(place int) {
	here = place
	token = int(tName[here])
}

func next() {
	here++
	token = int(tName[here])
}

func nameBehind(count int) int { // the token that follows after so many
	return int(tName[here+count])
}

func take(name int) bool { // true if it stood here
	if token != name {
		return false
	}
	next()
	return true
}

func expect(name int) {
	if !take(name) {
		sayName(name)
		say(" expected, ")
		fail("found")
	}
}

func isNameToken() bool {
	return int(nKind[token]) == kName && (token < wBreak || token > wVar)
}

func takeName() int {
	name := token
	if !isNameToken() {
		fail("name expected")
	}
	next()
	return name
}

func skipBrackets() { // behind the closing one that belongs to the opening one here
	depth := 0
	for {
		if token == wOpen || token == wIndex || token == wBegin {
			depth++
		}
		if token == wClose || token == wIndexEnd || token == wEnd {
			depth--
		}
		if token == 0 {
			fail("bracket is not closed")
		}
		next()
		if depth == 0 {
			return
		}
	}
}

// ------ Files

func newFile(place int, end int) { // its name is in spell
	files++
	limit(files, maxFiles)
	fPlace[files] = int32(place)
	fEnd[files] = int32(end)
	fName[files] = int32(newName(kName))
}

func octal(place int) int {
	n := 0
	for digitOf(int(source[place])) < 8 {
		n = n*8 + int(source[place]) - '0'
		place++
	}
	return n
}

func readInput() { // fills the files
	c := get_byte()
	for c >= 0 {
		limit(length+1000, maxSource)
		source[length] = byte(c)
		length++
		c = get_byte()
	}
	isArchive := length > 512
	for i := 0; i < 5; i++ {
		isArchive = isArchive && int(source[257+i]) == byteOf("ustar", i)
	}
	if !isArchive {
		addText("input")
		newFile(0, length)
		return
	}
	at := 0
	for at+512 <= length && int(source[at]) != 0 {
		size := octal(at + 124)
		for i := at + 345; i < at+500 && int(source[i]) != 0; i++ { // the front of a long name
			addCharacter(int(source[i]))
		}
		if spellLength > 0 {
			addCharacter('/')
		}
		for i := at; i < at+100 && int(source[i]) != 0; i++ {
			addCharacter(int(source[i]))
		}
		if int(source[at+156]) == '0' || int(source[at+156]) == 0 {
			newFile(at+512, at+512+size)
		} else {
			spellLength = 0
		}
		at += 512 + (size+511)/512*512
	}
}

// The words of a line "// +build": blanks mean or, commas mean and, ! means not
func isWanted() bool {
	wanted := false
	for character(0) != 10 && character(0) != 0 {
		for character(0) == ' ' {
			scanAt++
		}
		all := true
		for character(0) > ' ' {
			not := character(0) == '!'
			if not {
				scanAt++
			}
			for character(0) > ' ' && character(0) != ',' {
				addCharacter(character(0))
				scanAt++
			}
			tag := newName(kName)
			if (int(nTag[tag]) == 1) == not {
				all = false
			}
			if character(0) == ',' {
				scanAt++
			}
		}
		wanted = wanted || all
	}
	return wanted
}

func isSystemWord() bool { // the word in spell names an operating system or processor
	name := newName(kName)
	return name > wLast && name <= systemWords && int(nTag[name]) == 0
}

var systemWords int // the last one

// The end of the name of a file, as in exec_linux_arm.go, and the lines "// +build" in front of the package decide
func belongs(f int) bool {
	name := int(fName[f])
	place := int(nPlace[name])
	end := place + int(nLength[name]) - 3
	if end <= place || int(characters[end]) != '.' || int(characters[end+1]) != 'g' || int(characters[end+2]) != 'o' {
		return false
	}
	start := end
	for start > place && int(characters[start-1]) != '/' {
		start--
	}
	for start < end && int(characters[start]) != '_' {
		start++
	}
	for start < end {
		start++
		for start < end && int(characters[start]) != '_' {
			addCharacter(int(characters[start]))
			start++
		}
		if isSystemWord() {
			return false
		}
	}
	scanAt = int(fPlace[f])
	scanEnd = int(fEnd[f])
	for scanAt < scanEnd {
		if character(0) == '/' && character(1) == '/' {
			scanAt += 2
			for character(0) == ' ' {
				scanAt++
			}
			isBuild := true
			for i := 0; i < 7; i++ {
				isBuild = isBuild && character(i) == byteOf("+build ", i)
			}
			if isBuild {
				scanAt += 7
				if !isWanted() {
					return false
				}
			}
			for scanAt < scanEnd && character(0) != 10 {
				scanAt++
			}
		} else if character(0) == '/' && character(1) == '*' {
			skipComment()
		} else if character(0) > ' ' {
			return true
		} else {
			scanAt++
		}
	}
	return true
}
