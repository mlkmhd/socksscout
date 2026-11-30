# SocksScout — Bahasa Indonesia

[Bahasa](../../README.md#languages) · [English](../../README.md)

SocksScout adalah proksi SOCKS5 lokal yang ringan. Program ini menemukan dan menguji proksi publik SOCKS5 dan HTTP CONNECT, lalu beralih ke jalur cadangan yang terverifikasi saat jalur aktif gagal. Image mendukung Linux amd64 dan arm64 dan dapat berjalan di macOS dan Windows melalui Docker.

**[Panduan instalasi](setup.md)** · [Berkas Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Pilih SOCKS5, isi host `127.0.0.1` dan port `1080`. Kosongkan nama pengguna dan kata sandi.

## Pemilihan jalur

Saat mulai dan secara bawaan setiap jam, SocksScout mengambil daftar Dahono dan menguji hingga 96 entri per protokol. Jalur yang lolos validasi sertifikat HTTPS dan pengujian Telegram MTProto diurutkan berdasarkan waktu respons HTTPS. Program menyimpan hingga lima jalur dan memeriksanya setiap menit. Jika koneksi TCP aktif terputus, aplikasi perlu menyambung kembali untuk memakai jalur cadangan. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Operator proksi publik dapat melihat tujuan koneksi dan membaca lalu lintas yang tidak dienkripsi. SOCKS5 ini hanya membawa TCP. Batasi port tanpa autentikasi ke alamat loopback.

## Pengembangan dan penerbitan

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Override Compose untuk pengembangan membangun biner Go statis dan memasukkannya bersama sertifikat CA ke image scratch. GitHub Actions menjalankan tes dan menerbitkan `latest` dari `main`, tag SHA untuk setiap build, serta tag versi dari tag Git seperti `v0.1.0`.
