package tests

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"asmvm/src/cli"
)

const specificationOutput = "A=4, B=10, C=397\n" +
	"A=0, B=505, C=11\n" +
	"A=3, B=988, C=3\n" +
	"A=5, B=642, C=12\n"

// проверяет вывод полей из спецификации в тестовом режиме
func TestCLITestMode(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "program.bin")
	args := []string{"-input", "../examples/spec.asm", "-output", outputPath, "-test"}
	var output, diagnostics bytes.Buffer
	code := cli.Run(args, &output, &diagnostics)
	if code != cli.Success || diagnostics.String() != "" {
		t.Fatalf("код %d, ошибки: %s", code, &diagnostics)
	}
	if output.String() != specificationOutput {
		t.Fatalf("неверный вывод: %s", &output)
	}
	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("на первом этапе бинарный файл не должен создаваться: %v", err)
	}
}

// проверяет вывод количества разобранных команд
func TestCLIWithoutTestMode(t *testing.T) {
	args := []string{"-input", "../examples/spec.asm", "-output", "program.bin"}
	var output, diagnostics bytes.Buffer
	code := cli.Run(args, &output, &diagnostics)
	if code != cli.Success || diagnostics.String() != "" {
		t.Fatalf("код %d, ошибки: %s", code, &diagnostics)
	}
	if output.String() != "Разобрано команд: 4\n" {
		t.Fatalf("неверный вывод: %s", &output)
	}
}

// проверяет справку без обязательных аргументов
func TestCLIHelp(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		var output, diagnostics bytes.Buffer
		code := cli.Run([]string{flag}, &output, &diagnostics)
		if code != cli.Success || diagnostics.String() != "" {
			t.Fatalf("код %d, ошибки: %s", code, &diagnostics)
		}
		if !strings.Contains(output.String(), "-input") {
			t.Fatalf("нет справки: %s", &output)
		}
	}
}

// проверяет ошибки аргументов и отсутствие входного файла
func TestCLIErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.asm")
	cases := []struct {
		name string
		args []string
		code int
	}{
		{"no arguments", nil, cli.UsageError},
		{"no output", []string{"-input", "x.asm"}, cli.UsageError},
		{"no input", []string{"-output", "x.bin"}, cli.UsageError},
		{"unknown flag", []string{"-unknown"}, cli.UsageError},
		{"missing flag value", []string{"-input"}, cli.UsageError},
		{"positional argument", []string{"program.asm"}, cli.UsageError},
		{"missing file", []string{"-input", missing, "-output", "x.bin"}, cli.Failure},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var output, diagnostics bytes.Buffer
			code := cli.Run(test.args, &output, &diagnostics)
			if code != test.code || output.String() != "" || diagnostics.String() == "" {
				t.Fatalf("код %d, вывод %q, ошибки %q", code, &output, &diagnostics)
			}
		})
	}
}

// проверяет ошибку в файле без частичного вывода команд
func TestCLIInvalidProgram(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "invalid.asm")
	if err := os.WriteFile(input, []byte("r1 = 5\nr32 = 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-input", input, "-output", filepath.Join(dir, "out.bin"), "-test"}
	var output, diagnostics bytes.Buffer
	code := cli.Run(args, &output, &diagnostics)
	if code != cli.Failure || output.String() != "" {
		t.Fatalf("код %d, вывод %q", code, &output)
	}
	if !strings.Contains(diagnostics.String(), "строка 2:") {
		t.Fatalf("нет номера строки: %s", &diagnostics)
	}
}

type brokenWriter struct{}

// имитирует ошибку записи
func (brokenWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

// проверяет ошибки вывода справки, полей и количества команд
func TestCLIWriteErrors(t *testing.T) {
	base := []string{"-input", "../examples/spec.asm", "-output", "x.bin"}
	cases := [][]string{{"--help"}, base, append(base, "-test")}
	for _, args := range cases {
		var diagnostics bytes.Buffer
		code := cli.Run(args, brokenWriter{}, &diagnostics)
		if code != cli.Failure || diagnostics.String() == "" {
			t.Fatalf("код %d, ошибки %q", code, &diagnostics)
		}
	}
}
