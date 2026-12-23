package dns

import (
	"errors"
	"testing"

	"github.com/imwxx/koiddns/config"
)

func TestNeedsUpdate(t *testing.T) {
	tests := []struct {
		existing, desired string
		want              bool
	}{
		{"", "1.2.3.4", true},
		{"1.2.3.4", "1.2.3.4", false},
		{"1.2.3.4", "5.6.7.8", true},
		{"", "", false},
	}
	for _, tt := range tests {
		if got := needsUpdate(tt.existing, tt.desired); got != tt.want {
			t.Errorf("needsUpdate(%q, %q) = %v, want %v", tt.existing, tt.desired, got, tt.want)
		}
	}
}

func TestGenerateCacheKeyIncludesLine(t *testing.T) {
	a := generateCacheKey("aliyun", "www", "example.com", "A", "default")
	b := generateCacheKey("aliyun", "www", "example.com", "A", "telecom")
	if a == b {
		t.Fatalf("cache keys for different lines must differ: %q", a)
	}
	if a != "aliyun:www:example.com:A:default" {
		t.Fatalf("unexpected key: %q", a)
	}
}

func TestSyncRecordColdStartUpdates(t *testing.T) {
	ClearCache()
	p := &fakeProvider{
		name: "fake",
		remote: &RemoteRecord{
			RecordId: "rid-1",
			Value:    "9.9.9.9",
		},
	}
	domain := domainFixture()
	if err := SyncRecord(p, domain, "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	if p.updates != 1 {
		t.Fatalf("cold start should update once, got %d", p.updates)
	}
	if p.adds != 0 {
		t.Fatalf("should not add when remote exists, adds=%d", p.adds)
	}

	if err := SyncRecord(p, domain, "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	if p.updates != 1 {
		t.Fatalf("same IP should skip update, updates=%d", p.updates)
	}
}

func TestSyncRecordAddWhenMissing(t *testing.T) {
	ClearCache()
	p := &fakeProvider{name: "fake", addID: "new-1"}
	if err := SyncRecord(p, domainFixture(), "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
	if p.adds != 1 || p.updates != 0 {
		t.Fatalf("adds=%d updates=%d", p.adds, p.updates)
	}
}

type fakeProvider struct {
	name    string
	remote  *RemoteRecord
	addID   string
	adds    int
	updates int
	findErr error
}

func (f *fakeProvider) Name() string { return f.name }

func (f *fakeProvider) FindRecord(subDomain, primaryDomain, recordType, line string) (*RemoteRecord, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.remote, nil
}

func (f *fakeProvider) AddRecord(subDomain, primaryDomain, recordType, line, priority, value string) (string, error) {
	f.adds++
	return f.addID, nil
}

func (f *fakeProvider) UpdateRecord(recordID, subDomain, primaryDomain, recordType, line, priority, value string) error {
	f.updates++
	if f.remote != nil {
		f.remote.Value = value
	}
	return nil
}

func domainFixture() config.DomainConfig {
	return config.DomainConfig{
		SubDomain:     "www",
		PrimaryDomain: "example.com",
		Provider:      "fake",
		RecordType:    "A",
		Line:          "default",
		Priority:      "10",
	}
}

var errFindBoom = errors.New("find boom")
