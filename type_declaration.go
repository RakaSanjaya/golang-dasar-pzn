package main

import "fmt"

func main() {
	type NoKTP string

	var ktpRaka NoKTP = "123456"
	var contoh string = "222222"
	var contohKtp NoKTP = NoKTP(contoh)

	fmt.Println(ktpRaka)
	fmt.Println(contohKtp)
}