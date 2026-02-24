package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	//смотрю сколько передаю аргументов
	//fmt.Println(len(os.Args))
	// Проверяю что мы передаем один домен
	if len(os.Args) != 2 {
		log.Fatal("ошибка, можно передать только 1 домен")
	}
	// объявляю переменную domain чтобы поместить туда домен
	var domain = os.Args[1]
	//создаю клиента для считывания таймаута
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	//отправляю гет запрос
	response, err := client.Get(domain)
	//проверяю если пришли ошибки
	if err != nil {
		log.Fatal("ошибка:", err)
	}
	// если ошибок нет закрываю метод Body чтобы избежать утечек памяти
	defer response.Body.Close()
	//читаю тело и в err помещаю ошибки
	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal("ошибка чтения:", err)
		//return не нужен тк log.Fatal сам возвращает os.Exit
	}
	fmt.Println("Status:", response.StatusCode)
	fmt.Println("Body length:", len(body))
	if len(body) > 200 {
		fmt.Println("Response  (first 200 chars):", string(body[:200])) //оператор срезания или как то так называется
	} else {
		fmt.Println("Response :", string(body))
	}
}
