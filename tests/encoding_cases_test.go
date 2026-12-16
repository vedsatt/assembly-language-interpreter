package tests

import "asmvm/src/assembler"

var encodingCases = []struct {
	name   string
	source string
	want   []byte
}{
	{"load zero", "r0 = 0", []byte{0x04, 0x00, 0x00, 0x00, 0x00}},
	{"negative one", "r0 = -1", []byte{0x04, 0xFF, 0xFF, 0x1F, 0x00}},
	{"negative", "r1 = -7", []byte{0x0C, 0xF9, 0xFF, 0x1F, 0x00}},
	{"minimum constant", "r31 = -1048576", []byte{0xFC, 0x00, 0x00, 0x10, 0x00}},
	{"maximum constant", "r31 = 1048575", []byte{0xFC, 0xFF, 0xFF, 0x0F, 0x00}},
	{"read zero", "r0 = mem[0]", []byte{0x00, 0x00, 0x00, 0x00, 0x00}},
	{"write zero", "mem[0] = r0", []byte{0x03, 0x00, 0x00, 0x00, 0x00}},
	{"abs zero", "mem[0] = abs(r0)", []byte{0x05, 0x00, 0x00, 0x00, 0x00}},
	{"read bounds", "r31 = mem[134217727]", []byte{0xF8, 0xFF, 0xFF, 0xFF, 0x07}},
	{"write bounds", "mem[134217727] = r31", []byte{0xFB, 0xFF, 0xFF, 0xFF, 0x07}},
	{"abs bounds", "mem[134217727] = abs(r31)", []byte{0xFD, 0xFF, 0xFF, 0xFF, 0x07}},
}

var invalidInstructions = []struct {
	name    string
	command assembler.Instruction
}{
	{"unknown opcode", assembler.Instruction{A: 7}},
	{"negative opcode", assembler.Instruction{A: -1}},
	{"load negative register", assembler.Instruction{A: 4, B: -1}},
	{"load register overflow", assembler.Instruction{A: 4, B: 32}},
	{"constant overflow", assembler.Instruction{A: 4, C: 1048576}},
	{"constant underflow", assembler.Instruction{A: 4, C: -1048577}},
	{"read negative address", assembler.Instruction{A: 0, B: -1}},
	{"read address overflow", assembler.Instruction{A: 0, B: 134217728}},
	{"read register overflow", assembler.Instruction{A: 0, C: 32}},
	{"write address overflow", assembler.Instruction{A: 3, B: 134217728}},
	{"write negative register", assembler.Instruction{A: 3, C: -1}},
	{"abs address overflow", assembler.Instruction{A: 5, B: 134217728}},
	{"abs register overflow", assembler.Instruction{A: 5, C: 32}},
}
