package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/db/sqlc"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/invite"
	"github.com/No-Void-Minds/nvm-doomsday/backend/internal/registration"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errUsage = errors.New("pemakaian salah")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()

	if errors.Is(err, errUsage) {
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gagal:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	switch args[0] {
	case "hash-password":
		return hashPassword(os.Stdin, os.Stdout)
	case "event":
		return withPool(ctx, func(pool *pgxpool.Pool) error { return eventCmd(ctx, pool, args[1:]) })
	case "cancel", "rename":
		return withPool(ctx, func(pool *pgxpool.Pool) error {
			return registrationCmd(ctx, registration.NewService(pool), args)
		})
	case "invite":
		return withPool(ctx, func(pool *pgxpool.Pool) error {
			return inviteCmd(ctx, invite.NewService(pool), args[1:], "")
		})
	case "rundown":
		if len(args) != 2 || args[1] != "list" {
			return errUsage
		}
		return withPool(ctx, func(pool *pgxpool.Pool) error { return rundownList(ctx, sqlc.New(pool)) })
	case "batch":
		return withPool(ctx, func(pool *pgxpool.Pool) error { return batchCmd(ctx, invite.NewService(pool), args[1:]) })
	// Alias lama dari sebelum ada daftar Regular: sama dengan invite --tier vip.
	case "vip":
		return withPool(ctx, func(pool *pgxpool.Pool) error {
			return inviteCmd(ctx, invite.NewService(pool), args[1:], sqlc.InviteTierVip)
		})
	default:
		return errUsage
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Pemakaian: doomsday-admin <perintah>

Perintah:
  hash-password             baca sandi dari stdin, cetak hash bcrypt untuk ADMIN_PASSWORD_HASH
  event show                tampilkan konfigurasi acara dan jumlah peserta
  event set <field> <nilai> ubah satu field, nilai "-" mengosongkan field yang boleh kosong
  event set --note <teks>   ubah catatan acara (baris Bonus di kartu acara), --note "" mengosongkan
  rundown list              tampilkan rundown halaman undangan. Ubah rundown lewat halaman admin
  cancel <kode>             batalkan registrasi, nama akun undangannya bisa dipakai lagi
  rename <kode> <posisi> [--name ..] [--email ..] [--account ..] [--size ..]
                            ubah data satu peserta, posisi 0 pendaftar, 1 sampai 3 tamu.
                            --size (S, M, L, XL, XXL) hanya untuk posisi 0
  batch list                tampilkan batch undangan, jadwal, status, dan jumlah registrasi
  batch add <nama-batch>    buat batch tanpa jadwal (belum buka sampai jadwalnya diisi)
  batch set <nama-batch> <field> <nilai>
                            field: name, opens_at, closes_at. Jam tutup berlaku sampai akhir
                            menitnya. Nilai "-" mengosongkan jadwal
  invite list [--tier regular|vip]
                            tampilkan daftar undangan dan registrasi tiap nama
  invite add --tier regular|vip <nama>...
                            tambah nama ke daftar Regular atau VIP. Nama di luar
                            kedua daftar tidak bisa mendaftar
  invite off <nama>         nonaktifkan nama, registrasi yang sudah memakainya tetap berlaku
  invite on <nama>          aktifkan lagi nama yang pernah dinonaktifkan
  invite move <nama> --tier regular|vip
                            pindah nama ke daftar lain, ditolak kalau nama sedang dipakai
  vip list|add|off|on ...   alias lama, sama dengan invite ... --tier vip

Field event: title, film_title, cinema_name, address, city, studio, gather_at, show_at,
             show_until, exchange_at, exchange_until, map_url, max_guests_vip, is_open
Format jam: "YYYY-MM-DD HH:MM" dalam WIB, contoh: event set show_at "2026-12-18 19:00"`)
}

// CLI login sebagai doomsday_app, sama seperti backend, jadi tidak bisa menghapus data atau mengubah tabel.
func withPool(ctx context.Context, fn func(*pgxpool.Pool) error) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL belum diisi, jalankan dulu: set -a; . ./.env; set +a")
	}
	pool, err := db.NewPool(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	return fn(pool)
}
