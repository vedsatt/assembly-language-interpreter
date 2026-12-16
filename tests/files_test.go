package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"asmvm/src/cli"
)

// сравнивает содержимое бинарного файла с ожидаемыми байтами
func assertFileBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("в файле % X, ожидалось % X", got, want)
	}
}

// проверяет перезапись результата без остатка старых байтов
func TestReplaceBinary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.bin")
	old := append(append([]byte{}, specificationBytes...), specificationBytes...)
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	var output, diagnostics bytes.Buffer
	args := []string{"-input", "../examples/spec.asm", "-output", path}
	if code := cli.Run(args, &output, &diagnostics); code != cli.Success {
		t.Fatalf("код %d, ошибки %s", code, &diagnostics)
	}
	assertFileBytes(t, path, specificationBytes)
}

// проверяет сохранность старого результата при ошибке в исходнике
func TestInvalidSourcePreservesOutput(t *testing.T) {
	dir := t.TempDir()
	input, outputPath := filepath.Join(dir, "bad.asm"), filepath.Join(dir, "old.bin")
	if err := os.WriteFile(input, []byte("r1 = 1\nbad\n"), 0600); err != nil {
		t.Fatal(err)
	}
	old := []byte{0x11, 0x22, 0x33}
	if err := os.WriteFile(outputPath, old, 0600); err != nil {
		t.Fatal(err)
	}
	var output, diagnostics bytes.Buffer
	args := []string{"-input", input, "-output", outputPath, "-test"}
	if code := cli.Run(args, &output, &diagnostics); code != cli.Failure {
		t.Fatalf("ожидалась ошибка, получен код %d", code)
	}
	assertFileBytes(t, outputPath, old)
}

// проверяет ошибки записи в каталог и отсутствующую папку
func TestOutputPathErrors(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{dir, filepath.Join(dir, "missing", "program.bin")} {
		var output, diagnostics bytes.Buffer
		args := []string{"-input", "../examples/spec.asm", "-output", path}
		code := cli.Run(args, &output, &diagnostics)
		if code != cli.Failure || output.String() != "" || diagnostics.String() == "" {
			t.Fatalf("код %d, вывод %q, ошибки %q", code, &output, &diagnostics)
		}
	}
}

// проверяет защиту исходного файла от перезаписи
func TestInputAsOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.asm")
	source := []byte("r1 = 7\n")
	if err := os.WriteFile(path, source, 0600); err != nil {
		t.Fatal(err)
	}
	assertSameFileRejected(t, path, path)
	assertFileBytes(t, path, source)
}

// проверяет ту же защиту при записи через ссылку на исходник
func TestInputAliasAsOutput(t *testing.T) {
	for _, kind := range []string{"symbolic", "hard"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			input, alias := filepath.Join(dir, "source.asm"), filepath.Join(dir, "alias.bin")
			source := []byte("r1 = 7\n")
			if err := os.WriteFile(input, source, 0600); err != nil {
				t.Fatal(err)
			}
			link := os.Symlink
			if kind == "hard" {
				link = os.Link
			}
			if err := link(input, alias); err != nil {
				t.Skipf("ссылки недоступны: %v", err)
			}
			assertSameFileRejected(t, input, alias)
			assertFileBytes(t, input, source)
		})
	}
}

// проверяет сообщение при совпадении исходного и выходного файла
func assertSameFileRejected(t *testing.T, input, outputPath string) {
	t.Helper()
	var output, diagnostics bytes.Buffer
	args := []string{"-input", input, "-output", outputPath}
	code := cli.Run(args, &output, &diagnostics)
	if code != cli.Failure || output.String() != "" {
		t.Fatalf("код %d, вывод %q", code, &output)
	}
	if !strings.Contains(diagnostics.String(), "должны различаться") {
		t.Fatalf("неожиданная ошибка: %s", &diagnostics)
	}
}
