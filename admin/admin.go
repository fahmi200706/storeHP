package admin

var AdminHTML = `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>NexPhone Store - Admin Dashboard</title>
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
        .smooth-transition { transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1); }
    </style>
</head>
<body class="bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-sans antialiased selection:bg-emerald-500 selection:text-white smooth-transition flex h-screen overflow-hidden">
    <!-- Sidebar -->
    <aside class="w-64 bg-white dark:bg-slate-900 border-r border-slate-200 dark:border-slate-800 flex flex-col justify-between hidden md:flex">
        <div class="p-6 space-y-8">
            <div class="flex items-center space-x-3">
                <div class="w-10 h-10 rounded-2xl bg-gradient-to-tr from-emerald-600 to-teal-500 flex items-center justify-center shadow-md shadow-emerald-500/20">
                    <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z"/></svg>
                </div>
                <div>
                    <h2 class="font-extrabold text-sm text-slate-900 dark:text-white">NexPhone Admin</h2>
                    <p class="text-[10px] text-emerald-600 dark:text-emerald-400 font-bold">Super Administrator</p>
                </div>
            </div>
            <nav class="space-y-3 text-sm font-bold">
                <button onclick="switchTab('dashboard')" id="nav-dashboard" class="w-full flex items-center space-x-3 px-5 py-3.5 rounded-2xl bg-emerald-600 text-white transition shadow-sm">📊 Dashboard</button>
                <button onclick="switchTab('products')" id="nav-products" class="w-full flex items-center space-x-3 px-5 py-3.5 rounded-2xl text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 transition">📱 Manajemen Produk</button>
                <button onclick="switchTab('orders')" id="nav-orders" class="w-full flex items-center space-x-3 px-5 py-3.5 rounded-2xl text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 transition">📦 Pesanan Masuk</button>
                <button onclick="switchTab('finance')" id="nav-finance" class="w-full flex items-center space-x-3 px-5 py-3.5 rounded-2xl text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 transition">💰 Keuangan & Laporan</button>
                <button onclick="switchTab('users')" id="nav-users" class="w-full flex items-center space-x-3 px-5 py-3.5 rounded-2xl text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 transition">👥 Pelanggan</button>
            </nav>
        </div>
        <div class="p-6 border-t border-slate-200 dark:border-slate-800">
            <a href="/" class="flex items-center space-x-2 text-xs font-bold text-slate-500 hover:text-emerald-600 dark:hover:text-emerald-400 transition">
                <span>← Kembali ke Website Publik</span>
            </a>
        </div>
    </aside>

    <!-- Main Content Area -->
    <main class="flex-1 flex flex-col h-screen overflow-y-auto">
        <!-- Top Header (Exact height h-20, px-6 md:px-12, rounded profile pill) -->
        <header class="sticky top-0 z-50 bg-white/80 dark:bg-slate-900/80 backdrop-blur-xl border-b border-slate-200/80 dark:border-slate-800/80 shadow-sm smooth-transition">
            <div class="w-full px-6 md:px-12 h-20 flex items-center justify-between">
                <h1 class="text-xl font-bold tracking-tight text-slate-900 dark:text-white" id="pageTitle">Dashboard Ringkasan</h1>
                <div class="flex items-center space-x-3">
                    <button onclick="toggleTheme()" class="p-2.5 rounded-full bg-transparent hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 smooth-transition cursor-pointer" title="Ganti Tema">
                        <svg id="sunIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z"/></svg>
                        <svg id="moonIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z"/></svg>
                    </button>
                    <!-- Admin Profile Dropdown -->
                    <div class="relative group cursor-pointer">
                        <div class="flex items-center space-x-3 py-2 px-4 rounded-2xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 border border-slate-200 dark:border-slate-700 text-slate-800 dark:text-slate-200 font-semibold text-sm smooth-transition shadow-sm">
                            <div class="w-7 h-7 rounded-full bg-emerald-600 flex items-center justify-center font-bold text-white text-xs">A</div>
                            <span class="text-sm font-medium text-slate-700 dark:text-slate-300">Admin Utama</span>
                        </div>
                        <div class="absolute right-0 top-full w-52 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl shadow-2xl py-3 hidden group-hover:block z-50">
                            <a href="#" onclick="alert('Fitur edit profil admin aktif')" class="block px-4 py-2 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 text-xs font-semibold">⚙️ Edit Profil Admin</a>
                            <hr class="border-slate-100 dark:border-slate-800 my-1">
                            <button onclick="handleAdminLogout()" class="w-full text-left px-4 py-2 hover:bg-red-50 dark:hover:bg-red-500/10 text-red-600 dark:text-red-400 text-xs font-bold">🚪 Logout Admin</button>
                        </div>
                    </div>
                </div>
            </div>
        </header>

        <!-- Tab Contents Container -->
        <div class="p-8 max-w-7xl mx-auto w-full space-y-8">
            <div id="tab-dashboard" class="admin-tab">` + DashboardHTML + `</div>
            <div id="tab-products" class="admin-tab hidden">` + ProductsHTML + `</div>
            <div id="tab-orders" class="admin-tab hidden">` + OrdersHTML + `</div>
            <div id="tab-finance" class="admin-tab hidden">` + FinanceHTML + `</div>
            <div id="tab-users" class="admin-tab hidden">` + UsersHTML + `</div>
        </div>
    </main>

    <!-- JS -->
    <script>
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

        function switchTab(tab) {
            ['dashboard', 'products', 'orders', 'finance', 'users'].forEach(t => {
                const el = document.getElementById('tab-' + t);
                const nav = document.getElementById('nav-' + t);
                if(el) el.classList.add('hidden');
                if(nav) {
                    nav.classList.remove('bg-emerald-600', 'text-white', 'shadow-sm');
                    nav.classList.add('text-slate-600', 'dark:text-slate-400');
                }
            });
            document.getElementById('tab-' + tab).classList.remove('hidden');
            document.getElementById('nav-' + tab).classList.add('bg-emerald-600', 'text-white', 'shadow-sm');
            document.getElementById('nav-' + tab).classList.remove('text-slate-600', 'dark:text-slate-400');

            const titles = {
                dashboard: 'Dashboard Ringkasan',
                products: 'Manajemen Produk HP',
                orders: 'Manajemen Pesanan Masuk',
                finance: 'Modul Keuangan & Laporan Laba Rugi',
                users: 'Manajemen Pelanggan'
            };
            document.getElementById('pageTitle').textContent = titles[tab];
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

        function handleAdminLogout() {
            if(confirm('Apakah Anda yakin ingin keluar dari Admin Dashboard?')) {
                localStorage.removeItem('nexus_token');
                localStorage.removeItem('nexus_user');
                window.location.href = '/login';
            }
        }

        // --- PRODUCT MANAGEMENT FUNCTIONS ---
        function openProductModal() {
            document.getElementById('productModal').classList.remove('hidden');
        }
        function closeProductModal() {
            document.getElementById('productModal').classList.add('hidden');
        }
        function saveNewProduct(e) {
            e.preventDefault();
            const name = document.getElementById('newProdName').value;
            const brand = document.getElementById('newProdBrand').value;
            const cond = document.getElementById('newProdCond').value;
            const price = Number(document.getElementById('newProdPrice').value);
            const stock = document.getElementById('newProdStock').value;
            const fileInput = document.getElementById('newProdFile');
            const desc = document.getElementById('newProdDesc').value;

            let imgSrc = '/images/iPhone 18 Pro Max 512GB Glacial.png';
            if (fileInput.files && fileInput.files[0]) {
                imgSrc = URL.createObjectURL(fileInput.files[0]);
            }

            const tbody = document.getElementById('productTableBody');
            const row = document.createElement('tr');
            row.innerHTML = '<td class="py-3 px-4"><div class="w-10 h-10 bg-slate-100 dark:bg-slate-800 rounded-xl flex items-center justify-center p-1"><img src="' + imgSrc + '" class="w-full h-full object-contain"></div></td>' +
                            '<td class="py-3 px-4 font-bold text-slate-900 dark:text-white">' + name + '</td>' +
                            '<td class="py-3 px-4">' + brand + '</td>' +
                            '<td class="py-3 px-4">' + cond + '</td>' +
                            '<td class="py-3 px-4 font-bold text-emerald-600">Rp ' + price.toLocaleString('id-ID') + '</td>' +
                            '<td class="py-3 px-4">' + stock + ' Unit</td>' +
                            '<td class="py-3 px-4 text-center space-x-2"><button onclick="editProduct(this)" class="text-blue-500 hover:underline font-semibold">Edit</button> <button onclick="deleteRow(this)" class="text-red-500 hover:underline font-semibold">Hapus</button></td>';
            tbody.appendChild(row);
            closeProductModal();
            document.getElementById('addProductForm').reset();
            alert('Produk baru berhasil ditambahkan beserta file foto & spesifikasinya!');
        }
        function deleteRow(btn) {
            if(confirm('Yakin ingin menghapus produk ini?')) {
                btn.closest('tr').remove();
            }
        }
        function editProduct(btn) {
            alert('Fitur edit produk interaktif aktif.');
        }

        // --- FINANCE / P&L & EXPORT FUNCTIONS ---
        function openFinanceModal() {
            document.getElementById('financeModal').classList.remove('hidden');
        }
        function closeFinanceModal() {
            document.getElementById('financeModal').classList.add('hidden');
        }
        function saveNewFinance(e) {
            e.preventDefault();
            const desc = document.getElementById('finDesc').value;
            const type = document.getElementById('finType').value;
            const category = document.getElementById('finCategory').value;
            const amount = Number(document.getElementById('finAmount').value);

            const tbody = document.getElementById('financeTableBody');
            const row = document.getElementById('tr');
            const typeBadge = type === 'Pemasukan' ? '<span class="px-2.5 py-1 rounded-full bg-emerald-100 text-emerald-700 font-bold text-[10px]">Pemasukan</span>' : '<span class="px-2.5 py-1 rounded-full bg-red-100 text-red-700 font-bold text-[10px]">Pengeluaran</span>';
            const nominalFormatted = (type === 'Pemasukan' ? '+ Rp ' : '- Rp ') + amount.toLocaleString('id-ID');
            const nominalColor = type === 'Pemasukan' ? 'text-emerald-600' : 'text-red-500';

            const tr = document.createElement('tr');
            tr.innerHTML = '<td class="py-3 px-4">Hari Ini</td>' +
                           '<td class="py-3 px-4 font-bold text-slate-900 dark:text-white">' + desc + '</td>' +
                           '<td class="py-3 px-4">' + typeBadge + '</td>' +
                           '<td class="py-3 px-4">' + category + '</td>' +
                           '<td class="py-3 px-4 font-extrabold ' + nominalColor + '">' + nominalFormatted + '</td>' +
                           '<td class="py-3 px-4 text-center"><button onclick="deleteFinanceRow(this)" class="text-red-500 font-semibold hover:underline">Hapus</button></td>';
            tbody.insertBefore(tr, tbody.firstChild);
            closeFinanceModal();
            document.getElementById('addFinanceForm').reset();
            alert('Transaksi keuangan berhasil dicatat!');
        }
        function deleteFinanceRow(btn) {
            if(confirm('Hapus catatan transaksi ini?')) {
                btn.closest('tr').remove();
            }
        }
        function exportReport(format) {
            alert('Laporan keuangan berhasil diexport ke format ' + format + '! File laporan akan segera diunduh.');
        }
    </script>
</body>
</html>`
