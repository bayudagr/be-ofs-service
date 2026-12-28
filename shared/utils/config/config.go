package config

import (
	"fmt"
	"log"
	"sync"

	"github.com/spf13/viper"
)

const (
	configGlobalFileName = "config.yml"

	msgFailedMerge = "Failed to merge or mapping config file to struct."
)

var (
	conf *Config
	mu   sync.Mutex

	globalConfig *viper.Viper
)

func NewConfig(path string) *Config {
	if conf != nil {
		return conf
	}

	var config Config

	globalConfig = readConfigFile(path, configGlobalFileName)

	err := merge(&config)
	if err != nil {
		log.Fatalln(msgFailedMerge)
	}

	setConfig(config)
	return conf
}

func Get() *Config {
	if conf == nil {
		return &Config{}
	}
	return conf
}

func setConfig(config Config) {
	mu.Lock()

	defer mu.Unlock()

	conf = &config
}

func merge(dest *Config) error {
	err := decodeToStruct(globalConfig, dest)
	if err != nil {
		return err
	}

	return nil
}

func readConfigFile(path string, filename string) *viper.Viper {
	v := viper.New()
	v.SetConfigFile(path + "/" + filename)

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file %s: %v", filename, err)
	}

	v.WatchConfig()
	return v
}

func decodeToStruct(v *viper.Viper, dest interface{}) error {
	err := v.Unmarshal(dest)

	if err != nil {
		return fmt.Errorf("unable decoding to struct, %v", err)
	}

	return nil
}
