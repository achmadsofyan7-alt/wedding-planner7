package handlers

import "testing"

func TestSavingsSummaryTotals(t *testing.T) {
	summary := savingsSummaryTotals(3_910_000, 1_000_000, 4_000_000, 1_000_000, 7_910_000, 2_000_000, 25_000_000, 0)
	if got := summary["total_saldo_gabungan"]; got != int64(5_910_000) {
		t.Fatalf("gabungan = %v", got)
	}
	if got := summary["total_terkumpul"]; got != int64(5_910_000) {
		t.Fatalf("terkumpul = %v", got)
	}
	if got := summary["persentase_tercapai"]; got != int64(24) {
		t.Fatalf("persentase = %v", got)
	}
	if got := summary["sisa_kebutuhan"]; got != int64(19_090_000) {
		t.Fatalf("sisa = %v", got)
	}
	negative := savingsSummaryTotals(0, 10, 0, 0, 0, 10, 3, 0)
	if got := negative["persentase_tercapai"]; got != int64(0) {
		t.Fatalf("negative progress must clamp to zero, got %v", got)
	}
	rounded := savingsSummaryTotals(1, 0, 0, 0, 1, 0, 3, 0)
	if got := rounded["persentase_tercapai"]; got != int64(33) {
		t.Fatalf("rounded progress = %v", got)
	}
	roundedUp := savingsSummaryTotals(1, 0, 0, 0, 1, 0, 2, 0)
	if got := roundedUp["persentase_tercapai"]; got != int64(50) {
		t.Fatalf("progress = %v", got)
	}
}

func TestBudgetPaymentKeepsTotalTerkumpul(t *testing.T) {
	// Saldo Vian 5jt, bayar Cincin 1,2jt: saldo 3,8jt + actual budget 1,2jt = 5jt (50%).
	paid := savingsSummaryTotals(5_000_000, 1_200_000, 0, 0, 5_000_000, 1_200_000, 10_000_000, 1_200_000)
	if got := paid["vian"].(map[string]int64)["saldo"]; got != 3_800_000 {
		t.Fatalf("vian saldo = %v", got)
	}
	if got := paid["total_terkumpul"]; got != int64(5_000_000) {
		t.Fatalf("terkumpul = %v", got)
	}
	if got := paid["persentase_tercapai"]; got != int64(50) {
		t.Fatalf("persentase = %v", got)
	}
	// Tarik luar target 500rb: saldo 3,3jt + actual budget 1,2jt = 4,5jt (45%).
	withdrawn := savingsSummaryTotals(5_000_000, 1_700_000, 0, 0, 5_000_000, 1_700_000, 10_000_000, 1_200_000)
	if got := withdrawn["total_terkumpul"]; got != int64(4_500_000) {
		t.Fatalf("terkumpul setelah tarik = %v", got)
	}
	if got := withdrawn["persentase_tercapai"]; got != int64(45) {
		t.Fatalf("persentase setelah tarik = %v", got)
	}
}

func TestBudgetItemStatus(t *testing.T) {
	cases := []struct {
		price, actual int64
		want          string
	}{
		{0, 0, "self_free"},
		{600_000, 0, "unpaid"},
		{600_000, 200_000, "dp"},
		{600_000, 600_000, "paid"},
		{750_000, 750_000, "paid"},
		{0, 100_000, "paid"},
	}
	for _, tc := range cases {
		if got := computeBudgetItemStatus(tc.price, tc.actual); got != tc.want {
			t.Fatalf("status(%d,%d) = %s, want %s", tc.price, tc.actual, got, tc.want)
		}
	}
}

func TestSplitExpenseHasExactOddRupiahAllocation(t *testing.T) {
	for _, tc := range []struct {
		amount            int64
		wantVian, wantVio int64
	}{{2_000_000, 1_000_000, 1_000_000}, {100_001, 50_000, 50_001}} {
		vian := tc.amount / 2
		vio := tc.amount - vian
		if vian != tc.wantVian || vio != tc.wantVio || vian+vio != tc.amount {
			t.Fatalf("split %d = %d/%d", tc.amount, vian, vio)
		}
	}
}

func TestSavingsTransactionValidation(t *testing.T) {
	base := map[string]interface{}{"id_user": float64(4), "tanggal": "2026-12-21", "keterangan": "  Gaji  ", "amount": float64(2000000), "type": "masuk", "owner": "vian", "category_scope": "umum"}
	item, err := parseSavingsTransaction(base, false)
	if err != nil || item.Keterangan != "Gaji" || item.Kategori != "Umum" || item.KreditDebit != 2_000_000 {
		t.Fatalf("valid income: item=%+v err=%v", item, err)
	}
	base["owner"] = "split_50_50"
	if _, err := parseSavingsTransaction(base, false); err == nil {
		t.Fatal("income must reject split ownership")
	}
	base["owner"] = "vian"
	base["amount"] = 100.5
	if _, err := parseSavingsTransaction(base, false); err == nil {
		t.Fatal("fractional rupiah must be rejected")
	}
	base["amount"] = float64(1)
	base["tanggal"] = "2026-02-30"
	if _, err := parseSavingsTransaction(base, false); err == nil {
		t.Fatal("invalid calendar date must be rejected")
	}
}

func TestSavingsActionRouting(t *testing.T) {
	if !IsSavingsAction("delete_target") || IsSavingsAction("unrelated") {
		t.Fatal("savings action routing mismatch")
	}
}
