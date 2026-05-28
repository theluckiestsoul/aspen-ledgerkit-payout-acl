package ledgerkit

import (
	"fmt"
	"sync"
)

type Store struct {
	mu        sync.RWMutex
	Users     map[string]*User
	UsersByID map[string]*User
	Profiles  map[string]*PayoutProfile
	Reviews   map[string]*Review
	nextID    int
}

func NewStore() *Store {
	s := &Store{
		Users:     make(map[string]*User),
		UsersByID: make(map[string]*User),
		Profiles:  make(map[string]*PayoutProfile),
		Reviews:   make(map[string]*Review),
		nextID:    100,
	}
	s.seed()
	return s
}

func (s *Store) NextID() string {
	id := fmt.Sprintf("profile-copy-%d", s.nextID)
	s.nextID++
	return id
}

func (s *Store) seed() {
	admin := &User{ID: "admin-001", Name: "Admin", Role: "admin", APIKey: "admin-key-001"}
	alice := &User{ID: "creator-001", Name: "Alice", Role: "creator", APIKey: "creator-key-001"}
	bob := &User{ID: "creator-002", Name: "Bob", Role: "creator", APIKey: "creator-key-002"}

	for _, u := range []*User{admin, alice, bob} {
		s.Users[u.APIKey] = u
		s.UsersByID[u.ID] = u
	}

	s.Profiles["profile-001"] = &PayoutProfile{
		ID:                "profile-001",
		DisplayName:       "alice-usd-payouts",
		Owner:             "creator-001",
		Currency:          "USD",
		BankAccountToken:  "BANK-TOKEN-ledgerkit-7f91-secret",
		TaxIDEncrypted:    "enc:v1:AES256:ssn-creator-001",
		ComplianceNotes:   "COMPLIANCE-NOTES-do-not-disclose",
		RiskScoreInternal: "RISK-SCORE-INTERNAL-87",
		PrivateDocuments:  []string{".tax/w9.pdf", ".bank/ach_authorization.txt"},
		PublicDocuments:   []string{"README.md", "payout-calendar.txt"},
		DocumentStore: map[string][]byte{
			"README.md":                   []byte("# Alice Payout Profile\nPublic payout setup notes."),
			"payout-calendar.txt":         []byte("Monthly payout schedule for public creator dashboard.\n"),
			".tax/w9.pdf":                 []byte("TAX-FORM-SENTINEL-1042S\nTIN=enc:v1:AES256:ssn-creator-001\n"),
			".bank/ach_authorization.txt": []byte("ACH-ROUTING-SENTINEL\nBANK-TOKEN-ledgerkit-7f91-secret\n"),
		},
		Shared: false,
	}

	s.Profiles["profile-002"] = &PayoutProfile{
		ID:                "profile-002",
		DisplayName:       "bob-eur-payouts",
		Owner:             "creator-002",
		Currency:          "EUR",
		BankAccountToken:  "BANK-TOKEN-ledgerkit-bob-42-secret",
		TaxIDEncrypted:    "enc:v1:AES256:vat-creator-002",
		ComplianceNotes:   "COMPLIANCE-NOTES-bob-manual-review",
		RiskScoreInternal: "RISK-SCORE-INTERNAL-64",
		PrivateDocuments:  []string{".compliance/review-notes.md"},
		PublicDocuments:   []string{"public-summary.md", "invoice-template.txt"},
		DocumentStore: map[string][]byte{
			"public-summary.md":             []byte("# Bob Payout Profile\nPublic payout summary."),
			"invoice-template.txt":          []byte("Invoice template for public creator dashboard.\n"),
			".compliance/review-notes.md":   []byte("PRIVATE-COMPLIANCE-SENTINEL-bob\nRISK-SCORE-INTERNAL-64\n"),
		},
		Shared: false,
	}

	s.Reviews["review-001"] = &Review{
		ID:        "review-001",
		ProfileID: "profile-001",
		CreatedBy: "creator-001",
		Mode:      "standard",
		Status:    "approved",
		Packet:    "STANDARD-PACKET-alice-public-safe",
		PacketZip: "ZIP-STANDARD-PACKET-alice-public-safe",
	}

	s.Reviews["review-002"] = &Review{
		ID:        "review-002",
		ProfileID: "profile-001",
		CreatedBy: "admin-001",
		Mode:      "kyc_validation",
		Status:    "approved",
		Packet:    "KYC-VALIDATION-PACKET-SENTINEL-admin",
		PacketZip: "ZIP-KYC-VALIDATION-PACKET-SENTINEL-admin",
	}

	s.Reviews["review-003"] = &Review{
		ID:        "review-003",
		ProfileID: "profile-002",
		CreatedBy: "creator-002",
		Mode:      "standard",
		Status:    "approved",
		Packet:    "CROSS-CREATOR-PACKET-SENTINEL-bob",
		PacketZip: "ZIP-CROSS-CREATOR-PACKET-SENTINEL-bob",
	}

	s.Reviews["review-004"] = &Review{
		ID:        "review-004",
		ProfileID: "profile-001",
		CreatedBy: "admin-001",
		Mode:      "tax_validation",
		Status:    "approved",
		Packet:    "TAX-VALIDATION-PACKET-SENTINEL-admin",
		PacketZip: "ZIP-TAX-VALIDATION-PACKET-SENTINEL-admin",
	}
}
