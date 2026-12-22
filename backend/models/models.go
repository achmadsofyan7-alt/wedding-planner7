package models

type User struct {
	IDUser   int64  `json:"id_user"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

type Pengantin struct {
	ID                   int64  `json:"id"`
	IDUser               int64  `json:"id_user"`
	CalonPengantinPria   string `json:"calon_pengantin_pria"`
	CalonPengantinWanita string `json:"calon_pengantin_wanita"`
	TanggalPernikahan    string `json:"tanggal_pernikahan"`
	Lokasi               string `json:"Lokasi"` // frontend uses 'Lokasi' with uppercase L
}

type Tamu struct {
	ID         int64  `json:"id"`
	IDUser     int64  `json:"id_user"`
	NamaTamu   string `json:"nama_tamu"`
	Kategori   string `json:"kategori"`
	Kontak     string `json:"kontak"`
	Konfirmasi string `json:"konfirmasi"`
}

type Transaksi struct {
	IDTransaksi   int64   `json:"id_transaksi"`
	IDUser        int64   `json:"id_user"`
	Tanggal       string  `json:"tanggal"`
	Keterangan    string  `json:"Keterangan"` // frontend uses 'Keterangan'
	Kategori      string  `json:"Kategori"`   // frontend uses 'Kategori'
	KreditDebit   float64 `json:"Kredit_Debit"`
	Owner         string  `json:"owner"`
	CategoryScope string  `json:"category_scope"`
	TargetID      *int64  `json:"target_id"`
}

type SavingsTarget struct {
	ID          int64               `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	IsDefault   bool                `json:"is_default"`
	TargetTotal int64               `json:"target_total"`
	Items       []SavingsTargetItem `json:"items"`
}

type SavingsTargetItem struct {
	ID              int64                 `json:"id"`
	TargetID        int64                 `json:"target_id"`
	Name            string                `json:"name"`
	TargetVian      int64                 `json:"target_vian"`
	TargetVio       int64                 `json:"target_vio"`
	TargetTotal     int64                 `json:"target_total"`
	ContributedVian int64                 `json:"contributed_vian"`
	ContributedVio  int64                 `json:"contributed_vio"`
	Contributions   []SavingsContribution `json:"contributions,omitempty"`
}

type SavingsContribution struct {
	ID     int64  `json:"id"`
	ItemID int64  `json:"item_id"`
	Owner  string `json:"owner"`
	Amount int64  `json:"amount"`
	Date   string `json:"date"`
	Note   string `json:"note"`
}

type BudgetPayment struct {
	ID                  int64  `json:"id"`
	ItemID              int64  `json:"item_id"`
	Owner               string `json:"owner"`
	Amount              int64  `json:"amount"`
	PaymentDate         string `json:"payment_date"`
	Note                string `json:"note"`
	LinkedTransactionID *int64 `json:"linked_transaction_id,omitempty"`
}

type BudgetItem struct {
	ID          int64           `json:"id"`
	GroupID     int64           `json:"group_id"`
	Name        string          `json:"name"`
	TotalPrice  int64           `json:"total_price"`
	Notes       string          `json:"notes"`
	SortOrder   int             `json:"sort_order"`
	ActualVian  int64           `json:"actual_vian"`
	ActualVio   int64           `json:"actual_vio"`
	ActualTotal int64           `json:"actual_total"`
	Status      string          `json:"status"`
	Payments    []BudgetPayment `json:"payments"`
}

type BudgetGroup struct {
	ID          int64        `json:"id"`
	SubEventID  int64        `json:"sub_event_id"`
	Name        string       `json:"name"`
	SortOrder   int          `json:"sort_order"`
	Items       []BudgetItem `json:"items"`
	TotalPrice  int64        `json:"total_price"`
	ActualTotal int64        `json:"actual_total"`
	DoneCount   int          `json:"done_count"`
}

type BudgetSubEvent struct {
	ID          int64         `json:"id"`
	TargetID    int64         `json:"target_id"`
	Name        string        `json:"name"`
	SortOrder   int           `json:"sort_order"`
	Groups      []BudgetGroup `json:"groups"`
	TotalPrice  int64         `json:"total_price"`
	ActualTotal int64         `json:"actual_total"`
	DoneCount   int           `json:"done_count"`
	ItemCount   int           `json:"item_count"`
}

type BudgetEvent struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	IsDefault   bool             `json:"is_default"`
	SubEvents   []BudgetSubEvent `json:"sub_events"`
	TotalPrice  int64            `json:"total_price"`
	ActualTotal int64            `json:"actual_total"`
	DoneCount   int              `json:"done_count"`
	ItemCount   int              `json:"item_count"`
}

type Rencana struct {
	ID           int64  `json:"id"`
	IDUser       int64  `json:"id_user"`
	TugasRencana string `json:"TugasRencana"` // frontend uses 'TugasRencana'
	TglDeadline  string `json:"tgl_deadline"`
	Status       string `json:"status"` // 'selesai' | 'pending'
}

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Token   string      `json:"token,omitempty"`
	User    interface{} `json:"user,omitempty"`
}
