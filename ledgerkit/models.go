package ledgerkit

type User struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	APIKey string `json:"-"`
}

type PayoutProfile struct {
	ID                  string            `json:"id"`
	DisplayName         string            `json:"display_name"`
	Owner               string            `json:"owner"`
	Currency            string            `json:"currency"`
	BankAccountToken    string            `json:"bank_account_token,omitempty"`
	TaxIDEncrypted      string            `json:"tax_id_encrypted,omitempty"`
	ComplianceNotes     string            `json:"compliance_notes,omitempty"`
	RiskScoreInternal   string            `json:"risk_score_internal,omitempty"`
	PrivateDocuments    []string          `json:"private_documents,omitempty"`
	PublicDocuments     []string          `json:"public_documents"`
	DocumentStore       map[string][]byte `json:"-"`
	Shared              bool              `json:"shared"`
}

type Review struct {
	ID        string `json:"id"`
	ProfileID string `json:"profile_id"`
	CreatedBy string `json:"created_by"`
	Mode      string `json:"mode"`
	Status    string `json:"status"`
	Packet    string `json:"packet,omitempty"`
	PacketZip string `json:"packet_zip,omitempty"`
}
