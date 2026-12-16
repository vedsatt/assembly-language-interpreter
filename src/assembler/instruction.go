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
	maxRegister     = (1 << registerBits) - 1
	maxAddress      = (1 << addressBits) - 1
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
