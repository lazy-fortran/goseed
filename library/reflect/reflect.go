// The part of the package reflect that fmt, encoding/binary and flag need. Calls of methods and functions are missing
package reflect

import (
	. "memory"
	"strconv"
)

type Kind uint

const (
	Invalid Kind = iota
	Bool
	Int
	Int8
	Int16
	Int32
	Int64
	Uint
	Uint8
	Uint16
	Uint32
	Uint64
	Uintptr
	Float32
	Float64
	Complex64
	Complex128
	Array
	Chan
	Func
	Interface
	Map
	Ptr
	Slice
	String
	Struct
	UnsafePointer
)

var kindNames = [...]string{"invalid", "bool", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64",
	"uintptr", "float32", "float64", "complex64", "complex128", "array", "chan", "func", "interface", "map", "ptr", "slice", "string",
	"struct", "unsafe.Pointer"}

func (k Kind) String() string { return kindNames[k] }

// ------ Types: the address of the description

type Type interface {
	Name() string
	String() string
	Kind() Kind
	Size() uintptr
	Bits() int
	Align() int
	Elem() Type
	Key() Type
	Len() int
	NumField() int
	Field(i int) StructField
	NumMethod() int
	PkgPath() string
}

type StructTag string

func (tag StructTag) Get(key string) string { // of a tag like key:"value" other:"value"
	s := string(tag)
	for {
		for s != "" && s[0] == ' ' {
			s = s[1:]
		}
		i := 0
		for i < len(s) && s[i] != ':' {
			i++
		}
		if i+1 >= len(s) || s[i+1] != '"' {
			return ""
		}
		j := i + 2
		for j < len(s) && s[j] != '"' {
			if s[j] == '\\' {
				j++
			}
			j++
		}
		if j >= len(s) {
			return ""
		}
		if s[:i] == key {
			value, _ := strconv.Unquote(s[i+1 : j+1])
			return value
		}
		s = s[j+1:]
	}
}

type StructField struct {
	Name, PkgPath string
	Type          Type
	Tag           StructTag
	Offset        uintptr
	Index         []int
	Anonymous     bool
}

type description struct{ kind int32 }

func typeAt(p Pointer) Type { return (*description)(p) }

func (t *description) at() Pointer    { return Pointer(t) }
func (t *description) Kind() Kind     { return Kind(t.kind) }
func (t *description) Size() uintptr  { return uintptr(HalfAt(t.at(), TypeSize)) }
func (t *description) Bits() int      { return 8 * int(t.Size()) }
func (t *description) Align() int     { return HalfAt(t.at(), TypeSize+4) }
func (t *description) Len() int       { return HalfAt(t.at(), TypeCount) }
func (t *description) String() string { return NameOf(t.at()) }
func (t *description) Elem() Type     { return typeAt(To(t.at(), TypeElement)) }
func (t *description) Key() Type      { return typeAt(To(t.at(), TypeKey)) }
func (t *description) NumField() int  { return HalfAt(t.at(), TypeFields) }
func (t *description) NumMethod() int {
	if t.Kind() == Interface {
		return t.NumField()
	}
	return HalfAt(t.at(), TypeMethods)
}

func (t *description) parts() (string, string) { // package and name of a declared type
	s := t.String()
	if HalfAt(t.at(), TypeDeclared) == 0 {
		return "", ""
	}
	for i := range s {
		if s[i] == '.' {
			return s[:i], s[i+1:]
		}
	}
	return "", s
}

func (t *description) Name() string {
	_, name := t.parts()
	return name
}

func (t *description) PkgPath() string {
	path, _ := t.parts()
	return path
}

