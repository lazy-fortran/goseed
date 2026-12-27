// Memory and the descriptions of types, for the packages runtime and reflect
package memory

import "unsafe"

type Pointer unsafe.Pointer

func move(to, from Pointer, bytes int) // runtime.a2
func rawSpace(bytes int) Pointer       // of zeros

var End = func(status int) { stop(status) } // the package os writes its files there

func Move(to, from Pointer, bytes int)   { move(to, from, bytes) }
func Space(bytes int) Pointer            { return rawSpace(bytes) }
func At(p Pointer, distance int) Pointer { return Pointer(uintptr(p) + uintptr(distance)) }
func ByteAt(p Pointer, i int) byte       { return *(*byte)(At(p, i)) }
func IntAt(p Pointer, i int) int         { return *(*int)(At(p, i)) }
func HalfAt(p Pointer, i int) int        { return int(*(*int32)(At(p, i))) }

// G3 writes a description of each type that an interface or a map needs, see describe in g3/main.go

const ( // kinds, as in the package reflect
	KindBool       = 1
	KindInt        = 2
	KindUint       = 7
	KindUint8      = 8
	KindUintptr    = 12
	KindFloat32    = 13
	KindFloat64    = 14
	KindComplex64  = 15
	KindComplex128 = 16
	KindArray      = 17
	KindFunc       = 19
	KindInterface  = 20
	KindMap        = 21
	KindPointer    = 22
	KindSlice      = 23
	KindString     = 24
	KindStruct     = 25
)

const ( // places in a description
	TypeKind     = 0
	TypeSize     = 4
	TypeName     = 12
	TypeLength   = 16
	TypeElement  = 20
	TypeKey      = 24
	TypeCount    = 28
	TypeFields   = 32
	TypeMethods  = 36
	TypeDeclared = 40
	TypeResults  = 44
	TypeEnd      = 48
	FieldType    = 8 // in a field
	FieldPlace   = 12
	FieldBytes   = 32
)

func To(p Pointer, i int) Pointer { // the distance in a description stands for an address
	n := HalfAt(p, i)
	if n == 0 {
		return nil
	}
	return At(p, i+4+n)
}

type text struct {
	start  Pointer
	length int
}

func TextAt(p Pointer, i int) string { // its address and length
	s := text{To(p, i), HalfAt(p, i+4)}
	return *(*string)(Pointer(&s))
}

func NameOf(t Pointer) string { return TextAt(t, TypeName) }

func FieldAt(t Pointer, i int) int { return TypeEnd + 8*HalfAt(t, TypeMethods) + i*FieldBytes }

func Field(t Pointer, i int) (Pointer, int) { // its type and place
	f := FieldAt(t, i)
	return To(t, f+FieldType), HalfAt(t, f+FieldPlace)
}

type Content struct { // of an interface: the value stands at the address, a pointer is the address itself
	Of    Pointer
	Value Pointer
}

func Opened(x *interface{}) *Content { return (*Content)(Pointer(x)) }

func ValueOf(x *Content) Pointer { // the address of the value
	if HalfAt(x.Of, TypeKind) == KindPointer {
		return Pointer(&x.Value)
	}
	return x.Value
}
