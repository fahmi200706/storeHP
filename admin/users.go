package admin

var UsersHTML = `
<div class="space-y-6">
    <div>
        <h3 class="font-extrabold text-slate-900 dark:text-white text-base">Manajemen Pelanggan / Member Terdaftar</h3>
        <p class="text-xs text-slate-500">Daftar akun pelanggan yang terdaftar di aplikasi NexPhone Store.</p>
    </div>
    <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
        <div class="overflow-x-auto">
            <table class="w-full text-left text-xs text-slate-600 dark:text-slate-300">
                <thead class="border-b border-slate-200 dark:border-slate-800 text-slate-400 uppercase text-[10px]">
                    <tr>
                        <th class="py-3 px-4">ID</th>
                        <th class="py-3 px-4">Nama Pelanggan</th>
                        <th class="py-3 px-4">Email</th>
                        <th class="py-3 px-4">No. Telepon</th>
                        <th class="py-3 px-4">Role</th>
                        <th class="py-3 px-4 text-center">Aksi</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                    <tr>
                        <td class="py-3 px-4 font-bold">1</td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Admin Utama</td>
                        <td class="py-3 px-4">admin@nexphone.com</td>
                        <td class="py-3 px-4">081234567890</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-emerald-100 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-400 font-bold text-[10px]">Admin</span></td>
                        <td class="py-3 px-4 text-center"><button onclick="alert('Edit user')" class="text-blue-500 hover:underline">Edit</button></td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4 font-bold">2</td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Rizky Pratama</td>
                        <td class="py-3 px-4">customer@nexphone.com</td>
                        <td class="py-3 px-4">081298765432</td>
                        <td class="py-3 px-4"><span class="px-2.5 py-1 rounded-full bg-blue-100 dark:bg-blue-500/20 text-blue-700 dark:text-blue-400 font-bold text-[10px]">Customer</span></td>
                        <td class="py-3 px-4 text-center"><button onclick="alert('Edit user')" class="text-blue-500 hover:underline">Edit</button></td>
                    </tr>
                </tbody>
            </table>
        </div>
    </div>
</div>
`
