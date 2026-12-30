package assets

import (
	"errors"
	"testing"
)

func TestPaymentRequiresReviewOnRepeatedCharge(t *testing.T) {
	ctx := t.Context()
	st := importStore(t)
	node, err := st.Save(ctx, sampleAsset("edge", "Alpha"), true)
	if err != nil {
		t.Fatal(err)
	}

	entry := PaymentEntry{Payment: Payment{
		ServerID: node.ID, Currency: "JPY", AmountMinor: 1500, PaidOn: "2028-02-29",
		NextDueOn: node.Billing.DueOn, ExpiresOn: node.Billing.ExpiresOn,
	}, ExpectedBilling: &node.Billing}
	// Two tabs can read the same ledger before either one saves.
	start := make(chan struct{})
	attempts := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			attempts <- st.RecordPayment(ctx, entry)
		}()
	}
	close(start)
	saved, conflicts := 0, 0
	for range 2 {
		err := <-attempts
		switch {
		case err == nil:
			saved++
		case errors.Is(err, ErrPaymentConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if saved != 1 || conflicts != 1 {
		t.Fatalf("saved %d, conflicts %d", saved, conflicts)
	}

	entry.Note = "different note"
	entry.NextDueOn = "2028-03-29"
	if err := st.RecordPayment(ctx, entry); !errors.Is(err, ErrPaymentConflict) {
		t.Fatalf("duplicate changed dates: %v", err)
	}
	current, err := st.Get(ctx, node.ID)
	if err != nil || current.Billing != node.Billing {
		t.Fatalf("failed entry changed billing: %v, %v", current.Billing, err)
	}

	entry.ConfirmedMatches = 1
	if err := st.RecordPayment(ctx, entry); err != nil {
		t.Fatal(err)
	}
	entry.ExpectedBilling = nil
	if err := st.RecordPayment(ctx, entry); !errors.Is(err, ErrPaymentConflict) {
		t.Fatalf("replayed confirmation: %v", err)
	}
	// The database stores entry timestamps to the nearest second.
	if _, err := st.DB.Exec("UPDATE payments SET created_at = 100"); err != nil {
		t.Fatal(err)
	}
	receipts, err := st.Payments(ctx, node.ID)
	if err != nil || len(receipts) != 2 {
		t.Fatalf("receipts %d, err %v", len(receipts), err)
	}
	if receipts[0].Note != entry.Note {
		t.Fatal("most recently recorded payment must come first when timestamps match")
	}
	var audited int
	if err := st.DB.QueryRow("SELECT count(*) FROM audit_logs WHERE action='payment.created'").Scan(&audited); err != nil || audited != 2 {
		t.Fatalf("audit entries %d, err %v", audited, err)
	}
}

func TestPaymentMatchesAreScopedAndRejectStaleBilling(t *testing.T) {
	ctx := t.Context()
	st := importStore(t)
	a, err := st.Save(ctx, sampleAsset("edge", "Alpha"), true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.Save(ctx, sampleAsset("edge", "Beta"), true)
	if err != nil {
		t.Fatal(err)
	}
	entry := PaymentEntry{Payment: Payment{
		ServerID: a.ID, Currency: "JPY", AmountMinor: 1500, PaidOn: "2028-02-28",
		NextDueOn: "2028-03-29", ExpiresOn: "2028-04-01",
	}, ExpectedBilling: &a.Billing}
	if err := st.RecordPayment(ctx, entry); err != nil {
		t.Fatal(err)
	}
	other := entry
	other.ServerID = b.ID
	if err := st.RecordPayment(ctx, other); err != nil {
		t.Fatalf("different provider: %v", err)
	}
	entry.AmountMinor++
	if err := st.RecordPayment(ctx, entry); !errors.Is(err, ErrPaymentConflict) {
		t.Fatalf("stale dates allowed: %v", err)
	}
	updated, err := st.Get(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	entry.ExpectedBilling = &updated.Billing
	if err := st.RecordPayment(ctx, entry); err != nil {
		t.Fatalf("different amount: %v", err)
	}
	entry.PaidOn = "2028-02-29"
	if err := st.RecordPayment(ctx, entry); err != nil {
		t.Fatalf("different date: %v", err)
	}
}
