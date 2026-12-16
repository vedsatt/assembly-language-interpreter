package tests

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"asmvm/src/assembler"
)

// проверяет восстановление полей из байтов задания
func TestDecodeSpecification(t *testing.T) {
	for index, want := range specification {
		offset := index * assembler.InstructionSize
		got, err := assembler.DecodeInstruction(specificationBytes[offset : offset+assembler.InstructionSize])
		if err != nil || got != want {
			t.Fatalf("получено %v, %v, ожидалось %v", got, err, want)
		}
	}
}

// проверяет восстановление знака и граничных значений
func TestDecodeBounds(t *testing.T) {
	for _, test := range encodingCases {
		t.Run(test.name, func(t *testing.T) {
			want, err := assembler.Parse(strings.NewReader(test.source))
			if err != nil {
				t.Fatal(err)
			}
			got, err := assembler.DecodeInstruction(test.want)
			if err != nil || !reflect.DeepEqual([]assembler.Instruction{got}, want) {
				t.Fatalf("получено %v, %v, ожидалось %v", got, err, want)
			}
		})
	}
}

// проверяет длину команды, неизвестные коды и лишние биты
func TestDecodeInvalid(t *testing.T) {
	cases := [][]byte{
		nil, {0, 0, 0, 0}, {0, 0, 0, 0, 0, 0},
		{1, 0, 0, 0, 0}, {2, 0, 0, 0, 0}, {6, 0, 0, 0, 0}, {7, 0, 0, 0, 0},
		{4, 0, 0, 0x20, 0}, {0, 0, 0, 0, 0x08}, {3, 0, 0, 0, 0x80},
	}
	for _, data := range cases {
		if _, err := assembler.DecodeInstruction(data); err == nil {
			t.Fatalf("принята неверная команда: % X", data)
		}
	}
}

// проверяет, что обратная упаковка принятой команды сохраняет байты
func FuzzDecode(f *testing.F) {
	for _, test := range encodingCases {
		f.Add(test.want)
	}
	f.Add([]byte{1, 0, 0, 0, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		command, err := assembler.DecodeInstruction(data)
		if err != nil {
			return
		}
		encoded, err := assembler.Encode([]assembler.Instruction{command})
		if err != nil || !bytes.Equal(encoded, data) {
			t.Fatalf("байты % X превратились в % X, ошибка %v", data, encoded, err)
		}
	})
}
