package gonum

import (
	"errors"
	"reflect"
	"strings"
	"unsafe"
)

const (
	typName = "EnumType"
)

var (
	enumEntryType = reflect.TypeFor[Enum]()
)

var (
	ReinitEnumTypeError     = errors.New("reinit enum type error")
	InvalidEnumTypeError    = errors.New("invalid enum type")
	NoEnumTypeFieldError    = errors.New("no enum type field")
	DuplicateEnumFieldError = errors.New("duplicate enum field")
)

type enumType interface {
	Type() reflect.Type

	markInit() bool

	init(name string, entries []enumEntry)
}

func isEnumType(typ reflect.Type) bool {
	if typ.PkgPath() != enumEntryType.PkgPath() {
		return false
	}
	name := typ.Name()
	idx := strings.IndexByte(name, '[')
	if idx < 0 {
		return false
	}
	return name[:idx] == typName
}

func exportValue(value *reflect.Value) {
	unsafeVal := reflect.NewAt(value.Type(), unsafe.Pointer(value.UnsafeAddr()))
	*value = unsafeVal.Elem()
}

func wrapEnumType(value *reflect.Value) enumType {
	if value.Kind() == reflect.Ptr {
		return value.Interface().(enumType)
	}
	return value.Addr().Interface().(enumType)
}

func lookupEnumField(typ reflect.Type, value *reflect.Value) (*reflect.Value, error) {
	fields := value.NumField()
	var ret *reflect.Value
	var exported bool
	found := false
	for i := 0; i < fields; i++ {
		field := value.Field(i)
		t := field.Type()
		if t.Kind() == reflect.Pointer {
			continue
		}
		if !isEnumType(t) {
			continue
		}
		if found {
			return nil, DuplicateEnumFieldError
		}
		ret = &field
		exported = typ.Field(i).IsExported()
		found = true
	}
	if !found {
		return nil, NoEnumTypeFieldError
	}
	if !exported {
		exportValue(ret)
	}
	return ret, nil
}

func isEnumEntry(typ reflect.Type, pointer bool) (bool, int) {
	if pointer {
		typ = typ.Elem()
	}
	if typ.ConvertibleTo(enumEntryType) {
		return true, -1
	}
	if typ.Kind() != reflect.Struct {
		return false, -1
	}
	found := false
	idx := -1
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Type != enumEntryType {
			continue
		}
		if found {
			return false, -1
		}
		found = true
		idx = i
	}
	return found, idx
}

func packDirect(value *reflect.Value, pointer bool) *Enum {
	if pointer {
		ret := *value
		if ret.IsNil() {
			ret = reflect.New(value.Type().Elem())
			value.Set(ret)
		}
		return (*Enum)(unsafe.Pointer(ret.Elem().UnsafeAddr()))
	}
	return (*Enum)(unsafe.Pointer(value.UnsafeAddr()))
}

func extractStructPointer(value *reflect.Value) {
	if !value.IsNil() {
		*value = value.Elem()
		return
	}
	val := reflect.New(value.Type().Elem())
	value.Set(val)
	*value = val.Elem()
}

func packStruct(value *reflect.Value, pointer bool, index int) *Enum {
	field := *value
	if pointer {
		extractStructPointer(&field)
	}
	subField := field.Field(index)
	return (*Enum)(unsafe.Pointer(subField.UnsafeAddr()))
}

func packField(value *reflect.Value, pointer bool, exported bool, index int) (*Enum, any) {
	if !exported {
		exportValue(value)
	}
	val := value.Addr().Interface()
	if index < 0 {
		return packDirect(value, pointer), val
	}
	return packStruct(value, pointer, index), val
}

func packFields(typ reflect.Type, value *reflect.Value, enumType reflect.Type, pointer bool, index int) []enumEntry {
	var ret []enumEntry
	fields := value.NumField()
	for i := 0; i < fields; i++ {
		typField := typ.Field(i)
		if typField.Anonymous {
			continue
		}
		if typField.Type != enumType {
			continue
		}
		valField := value.Field(i)
		enum, v := packField(&valField, pointer, typField.IsExported(), index)
		entry := enumEntry{
			name: typField.Name,
			enum: enum,
			v:    v,
		}
		ret = append(ret, entry)
	}
	return ret
}

func getEnumName(typ reflect.Type, pointer bool) string {
	if pointer {
		return typ.Elem().Name()
	}
	return typ.Name()
}

func initFields(fields []enumEntry) {
	count := uint(1)
	for _, field := range fields {
		field.enum.v = count
		count++
	}
}

func tryInit[T any](t *T) error {
	val := reflect.ValueOf(t).Elem()
	typ := val.Type()
	if typ.Kind() != reflect.Struct {
		return InvalidEnumTypeError
	}
	enumTypeField, err := lookupEnumField(typ, &val)
	if err != nil {
		return err
	}
	wrapped := wrapEnumType(enumTypeField)
	if !wrapped.markInit() {
		return ReinitEnumTypeError
	}
	extracted := wrapped.Type()
	isPointer := extracted.Kind() == reflect.Ptr
	isEntry, index := isEnumEntry(extracted, isPointer)
	if !isEntry {
		return InvalidEnumTypeError
	}
	fields := packFields(typ, &val, extracted, isPointer, index)
	initFields(fields)
	wrapped.init(getEnumName(extracted, isPointer), fields)
	return nil
}

func Init[T any](t *T) {
	if err := tryInit(t); err != nil {
		panic(err)
	}
}

func Create[T any]() T {
	var ret T
	if err := tryInit(&ret); err != nil {
		panic(err)
	}
	return ret
}
