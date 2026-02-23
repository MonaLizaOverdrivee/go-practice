package file

import (
	"os"
)

type Acc = interface{}

func ReadFile(fileName string) []byte {
	content, _ := os.ReadFile(fileName)

	return content
}

func WriteFile(content []byte, fileName string) {
	file, _ := os.Create(fileName)

	file.Write(content)
}
