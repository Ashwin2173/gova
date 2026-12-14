package gova

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

const (
	Utf8Tag               = 1
	IntegerTag            = 3
	FloatTag              = 4
	LongTag               = 5
	DoubleTag             = 6
	ClassTag              = 7
	StringTag             = 8
	FieldRefTag           = 9
	MethodRefTag          = 10
	InterfaceMethodRefTag = 11
	NameAndTypeTag        = 12
	MethodHandleTag       = 15
	MethodTypeTag         = 16
	InvokeDynamicTag      = 18
)

type ConstantPool []Constant

type Parser struct {
	reader *bytes.Reader
}

func New(bc []byte) *Parser {
	return &Parser{
		reader: bytes.NewReader(bc),
	}
}

func (p *Parser) Parse() (*Class, error) {
	header, err := p.readHeader()
	if err != nil {
		return nil, err
	}
	cp, err := p.readConstants(header.CpCount)
	if err != nil {
		return nil, err
	}
	classInfo, err := p.readClassInfo()
	if err != nil {
		return nil, err
	}
	interfaces, err := p.readIntefaces(cp)
	if err != nil {
		return nil, err
	}
	fields, err := p.readFields(cp)
	if err != nil {
		return nil, err
	}
	methods, err := p.readMethods(cp)
	if err != nil {
		return nil, err
	}
	if err := p.readClassAttributes(); err != nil {
		return nil, err
	}
	return &Class{
		AccessFlags: classInfo.AccessFlags,
		Name:        cp.getClassName(classInfo.ThisClass),
		SuperClass:  cp.getClassName(classInfo.SuperClass),
		Fields:      fields,
		Interface:   interfaces,
		Methods:     methods,
	}, nil
}

func (p *Parser) readHeader() (*Header, error) {
	var header Header
	if err := p.read(&header); err != nil {
		return nil, err
	}
	return &header, nil
}

func (p *Parser) readConstants(count uint16) (ConstantPool, error) {
	constants := make([]Constant, count)
	for index := range count - 1 {
		tag, err := p.reader.ReadByte()
		if err != nil {
			return nil, err
		}
		var constant Constant
		switch tag {
		case Utf8Tag:
			constant, err = p.readUtf8()
			if err != nil {
				return nil, err
			}
		default:
			constant = p.createConstObject(tag)
			if err := p.read(constant); err != nil {
				return nil, err
			}
		}
		constants[index+1] = constant
	}
	return constants, nil
}

func (p *Parser) readClassInfo() (*RawClassInfo, error) {
	var classInfo RawClassInfo
	if err := p.read(&classInfo); err != nil {
		return nil, err
	}
	return &classInfo, nil
}

func (p *Parser) readIntefaces(cp ConstantPool) ([]string, error) {
	var count uint16
	if err := p.read(&count); err != nil {
		return nil, err
	}
	interfaces := make([]string, count)
	for index := range count {
		var interfaceIndex uint16
		if err := p.read(&interfaceIndex); err != nil {
			return nil, err
		}
		interfaces[index] = cp.getClassName(interfaceIndex)
	}
	return interfaces, nil
}

func (p *Parser) readFields(cp ConstantPool) ([]Field, error) {
	var count uint16
	if err := p.read(&count); err != nil {
		return nil, err
	}
	fields := make([]Field, count)
	for index := range count {
		var field RawField
		if err := p.read(&field); err != nil {
			return nil, err
		}
		err := p.skipAttributes(field.AttributesCount)
		if err != nil {
			return nil, err
		}
		fields[index] = Field{
			AccessFlags: field.AccessFlags,
			Name:        cp.getUtf8(field.NameIndex),
			Type:        cp.getUtf8(field.DescriptorIndex),
		}
	}
	return fields, nil
}

func (p *Parser) readMethods(cp ConstantPool) ([]Method, error) {
	var count uint16
	if err := p.read(&count); err != nil {
		return nil, err
	}
	methods := make([]Method, count)
	for index := range count {
		var method RawMethod
		if err := p.read(&method); err != nil {
			return nil, err
		}
		err := p.skipAttributes(method.AttributesCount)
		if err != nil {
			return nil, err
		}
		methods[index] = Method{
			AccessFlags: method.AccessFlags,
			Name:        cp.getUtf8(method.NameIndex),
			Descriptor:  cp.getUtf8(method.DescriptorIndex),
		}
	}
	return methods, nil
}

func (p *Parser) readClassAttributes() error {
	var attrLength uint16
	if err := p.read(&attrLength); err != nil {
		return err
	}
	p.skipAttributes(attrLength)
	return nil
}

func (p *Parser) skipAttributes(count uint16) error {
	var attribute Attribute
	for range count {
		if err := p.read(&attribute); err != nil {
			return err
		}
		p.reader.Seek(int64(attribute.Length), io.SeekCurrent)
	}
	return nil
}

func (p *Parser) readUtf8() (*ConstantUtf8, error) {
	var length uint16
	if err := p.read(&length); err != nil {
		return nil, err
	}
	data := make([]byte, length)
	if err := p.read(&data); err != nil {
		return nil, err
	}
	return &ConstantUtf8{
		Length: length,
		Bytes:  string(data),
	}, nil
}

func (p *Parser) createConstObject(tag byte) Constant {
	switch tag {
	case FieldRefTag,
		MethodRefTag,
		InterfaceMethodRefTag:
		return &ConstantRefInfo{}
	case ClassTag:
		return &ConstantClass{}
	case NameAndTypeTag:
		return &ConstantNameAndType{}
	case StringTag:
		return &ConstantString{}
	default:
		panic(fmt.Sprintf("Unhandled constant type: %d", tag))
	}
}

func (p *Parser) read(obj any) error {
	return binary.Read(p.reader, binary.BigEndian, obj)
}

func (c ConstantPool) get[T any](index uint16) T {
	value, ok := c[index].(T)
	if !ok {
		panic(fmt.Sprintf("convertion failed from %T to %T", c[index], value))
	}
	return value
}

func (c ConstantPool) getUtf8(index uint16) string {
	return c.get[*ConstantUtf8](index).Bytes
}

func (c ConstantPool) getClassName(index uint16) string {
	class := c.get[*ConstantClass](index)
	return c.get[*ConstantUtf8](class.NameIndex).Bytes
}
