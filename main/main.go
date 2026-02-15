package main

import (
	"fmt"
	"gonum"
)

type Pet struct {
	gonum.Enum
	say string
}

func (p *Pet) Say() string {
	return p.say
}

func (p *Pet) String() string {
	return Pets.NameOf(p.Ord())
}

type PetType struct {
	gonum.EnumType[*Pet]
	Cat  *Pet
	Dog  *Pet
	Fish *Pet
}

var Pets = PetType{
	Cat:  &Pet{say: "meow-meow"},
	Dog:  &Pet{say: "bark-bark"},
	Fish: &Pet{say: "<silence>"},
}

type Op struct{ gonum.Enum }

func (op Op) MarshalText() ([]byte, error) {
	return []byte{'0' + byte(op.Ord())}, nil
}

func (op *Op) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		return fmt.Errorf("cannot unmarshal op")
	}
	if len(b) == 1 {
		found, err := Ops.GetByOrd(uint(b[0]) - '0')
		if err != nil {
			return err
		}
		*op = found
		return nil
	}
	found, err := Ops.GetByName(string(b))
	if err != nil {
		return err
	}
	*op = found
	return nil
}

func (op Op) MarshalBinary() ([]byte, error) {
	return []byte{byte(op.Ord())}, nil
}

func (op *Op) UnmarshalBinary(b []byte) error {
	if len(b) != 1 {
		return fmt.Errorf("cannot unmarshal op")
	}
	found, err := Ops.GetByOrd(uint(b[0]))
	if err != nil {
		return err
	}
	*op = found
	return nil
}

func (op Op) String() string {
	return Ops.NameOf(op.Ord())
}

type OpType struct {
	gonum.EnumType[Op]
	Neg Op
	Add Op
	Sub Op
	Mul Op
	Div Op
}

var Ops = gonum.Create[OpType]()

func init() {
	gonum.Init(&Pets)
}

func main() {
	for _, pet := range Pets.Values() {
		fmt.Println(pet, "says", pet.Say())
	}
	for _, op := range Ops.Values() {
		fmt.Println(op)
	}
	var op Op
	if err := op.UnmarshalText([]byte("Add")); err != nil {
		panic(err)
	}
	fmt.Println(op)
}
