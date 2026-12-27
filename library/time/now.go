// What time.go, zoneinfo.go and format.go of the Go distribution need. A program finds no clock
package time

func now() (sec int64, nsec int32)                { return 0, 0 }
func initLocal()                                  { localLoc.name = "UTC" }
func loadLocation(name string) (*Location, error) { return UTC, nil }
func Sleep(d Duration)                            {}
