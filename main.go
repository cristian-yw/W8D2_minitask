package main

import (
	"fmt"
	"log"

	"github.com/cristian-yw/W8D2_minitask/internals/no2"
	"github.com/cristian-yw/W8D2_minitask/internals/no3"
)

func main() {

	// defer func() {
	// 	if r := recover(); r != nil {
	// 		fmt.Println("Terjadi panik:", r)
	// 		fmt.Println("continue")

	// 	}
	// }()
	// content, err := no1.ReadFile("cegans.txt")
	// if err != nil {
	// 	log.Println("Error:\n", err)
	// } else {
	// 	fmt.Println("Isi file:\n", content)
	// }

	// _, err = no1.ReadFile("p.txt")
	// if err != nil {
	// 	log.Println("Error:\n", err)
	// }
	// _, err = no1.ReadFile(".")
	// if err != nil {
	// 	log.Println("Error:\n", err)
	// }

	p := no2.NewPerson("Cristian", "Jepara", "085867677480")

	fmt.Println(p.Print())

	p.Greet()

	p.SetName("Cegans")

	p.Greet()

	bank := no3.Bank{}
	err := bank.Pay([]float64{10000, 30000, 43000})
	if err != nil {
		log.Println("Error:", err)
	}

	online := no3.Online{}
	err = online.Pay([]float64{30000, 20000, 13000})
	if err != nil {
		log.Println("Error:", err)
	}

	fake := no3.Fake{}
	err = fake.Pay([]float64{3000, 2000, 1300})
	if err != nil {
		log.Println("Error:", err)
	}

	err = fake.Pay([]float64{-1000, 0})
	if err != nil {
		log.Println("Error:", err)
	}

	fmt.Println("Riwayat pembayaran fiktif: ", fake.Riwayat)
}
