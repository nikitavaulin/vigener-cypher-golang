package vigener_cypher

type Alphabet string

const (
	RUud Alphabet = "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюя"
	RUu  Alphabet = "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ"
	RUd  Alphabet = "абвгдеёжзийклмнопрстуфхцчшщъыьэюя"
	ENud Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	ENu  Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	ENd  Alphabet = "abcdefghijklmnopqrstuvwxyz"
)

type CharacterConverter struct {
	charToIndex map[rune]int
	indexToChar []rune
}

func NewCharacterConverter(alphabet Alphabet) CharacterConverter {
	alphaRunes := []rune(alphabet)
	charIdxMap := make(map[rune]int, len(alphaRunes))
	for idx, ch := range alphaRunes {
		charIdxMap[ch] = idx
	}

	return CharacterConverter{
		charToIndex: charIdxMap,
		indexToChar: alphaRunes,
	}
}

func (c *CharacterConverter) CharToIndex(ch rune) (int, bool) {
	idx, ok := c.charToIndex[ch]
	return idx, ok
}

// Возвращает символ по индексу
func (c *CharacterConverter) IndexToChar(idx int) rune {
	n := len(c.indexToChar)
	return c.indexToChar[(idx%n+n)%n] // защита от отрицательных idx при декодировании
}

func AllInAlphabet(alphabet, s string) bool {
	set := make(map[rune]bool)
	for _, ch := range alphabet {
		set[ch] = true
	}

	for _, ch := range s {
		if !set[ch] {
			return false
		}
	}
	return true
}
