package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/models"
)

// FetchPengantin retrieves wedding profile by user ID or first profile
func FetchPengantin(idUser int64) (*models.Pengantin, error) {
	var item models.Pengantin
	var err error

	if idUser > 0 {
		query := `SELECT id, id_user, calon_pengantin_pria, calon_pengantin_wanita, tanggal_pernikahan, lokasi FROM pengantin WHERE id_user = $1 LIMIT 1`
		err = database.DB.QueryRow(query, idUser).Scan(
			&item.ID,
			(*NullInt64)(&item.IDUser),
			(*NullStr)(&item.CalonPengantinPria),
			(*NullStr)(&item.CalonPengantinWanita),
			(*NullStr)(&item.TanggalPernikahan),
			(*NullStr)(&item.Lokasi),
		)
	} else {
		query := `SELECT id, id_user, calon_pengantin_pria, calon_pengantin_wanita, tanggal_pernikahan, lokasi FROM pengantin LIMIT 1`
		err = database.DB.QueryRow(query).Scan(
			&item.ID,
			(*NullInt64)(&item.IDUser),
			(*NullStr)(&item.CalonPengantinPria),
			(*NullStr)(&item.CalonPengantinWanita),
			(*NullStr)(&item.TanggalPernikahan),
			(*NullStr)(&item.Lokasi),
		)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

// SavePengantin inserts or updates wedding profile per user
func SavePengantin(item *models.Pengantin) error {
	query := `INSERT INTO pengantin (id_user, calon_pengantin_pria, calon_pengantin_wanita, tanggal_pernikahan, lokasi, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (id_user) DO UPDATE 
		SET calon_pengantin_pria = EXCLUDED.calon_pengantin_pria,
		    calon_pengantin_wanita = EXCLUDED.calon_pengantin_wanita,
		    tanggal_pernikahan = EXCLUDED.tanggal_pernikahan,
		    lokasi = EXCLUDED.lokasi,
		    updated_at = NOW()
		RETURNING id`
	return database.DB.QueryRow(query, item.IDUser, item.CalonPengantinPria, item.CalonPengantinWanita, item.TanggalPernikahan, item.Lokasi).Scan(&item.ID)
}

// HandlePengantinREST handles REST endpoints for /api/pengantin
func HandlePengantinREST(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		idUser, _ := strconv.ParseInt(r.URL.Query().Get("id_user"), 10, 64)
		data, err := FetchPengantin(idUser)
		if err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case http.MethodPost, http.MethodPut:
		var item models.Pengantin
		if err := ParseJSON(r, &item); err != nil {
			SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		if err := SavePengantin(&item); err != nil {
			SendJSON(w, http.StatusInternalServerError, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Profil pengantin berhasil disimpan",
			Data:    item,
		})

	default:
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
	}
}
