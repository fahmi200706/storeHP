USE toko_hp;

-- Seed Kategori
INSERT INTO categories (id, name, slug) VALUES
(1, 'Apple', 'apple'),
(2, 'Samsung', 'samsung'),
(3, 'Xiaomi', 'xiaomi'),
(4, 'OPPO', 'oppo'),
(5, 'Vivo', 'vivo'),
(6, 'Aksesoris', 'aksesoris');

-- Seed User Demo (Admin & Customer)
INSERT INTO users (email, name, phone, password_hash, role) VALUES
('admin@nexphone.com', 'Admin Utama', '081234567890', '$2a$10$dummyhashpasswordstringdemo', 'admin'),
('customer@nexphone.com', 'Rizky Pratama', '081298765432', '$2a$10$dummyhashpasswordstringdemo', 'customer');

-- Seed Produk (Sesuai dengan gambar & katalog)
INSERT INTO products (category_id, name, brand, `condition`, price, original_price, warranty, sold_count, is_bestseller, is_recommended, stock, storage_spec, badge_text, image_url) VALUES
(1, 'iPhone 18 Pro Max 512GB Glacial', 'apple', 'baru', 21999000, 23999000, 'Garansi Resmi iBox 1 Tahun', 142, TRUE, TRUE, 15, '512GB', 'Baru (BNIB)', '/images/iPhone 18 Pro Max 512GB Glacial.png'),
(2, 'Samsung Galaxy S26 Ultra 512GB', 'samsung', 'baru', 18999000, 20999000, 'Garansi Resmi SEIN 1 Tahun', 98, TRUE, TRUE, 12, '512GB', 'Garansi Resmi', '/images/Samsung Galaxy S26 Ultra, 512GB.png'),
(3, 'Xiaomi 18 Pro 5G Velvet Red', 'xiaomi', 'baru', 11999000, 12999000, 'Garansi Resmi Xiaomi Indonesia', 84, TRUE, TRUE, 20, '512GB', 'Velvet Red', '/images/Xiaomi 18 Pro 5G 512GB 12GB RAM Velvet Red.png'),
(4, 'Oppo Find X10 12GB/256GB', 'oppo', 'baru', 12499000, 13499000, 'Garansi Resmi OPPO Indonesia', 72, FALSE, TRUE, 10, '256GB', 'Hasselblad', '/images/Oppo Find X10 12GB 256GB.png');

-- Seed Pengeluaran / Expenses
INSERT INTO expenses (title, category, amount, expense_date, notes) VALUES
('Pembelian Stok iPhone 18 Pro Max Batch 1', 'Stok Barang', 45000000.00, '2026-12-01', 'Kulakan unit langsung supplier'),
('Sewa Toko Cabang Pusat (Bulan Ini)', 'Operasional', 5000000.00, '2026-12-05', 'Pembayaran sewa ruko'),
('Biaya Iklan & Promosi Media Sosial', 'Marketing', 2500000.00, '2026-12-10', 'Ads Instagram & TikTok');
