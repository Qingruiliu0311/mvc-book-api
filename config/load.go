package config

import (
	"fmt"
	"log"

	mylog "github.com/Qingruiliu0311/mvc-book-api/log"

	"os"

	"github.com/goccy/go-yaml"
)

var config = &Config{
	App: &App{
		Host: "127.0.0.1",
		Port: 8080,
	},
	DB: &DB{
		Host:     "127.0.0.1",
		Port:     3306,
		Username: "root",
		Password: "123456",
	},
	Log: &mylog.Log{},
}

func (c *Config) String() string {
	return fmt.Sprintf("App{Host:%s},Port:%d DB{Host:%s}", c.App.Host, c.App.Port, c.DB.Host)
}

func Get() *Config {
	if config == nil {
		panic("配置未初始化")
	}
	return config
}

func LoadConfig() error {
	content, err := os.ReadFile("./config/config.yaml")
	if err != nil {
		log.Fatal(err)
		return err
	}
	err = yaml.Unmarshal(content, config)
	if err != nil {
		log.Fatal(err)
		return err
	}
	return nil
}
