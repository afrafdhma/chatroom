# chatroom

Server chat terminal multi-klien berbasis **TCP** dengan dukungan nickname, room, dan **shutdown rapi** (Go standar tanpa dependensi eksternal).

## Fitur
- Banyak klien terhubung secara konkuren.
- Perintah `/nick <nama>` untuk ganti nickname.
- Perintah `/join <room>` untuk pindah room.
- Perintah `/quit` untuk keluar.
- **Graceful shutdown** saat menerima sinyal `SIGINT`/`SIGTERM`.

## Cara Instal
Pastikan Go 1.21+ sudah terpasang.

```bash
cd 14-chatroom
go build -o chatroom .
```

## Contoh Pakai
Jalankan server:
```bash
./chatroom -addr :9000
```

Hubungkan klien dari terminal lain (misal dengan `nc` atau `telnet`):
```bash
nc localhost 9000
```

Menjalankan unit test:
```bash
go test -v ./...
```
