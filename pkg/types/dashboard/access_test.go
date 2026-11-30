package dashboard

import (
	"errors"
	"fmt"
	"testing"
)

func TestVisibleAndWrite(t *testing.T) {
	owned := &Config{
		Owner: "alice",
		Shares: []Share{
			{Username: "bob", Write: true},
			{Username: "cara", Write: false},
		},
	}
	if !Visible(owned, "", "alice") || !CanWrite(owned, "", "alice") || !CanDelete(owned, "", "alice") {
		t.Fatal("owner should see, edit, and delete")
	}
	if !Visible(owned, "", "bob") || !CanWrite(owned, "", "bob") || CanDelete(owned, "", "bob") {
		t.Fatal("write share should edit but not delete")
	}
	if !Visible(owned, "", "cara") || CanWrite(owned, "", "cara") || CanDelete(owned, "", "cara") {
		t.Fatal("read share should be view only")
	}
	if Visible(owned, "", "dave") || CanWrite(owned, "", "dave") {
		t.Fatal("stranger should not see the dashboard")
	}

	legacy := &Config{}
	if !Visible(legacy, "", "dave") || !CanWrite(legacy, "", "dave") || !CanDelete(legacy, "", "dave") {
		t.Fatal("legacy dashboard stays open to a named caller")
	}
	if Visible(legacy, "", " ") || CanWrite(owned, "", "") {
		t.Fatal("blank username has no access")
	}
}

func TestApplyOwnershipCreate(t *testing.T) {
	incoming := &Config{
		Title: "kitchen",
		Owner: "mallory",
		Shares: []Share{
			{Username: " bob ", Write: true},
			{Username: "", Write: true},
		},
	}
	if err := ApplyOwnership(nil, incoming, "id-alice", "alice"); err != nil {
		t.Fatal(err)
	}
	if incoming.Owner != "alice" || incoming.OwnerID != "id-alice" {
		t.Fatalf("owner %q id %q", incoming.Owner, incoming.OwnerID)
	}
	if len(incoming.Shares) != 1 || incoming.Shares[0].Username != "bob" || !incoming.Shares[0].Write {
		t.Fatalf("shares %+v", incoming.Shares)
	}
	if incoming.Title != "kitchen" {
		t.Fatal("title changed")
	}
}

func TestApplyOwnershipUpdate(t *testing.T) {
	stored := &Config{
		Owner: "alice",
		Title: "old",
		Shares: []Share{
			{Username: "bob", Write: true},
			{Username: "cara", Write: false},
		},
	}

	ownerEdit := &Config{Owner: "dave", Title: "new", Shares: []Share{{Username: "erin", Write: false}}}
	if err := ApplyOwnership(stored, ownerEdit, "", "alice"); err != nil {
		t.Fatal(err)
	}
	if ownerEdit.Owner != "alice" || ownerEdit.Title != "new" || len(ownerEdit.Shares) != 1 || ownerEdit.Shares[0].Username != "erin" {
		t.Fatalf("owner edit %+v", ownerEdit)
	}

	kept := &Config{Owner: "alice", Title: "layout", Shares: nil}
	if err := ApplyOwnership(stored, kept, "", "alice"); err != nil {
		t.Fatal(err)
	}
	if !SameShares(kept.Shares, stored.Shares) {
		t.Fatalf("nil shares were not kept: %+v", kept.Shares)
	}

	writeEdit := &Config{Owner: "bob", Title: "moved", Shares: []Share{{Username: "erin", Write: true}}}
	if err := ApplyOwnership(stored, writeEdit, "", "bob"); err != nil {
		t.Fatal(err)
	}
	if writeEdit.Owner != "alice" || writeEdit.Title != "moved" || !SameShares(writeEdit.Shares, stored.Shares) {
		t.Fatalf("write share edit %+v", writeEdit)
	}

	readEdit := &Config{Title: "nope"}
	err := ApplyOwnership(stored, readEdit, "", "cara")
	if !errors.Is(err, ErrDashboardReadOnly) {
		t.Fatalf("read share: %v", err)
	}
	err = ApplyOwnership(stored, &Config{}, "", "dave")
	if !errors.Is(err, ErrDashboardDenied) {
		t.Fatalf("stranger: %v", err)
	}
}

func TestApplyOwnershipLegacy(t *testing.T) {
	stored := &Config{Title: "old"}

	widgetSave := &Config{Title: "layout", Owner: "", Shares: []Share{{Username: "bob", Write: true}}}
	if err := ApplyOwnership(stored, widgetSave, "", "alice"); err != nil {
		t.Fatal(err)
	}
	if widgetSave.Owner != "" || widgetSave.Shares != nil || widgetSave.Title != "layout" {
		t.Fatalf("widget save claimed the dashboard: %+v", widgetSave)
	}

	claim := &Config{Owner: "alice", Shares: []Share{{Username: "bob", Write: false}}}
	if err := ApplyOwnership(stored, claim, "id-alice", "alice"); err != nil {
		t.Fatal(err)
	}
	if claim.Owner != "alice" || claim.OwnerID != "id-alice" || len(claim.Shares) != 1 {
		t.Fatalf("claim %+v", claim)
	}

	err := ApplyOwnership(stored, &Config{Owner: "bob"}, "", "alice")
	if !errors.Is(err, ErrOwnerMismatch) {
		t.Fatalf("mismatch: %v", err)
	}
}

