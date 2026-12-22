package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/models"
)

func IsSavingsAction(action string) bool {
	switch action {
	case "get_savings_summary", "list_savings_transactions", "create_savings_transaction", "update_savings_transaction", "delete_savings_transaction",
		"list_targets", "create_target", "update_target", "delete_target", "create_target_item", "update_target_item", "delete_target_item",
		"create_contribution", "update_contribution", "delete_contribution",
		"list_budget_events",
		"create_budget_event", "update_budget_event", "delete_budget_event",
		"create_budget_sub_event", "update_budget_sub_event", "delete_budget_sub_event",
		"create_budget_group", "update_budget_group", "delete_budget_group",
		"create_budget_item", "update_budget_item", "delete_budget_item",
		"create_budget_payment", "update_budget_payment", "delete_budget_payment":
		return true
	default:
		return false
	}
}

func HandleSavingsAction(w http.ResponseWriter, action string, payload map[string]interface{}) {
	if database.DB == nil {
		SendJSON(w, http.StatusServiceUnavailable, models.APIResponse{Status: "error", Message: "Database belum tersedia."})
		return
	}

	var data interface{}
	var err error
	status := http.StatusOK
	switch action {
	case "get_savings_summary":
		data, err = getSavingsSummary(payload)
	case "list_savings_transactions":
		data, err = listSavingsTransactions(payload)
	case "create_savings_transaction":
		data, err = saveSavingsTransaction(payload, false)
	case "update_savings_transaction":
		data, err = saveSavingsTransaction(payload, true)
	case "delete_savings_transaction":
		data, err = deleteSavingsTransaction(payload)
	case "list_targets":
		data, err = listSavingsTargets(payload)
	case "create_target":
		data, err = saveSavingsTarget(payload, false)
	case "update_target":
		data, err = saveSavingsTarget(payload, true)
	case "delete_target":
		data, err = deleteSavingsTarget(payload)
	case "create_target_item":
		data, err = saveSavingsItem(payload, false)
	case "update_target_item":
		data, err = saveSavingsItem(payload, true)
	case "delete_target_item":
		data, err = deleteSavingsItem(payload)
	case "create_contribution":
		data, err = saveSavingsContribution(payload, false)
	case "update_contribution":
		data, err = saveSavingsContribution(payload, true)
	case "delete_contribution":
		data, err = deleteSavingsContribution(payload)
	case "list_budget_events":
		data, err = listBudgetEvents(ParseInt64(payload["id_user"]))
	case "create_budget_event":
		data, err = saveBudgetEvent(payload, false)
	case "update_budget_event":
		data, err = saveBudgetEvent(payload, true)
	case "delete_budget_event":
		data, err = deleteBudgetEvent(payload)
	case "create_budget_sub_event":
		data, err = saveBudgetSubEvent(payload, false)
	case "update_budget_sub_event":
		data, err = saveBudgetSubEvent(payload, true)
	case "delete_budget_sub_event":
		data, err = deleteBudgetSubEvent(payload)
	case "create_budget_group":
		data, err = saveBudgetGroup(payload, false)
	case "update_budget_group":
		data, err = saveBudgetGroup(payload, true)
	case "delete_budget_group":
		data, err = deleteBudgetGroup(payload)
	case "create_budget_item":
		data, err = saveBudgetItem(payload, false)
	case "update_budget_item":
		data, err = saveBudgetItem(payload, true)
	case "delete_budget_item":
		data, err = deleteBudgetItem(payload)
	case "create_budget_payment":
		data, err = saveBudgetPayment(payload, false)
	case "update_budget_payment":
		data, err = saveBudgetPayment(payload, true)
	case "delete_budget_payment":
		data, err = deleteBudgetPayment(payload)
	}

	if err != nil {
		status = http.StatusBadRequest
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				err = fmt.Errorf("Nama target sudah digunakan. Pilih nama lain.")
			case "23503":
				err = fmt.Errorf("Data masih memiliki relasi atau target/pos tidak ditemukan.")
			default:
				status = http.StatusInternalServerError
				err = fmt.Errorf("Data tabungan belum dapat diproses.")
			}
		}
		if strings.Contains(strings.ToLower(err.Error()), "tidak dapat dihapus") || strings.Contains(strings.ToLower(err.Error()), "masih memiliki") {
			status = http.StatusConflict
		}
		SendJSON(w, status, models.APIResponse{Status: "error", Message: err.Error()})
		return
	}
	SendJSON(w, status, models.APIResponse{Status: "success", Data: data})
}

