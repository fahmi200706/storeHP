package admin

var ProductsHTML = `
<div class="space-y-6">
    <div class="flex justify-between items-center">
        <div>
            <h3 class="font-extrabold text-slate-900 dark:text-white text-base">Manajemen Produk HP & Aksesoris</h3>
            <p class="text-xs text-slate-500">Kelola stok, harga, dan spesifikasi unit smartphone di toko.</p>
        </div>
        <button onclick="openProductModal()" class="px-5 py-2.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs transition shadow-md">+ Tambah Produk</button>
    </div>
    <div class="p-6 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
        <div class="overflow-x-auto">
            <table class="w-full text-left text-xs text-slate-600 dark:text-slate-300">
                <thead class="border-b border-slate-200 dark:border-slate-800 text-slate-400 uppercase text-[10px]">
                    <tr>
                        <th class="py-3 px-4">Foto</th>
                        <th class="py-3 px-4">Nama Produk</th>
                        <th class="py-3 px-4">Merek</th>
                        <th class="py-3 px-4">Kondisi</th>
                        <th class="py-3 px-4">Harga</th>
                        <th class="py-3 px-4">Stok</th>
                        <th class="py-3 px-4 text-center">Aksi</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 dark:divide-slate-800" id="productTableBody">
                    <tr>
                        <td class="py-3 px-4"><div class="w-10 h-10 bg-slate-100 dark:bg-slate-800 rounded-xl flex items-center justify-center p-1"><img src="/images/iPhone 18 Pro Max 512GB Glacial.png" class="w-full h-full object-contain"></div></td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">iPhone 18 Pro Max 512GB</td>
                        <td class="py-3 px-4">Apple</td>
                        <td class="py-3 px-4">Baru (BNIB)</td>
                        <td class="py-3 px-4 font-bold text-emerald-600">Rp 21.999.000</td>
                        <td class="py-3 px-4">15 Unit</td>
                        <td class="py-3 px-4 text-center space-x-2">
                            <button onclick="editProduct(this)" class="text-blue-500 hover:underline font-semibold">Edit</button>
                            <button onclick="deleteRow(this)" class="text-red-500 hover:underline font-semibold">Hapus</button>
                        </td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4"><div class="w-10 h-10 bg-slate-100 dark:bg-slate-800 rounded-xl flex items-center justify-center p-1"><img src="/images/Samsung Galaxy S26 Ultra, 512GB.png" class="w-full h-full object-contain"></div></td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Samsung Galaxy S26 Ultra</td>
                        <td class="py-3 px-4">Samsung</td>
                        <td class="py-3 px-4">Baru (BNIB)</td>
                        <td class="py-3 px-4 font-bold text-emerald-600">Rp 18.999.000</td>
                        <td class="py-3 px-4">12 Unit</td>
                        <td class="py-3 px-4 text-center space-x-2">
                            <button onclick="editProduct(this)" class="text-blue-500 hover:underline font-semibold">Edit</button>
                            <button onclick="deleteRow(this)" class="text-red-500 hover:underline font-semibold">Hapus</button>
                        </td>
                    </tr>
                    <tr>
                        <td class="py-3 px-4"><div class="w-10 h-10 bg-slate-100 dark:bg-slate-800 rounded-xl flex items-center justify-center p-1"><img src="/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png" class="w-full h-full object-contain"></div></td>
                        <td class="py-3 px-4 font-bold text-slate-900 dark:text-white">Xiaomi 18 Pro Velvet Red</td>
                        <td class="py-3 px-4">Xiaomi</td>
                        <td class="py-3 px-4">Baru (BNIB)</td>
                        <td class="py-3 px-4 font-bold text-emerald-600">Rp 11.999.000</td>
                        <td class="py-3 px-4">20 Unit</td>
                        <td class="py-3 px-4 text-center space-x-2">
                            <button onclick="editProduct(this)" class="text-blue-500 hover:underline font-semibold">Edit</button>
                            <button onclick="deleteRow(this)" class="text-red-500 hover:underline font-semibold">Hapus</button>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </div>

    <!-- Modal Tambah Produk -->
    <div id="productModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm hidden flex items-center justify-center p-4">
        <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl max-w-lg w-full p-6 shadow-2xl space-y-6 max-h-[90vh] overflow-y-auto">
            <div class="flex justify-between items-center">
                <h3 class="font-extrabold text-slate-900 dark:text-white text-lg">Tambah Produk Baru</h3>
                <button onclick="closeProductModal()" class="p-2 rounded-full hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500">✕</button>
            </div>
            <form id="addProductForm" onsubmit="saveNewProduct(event)" class="space-y-4">
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Nama Produk</label>
                    <input type="text" id="newProdName" required placeholder="Contoh: Vivo X100 Pro" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                </div>
                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Merek</label>
                        <select id="newProdBrand" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                            <option value="Apple">Apple</option>
                            <option value="Samsung">Samsung</option>
                            <option value="Xiaomi">Xiaomi</option>
                            <option value="OPPO">OPPO</option>
                            <option value="Vivo">Vivo</option>
                            <option value="Huawei">Huawei</option>
                            <option value="Tecno">Tecno</option>
                        </select>
                    </div>
                    <div>
                        <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Kondisi</label>
                        <select id="newProdCond" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                            <option value="Baru (BNIB)">Baru (BNIB)</option>
                            <option value="Second Mulus">Second Mulus</option>
                            <option value="Aksesoris">Aksesoris</option>
                        </select>
                    </div>
                </div>
                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Harga (Rp)</label>
                        <input type="number" id="newProdPrice" required placeholder="14999000" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                    </div>
                    <div>
                        <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Stok (Unit)</label>
                        <input type="number" id="newProdStock" required placeholder="10" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600">
                    </div>
                </div>
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Upload File Foto Produk</label>
                    <input type="file" id="newProdFile" accept="image/*" class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-700 dark:text-slate-300 file:mr-4 file:py-2 file:px-4 file:rounded-full file:border-0 file:text-xs file:font-semibold file:bg-emerald-50 file:text-emerald-700 hover:file:bg-emerald-100">
                    <p class="text-[10px] text-slate-400 mt-1">Format gambar: JPG, PNG, WEBP (Maks. 5MB)</p>
                </div>
                <div>
                    <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Deskripsi / Spesifikasi Lengkap</label>
                    <textarea id="newProdDesc" required rows="3" placeholder="Layar 6.8 inci AMOLED, Chipset terbaru, Kamera 108MP..." class="w-full bg-slate-100 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-2xl px-4 py-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:border-emerald-600"></textarea>
                </div>
                <button type="submit" class="w-full py-3.5 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs shadow-lg shadow-emerald-600/20 transition">Simpan Produk Baru</button>
            </form>
        </div>
    </div>
</div>
`
