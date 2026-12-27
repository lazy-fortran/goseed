// Constants without a type are exact in Go. A small whole number is an int. Every other constant is the number of an entry here:
// sign * digits * 2^exponent, where the digits are a whole number of 576 bits whose highest bit is 1, or 0.
package main

const (
	digits   = 18 // of 32 bits each, the lowest first
	places   = 20 // two more for carries
	maxLarge = 100000
	maxDigit = 2000000 // maxLarge * places
	digitMax = 4294967295
)

var larges int     // entries of the present statement. They are used again after it
var keptLarges int // entries that stay, from the last one downwards
var lSign, lExponent [maxLarge]int
var lDigit [maxDigit]int
var work [100]int // digits of a product or of a dividend

func highBit() int { // the smallest int
	one := 1
	return one << 63
}

func newLarge() int {
	larges++
	limit(larges+keptLarges, maxLarge)
	lSign[larges] = 1
	lExponent[larges] = 0
	for i := 0; i < places; i++ {
		lDigit[larges*places+i] = 0
	}
	return larges
}

func keepLarge(a int) int {
	keptLarges++
	c := maxLarge - keptLarges
	limit(larges, c)
	lSign[c] = lSign[a]
	lExponent[c] = lExponent[a]
	for i := 0; i < places; i++ {
		lDigit[c*places+i] = lDigit[a*places+i]
	}
	return c
}

func isZeroLarge(a int) bool {
	return lDigit[a*places+digits-1] == 0
}

func shiftUp(place int, count int, bits int) { // the digits from place on, bits < 32
	for i := count - 1; i >= 0; i-- {
		below := 0
		if i > 0 {
			below = lDigit[place+i-1]
		}
		lDigit[place+i] = (lDigit[place+i]<<bits | below>>(32-bits)) & digitMax
	}
}

func shiftDown(place int, count int, bits int) { // any number of bits
	words := bits / 32
	bits = bits % 32
	for i := 0; i < count; i++ {
		low := 0
		high := 0
		if i+words < count {
			low = lDigit[place+i+words]
		}
		if i+words+1 < count {
			high = lDigit[place+i+words+1]
		}
		lDigit[place+i] = (low>>bits | high<<(32-bits)) & digitMax
	}
}

func normalize(a int) { // brings the highest bit that is 1 to its place
	place := a * places
	for lDigit[place+digits] != 0 {
		shiftDown(place, digits+1, 1)
		lExponent[a]++
	}
	empty := 0
	for empty < digits && lDigit[place+digits-1-empty] == 0 {
		empty++
	}
	if empty == digits {
		lExponent[a] = 0
		lSign[a] = 1
		return
	}
	if empty > 0 {
		for i := digits - 1; i >= 0; i-- {
			if i >= empty {
				lDigit[place+i] = lDigit[place+i-empty]
			} else {
				lDigit[place+i] = 0
			}
		}
		lExponent[a] -= 32 * empty
	}
	bits := 0
	for (lDigit[place+digits-1]<<bits)>>31 == 0 {
		bits++
	}
	if bits > 0 {
		shiftUp(place, digits, bits)
		lExponent[a] -= bits
	}
}

func largeOf(n int) int {
	a := newLarge()
	lSign[a] = 1
	if n < 0 {
		lSign[a] = 0 - 1
		n = 0 - n
	}
	lDigit[a*places] = n & digitMax
	lDigit[a*places+1] = (n >> 32) & digitMax
	normalize(a)
	return a
}

func copyLarge(a int) int {
	c := newLarge()
	lSign[c] = lSign[a]
	lExponent[c] = lExponent[a]
	for i := 0; i < digits; i++ {
		lDigit[c*places+i] = lDigit[a*places+i]
	}
	return c
}

func negative(a int) int {
	c := copyLarge(a)
	if !isZeroLarge(a) {
		lSign[c] = 0 - lSign[a]
	}
	return c
}

func compareDigits(a int, b int) int {
	for i := digits - 1; i >= 0; i-- {
		d := lDigit[a*places+i] - lDigit[b*places+i]
		if d != 0 {
			return d
		}
	}
	return 0
}

func compareSize(a int, b int) int { // without the signs
	if isZeroLarge(a) || isZeroLarge(b) {
		return oneIf(!isZeroLarge(a)) - oneIf(!isZeroLarge(b))
	}
	if lExponent[a] != lExponent[b] {
		return lExponent[a] - lExponent[b]
	}
	return compareDigits(a, b)
}

func compareLarge(a int, b int) int { // < 0, 0 or > 0
	if isZeroLarge(a) {
		return 0 - lSign[b]*oneIf(!isZeroLarge(b))
	}
	if lSign[a] != lSign[b] || isZeroLarge(b) {
		return lSign[a]
	}
	return lSign[a] * compareSize(a, b)
}

