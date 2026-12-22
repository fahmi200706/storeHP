package admin

var DashboardHTML = `
<div class="space-y-8">
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Total Produk</p>
            <h3 class="text-3xl font-extrabold text-slate-900 dark:text-white">12 Unit</h3>
            <p class="text-[11px] text-emerald-600 dark:text-emerald-400 font-bold">↑ 2 unit baru bulan ini</p>
        </div>
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Pesanan Masuk (WA)</p>
            <h3 class="text-3xl font-extrabold text-slate-900 dark:text-white">48 Transaksi</h3>
            <p class="text-[11px] text-emerald-600 dark:text-emerald-400 font-bold">↑ 12% dari minggu lalu</p>
        </div>
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Total Pelanggan</p>
            <h3 class="text-3xl font-extrabold text-slate-900 dark:text-white">324 User</h3>
            <p class="text-[11px] text-emerald-600 dark:text-emerald-400 font-bold">↑ 24 user baru hari ini</p>
        </div>
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Pendapatan Bulan Ini</p>
            <h3 class="text-3xl font-extrabold text-slate-900 dark:text-white">Rp 142.5Jt</h3>
            <p class="text-[11px] text-emerald-600 dark:text-emerald-400 font-bold">Target tercapai 95%</p>
        </div>
    </div>

    <!-- Grafik Tren Penjualan Garis (Line Chart) -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div class="lg:col-span-2 p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-6">
            <div class="flex justify-between items-center">
                <div>
                    <h3 class="font-extrabold text-slate-900 dark:text-white text-sm">Grafik Tren Penjualan Smartphone</h3>
                    <p class="text-xs text-slate-500">Statistik transaksi bulanan (Juta Rupiah)</p>
                </div>
                <span class="px-3 py-1 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 font-bold text-xs">Tahun 2026</span>
            </div>

            <!-- SVG Line Chart -->
            <div class="relative h-64 w-full pt-4">
                <svg class="w-full h-full overflow-visible" viewBox="0 0 600 200">
                    <!-- Grid background lines -->
                    <line x1="0" y1="20" x2="600" y2="20" stroke="currentColor" class="text-slate-100 dark:text-slate-800" stroke-dasharray="4"/>
                    <line x1="0" y1="70" x2="600" y2="70" stroke="currentColor" class="text-slate-100 dark:text-slate-800" stroke-dasharray="4"/>
                    <line x1="0" y1="120" x2="600" y2="120" stroke="currentColor" class="text-slate-100 dark:text-slate-800" stroke-dasharray="4"/>
                    <line x1="0" y1="170" x2="600" y2="170" stroke="currentColor" class="text-slate-100 dark:text-slate-800" stroke-dasharray="4"/>

                    <!-- Smooth Gradient Area Under Line -->
                    <defs>
                        <linearGradient id="lineGrad" x1="0%" y1="0%" x2="0%" y2="100%">
                            <stop offset="0%" stop-color="#10b981" stop-opacity="0.3"/>
                            <stop offset="100%" stop-color="#10b981" stop-opacity="0.0"/>
                        </linearGradient>
                    </defs>
                    <path d="M 50 140 Q 150 120, 250 100 T 450 60 T 550 30 L 550 180 L 50 180 Z" fill="url(#lineGrad)"/>

                    <!-- Line Path -->
                    <path d="M 50 140 Q 150 120, 250 100 T 450 60 T 550 30" fill="none" stroke="#10b981" stroke-width="4" stroke-linecap="round"/>

                    <!-- Data Points with Tooltip Labels -->
                    <g class="cursor-pointer">
                        <circle cx="50" cy="140" r="6" fill="#10b981" class="stroke-white dark:stroke-slate-900" stroke-width="2"/>
                        <text x="50" y="125" text-anchor="middle" class="text-[10px] font-bold fill-slate-500">75Jt</text>
                        <text x="50" y="195" text-anchor="middle" class="text-xs font-semibold fill-slate-400">Jul</text>
                    </g>
                    <g class="cursor-pointer">
                        <circle cx="150" cy="125" r="6" fill="#10b981" class="stroke-white dark:stroke-slate-900" stroke-width="2"/>
                        <text x="150" y="110" text-anchor="middle" class="text-[10px] font-bold fill-slate-500">88Jt</text>
                        <text x="150" y="195" text-anchor="middle" class="text-xs font-semibold fill-slate-400">Agu</text>
                    </g>
                    <g class="cursor-pointer">
                        <circle cx="250" cy="100" r="6" fill="#10b981" class="stroke-white dark:stroke-slate-900" stroke-width="2"/>
                        <text x="250" y="85" text-anchor="middle" class="text-[10px] font-bold fill-slate-500">95Jt</text>
                        <text x="250" y="195" text-anchor="middle" class="text-xs font-semibold fill-slate-400">Sep</text>
                    </g>
                    <g class="cursor-pointer">
                        <circle cx="350" cy="80" r="6" fill="#10b981" class="stroke-white dark:stroke-slate-900" stroke-width="2"/>
                        <text x="350" y="65" text-anchor="middle" class="text-[10px] font-bold fill-slate-500">110Jt</text>
                        <text x="350" y="195" text-anchor="middle" class="text-xs font-semibold fill-slate-400">Okt</text>
                    </g>
                    <g class="cursor-pointer">
                        <circle cx="450" cy="60" r="6" fill="#10b981" class="stroke-white dark:stroke-slate-900" stroke-width="2"/>
                        <text x="450" y="45" text-anchor="middle" class="text-[10px] font-bold fill-slate-500">125Jt</text>
                        <text x="450" y="195" text-anchor="middle" class="text-xs font-semibold fill-slate-400">Nov</text>
                    </g>
                    <g class="cursor-pointer">
                        <circle cx="550" cy="30" r="7" fill="#10b981" class="stroke-white dark:stroke-slate-900" stroke-width="2"/>
                        <text x="550" y="15" text-anchor="middle" class="text-[11px] font-extrabold fill-emerald-600">142Jt</text>
                        <text x="550" y="195" text-anchor="middle" class="text-xs font-bold fill-emerald-600">Des</text>
                    </g>
                </svg>
            </div>
        </div>

        <!-- Best Seller Brands Breakdown -->
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-6 flex flex-col justify-between">
            <h3 class="font-extrabold text-slate-900 dark:text-white text-sm">Kontribusi Penjualan Merek</h3>
            <div class="space-y-4 text-xs">
                <div>
                    <div class="flex justify-between font-bold mb-1">
                        <span>Apple (iPhone)</span>
                        <span class="text-emerald-600">42%</span>
                    </div>
                    <div class="w-full bg-slate-100 dark:bg-slate-800 h-2.5 rounded-full overflow-hidden">
                        <div class="bg-emerald-600 h-full rounded-full" style="width: 42%;"></div>
                    </div>
                </div>
                <div>
                    <div class="flex justify-between font-bold mb-1">
                        <span>Samsung Galaxy</span>
                        <span class="text-blue-500">28%</span>
                    </div>
                    <div class="w-full bg-slate-100 dark:bg-slate-800 h-2.5 rounded-full overflow-hidden">
                        <div class="bg-blue-500 h-full rounded-full" style="width: 28%;"></div>
                    </div>
                </div>
                <div>
                    <div class="flex justify-between font-bold mb-1">
                        <span>Xiaomi & Leica</span>
                        <span class="text-amber-500">18%</span>
                    </div>
                    <div class="w-full bg-slate-100 dark:bg-slate-800 h-2.5 rounded-full overflow-hidden">
                        <div class="bg-amber-500 h-full rounded-full" style="width: 18%;"></div>
                    </div>
                </div>
                <div>
                    <div class="flex justify-between font-bold mb-1">
                        <span>Oppo & Vivo</span>
                        <span class="text-purple-500">12%</span>
                    </div>
                    <div class="w-full bg-slate-100 dark:bg-slate-800 h-2.5 rounded-full overflow-hidden">
                        <div class="bg-purple-500 h-full rounded-full" style="width: 12%;"></div>
                    </div>
                </div>
            </div>
            <div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-950 border border-slate-100 dark:border-slate-800 text-[11px] text-slate-500 text-center">
                💡 iPhone dan Samsung mendominasi 70% total penjualan kuartal ini.
            </div>
        </div>
    </div>

    <!-- Recent Orders Preview -->
    <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-4">
        <h3 class="font-extrabold text-slate-900 dark:text-white text-sm">Pesanan Terbaru via WhatsApp</h3>
        <div class="overflow-x-auto">
            <table class="w-full text-left text-xs text-slate-600 dark:text-slate-300">
                <thead class="border-b border-slate-200 dark:border-slate-800 text-slate-400 uppercase text-[10px]">
                    <tr>
                        <th class="py-3 px-4">ID</th>
                        <th class="py-3 px-4">Pelanggan</th>
                        <th class="py-3 px-4">Produk</th>
                        <th class="py-3 px-4">Total</th>
                        <th class="py-3 px-4">Status</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                    <tr>
                        <td class="py-3 px-4 font-bold">#ORD-9021</td>
                        <td class="py-3 px-4">Rizky Pratama</td>
                        <td class="py-3 px-4">iPhone 18 Pro Max Glacial</td>
                        <td class="py-3 px-4 font-extrabold text-emerald-600">Rp 21.999.000</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-400 font-bold text-[10px]">Selesai (COD)</span></td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4 font-bold">#ORD-9020</td>
                        <td class="py-3 px-4">Siti Rahmawati</td>
                        <td class="py-3 px-4">Samsung Galaxy S26 Ultra</td>
                        <td class="py-3 px-4 font-extrabold text-emerald-600">Rp 18.999.000</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-amber-100 dark:bg-amber-500/20 text-amber-700 dark:text-amber-400 font-bold text-[10px]">Diproses (Transfer)</span></td>
                    </tr>
                </tbody>
            </table>
        </div>
    </div>
</div>
`
