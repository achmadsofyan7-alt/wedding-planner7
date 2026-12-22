package handlers

import (
	"database/sql"
	"fmt"
	"strings"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/models"
)

const budgetPaymentScope = "budget_payment"

func budgetEventDescription(eventName, itemName, note string) string {
	text := fmt.Sprintf("Budget %s - %s", eventName, itemName)
	if strings.TrimSpace(note) != "" {
		text += " · " + strings.TrimSpace(note)
	}
	return text
}

func backfillSavingsTransactionTargets(tx *sql.Tx, idUser int64) error {
	_, err := tx.Exec(`UPDATE transaksi trx
		SET target_id = COALESCE(
			(SELECT t.id FROM savings_targets t WHERE t.id_user=$1 AND LOWER(t.name)='lamaran' ORDER BY t.id ASC LIMIT 1),
			(SELECT t.id FROM savings_targets t WHERE t.id_user=$1 ORDER BY t.id ASC LIMIT 1)
		)
		WHERE trx.id_user=$1 AND trx.target_id IS NULL
		  AND EXISTS (SELECT 1 FROM savings_targets t WHERE t.id_user=$1)`, idUser)
	return err
}

func ensureDefaultBudgetHierarchy(tx *sql.Tx, targetID int64, targetName string) error {
	var subID int64
	err := tx.QueryRow(`INSERT INTO budget_sub_events (target_id,name,sort_order)
		SELECT $1,'Acara Utama',0
		WHERE NOT EXISTS (SELECT 1 FROM budget_sub_events WHERE target_id=$1)
		RETURNING id`, targetID).Scan(&subID)
	if err == sql.ErrNoRows {
		err = tx.QueryRow(`SELECT id FROM budget_sub_events WHERE target_id=$1
			ORDER BY (LOWER(name)='acara utama') DESC, sort_order, id LIMIT 1`, targetID).Scan(&subID)
	}
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(targetName)) {
	case "lamaran":
		if _, err := tx.Exec(`INSERT INTO budget_sub_events (target_id,name,sort_order)
			SELECT $1,'Kunjungan Balik',1
			WHERE NOT EXISTS (SELECT 1 FROM budget_sub_events WHERE target_id=$1 AND LOWER(name)='kunjungan balik')`, targetID); err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO budget_groups (sub_event_id,name,sort_order)
			SELECT $1, g.name, g.ord
			FROM (VALUES ('VENUE',0),('SESERAHAN DAN HANTARAN',1),('MAKE UP',2),('OUTFIT',3),('TRANSPORTASI',4)) AS g(name,ord)
			WHERE LOWER((SELECT name FROM budget_sub_events WHERE id=$1))='acara utama'
			  AND NOT EXISTS (SELECT 1 FROM budget_groups WHERE sub_event_id=$1)`, subID)
		return err
	case "nikah":
		_, err = tx.Exec(`INSERT INTO budget_groups (sub_event_id,name,sort_order)
			SELECT $1,'UMUM',0
			WHERE LOWER((SELECT name FROM budget_sub_events WHERE id=$1))='acara utama'
			  AND NOT EXISTS (SELECT 1 FROM budget_groups WHERE sub_event_id=$1)`, subID)
		return err
	default:
		return nil
	}
}

func ensureBudgetDefaults(idUser int64) error {
	if idUser <= 0 {
		return fmt.Errorf("Akun pengguna tidak valid.")
	}
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(918273646 + $1)`, idUser); err != nil {
		return err
	}

	var seeded bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM budget_seed_state WHERE id_user=$1)`, idUser).Scan(&seeded); err != nil {
		return err
	}
	if seeded {
		if err := backfillSavingsTransactionTargets(tx, idUser); err != nil {
			return err
		}
		return tx.Commit()
	}

	existing := map[string]bool{}
	rows, err := tx.Query(`SELECT name FROM savings_targets WHERE id_user=$1`, idUser)
	if err != nil {
		return err
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		existing[strings.ToLower(strings.TrimSpace(name))] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	seed := func(name, description string) error {
		key := strings.ToLower(name)
		if existing[key] {
			var targetID int64
			if err := tx.QueryRow(`SELECT id FROM savings_targets WHERE id_user=$1 AND LOWER(name)=LOWER($2) ORDER BY id LIMIT 1`, idUser, name).Scan(&targetID); err != nil {
				return err
			}
			return ensureDefaultBudgetHierarchy(tx, targetID, name)
		}
		var targetID int64
		if err := tx.QueryRow(`INSERT INTO savings_targets (id_user,name,description,is_default) VALUES ($1,$2,$3,TRUE) RETURNING id`, idUser, name, description).Scan(&targetID); err != nil {
			return err
		}
		existing[key] = true
		return ensureDefaultBudgetHierarchy(tx, targetID, name)
	}
	if err := seed("Lamaran", "Anggaran persiapan acara lamaran"); err != nil {
		return err
	}
	if err := seed("Nikah", "Anggaran persiapan acara pernikahan"); err != nil {
		return err
	}
	if err := backfillSavingsTransactionTargets(tx, idUser); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO budget_seed_state (id_user) VALUES ($1) ON CONFLICT (id_user) DO NOTHING`, idUser); err != nil {
		return err
	}
	return tx.Commit()
}

