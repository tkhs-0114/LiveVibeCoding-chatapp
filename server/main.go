package main

func main() {
	initDB()
	router := setupRouter()
	router.Run() // デフォルトで0.0.0.0:8080でリッスンします
}
