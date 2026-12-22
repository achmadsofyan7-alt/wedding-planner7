package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"wedding-planner-backend/backend/models"
)

// Dispatcher handles Google Apps Script-compatible RPC calls (action parameter in JSON body)
func Dispatcher(w http.ResponseWriter, r *http.Request) {
	// If GET request, fallback to getRencana (matches Apps Script doGet behavior)
	if r.Method == http.MethodGet {
		action := r.URL.Query().Get("action")
		idUser := ParseInt64(r.URL.Query().Get("id_user"))

		switch action {
		case "getTransaksi":
			data, err := FetchTransaksi(idUser)
			if err != nil {
				SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
				return
			}
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})
		case "getTamu":
			data, err := FetchTamu(idUser)
			if err != nil {
				SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
				return
			}
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})
		case "getPengantin", "getAkun":
			data, err := FetchPengantin(idUser)
			if err != nil {
				SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
				return
			}
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})
		default: // default doGet in Apps Script was getRencana
			data, err := FetchRencana(idUser)
			if err != nil {
				SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
				return
			}
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})
		}
		return
	}

	if r.Method != http.MethodPost {
		SendJSON(w, http.StatusMethodNotAllowed, models.APIResponse{Status: "error", Message: "Method not allowed"})
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: "Failed to read request body"})
		return
	}
	defer r.Body.Close()

	var payload map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		SendJSON(w, http.StatusBadRequest, models.APIResponse{Status: "error", Message: "Invalid JSON: " + err.Error()})
		return
	}

	action, _ := payload["action"].(string)
	if IsSavingsAction(action) {
		HandleSavingsAction(w, action, payload)
		return
	}

	switch action {
	// ================= AUTH =================
	case "login":
		username, _ := payload["username"].(string)
		password, _ := payload["password"].(string)

		user, token, err := Authenticate(username, password)
		if err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{
				Status:  "error",
				Message: err.Error(),
			})
			return
		}
		sendAuthSuccess(w, "", user, token)

	case "register":
		name, _ := payload["name"].(string)
		username, _ := payload["username"].(string)
		password, _ := payload["password"].(string)

		user, token, err := RegisterUser(name, username, password)
		if err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{
				Status:  "error",
				Message: err.Error(),
			})
			return
		}
		sendAuthSuccess(w, "Akun berhasil dibuat", user, token)

	// ================= RENCANA =================
	case "getRencana":
		idUser := ParseInt64(payload["id_user"])
		data, err := FetchRencana(idUser)
		if err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case "addRencana":
		tugas, _ := payload["TugasRencana"].(string)
		if tugas == "" {
			tugas, _ = payload["tugas_rencana"].(string)
		}
		tgl, _ := payload["tgl_deadline"].(string)
		idUser := ParseInt64(payload["id_user"])

		item := models.Rencana{
			IDUser:       idUser,
			TugasRencana: strings.TrimSpace(tugas),
			TglDeadline:  strings.TrimSpace(tgl),
			Status:       "pending",
		}
		if err := InsertRencana(&item); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Rencana berhasil ditambahkan",
			Data:    item,
		})

	case "updateStatusRencana":
		id := ParseInt64(payload["id"])
		status, _ := payload["status"].(string)
		if err := UpdateRencanaStatus(id, status); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Status rencana berhasil diupdate",
		})

	case "deleteRencana":
		id := ParseInt64(payload["id"])
		if err := RemoveRencana(id); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Rencana berhasil dihapus",
		})

	// ================= TRANSAKSI =================
	case "getTransaksi":
		idUser := ParseInt64(payload["id_user"])
		data, err := FetchTransaksi(idUser)
		if err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case "addTransaksi":
		idUser := ParseInt64(payload["id_user"])
		if idUser > 0 {
			if err := ensureBudgetDefaults(idUser); err != nil {
				SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
				return
			}
		}
		tgl, _ := payload["tanggal"].(string)
		ket, _ := payload["Keterangan"].(string)
		if ket == "" {
			ket, _ = payload["keterangan"].(string)
		}
		kat, _ := payload["Kategori"].(string)
		if kat == "" {
			kat, _ = payload["kategori"].(string)
		}
		kd := ParseFloat64(payload["Kredit_Debit"])

		item := models.Transaksi{
			IDUser:      idUser,
			Tanggal:     strings.TrimSpace(tgl),
			Keterangan:  strings.TrimSpace(ket),
			Kategori:    strings.TrimSpace(kat),
			KreditDebit: kd,
		}
		if err := InsertTransaksi(&item); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Transaksi berhasil ditambahkan",
			Data:    item,
		})

	case "updateTransaksi":
		idTransaksi := ParseInt64(payload["id_transaksi"])
		tgl, _ := payload["tanggal"].(string)
		ket, _ := payload["Keterangan"].(string)
		if ket == "" {
			ket, _ = payload["keterangan"].(string)
		}
		kat, _ := payload["Kategori"].(string)
		if kat == "" {
			kat, _ = payload["kategori"].(string)
		}
		kd := ParseFloat64(payload["Kredit_Debit"])

		item := models.Transaksi{
			IDTransaksi: idTransaksi,
			Tanggal:     strings.TrimSpace(tgl),
			Keterangan:  strings.TrimSpace(ket),
			Kategori:    strings.TrimSpace(kat),
			KreditDebit: kd,
		}
		if err := UpdateTransaksi(&item); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Transaksi berhasil diupdate",
		})

	case "deleteTransaksi":
		idTransaksi := ParseInt64(payload["id_transaksi"])
		if err := RemoveTransaksi(idTransaksi); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Transaksi berhasil dihapus",
		})

	// ================= TAMU =================
	case "getTamu":
		idUser := ParseInt64(payload["id_user"])
		data, err := FetchTamu(idUser)
		if err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case "addTamu":
		idUser := ParseInt64(payload["id_user"])
		nama, _ := payload["nama_tamu"].(string)
		kat, _ := payload["kategori"].(string)
		kontak := fmt.Sprintf("%v", payload["kontak"])
		if payload["kontak"] == nil {
			kontak = ""
		}
		kontak = strings.TrimPrefix(kontak, "'")
		konf, _ := payload["konfirmasi"].(string)
		if konf == "" {
			konf = "Pending"
		}

		item := models.Tamu{
			IDUser:     idUser,
			NamaTamu:   strings.TrimSpace(nama),
			Kategori:   strings.TrimSpace(kat),
			Kontak:     strings.TrimSpace(kontak),
			Konfirmasi: strings.TrimSpace(konf),
		}
		if err := InsertTamu(&item); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Tamu berhasil ditambahkan",
			Data:    item,
		})

	case "updateTamu":
		id := ParseInt64(payload["id"])
		nama, _ := payload["nama_tamu"].(string)
		kat, _ := payload["kategori"].(string)
		kontak := fmt.Sprintf("%v", payload["kontak"])
		if payload["kontak"] == nil {
			kontak = ""
		}
		kontak = strings.TrimPrefix(kontak, "'")
		konf, _ := payload["konfirmasi"].(string)

		item := models.Tamu{
			ID:         id,
			NamaTamu:   strings.TrimSpace(nama),
			Kategori:   strings.TrimSpace(kat),
			Kontak:     strings.TrimSpace(kontak),
			Konfirmasi: strings.TrimSpace(konf),
		}
		if err := UpdateTamu(&item); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Data tamu berhasil diupdate",
		})

	case "deleteTamu":
		id := ParseInt64(payload["id"])
		if err := RemoveTamu(id); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Tamu berhasil dihapus",
		})

	// ================= PENGANTIN / AKUN =================
	case "getPengantin", "getAkun":
		idUser := ParseInt64(payload["id_user"])
		data, err := FetchPengantin(idUser)
		if err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{Status: "success", Data: data})

	case "savePengantin", "saveAkun", "updatePengantin":
		idUser := ParseInt64(payload["id_user"])
		pria, _ := payload["calon_pengantin_pria"].(string)
		wanita, _ := payload["calon_pengantin_wanita"].(string)
		tgl, _ := payload["tanggal_pernikahan"].(string)
		lokasi, _ := payload["Lokasi"].(string)
		if lokasi == "" {
			lokasi, _ = payload["lokasi"].(string)
		}

		item := models.Pengantin{
			IDUser:               idUser,
			CalonPengantinPria:   strings.TrimSpace(pria),
			CalonPengantinWanita: strings.TrimSpace(wanita),
			TanggalPernikahan:    strings.TrimSpace(tgl),
			Lokasi:               strings.TrimSpace(lokasi),
		}
		if err := SavePengantin(&item); err != nil {
			SendJSON(w, http.StatusOK, models.APIResponse{Status: "error", Message: err.Error()})
			return
		}
		SendJSON(w, http.StatusOK, models.APIResponse{
			Status:  "success",
			Message: "Profil pengantin berhasil disimpan",
			Data:    item,
		})

	default:
		SendJSON(w, http.StatusBadRequest, models.APIResponse{
			Status:  "error",
			Message: fmt.Sprintf("Action '%s' tidak dikenali", action),
		})
	}
}

func sendAuthSuccess(w http.ResponseWriter, message string, user *models.User, token string) {
	SendJSON(w, http.StatusOK, models.APIResponse{
		Status:  "success",
		Message: message,
		Token:   token,
		User: map[string]interface{}{
			"id_user":  user.IDUser,
			"name":     user.Name,
			"role":     user.Role,
			"username": user.Username,
		},
	})
}
