package vm

import (
	"bufio"
	"fmt"
	"io"

	"asmvm/src/assembler"
)

// проверяет границы диапазона памяти
func CheckRange(start, end int) error {
	if start < 0 || end > assembler.MaxAddress || start > end {
		return fmt.Errorf("нужен диапазон 0 <= start <= end <= %d", assembler.MaxAddress)
	}
	return nil
}

// записывает выбранный диапазон памяти в json
func (machine *Machine) WriteDump(output io.Writer, start, end int) error {
	if err := CheckRange(start, end); err != nil {
		return err
	}
	writer := bufio.NewWriter(output)
	if _, err := fmt.Fprintf(writer, "{\n  \"start\": %d,\n  \"end\": %d,\n  \"values\": [", start, end); err != nil {
		return err
	}
	for address := start; address <= end; address++ {
		separator := ""
		if address > start {
			separator = ", "
		}
		if _, err := fmt.Fprintf(writer, "%s%d", separator, machine.memory[address]); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(writer, "]\n}\n"); err != nil {
		return err
	}
	return writer.Flush()
}