func parseSavingsTargetScope(value interface{}) (int64, error) {
	if value == nil {
		return 0, nil
	}
	if text, ok := value.(string); ok {
		text = strings.ToLower(strings.TrimSpace(text))
		if text == "" || text == "all" || text == "null" {
			return 0, nil
		}
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("Target tabungan tidak valid.")
		}
		if id < 0 {
			return 0, fmt.Errorf("Target tabungan tidak valid.")
		}
		return id, nil
	}
	id := ParseInt64(value)
	if id < 0 {
		return 0, fmt.Errorf("Target tabungan tidak valid.")
	}
	return id, nil
}

func computeSavingsSummary(idUser, targetID int64) (map[string]interface{}, error) {
	var totalMasukValue, totalKeluarValue, vianMasukValue, vianKeluarValue, vioMasukValue, vioKeluarValue float64
	err := database.DB.QueryRow(`SELECT
		COALESCE(SUM(CASE WHEN kredit_debit > 0 THEN kredit_debit ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kredit_debit < 0 THEN -kredit_debit ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kredit_debit > 0 AND owner = 'vian' THEN kredit_debit ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kredit_debit < 0 AND owner = 'vian' THEN -kredit_debit WHEN kredit_debit < 0 AND owner = 'split_50_50' THEN FLOOR(-kredit_debit / 2) ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kredit_debit > 0 AND owner = 'vio' THEN kredit_debit ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN kredit_debit < 0 AND owner = 'vio' THEN -kredit_debit WHEN kredit_debit < 0 AND owner = 'split_50_50' THEN CEIL(-kredit_debit / 2) ELSE 0 END),0)
		FROM transaksi
		WHERE id_user=$1 AND ($2::bigint = 0 OR target_id=$2)`, idUser, targetID).Scan(&totalMasukValue, &totalKeluarValue, &vianMasukValue, &vianKeluarValue, &vioMasukValue, &vioKeluarValue)
	if err != nil {
		return nil, err
	}
	totalMasuk, totalKeluar := int64(totalMasukValue), int64(totalKeluarValue)
	vianMasuk, vianKeluar := int64(vianMasukValue), int64(vianKeluarValue)
	vioMasuk, vioKeluar := int64(vioMasukValue), int64(vioKeluarValue)

	var targetTotal, totalActualBudget int64
	if err := database.DB.QueryRow(`SELECT COALESCE(SUM(bi.total_price),0)
		FROM budget_items bi
		JOIN budget_groups bg ON bg.id=bi.group_id
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE t.id_user=$1 AND ($2::bigint = 0 OR t.id=$2)`, idUser, targetID).Scan(&targetTotal); err != nil {
		return nil, err
	}
	if err := database.DB.QueryRow(`SELECT COALESCE(SUM(p.amount),0)
		FROM budget_item_payments p
		JOIN budget_items bi ON bi.id=p.item_id
		JOIN budget_groups bg ON bg.id=bi.group_id
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE t.id_user=$1 AND ($2::bigint = 0 OR t.id=$2)`, idUser, targetID).Scan(&totalActualBudget); err != nil {
		return nil, err
	}
	return savingsSummaryTotals(vianMasuk, vianKeluar, vioMasuk, vioKeluar, totalMasuk, totalKeluar, targetTotal, totalActualBudget), nil
}

