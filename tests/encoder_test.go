package tests

import (
	"bytes"
	"strings"
	"testing"

	"asmvm/src/assembler"
)

var specificationBytes = []byte{
	0x54, 0x8D, 0x01, 0x00, 0x00,
	0xC8, 0x0F, 0x00, 0xC0, 0x02,
	0xE3, 0x1E, 0x00, 0xC0, 0x00,
	0x15, 0x14, 0x00, 0x00, 0x03,
}

// сравнивает машинный код всех команд с байтами из задания
func TestEncodeSpecification(t *testing.T) {
	got, err := assembler.Encode(specification)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, specificationBytes) {
		t.Fatalf("получено % X, ожидалось % X", got, specificationBytes)
	}
}

// проверяет упаковку нулей, границ и отрицательных констант
func TestEncodeBounds(t *testing.T) {
	for _, test := range encodingCases {
		t.Run(test.name, func(t *testing.T) {
			program, err := assembler.Parse(strings.NewReader(test.source))
			if err != nil {
				t.Fatal(err)
			}
			got, err := assembler.Encode(program)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, test.want) {
				t.Fatalf("получено % X, ожидалось % X", got, test.want)
			}
		})
	}
}

// проверяет, что неверные поля не обрезаются при упаковке
func TestEncodeInvalidFields(t *testing.T) {
	for _, test := range invalidInstructions {
		t.Run(test.name, func(t *testing.T) {
			program := []assembler.Instruction{specification[0], test.command}
			data, err := assembler.Encode(program)
			if err == nil || !strings.Contains(err.Error(), "команда 2:") {
				t.Fatalf("ожидалась ошибка второй команды, получено %v", err)
			}
			if data != nil {
				t.Fatalf("при ошибке получен частичный машинный код: % X", data)
			}
		})
	}
}

// проверяет отказ от пустой программы
func TestEncodeEmptyProgram(t *testing.T) {
	data, err := assembler.Encode(nil)
	if err == nil || data != nil {
		t.Fatalf("ожидалась ошибка, получено % X, %v", data, err)
	}
}