func addLarge(a int, b int) int {
	if compareSize(a, b) < 0 {
		c := a
		a = b
		b = c
	}
	if isZeroLarge(b) {
		return a
	}
	c := copyLarge(b)
	place := c * places
	shiftDown(place, digits, lExponent[a]-lExponent[b])
	lExponent[c] = lExponent[a]
	carry := 0
	for i := 0; i < digits; i++ {
		n := lDigit[a*places+i] + carry
		if lSign[a] == lSign[b] {
			n += lDigit[place+i]
		} else {
			n -= lDigit[place+i]
		}
		lDigit[place+i] = n & digitMax
		carry = n >> 32
	}
	lDigit[place+digits] = carry
	lSign[c] = lSign[a]
	normalize(c)
	lDigit[place+digits] = 0
	return c
}

func multiplyLarge(a int, b int) int {
	for i := 0; i < 2*digits; i++ {
		work[i] = 0
	}
	for i := 0; i < digits; i++ {
		d := lDigit[a*places+i]
		carry := 0
		for j := 0; j < digits && d > 0; j++ {
			e := lDigit[b*places+j]
			low := d*(e&65535) + work[i+j] + carry // in two parts, since the product of 32 bits each has no sign
			high := d*(e>>16) + low>>16
			work[i+j] = (high&65535)<<16 | low&65535
			carry = high >> 16
		}
		work[i+digits] = carry
	}
	c := newLarge()
	for i := 0; i < digits; i++ {
		lDigit[c*places+i] = work[digits+i]
	}
	lExponent[c] = lExponent[a] + lExponent[b] + 32*digits
	lSign[c] = lSign[a] * lSign[b]
	if work[2*digits-1]>>31 == 0 && work[2*digits-1] > 0 { // one bit is missing, it stands below
		shiftUp(c*places, digits, 1)
		lDigit[c*places] = lDigit[c*places] | work[digits-1]>>31
		lExponent[c]--
	}
	normalize(c)
	return c
}

func divideLarge(a int, b int) int {
	c := newLarge()
	if isZeroLarge(a) {
		return c
	}
	rest := copyLarge(a)
	place := rest * places
	for bit := 32*digits - 1; bit >= 0; bit-- {
		if lDigit[place+digits] > 0 || compareDigits(rest, b) >= 0 {
			carry := 0
			for i := 0; i < digits; i++ {
				n := lDigit[place+i] - lDigit[b*places+i] + carry
				lDigit[place+i] = n & digitMax
				carry = n >> 32
			}
			lDigit[place+digits] = 0
			lDigit[c*places+bit/32] = lDigit[c*places+bit/32] | 1<<(bit%32)
		}
		shiftUp(place, digits+1, 1)
	}
	lExponent[c] = lExponent[a] - lExponent[b] - 32*digits + 1
	lSign[c] = lSign[a] * lSign[b]
	normalize(c)
	return c
}

func truncated(a int) int { // the whole number toward zero
	c := copyLarge(a)
	drop := 0 - lExponent[a]
	if drop <= 0 {
		return c
	}
	place := c * places
	if drop >= 32*digits {
		drop = 32 * digits
	}
	for i := 0; i < digits; i++ {
		if drop >= 32*(i+1) {
			lDigit[place+i] = 0
		} else if drop > 32*i {
			lDigit[place+i] = lDigit[place+i] >> (drop - 32*i) << (drop - 32*i)
		}
	}
	normalize(c)
	return c
}

func isWhole(a int) bool {
	return compareLarge(a, truncated(a)) == 0
}

func lowBits(a int) int { // the lowest 64 bits of a whole number, negative ones as usual
	c := copyLarge(a)
	up := lExponent[a]
	if up >= 64 {
		return 0
	}
	if up < 0 {
		shiftDown(c*places, digits, 0-up)
		up = 0
	}
	n := (lDigit[c*places] | lDigit[c*places+1]<<32) << up
	if lSign[a] < 0 {
		return 0 - n
	}
	return n
}

func bitsOf(a int) int { // of a whole number, without the sign
	if isZeroLarge(a) {
		return 0
	}
	return lExponent[a] + 32*digits
}

func isSmall(a int) bool { // a whole number that is an int
	if bitsOf(a) == 64 && lSign[a] < 0 {
		return isWhole(a) && compareLarge(a, largeOf(highBit())) == 0
	}
	return bitsOf(a) < 64 && isWhole(a)
}

// and, or, xor, and not of whole numbers, as if they had endless many bits
func combineBits(op int, a int, b int) int {
	c := newLarge()
	carryA := 1
	carryB := 1
	carryC := 1
	x := copyLarge(a)
	y := copyLarge(b)
	if lExponent[a] > 0 || lExponent[b] > 0 {
		fail("constant too large")
	}
	shiftDown(x*places, digits, 0-lExponent[a])
	shiftDown(y*places, digits, 0-lExponent[b])
	for i := 0; i <= digits; i++ {
		d := lDigit[x*places+i]
		e := lDigit[y*places+i]
		if lSign[a] < 0 { // to the form with a complement
			d = d ^ digitMax + carryA
			carryA = d >> 32
			d = d & digitMax
		}
		if lSign[b] < 0 {
			e = e ^ digitMax + carryB
			carryB = e >> 32
			e = e & digitMax
		}
		if op == wAnd {
			d = d & e
		} else if op == wOr {
			d = d | e
		} else if op == wXor {
			d = d ^ e
		} else {
			d = d & (e ^ digitMax)
		}
		lDigit[c*places+i] = d
	}
	lSign[c] = 1
	if lDigit[c*places+digits] != 0 {
		lSign[c] = 0 - 1
		for i := 0; i <= digits; i++ {
			d := lDigit[c*places+i] ^ digitMax + carryC
			carryC = d >> 32
			lDigit[c*places+i] = d & digitMax
		}
	}
	normalize(c)
	return c
}

