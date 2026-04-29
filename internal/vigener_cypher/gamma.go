package vigener_cypher

type GammaGenerationWay string

const (
	ByKeyRepeat       GammaGenerationWay = "Повторение ключа"
	ByOpenTextSelfKey GammaGenerationWay = "Самоключ по открытому тексту"
	ByCypherSelfKey   GammaGenerationWay = "Самоключ по шифртексту"
)

func GetGamma(idx int, text []rune, cypher []rune, config Config) rune {
	key := []rune(config.Key)

	var gamma rune

	switch config.GammaGeneration {
	case ByKeyRepeat:
		gamma = getGammaByRepeatKey(idx, key)

	case ByCypherSelfKey:
		gamma = getGammaByCypherSelfKey(idx, cypher, key[0])

	case ByOpenTextSelfKey:
		gamma = getGammaByOpenTextSelfKey(idx, text, key[0])

	default:
		gamma = 0
	}

	return gamma
}

func getGammaByRepeatKey(idx int, key []rune) rune {
	return key[idx%len(key)]
}

func getGammaByOpenTextSelfKey(idx int, text []rune, keyCh rune) rune {
	if idx == 0 {
		return keyCh
	}
	return (text)[(idx - 1)]
}

func getGammaByCypherSelfKey(idx int, cypher []rune, keyCh rune) rune {
	if idx == 0 {
		return keyCh
	}
	return (cypher)[(idx - 1)]
}
