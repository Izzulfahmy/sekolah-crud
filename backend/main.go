package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os" // <-- TAMBAHKAN INI
	"strconv"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

// Struct untuk model data Kelas
type Kelas struct {
	ID    int    `json:"id"`
	Nama  string `json:"nama"`
	Kelas string `json:"kelas"`
}

var db *sql.DB

func main() {
	// --- UBAH BAGIAN INI ---
	// Mengambil connection string dari environment variable "DATABASE_URL"
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}
	// --- AKHIR PERUBAHAN ---

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Cek koneksi ke database
	err = db.Ping()
	if err != nil {
		log.Fatal("Tidak dapat terhubung ke database:", err)
	}
	fmt.Println("Berhasil terhubung ke database!")

	r := mux.NewRouter()

	// Rute untuk API
	r.HandleFunc("/api/kelas", getKelas).Methods("GET")
	r.HandleFunc("/api/kelas/{id}", getDetailKelas).Methods("GET")
	r.HandleFunc("/api/kelas", createKelas).Methods("POST")
	r.HandleFunc("/api/kelas/{id}", updateKelas).Methods("PUT")
	r.HandleFunc("/api/kelas/{id}", deleteKelas).Methods("DELETE")

	// Menggunakan CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"}, // Nanti bisa disesuaikan dengan URL frontend Vercel
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders: []string{"Content-Type"},
	})
	handler := c.Handler(r)

	// Mengambil port dari environment variable, default ke 8000
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	fmt.Println("Server berjalan di port", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

// Handler untuk mengambil semua data kelas
func getKelas(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, nama, kelas FROM kelas ORDER BY id ASC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var daftarKelas []Kelas
	for rows.Next() {
		var k Kelas
		if err := rows.Scan(&k.ID, &k.Nama, &k.Kelas); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		daftarKelas = append(daftarKelas, k)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(daftarKelas)
}

// Handler untuk mengambil detail satu kelas
func getDetailKelas(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	var k Kelas
	err = db.QueryRow("SELECT id, nama, kelas FROM kelas WHERE id = $1", id).Scan(&k.ID, &k.Nama, &k.Kelas)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(k)
}

// Handler untuk membuat data kelas baru
func createKelas(w http.ResponseWriter, r *http.Request) {
	var k Kelas
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err := db.QueryRow("INSERT INTO kelas (nama, kelas) VALUES ($1, $2) RETURNING id", k.Nama, k.Kelas).Scan(&k.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(k)
}

// Handler untuk memperbarui data kelas
func updateKelas(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	var k Kelas
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE kelas SET nama = $1, kelas = $2 WHERE id = $3", k.Nama, k.Kelas, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	k.ID = id // Pastikan ID yang dikembalikan sesuai
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(k)
}

// Handler untuk menghapus data kelas
func deleteKelas(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("DELETE FROM kelas WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.NotFound(w, r)
		return
	}

	w.WriteHeader(http.StatusNoContent) // Berhasil dihapus
}
