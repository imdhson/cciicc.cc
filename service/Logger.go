package service

import (
	"io"
	"log"
	"os"

	"cciicc/storage"
)

func Logging(i string) {
	log.Println(i)
}

func Logger() {
	log_f, log_err := storage.LogOpenFile("server.log")
	if log_err != nil {
		ErrHandler(log_err, "log_err")
		log.SetOutput(os.Stdout)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stdout, log_f))
}