func computeBudgetItemStatus(totalPrice, actualTotal int64) string {
	switch {
	case totalPrice == 0 && actualTotal == 0:
		return "self_free"
	case actualTotal > 0 && actualTotal >= totalPrice:
		return "paid"
	case actualTotal > 0:
		return "dp"
	default:
		return "unpaid"
	}
}

func listBudgetEvents(idUser int64) ([]models.BudgetEvent, error) {
	if err := ensureBudgetDefaults(idUser); err != nil {
		return nil, err
	}
	events := make([]models.BudgetEvent, 0)
	eventIndex := map[int64]int{}
	rows, err := database.DB.Query(`SELECT id,name,description,is_default FROM savings_targets WHERE id_user=$1 ORDER BY is_default DESC, id`, idUser)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var event models.BudgetEvent
		if err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.IsDefault); err != nil {
			rows.Close()
			return nil, err
		}
		event.SubEvents = []models.BudgetSubEvent{}
		eventIndex[event.ID] = len(events)
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	subIndex := map[int64]struct{ event, sub int }{}
	rows, err = database.DB.Query(`SELECT se.id,se.target_id,se.name,se.sort_order
		FROM budget_sub_events se JOIN savings_targets t ON t.id=se.target_id
		WHERE t.id_user=$1 ORDER BY se.target_id,se.sort_order,se.id`, idUser)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sub models.BudgetSubEvent
		if err := rows.Scan(&sub.ID, &sub.TargetID, &sub.Name, &sub.SortOrder); err != nil {
			rows.Close()
			return nil, err
		}
		sub.Groups = []models.BudgetGroup{}
		position, ok := eventIndex[sub.TargetID]
		if !ok {
			continue
		}
		events[position].SubEvents = append(events[position].SubEvents, sub)
		subIndex[sub.ID] = struct{ event, sub int }{position, len(events[position].SubEvents) - 1}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	groupIndex := map[int64]struct{ event, sub, group int }{}
	rows, err = database.DB.Query(`SELECT bg.id,bg.sub_event_id,bg.name,bg.sort_order
		FROM budget_groups bg
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE t.id_user=$1 ORDER BY bg.sub_event_id,bg.sort_order,bg.id`, idUser)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var group models.BudgetGroup
		if err := rows.Scan(&group.ID, &group.SubEventID, &group.Name, &group.SortOrder); err != nil {
			rows.Close()
			return nil, err
		}
		group.Items = []models.BudgetItem{}
		position, ok := subIndex[group.SubEventID]
		if !ok {
			continue
		}
		events[position.event].SubEvents[position.sub].Groups = append(events[position.event].SubEvents[position.sub].Groups, group)
		groupIndex[group.ID] = struct{ event, sub, group int }{position.event, position.sub, len(events[position.event].SubEvents[position.sub].Groups) - 1}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	itemIndex := map[int64]struct{ event, sub, group, item int }{}
	rows, err = database.DB.Query(`SELECT bi.id,bi.group_id,bi.name,bi.total_price,bi.notes,bi.sort_order
		FROM budget_items bi
		JOIN budget_groups bg ON bg.id=bi.group_id
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE t.id_user=$1 ORDER BY bi.group_id,bi.sort_order,bi.id`, idUser)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var item models.BudgetItem
		if err := rows.Scan(&item.ID, &item.GroupID, &item.Name, &item.TotalPrice, &item.Notes, &item.SortOrder); err != nil {
			rows.Close()
			return nil, err
		}
		item.Payments = []models.BudgetPayment{}
		position, ok := groupIndex[item.GroupID]
		if !ok {
			continue
		}
		events[position.event].SubEvents[position.sub].Groups[position.group].Items = append(events[position.event].SubEvents[position.sub].Groups[position.group].Items, item)
		itemIndex[item.ID] = struct{ event, sub, group, item int }{position.event, position.sub, position.group, len(events[position.event].SubEvents[position.sub].Groups[position.group].Items) - 1}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	rows, err = database.DB.Query(`SELECT p.id,p.item_id,p.owner,p.amount,p.payment_date::text,p.note,p.linked_transaction_id
		FROM budget_item_payments p
		JOIN budget_items bi ON bi.id=p.item_id
		JOIN budget_groups bg ON bg.id=bi.group_id
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE t.id_user=$1 ORDER BY p.payment_date DESC, p.id DESC`, idUser)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var payment models.BudgetPayment
		var linked sql.NullInt64
		if err := rows.Scan(&payment.ID, &payment.ItemID, &payment.Owner, &payment.Amount, &payment.PaymentDate, &payment.Note, &linked); err != nil {
			rows.Close()
			return nil, err
		}
		if linked.Valid {
			id := linked.Int64
			payment.LinkedTransactionID = &id
		}
		position, ok := itemIndex[payment.ItemID]
		if !ok {
			continue
		}
		targetItem := &events[position.event].SubEvents[position.sub].Groups[position.group].Items[position.item]
		targetItem.Payments = append(targetItem.Payments, payment)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for eventIndex := range events {
		event := &events[eventIndex]
		for subIndex := range event.SubEvents {
			sub := &event.SubEvents[subIndex]
			for groupIndex := range sub.Groups {
				group := &sub.Groups[groupIndex]
				for itemIndex := range group.Items {
					item := &group.Items[itemIndex]
					for _, payment := range item.Payments {
						if payment.Owner == "vio" {
							item.ActualVio += payment.Amount
						} else {
							item.ActualVian += payment.Amount
						}
					}
					item.ActualTotal = item.ActualVian + item.ActualVio
					item.Status = computeBudgetItemStatus(item.TotalPrice, item.ActualTotal)
					group.TotalPrice += item.TotalPrice
					group.ActualTotal += item.ActualTotal
					if item.Status == "paid" || item.Status == "self_free" {
						group.DoneCount++
					}
				}
				sub.TotalPrice += group.TotalPrice
				sub.ActualTotal += group.ActualTotal
				sub.DoneCount += group.DoneCount
				sub.ItemCount += len(group.Items)
			}
			event.TotalPrice += sub.TotalPrice
			event.ActualTotal += sub.ActualTotal
			event.DoneCount += sub.DoneCount
			event.ItemCount += sub.ItemCount
		}
	}
	return events, nil
}

