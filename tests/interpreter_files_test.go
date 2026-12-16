package tests

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"asmvm/src/interpretercli"
)

// проверяет сохранность старого дампа при поврежденной программе
func TestInterpreterBadBinary(t *testing.T) {
	cases := [][]byte{nil, {0, 0}, {1, 0, 0, 0, 0}, {4, 0, 0, 0x20, 0}}
	for _, data := range cases {
		dir := t.TempDir()
		input, output := filepath.Join(dir, "bad.bin"), filepath.Join(dir, "memory.json")
		if err := os.WriteFile(input, data, 0600); err != nil {
			t.Fatal(err)
		}
		old := []byte("старый результат")
		if err := os.WriteFile(output, old, 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"-input", input, "-output", output}
		runInterpreter(t, args, interpretercli.Failure)
		assertFileBytes(t, output, old)
	}
}

// проверяет отсутствие входа, неверный путь дампа и очистку временных файлов
func TestInterpreterFileErrors(t *testing.T) {
	dir := t.TempDir()
	input := binaryFile(t, "r0 = 1")
	cases := [][]string{
		{"-input", filepath.Join(dir, "missing.bin"), "-output", filepath.Join(dir, "out.json")},
		{"-input", input, "-output", filepath.Join(dir, "missing", "out.json")},
		{"-input", input, "-output", dir},
	}
	for _, args := range cases {
		runInterpreter(t, args, interpretercli.Failure)
	}
	leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(dir), ".dump-*"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("остались временные файлы: %v, %v", leftovers, err)
	}
}

// проверяет защиту бинарной программы от перезаписи дампом
func TestInterpreterInputAsOutput(t *testing.T) {
	input := binaryFile(t, "r0 = 1")
	before, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-input", input, "-output", input}
	_, message := runInterpreter(t, args, interpretercli.Failure)
	if !strings.Contains(message, "разными файлами") {
		t.Fatalf("неожиданная ошибка: %s", message)
	}
	assertFileBytes(t, input, before)
}

// проверяет защиту исходного файла через символическую и жесткую ссылки
func TestInterpreterAliasAsOutput(t *testing.T) {
	for _, kind := range []string{"symbolic", "hard"} {
		t.Run(kind, func(t *testing.T) {
			input := binaryFile(t, "r0 = 1")
			alias := filepath.Join(t.TempDir(), "memory.json")
			link := os.Symlink
			if kind == "hard" {
				link = os.Link
			}
			if err := link(input, alias); err != nil {
				t.Skipf("ссылки недоступны: %v", err)
			}
			args := []string{"-input", input, "-output", alias}
			runInterpreter(t, args, interpretercli.Failure)
			assertFileBytes(t, input, buildProgram(t, "r0 = 1"))
		})
	}
}

// проверяет замену старого дампа новым результатом
func TestInterpreterReplacesDump(t *testing.T) {
	input := binaryFile(t, "r0 = -3\nmem[5] = abs(r0)")
	output := filepath.Join(t.TempDir(), "memory.json")
	if err := os.WriteFile(output, []byte("старые данные"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-input", input, "-output", output, "-start", "5", "-end", "5"}
	runInterpreter(t, args, interpretercli.Success)
	got := readDump(t, output)
	want := memoryDump{Start: 5, End: 5, Values: []int64{3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("неверный дамп: %v", got)
	}
}
