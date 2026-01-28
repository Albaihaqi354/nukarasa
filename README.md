# Nukarasa IT Test Rekap Produksi Harian

## Deskripsi
Program untuk menerapkan data produksi harian pabrik Nukarasa. Program ini membaca data produksi dan menghasilkan laporan rekap per produk dengan menampilkan:
- Total Produksi dengan statusOK
- Total Produksi dengan statusREJECT
- Persentase Reject

## Struktur Repository
``` shell
|---README.md
|---src/
|    |--- main.go
|---go.mod
```

## Teknologi
- **Bahasa**: Go(Golang)

## Cara Menjalankan
**1. Pastikan go terinstall**
```shell
go version
```
**2. Masuk Ke direktori src**
```shell
cd NUKARASA-IT-TEST/src
```
**3. Jalankan Program**
```shell
go run main.go
```

## Fitur Program
**1. Input HardCode**
program dimasukan dengan Inputan Hardcode jika ingin mengunakan data CSV silakan tambahkan di folder root
- HardCode: jika file CSV tidak tersedia, program otomatis mengunakan data hardcode

**2. Rekap Per Produk**
Menampilan untuk setiap Produk:
- Total ProduksiOK
- Total ProduksiREJECT
- Persentase Reject

**3. Total Keseluruhan**
menampilkan summary total dari semua produk

## Format Data Input
**CSV Format**
```csv
Tanggal,produk,qty,status
2026-01-01,Gula Aren,120,OK
2026-01-01,Gula Aren,30,REJECT
2026-01-01,Gula Kelapa,200,OK
2026-01-02,Gula Aren,150,OK
```
## Logika Program
**1. Pembacaan Data**
- Jika Mengunakan CSV Program Pertama membaca file CSV
- Jika Gagal/ file CSV tidak ada, otomatis failback ke data hardcode
- Data di-parse dan disimpan dalam struct ***Produksi***

**2. Penghitungan Rekap**
- Mengunakan Map untuk mengkelompokan data per produk
- Menjumlahkan qty Berdasarkan Status **(OK/REJECT)**
- Menghutung persentase reject:
```go
(total_reject / total_produksi) * 100
```

**3. Presentasi Data**
- Menampilkan rekap data per produk dengan format yang mudah di baca
- menampilkan total keseluruan produksi

## Error Handling
- File CSV tidak di temukan -> fallback ke hardcode
- Format data tidak valid -> skip baris dan lanjutkan
- QTY tidak valid -> warning dan skip baris