func parseBudgetName(value interface{}, maxLength int, label string) (string, error) {
	name := strings.TrimSpace(stringValue(value))
	if name == "" || len([]rune(name)) > maxLength {
		return "", fmt.Errorf("%s wajib diisi (maksimal %d karakter).", label, maxLength)
	}
	return name, nil
}

func parseBudgetAmount(value interface{}) (int64, error) {
	amount, err := savingsInteger(value)
	if err != nil || amount < 0 || amount > 9999999999999 {
		return 0, fmt.Errorf("Nominal harus bilangan Rupiah bulat yang valid.")
	}
	return amount, nil
}

func saveBudgetEvent(payload map[string]interface{}, update bool) (models.BudgetEvent, error) {
	event := models.BudgetEvent{ID: ParseInt64(payload["id"]), Description: strings.TrimSpace(stringValue(payload["description"]))}
	name, err := parseBudgetName(payload["name"], 100, "Nama event")
	if err != nil {
		return event, err
	}
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return event, fmt.Errorf("Akun pengguna tidak valid.")
	}
	event.Name = name
	if update {
		if event.ID <= 0 {
			return event, fmt.Errorf("Event tidak ditemukan.")
		}
		result, err := database.DB.Exec(`UPDATE savings_targets SET name=$1,description=$2,updated_at=NOW() WHERE id=$3 AND id_user=$4`, event.Name, event.Description, event.ID, idUser)
		if err != nil {
			return event, err
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			return event, fmt.Errorf("Event tidak ditemukan.")
		}
		return event, nil
	}
	tx, err := database.DB.Begin()
	if err != nil {
		return event, err
	}
	defer tx.Rollback()
	if err := tx.QueryRow(`INSERT INTO savings_targets (id_user,name,description,is_default) VALUES ($1,$2,$3,FALSE) RETURNING id`, idUser, event.Name, event.Description).Scan(&event.ID); err != nil {
		return event, err
	}
	if _, err := tx.Exec(`INSERT INTO budget_sub_events (target_id,name,sort_order) VALUES ($1,'Acara Utama',0)`, event.ID); err != nil {
		return event, err
	}
	event.IsDefault = false
	event.SubEvents = []models.BudgetSubEvent{}
	return event, tx.Commit()
}

