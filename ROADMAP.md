# Roadmap Ruang AI

Pemetaan fitur agen ala Hermes ke Ruang AI lokal. Prinsipnya: semua jalan di
perangkat pengguna, tindakan eksternal selalu minta persetujuan, dan tidak ada
skor atau klaim yang belum diuji.

## Sudah ada
 
Agent Mode menjalankan langkah lokal berurutan dan meninjau draf. Lima prosedur diadaptasi dari [Hermes Agent](HERMES.md).


| Kemampuan | Di Ruang AI |
| --- | --- |
| Web search | Tombol Web manual, plus otomatis untuk pertanyaan info terkini (berita, harga, cuaca, jadwal). Sumber ditampilkan dan dikutip. |
| Tools / plugin | MCP Streamable HTTP, Crossref, Gmail baca-saja, ElevenLabs. Pemilihan otomatis aktif secara bawaan, eksekusi tetap minta persetujuan berisi parameter. |
| Memory | Memori proyek (`/ingat`), memori global semua proyek (`/ingat-global`), dokumen proyek sebagai sumber jawaban (RAG lokal). |
| Skills | Skill bawaan dan buatan sendiri, impor `SKILL.md`, dipanggil lewat `/nama`. |
| Cron / jadwal | Menu Jadwal: prompt berulang (minimum 15 menit) saat aplikasi terbuka; yang terlewat dijalankan sekali saat aplikasi dibuka lagi. |
| Gateway | Endpoint lokal kompatibel Anthropic (`/v1/messages`) untuk alat seperti VS Code, dilindungi kunci lokal. |
| Router model | Otomatis Cepat/Sedang/Mendalam berdasarkan tugas, ukuran model, dan beban GPU. |

## Berikutnya

1. **Perluas pemeriksaan perangkat** (database dan pratinjau memori sudah ada di main) — rekomendasi model
   berdasarkan riset dan benchmark, dengan label kepercayaan
   Verified/Benchmarked/Estimated/Unknown. Bukan sekadar muat di VRAM.
2. **Jadwal sebagai layanan latar** — tugas tetap jalan saat jendela ditutup,
   dengan log hasil dan notifikasi Windows.
3. **Gateway pesan** — Telegram/WhatsApp sebagai pintu masuk opsional, hanya
   untuk akun pemilik, dengan persetujuan untuk tindakan keluar.
4. **Tool file & terminal terbatas** — baca/tulis folder proyek yang dipilih
   pengguna, perintah terminal dari daftar izin, selalu dengan persetujuan
   dan log. Tidak ada akses bebas ke seluruh disk.
5. **Browser terkendali** — buka halaman dan ringkas isinya dengan izin per
   situs; tanpa login otomatis.
6. **Sub-agen lokal** — pecah tugas besar ke model kecil paralel bila VRAM
   cukup, hasil digabung model utama.
7. **Benchmark lokal** — ukur tok/s dan kualitas jawaban Bahasa
   Indonesia/coding di perangkat pengguna untuk memberi label Verified.
