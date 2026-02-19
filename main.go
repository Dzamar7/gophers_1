package main

import (
	"fmt"

	"github.com/fatih/color"
)

func main() {
	var harga int
	var uang int

	fmt.Print("Masukkan harga barang: ")
	fmt.Scan(&harga)
	fmt.Print("Masukkan jumlah uang: ")
	fmt.Scan(&uang)

	if uang < harga {
		kurang := harga - uang
		color.Red("Uang Anda tidak cukup untuk membeli barang ini. Kurang: %d\n", kurang)
	} else {
		kembalian := uang - harga
		color.Green("Transaksi berhasil, Kembalian Anda: %d\n", kembalian)
	}
}
