// Equality of values and maps
package memory

type failure string // a runtime.Error

func (f failure) Error() string { return string(f) }
func (f failure) RuntimeError() {}

func Fail(s string) { panic(failure(s)) }

func EqualInterfaces(a, b interface{}) bool {
	p, q := Opened(&a), Opened(&b)
	if p.Of != q.Of {
		return false
	}
	return p.Of == nil || EqualValues(ValueOf(p), ValueOf(q), p.Of)
}

func equalBytes(p, q Pointer, bytes int) bool {
	i := 0
	for ; i+8 <= bytes; i += 8 {
		if IntAt(p, i) != IntAt(q, i) {
			return false
		}
	}
	for ; i < bytes; i++ {
		if ByteAt(p, i) != ByteAt(q, i) {
			return false
		}
	}
	return true
}

func EqualValues(p, q, t Pointer) bool {
	switch kind := HalfAt(t, TypeKind); kind {
	case KindString:
		return *(*string)(p) == *(*string)(q)
	case KindInterface:
		return EqualInterfaces(*(*interface{})(p), *(*interface{})(q))
	case KindFloat32:
		return *(*float32)(p) == *(*float32)(q)
	case KindFloat64:
		return *(*float64)(p) == *(*float64)(q)
	case KindComplex64:
		return *(*float32)(p) == *(*float32)(q) && *(*float32)(At(p, 4)) == *(*float32)(At(q, 4))
	case KindComplex128:
		return *(*float64)(p) == *(*float64)(q) && *(*float64)(At(p, 8)) == *(*float64)(At(q, 8))
	case KindArray:
		element := To(t, TypeElement)
		size := HalfAt(element, TypeSize)
		for i := 0; i < HalfAt(t, TypeCount); i++ {
			if !EqualValues(At(p, i*size), At(q, i*size), element) {
				return false
			}
		}
		return true
	case KindStruct:
		for i := 0; i < HalfAt(t, TypeFields); i++ {
			part, place := Field(t, i)
			if !EqualValues(At(p, place), At(q, place), part) {
				return false
			}
		}
		return true
	case KindFunc, KindMap, KindSlice:
		Fail("runtime error: comparing uncomparable type " + NameOf(t))
	}
	return equalBytes(p, q, HalfAt(t, TypeSize))
}

// ------ Maps: entries in the order in which they came, and a table with their numbers by the remainder of a hash value. An entry
// has its hash value or -1 if it was deleted, the key and the value

type Table struct {
	of               Pointer // type of the map
	key              Pointer // type of the keys
	valuePlace, size int     // of an entry
	count            int     // of the entries that are not deleted
	entries          Pointer
	used, room       int
	numbers          []int32 // 0: empty, otherwise the entry + 1
}

func NewMap(t Pointer) *Table {
	m := &Table{of: t, key: To(t, TypeKey)}
	m.valuePlace = 8 + (HalfAt(m.key, TypeSize)+7)&^7
	m.size = m.valuePlace + (HalfAt(To(t, TypeElement), TypeSize)+7)&^7
	return m
}

func mixed(h, n int) int {
	h = (h ^ n) * 0x2545f4914f6cdd1d
	return h ^ h>>32&(1<<32-1)
}

func hashText(s string, h int) int {
	for i := 0; i < len(s); i++ {
		h = (h ^ int(s[i])) * 0x100000001b3
	}
	return mixed(h, len(s))
}

func hashOf(p, t Pointer, h int) int {
	size := HalfAt(t, TypeSize)
	switch kind := HalfAt(t, TypeKind); kind {
	case KindString:
		return hashText(*(*string)(p), h)
	case KindInterface:
		x := (*Content)(p)
		if x.Of == nil {
			return h
		}
		return hashOf(ValueOf(x), x.Of, h)
	case KindFloat32:
		return mixed(h, int(*(*float32)(p)))
	case KindFloat64:
		return mixed(h, int(*(*float64)(p)))
	case KindComplex64, KindComplex128:
		return h
	case KindArray:
		element := To(t, TypeElement)
		size = HalfAt(element, TypeSize)
		for i := 0; i < HalfAt(t, TypeCount); i++ {
			h = hashOf(At(p, i*size), element, h)
		}
		return h
	case KindStruct:
		for i := 0; i < HalfAt(t, TypeFields); i++ {
			part, place := Field(t, i)
			h = hashOf(At(p, place), part, h)
		}
		return h
	case KindFunc, KindMap, KindSlice:
		Fail("runtime error: hash of unhashable type " + NameOf(t))
	}
	if size == 8 {
		return mixed(h, IntAt(p, 0))
	}
	n := 0
	for i := 0; i < size; i++ {
		n = n<<8 | int(ByteAt(p, i))
	}
	return mixed(h, n)
}

func (m *Table) entry(i int) Pointer { return At(m.entries, i*m.size) }

func (m *Table) find(key Pointer, hash int) Pointer {
	mask := len(m.numbers) - 1
	for i := hash & mask; ; i = (i + 1) & mask {
		n := int(m.numbers[i])
		if n == 0 {
			return nil
		}
		e := m.entry(n - 1)
		if IntAt(e, 0) == hash && EqualValues(At(e, 8), key, m.key) {
			return e
		}
	}
}

func (m *Table) enter(hash, number int) {
	mask := len(m.numbers) - 1
	i := hash & mask
	for m.numbers[i] != 0 {
		i = (i + 1) & mask
	}
	m.numbers[i] = int32(number + 1)
}

func (m *Table) hash(key Pointer) int { return hashOf(key, m.key, 1234567) & (1<<62 - 1) }

func (m *Table) Find(key Pointer) Pointer {
	if m == nil || m.count == 0 {
		return nil
	}
	e := m.find(key, m.hash(key))
	if e == nil {
		return nil
	}
	return At(e, m.valuePlace)
}

func (m *Table) Place(key Pointer) Pointer {
	if m == nil {
		Fail("assignment to entry in nil map")
	}
	hash := m.hash(key)
	if m.used > 0 {
		if e := m.find(key, hash); e != nil {
			return At(e, m.valuePlace)
		}
	}
	if m.used == m.room {
		m.room = 2*m.room + 8
		entries := Space(m.room * m.size)
		Move(entries, m.entries, m.used*m.size)
		m.entries = entries
		m.numbers = make([]int32, roomFor(m.room))
		for i := 0; i < m.used; i++ {
			if h := IntAt(m.entry(i), 0); h >= 0 {
				m.enter(h, i)
			}
		}
	}
	e := m.entry(m.used)
	*(*int)(e) = hash
	Move(At(e, 8), key, HalfAt(m.key, TypeSize))
	m.enter(hash, m.used)
	m.used++
	m.count++
	return At(e, m.valuePlace)
}

func roomFor(entries int) int { // a power of 2, at least twice as large
	n := 16
	for n < 2*entries {
		n *= 2
	}
	return n
}

func (m *Table) Delete(key Pointer) {
	if m == nil || m.count == 0 {
		return
	}
	if e := m.find(key, m.hash(key)); e != nil {
		*(*int)(e) = -1
		m.count--
	}
}

func (m *Table) Next(position int) int { // the first entry from this one on, -1 if there is none
	if m != nil {
		for ; position < m.used; position++ {
			if IntAt(m.entry(position), 0) >= 0 {
				return position
			}
		}
	}
	return -1
}

func (m *Table) Key(position int) Pointer   { return At(m.entry(position), 8) }
func (m *Table) Value(position int) Pointer { return At(m.entry(position), m.valuePlace) }

func (m *Table) Len() int {
	if m == nil {
		return 0
	}
	return m.count
}
