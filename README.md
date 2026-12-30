## Anggota Kelompok

| Nama | NIM |
|---|---|
| Darrel Mark Yoel Exaudi Silalahi | 103012500023 |
| Jeremia Patar Leonard Siagian | 103012500005 |

# Binary Search pada Graf Jalan Kota

Aplikasi web sederhana untuk membandingkan **Binary Search iteratif dan rekursif** pada data titik lokasi, dibuat sebagai tugas besar mata kuliah **Analisis Kompleksitas Algoritma** dengan topik Transportasi & Jaringan Jalan.

Backend ditulis dengan Go (hanya standard library) dan tampilan dibuat dengan HTML, CSS, serta JavaScript tanpa library tambahan.

## Fitur

- **Visualisasi graf**: animasi langkah Binary Search pada 24 titik sampel, lengkap dengan proses perulangan atau *call stack* rekursi.
- **Cari satu lokasi**: mencari ID lokasi pada `n` data pertama dan menampilkan indeks serta waktu pencarian.
- **Benchmark running time**: grafik dan tabel perbandingan iteratif vs rekursif untuk beberapa ukuran input.
- **Kelas kompleksitas**: perbandingan O(log n), O(n), O(n log n), dan O(n²).

> Catatan: graf pada visualisasi bersifat skematis. Garis menghubungkan titik yang bersebelahan pada tata letak, bukan ruas jalan yang sebenarnya.

## Struktur Proyek

```
.
├── main.go                    # server, pengolahan data, algoritma
├── index.html                 # antarmuka web
├── uber-raw-data-sep14.csv    # dataset
└── README.md
```

Susunan `main.go`:

| Fungsi | Peran |
|---|---|
| `loadCSV` | membaca CSV, membentuk ID, mengurutkan, menghapus duplikat |
| `mergeSort` | mengurutkan ID lokasi |
| `insertionSort` | mengurutkan data kecil (hasil waktu dan ukuran input) |
| `iterative`, `recursive` | Binary Search iteratif dan rekursif |
| `search` | memilih algoritma yang dipakai |
| `timeIt` | mengukur waktu rata-rata per pencarian |
| `handleSearch`, `handleBenchmark`, `handleGraph` | melayani permintaan API |
| `send`, `fail` | mengirim respons JSON dan pesan kesalahan |
| `main` | memuat data dan menjalankan server |

## Dataset

Dataset yang digunakan adalah **Uber Pickups in New York City** dari Kaggle, file `uber-raw-data-sep14.csv`. Letakkan file tersebut di folder yang sama dengan `main.go`.

Tahapan pengolahan data:

1. Membaca kolom `Lat` dan `Lon`.
2. Menggabungkan keduanya menjadi satu ID bilangan bulat:
   `ID = round(Lat × 10000) × 2000000 + round(Lon × 10000) + 1000000`
3. Mengurutkan ID dengan Merge Sort.
4. Menghapus ID duplikat.

Jika file CSV tidak dapat dipakai, program otomatis memakai 1.000.000 data sintetis.

## Cara Menjalankan

1. Pasang [Go](https://go.dev/dl/) versi 1.18 atau lebih baru, lalu cek dengan `go version`.
2. Unduh proyek:
   ```bash
   git clone https://github.com/USERNAME/NAMA-REPO.git
   cd NAMA-REPO
   ```
3. Pastikan `main.go`, `index.html`, dan `uber-raw-data-sep14.csv` berada dalam satu folder.
4. Jalankan server:
   ```bash
   go run main.go
   ```
5. Buka <http://localhost:8081> di browser.
6. Tekan `Ctrl + C` di terminal untuk menghentikan server.

Kendala umum:

- **Port 8081 sudah dipakai**: tutup terminal server lama, lalu jalankan lagi.
- **Halaman tidak muncul**: jalankan perintah dari folder yang berisi `index.html`.
- **Muncul "memakai data sintetis"**: periksa nama dan lokasi file CSV.

## Algoritma

| Aspek | Iteratif | Rekursif |
|---|---|---|
| Waktu terbaik | Ω(1) | Ω(1) |
| Waktu rata-rata | Θ(log n) | Θ(log n) |
| Waktu terburuk | O(log n) | O(log n) |
| Memori tambahan | O(1) | O(log n) |

Relasi rekurensi versi rekursif: `T(n) = T(n/2) + O(1)`, sehingga `T(n) = O(log n)`.

## Metode Pengukuran

- Benchmark memakai 200.000 target acak yang sama untuk kedua algoritma.
- Fitur cari satu lokasi mengulang target yang sama 20.000 kali.
- Setiap pengukuran dijalankan 6 kali. Putaran pertama dibuang sebagai pemanasan, lalu diambil median dari 5 putaran sisanya.
- Hasil waktu (nanodetik per pencarian) bergantung pada perangkat yang digunakan.

## Skenario Pengujian

`maks` adalah jumlah data unik yang ditampilkan di bagian atas halaman.

| No | Skenario | Langkah / Input | Hasil yang diharapkan |
|---|---|---|---|
| 1 | Animasi iteratif, data ada | Bagian 1: pilih Iteratif dan sebuah titik, tekan Mulai animasi | Titik ditemukan (hijau), paling banyak 5 langkah |
| 2 | Animasi rekursif | Sama seperti no. 1 dengan Rekursif | Urutan `mid` sama, *call stack* bertambah tiap pemanggilan |
| 3 | Animasi, data tidak ada | Pilih "Tidak ada" | Keterangan rentang habis, TIDAK ADA |
| 4 | Cari target acak | `n` = 100000, ID dikosongkan | Data ditemukan, indeks dan waktu tampil |
| 5 | Cari ID yang tidak ada | ID = 1 | Pesan ID tidak ada dalam data |
| 6 | Batas bawah input | `n` = 1, ID dikosongkan | Ditemukan di indeks 0 |
| 7 | `n` di luar batas | `n` = 0 atau `maks` + 1 | Pesan kesalahan rentang ukuran input |
| 8 | Benchmark normal | Ukuran: 10, 100, 1000, 10000 | Grafik dua garis dan tabel 4 baris |
| 9 | Ganti pembanding | Bagian 3: pilih Rekursif setelah benchmark | Kolom rasio menjadi Rekursif / Iteratif |
| 10 | Input tidak valid | Ukuran: `abc` atau `-5` | Pesan "Ukuran input harus bilangan bulat positif." |
| 11 | Ukuran terlalu banyak | Isi 31 ukuran input | Pesan "isi 1 sampai 30 ukuran input" |

## API

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/api/info` | jumlah data dan sumber data |
| GET | `/api/graph` | titik sampel untuk visualisasi |
| GET | `/api/search?algo=iteratif&n=1000&target=` | pencarian satu lokasi (`target` kosong berarti acak) |
| POST | `/api/benchmark` | body: `{"sizes":[10,100,1000]}` (maksimal 30 ukuran) |

