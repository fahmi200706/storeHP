package landing

var ProfilHTML = HeaderTemplate + `
    <section class="py-24 px-6 md:px-12 w-full bg-white dark:bg-slate-950 transition-colors duration-300">
        <div class="text-center max-w-2xl mx-auto mb-16">
            <span class="px-3 py-1 rounded-full bg-emerald-100 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 text-xs font-bold uppercase tracking-wider mb-4 inline-block">Profil Aplikasi Toko HP</span>
            <h1 class="text-4xl font-extrabold text-slate-900 dark:text-white mb-4">Tentang NexPhone Store</h1>
            <p class="text-slate-600 dark:text-slate-400">Platform manajemen penjualan smartphone profesional yang dibangun menggunakan bahasa pemrograman Go.</p>
        </div>

        <div class="w-full max-w-5xl mx-auto grid grid-cols-1 md:grid-cols-2 gap-8 mb-16">
            <div class="p-8 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 space-y-4 shadow-sm">
                <h3 class="text-2xl font-bold text-emerald-600 dark:text-emerald-400">Visi & Misi</h3>
                <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
                    Menjadi pusat ritel gadget paling terpercaya dengan sistem backend Go berperforma tinggi, menghadirkan transparansi harga dan garansi resmi.
                </p>
            </div>
            <div class="p-8 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 space-y-4 shadow-sm">
                <h3 class="text-2xl font-bold text-emerald-600 dark:text-emerald-400">Teknologi Go Backend</h3>
                <p class="text-slate-700 dark:text-slate-300 leading-relaxed">
                    Aplikasi ini dirancang menggunakan standar arsitektur Go modern untuk menjamin kecepatan akses katalog dan keamanan transaksi.
                </p>
            </div>
        </div>
    </section>
` + FooterTemplate
