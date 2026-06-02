package log

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/natefinch/lumberjack.v2"
)

// globalSetup ensures zerolog package-level globals are set only once per process.
var globalSetup sync.Once

type Log struct {
	Console    Console
	File       File
	root       *zerolog.Logger
	CallerDeep int           `toml:"caller_deep" json:"caller_deep" yaml:"caller_deep"  env:"CALLER_DEEP"`
	Level      zerolog.Level `toml:"level" json:"level" yaml:"level"  env:"LEVEL"`
	lock       sync.Mutex
}

type Console struct {
	Enabled bool
	NoColor bool
}

type File struct {
	// 是否开启文件记录
	Enabled bool `toml:"enabled" json:"enabled" yaml:"enabled"  env:"ENABLED"`
	// 文件的路径
	FilePath string `toml:"file_path" json:"file_path" yaml:"file_path"  env:"PATH"`
	// 单位M, 默认100M
	MaxSize int `toml:"max_size" json:"max_size" yaml:"max_size"  env:"MAX_SIZE"`
	// 默认保存 6个文件
	MaxBackups int `toml:"max_backups" json:"max_backups" yaml:"max_backups"  env:"MAX_BACKUPS"`
	// 保存多久
	MaxAge int `toml:"max_age" json:"max_age" yaml:"max_age"  env:"MAX_AGE"`
	// 是否压缩
	Compress bool `toml:"compress" json:"compress" yaml:"compress"  env:"COMPRESS"`
}

func (c *Console) ConsoleWriter() io.Writer {
	output := zerolog.NewConsoleWriter(func(w *zerolog.ConsoleWriter) {
		w.NoColor = c.NoColor
		w.TimeFormat = time.RFC3339
	})

	output.FormatLevel = func(i any) string {
		return strings.ToUpper(fmt.Sprintf("%-6s", i))
	}
	output.FormatMessage = func(i any) string {
		return fmt.Sprintf("%s", i)
	}
	output.FormatFieldName = func(i any) string {
		return fmt.Sprintf("%s:", i)
	}
	output.FormatFieldValue = func(i any) string {
		return fmt.Sprintf("%s", i)
	}
	return output
}

func (f *File) FileWriter() io.Writer {
	return &lumberjack.Logger{
		Filename:   f.FilePath,
		MaxSize:    f.MaxSize,
		MaxAge:     f.MaxAge,
		MaxBackups: f.MaxBackups,
		Compress:   f.Compress,
	}
}

func (l *Log) Logger() *zerolog.Logger {
	l.lock.Lock()
	defer l.lock.Unlock()
	if l.root == nil {
		var writers []io.Writer
		if l.Console.Enabled {
			writers = append(writers, l.Console.ConsoleWriter())
		}
		if l.File.Enabled {
			if l.File.FilePath == "" {
				l.File.FilePath = "logs/app.log"
			}
			writers = append(writers, l.File.FileWriter())
		}
		globalSetup.Do(func() {
			zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
			if l.CallerDeep > 0 {
				zerolog.CallerMarshalFunc = l.callerMarshalFunc
			}
		})

		ctx := zerolog.New(io.MultiWriter(writers...)).With().Timestamp()
		if l.CallerDeep > 0 {
			ctx = ctx.Caller()
		}
		l.setRoot(ctx.Logger().Level(l.Level))
	}
	return l.root

}

func (l *Log) setRoot(v zerolog.Logger) {
	l.root = &v
}

func (l *Log) callerMarshalFunc(_ uintptr, file string, line int) string {
	short := file
	count := 0
	for i := len(file) - 1; i > 0; i-- {
		if file[i] == '/' {
			short = file[i+1:]
			count++
		}
		if count >= l.CallerDeep {
			break
		}
	}
	return short + ":" + strconv.Itoa(line)
}
