package migrations

import (
	"embed"
	"io/fs"
)

//go:embed auth/*.sql
var rawAuthFS embed.FS

//go:embed tasks/*.sql
var rawTasksFS embed.FS

var AuthFS fs.FS
var TasksFS fs.FS

func init() {
	var err error
	AuthFS, err = fs.Sub(rawAuthFS, "auth")
	if err != nil {
		panic(err)
	}
	TasksFS, err = fs.Sub(rawTasksFS, "tasks")
	if err != nil {
		panic(err)
	}
}
