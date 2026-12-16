package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"asmvm/src/assembler"
	"asmvm/src/vm"
)

type memoryDump struct {
	Start  int     `json:"start"`
	End    int     `json:"end"`
	Values []int64 `json:"values"`
}

// собирает машинный код из текста для теста
func buildProgram(t *testing.T, source string) []byte {
	t.Helper()
	program, err := assembler.Parse(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	data, err := assembler.Encode(program)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// собирает и выполняет тестовую программу
func executeSource(t *testing.T, source string) *vm.Machine {
	t.Helper()
	machine, err := vm.Execute(buildProgram(t, source))
	if err != nil {
		t.Fatal(err)
	}
	return machine
}

// сравнивает выбранные ячейки памяти с ожидаемыми значениями
func assertMemory(t *testing.T, machine *vm.Machine, start int, want []int64) {
	t.Helper()
	for index, expected := range want {
		address := start + index
		got, err := machine.Read(address)
		if err != nil || got != expected {
			t.Fatalf("ячейка %d: получено %d, %v, ожидалось %d", address, got, err, expected)
		}
	}
}

// читает исходник примера
func exampleSource(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "examples", name+".asm"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// читает json с дампом памяти
func readDump(t *testing.T, path string) memoryDump {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var result memoryDump
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// сохраняет тестовую бинарную программу во временный файл
func binaryFile(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program.bin")
	if err := os.WriteFile(path, buildProgram(t, source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
