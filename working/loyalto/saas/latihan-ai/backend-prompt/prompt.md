buatin fitur login berdasarkan database dibawah ini dengan structure folder yang sama dengan /home/aditya/working/loyalto/saas/saas-be-voucherengine-module

table users:
    - id UUID
    - username VARCHAR(25) NOT NULL UNIQUE
    - password_hash (100) NOT NULL
    - password_salt (100) NOT NULL
    - created_at TIMESTAMP DEFAULT NOW()

request payload:
    - username 
        -> minimal karakter 5
        -> maksimal karakter 10
    - password
        -> minimal karakter 10
        -> maksimal karakter 20
        -> harus mengandung minimal 1 kapital
        -> harus mengandung minimal 1 unique char
        -> harus mengandung minimal 1 angka
    - password confirmation
        -> harus sama dengan password

process:
    - username
        -> cek apakah username sudah ada di database apa belum, jika tidak ada kasih response buat register dulu
        -> jika username ada, maka cek passwordnya

response pasyload:
    - jika sukses, kasih 200 dan jwt nya
    - jika bad validation, kasih 400 dan message bagian mana yang bad validation
    - jika internal server error, kirim aja 500 dengan message internal server error

note:
    1. buatin mock data user, termasuk passsword hash and salt nya
    2. JWT pake standard yang biasanya golang pakai aja
    3. buatin unit testnya juga di bagian service, repositories, dan dari sisi API untuk mengujinya pakai curl