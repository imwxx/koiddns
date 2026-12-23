package dns

import (
	"fmt"
	"strconv"

	"github.com/imwxx/koiddns/config"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	dnspod "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dnspod/v20210323"
)

type tencentProvider struct {
	client *dnspod.Client
}

func newTencentProvider(c config.ProviderConfig) (Provider, error) {
	credential := common.NewCredential(c.SecretId, c.SecretKey)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "dnspod.tencentcloudapi.com"
	client, err := dnspod.NewClient(credential, "", cpf)
	if err != nil {
		return nil, fmt.Errorf("create tencent dnspod client: %w", err)
	}
	return &tencentProvider{client: client}, nil
}

func (p *tencentProvider) Name() string { return "tencent" }

func (p *tencentProvider) FindRecord(subDomain, primaryDomain, recordType, line string) (*RemoteRecord, error) {
	request := dnspod.NewDescribeRecordListRequest()
	request.Domain = common.StringPtr(primaryDomain)
	request.Subdomain = common.StringPtr(subDomain)
	request.RecordType = common.StringPtr(recordType)
	request.RecordLine = common.StringPtr(line)

	response, err := p.client.DescribeRecordList(request)
	if err != nil {
		return nil, fmt.Errorf("describe record list: %w", err)
	}

	for _, record := range response.Response.RecordList {
		if record.Name != nil && *record.Name == subDomain && record.RecordId != nil {
			val := ""
			if record.Value != nil {
				val = *record.Value
			}
			return &RemoteRecord{
				RecordId: strconv.FormatUint(*record.RecordId, 10),
				Value:    val,
			}, nil
		}
	}
	return nil, nil
}

func (p *tencentProvider) UpdateRecord(recordID, subDomain, primaryDomain, recordType, line, priority, value string) error {
	recordIdUint64, err := strconv.ParseUint(recordID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid recordId %q: %w", recordID, err)
	}

	request := dnspod.NewModifyRecordRequest()
	request.RecordId = common.Uint64Ptr(recordIdUint64)
	request.Domain = common.StringPtr(primaryDomain)
	request.SubDomain = common.StringPtr(subDomain)
	request.RecordType = common.StringPtr(recordType)
	request.RecordLine = common.StringPtr(line)
	request.Value = common.StringPtr(value)
	if priority != "" {
		prio, err := strconv.ParseUint(priority, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid priority %q: %w", priority, err)
		}
		request.Weight = common.Uint64Ptr(prio)
	}

	_, err = p.client.ModifyRecord(request)
	if err != nil {
		return fmt.Errorf("modify record: %w", err)
	}
	return nil
}

func (p *tencentProvider) AddRecord(subDomain, primaryDomain, recordType, line, priority, value string) (string, error) {
	request := dnspod.NewCreateRecordRequest()
	request.SubDomain = common.StringPtr(subDomain)
	request.Domain = common.StringPtr(primaryDomain)
	request.RecordType = common.StringPtr(recordType)
	request.RecordLine = common.StringPtr(line)
	request.Value = common.StringPtr(value)
	if priority != "" {
		prio, err := strconv.ParseUint(priority, 10, 64)
		if err != nil {
			return "", fmt.Errorf("invalid priority %q: %w", priority, err)
		}
		request.Weight = common.Uint64Ptr(prio)
	}

	resp, err := p.client.CreateRecord(request)
	if err != nil {
		return "", fmt.Errorf("create record: %w", err)
	}
	if resp.Response == nil || resp.Response.RecordId == nil {
		return "", fmt.Errorf("create record: empty record id in response")
	}
	return strconv.FormatUint(*resp.Response.RecordId, 10), nil
}
