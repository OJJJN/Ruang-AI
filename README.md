# Ruang AI 0.2.2

Asisten lokal Windows 11 x64 dengan Ollama untuk obrolan, riset dokumen, dan pemrograman. Tampilan mengikuti [demo interaktif](https://ruang-ai-demo-42f8.ojen-6066.chatgpt.site). Aplikasi mulai dengan proyek pribadi kosong. Bilah samping bisa diciutkan menjadi ikon dan mengingat pilihan pengguna.

## Instalasi

1. Tutup versi lama melalui Pengaturan → Keluar dari Ruang AI. Ekspor obrolan penting sebelum memperbarui.
2. Ekstrak paket Windows dan jalankan RuangAI-Setup-0.2.2.exe. Paket belum ditandatangani secara digital.
3. Biarkan penyiapan model dicentang untuk memasang Ollama via WinGet bila diperlukan dan mengunduh lima model. Siapkan koneksi internet dan ruang kosong 25–30 GB.
4. Ketik `/help` untuk membaca panduan meski belum ada model. Atur peran tiap model di Model AI → Router.

## Fitur

- Identitas model jujur: asisten tahu model lokal yang sedang dipakai dan tidak mengaku sebagai layanan cloud.
- Jawaban Markdown ter-render rapi (judul, daftar, tabel, kode); jawaban kosong diulang otomatis sekali.
- Web search manual atau otomatis untuk info terkini, lengkap dengan sumber.
- Plugin MCP, Crossref, Gmail baca-saja, dan ElevenLabs dengan persetujuan sebelum eksekusi.
- Memori proyek dan global, dokumen sebagai sumber jawaban, skills lewat perintah `/nama`.
- Menu Jadwal untuk prompt berulang ala cron saat aplikasi terbuka.
- Gateway lokal kompatibel Anthropic untuk alat seperti VS Code.

Lihat [ROADMAP.md](ROADMAP.md) untuk pemetaan fitur berikutnya.

Baca [Panduan.txt](Panduan.txt) untuk format dokumen, pemasangan skill, konfigurasi plugin, akses VS Code, dan batasan. Aplikasi membuka antarmuka di 127.0.0.1 port 17843. Riwayat dan dokumen disimpan lokal dalam profil browser tanpa enkripsi tambahan. Web dan plugin bisa mengirim data keluar. Kredensial layanan tidak disertakan.

## Build Windows x64

Siapkan Go 1.24.4 atau lebih baru dan NSIS 3 di PATH. Jalankan dari direktori proyek pada PowerShell.

```powershell
go vet -buildvcs=false .
go build -trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui" -o RuangAI.exe .
makensis installer.nsi
```

Uji unit pada Linux dengan `go test -buildvcs=false ./`. Simulator Linux hanya untuk pengujian. Aset PDF.js disertakan bersama lisensinya.
