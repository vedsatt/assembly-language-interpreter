package assembler

import "fmt"

// превращает список команд в последовательность байтов
func Encode(program []Instruction) ([]byte, error) {
	if len(program) == 0 {
		return nil, fmt.Errorf("программа не содержит команд")
	}
	result := make([]byte, 0, len(program)*InstructionSize)
	for index, command := range program {
		encoded, err := encodeInstruction(command)
		if err != nil {
			return nil, fmt.Errorf("команда %d: %w", index+1, err)
		}
		result = append(result, encoded[:]...)
	}
	return result, nil
}

// раскладывает поля по битам и записывает младший байт первым
func encodeInstruction(command Instruction) ([InstructionSize]byte, error) {
	var result [InstructionSize]byte
	if err := validateInstruction(command); err != nil {
		return result, err
	}
	word := uint64(command.A) | uint64(command.B)<<opcodeBits
	if command.A == LoadConstant {
		word |= (uint64(command.C) & constantMask) << constantShift
	} else {
		word |= uint64(command.C) << registerShift
	}
	for index := range result {
		result[index] = byte(word >> (byteBits * index))
	}
	return result, nil
}

// проверяет код операции и поля перед упаковкой
func validateInstruction(command Instruction) error {
	switch command.A {
	case LoadConstant:
		if err := checkRange(command.B, 0, maxRegister, "регистр"); err != nil {
			return err
		}
		return checkRange(command.C, minConstant, maxConstant, "константа")
	case ReadMemory, WriteMemory, Absolute:
		if err := checkRange(command.B, 0, maxAddress, "адрес"); err != nil {
			return err
		}
		return checkRange(command.C, 0, maxRegister, "регистр")
	default:
		return fmt.Errorf("неизвестный код операции: %d", command.A)
	}
}
