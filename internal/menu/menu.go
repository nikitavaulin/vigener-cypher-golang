package menu

import (
	"fmt"
	"slices"

	"github.com/nikitavaulin/vigener-cypher-golang/internal/vigener_cypher"
)

type VigenerMode string

const (
	line        string      = "====================================="
	EncodeMode  VigenerMode = "encode"
	DecodeMode  VigenerMode = "decode"
	RuAlphabet  string      = "ru"
	EngAlphabet string      = "en"
	NextChoice  int         = 1
	ExitChoice  int         = 0
)

func PrintWelcomeMenu() {
	fmt.Printf("\n%s ШИВРОВАЛЬЩИК ВИЖЕНЕРА %s\n", line, line)
}

func PrintChooseMode() {
	fmt.Println("\nВыберете режим работы:")
	fmt.Printf("1. Зашифровать сообщение - '%s'\n", EncodeMode)
	fmt.Printf("2. Расшифровать сообщение - '%s'\n", DecodeMode)
	fmt.Print("\n>>> ")
}

func PrintChooseContinueOrExit() {
	fmt.Println("\nВыберете действие:")
	fmt.Printf("1. Начать заново\n")
	fmt.Printf("2. Завершить работу\n")
	fmt.Println("Введите номер:")
	fmt.Print("\n>>> ")
}

func PrintChooseAlphabet() {
	fmt.Println("\nВыберете алфавит сообщения:")
	fmt.Printf("1. Русский - '%s'\n", RuAlphabet)
	fmt.Printf("2. Английский - '%s'\n", EngAlphabet)
	fmt.Print("\n>>> ")
}

func PrintChooseGammaGenerationWay() {
	fmt.Println("\nВыберете способ формирования гаммы:")
	fmt.Printf("1. '%s'\n", vigener_cypher.ByKeyRepeat)
	fmt.Printf("2. '%s'\n", vigener_cypher.ByOpenTextSelfKey)
	fmt.Printf("3. '%s'\n", vigener_cypher.ByCypherSelfKey)
	fmt.Println("Введите номер:")
	fmt.Print("\n>>> ")
}

func PrintKeyInput() {
	fmt.Println("\nВведите секретный ключ:")
	fmt.Print(">>> ")
}

func PrintOpenTextInput() {
	fmt.Println("\nВведите Ваше сообщение:")
	fmt.Print(">>> ")
}

func PrintCypherTextInput() {
	fmt.Println("\nВведите зашифрованное сообщение:")
	fmt.Print(">>> ")
}

func PrintResult(msg, result string) {
	fmt.Println(msg)
	fmt.Printf("<<< %s\n", result)
	fmt.Println(line + line)
}

func GetNextActionChoice() int {
	choice := GetStringInput(PrintChooseContinueOrExit, "1", "2")
	switch choice {
	case "1":
		return NextChoice
	case "2":
		return ExitChoice
	}
	return ExitChoice
}

func GetOpenText() string {
	return GetStringInput(PrintOpenTextInput)
}

func GetCypherText() string {
	return GetStringInput(PrintCypherTextInput)
}

func GetSecretKey(alphabet vigener_cypher.Alphabet) string {
	var key string
	for {
		key = GetStringInput(PrintKeyInput)
		if vigener_cypher.AllInAlphabet(string(alphabet), key) {
			break
		}
		fmt.Printf("\nОшибка: все символы ключа должны принадлежать алфавиту: %s\n", alphabet)
	}
	return key
}

func GetAlphabetChoice() vigener_cypher.Alphabet {
	alphabet := GetStringInput(PrintChooseAlphabet, RuAlphabet, EngAlphabet)
	switch alphabet {
	case RuAlphabet:
		return vigener_cypher.RU
	case EngAlphabet:
		return vigener_cypher.EN
	}
	return vigener_cypher.RU
}

func GetGammaGenerationWayChoice() vigener_cypher.GammaGenerationWay {
	way := GetStringInput(PrintChooseGammaGenerationWay, "1", "2", "3")
	switch way {
	case "1":
		return vigener_cypher.ByKeyRepeat
	case "2":
		return vigener_cypher.ByOpenTextSelfKey
	case "3":
		return vigener_cypher.ByCypherSelfKey
	}
	return vigener_cypher.ByKeyRepeat
}

func GetModeChoice() VigenerMode {
	buf := GetStringInput(PrintChooseMode, string(EncodeMode), string(DecodeMode))
	return VigenerMode(buf)
}

func GetStringInput(printMsg func(), validStrings ...string) string {
	isValid := false
	var inputStr string

	for !isValid {
		printMsg()

		_, err := fmt.Scan(&inputStr)
		if err != nil {
			fmt.Printf("\nОшибка чтения строки: %v\n", err)
			continue
		}

		if len(validStrings) != 0 && !slices.Contains(validStrings, inputStr) {
			fmt.Printf("\nОшибка: введенное значение отсутствует в ожидаемых. Ожидалось: %v, Получено: %v\n", validStrings, inputStr)
			continue
		}

		isValid = true
	}

	return inputStr
}
