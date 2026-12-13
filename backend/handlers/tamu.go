package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/models"
)

// FetchTamu retrieves guest list filtered by idUser or returns all
func FetchTamu(idUser int64) ([]models.Tamu, error) {
	var rows *sql.Rows
	var err error

	if idUser > 0 {
		query := `SELECT id, id_user, nama_tamu, kategori, kontak, konfirmasi FROM tamu WHERE id_user = $1 ORDER BY id ASC`
		rows, err = database.DB.Query(query, idUser)
	} else {
		query := `SELECT id, id_user, nama_tamu, kategori, kontak, konfirmasi FROM tamu ORDER BY id ASC`
		rows, err = database.DB.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Tamu, 0)
	for rows.Next() {
		var item models.Tamu
		if err := rows.Scan(
			&item.ID,
			(*NullInt64)(&item.IDUser),
			(*NullStr)(&item.NamaTamu),
			(*NullStr)(&item.Kategori),
			(*NullStr)(&item.Kontak),
			(*NullStr)(&item.Konfirmasi),
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

// InsertTamu adds a new guest
func InsertTamu(item *models.Tamu) error {
	if item.ID == 0 {
		item.ID = time.Now().UnixMilli()
	}
	if item.Konfirmasi == "" {
		item.Konfirmasi = "Pending"
	}

	query := `INSERT INTO tamu (id, id_user, nama_tamu, kategori, kontak, konfirmasi) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := database.DB.Exec(query, item.ID, item.IDUser, item.NamaTamu, item.Kategori, item.Kontak, item.Konfirmasi)
	return err
}

// UpdateTamu updates guest details
func UpdateTamu(item *models.Tamu) error {
	query := `UPDATE tamu SET nama_tamu = $1, kategori = $2, kontak = $3, konfirmasi = $4 WHERE id = $5`
	res, err := database.DB.Exec(query, item.NamaTamu, item.Kategori, item.Kontak, item.Konfirmasi, item.ID)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Tamu dengan ID %d tidak ditemukan", item.ID)
	}
	return nil
}

// RemoveTamu deletes guest by ID
func RemoveTamu(id int64) error {
	query := `DELETE FROM tamu WHERE id = $1`
	res, err := database.DB.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Tamu dengan ID %d tidak ditemukan", id)
	}
	return nil
}

// HandleTamuREST handles REST endpoints for /api/tamu
func HandleTamuREST(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		idUser, _ := strconv.ParseInt(r.URL.Query().Get("id_user"), 10, 64)
		data, err := FetchTamu(idUser)
		if err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case http.MethodPost:
		var item models.Tamu
		if err := ParseJSON(r, &item); err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		if err := InsertTamu(&item); err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Tamu berhasil ditambahkan",
			Data:    item,
		})

	default:
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
	}
}
