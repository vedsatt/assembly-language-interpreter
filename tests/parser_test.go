package tests

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"asmvm/src/assembler"
)

var specification = []assembler.Instruction{
	{A: 4, B: 10, C: 397},
	{A: 0, B: 505, C: 11},
	{A: 3, B: 988, C: 3},
	{A: 5, B: 642, C: 12},
}

// сравнивает поля всех четырех команд с тестами из задания
func TestSpecification(t *testing.T) {
	file, err := os.Open("../examples/spec.asm")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	got, err := assembler.Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, specification) {
		t.Fatalf("получено %v, ожидалось %v", got, specification)
	}
}

// проверяет отдельные команды, пробелы и границы операндов
func TestParseCommands(t *testing.T) {
	for _, test := range validCases {
		t.Run(test.name, func(t *testing.T) {
			got, err := assembler.Parse(strings.NewReader(test.source))
			if err != nil {
				t.Fatal(err)
			}
			want := []assembler.Instruction{test.want}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("получено %v, ожидалось %v", got, want)
			}
		})
	}
}

// проверяет комментарии, пустые строки и порядок команд
func TestCommentsAndLines(t *testing.T) {
	source := "# начало\r\n\r\nr10 = 397 # константа\r\n" +
		"r11 = mem[505]\r\nmem[988] = r3\r\nmem[642] = abs(r12)"
	got, err := assembler.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, specification) {
		t.Fatalf("получено %v, ожидалось %v", got, specification)
	}
}
