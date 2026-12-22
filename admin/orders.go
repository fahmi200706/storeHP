package admin

var OrdersHTML = `
<div class="space-y-6">
    <div>
        <h3 class="font-extrabold text-slate-900 dark:text-white text-base">Manajemen Pesanan Masuk (WhatsApp Checkout)</h3>
        <p class="text-xs text-slate-500">Validasi dan pantau status transaksi yang masuk dari pelanggan.</p>
    </div>
    <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-4">
        <div class="overflow-x-auto">
            <table class="w-full text-left text-xs text-slate-600 dark:text-slate-300">
                <thead class="border-b border-slate-200 dark:border-slate-800 text-slate-400 uppercase text-[10px]">
                    <tr>
                        <th class="py-3 px-4">Kode Pesanan</th>
                        <th class="py-3 px-4">Nama Pemesan</th>
                        <th class="py-3 px-4">No. WhatsApp</th>
                        <th class="py-3 px-4">Total</th>
                        <th class="py-3 px-4">Metode Bayar</th>
                        <th class="py-3 px-4 text-center">Status</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                    <tr>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">#ORD-9021</td>
                        <td class="py-3 px-4">Rizky Pratama</td>
                        <td class="py-3 px-4">081298765432</td>
                        <td class="py-3 px-4 font-extrabold text-emerald-600">Rp 21.999.000</td>
                        <td class="py-3 px-4">COD (Bayar di Tempat)</td>
                        <td class="py-3 px-4 text-center"><span class="px-3 py-1 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-400 font-bold text-[10px]">Selesai</span></td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">#ORD-9020</td>
                        <td class="py-3 px-4">Siti Rahmawati</td>
                        <td class="py-3 px-4">081345678901</td>
                        <td class="py-3 px-4 font-extrabold text-emerald-600">Rp 18.999.000</td>
                        <td class="py-3 px-4">Transfer BCA</td>
                        <td class="py-3 px-4 text-center"><span class="px-3 py-1 rounded-full bg-amber-100 dark:bg-amber-500/20 text-amber-700 dark:text-amber-400 font-bold text-[10px]">Diproses</span></td>
                    </tr>
                </tbody>
            </table>
        </div>
    </div>
</div>
`
