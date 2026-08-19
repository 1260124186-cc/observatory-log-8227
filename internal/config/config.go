package config

import "os"

type Config struct {
	Address  string
	DataFile string
}

func Load() Config {
	address := os.Getenv("OBSERVATORY_ADDR")
	if address == "" {
		address = ":18080"
	}
	return Config{Address: address, DataFile: os.Getenv("OBSERVATORY_DATA_FILE")}
}
func (c Config) Validate() error {
	if c.Address == "" {
		return os.ErrInvalid
	}
	return nil
}
