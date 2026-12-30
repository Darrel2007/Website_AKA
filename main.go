package main
import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	csvFile = "uber-raw-data-sep14.csv" 
	colLat  = 1                         
	colLon  = 2                         
	scale   = 10000                     
)

var (
	data   []int 
	source string
	sink   int 
)
//untuk mengurutkan data besar karena data ada ribuan sehingga prosesnya itu tidak lama dibandingkan insertsort
func mergeSort(a, tmp []int) {
	if len(a) < 2 {
		return
	}
	m := len(a) / 2
	mergeSort(a[:m], tmp[:m])
	mergeSort(a[m:], tmp[m:])
	copy(tmp, a)
	i, j := 0, m
	for k := range a {
		if j >= len(a) || (i < m && tmp[i] <= tmp[j]) {
			a[k] = tmp[i]
			i++
		} else {
			a[k] = tmp[j]
			j++
		}
	}
}
//data kecil dibeberapa fungsi
func insertionSort[T int | float64](x []T) {
	for i := 1; i < len(x); i++ {
		for j := i; j > 0 && x[j-1] > x[j]; j-- {
			x[j-1], x[j] = x[j], x[j-1]
		}
	}
}

func iterative(a []int, t int) int {
	lo, hi := 0, len(a)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if a[mid] == t {
			return mid
		} else if a[mid] < t {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return -1
}

func recursive(a []int, t, lo, hi int) int {
	if lo > hi {
		return -1
	}
	mid := lo + (hi-lo)/2
	if a[mid] == t {
		return mid
	}
	if a[mid] < t {
		return recursive(a, t, mid+1, hi)
	}
	return recursive(a, t, lo, mid-1)
}

func search(algo string, a []int, t int) int {
	if algo == "rekursif" {
		return recursive(a, t, 0, len(a)-1)
	}
	return iterative(a, t)
}

func timeIt(algo string, a, targets []int) float64 {
	var runs []float64
	for r := 0; r < 6; r++ {
		start := time.Now()
		for _, t := range targets {
			sink += search(algo, a, t)
		}
		if r > 0 {
			runs = append(runs, float64(time.Since(start).Nanoseconds())/float64(len(targets)))
		}
	}
	insertionSort(runs)
	return runs[len(runs)/2]
}
//mengkonversi data csv ke file go
func loadCSV() ([]int, error) {
	raw, err := os.ReadFile(csvFile)
	if err != nil {
		return nil, err
	}
	var a []int
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Split(strings.TrimSpace(line), ",")
		if len(f) <= colLon {
			continue 
		}
		lat, err1 := strconv.ParseFloat(strings.Trim(f[colLat], `"`), 64)
		lon, err2 := strconv.ParseFloat(strings.Trim(f[colLon], `"`), 64)
		if err1 != nil || err2 != nil {
			continue 
		}
		a = append(a, int(math.Round(lat*scale))*2000000+int(math.Round(lon*scale))+1000000)
	}
	if len(a) == 0 {
		return nil, fmt.Errorf("tidak ada data Lat/Lon")
	}
	mergeSort(a, make([]int, len(a)))
	u := a[:0]
	for _, v := range a {
		if len(u) == 0 || v != u[len(u)-1] {
			u = append(u, v)
		}
	}
	return u, nil
}
//mengirim data csv dari file go ke html
func send(w http.ResponseWriter, v any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
//mengirim data csv dari file go ke html (Kalau gagal)
func fail(w http.ResponseWriter, msg string) {
	send(w, map[string]string{"error": msg}, 400)
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	algo := q.Get("algo")
	n, err := strconv.Atoi(q.Get("n"))
	if (algo != "iteratif" && algo != "rekursif") || err != nil || n < 1 || n > len(data) {
		fail(w, fmt.Sprintf("pilih algoritma dan isi ukuran input 1 sampai %d", len(data)))
		return
	}
	a := data[:n]
	target := a[int(time.Now().UnixNano()/1000)%n] // acak bila kolom target kosong
	if s := q.Get("target"); s != "" {
		if target, err = strconv.Atoi(s); err != nil {
			fail(w, "target harus berupa angka")
			return
		}
	}
	targets := make([]int, 20000)
	for i := range targets {
		targets[i] = target
	}
	idx := search(algo, a, target)
	res := map[string]any{
		"n": n, "target": target, "found": idx >= 0, "index": idx,
		"ns": timeIt(algo, a, targets), "maxSteps": int(math.Ceil(math.Log2(float64(n) + 1))),
	}
	if idx >= 0 {
		res["value"] = a[idx]
	}
	send(w, res, 200)
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	var req struct{ Sizes []int }
	if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Sizes) == 0 || len(req.Sizes) > 30 {
		fail(w, "isi 1 sampai 30 ukuran input")
		return
	}
	insertionSort(req.Sizes)
	var rows []map[string]any
	for _, n := range req.Sizes {
		if n < 1 || n > len(data) {
			fail(w, fmt.Sprintf("ukuran %d di luar batas 1..%d", n, len(data)))
			return
		}
		a := data[:n]
		span := a[n-1] - a[0] + 6
		targets := make([]int, 200000) // target acak, sama untuk kedua algoritma
		x := 12345
		for i := range targets {
			x = (x*1103515245 + 12345) & 0x7fffffff // pengacak sederhana
			targets[i] = a[0] + x%span              // sebagian ada, sebagian tidak
		}
		it, rc := timeIt("iteratif", a, targets), timeIt("rekursif", a, targets)
		rows = append(rows, map[string]any{
			"n": n, "iterNs": it, "recNs": rc, "ratio": rc / it, "log2": math.Log2(float64(n) + 1),
		})
	}
	send(w, map[string]any{"rows": rows}, 200)
}

