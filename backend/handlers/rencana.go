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

// FetchRencana retrieves plans filtered by user ID or returns all if idUser is 0
func FetchRencana(idUser int64) ([]models.Rencana, error) {
	var rows *sql.Rows
	var err error

	if idUser > 0 {
		query := `SELECT id, id_user, tugas_rencana, tgl_deadline, status FROM rencana WHERE id_user = $1 ORDER BY id ASC`
		rows, err = database.DB.Query(query, idUser)
	} else {
		/* query := `SELECT id, id_user, tugas_rencana, tgl_deadline, status FROM rencana ORDER BY id ASC`
		rows, err = database.DB.Query(query) */
		fmt.Println("rencana tidak ditemukan")
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Rencana, 0)
	for rows.Next() {
		var item models.Rencana
		if err := rows.Scan(
			&item.ID,
			(*NullInt64)(&item.IDUser),
			(*NullStr)(&item.TugasRencana),
			(*NullStr)(&item.TglDeadline),
			(*NullStr)(&item.Status),
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, nil
}

// InsertRencana adds a new plan task
func InsertRencana(item *models.Rencana) error {
	if item.ID == 0 {
		item.ID = time.Now().UnixMilli()
	}
	if item.Status == "" {
		item.Status = "pending"
	}

	query := `INSERT INTO rencana (id, id_user, tugas_rencana, tgl_deadline, status) VALUES ($1, $2, $3, $4, $5)`
	_, err := database.DB.Exec(query, item.ID, item.IDUser, item.TugasRencana, item.TglDeadline, item.Status)
	return err
}

// UpdateRencanaStatus updates task status
func UpdateRencanaStatus(id int64, status string) error {
	query := `UPDATE rencana SET status = $1 WHERE id = $2`
	res, err := database.DB.Exec(query, status, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Rencana dengan ID %d tidak ditemukan", id)
	}
	return nil
}

// RemoveRencana deletes task by id
func RemoveRencana(id int64) error {
	query := `DELETE FROM rencana WHERE id = $1`
	res, err := database.DB.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Rencana dengan ID %d tidak ditemukan", id)
	}
	return nil
}

// HandleRencanaREST handles REST endpoints for /api/rencana
func HandleRencanaREST(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		idUser, _ := strconv.ParseInt(r.URL.Query().Get("id_user"), 10, 64)
		data, err := FetchRencana(idUser)
		if err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case http.MethodPost:
		var item models.Rencana
		if err := ParseJSON(r, &item); err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		if err := InsertRencana(&item); err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Message: "Rencana berhasil ditambahkan", Data: item})

	default:
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
	}
}
