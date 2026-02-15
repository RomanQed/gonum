package gonum

import (
	"strconv"
)

type Enum struct {
	v uint
}

func (e Enum) Ord() uint {
	return e.v
}

func (e Enum) IsZero() bool {
	return e.v == 0
}

func (e Enum) String() string {
	return "Enum(" + strconv.FormatUint(uint64(e.v), 10) + ")"
}
