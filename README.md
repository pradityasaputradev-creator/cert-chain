# CertChain

> ⛓️ CertChain: on-chain academic certificate verification, built from scratch in Go. Features PBFT consensus with view change, libp2p networking, ECDSA signatures, and a 4-node Docker Compose setup. A learning project.

Blockchain verifikasi ijazah antar perguruan tinggi, ditulis dengan Go.

## Fitur
- Tanda tangan ECDSA, penyimpanan BadgerDB, jaringan libp2p
- Konsensus PBFT tiga fase: block sah jika disetujui 3 dari 4 kampus
- Terbitkan, cabut, dan verifikasi ijazah (hanya hash yang disimpan di chain)
- View change: ketua diganti otomatis kalau tidak merespons
- Salt acak per ijazah dengan kode verifikasi (HMAC-SHA256)
- Aturan cabut dan penolakan replay dicek di setiap node
- Halaman verifikasi dan halaman admin di browser
- API key untuk terbitkan dan cabut
- Docker Compose untuk 4 node, mati dengan rapi
- Tes otomatis (termasuk ketua mati dan ketua curang) lewat GitHub Actions

## Arsitektur
```mermaid
flowchart LR
    U[Pengguna] -->|HTTP| N1[Kampus 1 - ketua]
    N1 <-->|libp2p| N2[Kampus 2]
    N1 <-->|libp2p| N3[Kampus 3]
    N1 <-->|libp2p| N4[Kampus 4]
    N2 <--> N3
    N3 <--> N4
    N2 <--> N4
```

## Menjalankan dengan Docker
    $env:CERTCHAIN_API_KEY = "kunci-rahasia-kamu"
    docker compose -f deployments/docker-compose.yml up -d
    docker compose -f deployments/docker-compose.yml stop

Setelah clone baru, jalankan dulu `go run ./cmd/cli` untuk membuat kunci, lalu
salin ke volume Docker sebelum `up`:

    docker compose -f deployments/docker-compose.yml create
    1..4 | ForEach-Object { docker compose -f deployments/docker-compose.yml cp ".\data\node$_\." "node${_}:/app/data/node$_" }

## Menjalankan tanpa Docker
    go run ./cmd/cli          # sekali saja: buat kunci dan genesis.json
    go run ./cmd/node -id 1   # ulangi untuk id 2, 3, 4 di terminal lain

Halaman verifikasi: http://localhost:8001\
Halaman admin (butuh API key): http://localhost:8001/admin

Terbitkan dan cabut butuh API key. Atur sebelum menyalakan node 1:

    $env:CERTCHAIN_API_KEY = "kunci-rahasia-kamu"
    curl.exe -H "X-API-Key: $env:CERTCHAIN_API_KEY" -F "file=@ijazah.pdf" http://localhost:8001/issue
    curl.exe -H "X-API-Key: $env:CERTCHAIN_API_KEY" -F "file=@ijazah.pdf" http://localhost:8001/revoke

## Keterbatasan
- Kode verifikasi tidak disimpan server; kalau hilang, ijazah harus diterbitkan ulang
- Ijazah lama (tanpa salt) masih diverifikasi tanpa kode
- PBFT dengan 4 node hanya tahan 1 node bermasalah
- View change: ketua diganti otomatis; selama ketua mati tiap transaksi menunggu sekitar 8 detik
- Suara konsensus belum disimpan ke disk, jadi belum aman kalau node restart di tengah ronde
- Autentikasi hanya satu API key bersama, tanpa HTTPS
- Semua node berjalan di satu komputer (127.0.0.1)

## Tampilan
![Valid](docs/valid.png)
![Dicabut](docs/dicabut.png)
![Tidak ditemukan](docs/tidak-ditemukan.png)

## Kode verifikasi
Saat diterbitkan, tiap ijazah mendapat salt acak yang ditampilkan sebagai **kode verifikasi**.
Verifikasi dan pencabutan butuh file ijazah beserta kodenya:

    curl.exe -F "file=@ijazah.pdf" -F "kode=KODE" http://localhost:8001/verify
    curl.exe -H "X-API-Key: $env:CERTCHAIN_API_KEY" -F "file=@ijazah.pdf" -F "kode=KODE" http://localhost:8001/revoke
