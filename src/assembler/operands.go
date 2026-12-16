package assembler

import (
	"fmt"
	"strconv"
)

// помещает номер регистра в b, а константу в c
func parseLoad(registerText, constantText string) (Instruction, error) {
	register, err := parseOperand(registerText, 0, maxRegister, "регистр")
	if err != nil {
		return Instruction{}, err
	}
	constant, err := parseOperand(constantText, minConstant, maxConstant, "константа")
	if err != nil {
		return Instruction{}, err
	}
	return Instruction{A: LoadConstant, B: register, C: constant}, nil
}

// помещает адрес памяти в b, а регистр назначения в c
func parseRead(registerText, addressText string) (Instruction, error) {
	register, err := parseOperand(registerText, 0, maxRegister, "регистр")
	if err != nil {
		return Instruction{}, err
	}
	address, err := parseOperand(addressText, 0, maxAddress, "адрес")
	if err != nil {
		return Instruction{}, err
	}
	return Instruction{A: ReadMemory, B: address, C: register}, nil
}

// разбирает адрес и регистр для записи в память или abs
func parseStore(opcode int, addressText, registerText string) (Instruction, error) {
	address, err := parseOperand(addressText, 0, maxAddress, "адрес")
	if err != nil {
		return Instruction{}, err
	}
	register, err := parseOperand(registerText, 0, maxRegister, "регистр")
	if err != nil {
		return Instruction{}, err
	}
	return Instruction{A: opcode, B: address, C: register}, nil
}

// переводит операнд в число и проверяет допустимый диапазон
func parseOperand(text string, min, max int, name string) (int, error) {
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%s: некорректное целое число %q", name, text)
	}
	if value < min || value > max {
		return 0, fmt.Errorf("%s: значение %d вне диапазона %d..%d", name, value, min, max)
	}
	return value, nil
}
