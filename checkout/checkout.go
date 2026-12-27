package checkout

var CheckoutHTML = `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Checkout Mandiri - NexPhone Store</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script>
        tailwind.config = { darkMode: 'class' };
        if (localStorage.theme === 'dark' || (!('theme' in localStorage) && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
            document.documentElement.classList.add('dark');
        } else {
            document.documentElement.classList.remove('dark');
        }
    </script>
</head>
<body class="bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-sans antialiased min-h-screen py-12 px-6">
    <div class="max-w-3xl mx-auto space-y-8">
        <div class="flex items-center justify-between pb-6 border-b border-slate-200 dark:border-slate-800">
            <div>
                <h1 class="text-2xl font-black">Checkout Pesanan Mandiri</h1>
                <p class="text-xs text-slate-500">Lengkapi data pengiriman untuk memproses pesanan Anda ke database.</p>
            </div>
            <a href="/home" class="px-4 py-2 rounded-full border border-slate-200 dark:border-slate-800 text-xs font-bold hover:bg-slate-100 dark:hover:bg-slate-900">← Kembali</a>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
            <!-- Form Pengiriman -->
            <form onsubmit="submitCheckout(event)" class="md:col-span-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-8 shadow-xl space-y-4">
                <h3 class="font-extrabold text-sm uppercase text-emerald-600">Informasi Penerima</h3>
                <div>
                    <label class="block text-xs font-bold mb-1">Nama Lengkap</label>
                    <input type="text" id="chkName" required placeholder="Nama Anda" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs">
                </div>
                <div>
                    <label class="block text-xs font-bold mb-1">Nomor Telepon / WhatsApp</label>
                    <input type="tel" id="chkPhone" required placeholder="08123456789" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs">
                </div>
                <div>
                    <label class="block text-xs font-bold mb-1">Alamat Lengkap Pengiriman</label>
                    <textarea id="chkAddress" required rows="3" placeholder="Jalan, Nomor Rumah, Kecamatan, Kota, Kode Pos" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs"></textarea>
                </div>
                <div>
                    <label class="block text-xs font-bold mb-1">Metode Pembayaran</label>
                    <select id="chkPayment" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs">
                        <option value="Transfer BCA / Mandiri">Transfer Bank (BCA / Mandiri)</option>
                        <option value="QRIS / E-Wallet">QRIS / E-Wallet (GoPay, OVO, DANA)</option>
                        <option value="COD (Bayar di Tempat)">COD (Bayar di Tempat)</option>
                    </select>
                </div>
                <button type="submit" class="w-full py-4 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-extrabold text-xs shadow-lg shadow-emerald-600/30 transition cursor-pointer">BUAT PESANAN & SIMPAN KE DATABASE</button>
            </form>

            <!-- Ringkasan Belanja -->
            <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-6 shadow-xl space-y-6 h-fit">
                <h3 class="font-extrabold text-sm uppercase">Ringkasan Belanja</h3>
                <div class="space-y-3 text-xs text-slate-600 dark:text-slate-400" id="summaryItems">
                    <div class="flex justify-between">
                        <span id="summaryItemName">Produk Pilihan</span>
                        <span class="font-bold text-slate-900 dark:text-white" id="summaryItemPrice">Rp 0</span>
                    </div>
                </div>
                <div class="border-t border-slate-100 dark:border-slate-800 pt-4 space-y-2">
                    <div class="flex justify-between font-extrabold text-sm text-slate-900 dark:text-white">
                        <span>Total Pembayaran:</span>
                        <span id="summaryTotal" class="text-emerald-600">Rp 0</span>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        const urlParams = new URLSearchParams(window.location.search);
        const itemName = urlParams.get('name') || 'Produk Pilihan';
        const itemPrice = Number(urlParams.get('price') || '21999000');

        document.getElementById('summaryItemName').innerText = itemName;
        document.getElementById('summaryItemPrice').innerText = 'Rp ' + itemPrice.toLocaleString('id-ID');
        document.getElementById('summaryTotal').innerText = 'Rp ' + itemPrice.toLocaleString('id-ID');

        async function submitCheckout(e) {
            e.preventDefault();
            const user_name = document.getElementById('chkName').value;
            const user_phone = document.getElementById('chkPhone').value;
            const shipping_address = document.getElementById('chkAddress').value;
            const payment_method = document.getElementById('chkPayment').value;

            try {
                const res = await fetch('/api/order', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        user_name,
                        user_phone,
                        shipping_address,
                        payment_method,
                        product_name: itemName,
                        total_amount: itemPrice
                    })
                });
                const data = await res.json();
                if (data.success) {
                    alert('Pesanan berhasil dibuat dengan Resi: ' + data.order_code);
                    const query = new URLSearchParams({ name: user_name, phone: user_phone, address: shipping_address, payment: payment_method, total: itemPrice, item: itemName, code: data.order_code });
                    window.location.href = '/tracking?' + query.toString();
                } else {
                    alert('Gagal membuat pesanan: ' + data.message);
                }
            } catch (err) {
                alert('Terjadi kesalahan jaringan.');
            }
        }
    </script>
</body>
</html>`
