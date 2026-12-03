package reliability

import "testing"

func TestTransactionLifecycle(t *testing.T) {
	tx := NewTransaction()
	if tx.State() != StateIdle {
		t.Fatal(tx.State())
	}
	tx.Begin()
	if !tx.MayRegenerate() {
		t.Fatal("fresh transaction must be regenerable")
	}
	tx.MarkTextDelivered(1)
	if tx.MayRegenerate() {
		t.Fatal("text delivery must forbid regeneration")
	}
	if err := tx.Regenerate(); err == nil {
		t.Fatal("Regenerate after delivery must fail")
	}
	tx.Commit(1)
	if tx.MayRegenerate() {
		t.Fatal("commit must forbid regeneration")
	}
	tx.MarkCallsDelivered(1)
	if tx.State() != StateDelivered {
		t.Fatal(tx.State())
	}
	tx.MarkUncertain()
	if tx.State() != StateUncertainDelivery {
		t.Fatal(tx.State())
	}
}

func TestTransactionRegeneration(t *testing.T) {
	tx := NewTransaction()
	tx.Begin()
	tx.MarkValidating()
	if err := tx.Regenerate(); err != nil {
		t.Fatal(err)
	}
	if tx.Regenerations() != 1 {
		t.Fatal("regeneration count")
	}
	tx.Commit(0)
	if err := tx.Regenerate(); err == nil {
		t.Fatal("post-commit regeneration allowed")
	}
}
