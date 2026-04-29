package vigener_cypher

type Config struct {
	Key             string
	GammaGeneration GammaGenerationWay
	Alphabet        Alphabet
	AlphabetSize    int
}

func NewConfig(key string, gammaGenWay GammaGenerationWay, alphabet Alphabet) *Config {
	return &Config{
		Key:             key,
		GammaGeneration: gammaGenWay,
		Alphabet:        alphabet,
		AlphabetSize:    len([]rune(alphabet)),
	}
}