func (t *description) Field(i int) StructField {
	if t.Kind() != Struct || i < 0 || i >= t.NumField() {
		panic("reflect: Field index out of bounds")
	}
	place := FieldAt(t.at(), i)
	of, offset := Field(t.at(), i)
	f := StructField{Name: TextAt(t.at(), place), Type: typeAt(of), Offset: uintptr(offset), Index: []int{i}}
	f.Anonymous = HalfAt(t.at(), place+16) == 1
	if HalfAt(t.at(), place+20) == 0 {
		f.PkgPath = "main"
	}
	f.Tag = StructTag(TextAt(t.at(), place+24))
	return f
}

func TypeOf(x interface{}) Type {
	of := Opened(&x).Of
	if of == nil {
		return nil
	}
	return typeAt(of)
}

func PtrTo(t Type) Type { panic("reflect.PtrTo is missing") }

// ------ Values: the type and the address where the value stands

type Value struct {
	t          *description
	p          Pointer
	canAddress bool // a variable
	isHidden   bool // reached through a field that is not exported
}

func ValueOf(x interface{}) Value {
	c := Opened(&x)
	if c.Of == nil {
		return Value{}
	}
	p := c.Value
	if (*description)(c.Of).Kind() == Ptr {
		p = Pointer(&c.Value)
	}
	return Value{t: (*description)(c.Of), p: p}
}

func Indirect(v Value) Value {
	if v.Kind() == Ptr {
		return v.Elem()
	}
	return v
}

func (v Value) IsValid() bool      { return v.t != nil }
func (v Value) CanAddr() bool      { return v.canAddress }
func (v Value) CanSet() bool       { return v.canAddress && !v.isHidden }
func (v Value) CanInterface() bool { return !v.isHidden }

func (v Value) Kind() Kind {
	if v.t == nil {
		return Invalid
	}
	return v.t.Kind()
}

func (v Value) Type() Type {
	v.need(v.t != nil, "Type")
	return v.t
}

func (v Value) need(isGood bool, name string) {
	if !isGood {
		panic("reflect: call of reflect.Value." + name + " on " + v.Kind().String() + " Value")
	}
}

func (v Value) Interface() interface{} {
	v.need(v.t != nil && !v.isHidden, "Interface")
	if v.Kind() == Interface { // the content, without the methods
		return *(*interface{})(v.p)
	}
	var x interface{}
	c := Opened(&x)
	c.Of = v.t.at()
	if v.Kind() == Ptr {
		c.Value = *(*Pointer)(v.p)
	} else {
		c.Value = Space(int(v.t.Size()))
		Move(c.Value, v.p, int(v.t.Size()))
	}
	return x
}

func (v Value) Bool() bool {
	v.need(v.Kind() == Bool, "Bool")
	return *(*bool)(v.p)
}

func (v Value) Int() int64 {
	switch v.Kind() {
	case Int, Int64:
		return *(*int64)(v.p)
	case Int8:
		return int64(*(*int8)(v.p))
	case Int16:
		return int64(*(*int16)(v.p))
	case Int32:
		return int64(*(*int32)(v.p))
	}
	v.need(false, "Int")
	return 0
}

func (v Value) Uint() uint64 {
	switch v.Kind() {
	case Uint, Uint64, Uintptr:
		return *(*uint64)(v.p)
	case Uint8:
		return uint64(*(*uint8)(v.p))
	case Uint16:
		return uint64(*(*uint16)(v.p))
	case Uint32:
		return uint64(*(*uint32)(v.p))
	}
	v.need(false, "Uint")
	return 0
}

func (v Value) Float() float64 {
	if v.Kind() == Float32 {
		return float64(*(*float32)(v.p))
	}
	v.need(v.Kind() == Float64, "Float")
	return *(*float64)(v.p)
}

func (v Value) Complex() complex128 {
	if v.Kind() == Complex64 {
		c := *(*complex64)(v.p)
		return complex(float64(real(c)), float64(imag(c)))
	}
	v.need(v.Kind() == Complex128, "Complex")
	return *(*complex128)(v.p)
}

