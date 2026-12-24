package api

const page = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CertChain - Verifikasi Ijazah</title>
<style>
body{font-family:sans-serif;max-width:420px;margin:60px auto;padding:0 16px}
input,button{display:block;width:100%;margin:12px 0;padding:10px;box-sizing:border-box}
#hasil{padding:16px;text-align:center;font-size:20px;font-weight:bold;color:#fff}
</style>
</head>
<body>
<h1>CertChain</h1>
<p>Upload file ijazah untuk mengecek keasliannya.</p>
<form id="form">
<input type="file" name="file" required>
<button>Verifikasi</button>
</form>
<div id="hasil"></div>
<script>
var form = document.getElementById("form");
var hasil = document.getElementById("hasil");
form.file.onchange = function () { hasil.textContent = ""; hasil.style.background = ""; };
form.onsubmit = async function (e) {
  e.preventDefault();
  var warna = {"valid": "#15803d", "dicabut": "#b91c1c", "tidak ditemukan": "#52525b"};
  try {
    var res = await fetch("/verify", {method: "POST", body: new FormData(form)});
    var teks = (await res.text()).trim();
    hasil.textContent = res.ok ? teks.toUpperCase() : "GAGAL: " + teks;
    hasil.style.background = res.ok ? warna[teks] : "#b45309";
  } catch (err) {
    hasil.textContent = "Node tidak bisa dihubungi";
    hasil.style.background = "#b45309";
  }
};
</script>
</body>
</html>`
