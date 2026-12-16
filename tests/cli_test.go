package tests

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"asmvm/src/cli"
)

const specificationOutput = "0x54, 0x8D, 0x01, 0x00, 0x00\n" +
	"0xC8, 0x0F, 0x00, 0xC0, 0x02\n" +
	"0xE3, 0x1E, 0x00, 0xC0, 0x00\n" +
	"0x15, 0x14, 0x00, 0x00, 0x03\n" +
	"Размер файла: 20 байт\n"

// проверяет байты из спецификации на экране и в файле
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
	assertFileBytes(t, outputPath, specificationBytes)
}

// проверяет запись файла и вывод его размера без тестового режима
func TestCLIWithoutTestMode(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "program.bin")
	args := []string{"-input", "../examples/spec.asm", "-output", outputPath}
	var output, diagnostics bytes.Buffer
	code := cli.Run(args, &output, &diagnostics)
	if code != cli.Success || diagnostics.String() != "" {
		t.Fatalf("код %d, ошибки: %s", code, &diagnostics)
	}
	if output.String() != "Размер файла: 20 байт\n" {
		t.Fatalf("неверный вывод: %s", &output)
	}
	assertFileBytes(t, outputPath, specificationBytes)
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

// проверяет ошибки вывода справки, байтов и размера файла
func TestCLIWriteErrors(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "program.bin")
	base := []string{"-input", "../examples/spec.asm", "-output", outputPath}
	cases := [][]string{{"--help"}, base, append(base, "-test")}
	for _, args := range cases {
		var diagnostics bytes.Buffer
		code := cli.Run(args, brokenWriter{}, &diagnostics)
		if code != cli.Failure || diagnostics.String() == "" {
			t.Fatalf("код %d, ошибки %q", code, &diagnostics)
		}
	}
}
