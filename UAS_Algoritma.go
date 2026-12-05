package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ===========================================================
// Game Tic Tac Toe 4x4 - Golang
// Konsep utama: struct dan METHOD
//   - value receiver   : func (p Papan) Tampil()
//   - pointer receiver : func (p *Papan) Isi(...)
// Jika tidak ada yang menang (seri), permainan diulang otomatis.
// ===========================================================

const (
	Ukuran        = 4 // 4 kolom x 4 baris
	TotalKotak    = Ukuran * Ukuran
	PanjangMenang = 4 // jumlah simbol berurutan untuk menang (4 = satu baris/kolom/diagonal penuh)
)

// ---------------------- Struct Pemain ----------------------

type Pemain struct {
	Nama   string
	Simbol string
	Skor   int
}

// Method dengan value receiver (hanya membaca data).
func (p Pemain) Info() string {
	return fmt.Sprintf("%s (%s)", p.Nama, p.Simbol)
}

// Method dengan pointer receiver (mengubah data asli).
func (p *Pemain) TambahSkor() {
	p.Skor++
}

// ----------------------- Struct Papan ----------------------

type Papan struct {
	Kotak [TotalKotak]string
}

func NewPapan() *Papan {
	return &Papan{}
}

func (p *Papan) Reset() {
	p.Kotak = [TotalKotak]string{}
}

func (p Papan) isiKotak(i int) string {
	if p.Kotak[i] == "" {
		return strconv.Itoa(i + 1) // tampilkan nomor jika kosong
	}
	return p.Kotak[i]
}

func (p Papan) Tampil() {
	garis := strings.Repeat("----+", Ukuran-1) + "----"
	fmt.Println()
	for baris := 0; baris < Ukuran; baris++ {
		for kol := 0; kol < Ukuran; kol++ {
			fmt.Printf(" %2s ", p.isiKotak(baris*Ukuran+kol))
			if kol < Ukuran-1 {
				fmt.Print("|")
			}
		}
		fmt.Println()
		if baris < Ukuran-1 {
			fmt.Println(garis)
		}
	}
	fmt.Println()
}

// Mengisi kotak. Posisi bernilai 1 sampai TotalKotak.
func (p *Papan) Isi(posisi int, simbol string) error {
	if posisi < 1 || posisi > TotalKotak {
		return fmt.Errorf("posisi harus antara 1 sampai %d", TotalKotak)
	}
	if p.Kotak[posisi-1] != "" {
		return errors.New("kotak sudah terisi, pilih kotak lain")
	}
	p.Kotak[posisi-1] = simbol
	return nil
}

func (p Papan) Penuh() bool {
	for _, k := range p.Kotak {
		if k == "" {
			return false
		}
	}
	return true
}

// Menang jika ada PanjangMenang simbol berurutan
// (horizontal, vertikal, atau diagonal).
func (p Papan) CekMenang(simbol string) bool {
	arah := [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}

	for b := 0; b < Ukuran; b++ {
		for k := 0; k < Ukuran; k++ {
			if p.Kotak[b*Ukuran+k] != simbol {
				continue
			}
			for _, a := range arah {
				jumlah := 1
				for i := 1; i < PanjangMenang; i++ {
					bb := b + a[0]*i
					kk := k + a[1]*i
					if bb < 0 || bb >= Ukuran || kk < 0 || kk >= Ukuran {
						break
					}
					if p.Kotak[bb*Ukuran+kk] != simbol {
						break
					}
					jumlah++
				}
				if jumlah >= PanjangMenang {
					return true
				}
			}
		}
	}
	return false
}

// ------------------------ Struct Game ----------------------

type Game struct {
	Papan   *Papan
	Pemain  [2]*Pemain
	Giliran int // 0 atau 1
	reader  *bufio.Reader
}

func NewGame() *Game {
	return &Game{
		Papan:  NewPapan(),
		reader: bufio.NewReader(os.Stdin),
	}
}

