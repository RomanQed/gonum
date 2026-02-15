package gonum

import (
	"errors"
	"reflect"
	"sync/atomic"
)

var (
	NoEnumConstantError = errors.New("no enum constant")
)

// noCopy may be added to structs which must not be copied
// after the first use.
//
// See https://golang.org/issues/8005#issuecomment-190753527
// for details.
//
// Note that it must not be embedded, due to the Lock and Unlock methods.
type noCopy struct{}

// Lock is a no-op used by -copylocks checker from `go vet`.
func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type EnumType[V any] struct {
	_      noCopy
	done   atomic.Bool
	name   string
	named  map[string]V
	names  []string
	values []V
}

func (e *EnumType[V]) markInit() bool {
	return e.done.CompareAndSwap(false, true)
}

func (e *EnumType[V]) init(name string, entries []enumEntry) {
	e.name = name
	length := len(entries)
	e.names = make([]string, length)
	e.values = make([]V, length)
	e.named = make(map[string]V)
	for i, entry := range entries {
		e.names[i] = entry.name
		v := *(entry.v.(*V))
		e.values[i] = v
		e.named[entry.name] = v
	}
}

func (e *EnumType[V]) Name() string {
	return e.name
}

func (e *EnumType[V]) Type() reflect.Type {
	return reflect.TypeFor[V]()
}

func (e *EnumType[V]) GetByOrd(v uint) (V, error) {
	v-- // values[0] <=> ord(1)
	if v < uint(len(e.values)) {
		return e.values[v], nil
	}
	var nul V
	return nul, NoEnumConstantError
}

func (e *EnumType[V]) GetByName(v string) (V, error) {
	ret, ok := e.named[v]
	if !ok {
		return ret, NoEnumConstantError
	}
	return ret, nil
}

func (e *EnumType[V]) OfOrd(v uint) V {
	ret, err := e.GetByOrd(v)
	if err != nil {
		panic(err)
	}
	return ret
}

func (e *EnumType[V]) OfName(v string) V {
	ret, err := e.GetByName(v)
	if err != nil {
		panic(err)
	}
	return ret
}

func (e *EnumType[V]) GetName(v uint) (string, error) {
	v-- // values[0] <=> ord(1)
	if v < uint(len(e.names)) {
		return e.names[v], nil
	}
	return "", NoEnumConstantError
}

func (e *EnumType[V]) NameOf(v uint) string {
	ret, err := e.GetName(v)
	if err != nil {
		panic(err)
	}
	return ret
}

func (e *EnumType[V]) Values() []V {
	ret := make([]V, len(e.values))
	copy(ret, e.values)
	return ret
}

func (e *EnumType[V]) String() string {
	return e.name
}
