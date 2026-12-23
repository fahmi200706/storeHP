package home

var CatalogHTML = `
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
            <div class="hidden md:flex items-center space-x-2 text-xs font-semibold text-slate-500">
                <span class="w-2.5 h-2.5 rounded-full bg-emerald-500 animate-pulse"></span>
                <span>Stok Real-Time Tersedia</span>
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
                    <button onclick="goToDetail('iPhone 18 Pro Max 512GB Glacial', 21999000, '/images/iPhone 18 Pro Max 512GB Glacial.png', 'Layar 6.9 inci Super Retina XDR ProMotion 120Hz, Chipset Apple A19 Pro Bionic, Kamera Utama 48MP Fusion dengan 10x Optical Zoom, Baterai tahan 32 jam pemutaran video, Mendukung Wi-Fi 7 & Fast Charging 50W.')" class="w-full py-3.5 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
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
                    <button onclick="goToDetail('Samsung Galaxy S26 Ultra 512GB', 18999000, '/images/Samsung Galaxy S26 Ultra, 512GB.png', 'Layar 6.8 inci Dynamic AMOLED 2X QHD+, S-Pen built-in dengan latensi ultra rendah, Snapdragon 8 Gen 5 for Galaxy, Kamera 200MP Quad Telephoto, Baterai 5500 mAh.')" class="w-full py-3.5 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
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
                    <button onclick="goToDetail('Xiaomi 18 Pro Velvet Red', 11999000, '/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png', 'Layar OLED 6.78 inci 144Hz Dolby Vision, Kolaborasi Leica Optical Master Lens, Snapdragon 8 Gen 5, RAM 12GB LPDDR5X, Fast Charging 120W HyperCharge.')" class="w-full py-3.5 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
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
                    <button onclick="goToDetail('Oppo Find X10 12GB/256GB', 12499000, '/images/Oppo Find X10 12GB 256GB.png', 'Kamera Hasselblad HyperTone Image Engine, Layar AMOLED Curved 120Hz LTPO, MediaTek Dimensity 9500, Baterai 5000 mAh dengan 80W SuperVOOC.')" class="w-full py-3.5 rounded-full bg-transparent hover:bg-emerald-500/10 border border-emerald-600 dark:border-emerald-500 text-emerald-600 dark:text-emerald-400 font-extrabold text-xs transition flex items-center justify-center space-x-2">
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

    <!-- Script Filter & Navigation -->
    <script>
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

        function goToDetail(name, price, img, desc) {
            const params = new URLSearchParams({ name, price, img, desc });
            window.location.href = '/detail?' + params.toString();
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

        function handleLogout() {
            localStorage.removeItem('nexus_token');
            localStorage.removeItem('nexus_user');
            window.location.href = '/login';
        }
    </script>
`
