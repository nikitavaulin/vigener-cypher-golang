package main

import (
	"fmt"
	"strings"

	"github.com/nikitavaulin/vigener-cypher-golang/internal/menu"
	"github.com/nikitavaulin/vigener-cypher-golang/internal/vigener_cypher"
)

func main() {
	fmt.Println("=== ШИФРОВАЛЬЩИК ВИЖЕНЕРА ===")
	fmt.Println("Для выхода из программы в любой момент нажмите Ctrl+C")

	for {
		executeWorkflow()

		choice := menu.GetNextActionChoice()
		if choice == menu.ExitChoice {
			fmt.Println("\nСпасибо за использование программы! До свидания.")
			break
		}
		fmt.Println("\n" + strings.Repeat("=", 50))
	}
}

func executeWorkflow() {
	mode := menu.GetModeChoice()

	alphabet := menu.GetAlphabetChoice()

	gammaWay := menu.GetGammaGenerationWayChoice()

	secretKey := menu.GetSecretKey(alphabet)

	cfg := vigener_cypher.NewConfig(secretKey, gammaWay, alphabet)

	switch mode {
	case menu.EncodeMode:
		encoder := vigener_cypher.NewEncoder(*cfg)
		text := menu.GetOpenText()
		result := encoder.Encode(text)
		handleResult(result, nil, "Зашифрованное сообщение")

	case menu.DecodeMode:
		decoder := vigener_cypher.NewDecoder(*cfg)
		text := menu.GetCypherText()
		result := decoder.Decode(text)
		handleResult(result, nil, "Расшифрованное сообщение")
	}
}

func handleResult(result string, err error, msg string) {
	if err != nil {
		fmt.Printf("\nОшибка: %v\n", err)
	} else {
		menu.PrintResult(msg, result)
	}
}
