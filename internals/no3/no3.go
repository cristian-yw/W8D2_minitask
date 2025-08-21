package no3

import (
	"errors"
	"fmt"
)

type Methods interface {
	Pay(prices []float64) error
}

type Bank struct{}

func (b Bank) Pay(prices []float64) error {
	total := 0.0
	for _, p := range prices {
		total += p
	}
	fmt.Printf("Pembayaran melalui bank sukses. Total: Rp%.2f\n", total)
	return nil
}

type Online struct{}

func (o Online) Pay(prices []float64) error {
	total := 0.0
	for _, p := range prices {
		total += p
	}
	fmt.Printf("Pembayaran melalui online sukses. Total: Rp%.2f\n", total)
	return nil
}

type Fake struct {
	Riwayat []float64
}

func (f *Fake) Pay(prices []float64) error {
	total := 0.0
	for _, p := range prices {
		total += p
	}
	if total <= 0 {
		return errors.New("Total Pembayaran harus diatas > 0")
	}
	f.Riwayat = append(f.Riwayat, total)
	return nil
}
