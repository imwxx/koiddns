package dns

import (
	"fmt"
	"strconv"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/alidns"
	"github.com/imwxx/koiddns/config"
)

type aliyunProvider struct {
	client *alidns.Client
}

func newAliyunProvider(c config.ProviderConfig) (Provider, error) {
	client, err := alidns.NewClientWithAccessKey("cn-hangzhou", c.AccessKeyId, c.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("create aliyun client: %w", err)
	}
	return &aliyunProvider{client: client}, nil
}

func (p *aliyunProvider) Name() string { return "aliyun" }

func (p *aliyunProvider) FindRecord(subDomain, primaryDomain, recordType, line string) (*RemoteRecord, error) {
	request := alidns.CreateDescribeDomainRecordsRequest()
	request.DomainName = primaryDomain
	request.RRKeyWord = subDomain
	request.Type = recordType
	request.Line = line

	response, err := p.client.DescribeDomainRecords(request)
	if err != nil {
		return nil, fmt.Errorf("describe domain records: %w", err)
	}

	for _, record := range response.DomainRecords.Record {
		if record.RR == subDomain {
			return &RemoteRecord{RecordId: record.RecordId, Value: record.Value}, nil
		}
	}
	return nil, nil
}

func (p *aliyunProvider) UpdateRecord(recordID, subDomain, primaryDomain, recordType, line, priority, value string) error {
	request := alidns.CreateUpdateDomainRecordRequest()
	request.Scheme = "https"
	request.RecordId = recordID
	request.RR = subDomain
	request.Type = recordType
	request.Value = value
	request.Line = line
	if priority != "" {
		prio, err := strconv.Atoi(priority)
		if err != nil {
			return fmt.Errorf("invalid priority %q: %w", priority, err)
		}
		request.Priority = requests.NewInteger(prio)
	}

	_, err := p.client.UpdateDomainRecord(request)
	if err != nil {
		return fmt.Errorf("update domain record: %w", err)
	}
	return nil
}

func (p *aliyunProvider) AddRecord(subDomain, primaryDomain, recordType, line, priority, value string) (string, error) {
	request := alidns.CreateAddDomainRecordRequest()
	request.DomainName = primaryDomain
	request.RR = subDomain
	request.Type = recordType
	request.Value = value
	request.Line = line
	if priority != "" {
		prio, err := strconv.Atoi(priority)
		if err != nil {
			return "", fmt.Errorf("invalid priority %q: %w", priority, err)
		}
		request.Priority = requests.NewInteger(prio)
	}

	response, err := p.client.AddDomainRecord(request)
	if err != nil {
		return "", fmt.Errorf("add domain record: %w", err)
	}
	return response.RecordId, nil
}
