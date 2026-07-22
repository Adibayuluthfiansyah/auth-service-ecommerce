### Scope Auth Service

### Authentication

Register
Login
Google Login (OAuth2 + OIDC)
Refresh Token
Logout
Logout All Device

### Password

Change Password (sudah login)
Forgot Password (lupa password)
Reset Password (via email)

### User

Get Profile
Update Profile

### Security

Email Verification
JWT
Refresh Token
bcrypt

### FLOW

User
│
▼
Klik "Lupa Password"
│
▼
Masukkan Email
│
▼
Backend cek email
│
▼
Generate Reset Token
│
▼
Simpan ke Database
│
▼
Kirim Email
│
▼
User klik link
│
▼
Backend validasi token
│
▼
Input Password Baru
│
▼
Hash Password
│
▼
Update Password
│
▼
Hapus Token

### API

POST /api/v1/auth/register

POST /api/v1/auth/login

GET  /api/v1/auth/google/login

GET  /api/v1/auth/google/callback

POST /api/v1/auth/refresh

POST /api/v1/auth/logout

POST /api/v1/auth/forgot-password

POST /api/v1/auth/reset-password

PUT  /api/v1/users/change-password
