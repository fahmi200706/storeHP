package landing

var DetailHTML = `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Spesifikasi & Detail Produk - NexPhone Store</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script>
        tailwind.config = {
            darkMode: 'class',
            theme: {
                extend: {
                    colors: {
                        brand: { 500: '#10b981', 600: '#059669', 700: '#047857' }
                    }
                }
            }
        }
        if (localStorage.theme === 'dark' || (!('theme' in localStorage) && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
            document.documentElement.classList.add('dark');
        } else {
            document.documentElement.classList.remove('dark');
        }
    </script>
    <style>
        html { scroll-behavior: smooth; }
        .smooth-transition { transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1); }
    </style>
</head>
<body class="bg-white dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-sans antialiased selection:bg-emerald-500 selection:text-white overflow-x-hidden smooth-transition">
    <!-- Navbar (Consistent with Landing & Home) -->
    <header class="sticky top-0 z-50 bg-white/80 dark:bg-slate-900/80 backdrop-blur-xl border-b border-slate-200/80 dark:border-slate-800/80 shadow-sm smooth-transition">
        <div class="w-full px-6 md:px-12 h-20 flex items-center justify-between">
            <a href="/home" class="flex items-center space-x-3 group">
                <div class="w-10 h-10 rounded-2xl bg-gradient-to-tr from-emerald-600 to-teal-500 flex items-center justify-center shadow-md shadow-emerald-500/20 group-hover:scale-105 smooth-transition">
                    <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z"/></svg>
                </div>
                <span class="text-xl font-bold tracking-tight text-slate-900 dark:text-white">NexPhone</span>
            </a>
            <nav class="hidden md:flex items-center space-x-8 text-sm font-medium text-slate-700 dark:text-slate-300">
                <a href="/home" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Beranda</a>
                <a href="/home#katalog" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Katalog HP</a>
                <a href="/home#layanan" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Tukar Tambah & Servis</a>
                <a href="/home#faq" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">FAQ</a>
                <a href="/profil" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Profil Toko</a>
            </nav>
            <div class="flex items-center space-x-3">
                <button onclick="toggleTheme()" class="p-2.5 rounded-full bg-transparent hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 smooth-transition cursor-pointer" title="Ganti Tema">
                    <svg id="sunIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z"/></svg>
                    <svg id="moonIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z"/></svg>
                </button>
                <div class="relative group cursor-pointer">
                    <div class="flex items-center space-x-2 py-1 px-3 rounded-full bg-slate-100 dark:bg-slate-800 shadow-sm">
                        <div class="w-7 h-7 rounded-full bg-emerald-600 flex items-center justify-center font-bold text-white text-xs" id="userAvatar">U</div>
                        <span id="userNameDisplay" class="font-semibold text-slate-700 dark:text-slate-200 text-xs">User</span>
                    </div>
                    <div class="absolute right-0 top-full w-48 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl shadow-2xl py-3 hidden group-hover:block z-50">
                        <a href="#" class="block px-4 py-2 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 text-xs font-semibold">Akun Saya</a>
                        <a href="#" class="block px-4 py-2 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 text-xs font-semibold">Pesanan Saya</a>
                        <a href="/admin" class="block px-4 py-2 hover:bg-slate-100 dark:hover:bg-slate-800 text-emerald-600 dark:text-emerald-400 text-xs font-bold">⚡ Admin Dashboard</a>
                        <hr class="border-slate-100 dark:border-slate-800 my-1">
                        <button onclick="handleLogout()" class="w-full text-left px-4 py-2 hover:bg-red-50 dark:hover:bg-red-500/10 text-red-600 dark:text-red-400 text-xs font-bold">Logout</button>
                    </div>
                </div>
            </div>
        </div>
    </header>

    <!-- Main Content -->
    <main class="py-16 px-6 md:px-12 max-w-6xl mx-auto space-y-10">
        <!-- Back Button -->
        <div>
            <a href="/home" class="inline-flex items-center space-x-2 px-4 py-2 rounded-full border border-slate-200 dark:border-slate-800 text-xs font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-900 smooth-transition">
                <span>← Kembali ke Beranda</span>
            </a>
        </div>

        <!-- Product Hero Card -->
        <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-8 md:p-12 shadow-xl grid grid-cols-1 md:grid-cols-2 gap-10 items-center">
            <div class="bg-slate-100 dark:bg-slate-950 rounded-3xl p-8 flex items-center justify-center h-80 md:h-96 relative border border-slate-200 dark:border-slate-800">
                <span id="productBadge" class="absolute top-6 left-6 bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 text-xs px-4 py-1.5 rounded-full font-extrabold">Garansi Resmi</span>
                <img id="productImg" src="/images/iPhone 18 Pro Max 512GB Glacial.png" alt="Product" class="w-full h-full object-contain drop-shadow-2xl">
            </div>
            <div class="space-y-6">
                <div class="space-y-2">
                    <div class="flex items-center space-x-1 text-amber-400 text-sm">
                        <span>★★★★★</span>
                        <span class="text-slate-400 text-xs font-semibold">(142 Ulasan)</span>
                    </div>
                    <h1 id="productName" class="text-2xl md:text-4xl font-black text-slate-900 dark:text-white">iPhone 18 Pro Max 512GB Glacial</h1>
                    <p id="productPrice" class="text-2xl md:text-3xl font-extrabold text-emerald-600 dark:text-emerald-400">Rp 21.999.000</p>
                </div>

                <p id="productSubtitle" class="text-slate-600 dark:text-slate-300 text-sm leading-relaxed">
                    Smartphone flagship mutakhir dengan performa luar biasa, teknologi kamera profesional beresolusi tinggi, serta baterai tahan lama yang dirancang untuk produktivitas dan hiburan tanpa batas.
                </p>

                <div class="flex flex-col sm:flex-row gap-4 pt-4">
                    <button onclick="buyWhatsApp()" class="flex-1 py-4 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-extrabold text-sm text-center shadow-lg shadow-emerald-600/30 smooth-transition flex items-center justify-center space-x-2 cursor-pointer">
                        <span>Beli / Tanya via WhatsApp</span>
                        <span>→</span>
                    </button>
                    <button onclick="goToCheckout()" class="flex-1 py-4 rounded-full bg-slate-900 dark:bg-slate-800 hover:bg-slate-800 dark:hover:bg-slate-700 text-white font-extrabold text-sm text-center shadow-lg transition cursor-pointer border border-slate-700">
                        <span>Checkout Mandiri</span>
                        <span>→</span>
                    </button>
                </div>
            </div>
        </div>

        <!-- Spesifikasi Lengkap Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
            <!-- Left: Spesifikasi Teknis -->
            <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-8 shadow-sm space-y-6">
                <h3 class="text-lg font-black text-slate-900 dark:text-white pb-4 border-b border-slate-100 dark:border-slate-800">Spesifikasi Teknis</h3>
                <div class="space-y-4 text-xs">
                    <div class="flex justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                        <span class="text-slate-400 font-semibold">Layar</span>
                        <span id="specScreen" class="font-bold text-slate-800 dark:text-slate-200">6.9 inci Super Retina XDR ProMotion 120Hz</span>
                    </div>
                    <div class="flex justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                        <span class="text-slate-400 font-semibold">Chipset</span>
                        <span id="specChip" class="font-bold text-slate-800 dark:text-slate-200">Apple A19 Pro Bionic (3nm)</span>
                    </div>
                    <div class="flex justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                        <span class="text-slate-400 font-semibold">Kamera Utama</span>
                        <span id="specCamera" class="font-bold text-slate-800 dark:text-slate-200">48MP Fusion + 48MP Ultrawide + 12MP Periscope</span>
                    </div>
                    <div class="flex justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                        <span class="text-slate-400 font-semibold">Kamera Depan</span>
                        <span class="font-bold text-slate-800 dark:text-slate-200">24MP TrueDepth Autofocus</span>
                    </div>
                    <div class="flex justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                        <span class="text-slate-400 font-semibold">Baterai & Pengisian</span>
                        <span id="specBattery" class="font-bold text-slate-800 dark:text-slate-200">5000 mAh, Fast Charging 50W, MagSafe 25W</span>
                    </div>
                    <div class="flex justify-between py-2">
                        <span class="text-slate-400 font-semibold">Sistem Operasi</span>
                        <span class="font-bold text-slate-800 dark:text-slate-200">iOS Terbaru dengan AI Assistant</span>
                    </div>
                </div>
            </div>

            <!-- Right: Keunggulan & Layanan -->
            <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl p-8 shadow-sm space-y-6">
                <h3 class="text-lg font-black text-slate-900 dark:text-white pb-4 border-b border-slate-100 dark:border-slate-800">Keunggulan Berbelanja di NexPhone</h3>
                <ul class="space-y-4 text-xs text-slate-600 dark:text-slate-300">
                    <li class="flex items-start space-x-3">
                        <span class="w-6 h-6 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-600 font-extrabold flex items-center justify-center shrink-0">✓</span>
                        <div>
                            <strong class="text-slate-900 dark:text-white block">100% Original & Bergaransi Resmi</strong>
                            <span>Semua unit baru terdaftar di Kementerian Perindustrian (IMEI resmi) dan bergaransi resmi 1 tahun.</span>
                        </div>
                    </li>
                    <li class="flex items-start space-x-3">
                        <span class="w-6 h-6 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-600 font-extrabold flex items-center justify-center shrink-0">✓</span>
                        <div>
                            <strong class="text-slate-900 dark:text-white block">Pengiriman Aman & Cepat</strong>
                            <span>Dilindungi asuransi pengiriman penuh dan packing kayu khusus untuk keamanan barang berharga.</span>
                        </div>
                    </li>
                    <li class="flex items-start space-x-3">
                        <span class="w-6 h-6 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-600 font-extrabold flex items-center justify-center shrink-0">✓</span>
                        <div>
                            <strong class="text-slate-900 dark:text-white block">Layanan Tukar Tambah (Trade-In)</strong>
                            <span>Tukar HP lama Anda dengan harga tinggi langsung melalui admin WhatsApp kami.</span>
                        </div>
                    </li>
                </ul>
            </div>
        </div>
    </main>

    <!-- Footer -->
    <footer class="bg-slate-100 dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-t border-slate-200 dark:border-slate-800 pt-16 pb-12 px-6 md:px-12 smooth-transition mt-20">
        <div class="w-full max-w-7xl mx-auto grid grid-cols-1 md:grid-cols-4 gap-12 mb-12">
            <div class="space-y-4">
                <div class="flex items-center space-x-3">
                    <div class="w-10 h-10 rounded-2xl bg-gradient-to-tr from-emerald-600 to-teal-500 flex items-center justify-center shadow-md">
                        <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z"/></svg>
                    </div>
                    <span class="text-xl font-bold tracking-tight text-slate-900 dark:text-white">NexPhone Store</span>
                </div>
                <p class="text-slate-500 dark:text-slate-400 text-sm">Pusat jual beli HP baru dan second berkualitas tinggi, bergaransi resmi, aman, dan terpercaya di kota Anda.</p>
            </div>
            <div>
                <h4 class="text-slate-900 dark:text-white font-semibold mb-4">Jam Operasional</h4>
                <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Senin - Minggu: 09.00 - 21.00 WIB<br>Buka Setiap Hari (Termasuk Hari Libur)</p>
            </div>
            <div>
                <h4 class="text-slate-900 dark:text-white font-semibold mb-4">Lokasi Toko</h4>
                <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Jl. Gadget Raya No. 88, Blok A<br>Kec. Menteng, Kota Jakarta Pusat<br>DKI Jakarta 10340</p>
            </div>
            <div>
                <h4 class="text-slate-900 dark:text-white font-semibold mb-4">Navigasi Khusus</h4>
                <div class="flex flex-col space-y-2 text-slate-500 dark:text-slate-400">
                    <a href="/admin" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition font-bold text-emerald-600 dark:text-emerald-400">⚡ Admin Dashboard</a>
                    <a href="/login" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Login Member</a>
                    <a href="/register" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Daftar Member</a>
                </div>
            </div>
        </div>
        <div class="w-full max-w-7xl mx-auto pt-8 border-t border-slate-200 dark:border-slate-800 text-center text-sm text-slate-500">
            <p>&copy; 2026 NexPhone Store. Dibangun dengan Go & Tailwind CSS. All rights reserved.</p>
        </div>
    </footer>

    <!-- Floating WhatsApp Button -->
    <a href="https://wa.me/6281234567890?text=Halo%20NexPhone,%20saya%20ingin%20konsultasi%20pembelian%20HP" target="_blank" class="fixed bottom-6 right-6 z-50 w-14 h-14 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white flex items-center justify-center shadow-2xl shadow-emerald-600/40 smooth-transition hover:scale-110">
        <svg class="w-8 h-8 fill-current" viewBox="0 0 24 24"><path d="M.057 24l1.687-6.163c-1.041-1.804-1.588-3.849-1.587-5.946.003-6.556 5.338-11.891 11.893-11.891 3.181.001 6.167 1.24 8.413 3.488 2.245 2.248 3.481 5.236 3.48 8.414-.003 6.557-5.338 11.892-11.893 11.892-1.99-.001-3.951-.5-5.688-1.448l-6.305 1.654zm6.597-3.807c1.676.995 3.276 1.591 5.392 1.592 5.448 0 9.886-4.434 9.889-9.885.002-5.462-4.415-9.89-9.881-9.892-5.452 0-9.887 4.434-9.889 9.884-.001 2.225.651 3.891 1.746 5.634l-.999 3.648 3.742-.981zm11.387-5.464c-.074-.124-.272-.198-.57-.347-.297-.149-1.758-.868-2.031-.967-.272-.099-.47-.149-.669.149-.198.297-.768.967-.941 1.165-.173.198-.347.223-.644.074-.297-.149-1.255-.462-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.297-.347.446-.521.151-.172.2-.296.3-.495.099-.198.05-.372-.025-.521-.075-.124-.669-1.611-.916-2.206-.242-.579-.487-.501-.669-.51l-.57-.01c-.198 0-.52.074-.792.372s-1.04 1.016-1.04 2.479 1.065 2.876 1.213 3.074c.149.198 2.095 3.2 5.076 4.487.709.306 1.263.489 1.694.626.712.226 1.36.194 1.872.118.571-.085 1.758-.719 2.006-1.413.248-.695.248-1.29.173-1.414z"/></svg>
    </a>

    <!-- Script to Parse Query Params -->
    <script>
        const urlParams = new URLSearchParams(window.location.search);
        const name = urlParams.get('name') || 'iPhone 18 Pro Max 512GB Glacial';
        const price = urlParams.get('price') || '21999000';
        const img = urlParams.get('img') || '/images/iPhone 18 Pro Max 512GB Glacial.png';
        const desc = urlParams.get('desc') || 'Smartphone flagship mutakhir dengan performa luar biasa.';

        document.getElementById('productName').innerText = name;
        document.getElementById('productPrice').innerText = 'Rp ' + Number(price).toLocaleString('id-ID');
        document.getElementById('productImg').src = img;
        document.getElementById('productSubtitle').innerText = desc;

        function buyWhatsApp() {
            const text = 'Halo Admin NexPhone Store,%0A%0ASaya ingin memesan/bertanya mengenai:%0A- Produk: ' + name + '%0A- Harga: Rp ' + Number(price).toLocaleString('id-ID') + '%0A%0AMohon informasi ketersediaan dan proses pembayarannya, terima kasih!';
            window.open('https://wa.me/6281234567890?text=' + text, '_blank');
        }

        function goToCheckout() {
            const query = new URLSearchParams({ name, price, img });
            window.location.href = '/checkout?' + query.toString();
        }

        function handleLogout() {
            localStorage.removeItem('nexus_token');
            localStorage.removeItem('nexus_user');
            window.location.href = '/login';
        }

        window.addEventListener('DOMContentLoaded', () => {
            updateThemeUI();
        });

        function updateThemeUI() {
            const isDark = document.documentElement.classList.contains('dark');
            const sun = document.getElementById('sunIcon');
            const moon = document.getElementById('moonIcon');
            if (isDark) {
                if (sun) sun.classList.remove('hidden');
                if (moon) moon.classList.add('hidden');
            } else {
                if (sun) sun.classList.add('hidden');
                if (moon) moon.classList.remove('hidden');
            }
        }

        function toggleTheme() {
            if (document.documentElement.classList.contains('dark')) {
                document.documentElement.classList.remove('dark');
                localStorage.theme = 'light';
            } else {
                document.documentElement.classList.add('dark');
                localStorage.theme = 'dark';
            }
            updateThemeUI();
        }
    </script>
</body>
</html>
`
