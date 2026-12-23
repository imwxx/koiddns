package dns

import (
	"fmt"
	"log"

	"github.com/imwxx/koiddns/config"
)

// RemoteRecord is a DNS record as returned by the provider API.
type RemoteRecord struct {
	RecordId string
	Value    string
}

// Provider syncs a single DNS record with a cloud DNS API.
type Provider interface {
	Name() string
	FindRecord(subDomain, primaryDomain, recordType, line string) (*RemoteRecord, error)
	AddRecord(subDomain, primaryDomain, recordType, line, priority, value string) (recordID string, err error)
	UpdateRecord(recordID, subDomain, primaryDomain, recordType, line, priority, value string) error
}

// NewProvider builds a Provider for the given vendor config.
func NewProvider(c config.ProviderConfig) (Provider, error) {
	switch c.VendorName() {
	case "aliyun":
		return newAliyunProvider(c)
	case "tencent":
		return newTencentProvider(c)
	default:
		return nil, fmt.Errorf("unsupported provider %q", c.VendorName())
	}
}

// needsUpdate reports whether the remote/cached value differs from desired.
// Unknown remote value (empty) always triggers an update so cold start cannot skip.
func needsUpdate(existingValue, desired string) bool {
	return existingValue != desired
}

// SyncRecord ensures the provider record matches value, using cache to skip no-ops.
func SyncRecord(p Provider, domain config.DomainConfig, value string) error {
	cacheKey := generateCacheKey(domain.Provider, domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line)

	recordID := domain.RecordId
	existingValue := ""

	if cached, ok := GetRecord(cacheKey); ok && cached != nil {
		if recordID == "" {
			recordID = cached.RecordId
		}
		existingValue = cached.RecordValue
	}

	if recordID == "" || existingValue == "" {
		remote, err := p.FindRecord(domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line)
		if err != nil {
			return err
		}
		if remote != nil {
			recordID = remote.RecordId
			existingValue = remote.Value
			SetRecord(cacheKey, recordID, existingValue)
		}
	}

	if recordID == "" {
		id, err := p.AddRecord(domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line, domain.Priority, value)
		if err != nil {
			return err
		}
		SetRecord(cacheKey, id, value)
		log.Printf("Added %s DNS record %s.%s (%s/%s) value %s",
			p.Name(), domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line, value)
		return nil
	}

	if !needsUpdate(existingValue, value) {
		log.Printf("%s DNS record %s.%s (%s/%s) value %s, skip update",
			p.Name(), domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line, value)
		SetRecord(cacheKey, recordID, value)
		return nil
	}

	if err := p.UpdateRecord(recordID, domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line, domain.Priority, value); err != nil {
		return err
	}
	SetRecord(cacheKey, recordID, value)
	log.Printf("Updated %s DNS record %s.%s (%s/%s) to %s",
		p.Name(), domain.SubDomain, domain.PrimaryDomain, domain.RecordType, domain.Line, value)
	return nil
}
