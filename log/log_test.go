package log

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
)

func TestLoggerNotNil(t *testing.T) {
	l := &Log{
		Console: Console{Enabled: true},
		Level:   zerolog.DebugLevel,
	}
	logger := l.Logger()
	if logger == nil {
		t.Fatal("expected non-nil logger")
	}
}

func TestLoggerSingleton(t *testing.T) {
	l := &Log{
		Console: Console{Enabled: true},
		Level:   zerolog.DebugLevel,
	}
	first := l.Logger()
	second := l.Logger()
	if first != second {
		t.Fatal("Logger() should return the same instance on repeated calls")
	}
}

func TestCallerMarshalFunc(t *testing.T) {
	tests := []struct {
		name       string
		callerDeep int
		file       string
		line       int
		want       string
	}{
		{
			name:       "depth 1 returns filename only",
			callerDeep: 1,
			file:       "/home/user/project/pkg/service/book.go",
			line:       42,
			want:       "book.go:42",
		},
		{
			name:       "depth 2 returns two segments",
			callerDeep: 2,
			file:       "/home/user/project/pkg/service/book.go",
			line:       10,
			want:       "service/book.go:10",
		},
		{
			name:       "depth exceeds path segments returns filename only",
			callerDeep: 10,
			file:       "/a/b.go",
			line:       1,
			want:       "b.go:1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := &Log{CallerDeep: tc.callerDeep}
			got := l.callerMarshalFunc(0, tc.file, tc.line)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFileWriterCreatesFile(t *testing.T) {
	dir := t.TempDir() // 测试结束后自动清理
	path := filepath.Join(dir, "test.log")

	l := &Log{
		File: File{
			Enabled:  true,
			FilePath: path,
			MaxSize:  1,
		},
		Level: zerolog.DebugLevel,
	}

	logger := l.Logger()
	logger.Info().Msg("hello")

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("log file was not created")
	}
}