func rounded(a int, bits int) int { // to so many bits, the even one of two equally near
	c := copyLarge(a)
	place := c * places
	drop := 32*digits - bits
	word := (drop - 1) / 32
	half := 1 << ((drop - 1) % 32)
	isUp := lDigit[place+word]&half != 0
	rest := lDigit[place+word] & (half - 1)
	for i := 0; i < word; i++ {
		rest = rest | lDigit[place+i]
	}
	shiftDown(place, digits, drop)
	lExponent[c] += drop
	if isUp && (rest != 0 || lDigit[place]&1 == 1) {
		for i := 0; i < digits; i++ {
			lDigit[place+i]++
			if lDigit[place+i] <= digitMax {
				i = digits
			} else {
				lDigit[place+i] = 0
			}
		}
	}
	normalize(c)
	return c
}

func realBits(a int) int { // those of a float64
	if isZeroLarge(a) {
		return 0
	}
	exponent := lExponent[a] + 32*digits - 1
	bits := 53
	if exponent < 0-1022 { // a number near zero has fewer
		bits = 53 + exponent + 1022
	}
	if bits < 0 {
		return 0
	}
	c := rounded(a, bits)
	exponent = lExponent[c] + 32*digits - 1
	if exponent > 1023 {
		fail("constant too large")
	}
	place := c * places
	n := (lDigit[place+digits-1]<<32 | lDigit[place+digits-2]) >> 11 & (1<<53 - 1)
	if exponent < 0-1022 {
		n = n >> (0 - 1022 - exponent)
	} else {
		n += (exponent + 1022) << 52
	}
	if lSign[a] < 0 {
		n = n | highBit()
	}
	return n
}

func multiplySmall(a int, factor int, sum int) { // the digits as a whole number, below their upper end
	for i := 0; i < digits; i++ {
		n := lDigit[a*places+i]*factor + sum
		lDigit[a*places+i] = n & digitMax
		sum = n >> 32
	}
}

func numberOfToken(name int) int { // the entry for a number as it is written
	place := int(nPlace[name])
	end := place + int(nLength[name])
	a := newLarge()
	base := 10
	first := digitOf(int(characters[place]))
	isReal := false
	exponent := 0
	if first == 0 && place+1 < end && (int(characters[place+1]) == 'x' || int(characters[place+1]) == 'X') {
		base = 16
		place += 2
	} else {
		for i := place; i < end; i++ {
			c := int(characters[i])
			isReal = isReal || c == '.' || c == 'e' || c == 'E'
		}
		if first == 0 && !isReal {
			base = 8
		}
	}
	behind := false
	for place < end && (int(characters[place]) == '.' || digitOf(int(characters[place])) < base) {
		c := int(characters[place])
		if c == '.' {
			behind = true
		} else if lDigit[a*places+digits-1] > 0 { // enough digits
			if !behind {
				exponent++
			}
		} else {
			multiplySmall(a, base, digitOf(c))
			if behind {
				exponent--
			}
		}
		place++
	}
	if place < end && (int(characters[place]) == 'e' || int(characters[place]) == 'E') {
		place++
		minus := int(characters[place]) == '-'
		if minus || int(characters[place]) == '+' {
			place++
		}
		n := 0
		for place < end && isDigit(int(characters[place])) {
			n = n*10 + int(characters[place]) - '0'
			place++
		}
		if minus {
			n = 0 - n
		}
		exponent += n
	}
	if place < end {
		failAt("wrong number", name)
	}
	lSign[a] = 1
	normalize(a)
	if exponent == 0 {
		return a
	}
	power := largeOf(1)
	ten := largeOf(10)
	count := exponent
	if count < 0 {
		count = 0 - count
	}
	for count > 0 {
		if count&1 == 1 {
			power = multiplyLarge(power, ten)
		}
		ten = multiplyLarge(ten, ten)
		count = count >> 1
	}
	if exponent < 0 {
		return divideLarge(a, power)
	}
	return multiplyLarge(a, power)
}

func isRealToken(name int) bool {
	isHex := false
	for i := 0; i < int(nLength[name]); i++ {
		c := int(characters[int(nPlace[name])+i])
		isHex = isHex || c == 'x' || c == 'X'
		if c == '.' || !isHex && (c == 'e' || c == 'E') {
			return true
		}
	}
	return false
}
