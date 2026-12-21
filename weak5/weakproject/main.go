package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileResult struct {
	FileName  string
	Content   string
	WordCount int
}

func processFile(filePath string, resCh chan FileResult, errCh chan error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		errCh <- fmt.Errorf("Khalad akhrinta faylka [%s]: %v", filePath, err)
		return
	}

	text := string(data)
	words := len(strings.Fields(text))

	resCh <- FileResult{
		FileName:  filePath,
		Content:   text,
		WordCount: words,
	}
}

func main() {
	defer fmt.Println("\n=== Processing-kii dhammaan faylashu wuu soo gabagaboobay ===")

	files := []string{
		filepath.Join("files", "file1.txt"),
		filepath.Join("files", "file2.txt"),
		filepath.Join("files", "file3.txt"),
	}

	resultChannel := make(chan FileResult)
	errorChannel := make(chan error)

	for _, file := range files {
		go processFile(file, resultChannel, errorChannel)
	}

	var combinedContent strings.Builder
	totalWords := 0

	for i := 0; i < len(files); i++ {
		select {
		case res := <-resultChannel:
			fmt.Printf("La akhriyey: %s (Erayada: %d)\n", res.FileName, res.WordCount)
			combinedContent.WriteString(fmt.Sprintf("--- %s ---\n%s\n\n", res.FileName, res.Content))
			totalWords += res.WordCount
		case err := <-errorChannel:
			fmt.Println(err)
		}
	}

	fmt.Println("\n========================================")
	fmt.Println("NATIIJADA LA ISKU DARAY (COMBINED):")
	fmt.Println("========================================")
	fmt.Print(combinedContent.String())
	fmt.Printf("Wadarta guud ee erayada dhammaan faylasha: %d\n", totalWords)
}