func listSavingsSummariesByTarget(idUser int64) ([]map[string]interface{}, error) {
	rows, err := database.DB.Query(`SELECT id,name,description,is_default FROM savings_targets WHERE id_user=$1 ORDER BY is_default DESC,id ASC`, idUser)
	if err != nil {
		return nil, err
	}
	type targetRow struct {
		id                int64
		name, description string
		isDefault         bool
	}
	targets := make([]targetRow, 0)
	for rows.Next() {
		var row targetRow
		if err := rows.Scan(&row.id, &row.name, &row.description, &row.isDefault); err != nil {
			rows.Close()
			return nil, err
		}
		targets = append(targets, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	result := make([]map[string]interface{}, 0, len(targets))
	for _, target := range targets {
		summary, err := computeSavingsSummary(idUser, target.id)
		if err != nil {
			return nil, err
		}
		summary["target_id"] = target.id
		summary["name"] = target.name
		summary["description"] = target.description
		summary["is_default"] = target.isDefault
		result = append(result, summary)
	}
	return result, nil
}

func getSavingsSummary(payload map[string]interface{}) (map[string]interface{}, error) {
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return nil, fmt.Errorf("Akun pengguna tidak valid.")
	}
	if err := ensureBudgetDefaults(idUser); err != nil {
		return nil, err
	}
	targetID, err := parseSavingsTargetScope(payload["target_id"])
	if err != nil {
		return nil, err
	}
	if targetID > 0 {
		var exists int64
		if err := database.DB.QueryRow(`SELECT id FROM savings_targets WHERE id=$1 AND id_user=$2`, targetID, idUser).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("Target tabungan tidak ditemukan.")
			}
			return nil, err
		}
	}
	summary, err := computeSavingsSummary(idUser, targetID)
	if err != nil {
		return nil, err
	}
	if targetID > 0 {
		summary["target_id"] = targetID
	} else {
		summary["target_id"] = nil
	}
	byTarget, err := listSavingsSummariesByTarget(idUser)
	if err != nil {
		return nil, err
	}
	summary["by_target"] = byTarget
	return summary, nil
}

func savingsSummaryTotals(vianMasuk, vianKeluar, vioMasuk, vioKeluar, totalMasuk, totalKeluar, targetTotal, actualBudget int64) map[string]interface{} {
	vianSaldo := vianMasuk - vianKeluar
	vioSaldo := vioMasuk - vioKeluar
	totalSaldoGabungan := vianSaldo + vioSaldo
	totalCollected := totalSaldoGabungan + actualBudget
	percentage := int64(0)
	if targetTotal > 0 && totalCollected > 0 {
		percentage = int64(math.Round(float64(totalCollected) / float64(targetTotal) * 100))
		if percentage > 100 {
			percentage = 100
		}
	}
	return map[string]interface{}{
		"vian":                 map[string]int64{"masuk": vianMasuk, "keluar": vianKeluar, "saldo": vianSaldo},
		"vio":                  map[string]int64{"masuk": vioMasuk, "keluar": vioKeluar, "saldo": vioSaldo},
		"total_saldo_gabungan": totalSaldoGabungan,
		"total_masuk":          totalMasuk,
		"total_keluar":         totalKeluar,
		"total_target":         targetTotal,
		"total_actual_budget":  actualBudget,
		"total_terkumpul":      totalCollected,
		"persentase_tercapai":  percentage,
		"sisa_kebutuhan":       maxInt64(0, targetTotal-totalCollected),
	}
}

