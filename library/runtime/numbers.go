// Real numbers and division without sign, calculated with whole numbers of 64 bits. The bits of a number are those of
// IEEE 754: sign, exponent, fraction. A float32 is calculated as a float64 and rounded, which gives the same.
package runtime

const lowest = -1 << 63 // only the bit of the sign

func below(a, b int) bool { return a^lowest < b^lowest } // without sign

func divideUnsigned(a, b int) int {
	if b < 0 {
		if below(a, b) {
			return 0
		}
		return 1
	}
	if a >= 0 {
		return a / b
	}
	q := (a >> 1 & (1<<63 - 1)) / b * 2
	if !below(a-q*b, b) {
		q++
	}
	return q
}

func remainderUnsigned(a, b int) int { return a - divideUnsigned(a, b)*b }

func whether(x bool) int {
	if x {
		return 1
	}
	return 0
}

func half(n int, shift uint) int { // n / 2^shift, n >= 0. The last bit also stands for all that is lost
	if shift > 62 {
		return whether(n != 0)
	}
	return n>>shift | whether(n&(1<<shift-1) != 0)
}

// n * 2^(exponent - 62), n >= 0, rounded to a number whose fraction has these bits. most: largest exponent
func rounded(sign, exponent, n int, bits uint, most int) int {
	sign = sign * (most + 1) << bits
	if n == 0 {
		return sign
	}
	for n < 1<<62 {
		n *= 2
		exponent--
	}
	exponent += most / 2
	if exponent < 1 {
		n = half(n, uint(1-exponent))
		exponent = 1
	}
	drop := 62 - bits
	middle := 1 << (drop - 1)
	low := n & (1<<drop - 1)
	n = n >> drop
	if low > middle || low == middle && n&1 == 1 {
		n++
	}
	if exponent < most {
		n += (exponent - 1) << bits
	}
	if exponent >= most || n > most<<bits {
		n = most << bits
	}
	return n | sign
}

func newReal(sign, exponent, n int) int { return rounded(sign, exponent, n, 52, 2047) }

const infinite = 2047 << 52

func signOf(x int) int     { return whether(x < 0) }
func size(x int) int       { return x & (1<<63 - 1) }
func isUnknown(x int) bool { return size(x) > infinite } // not a number
func isSpecial(x int) bool { return size(x) >= infinite }

func open(x int) (n, exponent int) { // the number is n * 2^exponent, 2^52 <= n < 2^53 or 0
	exponent = x >> 52 & 2047
	n = x & (1<<52 - 1)
	if exponent > 0 {
		n += 1 << 52
	} else {
		exponent = 1
	}
	exponent -= 1075
	for n != 0 && n < 1<<52 {
		n *= 2
		exponent--
	}
	return
}

func realAdd(a, b int) int {
	if isSpecial(a) || isSpecial(b) {
		if isUnknown(a) {
			return a
		}
		if isUnknown(b) {
			return b
		}
		if !isSpecial(b) {
			return a
		}
		if !isSpecial(a) || a == b {
			return b
		}
		return infinite + 1
	}
	m, e := open(a)
	n, f := open(b)
	m <<= 9
	n <<= 9
	if m == 0 {
		e = f
	}
	if n == 0 {
		f = e
	}
	if e < f {
		m = half(m, uint(f-e))
		e = f
	} else {
		n = half(n, uint(e-f))
	}
	if a < 0 {
		m = -m
	}
	if b < 0 {
		n = -n
	}
	sum := m + n
	if sum < 0 {
		return newReal(1, e+53, -sum)
	}
	return newReal(whether(sum == 0 && a < 0 && b < 0), e+53, sum)
}

func realSubtract(a, b int) int { return realAdd(a, b^lowest) }

func realMultiply(a, b int) int {
	sign := signOf(a ^ b)
	if isUnknown(a) {
		return a
	}
	if isUnknown(b) {
		return b
	}
	if isSpecial(a) || isSpecial(b) {
		if size(a) == 0 || size(b) == 0 {
			return infinite + 1
		}
		return infinite | sign<<63
	}
	m, e := open(a)
	n, f := open(b)
	const part = 1 << 26
	middle := (m/part)*(n%part) + (m%part)*(n/part)
	low := (middle%part)*part + (m%part)*(n%part)
	high := (m/part)*(n/part) + middle/part + low>>52
	low &= 1<<52 - 1 // the product is high * 2^52 + low
	return newReal(sign, e+f+106, high<<8|half(low, 44))
}

func realDivide(a, b int) int {
	sign := signOf(a^b) << 63
	if isUnknown(a) {
		return a
	}
	if isUnknown(b) {
		return b
	}
	if isSpecial(a) && isSpecial(b) || size(a) == 0 && size(b) == 0 {
		return infinite + 1
	}
	if isSpecial(a) || size(b) == 0 {
		return infinite | sign
	}
	if isSpecial(b) {
		return sign
	}
	m, e := open(a)
	n, f := open(b)
	q := 0
	for i := 0; i < 62; i++ {
		q *= 2
		if m >= n {
			q++
			m -= n
		}
		m *= 2
	}
	return newReal(signOf(a^b), e-f+1, q|whether(m != 0))
}

func ordered(x int) int { // whole numbers in the same order
	if x < 0 {
		return lowest - x
	}
	return x
}

func areKnown(a, b int) bool      { return !isUnknown(a) && !isUnknown(b) }
func realLess(a, b int) bool      { return areKnown(a, b) && ordered(a) < ordered(b) }
func realLessEqual(a, b int) bool { return areKnown(a, b) && ordered(a) <= ordered(b) }
func realEqual(a, b int) bool     { return areKnown(a, b) && ordered(a) == ordered(b) }

func realFromUnsigned(n int) int {
	if n < 0 {
		return newReal(0, 63, half(n^lowest, 1)|1<<62)
	}
	return newReal(0, 62, n)
}

func realFromWhole(n int) int {
	if n < 0 {
		return realFromUnsigned(-n) | lowest
	}
	return realFromUnsigned(n)
}

func realToWhole(x int) int { // toward zero
	n, exponent := open(x)
	if exponent > 10 {
		return lowest
	}
	if exponent >= 0 {
		n <<= uint(exponent)
	} else {
		n >>= uint(-exponent)
	}
	if x < 0 {
		return -n
	}
	return n
}

func realToUnsigned(x int) int {
	limit := realFromUnsigned(lowest)
	if x < limit {
		return realToWhole(x)
	}
	return realToWhole(realSubtract(x, limit)) ^ lowest
}

func realFromSingle(x int) int {
	sign := x >> 31 & 1
	exponent := x >> 23 & 255
	n := x & (1<<23 - 1)
	if exponent == 255 {
		return infinite | sign<<63 | n<<29
	}
	if exponent == 0 {
		return newReal(sign, 62-149, n)
	}
	return newReal(sign, exponent+62-150, n+1<<23)
}

func realToSingle(x int) int {
	if isUnknown(x) {
		return 255<<23 | x>>29&(1<<23-1) | 1<<22 | signOf(x)<<31
	}
	n, exponent := open(x)
	return rounded(signOf(x), exponent+62, n, 23, 255)
}

func realRound(x int) int { return realFromSingle(realToSingle(x)) }
