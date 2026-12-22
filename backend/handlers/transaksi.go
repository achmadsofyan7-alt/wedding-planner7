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

// FetchTransaksi retrieves transactions filtered by idUser or returns all
func FetchTransaksi(idUser int64) ([]models.Transaksi, error) {
	var rows *sql.Rows
	var err error

	if idUser > 0 {
		query := `SELECT id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit FROM transaksi WHERE id_user = $1 ORDER BY id_transaksi ASC`
		rows, err = database.DB.Query(query, idUser)
	} else {
		query := `SELECT id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit FROM transaksi ORDER BY id_transaksi ASC`
		rows, err = database.DB.Query(query)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Transaksi, 0)
	for rows.Next() {
		var item models.Transaksi
		if err := rows.Scan(
			&item.IDTransaksi,
			(*NullInt64)(&item.IDUser),
			(*NullStr)(&item.Tanggal),
			(*NullStr)(&item.Keterangan),
			(*NullStr)(&item.Kategori),
			(*NullFloat64)(&item.KreditDebit),
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

// InsertTransaksi adds a new transaction record
func InsertTransaksi(item *models.Transaksi) error {
	if item.IDTransaksi == 0 {
		item.IDTransaksi = time.Now().UnixMilli()
	}
	var targetID interface{}
	if item.TargetID != nil && *item.TargetID > 0 {
		targetID = *item.TargetID
	}

	query := `INSERT INTO transaksi (id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit, target_id)
		VALUES ($1, $2, $3, $4, $5, $6, COALESCE($7::bigint,
			(SELECT id FROM savings_targets WHERE id_user=$2 AND LOWER(name)='lamaran' ORDER BY id ASC LIMIT 1),
			(SELECT id FROM savings_targets WHERE id_user=$2 ORDER BY id ASC LIMIT 1)))`
	_, err := database.DB.Exec(query, item.IDTransaksi, item.IDUser, item.Tanggal, item.Keterangan, item.Kategori, item.KreditDebit, targetID)
	return err
}

// UpdateTransaksi updates an existing transaction
func UpdateTransaksi(item *models.Transaksi) error {
	var targetID interface{}
	if item.TargetID != nil && *item.TargetID > 0 {
		targetID = *item.TargetID
	}
	query := `UPDATE transaksi SET tanggal = $1, keterangan = $2, kategori = $3, kredit_debit = $4, target_id = COALESCE($5::bigint, target_id) WHERE id_transaksi = $6`
	res, err := database.DB.Exec(query, item.Tanggal, item.Keterangan, item.Kategori, item.KreditDebit, targetID, item.IDTransaksi)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Transaksi dengan ID %d tidak ditemukan", item.IDTransaksi)
	}
	return nil
}

// RemoveTransaksi deletes a transaction by ID
func RemoveTransaksi(idTransaksi int64) error {
	query := `DELETE FROM transaksi WHERE id_transaksi = $1`
	res, err := database.DB.Exec(query, idTransaksi)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Transaksi dengan ID %d tidak ditemukan", idTransaksi)
	}
	return nil
}

// HandleTransaksiREST handles REST endpoints for /api/transaksi
func HandleTransaksiREST(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		idUser, _ := strconv.ParseInt(r.URL.Query().Get("id_user"), 10, 64)
		data, err := FetchTransaksi(idUser)
		if err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case http.MethodPost:
		var item models.Transaksi
		if err := ParseJSON(r, &item); err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		if err := InsertTransaksi(&item); err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Transaksi berhasil ditambahkan",
			Data:    item,
		})

	default:
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
	}
}
