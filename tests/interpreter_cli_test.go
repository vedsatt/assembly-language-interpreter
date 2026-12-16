package tests

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"asmvm/src/interpretercli"
)

// запускает cli интерпретатора и проверяет код и потоки
func runInterpreter(t *testing.T, args []string, want int) (string, string) {
	t.Helper()
	var output, diagnostics bytes.Buffer
	code := interpretercli.Run(args, &output, &diagnostics)
	if code != want {
		t.Fatalf("код %d вместо %d, ошибки %s", code, want, &diagnostics)
	}
	if code == interpretercli.Success && diagnostics.Len() != 0 {
		t.Fatalf("ошибки при успешном запуске: %s", &diagnostics)
	}
	if code != interpretercli.Success && (output.Len() != 0 || diagnostics.Len() == 0) {
		t.Fatalf("неверные потоки: вывод %q, ошибки %q", &output, &diagnostics)
	}
	return output.String(), diagnostics.String()
}

// проверяет выполнение бинарного файла и диапазон дампа по умолчанию
func TestInterpreterCLI(t *testing.T) {
	input := binaryFile(t, "r1 = -4\nmem[0] = r1\nmem[1] = abs(r1)")
	outputPath := filepath.Join(t.TempDir(), "memory.json")
	args := []string{"-input", input, "-output", outputPath}
	output, _ := runInterpreter(t, args, interpretercli.Success)
	if output != "Выполнено команд: 3\n" {
		t.Fatalf("неверный вывод: %s", output)
	}
	got := readDump(t, outputPath)
	want := memoryDump{Start: 0, End: 7, Values: []int64{-4, 4, 0, 0, 0, 0, 0, 0}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("получено %v, ожидалось %v", got, want)
	}
}

// проверяет справку интерпретатора
func TestInterpreterHelp(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		output, _ := runInterpreter(t, []string{flag}, interpretercli.Success)
		if !strings.Contains(output, "-start") || !strings.Contains(output, "-end") {
			t.Fatalf("неполная справка: %s", output)
		}
	}
}

// проверяет обязательные параметры и неверные диапазоны
func TestInterpreterArgumentErrors(t *testing.T) {
	cases := [][]string{
		nil, {"-input", "x.bin"}, {"-output", "x.json"},
		{"-unknown"}, {"-input"}, {"program.bin"},
		{"-input", "x.bin", "-output", "x.json", "-start", "-1"},
		{"-input", "x.bin", "-output", "x.json", "-start", "8", "-end", "7"},
		{"-input", "x.bin", "-output", "x.json", "-end", "134217728"},
		{"-input", "x.bin", "-output", "x.json", "-end", "text"},
	}
	for _, args := range cases {
		runInterpreter(t, args, interpretercli.UsageError)
	}
}

// проверяет ошибки вывода справки и сообщения о выполнении
func TestInterpreterOutputErrors(t *testing.T) {
	input := binaryFile(t, "r0 = 1")
	outputPath := filepath.Join(t.TempDir(), "memory.json")
	cases := [][]string{{"--help"}, {"-input", input, "-output", outputPath}}
	for _, args := range cases {
		var diagnostics bytes.Buffer
		code := interpretercli.Run(args, brokenWriter{}, &diagnostics)
		if code != interpretercli.Failure || diagnostics.Len() == 0 {
			t.Fatalf("код %d, ошибки %q", code, &diagnostics)
		}
	}
}
