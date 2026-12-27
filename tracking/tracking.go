package tracking

var TrackingHTML = `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Live Tracking Pesanan - NexPhone Store</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <!-- Leaflet CSS & JS for OpenStreetMap -->
    <link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css" />
    <script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
    <script>
        tailwind.config = { darkMode: 'class' };
        if (localStorage.theme === 'dark' || (!('theme' in localStorage) && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
            document.documentElement.classList.add('dark');
        } else {
            document.documentElement.classList.remove('dark');
        }
    </script>
    <style>
        #map { height: 350px; width: 100%; border-radius: 1.5rem; }
    </style>
</head>
<body class="bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-sans antialiased min-h-screen py-12 px-6">
    <div class="max-w-4xl mx-auto space-y-8">
        <div class="flex items-center justify-between pb-6 border-b border-slate-200 dark:border-slate-800">
            <div>
                <h1 class="text-2xl font-black">Live Tracking Pengiriman 📦</h1>
                <p class="text-xs text-slate-500">Resi: <span id="resiCode" class="font-bold text-emerald-600">INV-2026-88992</span></p>
            </div>
            <a href="/home" class="px-4 py-2 rounded-full border border-slate-200 dark:border-slate-800 text-xs font-bold hover:bg-slate-100 dark:hover:bg-slate-900">← Kembali ke Beranda</a>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
            <!-- Peta Leaflet Live Tracking -->
            <div class="md:col-span-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-6 shadow-xl space-y-4">
                <div class="flex justify-between items-center">
                    <h3 class="font-extrabold text-sm text-slate-900 dark:text-white">Peta Perjalanan Kurir Real-Time</h3>
                    <span class="px-3 py-1 rounded-full bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 text-[10px] font-bold animate-pulse">● Kurir Bergerak</span>
                </div>
                <div id="map"></div>
                <div class="text-xs text-slate-500 flex justify-between">
                    <span>📍 Asal: Store NexPhone Jakarta Pusat</span>
                    <span>🏁 Tujuan: Alamat Anda</span>
                </div>
            </div>

            <!-- Detail Status Pesanan -->
            <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-6 shadow-xl space-y-6">
                <h3 class="font-extrabold text-sm uppercase">Status Pengiriman</h3>
                <div class="space-y-4 text-xs">
                    <div class="flex items-start space-x-3">
                        <div class="w-6 h-6 rounded-full bg-emerald-600 text-white font-bold flex items-center justify-center shrink-0">✓</div>
                        <div>
                            <strong class="block text-slate-900 dark:text-white">Pesanan Dibuat</strong>
                            <span class="text-slate-400 text-[10px]">Pembayaran terverifikasi</span>
                        </div>
                    </div>
                    <div class="flex items-start space-x-3">
                        <div class="w-6 h-6 rounded-full bg-emerald-600 text-white font-bold flex items-center justify-center shrink-0">✓</div>
                        <div>
                            <strong class="block text-slate-900 dark:text-white">Kurir Menjemput Paket</strong>
                            <span class="text-slate-400 text-[10px]">Paket aman & di-packing kayu</span>
                        </div>
                    </div>
                    <div class="flex items-start space-x-3">
                        <div class="w-6 h-6 rounded-full bg-amber-500 text-white font-bold flex items-center justify-center shrink-0 animate-spin">↻</div>
                        <div>
                            <strong class="block text-amber-500">Dalam Perjalanan</strong>
                            <span class="text-slate-400 text-[10px]">Kurir sedang menuju lokasi Anda</span>
                        </div>
                    </div>
                    <div class="flex items-start space-x-3 opacity-50">
                        <div class="w-6 h-6 rounded-full bg-slate-300 dark:bg-slate-800 text-slate-600 font-bold flex items-center justify-center shrink-0">4</div>
                        <div>
                            <strong class="block text-slate-900 dark:text-white">Paket Diterima</strong>
                            <span class="text-slate-400 text-[10px]">Menunggu konfirmasi penerima</span>
                        </div>
                    </div>
                </div>

                <div class="border-t border-slate-100 dark:border-slate-800 pt-4 space-y-2 text-xs">
                    <p class="font-bold">Penerima: <span id="penerimaNama" class="font-normal text-slate-500">Fahmi</span></p>
                    <p class="font-bold">Alamat: <span id="penerimaAlamat" class="font-normal text-slate-500">Jakarta Pusat</span></p>
                </div>
            </div>
        </div>
    </div>

    <script>
        const params = new URLSearchParams(window.location.search);
        if(params.get('name')) {
            document.getElementById('penerimaNama').innerText = params.get('name');
            document.getElementById('penerimaAlamat').innerText = params.get('address');
        }
        document.getElementById('resiCode').innerText = 'INV-2026-' + Math.floor(10000 + Math.random() * 90000);

        // Inisialisasi Peta Leaflet (OpenStreetMap) di Jakarta Pusat
        const map = L.map('map').setView([-6.1751, 106.8650], 13);

        L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
            maxZoom: 19,
            attribution: '© OpenStreetMap'
        }).addTo(map);

        // Marker Toko (Asal)
        const storeMarker = L.marker([-6.1751, 106.8650]).addTo(map)
            .bindPopup('<b>Store NexPhone Pusat</b><br>Titik Keberangkatan Kurir').openPopup();

        // Marker Kurir Bergerak (Simulasi)
        let courierLat = -6.1751;
        let courierLng = -6.8650 + 0.1;
        const courierMarker = L.marker([-6.1800, 106.8200]).addTo(map)
            .bindPopup('<b>Kurir Ekspedisi Express</b><br>Menuju lokasi Anda');
    </script>
</body>
</html>`
