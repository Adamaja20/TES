package main

import "fmt"

// bacaInt membaca satu bilangan bulat dari user.
// Mengembalikan false kalau input bukan angka.
func bacaInt() (int, bool) {
	var x int
	_, err := fmt.Scan(&x)
	if err != nil {
		var sampah string
		fmt.Scanln(&sampah) // buang sisa input yang salah
		return 0, false
	}
	return x, true
}

func main() {
	nama := [5]string{"Air Mineral", "Teh Botol", "Kopi Kaleng", "Biskuit", "Cokelat"}
	harga := [5]int{3000, 5000, 8000, 6000, 10000}
	stok := [5]int{5, 3, 0, 10, 2}

	saldo := 0 // uang yang tampil di layar mesin (tidak ada kembalian)
	totalPenjualan := 0
	jumlahTransaksi := 0
	jumlahQR := 0
	lagi := true

	for lagi {
		// 1. Tampilkan menu dan saldo
		fmt.Println("\n=== VENDING MACHINE ===")
		fmt.Printf("Saldo di layar: Rp%d\n", saldo)
		for i := 0; i < 5; i++ {
			if stok[i] == 0 {
				fmt.Printf("%d. %-12s - HABIS\n", i+1, nama[i])
			} else {
				fmt.Printf("%d. %-12s - Rp%d - stok: %d\n", i+1, nama[i], harga[i], stok[i])
			}
		}

		// 2. Input pilihan produk (ulangi sampai valid)
		idx := -1
		for idx == -1 {
			fmt.Print("Pilih nomor produk (1-5): ")
			pilihan, ok := bacaInt()
			if !ok || pilihan < 1 || pilihan > 5 {
				fmt.Println("Error: nomor produk tidak valid")
			} else if stok[pilihan-1] == 0 {
				fmt.Println("Error: stok habis, pilih produk lain")
			} else {
				idx = pilihan - 1
			}
		}

		batal := false
		qrDipakai := false

		// 3. Kalau saldo belum cukup, pilih metode pembayaran
		if saldo < harga[idx] {
			kurang := harga[idx] - saldo
			fmt.Printf("\nProduk: %s (Rp%d), kurang Rp%d\n", nama[idx], harga[idx], kurang)

			// 3a. Pilih metode (ulangi sampai valid)
			metode := -1
			for metode == -1 {
				fmt.Println("Pilih metode pembayaran:")
				fmt.Println("1. Tunai (masukkan uang)")
				fmt.Println("2. QR")
				fmt.Println("0. Batal")
				fmt.Print("Pilihan: ")
				m, ok := bacaInt()
				if !ok || m < 0 || m > 2 {
					fmt.Println("Error: metode tidak valid")
				} else {
					metode = m
				}
			}

			switch metode {
			case 0:
				batal = true

			case 1:
				// Tunai: tambah saldo sampai cukup (atau batal)
				for saldo < harga[idx] && !batal {
					fmt.Printf("Saldo Rp%d, kurang Rp%d\n", saldo, harga[idx]-saldo)
					fmt.Print("Masukkan uang (0 = batal): ")
					uang, ok := bacaInt()

					if !ok {
						fmt.Println("Error: masukkan angka")
					} else if uang == 0 {
						batal = true
					} else if uang < 0 {
						fmt.Println("Error: nominal tidak boleh negatif")
					} else {
						switch uang {
						case 1000, 2000, 5000, 10000, 20000, 50000:
							saldo += uang
						default:
							fmt.Println("Error: pecahan tidak diterima")
						}
					}
				}

			case 2:
				// QR: tampil setelah produk dipilih (hanya tulisan)
				fmt.Println("\n+--------------------------+")
				fmt.Println("|        [ QR CODE ]       |")
				fmt.Println("|   ##  ## ##  ##  ## ##   |")
				fmt.Println("|   ## ##   ## ##  ##  #   |")
				fmt.Println("|   #  ## ##  ##  ## ##    |")
				fmt.Println("|   Scan untuk membayar    |")
				fmt.Printf("|   Total: Rp%-13d |\n", kurang)
				fmt.Println("+--------------------------+")

				sudahBayar := ""
				for sudahBayar != "y" && sudahBayar != "n" {
					fmt.Print("Sudah bayar? (y = sudah, n = batal): ")
					fmt.Scan(&sudahBayar)
					if sudahBayar != "y" && sudahBayar != "n" {
						fmt.Println("Error: ketik y atau n")
					}
				}

				if sudahBayar == "y" {
					fmt.Println("Pembayaran QR berhasil!")
					saldo += kurang
					qrDipakai = true
				} else {
					batal = true
				}
			}
		}

		// 4. Proses transaksi
		if batal {
			fmt.Printf("Pembelian dibatalkan. Saldo Rp%d tetap tersimpan di layar\n", saldo)
		} else {
			saldo -= harga[idx]
			stok[idx]--
			totalPenjualan += harga[idx]
			jumlahTransaksi++
			if qrDipakai {
				jumlahQR++
			}

			fmt.Println("\n--- STRUK ---")
			fmt.Println("Produk     :", nama[idx])
			fmt.Println("Harga      : Rp", harga[idx])
			fmt.Println("Sisa saldo : Rp", saldo)
			fmt.Println("Terima kasih!")
		}

		// 5. Beli lagi?
		jawab := ""
		for jawab != "y" && jawab != "n" {
			fmt.Print("Beli lagi? (y/n): ")
			fmt.Scan(&jawab)
			if jawab != "y" && jawab != "n" {
				fmt.Println("Error: ketik y atau n")
			}
		}
		if jawab == "n" {
			lagi = false
		}
	}

	// 6. Ringkasan
	fmt.Println("\n=== RINGKASAN ===")
	if saldo > 0 {
		fmt.Printf("Sisa saldo Rp%d tidak dikembalikan (mesin tanpa kembalian)\n", saldo)
	}
	if jumlahTransaksi > 0 {
		rataRata := float64(totalPenjualan) / float64(jumlahTransaksi)
		fmt.Printf("Total penjualan        : Rp%d\n", totalPenjualan)
		fmt.Printf("Rata-rata per transaksi: Rp%.2f\n", rataRata)
		fmt.Printf("Transaksi pakai QR     : %d dari %d\n", jumlahQR, jumlahTransaksi)
	} else {
		fmt.Println("Tidak ada transaksi")
	}
}
