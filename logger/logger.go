package logger

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type FileLogger struct {
	dir  string
	file string
}

func NewFileLogger(dir, file string) (*FileLogger, error) {
	if dir == "" || file == "" {
		return nil, errors.New("dir or file is empty")
	}

	return &FileLogger{
		dir:  dir,
		file: file,
	}, nil
}

func (l *FileLogger) SetLog() {
	formatedTime := time.Now().Format("2006-01-02 15:04:05")

	err := os.Mkdir(l.dir, 0755)
	if err != nil && !os.IsExist(err) {
		fmt.Println("error creating directory", err)
		return
	}

	file, err := os.OpenFile("data/"+l.file+".txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()
	if err != nil && !os.IsExist(err) {
		fmt.Println("error opening file:", err)
	}

	file.Write([]byte(formatedTime + "\n"))
}