func (g *Game) bacaBaris(prompt string) string {
	fmt.Print(prompt)
	teks, err := g.reader.ReadString('\n')
	if err != nil && teks == "" {
		fmt.Println("\nInput berakhir. Sampai jumpa!")
		os.Exit(0)
	}
	return strings.TrimSpace(teks)
}

func (g *Game) AturPemain() {
	nama1 := g.bacaBaris("Nama pemain 1 (X): ")
	if nama1 == "" {
		nama1 = "Pemain 1"
	}
	nama2 := g.bacaBaris("Nama pemain 2 (O): ")
	if nama2 == "" {
		nama2 = "Pemain 2"
	}
	g.Pemain[0] = &Pemain{Nama: nama1, Simbol: "X"}
	g.Pemain[1] = &Pemain{Nama: nama2, Simbol: "O"}
}

func (g *Game) PemainSekarang() *Pemain {
	return g.Pemain[g.Giliran]
}

func (g *Game) GantiGiliran() {
	g.Giliran = 1 - g.Giliran
}

func (g *Game) TampilSkor() {
	fmt.Println("\n--- SKOR ---")
	for _, p := range g.Pemain {
		fmt.Printf("%s : %d\n", p.Info(), p.Skor)
	}
	fmt.Println("------------")
}

// Menjalankan satu ronde. Mengembalikan true jika ada pemenang,
// false jika seri.
func (g *Game) MainSatuRonde() bool {
	g.Papan.Reset()

	for {
		g.Papan.Tampil()
		pemain := g.PemainSekarang()

		prompt := fmt.Sprintf("Giliran %s, pilih kotak (1-%d): ", pemain.Info(), TotalKotak)
		input := g.bacaBaris(prompt)
		posisi, err := strconv.Atoi(input)
		if err != nil {
			fmt.Printf("Input tidak valid! Masukkan angka 1-%d.\n", TotalKotak)
			continue
		}

		if err := g.Papan.Isi(posisi, pemain.Simbol); err != nil {
			fmt.Println("Error:", err)
			continue
		}

		if g.Papan.CekMenang(pemain.Simbol) {
			g.Papan.Tampil()
			fmt.Printf("SELAMAT! %s menang!\n", pemain.Nama)
			pemain.TambahSkor()
			return true
		}

		if g.Papan.Penuh() {
			g.Papan.Tampil()
			return false
		}

		g.GantiGiliran()
	}
}

func (g *Game) Jalankan() {
	g.AturPemain()

	for {
		ronde := 1
		// Jika seri, ronde diulang otomatis sampai ada pemenang.
		for {
			fmt.Printf("\n===== RONDE %d =====\n", ronde)
			if g.MainSatuRonde() {
				break
			}
			fmt.Println("Permainan SERI! Tidak ada pemenang, permainan diulang kembali...")
			g.GantiGiliran() // pemain yang memulai bergantian
			ronde++
		}

		g.TampilSkor()

		jawab := strings.ToLower(g.bacaBaris("\nMain lagi? (y/n): "))
		if jawab != "y" {
			fmt.Println("Terima kasih sudah bermain!")
			break
		}
		g.GantiGiliran()
	}
}

// ---------------------------- main -------------------------

func tampilkanIdentitas() {
	fmt.Println("================================")
	fmt.Println("Nama  : MUH. ALWAN HISYAM. H")
	fmt.Println("NIM   : D0426002")
	fmt.Println("Kelas : SISTEM INFORMASI 26 A")
	fmt.Println("================================")
}

func main() {
	tampilkanIdentitas()
	fmt.Printf("\n===== GAME TIC TAC TOE %dx%d =====\n", Ukuran, Ukuran)
	fmt.Printf("Menang jika berhasil menyusun %d simbol berurutan\n", PanjangMenang)
	fmt.Println("(horizontal, vertikal, atau diagonal).")
	game := NewGame()
	game.Jalankan()
}
