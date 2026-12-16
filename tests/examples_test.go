package tests

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"

	"asmvm/src/cli"
	"asmvm/src/interpretercli"
)

// собирает пример через cli ассемблера
func assembleExample(t *testing.T, name string) string {
	t.Helper()
	input := filepath.Join("..", "examples", name+".asm")
	outputPath := filepath.Join(t.TempDir(), "program.bin")
	var output, diagnostics bytes.Buffer
	code := cli.Run([]string{"-input", input, "-output", outputPath}, &output, &diagnostics)
	if code != cli.Success || diagnostics.Len() != 0 {
		t.Fatalf("сборка примера: код %d, ошибки %s", code, &diagnostics)
	}
	return outputPath
}

// проверяет весь путь от исходника до дампа памяти на пяти примерах
func TestExamplesPipeline(t *testing.T) {
	cases := []struct {
		name     string
		commands int
	}{{"copy", 32}, {"abs", 8}, {"vector_mixed", 32}, {"vector_negative", 32}, {"vector_edges", 32}}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			want := readDump(t, filepath.Join("..", "examples", test.name+".expected.json"))
			input := assembleExample(t, test.name)
			outputPath := filepath.Join(t.TempDir(), "memory.json")
			args := []string{"-input", input, "-output", outputPath,
				"-start", strconv.Itoa(want.Start), "-end", strconv.Itoa(want.End)}
			output, _ := runInterpreter(t, args, interpretercli.Success)
			if output != fmt.Sprintf("Выполнено команд: %d\n", test.commands) {
				t.Fatalf("неверный вывод: %s", output)
			}
			if got := readDump(t, outputPath); !reflect.DeepEqual(got, want) {
				t.Fatalf("получено %v, ожидалось %v", got, want)
			}
		})
	}
}
