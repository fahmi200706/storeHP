package landing

var FeaturesTemplate = `
    <!-- Keunggulan Toko & Newsletter -->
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

            <!-- Newsletter Subscription Banner (DigitalHub Style) -->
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
`
