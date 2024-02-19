package config

type Config struct {
}

func MakeDefaultConfig(path string) error {

	return nil
}

func Load(path string) *Config {
	config := &Config{}
	return config
}

func Save(path string, config *Config) {

}
