package bril

type Config struct {
	Debug bool
}

var config = Config{
	Debug: false,
}

func Init(cfg Config) {
	config = cfg
}

func isDebug() bool {
	return config.Debug
}