func (v Value) String() string {
	if v.Kind() == String {
		return *(*string)(v.p)
	}
	if v.t == nil {
		return "<invalid Value>"
	}
	return "<" + v.t.String() + " Value>"
}

func (v Value) Bytes() []byte {
	v.need(v.Kind() == Slice && v.t.Elem().Kind() == Uint8, "Bytes")
	return *(*[]byte)(v.p)
}

func (v Value) IsNil() bool {
	switch v.Kind() {
	case Chan, Func, Interface, Map, Ptr, Slice, UnsafePointer:
		return *(*Pointer)(v.p) == nil
	}
	v.need(false, "IsNil")
	return false
}

func (v Value) Pointer() uintptr {
	switch v.Kind() {
	case Func:
		p := *(*Pointer)(v.p)
		if p == nil {
			return 0
		}
		return *(*uintptr)(p)
	case Chan, Map, Ptr, Slice, UnsafePointer:
		return *(*uintptr)(v.p)
	}
	v.need(false, "Pointer")
	return 0
}

func (v Value) Elem() Value {
	if v.Kind() == Interface {
		x := ValueOf(*(*interface{})(v.p))
		x.isHidden = v.isHidden
		return x
	}
	v.need(v.Kind() == Ptr, "Elem")
	p := *(*Pointer)(v.p)
	if p == nil {
		return Value{}
	}
	return Value{v.t.element(), p, true, v.isHidden}
}

func (t *description) element() *description { return (*description)(To(t.at(), TypeElement)) }

type header struct {
	start            Pointer
	length, capacity int
}

func (v Value) Len() int {
	switch v.Kind() {
	case Array:
		return v.t.Len()
	case Slice, String:
		return (*header)(v.p).length
	case Map:
		return v.table().Len()
	}
	v.need(false, "Len")
	return 0
}

func (v Value) Cap() int {
	if v.Kind() == Array {
		return v.t.Len()
	}
	v.need(v.Kind() == Slice, "Cap")
	return (*header)(v.p).capacity
}

func (v Value) start() Pointer {
	if v.Kind() == Array {
		return v.p
	}
	return (*header)(v.p).start
}

func (v Value) Index(i int) Value {
	if i < 0 || i >= v.Len() {
		panic("reflect: index out of range")
	}
	if v.Kind() == String {
		c := (*(*string)(v.p))[i]
		return ValueOf(c)
	}
	element := v.t.element()
	return Value{element, At(v.start(), i*int(element.Size())), v.canAddress || v.Kind() == Slice, v.isHidden}
}

func (v Value) Slice(low, high int) Value {
	if v.Kind() == String {
		s := (*(*string)(v.p))[low:high]
		return Value{t: v.t, p: Pointer(&s), isHidden: v.isHidden}
	}
	v.need(v.Kind() == Slice || v.canAddress && v.t.element().Kind() == Uint8, "Slice")
	if low < 0 || high < low || high > v.Cap() {
		panic("reflect.Value.Slice: slice index out of bounds")
	}
	t := v.t
	if v.Kind() == Array {
		t = TypeOf([]byte(nil)).(*description)
	}
	size := int(v.t.element().Size())
	h := &header{At(v.start(), low*size), high - low, v.Cap() - low}
	return Value{t: t, p: Pointer(h), isHidden: v.isHidden}
}

func (v Value) NumField() int {
	v.need(v.Kind() == Struct, "NumField")
	return v.t.NumField()
}

func (v Value) Field(i int) Value {
	f := v.Type().Field(i)
	return Value{f.Type.(*description), At(v.p, int(f.Offset)), v.canAddress, v.isHidden || f.PkgPath != ""}
}

func (v Value) FieldByName(name string) Value {
	for i := 0; i < v.NumField(); i++ {
		if v.t.Field(i).Name == name {
			return v.Field(i)
		}
	}
	return Value{}
}

// ------ Maps

func (v Value) table() *Table { return *(**Table)(v.p) }

