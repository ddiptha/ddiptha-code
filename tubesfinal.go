package main

import (
	"fmt"
)

const MAKS = 100

type Kandidat struct {
	NomorUrut int
	Nama      string
	VisiMisi  string
	Suara     int
}

type TabKandidat [MAKS]Kandidat

func tampilData(A TabKandidat, n int) {
	if n == 0 {
		fmt.Println("Belum ada data kandidat.")
		return
	}
	
	fmt.Println("DAFTAR KANDIDAT:")
	for i := 0; i < n; i++ {
		fmt.Printf("[%d] Nomor Urut : %d\n", i+1, A[i].NomorUrut)
		fmt.Println("    Nama       :", A[i].Nama)
		fmt.Println("    Visi Misi  :", A[i].VisiMisi)
		fmt.Println("    Suara      :", A[i].Suara)
		fmt.Println("    -------------------------")
	}
}

func tambahKandidat(A *TabKandidat, n *int) {
	fmt.Print("Nomor Urut : ")
	fmt.Scan(&A[*n].NomorUrut)

	fmt.Print("Nama       : ")
	fmt.Scan(&A[*n].Nama)

	fmt.Print("Visi Misi  : ")
	fmt.Scan(&A[*n].VisiMisi)

	A[*n].Suara = 0
	*n++
	fmt.Println("\n[✓] Kandidat berhasil ditambahkan!")
}

func CariKandidatSequentialSearch(A TabKandidat, n int, key int) int {
	var i int
	for i = 0; i < n; i++ {
		if A[i].NomorUrut == key {
			return i
		}
	}
	return -1
}

func CariKandidatBinarySearch(A TabKandidat, n int, key int) int {
	var low int = 0
	var high int = n - 1
	var mid int

	for low <= high {
		mid = (low + high) / 2

		if A[mid].NomorUrut == key {
			return mid
		} else if key < A[mid].NomorUrut {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return -1
}

func editKandidat(A *TabKandidat, n int) {
	var key int
	var idx int

	fmt.Print("Nomor urut yang dicari : ")
	fmt.Scan(&key)

	idx = CariKandidatSequentialSearch(*A, n, key)

	if idx == -1 {
		fmt.Println("\n[X] Data tidak ditemukan!")
		return
	}

	fmt.Print("Nama baru      : ")
	fmt.Scan(&A[idx].Nama)

	fmt.Print("Visi Misi baru : ")
	fmt.Scan(&A[idx].VisiMisi)
	
	fmt.Println("\n[✓] Data kandidat berhasil diubah!")
}

func hapusKandidat(A *TabKandidat, n *int) {
	var key int
	var idx int
	var i int

	fmt.Print("Nomor urut yang dihapus : ")
	fmt.Scan(&key)

	idx = CariKandidatSequentialSearch(*A, *n, key)

	if idx == -1 {
		fmt.Println("\n[X] Data tidak ditemukan!")
		return
	}

	for i = idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}

	*n--
	fmt.Println("\n[✓] Data kandidat berhasil dihapus!")
}

func tambahSuara(A *TabKandidat, n int) {
	var key int
	var idx int

	fmt.Print("Pilih nomor urut kandidat : ")
	fmt.Scan(&key)

	idx = CariKandidatSequentialSearch(*A, n, key)

	if idx != -1 {
		A[idx].Suara++
		fmt.Println("\n[✓] Suara berhasil ditambahkan!")
	} else {
		fmt.Println("\n[X] Kandidat tidak ditemukan!")
	}
}

func selectionSortSuara(A *TabKandidat, n int) {
	var pass, idx, i int
	var temp Kandidat

	for pass = 0; pass < n-1; pass++ {
		idx = pass

		for i = pass + 1; i < n; i++ {
			if A[i].Suara > A[idx].Suara { // Urut menurun (terbanyak di atas)
				idx = i
			}
		}

		temp = A[pass]
		A[pass] = A[idx]
		A[idx] = temp
	}
}

func insertionSortNomor(A *TabKandidat, n int) {
	var pass, i int
	var temp Kandidat

	for pass = 1; pass < n; pass++ {
		temp = A[pass]
		i = pass

		for i > 0 && temp.NomorUrut < A[i-1].NomorUrut { // Urut menaik
			A[i] = A[i-1]
			i--
		}

		A[i] = temp
	}
}

func statistik(A TabKandidat, n int) {
	var total int = 0
	var i int
	var persen float64

	for i = 0; i < n; i++ {
		total += A[i].Suara
	}

	fmt.Println("STATISTIK E-VOTING")
	fmt.Println("Total Seluruh Suara :", total)
	fmt.Println("-------------------------")

	for i = 0; i < n; i++ {
		persen = 0.0

		if total != 0 {
			persen = float64(A[i].Suara) / float64(total) * 100
		}

		fmt.Printf("%s = %.2f%% (%d Suara)\n", A[i].Nama, persen, A[i].Suara)
	}
}

func main() {
	var data TabKandidat
	var n int
	var pilih int

	for {
		fmt.Println("\n=======================================")
		fmt.Println("       +++ APLIKASI E-VOTING +++       ")
		fmt.Println("=======================================")
		fmt.Println("1. Tambah Kandidat")
		fmt.Println("2. Edit Kandidat")
		fmt.Println("3. Hapus Kandidat")
		fmt.Println("4. Tambah Suara")
		fmt.Println("5. Cari Kandidat (Sequential)")
		fmt.Println("6. Cari Kandidat (Binary)")
		fmt.Println("7. Urutkan Berdasarkan Suara")
		fmt.Println("8. Urutkan Berdasarkan Nomor Urut")
		fmt.Println("9. Statistik Suara")
		fmt.Println("10. Tampil Semua Data")
		fmt.Println("0. Keluar")
		fmt.Println("---------------------------------------")
		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilih)

		if pilih == 0 {
			fmt.Println("\nTerima kasih telah menggunakan aplikasi ini!")
			return
		}

		fmt.Println("\n=======================================")

		switch pilih {
		case 1:
			tambahKandidat(&data, &n)
		case 2:
			editKandidat(&data, n)
		case 3:
			hapusKandidat(&data, &n)
		case 4:
			tambahSuara(&data, n)
		case 5:
			var key int
			var idx int
			fmt.Print("Masukkan Nomor urut : ")
			fmt.Scan(&key)

			idx = CariKandidatSequentialSearch(data, n, key)
			if idx != -1 {
				fmt.Println("\n[✓] Ditemukan :", data[idx].Nama)
			} else {
				fmt.Println("\n[X] Tidak ditemukan")
			}
		case 6:
			insertionSortNomor(&data, n) 
			var key int
			var idx int
			fmt.Print("Masukkan Nomor urut : ")
			fmt.Scan(&key)

			idx = CariKandidatBinarySearch(data, n, key)
			if idx != -1 {
				fmt.Println("\n[✓] Ditemukan :", data[idx].Nama)
			} else {
				fmt.Println("\n[X] Tidak ditemukan")
			}
		case 7:
			selectionSortSuara(&data, n)
			fmt.Println("[✓] Berhasil diurutkan berdasarkan suara!")
			fmt.Println("-------------------------")
			tampilData(data, n)
		case 8:
			insertionSortNomor(&data, n)
			fmt.Println("[✓] Berhasil diurutkan berdasarkan nomor urut!")
			fmt.Println("-------------------------")
			tampilData(data, n)
		case 9:
			statistik(data, n)
		case 10:
			tampilData(data, n)
		default:
			fmt.Println("[!] Pilihan tidak valid, silakan coba lagi.")
		}
		
		fmt.Println("=======================================\n")
	}
}