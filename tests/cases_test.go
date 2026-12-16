package tests

import "asmvm/src/assembler"

var validCases = []struct {
	name   string
	source string
	want   assembler.Instruction
}{
	{"load", "r10 = 397", assembler.Instruction{A: 4, B: 10, C: 397}},
	{"read", "r11 = mem[505]", assembler.Instruction{A: 0, B: 505, C: 11}},
	{"write", "mem[988] = r3", assembler.Instruction{A: 3, B: 988, C: 3}},
	{"abs", "mem[642] = abs(r12)", assembler.Instruction{A: 5, B: 642, C: 12}},
	{"negative", "r1 = -7", assembler.Instruction{A: 4, B: 1, C: -7}},
	{"zero", "r0 = 0", assembler.Instruction{A: 4, B: 0, C: 0}},
	{"plus", "r1 = +7", assembler.Instruction{A: 4, B: 1, C: 7}},
	{"minimum constant", "r31 = -1048576", assembler.Instruction{A: 4, B: 31, C: -1048576}},
	{"maximum constant", "r31 = 1048575", assembler.Instruction{A: 4, B: 31, C: 1048575}},
	{"read bounds", "r31 = mem[134217727]", assembler.Instruction{A: 0, B: 134217727, C: 31}},
	{"write bounds", "mem[134217727] = r31", assembler.Instruction{A: 3, B: 134217727, C: 31}},
	{"abs bounds", "mem[134217727] = abs(r31)", assembler.Instruction{A: 5, B: 134217727, C: 31}},
	{"no spaces", "mem[1]=abs(r2)", assembler.Instruction{A: 5, B: 1, C: 2}},
	{"whitespace", "  mem[ 1 ]\t=\tabs( r2 )  ", assembler.Instruction{A: 5, B: 1, C: 2}},
	{"read zero", "r0 = mem[0]", assembler.Instruction{A: 0, B: 0, C: 0}},
	{"write zero", "mem[0] = r0", assembler.Instruction{A: 3, B: 0, C: 0}},
}

var invalidCases = []struct{ name, source, message string }{
	{"empty", "", "программа не содержит команд"},
	{"comments only", "# текст\n\n", "программа не содержит команд"},
	{"unknown command", "jump 5", "неизвестная команда"},
	{"missing equals", "r1 5", "неверный синтаксис"},
	{"extra text", "r1 = 5 other", "неверный синтаксис"},
	{"two commands", "r1 = 5; r2 = 6", "неверный синтаксис"},
	{"uppercase register", "R1 = 5", "неверный синтаксис"},
	{"negative register", "r-1 = 5", "неверный синтаксис"},
	{"negative address", "r1 = mem[-1]", "неверный синтаксис"},
	{"unclosed bracket", "r1 = mem[5", "неверный синтаксис"},
	{"unclosed abs", "mem[5] = abs(r1", "неверный синтаксис"},
	{"abs wrong destination", "r1 = abs(r2)", "неверный синтаксис"},
	{"abs wrong source", "mem[5] = abs(mem[2])", "неверный синтаксис"},
	{"register copy", "r1 = r2", "неверный синтаксис"},
	{"float", "r1 = 1.5", "неверный синтаксис"},
	{"load register range", "r32 = 1", "регистр"},
	{"read register range", "r32 = mem[1]", "регистр"},
	{"write register range", "mem[1] = r32", "регистр"},
	{"abs register range", "mem[1] = abs(r32)", "регистр"},
	{"read address range", "r1 = mem[134217728]", "адрес"},
	{"write address range", "mem[134217728] = r1", "адрес"},
	{"abs address range", "mem[134217728] = abs(r1)", "адрес"},
	{"constant too large", "r1 = 1048576", "константа"},
	{"constant too small", "r1 = -1048577", "константа"},
	{"integer overflow", "r1 = 999999999999999999999999", "некорректное целое число"},
}
