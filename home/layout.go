package home

var LayoutHTML = `<!DOCTYPE html>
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

                <!-- Notifikasi Pelanggan Dropdown -->
                <div class="relative group cursor-pointer">
                    <button class="relative p-2.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 smooth-transition">
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9"/></svg>
                        <span class="absolute -top-1 -right-1 bg-emerald-600 text-white text-[10px] font-bold w-5 h-5 rounded-full flex items-center justify-center animate-pulse">2</span>
                    </button>
                    <div class="absolute right-0 top-full w-80 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl shadow-2xl p-4 hidden group-hover:block z-50 space-y-3">
                        <div class="flex justify-between items-center pb-2 border-b border-slate-100 dark:border-slate-800">
                            <h4 class="font-extrabold text-xs text-slate-900 dark:text-white">Notifikasi Terbaru</h4>
                            <span class="text-[10px] text-emerald-600 font-bold">2 Baru</span>
                        </div>
                        <div class="space-y-2 text-xs">
                            <div class="p-3 bg-slate-50 dark:bg-slate-950 rounded-2xl border border-slate-100 dark:border-slate-800 space-y-1">
                                <div class="font-bold text-emerald-600">📦 Pengiriman Dalam Perjalanan</div>
                                <p class="text-slate-500 text-[11px]">Pesanan #INV-88992 sedang dikirim kurir menuju lokasi Anda.</p>
                            </div>
                            <div class="p-3 bg-slate-50 dark:bg-slate-950 rounded-2xl border border-slate-100 dark:border-slate-800 space-y-1">
                                <div class="font-bold text-blue-600">🎉 Promo Spesial Akhir Tahun</div>
                                <p class="text-slate-500 text-[11px]">Diskon hingga Rp 1.5jt untuk seluruh seri iPhone terbaru!</p>
                            </div>
                        </div>
                    </div>
                </div>

                <button onclick="toggleCart()" class="relative p-2.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 smooth-transition">
                    <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z"/></svg>
                    <span id="cartBadge" class="absolute -top-1 -right-1 bg-emerald-600 text-white text-[10px] font-bold w-5 h-5 rounded-full flex items-center justify-center">0</span>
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
`