func deleteBudgetEvent(payload map[string]interface{}) (bool, error) {
	id, idUser := ParseInt64(payload["id"]), ParseInt64(payload["id_user"])
	tx, err := database.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRow(`SELECT id FROM savings_targets WHERE id=$1 AND id_user=$2 FOR UPDATE`, id, idUser).Scan(&lockedID); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Event tidak ditemukan.")
		}
		return false, err
	}
	var childCount int64
	if err := tx.QueryRow(`SELECT COUNT(*) FROM budget_sub_events WHERE target_id=$1`, id).Scan(&childCount); err != nil {
		return false, err
	}
	if childCount > 0 {
		return false, fmt.Errorf("Event tidak dapat dihapus karena masih memiliki sub-acara.")
	}
	var transactionCount, legacyItemCount int64
	if err := tx.QueryRow(`SELECT COUNT(*) FROM transaksi WHERE target_id=$1`, id).Scan(&transactionCount); err != nil {
		return false, err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM savings_target_items WHERE target_id=$1`, id).Scan(&legacyItemCount); err != nil {
		return false, err
	}
	if transactionCount > 0 || legacyItemCount > 0 {
		return false, fmt.Errorf("Event tidak dapat dihapus karena masih memiliki pos atau transaksi terkait.")
	}
	if _, err := tx.Exec(`DELETE FROM savings_targets WHERE id=$1 AND id_user=$2`, id, idUser); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func saveBudgetSubEvent(payload map[string]interface{}, update bool) (models.BudgetSubEvent, error) {
	sub := models.BudgetSubEvent{ID: ParseInt64(payload["id"]), TargetID: ParseInt64(payload["target_id"])}
	name, err := parseBudgetName(payload["name"], 100, "Nama sub-acara")
	if err != nil {
		return sub, err
	}
	sub.Name = name
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return sub, fmt.Errorf("Akun pengguna tidak valid.")
	}
	if update {
		if sub.ID <= 0 {
			return sub, fmt.Errorf("Sub-acara tidak ditemukan.")
		}
		result, err := database.DB.Exec(`UPDATE budget_sub_events se SET name=$1,updated_at=NOW()
			FROM savings_targets t WHERE se.target_id=t.id AND se.id=$2 AND t.id_user=$3`, sub.Name, sub.ID, idUser)
		if err != nil {
			return sub, err
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			return sub, fmt.Errorf("Sub-acara tidak ditemukan.")
		}
		if err := database.DB.QueryRow(`SELECT se.target_id FROM budget_sub_events se WHERE se.id=$1`, sub.ID).Scan(&sub.TargetID); err != nil {
			return sub, err
		}
		return sub, nil
	}
	if sub.TargetID <= 0 {
		return sub, fmt.Errorf("Event tidak ditemukan.")
	}
	if err := database.DB.QueryRow(`INSERT INTO budget_sub_events (target_id,name,sort_order)
		SELECT t.id,$1,COALESCE((SELECT MAX(sort_order)+1 FROM budget_sub_events WHERE target_id=t.id),0)
		FROM savings_targets t WHERE t.id=$2 AND t.id_user=$3 RETURNING id,target_id,sort_order`, sub.Name, sub.TargetID, idUser).Scan(&sub.ID, &sub.TargetID, &sub.SortOrder); err != nil {
		if err == sql.ErrNoRows {
			return sub, fmt.Errorf("Event tidak ditemukan.")
		}
		return sub, err
	}
	sub.Groups = []models.BudgetGroup{}
	return sub, nil
}

func deleteBudgetSubEvent(payload map[string]interface{}) (bool, error) {
	id, idUser := ParseInt64(payload["id"]), ParseInt64(payload["id_user"])
	tx, err := database.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRow(`SELECT se.id FROM budget_sub_events se JOIN savings_targets t ON t.id=se.target_id WHERE se.id=$1 AND t.id_user=$2 FOR UPDATE OF se`, id, idUser).Scan(&lockedID); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Sub-acara tidak ditemukan.")
		}
		return false, err
	}
	var childCount int64
	if err := tx.QueryRow(`SELECT COUNT(*) FROM budget_groups WHERE sub_event_id=$1`, id).Scan(&childCount); err != nil {
		return false, err
	}
	if childCount > 0 {
		return false, fmt.Errorf("Sub-acara tidak dapat dihapus karena masih memiliki grup.")
	}
	if _, err := tx.Exec(`DELETE FROM budget_sub_events WHERE id=$1`, id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func saveBudgetGroup(payload map[string]interface{}, update bool) (models.BudgetGroup, error) {
	group := models.BudgetGroup{ID: ParseInt64(payload["id"]), SubEventID: ParseInt64(payload["sub_event_id"])}
	name, err := parseBudgetName(payload["name"], 120, "Nama grup")
	if err != nil {
		return group, err
	}
	group.Name = name
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return group, fmt.Errorf("Akun pengguna tidak valid.")
	}
	if update {
		if group.ID <= 0 {
			return group, fmt.Errorf("Grup tidak ditemukan.")
		}
		result, err := database.DB.Exec(`UPDATE budget_groups bg SET name=$1,updated_at=NOW()
			FROM budget_sub_events se JOIN savings_targets t ON t.id=se.target_id
			WHERE bg.sub_event_id=se.id AND bg.id=$2 AND t.id_user=$3`, group.Name, group.ID, idUser)
		if err != nil {
			return group, err
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			return group, fmt.Errorf("Grup tidak ditemukan.")
		}
		if err := database.DB.QueryRow(`SELECT sub_event_id FROM budget_groups WHERE id=$1`, group.ID).Scan(&group.SubEventID); err != nil {
			return group, err
		}
		return group, nil
	}
	if group.SubEventID <= 0 {
		return group, fmt.Errorf("Sub-acara tidak ditemukan.")
	}
	if err := database.DB.QueryRow(`INSERT INTO budget_groups (sub_event_id,name,sort_order)
		SELECT se.id,$1,COALESCE((SELECT MAX(sort_order)+1 FROM budget_groups WHERE sub_event_id=se.id),0)
		FROM budget_sub_events se JOIN savings_targets t ON t.id=se.target_id
		WHERE se.id=$2 AND t.id_user=$3 RETURNING id,sub_event_id,sort_order`, group.Name, group.SubEventID, idUser).Scan(&group.ID, &group.SubEventID, &group.SortOrder); err != nil {
		if err == sql.ErrNoRows {
			return group, fmt.Errorf("Sub-acara tidak ditemukan.")
		}
		return group, err
	}
	group.Items = []models.BudgetItem{}
	return group, nil
}

func deleteBudgetGroup(payload map[string]interface{}) (bool, error) {
	id, idUser := ParseInt64(payload["id"]), ParseInt64(payload["id_user"])
	tx, err := database.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRow(`SELECT bg.id FROM budget_groups bg JOIN budget_sub_events se ON se.id=bg.sub_event_id JOIN savings_targets t ON t.id=se.target_id WHERE bg.id=$1 AND t.id_user=$2 FOR UPDATE OF bg`, id, idUser).Scan(&lockedID); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Grup tidak ditemukan.")
		}
		return false, err
	}
	var childCount int64
	if err := tx.QueryRow(`SELECT COUNT(*) FROM budget_items WHERE group_id=$1`, id).Scan(&childCount); err != nil {
		return false, err
	}
	if childCount > 0 {
		return false, fmt.Errorf("Grup tidak dapat dihapus karena masih memiliki item.")
	}
	if _, err := tx.Exec(`DELETE FROM budget_groups WHERE id=$1`, id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func saveBudgetItem(payload map[string]interface{}, update bool) (models.BudgetItem, error) {
	item := models.BudgetItem{ID: ParseInt64(payload["id"]), GroupID: ParseInt64(payload["group_id"]), Notes: strings.TrimSpace(stringValue(payload["notes"]))}
	name, err := parseBudgetName(payload["name"], 150, "Nama item")
	if err != nil {
		return item, err
	}
	totalPrice, err := parseBudgetAmount(payload["total_price"])
	if err != nil {
		return item, err
	}
	item.Name, item.TotalPrice = name, totalPrice
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return item, fmt.Errorf("Akun pengguna tidak valid.")
	}
	if update {
		if item.ID <= 0 {
			return item, fmt.Errorf("Item tidak ditemukan.")
		}
		result, err := database.DB.Exec(`UPDATE budget_items bi
			SET name=$1,
				total_price=GREATEST($2::bigint, COALESCE((SELECT SUM(p.amount) FROM budget_item_payments p WHERE p.item_id=bi.id),0)),
				notes=$3,updated_at=NOW()
			FROM budget_groups bg JOIN budget_sub_events se ON se.id=bg.sub_event_id JOIN savings_targets t ON t.id=se.target_id
			WHERE bi.group_id=bg.id AND bi.id=$4 AND (t.id_user=$5)`, item.Name, item.TotalPrice, item.Notes, item.ID, idUser)
		if err != nil {
			return item, err
		}
		count, _ := result.RowsAffected()
		if count == 0 {
			return item, fmt.Errorf("Item tidak ditemukan.")
		}
		return item, nil
	}
	if item.GroupID <= 0 {
		return item, fmt.Errorf("Grup tidak ditemukan.")
	}
	if err := database.DB.QueryRow(`INSERT INTO budget_items (group_id,name,total_price,notes,sort_order)
		SELECT bg.id,$1,$2,$3,COALESCE((SELECT MAX(sort_order)+1 FROM budget_items WHERE group_id=bg.id),0)
		FROM budget_groups bg JOIN budget_sub_events se ON se.id=bg.sub_event_id JOIN savings_targets t ON t.id=se.target_id
		WHERE bg.id=$4 AND t.id_user=$5 RETURNING id,group_id,sort_order`, item.Name, item.TotalPrice, item.Notes, item.GroupID, idUser).Scan(&item.ID, &item.GroupID, &item.SortOrder); err != nil {
		if err == sql.ErrNoRows {
			return item, fmt.Errorf("Grup tidak ditemukan.")
		}
		return item, err
	}
	item.Status = computeBudgetItemStatus(item.TotalPrice, 0)
	item.Payments = []models.BudgetPayment{}
	return item, nil
}

func deleteBudgetItem(payload map[string]interface{}) (bool, error) {
	id, idUser := ParseInt64(payload["id"]), ParseInt64(payload["id_user"])
	tx, err := database.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var lockedID int64
	if err := tx.QueryRow(`SELECT bi.id FROM budget_items bi
		JOIN budget_groups bg ON bg.id=bi.group_id
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE bi.id=$1 AND t.id_user=$2 FOR UPDATE OF bi`, id, idUser).Scan(&lockedID); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Item tidak ditemukan.")
		}
		return false, err
	}
	var paymentCount int64
	if err := tx.QueryRow(`SELECT COUNT(*) FROM budget_item_payments WHERE item_id=$1`, id).Scan(&paymentCount); err != nil {
		return false, err
	}
	if paymentCount > 0 {
		return false, fmt.Errorf("Item tidak dapat dihapus karena masih memiliki pembayaran.")
	}
	if _, err := tx.Exec(`DELETE FROM budget_items WHERE id=$1`, id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func parseBudgetPayment(payload map[string]interface{}) (models.BudgetPayment, error) {
	payment := models.BudgetPayment{
		ID:          ParseInt64(payload["id"]),
		ItemID:      ParseInt64(payload["item_id"]),
		Owner:       stringValue(payload["owner"]),
		PaymentDate: strings.TrimSpace(stringValue(payload["payment_date"])),
		Note:        strings.TrimSpace(stringValue(payload["note"])),
	}
	amount, err := savingsInteger(payload["amount"])
	if err != nil || amount <= 0 || amount > 9999999999999 {
		return payment, fmt.Errorf("Nominal pembayaran harus lebih dari nol.")
	}
	payment.Amount = amount
	if payment.Owner != "vian" && payment.Owner != "vio" {
		return payment, fmt.Errorf("Pemilik pembayaran harus Vian atau Vio.")
	}
	if !validSavingsDate(payment.PaymentDate) {
		return payment, fmt.Errorf("Tanggal pembayaran tidak valid.")
	}
	return payment, nil
}

func saveBudgetPayment(payload map[string]interface{}, update bool) (models.BudgetPayment, error) {
	payment, err := parseBudgetPayment(payload)
	if err != nil {
		return payment, err
	}
	idUser := ParseInt64(payload["id_user"])
	if idUser <= 0 {
		return payment, fmt.Errorf("Akun pengguna tidak valid.")
	}
	if update && payment.ID <= 0 {
		return payment, fmt.Errorf("Pembayaran tidak ditemukan.")
	}
	if !update && payment.ItemID <= 0 {
		return payment, fmt.Errorf("Item anggaran tidak ditemukan.")
	}
	tx, err := database.DB.Begin()
	if err != nil {
		return payment, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(918273645)`); err != nil {
		return payment, err
	}

	var itemID, currentPrice, targetID int64
	var itemName, eventName string
	if update {
		var linked sql.NullInt64
		err := tx.QueryRow(`SELECT p.id,p.item_id,p.owner,p.amount,p.payment_date::text,p.note,p.linked_transaction_id,
				bi.total_price,bi.name,t.name,t.id
			FROM budget_item_payments p
			JOIN budget_items bi ON bi.id=p.item_id
			JOIN budget_groups bg ON bg.id=bi.group_id
			JOIN budget_sub_events se ON se.id=bg.sub_event_id
			JOIN savings_targets t ON t.id=se.target_id
			WHERE p.id=$1 AND t.id_user=$2 FOR UPDATE OF p,bi`, payment.ID, idUser).
			Scan(&payment.ID, &payment.ItemID, &payment.Owner, &payment.Amount, &payment.PaymentDate, &payment.Note, &linked, &currentPrice, &itemName, &eventName, &targetID)
		if err != nil {
			if err == sql.ErrNoRows {
				return payment, fmt.Errorf("Pembayaran tidak ditemukan.")
			}
			return payment, err
		}
		// Keep owner/amount etc from the validated payload, but lock/read by stored row.
		payment.Owner = stringValue(payload["owner"])
		payment.Amount, _ = savingsInteger(payload["amount"])
		payment.PaymentDate = strings.TrimSpace(stringValue(payload["payment_date"]))
		payment.Note = strings.TrimSpace(stringValue(payload["note"]))
		itemID = payment.ItemID
		if linked.Valid {
			id := linked.Int64
			payment.LinkedTransactionID = &id
		}
		description := budgetEventDescription(eventName, itemName, payment.Note)
		if linked.Valid {
			result, err := tx.Exec(`UPDATE transaksi SET tanggal=$1,keterangan=$2,kategori=$3,kredit_debit=$4,owner=$5,category_scope=$6,target_id=$7
				WHERE id_transaksi=$8 AND id_user=$9`, payment.PaymentDate, description, eventName, -payment.Amount, payment.Owner, budgetPaymentScope, targetID, linked.Int64, idUser)
			if err != nil {
				return payment, err
			}
			count, _ := result.RowsAffected()
			if count == 0 {
				// Linked transaction may have been removed; recreate it atomically.
				newID, err := createBudgetPaymentTransaction(tx, idUser, targetID, eventName, itemName, payment)
				if err != nil {
					return payment, err
				}
				if _, err := tx.Exec(`UPDATE budget_item_payments SET linked_transaction_id=$1 WHERE id=$2`, newID, payment.ID); err != nil {
					return payment, err
				}
				payment.LinkedTransactionID = &newID
			}
		} else {
			newID, err := createBudgetPaymentTransaction(tx, idUser, targetID, eventName, itemName, payment)
			if err != nil {
				return payment, err
			}
			if _, err := tx.Exec(`UPDATE budget_item_payments SET linked_transaction_id=$1 WHERE id=$2`, newID, payment.ID); err != nil {
				return payment, err
			}
			payment.LinkedTransactionID = &newID
		}
		if _, err := tx.Exec(`UPDATE budget_item_payments SET owner=$1,amount=$2,payment_date=$3,note=$4,updated_at=NOW() WHERE id=$5`,
			payment.Owner, payment.Amount, payment.PaymentDate, payment.Note, payment.ID); err != nil {
			return payment, err
		}
	} else {
		err := tx.QueryRow(`SELECT bi.id,bi.total_price,bi.name,t.name,t.id
			FROM budget_items bi
			JOIN budget_groups bg ON bg.id=bi.group_id
			JOIN budget_sub_events se ON se.id=bg.sub_event_id
			JOIN savings_targets t ON t.id=se.target_id
			WHERE bi.id=$1 AND t.id_user=$2 FOR UPDATE OF bi`, payment.ItemID, idUser).
			Scan(&itemID, &currentPrice, &itemName, &eventName, &targetID)
		if err != nil {
			if err == sql.ErrNoRows {
				return payment, fmt.Errorf("Item anggaran tidak ditemukan.")
			}
			return payment, err
		}
		txID, err := nextBudgetTransactionID(tx)
		if err != nil {
			return payment, err
		}
		description := budgetEventDescription(eventName, itemName, payment.Note)
		if _, err := tx.Exec(`INSERT INTO transaksi (id_transaksi,id_user,tanggal,keterangan,kategori,kredit_debit,owner,category_scope,target_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, txID, idUser, payment.PaymentDate, description, eventName, -payment.Amount, payment.Owner, budgetPaymentScope, targetID); err != nil {
			return payment, err
		}
		if err := tx.QueryRow(`INSERT INTO budget_item_payments (item_id,owner,amount,payment_date,note,linked_transaction_id)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,payment_date::text`, payment.ItemID, payment.Owner, payment.Amount, payment.PaymentDate, payment.Note, txID).
			Scan(&payment.ID, &payment.PaymentDate); err != nil {
			return payment, err
		}
		payment.LinkedTransactionID = &txID
		itemID = payment.ItemID
	}

	var actualTotal int64
	if err := tx.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM budget_item_payments WHERE item_id=$1`, itemID).Scan(&actualTotal); err != nil {
		return payment, err
	}
	if actualTotal > currentPrice {
		if _, err := tx.Exec(`UPDATE budget_items SET total_price=$1,updated_at=NOW() WHERE id=$2`, actualTotal, itemID); err != nil {
			return payment, err
		}
	}
	if err := tx.Commit(); err != nil {
		return payment, err
	}
	return payment, nil
}

