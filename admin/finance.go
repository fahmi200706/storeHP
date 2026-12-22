package admin

var FinanceHTML = `
<div class="space-y-8">
    <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
            <h3 class="font-extrabold text-slate-900 dark:text-white text-base">Modul Keuangan & Laporan Laba Rugi</h3>
            <p class="text-xs text-slate-500">Rekapitulasi pemasukan, pengeluaran operasional, dan cetak laporan keuangan toko.</p>
        </div>
        <div class="flex items-center space-x-3">
            <button onclick="openFinanceModal()" class="px-5 py-2.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 font-bold text-xs transition border border-slate-200 dark:border-slate-700">+ Input Kas</button>
            <button onclick="exportReport('PDF')" class="px-5 py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs transition shadow-md flex items-center space-x-2">
                <span>📥 Cetak Laporan PDF / Excel</span>
            </button>
        </div>
    </div>

    <!-- P&L Cards Summary -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-6">
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Total Pemasukan (Penjualan)</p>
            <h3 class="text-3xl font-extrabold text-emerald-600" id="summaryIncome">Rp 142.500.000</h3>
            <p class="text-[11px] text-slate-400">Bulan Ini (Desember 2026)</p>
        </div>
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Total Pengeluaran (Operasional)</p>
            <h3 class="text-3xl font-extrabold text-red-500" id="summaryExpense">Rp 52.500.000</h3>
            <p class="text-[11px] text-slate-400">Stok, Sewa, & Marketing</p>
        </div>
        <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2">
            <p class="text-xs text-slate-500 font-bold uppercase">Laba Bersih (Net Profit)</p>
            <h3 class="text-3xl font-extrabold text-emerald-500" id="summaryNetProfit">Rp 90.000.000</h3>
            <p class="text-[11px] text-emerald-600 font-bold">Margin Keuntungan Sehat</p>
        </div>
    </div>

    <!-- Transaction Table -->
    <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-4">
        <h4 class="font-bold text-slate-900 dark:text-white text-xs uppercase tracking-wider">Daftar Pemasukan & Pengeluaran Kas</h4>
        <div class="overflow-x-auto">
            <table class="w-full text-left text-xs text-slate-600 dark:text-slate-300">
                <thead class="border-b border-slate-200 dark:border-slate-800 text-slate-400 uppercase text-[10px]">
                    <tr>
                        <th class="py-3 px-4">Tanggal</th>
                        <th class="py-3 px-4">Keterangan Transaksi</th>
                        <th class="py-3 px-4">Tipe</th>
                        <th class="py-3 px-4">Kategori</th>
                        <th class="py-3 px-4">Nominal</th>
                        <th class="py-3 px-4 text-center">Aksi</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800" id="financeTableBody">
                    <tr>
                        <td class="py-3 px-4">12 Des 2026</td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Penjualan iPhone 18 Pro Max</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-emerald-100 text-emerald-700 font-bold text-[10px]">Pemasukan</span></td>
                        <td class="py-3 px-4">Penjualan HP</td>
                        <td class="py-3 px-4 font-extrabold text-emerald-600">+ Rp 21.999.000</td>
                        <td class="py-3 px-4 text-center"><button onclick="deleteFinanceRow(this)" class="text-red-500 font-semibold hover:underline">Hapus</button></td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4">01 Des 2026</td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Pembelian Stok iPhone Batch 1</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-red-100 text-red-700 font-bold text-[10px]">Pengeluaran</span></td>
                        <td class="py-3 px-4">Stok Barang</td>
                        <td class="py-3 px-4 font-extrabold text-red-500">- Rp 45.000.000</td>
                        <td class="py-3 px-4 text-center"><button onclick="deleteFinanceRow(this)" class="text-red-500 font-semibold hover:underline">Hapus</button></td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4">05 Des 2026</td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Sewa Toko Cabang Pusat</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-red-100 text-red-700 font-bold text-[10px]">Pengeluaran</span></td>
                        <td class="py-3 px-4">Operasional</td>
                        <td class="py-3 px-4 font-extrabold text-red-500">- Rp 5.000.000</td>
                        <td class="py-3 px-4 text-center"><button onclick="deleteFinanceRow(this)" class="text-red-500 font-semibold hover:underline">Hapus</button></td>
                    </tr>
                </tbody>
            </table>
        </div>
    </div>

    <!-- Modal Input Pemasukan / Pengeluaran -->
    <div id="financeModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm hidden flex items-center justify-center p-4">
        <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl max-w-lg w-full p-6 shadow-2xl space-y-6">
            <div class="flex justify-between items-center">
                <h3 class="font-extrabold text-slate-900 dark:text-white text-lg">Input Transaksi Kas & Keuangan</h3>
                <button onclick="closeFinanceModal()" class="p-2 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500">✕</button>
            </div>
            <form id="addFinanceForm" onsubmit="saveNewFinance(event)" class="space-y-4">
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Keterangan Transaksi</label>
                    <input type="text" id="finDesc" required placeholder="Contoh: Penjualan Samsung S26 Ultra" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                </div>
                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Tipe Transaksi</label>
                        <select id="finType" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                            <option value="Pemasukan">Pemasukan (+)</option>
                            <option value="Pengeluaran">Pengeluaran (-)</option>
                        </select>
                    </div>
                    <div>
                        <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Kategori</label>
                        <select id="finCategory" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                            <option value="Penjualan HP">Penjualan HP</option>
                            <option value="Stok Barang">Stok Barang</option>
                            <option value="Operasional">Operasional</option>
                            <option value="Marketing">Marketing</option>
                        </select>
                    </div>
                </div>
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Nominal (Rp)</label>
                    <input type="number" id="finAmount" required placeholder="18999000" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                </div>
                <button type="submit" class="w-full py-3.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs shadow-lg shadow-emerald-600/20 transition">Simpan Transaksi</button>
            </form>
        </div>
    </div>
</div>
`
