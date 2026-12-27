// With one goroutine every operation is atomic
package atomic

func AddInt32(p *int32, d int32) int32     { *p += d; return *p }
func AddInt64(p *int64, d int64) int64     { *p += d; return *p }
func AddUint32(p *uint32, d uint32) uint32 { *p += d; return *p }
func AddUint64(p *uint64, d uint64) uint64 { *p += d; return *p }
func LoadInt32(p *int32) int32             { return *p }
func LoadInt64(p *int64) int64             { return *p }
func LoadUint32(p *uint32) uint32          { return *p }
func LoadUint64(p *uint64) uint64          { return *p }
func StoreInt32(p *int32, x int32)         { *p = x }
func StoreInt64(p *int64, x int64)         { *p = x }
func StoreUint32(p *uint32, x uint32)      { *p = x }
func StoreUint64(p *uint64, x uint64)      { *p = x }

func CompareAndSwapInt32(p *int32, old, x int32) bool {
	if *p != old {
		return false
	}
	*p = x
	return true
}

func CompareAndSwapUint32(p *uint32, old, x uint32) bool {
	if *p != old {
		return false
	}
	*p = x
	return true
}

type Value struct{ x interface{} }

func (v *Value) Load() interface{}   { return v.x }
func (v *Value) Store(x interface{}) { v.x = x }
