package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Produksi struct {
	Tanggal string
	Produk  string
	Qty     int
	Status  string
}

type RekapProduk struct {
	NamaProduk       string
	TotalOk          int
	TotalReject      int
	PersentaseReject float64
}

func main() {
	var dataProduksi []Produksi
	var err error

	dataProduksi, err = bacadataCSV("../data/produksi.csv")
	if err != nil {
		fmt.Printf("Gagal Membaca CSV: %v", err)
		fmt.Println("Menggunakan data hardcode sebagai alternatif")
		dataProduksi = bacaDataHardcode()
	}

	rekapan := hitungRekap(dataProduksi)

	tampilkanRekap(rekapan)
}

func bacadataCSV(filepath string) ([]Produksi, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var dataProduksi []Produksi

	for i, record := range records {
		if i == 0 {
			continue
		}

		qty, err := strconv.Atoi(strings.TrimSpace(record[2]))
		if err != nil {
			fmt.Printf("Gagal Parse qty pada baris/ %d: %v\n", i+1, err)
			continue
		}

		produksi := Produksi{
			Tanggal: strings.TrimSpace(record[0]),
			Produk:  strings.TrimSpace(record[1]),
			Qty:     qty,
			Status:  strings.TrimSpace(record[3]),
		}
		dataProduksi = append(dataProduksi, produksi)
	}

	fmt.Printf("Berhasil membaca %d Baris data dari %s\n", len(dataProduksi), filepath)
	return dataProduksi, nil
}

func bacaDataHardcode() []Produksi {
	dataProduksi := []Produksi{
		{"2026-01-01", "Gula Aren", 120, "OK"},
		{"2026-01-01", "Gula Aren", 30, "REJECT"},
		{"2026-01-01", "Gula Kelapa", 200, "OK"},
		{"2026-01-02", "Gula Aren", 150, "OK"},
		{"2026-01-02", "Gula Kelapa", 180, "OK"},
		{"2026-01-02", "Gula Kelapa", 20, "REJECT"},
		{"2026-01-03", "Gula Aren", 140, "OK"},
		{"2026-01-03", "Gula Aren", 10, "REJECT"},
		{"2026-01-03", "Gula Kelapa", 190, "OK"},
	}

	fmt.Printf("Mengunakan data hardcode (%d baris)\n", len(dataProduksi))
	return dataProduksi
}

func hitungRekap(dataProduksi []Produksi) map[string]RekapProduk {
	rekapMap := make(map[string]RekapProduk)

	for _, produksi := range dataProduksi {
		rekap := rekapMap[produksi.Produk]
		rekap.NamaProduk = produksi.Produk

		if produksi.Status == "OK" {
			rekap.TotalOk += produksi.Qty
		} else if produksi.Status == "REJECT" {
			rekap.TotalReject += produksi.Qty
		}

		rekapMap[produksi.Produk] = rekap
	}

	for produk, rekap := range rekapMap {
		totalProduksi := rekap.TotalOk + rekap.TotalReject
		if totalProduksi > 0 {
			rekap.PersentaseReject = float64(rekap.TotalReject) / float64(totalProduksi) * 100
			rekapMap[produk] = rekap
		}
	}

	return rekapMap
}

func tampilkanRekap(rekapan map[string]RekapProduk) {
	fmt.Println("Hasil Rekap Produksi Per Produk")
	fmt.Println("=================================")

	totalKeseluruhanOk := 0
	totalKeseluruhanReject := 0

	for _, rekap := range rekapan {
		fmt.Printf("Produk: %s\n", rekap.NamaProduk)
		fmt.Printf("Total Ok: %d unit\n", rekap.TotalOk)
		fmt.Printf("Total REJECT: %d unit\n", rekap.TotalReject)
		fmt.Printf("Persentase Reject: %.2f%%\n", rekap.PersentaseReject)

		totalKeseluruhanOk += rekap.TotalOk
		totalKeseluruhanReject += rekap.TotalReject
	}

	totalKeseluruhan := totalKeseluruhanOk + totalKeseluruhanReject
	persentasekeseluruhanReject := 0.0
	if totalKeseluruhan > 0 {
		persentasekeseluruhanReject = float64(totalKeseluruhanReject) / float64(totalKeseluruhan) * 100
	}

	fmt.Println("======================================")
	fmt.Println("Total Keseluruhan")
	fmt.Println("--------------------------------------")
	fmt.Printf("Total Ok: %d unit\n", totalKeseluruhanOk)
	fmt.Printf("Total REJECT: %d unit\n", totalKeseluruhanReject)
	fmt.Printf("Persentase Reject: %.2f%%\n", persentasekeseluruhanReject)
	fmt.Println("=======================================")
}