func listSavingsTransactions(payload map[string]interface{}) ([]models.Transaksi, error) {
	idUser := ParseInt64(payload["id_user"])
	if idUser > 0 {
		if err := ensureBudgetDefaults(idUser); err != nil {
			return nil, err
		}
	}
	query := `SELECT id_transaksi, id_user, tanggal, keterangan, kategori, kredit_debit, owner, category_scope, target_id FROM transaksi WHERE 1=1`
	args := []interface{}{}
	add := func(fragment string, value interface{}) {
		args = append(args, value)
		query += fmt.Sprintf(" AND %s $%d", fragment, len(args))
	}
	add("id_user =", idUser)
	if scopeID, err := parseSavingsTargetScope(payload["target_id"]); err != nil {
		return nil, err
	} else if scopeID > 0 {
		add("target_id =", scopeID)
	}
	if date := stringValue(payload["startDate"]); date != "" {
		add("tanggal >=", date)
	}
	if date := stringValue(payload["endDate"]); date != "" {
		add("tanggal <=", date)
	}
	if owner := stringValue(payload["owner"]); owner != "" && owner != "all" {
		add("owner =", owner)
	}
	if kind := stringValue(payload["type"]); kind == "masuk" {
		query += " AND kredit_debit > 0"
	} else if kind == "keluar" {
		query += " AND kredit_debit < 0"
	}
	if category := stringValue(payload["category"]); category != "" && category != "all" {
		if category == budgetPaymentScope {
			add("category_scope =", budgetPaymentScope)
		} else {
			add("kategori =", category)
		}
	}
	if search := strings.TrimSpace(stringValue(payload["search"])); search != "" {
		add("keterangan ILIKE", "%"+search+"%")
	}
	query += " ORDER BY tanggal DESC, id_transaksi DESC"
	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]models.Transaksi, 0)
	for rows.Next() {
		var item models.Transaksi
		var targetID sql.NullInt64
		if err := rows.Scan(&item.IDTransaksi, (*NullInt64)(&item.IDUser), &item.Tanggal, &item.Keterangan, (*NullStr)(&item.Kategori), &item.KreditDebit, &item.Owner, &item.CategoryScope, &targetID); err != nil {
			return nil, err
		}
		if targetID.Valid {
			id := targetID.Int64
			item.TargetID = &id
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func parseSavingsTransaction(payload map[string]interface{}, update bool) (models.Transaksi, error) {
	item := models.Transaksi{
		IDTransaksi:   ParseInt64(payload["id_transaksi"]),
		IDUser:        ParseInt64(payload["id_user"]),
		Tanggal:       strings.TrimSpace(stringValue(payload["tanggal"])),
		Keterangan:    strings.TrimSpace(stringValue(payload["keterangan"])),
		Kategori:      strings.TrimSpace(stringValue(payload["kategori"])),
		Owner:         stringValue(payload["owner"]),
		CategoryScope: stringValue(payload["category_scope"]),
	}
	// Accept existing capitalized frontend keys as well as the RPC aliases.
	if item.Keterangan == "" {
		item.Keterangan = strings.TrimSpace(stringValue(payload["Keterangan"]))
	}
	if item.Kategori == "" {
		item.Kategori = strings.TrimSpace(stringValue(payload["Kategori"]))
	}
	amount, amountErr := savingsInteger(payload["amount"])
	kind := stringValue(payload["type"])
	if amountErr != nil || amount <= 0 || item.Keterangan == "" || !validSavingsDate(item.Tanggal) || (kind != "masuk" && kind != "keluar") {
		return item, fmt.Errorf("Isi keterangan, tanggal, tipe, dan nominal lebih dari nol.")
	}
	targetID := ParseInt64(payload["target_id"])
	if targetID <= 0 {
		return item, fmt.Errorf("Target tabungan wajib dipilih.")
	}
	item.TargetID = &targetID
	if item.Owner != "vian" && item.Owner != "vio" && item.Owner != "split_50_50" {
		return item, fmt.Errorf("Pemilik transaksi tidak valid.")
	}
	if kind == "masuk" && item.Owner == "split_50_50" {
		return item, fmt.Errorf("Transaksi Masuk hanya dapat dimiliki Vian atau Vio.")
	}
	if kind == "masuk" {
		item.KreditDebit = float64(amount)
		item.CategoryScope = "umum"
		item.Kategori = "Umum"
	} else {
		item.KreditDebit = -float64(amount)
		item.CategoryScope = "luar_target"
		item.Kategori = "Luar Target"
	}
	if update && item.IDTransaksi <= 0 {
		return item, fmt.Errorf("Transaksi tidak ditemukan.")
	}
	if !update {
		item.IDTransaksi = time.Now().UnixMilli()
	}
	return item, nil
}

func saveSavingsTransaction(payload map[string]interface{}, update bool) (models.Transaksi, error) {
	item, err := parseSavingsTransaction(payload, update)
	if err != nil {
		return item, err
	}
	if item.IDUser <= 0 {
		return item, fmt.Errorf("Akun pengguna tidak valid.")
	}
	tx, err := database.DB.Begin()
	if err != nil {
		return item, err
	}
	defer tx.Rollback()
	var targetName string
	if err := tx.QueryRow(`SELECT name FROM savings_targets WHERE id=$1 AND id_user=$2 FOR KEY SHARE`, *item.TargetID, item.IDUser).Scan(&targetName); err != nil {
		if err == sql.ErrNoRows {
			return item, fmt.Errorf("Target tabungan tidak ditemukan.")
		}
		return item, err
	}
	if update {
		var existingScope string
		if err := tx.QueryRow(`SELECT category_scope FROM transaksi WHERE id_transaksi=$1 AND id_user=$2 FOR UPDATE`, item.IDTransaksi, item.IDUser).Scan(&existingScope); err != nil {
			if err == sql.ErrNoRows {
				return item, fmt.Errorf("Transaksi tidak ditemukan.")
			}
			return item, err
		}
		if existingScope == budgetPaymentScope {
			return item, fmt.Errorf("Transaksi pembayaran budget harus diubah melalui detail item budget.")
		}
		result, err := tx.Exec(`UPDATE transaksi SET tanggal=$1, keterangan=$2, kategori=$3, kredit_debit=$4, owner=$5, category_scope=$6, target_id=$7 WHERE id_transaksi=$8 AND id_user=$9`, item.Tanggal, item.Keterangan, item.Kategori, item.KreditDebit, item.Owner, item.CategoryScope, *item.TargetID, item.IDTransaksi, item.IDUser)
		if err != nil {
			return item, err
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			return item, fmt.Errorf("Transaksi tidak ditemukan.")
		}
	} else {
		_, err := tx.Exec(`INSERT INTO transaksi (id_transaksi,id_user,tanggal,keterangan,kategori,kredit_debit,owner,category_scope,target_id) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.IDTransaksi, item.IDUser, item.Tanggal, item.Keterangan, item.Kategori, item.KreditDebit, item.Owner, item.CategoryScope, *item.TargetID)
		if err != nil {
			return item, err
		}
	}
	return item, tx.Commit()
}

func deleteSavingsTransaction(payload map[string]interface{}) (bool, error) {
	id := ParseInt64(payload["id_transaksi"])
	idUser := ParseInt64(payload["id_user"])
	var scope string
	if err := database.DB.QueryRow(`SELECT category_scope FROM transaksi WHERE id_transaksi=$1 AND id_user=$2`, id, idUser).Scan(&scope); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Transaksi tidak ditemukan.")
		}
		return false, err
	}
	if scope == budgetPaymentScope {
		return false, fmt.Errorf("Transaksi pembayaran budget harus dihapus melalui detail item budget.")
	}
	result, err := database.DB.Exec(`DELETE FROM transaksi WHERE id_transaksi=$1 AND id_user=$2`, id, idUser)
	if err != nil {
		return false, err
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		return false, fmt.Errorf("Transaksi tidak ditemukan.")
	}
	return true, nil
}

func listSavingsTargets(payload map[string]interface{}) ([]models.SavingsTarget, error) {
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return nil, fmt.Errorf("Akun pengguna tidak valid.")
	}
	rows, err := database.DB.Query(`SELECT t.id,t.name,t.description,t.is_default, i.id,i.name,i.target_vian,i.target_vio,
		COALESCE(SUM(c.amount) FILTER (WHERE c.owner='vian'),0), COALESCE(SUM(c.amount) FILTER (WHERE c.owner='vio'),0)
		FROM savings_targets t LEFT JOIN savings_target_items i ON i.target_id=t.id
		LEFT JOIN savings_item_contributions c ON c.item_id=i.id
		WHERE t.id_user=$1
		GROUP BY t.id,t.name,t.description,t.is_default,i.id,i.name,i.target_vian,i.target_vio
		ORDER BY t.is_default DESC,t.id,i.id`, idUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[int64]int{}
	targets := make([]models.SavingsTarget, 0)
	for rows.Next() {
		var target models.SavingsTarget
		var itemID sql.NullInt64
		var itemName sql.NullString
		var targetVian, targetVio, contributedVian, contributedVio sql.NullInt64
		if err := rows.Scan(&target.ID, &target.Name, &target.Description, &target.IsDefault, &itemID, &itemName, &targetVian, &targetVio, &contributedVian, &contributedVio); err != nil {
			return nil, err
		}
		index, ok := byID[target.ID]
		if !ok {
			target.Items = []models.SavingsTargetItem{}
			targets = append(targets, target)
			index = len(targets) - 1
			byID[target.ID] = index
		}
		if itemID.Valid {
			item := models.SavingsTargetItem{ID: itemID.Int64, TargetID: target.ID, Name: itemName.String, TargetVian: targetVian.Int64, TargetVio: targetVio.Int64, TargetTotal: targetVian.Int64 + targetVio.Int64, ContributedVian: contributedVian.Int64, ContributedVio: contributedVio.Int64}
			targets[index].TargetTotal += item.TargetTotal
			targets[index].Items = append(targets[index].Items, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	itemIndex := map[int64]struct{ targetIndex, itemIndex int }{}
	for targetIndex := range targets {
		for itemIndexInTarget := range targets[targetIndex].Items {
			itemIndex[targets[targetIndex].Items[itemIndexInTarget].ID] = struct{ targetIndex, itemIndex int }{targetIndex, itemIndexInTarget}
		}
	}
	contributionRows, err := database.DB.Query(`SELECT c.id,c.item_id,c.owner,c.amount,c.date::text,c.note
		FROM savings_item_contributions c
		JOIN savings_target_items i ON i.id=c.item_id
		JOIN savings_targets t ON t.id=i.target_id
		WHERE t.id_user=$1
		ORDER BY c.date DESC,c.id DESC`, idUser)
	if err != nil {
		return nil, err
	}
	defer contributionRows.Close()
	for contributionRows.Next() {
		var c models.SavingsContribution
		if err := contributionRows.Scan(&c.ID, &c.ItemID, &c.Owner, &c.Amount, &c.Date, &c.Note); err != nil {
			return nil, err
		}
		position, ok := itemIndex[c.ItemID]
		if ok {
			targets[position.targetIndex].Items[position.itemIndex].Contributions = append(targets[position.targetIndex].Items[position.itemIndex].Contributions, c)
		}
	}
	return targets, contributionRows.Err()
}

func saveSavingsTarget(payload map[string]interface{}, update bool) (models.SavingsTarget, error) {
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return models.SavingsTarget{}, fmt.Errorf("Akun pengguna tidak valid.")
	}
	target := models.SavingsTarget{ID: ParseInt64(payload["id"]), Name: strings.TrimSpace(stringValue(payload["name"])), Description: strings.TrimSpace(stringValue(payload["description"]))}
	if target.Name == "" || len([]rune(target.Name)) > 100 {
		return target, fmt.Errorf("Nama target wajib diisi.")
	}
	var err error
	if update {
		result, execErr := database.DB.Exec(`UPDATE savings_targets SET name=$1,description=$2,updated_at=NOW() WHERE id=$3 AND id_user=$4`, target.Name, target.Description, target.ID, idUser)
		err = execErr
		if err == nil {
			count, _ := result.RowsAffected()
			if count == 0 {
				err = fmt.Errorf("Target tidak ditemukan.")
			}
		}
	} else {
		err = database.DB.QueryRow(`INSERT INTO savings_targets(id_user,name,description,is_default) VALUES($1,$2,$3,FALSE) RETURNING id`, idUser, target.Name, target.Description).Scan(&target.ID)
	}
	return target, err
}

func deleteSavingsTarget(payload map[string]interface{}) (bool, error) {
	id, idUser := ParseInt64(payload["id"]), ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return false, fmt.Errorf("Akun pengguna tidak valid.")
	}
	tx, err := database.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRow(`SELECT id FROM savings_targets WHERE id=$1 AND id_user=$2 FOR UPDATE`, id, idUser).Scan(&lockedID); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Target tidak ditemukan.")
		}
		return false, err
	}
	var itemCount, transactionCount, budgetCount int64
	if err := tx.QueryRow(`SELECT COUNT(*) FROM savings_target_items WHERE target_id=$1`, id).Scan(&itemCount); err != nil {
		return false, err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM transaksi WHERE target_id=$1 OR category_scope=$2`, id, fmt.Sprintf("target:%d", id)).Scan(&transactionCount); err != nil {
		return false, err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM budget_sub_events WHERE target_id=$1`, id).Scan(&budgetCount); err != nil {
		return false, err
	}
	if itemCount > 0 || transactionCount > 0 || budgetCount > 0 {
		return false, fmt.Errorf("Target tidak dapat dihapus karena masih memiliki pos, budget, atau transaksi terkait.")
	}
	result, err := tx.Exec(`DELETE FROM savings_targets WHERE id=$1 AND id_user=$2`, id, idUser)
	if err != nil {
		return false, err
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		return false, fmt.Errorf("Target tidak ditemukan.")
	}
	return true, tx.Commit()
}

func saveSavingsItem(payload map[string]interface{}, update bool) (models.SavingsTargetItem, error) {
	item := models.SavingsTargetItem{ID: ParseInt64(payload["id"]), TargetID: ParseInt64(payload["target_id"]), Name: strings.TrimSpace(stringValue(payload["name"])), TargetVian: ParseInt64(payload["target_vian"]), TargetVio: ParseInt64(payload["target_vio"])}
	_, vianErr := savingsInteger(payload["target_vian"])
	_, vioErr := savingsInteger(payload["target_vio"])
	if vianErr != nil || vioErr != nil || len([]rune(item.Name)) > 120 || item.Name == "" || item.TargetVian < 0 || item.TargetVio < 0 || (!update && item.TargetID <= 0) {
		return item, fmt.Errorf("Nama pos dan target Vian/Vio yang valid wajib diisi.")
	}
	var err error
	if update {
		result, execErr := database.DB.Exec(`UPDATE savings_target_items SET name=$1,target_vian=$2,target_vio=$3,updated_at=NOW() WHERE id=$4`, item.Name, item.TargetVian, item.TargetVio, item.ID)
		err = execErr
		if err == nil {
			count, _ := result.RowsAffected()
			if count == 0 {
				err = fmt.Errorf("Pos anggaran tidak ditemukan.")
			}
		}
	} else {
		err = database.DB.QueryRow(`INSERT INTO savings_target_items(target_id,name,target_vian,target_vio) VALUES($1,$2,$3,$4) RETURNING id`, item.TargetID, item.Name, item.TargetVian, item.TargetVio).Scan(&item.ID)
	}
	item.TargetTotal = item.TargetVian + item.TargetVio
	return item, err
}

func deleteSavingsItem(payload map[string]interface{}) (bool, error) {
	id := ParseInt64(payload["id"])
	var count int64
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM savings_item_contributions WHERE item_id=$1`, id).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		return false, fmt.Errorf("Pos tidak dapat dihapus karena masih memiliki setoran terkait.")
	}
	result, err := database.DB.Exec(`DELETE FROM savings_target_items WHERE id=$1`, id)
	if err != nil {
		return false, err
	}
	count, _ = result.RowsAffected()
	if count == 0 {
		return false, fmt.Errorf("Pos anggaran tidak ditemukan.")
	}
	return true, nil
}

func saveSavingsContribution(payload map[string]interface{}, update bool) (models.SavingsContribution, error) {
	c := models.SavingsContribution{ID: ParseInt64(payload["id"]), ItemID: ParseInt64(payload["item_id"]), Owner: stringValue(payload["owner"]), Amount: ParseInt64(payload["amount"]), Date: stringValue(payload["date"]), Note: strings.TrimSpace(stringValue(payload["note"]))}
	if c.Owner != "vian" && c.Owner != "vio" {
		return c, fmt.Errorf("Pemilik setoran harus Vian atau Vio.")
	}
	_, amountErr := savingsInteger(payload["amount"])
	if amountErr != nil || c.Amount <= 0 || !validSavingsDate(c.Date) || (!update && c.ItemID <= 0) {
		return c, fmt.Errorf("Isi nominal setoran lebih dari nol dan tanggal yang valid.")
	}
	var err error
	if update {
		result, execErr := database.DB.Exec(`UPDATE savings_item_contributions SET owner=$1,amount=$2,date=$3,note=$4 WHERE id=$5`, c.Owner, c.Amount, c.Date, c.Note, c.ID)
		err = execErr
		if err == nil {
			count, _ := result.RowsAffected()
			if count == 0 {
				err = fmt.Errorf("Setoran tidak ditemukan.")
			}
		}
	} else {
		err = database.DB.QueryRow(`INSERT INTO savings_item_contributions(item_id,owner,amount,date,note) VALUES($1,$2,$3,$4,$5) RETURNING id`, c.ItemID, c.Owner, c.Amount, c.Date, c.Note).Scan(&c.ID)
	}
	return c, err
}

func deleteSavingsContribution(payload map[string]interface{}) (bool, error) {
	result, err := database.DB.Exec(`DELETE FROM savings_item_contributions WHERE id=$1`, ParseInt64(payload["id"]))
	if err != nil {
		return false, err
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		return false, fmt.Errorf("Setoran tidak ditemukan.")
	}
	return true, nil
}

func stringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func nullableUser(id int64) interface{} {
	if id <= 0 {
		return nil
	}
	return id
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func validSavingsDate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return len(value) == 10 && err == nil
}

func savingsInteger(value interface{}) (int64, error) {
	if f, ok := value.(float64); ok {
		if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 9999999999999 || math.Trunc(f) != f {
			return 0, fmt.Errorf("Nominal harus bilangan Rupiah bulat yang valid.")
		}
		return int64(f), nil
	}
	text := stringValue(value)
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil || n < 0 || n > 9999999999999 {
		return 0, fmt.Errorf("Nominal harus bilangan Rupiah bulat yang valid.")
	}
	return n, nil
}
