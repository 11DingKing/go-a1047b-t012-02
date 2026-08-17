package service

import (
	"testing"
	"time"

	"arcticexpress/internal/domain"
)

// assertNoBlankEntries fails when the manifest carries a line the broker cannot
// declare: every entry must name a booking, a forwarder and a positive TEU.
func assertNoBlankEntries(t *testing.T, m *domain.Manifest) {
	t.Helper()
	for i, e := range m.Entries {
		if e.BookingID == "" || e.ForwarderID == "" || e.TEU <= 0 {
			t.Fatalf("manifest entry[%d] is blank: %+v (all entries %+v)", i, e, m.Entries)
		}
	}
}

// TestManifestListsOnlyConfirmedBookings covers the cargo manifest content: it
// must contain exactly one line per confirmed booking on the voyage, with no
// filler lines and nothing for bookings that are not confirmed yet.
func TestManifestListsOnlyConfirmedBookings(t *testing.T) {
	f := newFixture()
	f.seedVoyage("V1", 10, testBase.Add(500*time.Hour), testBase.Add(2000*time.Hour), testBase.Add(2100*time.Hour))
	f.seedForwarder("F1", true)

	c1 := f.createAndConfirmBooking("V1", "F1", testBase.Add(1*time.Minute))
	c2 := f.createAndConfirmBooking("V1", "F1", testBase.Add(2*time.Minute))
	// A reservation that only paid its deposit is not on the manifest yet.
	pending, err := f.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 2, true, testBase.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("create pending booking: %v", err)
	}
	if err := f.booking.PayDeposit(pending.ID); err != nil {
		t.Fatalf("pay deposit: %v", err)
	}

	m, err := f.customs.PrepareManifest("V1")
	if err != nil {
		t.Fatalf("prepare manifest: %v", err)
	}

	if len(m.Entries) != 2 {
		t.Fatalf("manifest has %d entries, want 2 (one per confirmed booking): %+v", len(m.Entries), m.Entries)
	}
	assertNoBlankEntries(t, m)

	byBooking := map[domain.BookingID]domain.ManifestEntry{}
	for _, e := range m.Entries {
		byBooking[e.BookingID] = e
	}
	for _, want := range []*domain.Booking{c1, c2} {
		got, ok := byBooking[want.ID]
		if !ok {
			t.Fatalf("confirmed booking %s missing from the manifest: %+v", want.ID, m.Entries)
		}
		if got.ForwarderID != want.ForwarderID || got.TEU != want.TEU || got.CargoCategory != want.CargoCategory {
			t.Fatalf("manifest entry for %s = %+v, want forwarder/teu/category from the booking %+v", want.ID, got, want)
		}
	}
	if _, ok := byBooking[pending.ID]; ok {
		t.Fatalf("booking %s is not confirmed and must not appear on the manifest: %+v", pending.ID, m.Entries)
	}
}

// TestManifestIsEmptyBeforeAnyConfirmation covers a voyage that only has
// unconfirmed reservations: the manifest must come back with no lines at all.
func TestManifestIsEmptyBeforeAnyConfirmation(t *testing.T) {
	f := newFixture()
	f.seedVoyage("V1", 10, testBase.Add(500*time.Hour), testBase.Add(2000*time.Hour), testBase.Add(2100*time.Hour))
	f.seedForwarder("F1", true)

	for i := 0; i < 3; i++ {
		if _, err := f.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true,
			testBase.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatalf("create booking %d: %v", i, err)
		}
	}

	m, err := f.customs.PrepareManifest("V1")
	if err != nil {
		t.Fatalf("prepare manifest: %v", err)
	}
	if len(m.Entries) != 0 {
		t.Fatalf("manifest has %d entries, want 0 before any booking is confirmed: %+v", len(m.Entries), m.Entries)
	}
}

// TestManifestIgnoresOtherVoyages covers isolation between voyages: a confirmed
// booking on one voyage must not leak onto another voyage's manifest.
func TestManifestIgnoresOtherVoyages(t *testing.T) {
	f := newFixture()
	f.seedVoyage("V1", 10, testBase.Add(500*time.Hour), testBase.Add(2000*time.Hour), testBase.Add(2100*time.Hour))
	f.seedVoyage("V2", 10, testBase.Add(500*time.Hour), testBase.Add(2000*time.Hour), testBase.Add(2100*time.Hour))
	f.seedForwarder("F1", true)

	own := f.createAndConfirmBooking("V1", "F1", testBase.Add(1*time.Minute))
	other := f.createAndConfirmBooking("V2", "F1", testBase.Add(2*time.Minute))

	m, err := f.customs.PrepareManifest("V1")
	if err != nil {
		t.Fatalf("prepare manifest: %v", err)
	}
	if len(m.Entries) != 1 {
		t.Fatalf("V1 manifest has %d entries, want 1: %+v", len(m.Entries), m.Entries)
	}
	assertNoBlankEntries(t, m)
	if m.Entries[0].BookingID != own.ID {
		t.Fatalf("V1 manifest entry = %s, want %s", m.Entries[0].BookingID, own.ID)
	}

	m2, err := f.customs.PrepareManifest("V2")
	if err != nil {
		t.Fatalf("prepare V2 manifest: %v", err)
	}
	if len(m2.Entries) != 1 || m2.Entries[0].BookingID != other.ID {
		t.Fatalf("V2 manifest = %+v, want exactly the booking %s", m2.Entries, other.ID)
	}
	assertNoBlankEntries(t, m2)
}
