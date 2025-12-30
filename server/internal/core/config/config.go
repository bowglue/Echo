package config

type Config struct {
	Port   string
	DBPath string
}

func LoadConfig() *Config {
	return &Config{
		Port:   "8080",
		DBPath: "./database/media_manager.sqlite",
	}
}
