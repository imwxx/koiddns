package dns

import "testing"

func TestSyncRecordIPChangeTriggersUpdate(t *testing.T) {
	ClearCache()
	p := &fakeProvider{
		name: "fake",
		remote: &RemoteRecord{
			RecordId: "rid-1",
			Value:    "1.1.1.1",
		},
	}
	domain := domainFixture()

	if err := SyncRecord(p, domain, "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	if p.updates != 0 {
		t.Fatalf("same value should skip, updates=%d", p.updates)
	}

	if err := SyncRecord(p, domain, "2.2.2.2"); err != nil {
		t.Fatal(err)
	}
	if p.updates != 1 {
		t.Fatalf("IP change should update once, updates=%d", p.updates)
	}
}

func TestSyncRecordMultiLineIsolation(t *testing.T) {
	ClearCache()
	p := &fakeProvider{name: "fake", addID: "new"}

	d1 := domainFixture()
	d1.Line = "default"
	d2 := domainFixture()
	d2.Line = "telecom"

	if err := SyncRecord(p, d1, "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	if err := SyncRecord(p, d2, "5.6.7.8"); err != nil {
		t.Fatal(err)
	}
	if p.adds != 2 {
		t.Fatalf("each line should add independently, adds=%d", p.adds)
	}

	key1 := generateCacheKey(d1.Provider, "www", "example.com", "A", "default")
	key2 := generateCacheKey(d2.Provider, "www", "example.com", "A", "telecom")
	c1, ok1 := GetRecord(key1)
	c2, ok2 := GetRecord(key2)
	if !ok1 || !ok2 {
		t.Fatal("both cache entries required")
	}
	if c1.RecordValue != "1.2.3.4" || c2.RecordValue != "5.6.7.8" {
		t.Fatalf("cache values mixed: %q vs %q", c1.RecordValue, c2.RecordValue)
	}
}

func TestSyncRecordConfiguredRecordIDColdStart(t *testing.T) {
	ClearCache()
	p := &fakeProvider{
		name: "fake",
		remote: &RemoteRecord{
			RecordId: "cfg-id",
			Value:    "9.9.9.9",
		},
	}
	domain := domainFixture()
	domain.RecordId = "cfg-id"

	if err := SyncRecord(p, domain, "8.8.8.8"); err != nil {
		t.Fatal(err)
	}
	if p.updates != 1 {
		t.Fatalf("configured id with different remote value must update, updates=%d", p.updates)
	}
	if p.adds != 0 {
		t.Fatalf("should not add, adds=%d", p.adds)
	}
}

func TestSyncRecordFindErrorPropagates(t *testing.T) {
	ClearCache()
	p := &fakeProvider{name: "fake", findErr: errFindBoom}
	if err := SyncRecord(p, domainFixture(), "1.2.3.4"); err == nil {
		t.Fatal("expected find error")
	}
}
