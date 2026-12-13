package jarversion

import (
	"encoding/binary"
	"errors"
)

// MemberRef is a field or method a class file's constant pool refers to: the owner's internal name
// (javax/baja/sys/Sys) and the member name.
type MemberRef struct{ Class, Name string }

// constant-pool tags of JVMS 4.4 that MemberRefs reads or must step over.
const (
	tagUtf8, tagInt, tagFloat, tagLong, tagDouble, tagClass, tagString = 1, 3, 4, 5, 6, 7, 8
	tagField, tagMethod, tagIMethod, tagNameType                       = 9, 10, 11, 12
	tagHandle, tagMethodType, tagDynamic, tagInvokeDynamic             = 15, 16, 17, 18
	tagModule, tagPackage                                              = 19, 20
)

var errPool = errors.New("damaged constant pool")

// MemberRefs lists every Fieldref, Methodref and InterfaceMethodref of the constant pool of class, in pool
// order. Only the pool is read: a class that names a member in no instruction still lists it, and a member
// reached by reflection (a string) is not seen. A class without the CAFEBABE magic, with an unknown tag, or
// cut short inside its pool gives nil and an error, never a partial list.
func MemberRefs(class []byte) ([]MemberRef, error) {
	if len(class) < 10 || string(class[:4]) != ClassMagic {
		return nil, errors.New("not a class file")
	}
	n := int(binary.BigEndian.Uint16(class[8:]))
	utf8 := make([]string, n)
	classIdx := make([]int, n) // Class entry -> its Utf8 index
	nameType := make([]int, n) // NameAndType entry -> its name's Utf8 index
	type ref struct{ cls, nt int }
	var refs []ref
	pos := 10
	for i := 1; i < n; i++ {
		if pos >= len(class) {
			return nil, errPool
		}
		tag := class[pos]
		pos++
		size := 0
		switch tag {
		case tagUtf8:
			if pos+2 > len(class) {
				return nil, errPool
			}
			size = 2 + int(binary.BigEndian.Uint16(class[pos:]))
			if pos+size > len(class) {
				return nil, errPool
			}
			utf8[i] = string(class[pos+2 : pos+size])
		case tagClass, tagString, tagMethodType, tagModule, tagPackage:
			size = 2
		case tagInt, tagFloat, tagNameType, tagField, tagMethod, tagIMethod, tagDynamic, tagInvokeDynamic:
			size = 4
		case tagLong, tagDouble:
			size, i = 8, i+1 // takes two pool slots
		case tagHandle:
			size = 3
		default:
			return nil, errPool
		}
		if pos+size > len(class) {
			return nil, errPool
		}
		u2 := func(off int) int { return int(binary.BigEndian.Uint16(class[pos+off:])) }
		switch tag {
		case tagClass:
			classIdx[i] = u2(0)
		case tagNameType:
			nameType[i] = u2(0)
		case tagField, tagMethod, tagIMethod:
			refs = append(refs, ref{u2(0), u2(2)})
		}
		pos += size
	}
	at := func(i int) (string, bool) {
		if i <= 0 || i >= n {
			return "", false
		}
		return utf8[i], true
	}
	out := []MemberRef{}
	for _, r := range refs {
		if r.cls <= 0 || r.cls >= n || r.nt <= 0 || r.nt >= n {
			return nil, errPool
		}
		cls, ok1 := at(classIdx[r.cls])
		name, ok2 := at(nameType[r.nt])
		if !ok1 || !ok2 {
			return nil, errPool
		}
		out = append(out, MemberRef{cls, name})
	}
	return out, nil
}
