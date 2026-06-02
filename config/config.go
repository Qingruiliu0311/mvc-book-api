package config

import (
	"fmt"
	"log"
	"sync"

	mylog "github.com/Qingruiliu0311/mvc-book-api/log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Config struct {
	App *App       `yaml:"app"`
	DB  *DB        `yaml:"database"` // ← 对应 yaml 里的 database
	Log *mylog.Log `yaml:"log"`
}

type App struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type DB struct {
	Lock     sync.Mutex
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DB       *gorm.DB
}

func (c *DB) InitDB() *gorm.DB {

	c.Lock.Lock()
	defer c.Lock.Unlock()
	if c.DB == nil {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/book?charset=utf8mb4&parseTime=True&loc=Local",
			c.Username,
			c.Password,
			c.Host,
			c.Port)
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatal(err)
		}
		c.DB = db.Debug()
	}

	return c.DB
}
