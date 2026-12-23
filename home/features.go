package home

var FeaturesHTML = `
    <!-- Why Choose Us -->
    <section id="layanan" class="py-20 px-6 md:px-12 w-full bg-white dark:bg-slate-950 transition-colors duration-300">
        <div class="w-full max-w-7xl mx-auto">
            <div class="text-center max-w-2xl mx-auto mb-16">
                <span class="text-emerald-600 dark:text-emerald-400 text-xs font-bold uppercase tracking-wider">Keunggulan Kami</span>
                <h2 class="text-3xl font-extrabold text-slate-900 dark:text-white mt-2 mb-4">Mengapa Belanja di NexPhone?</h2>
                <p class="text-slate-500 dark:text-slate-400 text-sm">Kami berkomitmen memberikan pengalaman belanja smartphone yang aman, nyaman, dan transparan.</p>
            </div>
            <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
                <div class="p-8 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-100 dark:border-slate-800 space-y-4 hover:shadow-xl smooth-transition group">
                    <div class="w-14 h-14 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl group-hover:scale-110 smooth-transition">🛡️</div>
                    <h3 class="text-xl font-bold text-slate-900 dark:text-white">Garansi & Keaslian</h3>
                    <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Semua unit bergaransi resmi iBox/SEIN atau garansi toko 1 tahun untuk second berkualitas tinggi dengan IMEI terdaftar.</p>
                </div>
                <div class="p-8 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-100 dark:border-slate-800 space-y-4 hover:shadow-xl smooth-transition group">
                    <div class="w-14 h-14 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl group-hover:scale-110 smooth-transition">⚡</div>
                    <h3 class="text-xl font-bold text-slate-900 dark:text-white">Tukar Tambah Instan</h3>
                    <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Punya HP lama? Tukar tambah di toko kami dengan penaksiran harga tertinggi dan proses cepat kurang dari 15 menit.</p>
                </div>
                <div class="p-8 rounded-3xl bg-slate-50 dark:bg-slate-900 border border-slate-100 dark:border-slate-800 space-y-4 hover:shadow-xl smooth-transition group">
                    <div class="w-14 h-14 rounded-2xl bg-emerald-100 dark:bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-xl group-hover:scale-110 smooth-transition">🔧</div>
                    <h3 class="text-xl font-bold text-slate-900 dark:text-white">Servis & Sparepart</h3>
                    <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Layanan perbaikan smartphone profesional oleh teknisi berpengalaman dengan garansi sparepart original.</p>
                </div>
            </div>
        </div>
    </section>

    <!-- Testimonials & FAQ -->
    <section id="faq" class="py-20 px-6 md:px-12 w-full bg-slate-50 dark:bg-slate-900 transition-colors duration-300">
        <div class="w-full max-w-7xl mx-auto">
            <div class="text-center max-w-2xl mx-auto mb-16">
                <span class="text-emerald-600 dark:text-emerald-400 text-xs font-bold uppercase tracking-wider">FAQ & Bantuan</span>
                <h2 class="text-3xl font-extrabold text-slate-900 dark:text-white mt-2 mb-4">Pertanyaan yang Sering Diajukan</h2>
                <p class="text-slate-500 dark:text-slate-400 text-sm">Temukan jawaban cepat seputar transaksi, garansi, dan pengiriman.</p>
            </div>
            <div class="max-w-3xl mx-auto space-y-4">
                <div class="border border-slate-200 dark:border-slate-800 rounded-2xl bg-white dark:bg-slate-950 overflow-hidden">
                    <button class="faq-toggle w-full px-6 py-4 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center">
                        <span>Bagaimana cara klaim garansi HP second di NexPhone?</span>
                        <svg class="faq-icon w-5 h-5 transform transition-transform" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                    </button>
                    <div class="faq-content hidden px-6 pb-4 text-sm text-slate-600 dark:text-slate-400">
                        Cukup tunjukkan nota pembelian fisik atau digital beserta kartu garansi toko. Tim teknisi kami akan langsung memeriksa unit Anda di tempat.
                    </div>
                </div>
                <div class="border border-slate-200 dark:border-slate-800 rounded-2xl bg-white dark:bg-slate-950 overflow-hidden">
                    <button class="faq-toggle w-full px-6 py-4 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center">
                        <span>Apakah unit second di NexPhone dijamin aman IMEI-nya?</span>
                        <svg class="faq-icon w-5 h-5 transform transition-transform" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                    </button>
                    <div class="faq-content hidden px-6 pb-4 text-sm text-slate-600 dark:text-slate-400">
                        100% dijamin aman dan bergaransi seumur hidup untuk sinyal terdaftar resmi Kemenperin atau Bea Cukai.
                    </div>
                </div>
                <div class="border border-slate-200 dark:border-slate-800 rounded-2xl bg-white dark:bg-slate-950 overflow-hidden">
                    <button class="faq-toggle w-full px-6 py-4 text-left font-bold text-slate-900 dark:text-white flex justify-between items-center">
                        <span>Bisakah melakukan cicilan tanpa kartu kredit?</span>
                        <svg class="faq-icon w-5 h-5 transform transition-transform" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"/></svg>
                    </button>
                    <div class="faq-content hidden px-6 pb-4 text-sm text-slate-600 dark:text-slate-400">
                        Bisa! Kami bekerja sama dengan berbagai layanan pembiayaan terkemuka seperti Home Credit, Indodana, Akulaku, dan Kredivo.
                    </div>
                </div>
            </div>
        </div>
    </section>
`
