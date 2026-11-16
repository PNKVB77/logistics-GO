package main

import "fmt"

var globalVar = initGlobalVar()
var config = make(map[string]string)
var appIsReady bool

func initGlobalVar() string {
	fmt.Println("initGlobalVar")
	return "initialized"
}
func init() {
	fmt.Println("Call init")
	config["postgres"] = "127.0.0.1:5432"
	config["postgres_user"] = "postgres"
	config["postgres_password"] = "postgres"
	config["postgres_database"] = "postgres"
	appIsReady = true
}
func main() {
	fmt.Println("main")

	fmt.Println(globalVar)
	fmt.Println(config)
	fmt.Println(appIsReady)
}

/*
1. рег. драйвера БД:
	import _ "github.com/pgsql/
func init(){sql.Register("postgres", &Driver{})}
2. Логи и проверка зависимостей:
func init(){os.getenv("DATABASE_URL") log.Fatal("database is required)}
*/
