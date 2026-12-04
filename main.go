package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"vcf-tool/formats"
	"vcf-tool/model"
	"vcf-tool/util"
)

type CommandLine struct {
	InputFile      string
	OutputFile     string
	PrintCSVFields bool
}

func usage() {
	fmt.Printf("%s <file>\n", filepath.Base(os.Args[0]))
	fmt.Println()
	fmt.Println("Supported file extensions:")
	fmt.Println("    txt,csv")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("        --out                 output file")
	fmt.Println("        --print-csv-fields    prints how should look csv file")
	os.Exit(0)
}

func parseCommandLine() CommandLine {
	var outputFile string
	var printCSVFields bool

	flag.Usage = usage
	flag.StringVar(&outputFile, "out", "", "")
	flag.BoolVar(&printCSVFields, "print-csv-fields", false, "")
	flag.Parse()

	if printCSVFields {
		fmt.Println("phone,email,firstname,lastname,note")
		fmt.Println("* do not add those to your csv file")
		os.Exit(0)
	}

	if flag.NArg() < 1 {
		flag.Usage()
	}

	inputFile := flag.Arg(0)

	if outputFile == "" {
		outputFile = util.FileNameWithoutExtension(inputFile) + ".vcf"
	}

	return CommandLine{InputFile: inputFile, OutputFile: outputFile, PrintCSVFields: printCSVFields}
}

func main() {
	args := parseCommandLine()

	var reader formats.Reader
	var writer formats.Writer
	var err error

	inputFile := args.InputFile
	switch filepath.Ext(inputFile) {
	case ".csv":
		reader, err = formats.NewCSVReader(inputFile)
	case ".txt":
		reader, err = formats.NewTxtReader(inputFile)
	default:
		fmt.Fprintln(os.Stderr, "Unknown file extension. See --help")
		os.Exit(1)
	}
	if err != nil {
		panic(err)
	}
	defer reader.Close()

	writer, err = formats.NewVCFWriter(args.OutputFile)
	if err != nil {
		panic(err)
	}
	defer writer.Close()

	for {
		p, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else if err == model.ErrEmptyLine {
				continue
			}
		}
		writer.Write(p)
	}
}
