package main

import (
	"bufio"
	"fmt"
	"os"
	t "formatter/formatter"
)

func ReadAndWrite() {
	files := os.Args

	if len(files) != 3 {
		fmt.Println("Run program with the command below\ngo run . <input file name> <output file name>")
		return
	}

	file1, err := os.Open(files[1])
	if err != nil {
		fmt.Println(fmt.Errorf("%q", err)) 
		return
	}
	file2, err := os.Create(files[2])
	if err != nil {
		fmt.Println(fmt.Errorf("%q", err))
		return
	}
	defer file1.Close()
	defer file2.Close()

	reader := bufio.NewScanner(file1)
	writer := bufio.NewWriter(file2)

	if reader.Err() != nil {
		fmt.Println(fmt.Errorf("%q", reader.Err()))
	}
	for reader.Scan(){
		text := reader.Text()
		text = t.Headings(text)
		text = t.List(text)
		text = t.Links(text)
		writer.WriteString(text);writer.WriteString("\n")
	}
	writer.Flush()
}

func main() {
	ReadAndWrite()
}
