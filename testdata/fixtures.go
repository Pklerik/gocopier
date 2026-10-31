//go:generate go run github.com/user/copier/copier.go

// Package testdata provides test fixtures for the copier generator.
//
// To generate copier code for this package:
//
//	go generate ./testdata/...
package testdata

// +copier:generate
type User struct {
	Name     string
	Email    string
	Tags     []string
	Address  *Address
	Callback func() // uncopyable
}

// +copier:generate
type Address struct {
	City    string
	ZipCode string
}

// +copier:generate
type Config struct {
	Settings map[string]string
	Items    []string
	Next     *Config // self-referential (cycle detection deferred)
}

// +copier:generate
type Item struct {
	ID    int
	Name  string
	Tags  [3]string // array
	Inner *Inner
}

// +copier:generate
type Inner struct {
	Value string
}

// +copier:generate
type WithChannel struct {
	Ch   chan int
	Name string
}

// BUG: Currently requires // +copier:generate on every nested struct.
// DESIRED: Marking only LargeStruct should auto-discover NestedStruct1Level
// and NestedStruct2Level and generate CopyXxx functions for all of them.
// TODO: Explore and implement auto-discovery of referenced nested structs.
//
// +copier:generate
type LargeStruct struct {
	Field1                  bool
	Field2                  uint8
	Field3                  byte
	Field5                  float32
	Field6                  int
	Field7                  [67]float64
	NestedStruct1Level      *NestedStruct1Level
	NestedStruct1LevelSlice []NestedStruct1Level
}

// +copier:generate
type NestedStruct1Level struct {
	NestedStruct2LevelSlice []NestedStruct2Level
}

// +copier:generate
type NestedStruct2Level struct {
	Base bool
	Sum  float64
}
