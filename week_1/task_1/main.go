package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type wordCount struct {
	Word  string
	Count int
}

func main() {
	pntr_file_path := flag.String("file_path", "", "Путь до файла:")
	pntr_min_word_length := flag.Int("min_word_length", 1, "Мин кол-во букв в слове:")
	flag.Parse()

	validateFilePath(*pntr_file_path)

	file, err := os.Open(*pntr_file_path)
	if err != nil {
		log.Fatal("Error opening file:", err)
	}
	defer file.Close()

	words_number := handleFile(file, *pntr_min_word_length)
	sorted_words := sortWords(words_number)
	printTop10FrequentWords(sorted_words)
}

func validateFilePath(file_path string) {
	if file_path == "" {
		fmt.Println("Ошибка: необходимо указать путь до файла")
		fmt.Println("Использование: go run program -file_path=/path/to/file -min_word_length=1")
		os.Exit(1)
	}
}

func handleFile(file *os.File, min_word_length int) map[string]int {
	words_number := make(map[string]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		words := strings.Fields(line)

		for _, word := range words {
			clean_word := strings.ToLower(strings.TrimFunc(word, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsNumber(r)
			}))

			if utf8.RuneCountInString(clean_word) >= min_word_length {
				words_number[clean_word]++
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file:", err)
	}

	return words_number
}

func sortWords(words_number map[string]int) []wordCount {
	sorted_words := make([]wordCount, 0, len(words_number))
	for word, count := range words_number {
		sorted_words = append(sorted_words, wordCount{word, count})
	}

	sort.Slice(sorted_words, func(i, j int) bool {
		return sorted_words[i].Count > sorted_words[j].Count
	})

	return sorted_words
}

func printTop10FrequentWords(sorted_words []wordCount) {
	fmt.Println("Топ-10 самых частых слов:")
	for i := 0; i < 10 && i < len(sorted_words); i++ {
		fmt.Printf("%d. %s: %d\n", i+1, sorted_words[i].Word, sorted_words[i].Count)
	}
}
