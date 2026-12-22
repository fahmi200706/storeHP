package login

var LoginHTML = `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>NexPhone Store - Masuk</title>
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
<body class="bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-sans antialiased selection:bg-emerald-500 selection:text-white flex items-center justify-center min-h-screen px-6 transition-colors duration-300">
    <div class="absolute top-6 right-6">
        <button onclick="toggleTheme()" class="p-2.5 rounded-full bg-transparent hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 transition cursor-pointer" title="Ganti Tema">
            <svg id="sunIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z"/></svg>
            <svg id="moonIcon" class="w-5 h-5 hidden" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z"/></svg>
        </button>
    </div>

    <div class="w-full max-w-md p-8 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl shadow-2xl space-y-6">
        <div class="text-center space-y-2">
            <div class="w-12 h-12 mx-auto rounded-2xl bg-gradient-to-tr from-emerald-600 to-teal-500 flex items-center justify-center shadow-lg shadow-emerald-500/20">
                <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z"/></svg>
            </div>
            <h1 class="text-2xl font-extrabold text-slate-900 dark:text-white">Masuk ke NexPhone</h1>
            <p class="text-xs text-slate-500 dark:text-slate-400">Pusat Gadget & Smartphone Terpercaya</p>
        </div>

        <form onsubmit="handleLogin(event)" class="space-y-4">
            <div>
                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-2">Login Sebagai (Role)</label>
                <select id="loginRole" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-300 dark:border-slate-800 rounded-2xl px-4 py-3 text-sm text-slate-900 dark:text-slate-100 focus:outline-none focus:border-emerald-600 transition shadow-inner">
                    <option value="customer">Pelanggan (Customer)</option>
                    <option value="admin">Administrator (Admin Toko)</option>
                </select>
            </div>
            <div>
                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-2">Email / Username</label>
                <input type="text" id="loginId" required placeholder="nama@email.com atau username" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-300 dark:border-slate-800 rounded-2xl px-4 py-3.5 text-sm text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:border-emerald-600 transition shadow-inner">
            </div>
            <div>
                <div class="flex justify-between items-center mb-2">
                    <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">Password</label>
                    <a href="#" class="text-xs text-emerald-600 dark:text-emerald-400 hover:underline">Lupa Password?</a>
                </div>
                <div class="relative">
                    <input type="password" id="loginPass" required placeholder="••••••••" class="w-full bg-slate-50 dark:bg-slate-950 border border-slate-300 dark:border-slate-800 rounded-2xl px-4 py-3.5 pr-12 text-sm text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:border-emerald-600 transition shadow-inner">
                    <button type="button" onclick="togglePassword()" class="absolute right-4 top-3.5 text-xs text-slate-500 hover:text-slate-900 dark:hover:text-white">👁️</button>
                </div>
            </div>
            <button type="submit" class="w-full py-4 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-sm transition shadow-lg shadow-emerald-600/20">Log In</button>
        </form>

        <div class="text-center text-xs text-slate-500 dark:text-slate-400 space-x-2">
            <span>Belum punya akun?</span>
            <a href="/register" class="text-emerald-600 dark:text-emerald-400 hover:underline font-semibold">Daftar Akun Baru</a>
            <span>•</span>
            <a href="/" class="text-slate-700 dark:text-slate-300 hover:underline">Beranda</a>
        </div>
    </div>

    <script>
        const isDark = document.documentElement.classList.contains('dark');
        const sun = document.getElementById('sunIcon');
        const moon = document.getElementById('moonIcon');
        if (isDark) { if(sun) sun.classList.remove('hidden'); if(moon) moon.classList.add('hidden'); }
        else { if(sun) sun.classList.add('hidden'); if(moon) moon.classList.remove('hidden'); }

        function toggleTheme() {
            if (document.documentElement.classList.contains('dark')) {
                document.documentElement.classList.remove('dark');
                localStorage.theme = 'light';
            } else {
                document.documentElement.classList.add('dark');
                localStorage.theme = 'dark';
            }
            const isD = document.documentElement.classList.contains('dark');
            if(sun) isD ? sun.classList.remove('hidden') : null;
            if(moon) isD ? moon.classList.add('hidden') : moon.classList.remove('hidden');
        }
        function togglePassword() {
            const pass = document.getElementById('loginPass');
            pass.type = pass.type === 'password' ? 'text' : 'password';
        }
        function handleLogin(e) {
            e.preventDefault();
            const role = document.getElementById('loginRole').value;
            const id = document.getElementById('loginId').value;
            const username = id.includes('@') ? id.split('@')[0] : id;

            localStorage.setItem('nexphone_user', username || 'User');
            localStorage.setItem('nexphone_role', role);

            if (role === 'admin') {
                window.location.href = '/admin';
            } else {
                window.location.href = '/home';
            }
        }
    </script>
</body>
</html>`