package notification

var NotificationHTML = `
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
                <div class="font-bold text-emerald-600">📦 Status Pengiriman</div>
                <p class="text-slate-500 text-[11px]">Pesanan Anda sedang dikirim oleh kurir menuju lokasi alamat tujuan.</p>
            </div>
            <div class="p-3 bg-slate-50 dark:bg-slate-950 rounded-2xl border border-slate-100 dark:border-slate-800 space-y-1">
                <div class="font-bold text-blue-600">💳 Pembayaran Berhasil</div>
                <p class="text-slate-500 text-[11px]">Transaksi Anda telah dikonfirmasi dan diverifikasi oleh admin.</p>
            </div>
        </div>
    </div>
</div>
`
