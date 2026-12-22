package home

var HomeHTML = `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>NexPhone Store - Beranda Utama</title>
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
    <!-- Navbar -->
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
                <a href="#katalog" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Katalog HP</a>
                <a href="#layanan" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Tukar Tambah & Servis</a>
                <a href="#faq" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">FAQ</a>
                <a href="/profil" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Profil Toko</a>
            </nav>
            <div class="flex items-center space-x-3">
                <button onclick="toggleTheme()" class="p-2.5 rounded-full bg-transparent hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 smooth-transition cursor-pointer" title="Ganti Tema">
                    <svg id="sunIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z"/></svg>
                    <svg id="moonIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z"/></svg>
                </button>
                <button onclick="toggleCart()" class="relative p-3 rounded-2xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 smooth-transition shadow-sm">
                    <svg class="w-6 h-6" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H19m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z"/></svg>
                    <span id="cartBadge" class="absolute -top-1 -right-1 bg-emerald-600 text-white w-5 h-5 rounded-full font-bold text-xs flex items-center justify-center shadow">0</span>
                </button>
                <!-- User Profile Dropdown -->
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

    <!-- Hero Section -->
    <section class="pt-20 pb-28 px-6 md:px-12 w-full bg-gradient-to-b from-emerald-50/50 via-white to-white dark:from-slate-900 dark:via-slate-950 dark:to-slate-950 transition-colors duration-300 overflow-hidden">
        <div class="w-full max-w-7xl mx-auto grid grid-cols-1 md:grid-cols-2 gap-12 items-center">
            <div class="space-y-6">
                <span class="px-4 py-1.5 rounded-full bg-emerald-100 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 text-xs font-bold uppercase tracking-wider inline-block">Pusat Gadget & Smartphone Terbaik</span>
                <h1 class="text-4xl md:text-6xl font-extrabold tracking-tight text-slate-900 dark:text-white leading-tight">
                    Smartphone & Gadget <span class="text-emerald-600 dark:text-emerald-400">Terpercaya</span> Untuk Gaya Hidup Anda.
                </h1>
                <p class="text-slate-600 dark:text-slate-400 text-base md:text-lg leading-relaxed">
                    Temukan koleksi HP baru bergaransi resmi dan second mulus lulus uji quality control 30+ titik dengan harga terbaik.
                </p>
                <div class="flex flex-wrap items-center gap-4 pt-4">
                    <a href="#katalog" class="px-8 py-4 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm transition shadow-xl shadow-emerald-600/25">BELANJA SEKARANG</a>
                    <a href="#kategori" class="px-8 py-4 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-200 font-bold text-sm transition border border-slate-200 dark:border-slate-700">LIHAT KATEGORI</a>
                </div>
                <div class="grid grid-cols-3 pt-6 border-t border-slate-200 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400 font-semibold">
                    <div>✓ Garansi Resmi iBox/SEIN</div>
                    <div>✓ IMEI Aman Permanen</div>
                    <div>✓ Tukar Tambah Mudah</div>
                </div>
            </div>
            <div class="relative flex items-center justify-center">
                <div class="w-full max-w-2xl aspect-[4/3] flex items-center justify-center relative transform md:scale-125 md:translate-x-6">
                    <img src="/images/Samsung Galaxy Z Fold 8.png" alt="Samsung Galaxy Z Fold 8" class="w-full h-full object-contain drop-shadow-2xl hover:scale-105 smooth-transition">
                </div>
            </div>
        </div>
    </section>

    <!-- Browse by Brand -->
    <section id="kategori" class="py-16 px-6 md:px-12 w-full bg-white dark:bg-slate-950 transition-colors duration-300">
        <div class="text-center max-w-2xl mx-auto mb-12">
            <h2 class="text-3xl font-extrabold text-slate-900 dark:text-white mb-2">Browse by Brand</h2>
            <p class="text-slate-500 dark:text-slate-400 text-sm">Pilih merek smartphone favorit Anda</p>
        </div>
        <div class="w-full max-w-7xl mx-auto flex flex-wrap items-center justify-center gap-8 md:gap-16">
            <a href="#katalog" onclick="filterBrandDirect('apple')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Logo Apple.jpg" alt="Apple" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
            <a href="#katalog" onclick="filterBrandDirect('samsung')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Samsung Logo.jpg" alt="Samsung" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
            <a href="#katalog" onclick="filterBrandDirect('xiaomi')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Logo XIAOMI.jpg" alt="Xiaomi" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
            <a href="#katalog" onclick="filterBrandDirect('oppo')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Logo oppo.jpg" alt="OPPO" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
            <a href="#katalog" onclick="filterBrandDirect('vivo')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Logo Vivo.jpg" alt="Vivo" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
            <a href="#katalog" onclick="filterBrandDirect('huawei')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Logo Huawei.jpg" alt="Huawei" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
            <a href="#katalog" onclick="filterBrandDirect('aksesoris')" class="group p-4 flex items-center justify-center hover:scale-125 smooth-transition">
                <img src="/images/Logo Tecno.jpg" alt="Tecno" class="w-20 h-20 md:w-24 md:h-24 object-contain drop-shadow-lg opacity-80 group-hover:opacity-100 group-hover:scale-110 smooth-transition">
            </a>
        </div>
    </section>

    <!-- Katalog & Pencarian -->
    <section id="katalog" class="py-16 px-6 md:px-12 w-full bg-slate-50 dark:bg-slate-900 transition-colors duration-300">
        <div class="flex justify-between items-end max-w-7xl mx-auto mb-10">
            <div>
                <h2 class="text-3xl font-extrabold text-slate-900 dark:text-white mb-2">Featured Products</h2>
                <p class="text-slate-500 dark:text-slate-400 text-sm">Handpicked bestsellers just for you</p>
            </div>
        </div>

        <!-- Search & Filter Bar -->
        <div class="w-full max-w-7xl mx-auto mb-12 space-y-6">
            <div class="relative">
                <svg class="w-5 h-5 text-slate-400 absolute left-6 top-4" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/></svg>
                <input type="text" id="searchInput" placeholder="Cari tipe HP (contoh: iPhone 18, S26, Huawei...)" class="w-full bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-full px-6 py-4 pl-14 text-sm text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:border-emerald-600 smooth-transition shadow-sm">
            </div>
            <div class="flex flex-wrap items-center justify-between gap-4">
                <div class="flex flex-wrap gap-2" id="brandFilters">
                    <button data-brand="all" class="filter-brand px-5 py-2.5 rounded-full bg-emerald-600 text-white font-semibold text-xs smooth-transition shadow-sm">Semua Merek</button>
                    <button data-brand="apple" class="filter-brand px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Apple</button>
                    <button data-brand="samsung" class="filter-brand px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Samsung</button>
                    <button data-brand="xiaomi" class="filter-brand px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Xiaomi</button>
                    <button data-brand="oppo" class="filter-brand px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">OPPO</button>
                    <button data-brand="vivo" class="filter-brand px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Vivo</button>
                    <button data-brand="huawei" class="filter-brand px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Huawei</button>
                </div>
                <div class="flex gap-2" id="conditionFilters">
                    <button data-condition="all" class="filter-cond px-5 py-2.5 rounded-full bg-emerald-600 text-white font-semibold text-xs smooth-transition shadow-sm">Semua</button>
                    <button data-condition="baru" class="filter-cond px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Baru (BNIB)</button>
                    <button data-condition="second" class="filter-cond px-5 py-2.5 rounded-full bg-white dark:bg-slate-950 hover:bg-slate-100 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-xs smooth-transition">Second Mulus</button>
                </div>
            </div>
        </div>

        <!-- Product Grid (Real Images) -->
        <div class="w-full max-w-7xl mx-auto grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6" id="productGrid">
            <!-- Product 1 -->
            <div class="product-card bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-3xl overflow-hidden group flex flex-col justify-between hover:shadow-xl transition duration-300 shadow-sm" data-brand="apple" data-condition="baru" data-name="iphone 18 pro max">
                <div>
                    <div class="h-60 bg-slate-100 dark:bg-slate-900 relative flex items-center justify-center p-6 overflow-hidden cursor-pointer" onclick="goToDetail('iPhone 18 Pro Max 512GB Glacial', 21999000, '/images/iPhone 18 Pro Max 512GB Glacial.png', 'Layar 6.9 inci Super Retina XDR ProMotion 120Hz, Chipset Apple A19 Pro Bionic, Kamera Utama 48MP Fusion dengan 10x Optical Zoom, Baterai tahan 32 jam pemutaran video, Mendukung Wi-Fi 7 & Fast Charging 50W.')">
                        <span class="absolute top-4 left-4 z-10 bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 text-[10px] px-3 py-1 rounded-full font-bold">Baru (BNIB)</span>
                        <img src="/images/iPhone 18 Pro Max 512GB Glacial.png" alt="iPhone 18 Pro Max" class="w-full h-full object-contain group-hover:scale-105 transition duration-500">
                    </div>
                    <div class="p-6 space-y-2">
                        <h3 class="font-extrabold text-slate-900 dark:text-white text-sm line-clamp-1">iPhone 18 Pro Max 512GB Glacial</h3>
                        <div class="flex items-center text-amber-400 text-xs space-x-1">
                            <span>★★★★★</span>
                            <span class="text-slate-400 text-[11px]">(142)</span>
                        </div>
                        <p class="text-lg font-extrabold text-emerald-600 dark:text-emerald-400">Rp 21.999.000</p>
                    </div>
                </div>
                <div class="p-6 pt-0 space-y-3">
                    <button onclick="goToDetail('iPhone 18 Pro Max 512GB Glacial', 21999000, '/images/iPhone 18 Pro Max 512GB Glacial.png', 'Layar 6.9 inci Super Retina XDR ProMotion 120Hz, Chipset Apple A19 Pro Bionic, Kamera Utama 48MP Fusion dengan 10x Optical Zoom, Baterai tahan 32 jam pemutaran video, Mendukung Wi-Fi 7 & Fast Charging 50W.')" class="w-full py-3 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
                        <span>Lihat detail</span>
                        <span>→</span>
                    </button>
                    <div class="grid grid-cols-2 gap-2">
                        <button onclick="addToCart('iPhone 18 Pro Max 512GB Glacial', 21999000)" class="py-2.5 rounded-full bg-slate-100 dark:bg-slate-900 hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-800 dark:text-slate-200 text-[11px] font-bold smooth-transition">+ Keranjang</button>
                        <button onclick="openOrderModal('iPhone 18 Pro Max 512GB Glacial', 21999000, '/images/iPhone 18 Pro Max 512GB Glacial.png')" class="py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold text-center transition shadow-sm">Beli WA</button>
                    </div>
                </div>
            </div>

            <!-- Product 2 -->
            <div class="product-card bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-3xl overflow-hidden group flex flex-col justify-between hover:shadow-xl transition duration-300 shadow-sm" data-brand="samsung" data-condition="baru" data-name="samsung galaxy s26 ultra">
                <div>
                    <div class="h-60 bg-slate-100 dark:bg-slate-900 relative flex items-center justify-center p-6 overflow-hidden cursor-pointer" onclick="goToDetail('Samsung Galaxy S26 Ultra 512GB', 18999000, '/images/Samsung Galaxy S26 Ultra, 512GB.png', 'Layar 6.8 inci Dynamic AMOLED 2X QHD+, S-Pen built-in dengan latensi ultra rendah, Snapdragon 8 Gen 5 for Galaxy, Kamera 200MP Quad Telephoto, Baterai 5500 mAh.')">
                        <span class="absolute top-4 left-4 z-10 bg-blue-500/20 text-blue-600 dark:text-blue-400 text-[10px] px-3 py-1 rounded-full font-bold">Garansi Resmi</span>
                        <img src="/images/Samsung Galaxy S26 Ultra, 512GB.png" alt="Samsung Galaxy S26 Ultra" class="w-full h-full object-contain group-hover:scale-105 transition duration-500">
                    </div>
                    <div class="p-6 space-y-2">
                        <h3 class="font-extrabold text-slate-900 dark:text-white text-sm line-clamp-1">Samsung Galaxy S26 Ultra 512GB</h3>
                        <div class="flex items-center text-amber-400 text-xs space-x-1">
                            <span>★★★★★</span>
                            <span class="text-slate-400 text-[11px]">(98)</span>
                        </div>
                        <p class="text-lg font-extrabold text-emerald-600 dark:text-emerald-400">Rp 18.999.000</p>
                    </div>
                </div>
                <div class="p-6 pt-0 space-y-3">
                    <button onclick="goToDetail('Samsung Galaxy S26 Ultra 512GB', 18999000, '/images/Samsung Galaxy S26 Ultra, 512GB.png', 'Layar 6.8 inci Dynamic AMOLED 2X QHD+, S-Pen built-in dengan latensi ultra rendah, Snapdragon 8 Gen 5 for Galaxy, Kamera 200MP Quad Telephoto, Baterai 5500 mAh.')" class="w-full py-3 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
                        <span>Lihat detail</span>
                        <span>→</span>
                    </button>
                    <div class="grid grid-cols-2 gap-2">
                        <button onclick="addToCart('Samsung Galaxy S26 Ultra 512GB', 18999000)" class="py-2.5 rounded-full bg-slate-100 dark:bg-slate-900 hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-800 dark:text-slate-200 text-[11px] font-bold smooth-transition">+ Keranjang</button>
                        <button onclick="openOrderModal('Samsung Galaxy S26 Ultra 512GB', 18999000, '/images/Samsung Galaxy S26 Ultra, 512GB.png')" class="py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold text-center transition shadow-sm">Beli WA</button>
                    </div>
                </div>
            </div>

            <!-- Product 3 -->
            <div class="product-card bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-3xl overflow-hidden group flex flex-col justify-between hover:shadow-xl transition duration-300 shadow-sm" data-brand="xiaomi" data-condition="baru" data-name="xiaomi 18 pro">
                <div>
                    <div class="h-60 bg-slate-100 dark:bg-slate-900 relative flex items-center justify-center p-6 overflow-hidden cursor-pointer" onclick="goToDetail('Xiaomi 18 Pro Velvet Red', 11999000, '/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png', 'Layar OLED 6.78 inci 144Hz Dolby Vision, Kolaborasi Leica Optical Master Lens, Snapdragon 8 Gen 5, RAM 12GB LPDDR5X, Fast Charging 120W HyperCharge.')">
                        <span class="absolute top-4 left-4 z-10 bg-amber-500/20 text-amber-600 dark:text-amber-400 text-[10px] px-3 py-1 rounded-full font-bold">Velvet Red</span>
                        <img src="/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png" alt="Xiaomi 18 Pro" class="w-full h-full object-contain group-hover:scale-105 transition duration-500">
                    </div>
                    <div class="p-6 space-y-2">
                        <h3 class="font-extrabold text-slate-900 dark:text-white text-sm line-clamp-1">Xiaomi 18 Pro 5G 512GB Velvet Red</h3>
                        <div class="flex items-center text-amber-400 text-xs space-x-1">
                            <span>★★★★★</span>
                            <span class="text-slate-400 text-[11px]">(84)</span>
                        </div>
                        <p class="text-lg font-extrabold text-emerald-600 dark:text-emerald-400">Rp 11.999.000</p>
                    </div>
                </div>
                <div class="p-6 pt-0 space-y-3">
                    <button onclick="goToDetail('Xiaomi 18 Pro Velvet Red', 11999000, '/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png', 'Layar OLED 6.78 inci 144Hz Dolby Vision, Kolaborasi Leica Optical Master Lens, Snapdragon 8 Gen 5, RAM 12GB LPDDR5X, Fast Charging 120W HyperCharge.')" class="w-full py-3 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
                        <span>Lihat detail</span>
                        <span>→</span>
                    </button>
                    <div class="grid grid-cols-2 gap-2">
                        <button onclick="addToCart('Xiaomi 18 Pro Velvet Red', 11999000)" class="py-2.5 rounded-full bg-slate-100 dark:bg-slate-900 hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-800 dark:text-slate-200 text-[11px] font-bold smooth-transition">+ Keranjang</button>
                        <button onclick="openOrderModal('Xiaomi 18 Pro Velvet Red', 11999000, '/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png')" class="py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold text-center transition shadow-sm">Beli WA</button>
                    </div>
                </div>
            </div>

            <!-- Product 4 -->
            <div class="product-card bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-3xl overflow-hidden group flex flex-col justify-between hover:shadow-xl transition duration-300 shadow-sm" data-brand="oppo" data-condition="baru" data-name="oppo find x10">
                <div>
                    <div class="h-60 bg-slate-100 dark:bg-slate-900 relative flex items-center justify-center p-6 overflow-hidden cursor-pointer" onclick="goToDetail('Oppo Find X10 12GB/256GB', 12499000, '/images/Oppo Find X10 12GB 256GB.png', 'Kamera Hasselblad HyperTone Image Engine, Layar AMOLED Curved 120Hz LTPO, MediaTek Dimensity 9500, Baterai 5000 mAh dengan 80W SuperVOOC.')">
                        <span class="absolute top-4 left-4 z-10 bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 text-[10px] px-3 py-1 rounded-full font-bold">Hasselblad</span>
                        <img src="/images/Oppo Find X10 12GB 256GB.png" alt="Oppo Find X10" class="w-full h-full object-contain group-hover:scale-105 transition duration-500">
                    </div>
                    <div class="p-6 space-y-2">
                        <h3 class="font-extrabold text-slate-900 dark:text-white text-sm line-clamp-1">Oppo Find X10 12GB/256GB</h3>
                        <div class="flex items-center text-amber-400 text-xs space-x-1">
                            <span>★★★★★</span>
                            <span class="text-slate-400 text-[11px]">(72)</span>
                        </div>
                        <p class="text-lg font-extrabold text-emerald-600 dark:text-emerald-400">Rp 12.499.000</p>
                    </div>
                </div>
                <div class="p-6 pt-0 space-y-3">
                    <button onclick="goToDetail('Oppo Find X10 12GB/256GB', 12499000, '/images/Oppo Find X10 12GB 256GB.png', 'Kamera Hasselblad HyperTone Image Engine, Layar AMOLED Curved 120Hz LTPO, MediaTek Dimensity 9500, Baterai 5000 mAh dengan 80W SuperVOOC.')" class="w-full py-3 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
                        <span>Lihat detail</span>
                        <span>→</span>
                    </button>
                    <div class="grid grid-cols-2 gap-2">
                        <button onclick="addToCart('Oppo Find X10 12GB/256GB', 12499000)" class="py-2.5 rounded-full bg-slate-100 dark:bg-slate-900 hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-800 dark:text-slate-200 text-[11px] font-bold smooth-transition">+ Keranjang</button>
                        <button onclick="openOrderModal('Oppo Find X10 12GB/256GB', 12499000, '/images/Oppo Find X10 12GB 256GB.png')" class="py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold text-center transition shadow-sm">Beli WA</button>
                    </div>
                </div>
            </div>
        </div>
    </section>

    <!-- Keunggulan & Newsletter -->
    <section class="py-20 bg-white dark:bg-slate-950 border-t border-slate-200 dark:border-slate-800 px-6 md:px-12 w-full transition-colors duration-300">
        <div class="w-full max-w-7xl mx-auto space-y-20">
            <div class="grid grid-cols-1 md:grid-cols-4 gap-8">
                <div class="flex items-center space-x-4 p-6 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
                    <div class="w-12 h-12 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl">✓</div>
                    <div>
                        <h4 class="font-bold text-slate-900 dark:text-white text-sm">High Quality</h4>
                        <p class="text-slate-500 dark:text-slate-400 text-xs">Original & tested devices</p>
                    </div>
                </div>
                <div class="flex items-center space-x-4 p-6 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
                    <div class="w-12 h-12 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl">⚡</div>
                    <div>
                        <h4 class="font-bold text-slate-900 dark:text-white text-sm">Instant Access</h4>
                        <p class="text-slate-500 dark:text-slate-400 text-xs">Fast transaction & COD</p>
                    </div>
                </div>
                <div class="flex items-center space-x-4 p-6 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
                    <div class="w-12 h-12 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl">🛡️</div>
                    <div>
                        <h4 class="font-bold text-slate-900 dark:text-white text-sm">Secure Checkout</h4>
                        <p class="text-slate-500 dark:text-slate-400 text-xs">Safe & encrypted payment</p>
                    </div>
                </div>
                <div class="flex items-center space-x-4 p-6 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
                    <div class="w-12 h-12 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl">💬</div>
                    <div>
                        <h4 class="font-bold text-slate-900 dark:text-white text-sm">Great Support</h4>
                        <p class="text-slate-500 dark:text-slate-400 text-xs">Ready to help anytime</p>
                    </div>
                </div>
            </div>

            <!-- Newsletter Subscription Banner -->
            <div class="w-full max-w-7xl mx-auto rounded-3xl bg-gradient-to-r from-emerald-600 to-teal-600 p-8 md:p-12 text-white flex flex-col md:flex-row items-center justify-between gap-8 shadow-2xl">
                <div class="space-y-2 text-center md:text-left">
                    <h3 class="text-2xl md:text-3xl font-extrabold">Get Exclusive Deals & Freebies</h3>
                    <p class="text-emerald-100 text-sm">Join our newsletter and get 10% OFF your first order!</p>
                </div>
                <form onsubmit="event.preventDefault(); alert('Terima kasih telah berlangganan newsletter!');" class="flex w-full md:w-auto gap-2">
                    <input type="email" required placeholder="Masukkan email Anda..." class="px-6 py-4 rounded-full bg-white/10 border border-white/30 text-white placeholder-emerald-100 text-sm focus:outline-none focus:bg-white/20 w-full md:w-80">
                    <button type="submit" class="px-8 py-4 rounded-full bg-slate-900 hover:bg-slate-800 text-white font-bold text-sm transition shadow-lg whitespace-nowrap">SUBSCRIBE</button>
                </form>
            </div>
        </div>
    </section>

    <!-- Layanan Tambahan -->
    <section id="layanan" class="py-20 px-6 md:px-12 w-full bg-slate-50 dark:bg-slate-900 transition-colors duration-300">
        <div class="w-full max-w-7xl mx-auto grid grid-cols-1 md:grid-cols-2 gap-12">
            <div class="p-10 rounded-3xl bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-6 flex flex-col justify-between shadow-sm">
                <div class="space-y-4">
                    <span class="text-xs font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">Layanan Utama</span>
                    <h3 class="text-3xl font-extrabold text-slate-900 dark:text-white">Tukar Tambah HP Lama</h3>
                    <p class="text-slate-600 dark:text-slate-400 leading-relaxed">Punya HP lama ingin upgrade ke seri terbaru? Bawa ke toko kami atau konsultasikan spesifikasinya via WhatsApp. Kami hargai dengan penawaran terbaik.</p>
                </div>
                <a href="https://wa.me/6281234567890?text=Halo%20NexPhone,%20saya%20ingin%20tanya%20tukar%20tambah" target="_blank" class="inline-flex items-center justify-center px-8 py-3.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm transition shadow-md">
                    <span>Konsultasi Tukar Tambah</span>
                </a>
            </div>
            <div class="p-10 rounded-3xl bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 space-y-6 flex flex-col justify-between shadow-sm">
                <div class="space-y-4">
                    <span class="text-xs font-bold text-emerald-600 dark:text-emerald-400 uppercase tracking-wider">Service Center</span>
                    <h3 class="text-3xl font-extrabold text-slate-900 dark:text-white">Servis Cepat & Bergaransi</h3>
                    <p class="text-slate-600 dark:text-slate-400 leading-relaxed">Mengalami kendala baterai drop, layar retak, atau masalah software? Teknisi profesional kami siap memperbaiki dengan suku cadang berkualitas.</p>
                </div>
                <a href="https://wa.me/6281234567890?text=Halo%20NexPhone,%20saya%20ingin%20servis%20HP" target="_blank" class="inline-flex items-center justify-center px-8 py-3.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm transition shadow-md">
                    <span>Booking Servis WA</span>
                </a>
            </div>
        </div>
    </section>

    <!-- Testimoni & FAQ -->
    <section class="py-20 bg-slate-50 dark:bg-slate-900 border-t border-slate-200 dark:border-slate-800 px-6 md:px-12 w-full transition-colors duration-300">
        <div class="w-full max-w-7xl mx-auto">
            <div class="text-center max-w-2xl mx-auto mb-16">
                <h2 class="text-3xl font-extrabold text-slate-900 dark:text-white mb-3">Ulasan Pelanggan Setia</h2>
                <p class="text-slate-600 dark:text-slate-400 text-sm">Kepuasan pembeli adalah prioritas utama kami.</p>
            </div>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-8 mb-24">
                <div class="p-8 rounded-3xl bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 shadow-sm space-y-4">
                    <div class="flex text-amber-500 space-x-1">★★★★★</div>
                    <p class="text-slate-700 dark:text-slate-300 text-sm leading-relaxed">"Beli iPhone 13 second di sini kondisinya mulus banget seperti baru, baterai health masih 91%, penjualnya ramah!"</p>
                    <div class="pt-4 border-t border-slate-100 dark:border-slate-800 flex justify-between items-center text-xs text-slate-500">
                        <span class="font-bold text-slate-900 dark:text-white">Rizky Pratama</span>
                        <span>iPhone 13</span>
                    </div>
                </div>
                <div class="p-8 rounded-3xl bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 shadow-sm space-y-4">
                    <div class="flex text-amber-500 space-x-1">★★★★★</div>
                    <p class="text-slate-700 dark:text-slate-300 text-sm leading-relaxed">"Proses tukar tambah sangat cepat. HP lama dihargai tinggi dan langsung dapat unit baru resmi SEIN."</p>
                    <div class="pt-4 border-t border-slate-100 dark:border-slate-800 flex justify-between items-center text-xs text-slate-500">
                        <span class="font-bold text-slate-900 dark:text-white">Siti Rahmawati</span>
                        <span>Tukar Tambah Samsung</span>
                    </div>
                </div>
                <div class="p-8 rounded-3xl bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 shadow-sm space-y-4">
                    <div class="flex text-amber-500 space-x-1">★★★★★</div>
                    <p class="text-slate-700 dark:text-slate-300 text-sm leading-relaxed">"Pelayanan luar biasa, unit diantar langsung ke rumah (COD) area Jakarta dan dibantu transfer data."</p>
                    <div class="pt-4 border-t border-slate-100 dark:border-slate-800 flex justify-between items-center text-xs text-slate-500">
                        <span class="font-bold text-slate-900 dark:text-white">Dimas Anggara</span>
                        <span>Xiaomi 13T</span>
                    </div>
                </div>
            </div>

            <!-- FAQ Section -->
            <div id="faq" class="max-w-4xl mx-auto">
                <div class="text-center mb-12">
                    <h2 class="text-3xl font-extrabold text-slate-900 dark:text-white mb-3">Pertanyaan Umum (FAQ)</h2>
                    <p class="text-slate-600 dark:text-slate-400 text-sm">Jawaban atas pertanyaan seputar pembelian dan garansi.</p>
                </div>
                <div class="space-y-4">
                    <div class="border border-slate-200 dark:border-slate-800 rounded-3xl bg-white dark:bg-slate-950 overflow-hidden shadow-sm">
                        <button class="faq-toggle w-full p-6 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center hover:text-emerald-600 dark:hover:text-emerald-400 transition">
                            <span>Q1: Apakah sinyal dan IMEI unit second aman permanen?</span>
                            <svg class="faq-icon w-5 h-5 transform transition duration-300 text-slate-500" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                        </button>
                        <div class="faq-content hidden p-6 pt-0 text-slate-600 dark:text-slate-400 text-sm leading-relaxed border-t border-slate-100 dark:border-slate-800">
                            Ya, 100% aman permanen. Seluruh unit terdaftar resmi di Kemenperin dan bebas blokir.
                        </div>
                    </div>
                    <div class="border border-slate-200 dark:border-slate-800 rounded-3xl bg-white dark:bg-slate-950 overflow-hidden shadow-sm">
                        <button class="faq-toggle w-full p-6 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center hover:text-emerald-600 dark:hover:text-emerald-400 transition">
                            <span>Q2: Apakah bisa COD atau kirim ke luar kota?</span>
                            <svg class="faq-icon w-5 h-5 transform transition duration-300 text-slate-500" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                        </button>
                        <div class="faq-content hidden p-6 pt-0 text-slate-600 dark:text-slate-400 text-sm leading-relaxed border-t border-slate-100 dark:border-slate-800">
                            Bisa! Kami melayani COD khusus area Jabodetabek dan pengiriman ke seluruh Indonesia dengan asuransi penuh.
                        </div>
                    </div>
                    <div class="border border-slate-200 dark:border-slate-800 rounded-3xl bg-white dark:bg-slate-950 overflow-hidden shadow-sm">
                        <button class="faq-toggle w-full p-6 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center hover:text-emerald-600 dark:hover:text-emerald-400 transition">
                            <span>Q3: Bagaimana syarat dan ketentuan klaim garansi toko?</span>
                            <svg class="faq-icon w-5 h-5 transform transition duration-300 text-slate-500" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                        </button>
                        <div class="faq-content hidden p-6 pt-0 text-slate-600 dark:text-slate-400 text-sm leading-relaxed border-t border-slate-100 dark:border-slate-800">
                            Garansi toko berlaku 30 hari dengan syarat segel utuh dan tidak ada kerusakan akibat human error.
                        </div>
                    </div>
                    <div class="border border-slate-200 dark:border-slate-800 rounded-3xl bg-white dark:bg-slate-950 overflow-hidden shadow-sm">
                        <button class="faq-toggle w-full p-6 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center hover:text-emerald-600 dark:hover:text-emerald-400 transition">
                            <span>Q4: Bagaimana cara mengajukan tukar tambah?</span>
                            <svg class="faq-icon w-5 h-5 transform transition duration-300 text-slate-500" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                        </button>
                        <div class="faq-content hidden p-6 pt-0 text-slate-600 dark:text-slate-400 text-sm leading-relaxed border-t border-slate-100 dark:border-slate-800">
                            Datang langsung ke store atau chat WhatsApp dengan mengirimkan foto unit lama untuk estimasi harga awal.
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </section>

    <!-- Footer -->
    <footer id="lokasi" class="bg-slate-100 dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-t border-slate-200 dark:border-slate-800 pt-16 pb-12 px-6 md:px-12 smooth-transition">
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
                    <a href="#" onclick="handleLogout()" class="hover:text-emerald-600 dark:hover:text-emerald-400 smooth-transition">Logout Member</a>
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

    <!-- Detail Spesifikasi Modal -->
    <div id="detailModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm hidden flex items-center justify-center p-4">
        <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl max-w-lg w-full p-6 shadow-2xl space-y-6">
            <div class="flex justify-between items-center">
                <h3 class="font-extrabold text-slate-900 dark:text-white text-lg">Spesifikasi & Detail Produk</h3>
                <button onclick="closeDetailModal()" class="p-2 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500">✕</button>
            </div>
            <div class="flex items-center space-x-4 bg-slate-50 dark:bg-slate-950 p-4 rounded-2xl border border-slate-100 dark:border-slate-800">
                <img id="detailProductImg" src="" alt="Product" class="w-20 h-20 object-contain">
                <div>
                    <h4 id="detailProductName" class="font-bold text-sm text-slate-900 dark:text-white">Nama Produk</h4>
                    <p id="detailProductPrice" class="font-extrabold text-base text-emerald-600 dark:text-emerald-400 mt-1">Rp 0</p>
                </div>
            </div>
            <div class="space-y-2">
                <h5 class="text-xs font-bold text-slate-700 dark:text-slate-300">Deskripsi & Spesifikasi Lengkap:</h5>
                <p id="detailProductDesc" class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed bg-slate-50 dark:bg-slate-950 p-4 rounded-2xl border border-slate-100 dark:border-slate-800"></p>
            </div>
            <div class="grid grid-cols-2 gap-3">
                <button onclick="closeDetailModal(); addToCart(activeDetail.name, activeDetail.price)" class="w-full py-3 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 text-slate-800 dark:text-slate-200 font-bold text-xs transition">+ Keranjang</button>
                <button onclick="closeDetailModal(); openOrderModal(activeDetail.name, activeDetail.price, activeDetail.img)" class="w-full py-3 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs shadow-lg shadow-emerald-600/20 transition">Beli via WhatsApp</button>
            </div>
        </div>
    </div>

    <!-- Shopping Cart Drawer -->
    <div id="cartDrawer" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm hidden flex justify-end transition-opacity">
        <div class="w-full max-w-md bg-white dark:bg-slate-900 h-full shadow-2xl flex flex-col justify-between p-6">
            <div>
                <div class="flex justify-between items-center pb-4 border-b border-slate-200 dark:border-slate-800">
                    <h3 class="font-extrabold text-slate-900 dark:text-white text-base">Keranjang Belanja</h3>
                    <button onclick="toggleCart()" class="p-2 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500">✕</button>
                </div>
                <div id="cartItemsContainer" class="py-4 space-y-4 max-h-[60vh] overflow-y-auto">
                    <!-- Dynamic cart items -->
                    <p class="text-xs text-slate-400 text-center py-8">Keranjang belanja Anda masih kosong.</p>
                </div>
            </div>
            <div class="border-t border-slate-200 dark:border-slate-800 pt-4 space-y-4">
                <div class="flex justify-between font-bold text-sm text-slate-900 dark:text-white">
                    <span>Total:</span>
                    <span id="cartTotalPrice">Rp 0</span>
                </div>
                <button onclick="checkoutCart()" class="w-full py-3 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs shadow-lg shadow-emerald-600/20 transition">Checkout via WhatsApp</button>
            </div>
        </div>
    </div>

    <!-- WhatsApp Order Modal -->
    <div id="orderModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm hidden flex items-center justify-center p-4">
        <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl max-w-lg w-full p-6 shadow-2xl space-y-6">
            <div class="flex justify-between items-center">
                <h3 class="font-extrabold text-slate-900 dark:text-white text-lg">Form Pemesanan Cepat</h3>
                <button onclick="closeOrderModal()" class="p-2 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500">✕</button>
            </div>
            <div class="flex items-center space-x-4 bg-slate-50 dark:bg-slate-950 p-4 rounded-2xl border border-slate-100 dark:border-slate-800">
                <img id="modalProductImg" src="" alt="Product" class="w-16 h-16 object-contain">
                <div>
                    <h4 id="modalProductName" class="font-bold text-xs text-slate-900 dark:text-white">Nama Produk</h4>
                    <p id="modalProductPrice" class="font-extrabold text-sm text-emerald-600 dark:text-emerald-400 mt-1">Rp 0</p>
                </div>
            </div>
            <form id="whatsappOrderForm" onsubmit="submitWhatsAppOrder(event)" class="space-y-4">
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Nama Lengkap</label>
                    <input type="text" id="orderName" required placeholder="Masukkan nama lengkap Anda" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                </div>
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Nomor WhatsApp</label>
                    <input type="tel" id="orderPhone" required placeholder="Contoh: 081234567890" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                </div>
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Alamat Pengiriman Lengkap</label>
                    <textarea id="orderAddress" required rows="2" placeholder="Jalan, Nomor Rumah, Kecamatan, Kota" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600"></textarea>
                </div>
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Metode Pembayaran</label>
                    <select id="orderPayment" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                        <option value="Transfer Bank BCA / Mandiri">Transfer Bank (BCA / Mandiri)</option>
                        <option value="QRIS / E-Wallet (GoPay, OVO, DANA)">QRIS / E-Wallet (GoPay, OVO, DANA)</option>
                        <option value="COD (Bayar di Tempat)">COD (Bayar di Tempat)</option>
                    </select>
                </div>
                <button type="submit" class="w-full py-3.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs shadow-lg shadow-emerald-600/20 transition">Kirim Pesanan ke WhatsApp Admin</button>
            </form>
        </div>
    </div>

    <!-- JavaScript Actions -->
    <script>
        let cart = [];
        let activeProduct = { name: '', price: 0, img: '' };
        let activeDetail = { name: '', price: 0, img: '', desc: '' };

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
        updateThemeUI();

        // Load User Session Info
        const currentUser = localStorage.getItem('nexus_user') || 'Pelanggan Setia';
        document.getElementById('userNameDisplay').innerText = currentUser;
        document.getElementById('userAvatar').innerText = currentUser.charAt(0).toUpperCase();

        function handleLogout() {
            localStorage.removeItem('nexus_token');
            localStorage.removeItem('nexus_user');
            window.location.href = '/login';
        }

        function filterBrandDirect(brand) {
            activeBrand = brand;
            brandButtons.forEach(b => {
                if(b.getAttribute('data-brand') === brand) {
                    b.classList.remove('bg-white', 'dark:bg-slate-950', 'text-slate-700', 'dark:text-slate-300', 'border', 'border-slate-200', 'dark:border-slate-800');
                    b.classList.add('bg-emerald-600', 'text-white', 'font-semibold', 'shadow-sm');
                } else {
                    b.classList.remove('bg-emerald-600', 'text-white', 'font-semibold', 'shadow-sm');
                    b.classList.add('bg-white', 'dark:bg-slate-950', 'text-slate-700', 'dark:text-slate-300', 'border', 'border-slate-200', 'dark:border-slate-800');
                }
            });
            filterProducts();
            location.hash = '#katalog';
        }

        const searchInput = document.getElementById('searchInput');
        const brandButtons = document.querySelectorAll('.filter-brand');
        const conditionButtons = document.querySelectorAll('.filter-cond');
        const cards = document.querySelectorAll('.product-card');

        let activeBrand = 'all';
        let activeCond = 'all';
        let searchQuery = '';

        function filterProducts() {
            cards.forEach(card => {
                const brand = card.getAttribute('data-brand');
                const cond = card.getAttribute('data-condition');
                const name = card.getAttribute('data-name');

                const matchBrand = activeBrand === 'all' || brand === activeBrand;
                const matchCond = activeCond === 'all' || cond === activeCond;
                const matchSearch = name.includes(searchQuery);

                if (matchBrand && matchCond && matchSearch) {
                    card.style.display = 'flex';
                } else {
                    card.style.display = 'none';
                }
            });
        }

        if(searchInput) {
            searchInput.addEventListener('input', (e) => {
                searchQuery = e.target.value.toLowerCase();
                filterProducts();
            });
        }

        brandButtons.forEach(btn => {
            btn.addEventListener('click', () => {
                brandButtons.forEach(b => {
                    b.classList.remove('bg-emerald-600', 'text-white', 'font-semibold', 'shadow-sm');
                    b.classList.add('bg-white', 'dark:bg-slate-950', 'text-slate-700', 'dark:text-slate-300', 'border', 'border-slate-200', 'dark:border-slate-800');
                });
                btn.classList.remove('bg-white', 'dark:bg-slate-950', 'text-slate-700', 'dark:text-slate-300', 'border', 'border-slate-200', 'dark:border-slate-800');
                btn.classList.add('bg-emerald-600', 'text-white', 'font-semibold', 'shadow-sm');
                activeBrand = btn.getAttribute('data-brand');
                filterProducts();
            });
        });

        conditionButtons.forEach(btn => {
            btn.addEventListener('click', () => {
                conditionButtons.forEach(b => {
                    b.classList.remove('bg-emerald-600', 'text-white', 'font-semibold', 'shadow-sm');
                    b.classList.add('bg-white', 'dark:bg-slate-950', 'text-slate-700', 'dark:text-slate-300', 'border', 'border-slate-200', 'dark:border-slate-800');
                });
                btn.classList.remove('bg-white', 'dark:bg-slate-950', 'text-slate-700', 'dark:text-slate-300', 'border', 'border-slate-200', 'dark:border-slate-800');
                btn.classList.add('bg-emerald-600', 'text-white', 'font-semibold', 'shadow-sm');
                activeCond = btn.getAttribute('data-condition');
                filterProducts();
            });
        });

        function addToCart(name, price) {
            cart.push({ name, price });
            document.getElementById('cartBadge').innerText = cart.length;
            renderCartItems();
            toggleCart();
        }

        function toggleCart() {
            const drawer = document.getElementById('cartDrawer');
            drawer.classList.toggle('hidden');
        }

        function renderCartItems() {
            const container = document.getElementById('cartItemsContainer');
            if (cart.length === 0) {
                container.innerHTML = '<p class="text-xs text-slate-400 text-center py-8">Keranjang belanja Anda masih kosong.</p>';
                document.getElementById('cartTotalPrice').innerText = 'Rp 0';
                return;
            }
            let html = '';
            let total = 0;
            cart.forEach((item, index) => {
                total += item.price;
                html += '<div class="flex justify-between items-center bg-slate-50 dark:bg-slate-950 p-3 rounded-2xl border border-slate-100 dark:border-slate-800">' +
                        '<div>' +
                        '<h4 class="font-bold text-xs text-slate-900 dark:text-white">' + item.name + '</h4>' +
                        '<p class="text-xs font-extrabold text-emerald-600">Rp ' + item.price.toLocaleString('id-ID') + '</p>' +
                        '</div>' +
                        '<button onclick="removeFromCart(' + index + ')" class="text-red-500 font-bold text-xs p-2">✕</button>' +
                        '</div>';
            });
            container.innerHTML = html;
            document.getElementById('cartTotalPrice').innerText = 'Rp ' + total.toLocaleString('id-ID');
        }

        function removeFromCart(index) {
            cart.splice(index, 1);
            document.getElementById('cartBadge').innerText = cart.length;
            renderCartItems();
        }

        function openDetailModal(name, price, img, desc) {
            activeDetail = { name, price, img, desc };
            document.getElementById('detailProductName').innerText = name;
            document.getElementById('detailProductPrice').innerText = 'Rp ' + price.toLocaleString('id-ID');
            document.getElementById('detailProductImg').src = img;
            document.getElementById('detailProductDesc').innerText = desc;
            document.getElementById('detailModal').classList.remove('hidden');
        }

        function closeDetailModal() {
            document.getElementById('detailModal').classList.add('hidden');
        }

        function openOrderModal(name, price, img) {
            activeProduct = { name, price, img };
            document.getElementById('modalProductName').innerText = name;
            document.getElementById('modalProductPrice').innerText = 'Rp ' + price.toLocaleString('id-ID');
            document.getElementById('modalProductImg').src = img;
            document.getElementById('orderModal').classList.remove('hidden');
        }

        function closeOrderModal() {
            document.getElementById('orderModal').classList.add('hidden');
        }

        function submitWhatsAppOrder(e) {
            e.preventDefault();
            const name = document.getElementById('orderName').value;
            const phone = document.getElementById('orderPhone').value;
            const address = document.getElementById('orderAddress').value;
            const payment = document.getElementById('orderPayment').value;

            const text = 'Halo Admin NexPhone Store,%0A%0ASaya ingin memesan:%0A- Produk: ' + activeProduct.name + '%0A- Harga: Rp ' + activeProduct.price.toLocaleString('id-ID') + '%0A%0AData Pemesan:%0A- Nama: ' + name + '%0A- No. Telp: ' + phone + '%0A- Alamat: ' + address + '%0A- Pembayaran: ' + payment + '%0A%0AMohon diproses segera, terima kasih!';
            window.open('https://wa.me/6281234567890?text=' + text, '_blank');
            closeOrderModal();
        }

        function checkoutCart() {
            if (cart.length === 0) return;
            let total = cart.reduce((sum, i) => sum + i.price, 0);
            let itemsText = cart.map(i => '- ' + i.name + ' (Rp ' + i.price.toLocaleString('id-ID') + ')').join('%0A');
            const text = 'Halo Admin NexPhone Store,%0A%0ASaya ingin memesan beberapa produk di keranjang:%0A' + itemsText + '%0A%0aTotal: Rp ' + total.toLocaleString('id-ID') + '%0A%0AMohon diproses segera, terima kasih!';
            window.open('https://wa.me/6281234567890?text=' + text, '_blank');
            toggleCart();
        }

        // FAQ Toggle
        document.querySelectorAll('.faq-toggle').forEach(btn => {
            btn.addEventListener('click', () => {
                const content = btn.nextElementSibling;
                const icon = btn.querySelector('.faq-icon');
                content.classList.toggle('hidden');
                icon.classList.toggle('rotate-180');
            });
        });
    </script>
</body>
</html>
`
