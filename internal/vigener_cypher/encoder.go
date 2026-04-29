package vigener_cypher

type VigenerEncoder struct {
	config    Config
	converter CharacterConverter
}

func NewEncoder(config Config) *VigenerEncoder {
	return &VigenerEncoder{
		config:    config,
		converter: NewCharacterConverter(config.Alphabet),
	}
}

func (e *VigenerEncoder) Encode(openText string) string {
	text := []rune(openText)
	textLen := len(text)

	cypher := make([]rune, textLen)

	keyIdx := 0

	for i, ch := range text {
		charIdx, isAlpha := e.converter.CharToIndex(ch)
		if !isAlpha {
			cypher[i] = ch
			continue
		}

		gamma := GetGamma(keyIdx, text, cypher, e.config)
		gammaIdx, _ := e.converter.CharToIndex(gamma)

		encodedChar := e.encodeCharWrap(charIdx, gammaIdx, e.config.AlphabetSize)

		cypher[i] = encodedChar

		keyIdx++
	}

	return string(cypher)
}

func (e *VigenerEncoder) encodeCharWrap(charIdx, gammaIdx, alphabetSize int) rune {
	encodedCharIdx := encodeChar(charIdx, gammaIdx, alphabetSize)
	return e.converter.IndexToChar(encodedCharIdx)
}

func encodeChar(x, gamma, m int) int {
	return (x + gamma) % m
}

// // Возвращает индекс символа в алфавите и true, если символ допустим
// func (e *VigenerEncoder) convertCharToIndex(ch rune) (int, bool) {
// 	idx, ok := e.charToIndex[ch]
// 	return idx, ok
// }

// // Возвращает символ по индексу
// func (e *VigenerEncoder) convertIndexToChar(idx int) rune {
// 	n := len(e.indexToChar)
// 	return e.indexToChar[(idx%n+n)%n] // защита от отрицательных idx при декодировании
// }
