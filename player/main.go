package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"tale/blocks"
	"tale/parser"
)

func findNestedTalePaths(absDirPath string) []string {
	var talePaths []string

	entries, err := os.ReadDir(absDirPath)
	if err != nil {
		return talePaths
	}

	for _, entry := range entries {
		absPath := path.Join(absDirPath, entry.Name())

		if entry.IsDir() {
			talePaths = append(talePaths, findNestedTalePaths(absPath)...)
		} else if path.Ext(entry.Name()) == ".tale" {
			talePaths = append(talePaths, absPath)
		}
	}

	return talePaths
}

func streamTaleFile(absTalePath string, blockChan chan blocks.Block) {
	p := parser.New(absTalePath)
	block := p.Next()

	for block.Type != blocks.END_OF_BLOCKS {
		blockChan <- block
		block = p.Next()
	}

	blockChan <- block
}

func printBlock(block blocks.Block, depth int) {
	indent := ""
	for i := 0; i < depth; i += 1 {
		indent += "    "
	}

	fmt.Printf("%s%v\n", indent, block.Type)

	indent += "    "
	fmt.Printf("%sHeader: %v\n", indent, block.Header)
	fmt.Printf("%sBody: %v\n", indent, block.Body)
	fmt.Printf("%sChildren:\n", indent)

	for _, child := range block.ChildBlocks {
		printBlock(child, depth + 2)
	}

	fmt.Printf("\n")
}

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	var dirPaths, talePaths []string

	for _, arg := range os.Args[1:] {
		absPath := arg
		if !path.IsAbs(absPath) {
			absPath = path.Join(cwd, absPath)
		}

		switch path.Ext(absPath) {
		case ".tale":
			talePaths = append(talePaths, absPath)
		case "":
			dirPaths = append(dirPaths, absPath)
		default:
			log.Fatalf("Error: Path must be a directory or .tale file %q\n", arg)
		}
	}

	if len(dirPaths) == 0 && len(talePaths) == 0 {
		dirPaths = append(dirPaths, cwd)
	}

	for _, dirPath := range dirPaths {
		talePaths = append(talePaths, findNestedTalePaths(dirPath)...)
	}

	if len(talePaths) == 0 {
		log.Fatal("Error: No .tale files found!")
	}

	blockChan := make(chan blocks.Block)

	for _, talePath := range talePaths {
		go streamTaleFile(talePath, blockChan)
	}

	var streamedBlocks []blocks.Block

	for doneCount := 0; doneCount < len(talePaths); {
		block := <-blockChan

		if block.Type == blocks.END_OF_BLOCKS {
			doneCount += 1
		} else {
			streamedBlocks = append(streamedBlocks, block)
		}
	}

	for _, block := range streamedBlocks {
		printBlock(block, 0)
	}
}
