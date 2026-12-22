package landing

var TestimonialsTemplate = `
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
`
