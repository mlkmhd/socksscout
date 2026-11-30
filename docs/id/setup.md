# SocksScout — Panduan instalasi

[README](README.md) · [Bahasa](../../README.md#languages) · [English](../setup.md)

SocksScout adalah proksi SOCKS5 lokal yang ringan. Program ini menemukan dan menguji proksi publik SOCKS5 dan HTTP CONNECT, lalu beralih ke jalur cadangan yang terverifikasi saat jalur aktif gagal. Image mendukung Linux amd64 dan arm64 dan dapat berjalan di macOS dan Windows melalui Docker.

## 1. Instal Docker

Jalankan Docker Desktop di macOS atau Windows. Di Linux, instal Docker Engine dan plugin Compose. Pastikan Docker berjalan dan Compose tersedia. Image bersifat publik dan bisa dipakai tanpa login ke registry atau build lokal. [Instalasi Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Jalankan SocksScout

Jalankan perintah ini di terminal komputer atau server yang akan menjadi host proksi. Di Windows PowerShell, gunakan `curl.exe` sebagai pengganti `curl`. Anda juga bisa mengunduh berkas Compose dari GitHub dan menyimpannya sebagai `compose.yaml` dalam folder kosong. [Berkas Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Tunggu baris log yang berisi `selected` dan alamat proksi. Pemindaian pertama dapat memakan waktu sekitar satu menit. Tekan Ctrl+C untuk keluar dari tampilan log. Kontainer tetap berjalan di latar belakang.

## 3. Hubungkan Firefox atau Telegram

Pilih SOCKS5, isi host `127.0.0.1` dan port `1080`. Kosongkan nama pengguna dan kata sandi.

- **Firefox** — Buka pengaturan proksi dan pilih konfigurasi manual. Isi alamat pada **SOCKS Host**, pilih **SOCKS v5**, dan aktifkan DNS melalui proksi SOCKS v5. [Bantuan Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Buka **Settings → Advanced → Connection Type**, tambahkan proksi SOCKS5 dan aktifkan. Di Telegram untuk macOS, lihat **Settings → Data and Storage → Use Proxy**. [Bantuan Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Terhubung ke server jarak jauh

Pertahankan pemetaan port di alamat loopback server. Jalankan terowongan SSH pada komputer yang menjalankan Firefox atau Telegram, lalu ganti `user@your-server` dengan nama pengguna SSH dan alamat server. Biarkan terminal terbuka dan gunakan pengaturan proksi lokal yang sama seperti di atas.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Operator proksi publik dapat melihat tujuan koneksi dan membaca lalu lintas yang tidak dienkripsi. SOCKS5 ini hanya membawa TCP. Batasi port tanpa autentikasi ke alamat loopback.

## 5. Uji koneksi

Jalankan perintah ini pada komputer yang menjalankan aplikasi klien. Respons HTTP 200 memastikan permintaan HTTPS melewati SOCKS5 dan kueri DNS juga dikirim lewat proksi.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Perbarui, atur, atau hentikan

Dua perintah pertama memperbarui image dan menjalankan layanan. Jalankan perintah terakhir secara terpisah untuk menghentikan dan menghapus layanan Compose. Ubah `REFRESH_INTERVAL` di Compose (bawaan `1h`) untuk menyesuaikan interval pembaruan daftar, lalu jalankan lagi `docker compose up -d`.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Pemecahan masalah

- **Port sudah digunakan.** Ubah hanya port yang dipublikasikan, misalnya ke `127.0.0.1:1081:1080/tcp`. Sesuaikan port aplikasi, perintah pengujian, atau sisi server terowongan SSH sesuai kebutuhan.
- **Tidak ada proksi terverifikasi.** Periksa log kontainer. Host perlu dapat mengakses daftar publik dan proksi kandidat. Proksi publik kadang tidak tersedia. Coba lagi setelah jalur yang berfungsi ditemukan. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Hanya peramban atau Telegram yang terhubung.** Periksa jenis SOCKS5, host, dan port di aplikasi. Di Firefox, periksa juga DNS melalui proksi. Koneksi aktif dapat putus saat perpindahan jalur. Fitur seperti panggilan UDP mungkin memerlukan jalur lain.

[README](README.md) · [Bahasa](../../README.md#languages)
