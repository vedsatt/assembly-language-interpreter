package assembler

const (
	ReadMemory   = 0
	WriteMemory  = 3
	LoadConstant = 4
	Absolute     = 5
)

const (
	registerBits = 5
	addressBits  = 27
	constantBits = 21
	maxRegister  = (1 << registerBits) - 1
	maxAddress   = (1 << addressBits) - 1
	minConstant  = -(1 << (constantBits - 1))
	maxConstant  = (1 << (constantBits - 1)) - 1
)

type Instruction struct {
	A int
	B int
	C int
}
