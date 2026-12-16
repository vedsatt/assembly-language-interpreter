package assembler

import "fmt"

// собирает число из пяти байтов и восстанавливает поля команды
func DecodeInstruction(data []byte) (Instruction, error) {
	if len(data) != InstructionSize {
		return Instruction{}, fmt.Errorf("команда должна занимать %d байт", InstructionSize)
	}
	var word uint64
	for index, value := range data {
		word |= uint64(value) << (byteBits * index)
	}
	switch int(word & opcodeMask) {
	case LoadConstant:
		return decodeLoad(word)
	case ReadMemory, WriteMemory, Absolute:
		return decodeMemory(word)
	default:
		return Instruction{}, fmt.Errorf("неизвестный код операции: %d", word&opcodeMask)
	}
}

// восстанавливает регистр и знаковую константу
func decodeLoad(word uint64) (Instruction, error) {
	if word>>(constantShift+constantBits) != 0 {
		return Instruction{}, fmt.Errorf("ненулевые неиспользуемые биты команды")
	}
	value := int((word >> constantShift) & constantMask)
	if value&(1<<(constantBits-1)) != 0 {
		value -= 1 << constantBits
	}
	register := int((word >> opcodeBits) & maxRegister)
	return Instruction{A: LoadConstant, B: register, C: value}, nil
}

// восстанавливает адрес памяти и номер регистра
func decodeMemory(word uint64) (Instruction, error) {
	if word>>(registerShift+registerBits) != 0 {
		return Instruction{}, fmt.Errorf("ненулевые неиспользуемые биты команды")
	}
	opcode := int(word & opcodeMask)
	address := int((word >> opcodeBits) & maxAddress)
	register := int((word >> registerShift) & maxRegister)
	return Instruction{A: opcode, B: address, C: register}, nil
}
