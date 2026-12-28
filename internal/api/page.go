package api

const head = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CertChain</title>
<style>
body{font-family:system-ui,sans-serif;background:#f4f4f5;color:#18181b;margin:0;padding:48px 16px}
main{max-width:420px;margin:auto;background:#fff;padding:28px;border-radius:12px;box-shadow:0 2px 12px #0002}
h1{margin:0 0 4px}
input,button{width:100%;box-sizing:border-box;margin:8px 0;padding:12px;font-size:15px;border-radius:8px;border:1px solid #d4d4d8}
button{background:#1d4ed8;color:#fff;border:0;cursor:pointer}
button.bahaya{background:#b91c1c}
button:disabled{opacity:.5}
#hasil{margin-top:12px;border-radius:8px;text-align:center;font-weight:bold;color:#fff;overflow-wrap:anywhere;white-space:pre-line}
#hasil:not(:empty){padding:16px}
a{color:#1d4ed8}
</style>
</head>
<body><main>
<h1>CertChain</h1>
`

// script dipakai kedua halaman untuk mengirim file.
const script = `<div id="hasil" role="status"></div>
<script>
var form = document.getElementById("form");
var hasil = document.getElementById("hasil");
function tampil(teks, warna) { hasil.textContent = teks; hasil.style.background = warna; }
form.file.onchange = function () { tampil("", ""); };
async function kirim(url, headers) {
  if (!form.reportValidity()) return;
  var tombol = form.querySelectorAll("button");
  tombol.forEach(function (b) { b.disabled = true; });
  tampil("Memproses...", "#52525b");
  try {
    var res = await fetch(url, {method: "POST", headers: headers, body: new FormData(form)});
    var teks = (await res.text()).trim();
    var warna = {"valid": "#15803d", "dicabut": "#b91c1c", "tidak ditemukan": "#52525b"}[teks];
    if (!res.ok) tampil("GAGAL: " + teks, "#b45309");
    else if (warna) tampil(teks.toUpperCase(), warna);
    else tampil(teks, teks.startsWith("dicabut") ? "#b91c1c" : "#15803d");
  } catch (err) {
    tampil("Node tidak bisa dihubungi", "#b45309");
  }
  tombol.forEach(function (b) { b.disabled = false; });
}
</script>
`

const page = head + `<p>Upload file ijazah untuk mengecek keasliannya.</p>
<form id="form">
<input type="file" name="file" required>
<input type="text" name="kode" placeholder="Kode verifikasi (jika ada)" autocomplete="off">
<button>Verifikasi</button>
</form>
` + script + `<script>
form.onsubmit = function (e) { e.preventDefault(); kirim("/verify", {}); };
</script>
<p><a href="/admin">Halaman admin kampus</a></p>
</main></body></html>`

const adminPage = head + `<p>Terbitkan atau cabut ijazah. Pencabutan hanya bisa di kampus penerbit.</p>
<form id="form">
<input type="password" id="kunci" placeholder="API key" autocomplete="off" required>
<input type="file" name="file" required>
<input type="text" name="kode" placeholder="Kode verifikasi (jika ada)" autocomplete="off">
<button type="button" id="terbit">Terbitkan</button>
<button type="button" id="cabut" class="bahaya">Cabut ijazah</button>
</form>
` + script + `<script>
function kunci() { return {"X-API-Key": document.getElementById("kunci").value}; }
form.onsubmit = function (e) { e.preventDefault(); };
document.getElementById("terbit").onclick = function () { kirim("/issue", kunci()); };
document.getElementById("cabut").onclick = function () {
  if (confirm("Cabut ijazah ini? Tidak bisa dibatalkan.")) kirim("/revoke", kunci());
};
</script>
<p><a href="/">Kembali ke verifikasi</a></p>
</main></body></html>`