func TestSanitizeSharesRejects(t *testing.T) {
	incoming := &Config{Shares: []Share{{Username: "alice", Write: true}}}
	if err := ApplyOwnership(nil, incoming, "", "alice"); !errors.Is(err, ErrInvalidShare) {
		t.Fatalf("self share: %v", err)
	}
	incoming = &Config{Shares: []Share{{Username: "bob"}, {Username: "bob"}}}
	if err := ApplyOwnership(nil, incoming, "", "alice"); !errors.Is(err, ErrInvalidShare) {
		t.Fatalf("duplicate: %v", err)
	}
	incoming = &Config{Shares: []Share{{Username: "bob smith"}}}
	if err := ApplyOwnership(nil, incoming, "", "alice"); !errors.Is(err, ErrInvalidShare) {
		t.Fatalf("space: %v", err)
	}
}

func TestShareLimitIgnoresBlankRows(t *testing.T) {
	shares := make([]Share, 0, maxShares+2)
	for i := 0; i < maxShares; i++ {
		shares = append(shares, Share{Username: fmt.Sprintf("user-%d", i), Write: i%2 == 0})
	}
	shares = append(shares, Share{Username: "  "}, Share{Username: ""})
	incoming := &Config{Shares: shares}
	if err := ApplyOwnership(nil, incoming, "", "owner"); err != nil {
		t.Fatal(err)
	}
	if len(incoming.Shares) != maxShares {
		t.Fatalf("kept %d", len(incoming.Shares))
	}

	shares = append(shares, Share{Username: "one-more"})
	incoming = &Config{Shares: shares}
	if err := ApplyOwnership(nil, incoming, "", "owner"); !errors.Is(err, ErrInvalidShare) {
		t.Fatalf("over cap: %v", err)
	}
}

func TestOwnerIDSurvivesRename(t *testing.T) {
	stored := &Config{Owner: "alice", OwnerID: "u1", Shares: []Share{{Username: "bob", UserID: "u2", Write: true}}}
	if !Visible(stored, "u1", "alice2") || !CanWrite(stored, "u1", "alice2") || !CanDelete(stored, "u1", "alice2") {
		t.Fatal("owner id should still match after a rename")
	}
	if Visible(stored, "u9", "alice") || CanWrite(stored, "u9", "alice") {
		t.Fatal("a new account must not inherit the old username")
	}
	if !CanWrite(stored, "u2", "robert") || CanDelete(stored, "u2", "robert") {
		t.Fatal("write share should follow the user id")
	}

	edit := &Config{Owner: "mallory", OwnerID: "u9", Title: "kept", Shares: nil}
	if err := ApplyOwnership(stored, edit, "u1", "alice2"); err != nil {
		t.Fatal(err)
	}
	if edit.Owner != "alice2" || edit.OwnerID != "u1" || !SameShares(edit.Shares, stored.Shares) {
		t.Fatalf("owner save %+v", edit)
	}
}

func TestRenameAndDropUser(t *testing.T) {
	cfg := &Config{
		Owner: "alice",
		Shares: []Share{
			{Username: "bob", Write: false},
			{Username: "bob", UserID: "u2", Write: true},
			{Username: "cara", UserID: "u3", Write: true},
		},
	}
	if !RenameUser(cfg, "u1", "alice", "alice2") {
		t.Fatal("expected the owner to be renamed")
	}
	if cfg.Owner != "alice2" || cfg.OwnerID != "u1" {
		t.Fatalf("owner %+v", cfg)
	}
	if !RenameUser(cfg, "u2", "bob", "bobby") {
		t.Fatal("expected the share to be renamed")
	}
	if len(cfg.Shares) != 2 || cfg.Shares[0].Username != "bobby" || cfg.Shares[0].UserID != "u2" || !cfg.Shares[0].Write {
		t.Fatalf("merged share %+v", cfg.Shares)
	}
	if cfg.Shares[1].Username != "cara" {
		t.Fatalf("cara was dropped: %+v", cfg.Shares)
	}
	if RenameUser(cfg, "u2", "bob", "bobby") {
		t.Fatal("second rename should be a no-op")
	}

	owned := &Config{Owner: "bob", Shares: []Share{{Username: "cara", Write: true}}}
	if !DropUser(owned, "u2", "bob") {
		t.Fatal("expected to record the deleted owner")
	}
	if owned.OwnerID != "u2" || Visible(owned, "u9", "bob") || !Visible(owned, "u2", "bob") {
		t.Fatalf("dropped owner %+v", owned)
	}
	shared := &Config{Owner: "alice", OwnerID: "u1", Shares: []Share{{Username: "bob", Write: true}, {Username: "cara", Write: false}}}
	if !DropUser(shared, "u2", "bob") {
		t.Fatal("expected to remove the share")
	}
	if len(shared.Shares) != 1 || shared.Shares[0].Username != "cara" {
		t.Fatalf("shares %+v", shared.Shares)
	}
}
