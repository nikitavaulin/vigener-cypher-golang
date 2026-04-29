package vigener_cypher

type VigenerDecoder struct {
	config    Config
	converter CharacterConverter
}

func NewDecoder(config Config) VigenerDecoder {
	return VigenerDecoder{
		config:    config,
		converter: NewCharacterConverter(config.Alphabet),
	}
}

func (d *VigenerDecoder) Decode(cypherText string) string {
	cypher := []rune(cypherText)
	cypherLen := len(cypher)

	originalText := make([]rune, cypherLen)

	keyIdx := 0

	for i, ch := range cypher {
		charIdx, isAlpha := d.converter.CharToIndex(ch)
		if !isAlpha {
			originalText[i] = ch
			continue
		}

		gamma := GetGamma(keyIdx, originalText, cypher, d.config)
		gammaIdx, _ := d.converter.CharToIndex(gamma)

		encodedChar := d.decodeCharWrap(charIdx, gammaIdx, d.config.AlphabetSize)

		originalText[i] = encodedChar

		keyIdx++
	}

	return string(originalText)
}

func (e *VigenerDecoder) decodeCharWrap(charIdx, gammaIdx, alphabetSize int) rune {
	encodedCharIdx := decodeChar(charIdx, gammaIdx, alphabetSize)
	return e.converter.IndexToChar(encodedCharIdx)
}

func decodeChar(x, gamma, m int) int {
	return (x - gamma) % m
}