func nextBudgetTransactionID(tx *sql.Tx) (int64, error) {
	var id int64
	if err := tx.QueryRow(`SELECT COALESCE(MAX(id_transaksi),0)+1 FROM transaksi`).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func createBudgetPaymentTransaction(tx *sql.Tx, idUser, targetID int64, eventName, itemName string, payment models.BudgetPayment) (int64, error) {
	txID, err := nextBudgetTransactionID(tx)
	if err != nil {
		return 0, err
	}
	description := budgetEventDescription(eventName, itemName, payment.Note)
	if _, err := tx.Exec(`INSERT INTO transaksi (id_transaksi,id_user,tanggal,keterangan,kategori,kredit_debit,owner,category_scope,target_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, txID, idUser, payment.PaymentDate, description, eventName, -payment.Amount, payment.Owner, budgetPaymentScope, targetID); err != nil {
		return 0, err
	}
	return txID, nil
}

func deleteBudgetPayment(payload map[string]interface{}) (bool, error) {
	id, idUser := ParseInt64(payload["id"]), ParseInt64(payload["id_user"])
	tx, err := database.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(918273645)`); err != nil {
		return false, err
	}
	var linked sql.NullInt64
	if err := tx.QueryRow(`SELECT p.linked_transaction_id
		FROM budget_item_payments p
		JOIN budget_items bi ON bi.id=p.item_id
		JOIN budget_groups bg ON bg.id=bi.group_id
		JOIN budget_sub_events se ON se.id=bg.sub_event_id
		JOIN savings_targets t ON t.id=se.target_id
		WHERE p.id=$1 AND t.id_user=$2 FOR UPDATE OF p`, id, idUser).Scan(&linked); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("Pembayaran tidak ditemukan.")
		}
		return false, err
	}
	if linked.Valid {
		if _, err := tx.Exec(`DELETE FROM transaksi WHERE id_transaksi=$1 AND id_user=$2`, linked.Int64, idUser); err != nil {
			return false, err
		}
	}
	if _, err := tx.Exec(`DELETE FROM budget_item_payments WHERE id=$1`, id); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
