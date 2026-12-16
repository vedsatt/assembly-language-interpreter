package cli

import (
	"flag"
	"fmt"
	"io"
)

type options struct {
	inputPath  string
	outputPath string
	testMode   bool
}

const usage = `Usage: assembler -input program.asm -output program.bin [-test]

  -input   исходный файл
  -output  путь к бинарному файлу для следующего этапа
  -test    вывести поля команд A, B, C
`

// читает параметры запуска и проверяет обязательные пути
func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("assembler", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.inputPath, "input", "", "")
	flags.StringVar(&opts.outputPath, "output", "", "")
	flags.BoolVar(&opts.testMode, "test", false, "")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 0 {
		return options{}, fmt.Errorf("лишние аргументы: %v", flags.Args())
	}
	if opts.inputPath == "" || opts.outputPath == "" {
		return options{}, fmt.Errorf("нужны параметры -input и -output")
	}
	return opts, nil
}
