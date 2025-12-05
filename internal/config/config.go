package config

type Config struct {
	Port uint16 `json:"port"`
}

func LoadConfig() *Config {
	return &Config{
		Port: 8080,
	}
}
