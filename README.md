# CertChain

Blockchain verifikasi ijazah antar perguruan tinggi, ditulis dengan Go.

## Fitur
- Tanda tangan ECDSA, penyimpanan BadgerDB, jaringan libp2p
- Konsensus PBFT tiga fase: block sah jika disetujui 3 dari 4 kampus
- Terbitkan, cabut, dan verifikasi ijazah (hanya hash yang disimpan di chain)

## Menjalankan
    go run ./cmd/cli          # sekali saja: buat kunci dan genesis.json
    go run ./cmd/node -id 1   # ulangi untuk id 2, 3, 4 di terminal lain

Halaman verifikasi: http://localhost:8001

    curl.exe -F "file=@ijazah.pdf" http://localhost:8001/issue
    curl.exe -F "file=@ijazah.pdf" http://localhost:8001/revoke

## Keterbatasan
- Ketua tetap (kampus 1), belum ada view change
- /issue dan /revoke belum memakai autentikasi
- Semua node berjalan di satu komputer (127.0.0.1)