func (v Value) MapKeys() []Value {
	v.need(v.Kind() == Map, "MapKeys")
	m := v.table()
	var keys []Value
	for i := m.Next(0); i >= 0; i = m.Next(i + 1) {
		keys = append(keys, Value{t: v.t.Key().(*description), p: m.Key(i), isHidden: v.isHidden})
	}
	return keys
}

func (v Value) MapIndex(key Value) Value {
	v.need(v.Kind() == Map, "MapIndex")
	p := v.table().Find(key.p)
	if p == nil {
		return Value{}
	}
	return Value{t: v.t.element(), p: p, isHidden: v.isHidden || key.isHidden}
}

// ------ Changes

func (v Value) mustSet(isGood bool, name string) {
	v.need(isGood, name)
	if !v.CanSet() {
		panic("reflect: reflect.Value." + name + " using unaddressable value")
	}
}

func (v Value) Set(x Value) {
	v.mustSet(v.t != nil, "Set")
	if v.Kind() == Interface && x.Kind() != Interface {
		*(*interface{})(v.p) = x.Interface()
		return
	}
	if v.t != x.t {
		panic("reflect.Set: value of type " + x.t.String() + " is not assignable to type " + v.t.String())
	}
	Move(v.p, x.p, int(v.t.Size()))
}

func (v Value) SetBool(x bool) {
	v.mustSet(v.Kind() == Bool, "SetBool")
	*(*bool)(v.p) = x
}

func (v Value) SetString(x string) {
	v.mustSet(v.Kind() == String, "SetString")
	*(*string)(v.p) = x
}

func (v Value) SetBytes(x []byte) {
	v.mustSet(v.Kind() == Slice, "SetBytes")
	*(*[]byte)(v.p) = x
}

func (v Value) setBits(x uint64) {
	switch v.t.Size() {
	case 1:
		*(*uint8)(v.p) = uint8(x)
	case 2:
		*(*uint16)(v.p) = uint16(x)
	case 4:
		*(*uint32)(v.p) = uint32(x)
	default:
		*(*uint64)(v.p) = x
	}
}

func (v Value) SetInt(x int64) {
	v.mustSet(v.Kind() >= Int && v.Kind() <= Int64, "SetInt")
	v.setBits(uint64(x))
}

func (v Value) SetUint(x uint64) {
	v.mustSet(v.Kind() >= Uint && v.Kind() <= Uintptr, "SetUint")
	v.setBits(x)
}

func (v Value) SetFloat(x float64) {
	v.mustSet(v.Kind() == Float32 || v.Kind() == Float64, "SetFloat")
	if v.Kind() == Float32 {
		*(*float32)(v.p) = float32(x)
	} else {
		*(*float64)(v.p) = x
	}
}

func (v Value) SetComplex(x complex128) {
	v.mustSet(v.Kind() == Complex64 || v.Kind() == Complex128, "SetComplex")
	if v.Kind() == Complex64 {
		*(*complex64)(v.p) = complex(float32(real(x)), float32(imag(x)))
	} else {
		*(*complex128)(v.p) = x
	}
}

func (v Value) OverflowInt(x int64) bool {
	shift := uint(64 - v.t.Bits())
	return x<<shift>>shift != x
}

func (v Value) OverflowUint(x uint64) bool {
	shift := uint(64 - v.t.Bits())
	return x<<shift>>shift != x
}

func New(t Type) Value { panic("reflect.New is missing") }

func Zero(t Type) Value { return Value{t: t.(*description), p: Space(int(t.Size()))} }

func MakeSlice(t Type, length, capacity int) Value {
	h := &header{Space(capacity * int(t.Elem().Size())), length, capacity}
	return Value{t: t.(*description), p: Pointer(h)}
}

func Copy(to, from Value) int {
	n := to.Len()
	if from.Len() < n {
		n = from.Len()
	}
	Move(to.start(), from.start(), n*int(to.t.element().Size()))
	return n
}
