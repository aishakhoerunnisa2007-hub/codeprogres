package main
import"fmt"

const NMAX = 100
type tabFilm [NMAX]Film
type film struct{
	judul string
	tahun rilis int
	deskripsi string
	genre string
	rating float64
}
type tabFilm [NMAX]Film
var daftarFilm tabFilm
var n int

func sequentialSearch(judul string) int {
	var i, found int

	found = -1
	i = 0
	for i < n && found == -1 {
		if dataFilm[i].judul == judul {
			found = i
		}
		i++
	}
	return found
}

func menu() {
	var pilihan int

	for {
		fmt.Println("\n=== CINE REVIEW ===")
		fmt.Println("1. Tambah Film")
		fmt.Println("2. Tampilkan Film")
		fmt.Println("3. Ubah Film")
		fmt.Println("4. Hapus Film")
		fmt.Println("5. Cari Film")
		fmt.Println("6. Urutkan Film")
		fmt.Println("7. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahkanFilm()
		case 2:
			tampilkanFilm()
		case 3:
			mengubahFilm()
		case 4:
			menghapusFilm()
		case 5:
			mencariFilm()
		case 6:
			mengurutkanFilm()
		case 7:
			statistik()
		case 0:
			fmt.Println("Keluar")
			return
		default:
			fmt.Println("Tidak valid.")
		}
	}
}

func tambahkanFilm() {
	var jumlahFilm int

	if jumlahFilm >= NMAX {
		fmt.Println("Data penuh")
		return
	}
	fmt.Print("Judul: ")
	fmt.Scan(&daftarFilm[jumlahFilm].judul)

	fmt.Print("Tahun: ")
	fmt.Scan(&daftarFilm[jumlahFilm].tahun)

	fmt.Print("Genre: ")
	fmt.Scan(&daftarFilm[jumlahFilm].genre)

	fmt.Print("Deskripsi: ")
	fmt.Scan(&daftarFilm[jumlahFilm].deskripsi)

	fmt.Print("Rating: ")
	fmt.Scan(&daftarFilm[jumlahFilm].rating)

	jumlahFilm = jumlahFilm + 1

	fmt.Println("Film berhasil ditambahkan")
}

func tampilkanFilm() {
	var i, jumlahFilm int

	if jumlahFilm == 0 {
		fmt.Println("Belum ada data film")
		return
	}
	for i = 0; i < jumlahFilm; i++ {
		fmt.Println("Film ke-", i+1)
		fmt.Println("Judul: ", dataFilm[i].Judul)
		fmt.Println("Tahun Rilis: ", dataFilm[i].TahunRilis)
		fmt.Println("Deskripsi: ", dataFilm[i].Deskripsi)
		fmt.Println("Genre: ", dataFilm[i].Genre)
		fmt.Println("Rating: ", dataFilm[i].Rating)
		fmt.Println()
	}
}

func mengubahFilm() {
	var judul string
	var found int

	fmt.Print("Masukkan judul film: ")
	fmt.Scan(&judul)

	found = sequentialSearch(judul)
	if found == -1 {
		fmt.Println("Film tidak ditemukan")
	} else {
		fmt.Print("Judul baru: ")
		fmt.Scan(&dataFilm[found].judul)
		fmt.Print("Tahun rilis baru: ")
		fmt.Scan(&dataFilm[found].tahunRilis)
		fmt.Print("Deskripsi baru: ")
		fmt.Scan(&dataFilm[found].deskripsi)
		fmt.Print("Genre baru: ")
		fmt.Scan(&dataFilm[found].genre)
		fmt.Print("Rating baru: ")
		fmt.Scan(&dataFilm[found].rating)
	}
}

func menghapusFilm() {
	var judul string
	var found, i int

	fmt.Print("Masukkan judul film yang ingin dihapus: ")
	fmt.Scan(&judul)

	found = sequentialSearch(judul)
	if found == -1 {
		fmt.Println("Film tidak ditemukan")
	} else {
		i = found
		for i < jumlahFilm-1 {
			daftarFilm[i] = daftarFilm[i+1]
			i++
		}
		jumlahFilm--
		fmt.Println("Film berhasil dihapus")
	}
}

func mencariFilm(){
	var pilihan int
	var judul, genre string
	var idx, i int

	fmt.Println("1. Cari Film Berdasarkan Judul")
	fmt.Println("2. Cari Film Berdasarkan Genre")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		fmt.Print("Masukkan judul film: ")
		fmt.Scan(&judul)

		idx = sequentialSearchJudul(judul)
		if idx == -1 {
			fmt.Println("Film tidak ditemukan")
		} else {
			fmt.Println("Judul      :", daftarFilm[idx].judul)
			fmt.Println("Tahun      :", daftarFilm[idx].tahunRilis)
			fmt.Println("Deskripsi  :", daftarFilm[idx].deskripsi)
			fmt.Println("Genre      :", daftarFilm[idx].genre)
			fmt.Println("Rating     :", daftarFilm[idx].rating)
		}
	} else if pilihan == 2 {
		fmt.Print("Masukkan genre: ")
		fmt.Scan(&genre)
		idx = 0

		for i = 0; i < jumlahFilm; i++ {
			if daftarFilm[i].genre == genre {
				fmt.Println(daftarFilm[i].judul)
				idx++
			}
		}
		if idx == 0 {
			fmt.Println("Film tidak ditemukan")
		}
	} else {
		fmt.Println("Pilihan tidak valid")
	}
}


func mengurutkanFilm(){

}

func statistik(){

}


func main(){

}