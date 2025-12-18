package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Tugas struct {
	ID        int
	Nama      string
	Prioritas string
	Selesai   bool
}

var daftarTugas []Tugas

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	pilihan := ""

	for {
		cetakMenu()
		fmt.Print("Pilih menu (1-5): ")
		scanner.Scan()
		pilihan = scanner.Text()

		switch pilihan {
		case "1":
			tambahTugas(scanner)
		case "2":
			lihatTugas()
		case "3":
			tandaiSelesai(scanner)
		case "4":
			hapusTugas(scanner)
		case "5":
			fmt.Println("Terimakasih!")
			return
		default:
			fmt.Println("Error: Pilihan tidak valid, coba lagi.")
		}
	}
}

func cetakMenu() {
	fmt.Println("\nAPLIKASI MANAJEMEN TUGAS PRIBADI")
	fmt.Println("1. Tambah Tugas Baru")
	fmt.Println("2. Lihat Semua Tugas")
	fmt.Println("3. Tandai Tugas Selesai")
	fmt.Println("4. Hapus Tugas")
	fmt.Println("5. Keluar")
}

func tambahTugas(scanner *bufio.Scanner) {
	fmt.Print("Masukkan Nama Tugas: ")
	scanner.Scan()
	nama := scanner.Text()

	if len(strings.TrimSpace(nama)) == 0 {
		fmt.Println("Error: Nama tugas tidak boleh kosong!")
		return
	}

	fmt.Print("Prioritas (Tinggi/Sedang/Rendah): ")
	scanner.Scan()
	prioritas := scanner.Text()

	idBaru := len(daftarTugas) + 1

	tugasBaru := Tugas{
		ID:        idBaru,
		Nama:      nama,
		Prioritas: prioritas,
		Selesai:   false,
	}

	daftarTugas = append(daftarTugas, tugasBaru)
	fmt.Printf("Sukses! Tugas '%s' berhasil ditambahkan.\n", nama)
}

func lihatTugas() {
	fmt.Println("\nDaftar Tugas Anda")
	if len(daftarTugas) == 0 {
		fmt.Println("(Belum ada tugas)")
		return
	}

	for i, t := range daftarTugas {
		status := "Belum Selesai"
		if t.Selesai {
			status = "SELESAI"
		}
		fmt.Printf("%d. [ID: %d] %s (Prioritas: %s) - Status: %s\n", i+1, t.ID, t.Nama, t.Prioritas, status)
	}
}

func tandaiSelesai(scanner *bufio.Scanner) {
	lihatTugas()
	fmt.Print("Masukkan ID Tugas yang selesai: ")
	var idTarget int
	_, err := fmt.Scanln(&idTarget)
	if err != nil {
		fmt.Println("Error: Input harus berupa angka ID.")
		scanner.Scan() 
		return
	}

	ditemukan := false
	for i := range daftarTugas {
		if daftarTugas[i].ID == idTarget {
			daftarTugas[i].Selesai = true
			fmt.Printf("Tugas '%s' telah ditandai SELESAI.\n", daftarTugas[i].Nama)
			ditemukan = true
			break
		}
	}

	if !ditemukan {
		fmt.Println("Error: ID Tugas tidak ditemukan.")
	}
}

func hapusTugas(scanner *bufio.Scanner) {
	lihatTugas()
	fmt.Print("Masukkan ID Tugas yang akan dihapus: ")
	var idTarget int
	_, err := fmt.Scanln(&idTarget)
	if err != nil {
		fmt.Println("Error: Input harus berupa angka.")
		scanner.Scan()
		return
	}

	indexHapus := -1
	for i, t := range daftarTugas {
		if t.ID == idTarget {
			indexHapus = i
			break
		}
	}

	if indexHapus != -1 {
		daftarTugas = append(daftarTugas[:indexHapus], daftarTugas[indexHapus+1:]...)
		fmt.Println("Data berhasil dihapus.")
	} else {
		fmt.Println("Error: ID tidak ditemukan.")
	}
}