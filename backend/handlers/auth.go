package handlers

import (
	"crypto/md5"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/models"

	"golang.org/x/crypto/bcrypt"
)

// LoginRequest merepresentasikan payload permintaan login pengguna dari frontend.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ComputeMD5 menghitung hash MD5 32 karakter hexadecimal dari teks input.
func ComputeMD5(text string) string {
	hasher := md5.New()
	hasher.Write([]byte(text))
	return hex.EncodeToString(hasher.Sum(nil))
}

// verifyPassword menguji keabsahan password input terhadap hash atau password yang tersimpan di database.
// Mendukung:
// 1. Hash MD5 langsung dari frontend login page (32 karakter hex)
// 2. Hash MD5 yang dihitung dari input teks mentah (misal jika API diakses langsung via cURL)
// 3. Hash bcrypt (kompatibilitas historis)
// 4. Plain-text fallback (kompatibilitas migrasi awal)
func verifyPassword(inputPassword, storedPassword string) bool {
	cleanInput := strings.TrimSpace(inputPassword)
	cleanStored := strings.TrimSpace(storedPassword)

	// 1. Input dari frontend sudah berupa hash MD5, cocokkan langsung dengan database (case-insensitive)
	if strings.EqualFold(cleanInput, cleanStored) {
		return true
	}

	// 2. Input teks mentah di-hash MD5 lalu dicocokkan dengan hash tersimpan di database
	if strings.EqualFold(ComputeMD5(cleanInput), cleanStored) {
		return true
	}

	// 3. Cek hash bcrypt jika database masih menyimpan hash bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(cleanStored), []byte(cleanInput)); err == nil {
		return true
	}

	// 4. Fallback jika database masih menyimpan password teks mentah dan input berupa hash MD5
	if strings.EqualFold(ComputeMD5(cleanStored), cleanInput) {
		return true
	}

	return false
}

// Authenticate memverifikasi kredensial username & password serta menerbitkan token sesi pengguna.
func Authenticate(username, password string) (*models.User, string, error) {
	cleanUsername := strings.TrimSpace(username)
	cleanPassword := strings.TrimSpace(password)

	if cleanUsername == "" || cleanPassword == "" {
		return nil, "", fmt.Errorf("username dan password wajib diisi")
	}

	var user models.User
	var storedPassword string

	query := `SELECT id_user, username, password, name, role FROM users WHERE LOWER(username) = LOWER($1) LIMIT 1`
	err := database.DB.QueryRow(query, cleanUsername).Scan(
		&user.IDUser,
		(*NullStr)(&user.Username),
		(*NullStr)(&storedPassword),
		(*NullStr)(&user.Name),
		(*NullStr)(&user.Role),
	)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("[AUTH_LOGIN] Percobaan login gagal: user '%s' tidak ditemukan", cleanUsername)
			return nil, "", fmt.Errorf("Username atau Password salah!")
		}
		return nil, "", fmt.Errorf("gagal query akun pengguna (%s) dari database: %w", cleanUsername, err)
	}

	if !verifyPassword(cleanPassword, storedPassword) {
		log.Printf("[AUTH_LOGIN] Percobaan login gagal: password tidak cocok untuk user '%s'", cleanUsername)
		return nil, "", fmt.Errorf("Username atau Password salah!")
	}

	// Generate simple base64 token yang kompatibel dengan sesi frontend
	tokenRaw := fmt.Sprintf("%s:%d", user.Username, time.Now().UnixMilli())
	token := base64.StdEncoding.EncodeToString([]byte(tokenRaw))

	return &user, token, nil
}

// HandleLoginREST menangani REST endpoint POST /api/auth/login.
func HandleLoginREST(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	var req LoginRequest
	if err := ParseJSON(r, &req); err != nil {
		SendJSON(w, http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: "Format payload request login tidak valid: " + err.Error(),
		})
		return
	}

	user, token, err := Authenticate(req.Username, req.Password)
	if err != nil {
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	SendJSON(w, http.StatusOK, models.APIResponse{
		Status: "success",
		Token:  token,
		User:   user,
	})
}