func handleGraph(w http.ResponseWriter, r *http.Request) {
	k := 24
	if len(data) < k {
		k = len(data)
	}
	d := k - 1
	if d < 1 {
		d = 1
	}
	var nodes []map[string]any
	for i := 0; i < k; i++ {
		id := data[i*(len(data)-1)/d]
		nodes = append(nodes, map[string]any{
			"id": id, "lat": float64(id/2000000) / scale, "lon": float64(id%2000000-1000000) / scale,
		})
	}
	send(w, map[string]any{"nodes": nodes}, 200)
}

func main() {
	a, err := loadCSV()
	if err != nil {
		fmt.Println("CSV tidak dapat dipakai:", err, "-> memakai data sintetis")
		a = make([]int, 1000000)
		for i := range a {
			a[i] = 1000 + i*3
		}
		source = "Data sintetis (bukan dataset Kaggle)"
	} else {
		source = "Dataset Uber Pickups NYC: " + csvFile + " (ID gabungan Lat + Lon)"
	}
	data = a

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store") // selalu muat index.html terbaru
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		send(w, map[string]any{"max": len(data), "source": source}, 200)
	})
	http.HandleFunc("/api/graph", handleGraph)
	http.HandleFunc("/api/search", handleSearch)
	http.HandleFunc("/api/benchmark", handleBenchmark)

	if _, err := os.Stat("index.html"); err != nil {
		fmt.Println("PERINGATAN: index.html tidak ditemukan. Jalankan program dari dalam folder yang berisi index.html")
	}
	if wd, err := os.Getwd(); err == nil {
		fmt.Println("Folder yang dipakai:", wd)
	}
	fmt.Printf("Data: %s (%d titik)\nBuka http://localhost:8081\n", source, len(data))
	if err := http.ListenAndServe(":8081", nil); err != nil {
		fmt.Println("Server gagal berjalan:", err)
		fmt.Println("Kemungkinan port 8081 masih dipakai server lama. Tutup terminal lama, lalu jalankan lagi.")
	}
}
