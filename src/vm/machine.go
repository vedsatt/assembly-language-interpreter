package vm

import (
	"bytes"
	"fmt"

	"asmvm/src/assembler"
)

type Machine struct {
	code      []byte
	registers [assembler.RegisterCount]int64
	memory    map[int]int64
}

// выполняет команды по порядку в отдельной машине
func Execute(data []byte) (*Machine, error) {
	if len(data) == 0 || len(data)%assembler.InstructionSize != 0 {
		return nil, fmt.Errorf("длина программы должна быть ненулевой и кратной %d", assembler.InstructionSize)
	}
	machine := &Machine{code: bytes.Clone(data), memory: make(map[int]int64)}
	for offset := 0; offset < len(machine.code); offset += assembler.InstructionSize {
		command, err := assembler.DecodeInstruction(machine.code[offset : offset+assembler.InstructionSize])
		if err != nil {
			return nil, fmt.Errorf("байт %d: %w", offset, err)
		}
		machine.execute(command)
	}
	return machine, nil
}

// выполняет загрузку, чтение, запись или вычисление модуля
func (machine *Machine) execute(command assembler.Instruction) {
	switch command.A {
	case assembler.LoadConstant:
		machine.registers[command.B] = int64(command.C)
	case assembler.ReadMemory:
		machine.registers[command.C] = machine.memory[command.B]
	case assembler.WriteMemory:
		machine.memory[command.B] = machine.registers[command.C]
	case assembler.Absolute:
		value := machine.registers[command.C]
		if value < 0 {
			value = -value
		}
		machine.memory[command.B] = value
	}
}

// возвращает значение ячейки, незаписанные ячейки равны нулю
func (machine *Machine) Read(address int) (int64, error) {
	if err := CheckRange(address, address); err != nil {
		return 0, err
	}
	return machine.memory[address], nil
}
