package gova

type Header struct {
	Magic   uint32
	Major   uint16
	Minor   uint16
	CpCount uint16
}

type RawClassInfo struct {
	AccessFlags uint16
	ThisClass   uint16
	SuperClass  uint16
}

type RawField struct {
	AccessFlags     uint16
	NameIndex       uint16
	DescriptorIndex uint16
	AttributesCount uint16
}

type RawMethod struct {
	AccessFlags     uint16
	NameIndex       uint16
	DescriptorIndex uint16
	AttributesCount uint16
}

type Attribute struct {
	NameIndex uint16
	Length    uint32
}

// -- constants --

type Constant interface {
	isConstant()
}

type ConstantUtf8 struct {
	Length uint16
	Bytes  string
}

type ConstantClass struct {
	NameIndex uint16
}

type ConstantString struct {
	StringIndex uint16
}

type ConstantInteger struct {
	Bytes uint32
}

type ConstantFloat struct {
	Bytes uint32
}

type ConstantNameAndType struct {
	NameIndex       uint16
	DescriptorIndex uint16
}

type ConstantRefInfo struct {
	ClassIndex       uint16
	NameAndTypeIndex uint16
}

type ConstantMethodHandle struct {
	ReferenceKind  uint8
	ReferenceIndex uint16
}

type ConstantMethodType struct {
	DescriptorIndex uint16
}

type ConstantInvokeDynamic struct {
	BootStrapMethodAttrIndex uint16
	NameAndTypeIndex         uint16
}

type ConstantLong struct {
	HighBytes uint32
	LowBytes  uint32
}

type ConstantDouble struct {
	HighBytes uint32
	LowBytes  uint32
}

func (c ConstantLong) isConstant()          {}
func (c ConstantUtf8) isConstant()          {}
func (c ConstantClass) isConstant()         {}
func (c ConstantFloat) isConstant()         {}
func (c ConstantDouble) isConstant()        {}
func (c ConstantString) isConstant()        {}
func (c ConstantInteger) isConstant()       {}
func (c ConstantRefInfo) isConstant()       {}
func (c ConstantMethodType) isConstant()    {}
func (c ConstantNameAndType) isConstant()   {}
func (c ConstantMethodHandle) isConstant()  {}
func (c ConstantInvokeDynamic) isConstant() {}

// -- Result structs --

type Class struct {
	AccessFlags uint16
	Name        string
	SuperClass  string
	Fields      []Field
	Interface   []string
	Methods     []Method
}

type Field struct {
	AccessFlags uint16
	Name        string
	Type        string
}

type Method struct {
	AccessFlags uint16
	Name        string
	Descriptor  string
}
