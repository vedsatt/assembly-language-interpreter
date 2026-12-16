package assembler

const (
	ReadMemory   = 0
	WriteMemory  = 3
	LoadConstant = 4
	Absolute     = 5
)

const (
	InstructionSize = 5
	opcodeBits      = 3
	byteBits        = 8
	registerBits    = 5
	addressBits     = 27
	constantBits    = 21
	RegisterCount   = 1 << registerBits
	MaxAddress      = (1 << addressBits) - 1
	maxRegister     = RegisterCount - 1
	maxAddress      = MaxAddress
	opcodeMask      = (1 << opcodeBits) - 1
	minConstant     = -(1 << (constantBits - 1))
	maxConstant     = (1 << (constantBits - 1)) - 1
	constantMask    = (1 << constantBits) - 1
	constantShift   = opcodeBits + registerBits
	registerShift   = opcodeBits + addressBits
)

type Instruction struct {
	A int
	B int
	C int
}
