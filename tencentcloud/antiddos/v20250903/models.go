// Copyright (c) 2017-2025 Tencent. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v20250903

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go-intl-en/tencentcloud/common/json"
)

type AbnormalConnectCondition struct {
	// <p>SYN packet ratio threshold (percentage). 0 indicates that the check is disabled. If the SYN packet ratio in a connection exceeds the configured threshold, the connection is considered abnormal.</p><p>Valid range: [0, 100]</p>
	SynRatioThreshold *uint64 `json:"SynRatioThreshold,omitnil,omitempty" name:"SynRatioThreshold"`

	// <p>SYN packet ratio threshold (percentage). 0 indicates that the check is disabled. If the SYN packet ratio in a connection exceeds the configured threshold, the connection is considered abnormal.</p><p>Valid range: [0, 65535]</p>
	SynCountThreshold *uint64 `json:"SynCountThreshold,omitnil,omitempty" name:"SynCountThreshold"`

	// <p>Connection timeout (in seconds). 0 indicates that the check is disabled. If no data is received within the configured timeout period, the connection is considered abnormal.</p><p>Valid range: [0, 65535]</p>
	ConnectTimeout *uint64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>Whether to enable empty connection protection. If a large number of empty connections are associated with the same client, they are considered abnormal connections.</p><p>Valid values:</p><ul><li>on: Enable</li><li>off: Disable</li></ul>
	EmptyConnection *string `json:"EmptyConnection,omitnil,omitempty" name:"EmptyConnection"`
}

type AbnormalConnectionLimit struct {
	// <p>Limit on the number of abnormal connections, which limits the number of abnormal connections from a single source IP at the same time. 0 indicates that the limit is disabled. Value range: 0-4294967295.</p><p>Valid range: [0, 4294967295]</p>
	AbnormalConnectThreshold *uint64 `json:"AbnormalConnectThreshold,omitnil,omitempty" name:"AbnormalConnectThreshold"`

	// <p>Conditions for determining abnormal connections. If any condition is met, it is counted as one abnormal connection.</p>
	AbnormalConnectCondition *AbnormalConnectCondition `json:"AbnormalConnectCondition,omitnil,omitempty" name:"AbnormalConnectCondition"`
}

type ConnectionProtectionConfig struct {
	// <p>Limit on the number of new connections per second from a source IP. 0 indicates no limit (disabled), and a value greater than 0 enables the limit. New connections are limited after the threshold is reached.</p><p>Value range: [0, 4294967295]</p>
	SourceIPNewConnectionLimit *uint64 `json:"SourceIPNewConnectionLimit,omitnil,omitempty" name:"SourceIPNewConnectionLimit"`

	// <p>Limit on the number of concurrent connections from a source IP. 0 indicates no limit (disabled), and a value greater than 0 enables the limit. New connections are limited after the threshold is reached.</p><p>Value range: [0, 4294967295]</p>
	SourceIPConcurrentConnectionLimit *uint64 `json:"SourceIPConcurrentConnectionLimit,omitnil,omitempty" name:"SourceIPConcurrentConnectionLimit"`

	// <p>Limit on the number of new connections per second to a destination IP. 0 indicates no limit (disabled), and a value greater than 0 enables the limit. New connections are limited after the threshold is reached.</p><p>Value range: [0, 4294967295]</p>
	DestinationIPNewConnectionLimit *uint64 `json:"DestinationIPNewConnectionLimit,omitnil,omitempty" name:"DestinationIPNewConnectionLimit"`

	// <p>Limit on the number of concurrent connections to a destination IP. 0 indicates no limit (disabled), and a value greater than 0 enables the limit. New connections are limited after the threshold is reached.</p><p>Value range: [0, 4294967295]</p>
	DestinationIPConcurrentConnectionLimit *uint64 `json:"DestinationIPConcurrentConnectionLimit,omitnil,omitempty" name:"DestinationIPConcurrentConnectionLimit"`

	// <p>Limit on abnormal connections from a source IP.</p>
	AbnormalConnectionLimit *AbnormalConnectionLimit `json:"AbnormalConnectionLimit,omitnil,omitempty" name:"AbnormalConnectionLimit"`
}

// Predefined struct for user
type CreateProtectionRequestParams struct {
	// <p>Protection instance name.</p><p>Input limit: The protection instance name can contain up to 60 characters and must be unique under the same root account.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Protection level of the protection instance.</p><p>Valid values:</p><ul><li>advanced: Advanced protection;</li><li>ultimate: Ultimate protection, available only when the current root account has subscribed to any protection capacity add-on.</li></ul><p>Available protection levels vary by subscription plan, and the types of protected resources and protection capacity that can be connected also vary accordingly. For details, see <a href="https://www.tencentcloud.com/document/product/297/137986?from_cn_redirect=1">DDoS Protection Capacity Description</a>.</p>
	ProtectionLevel *string `json:"ProtectionLevel,omitnil,omitempty" name:"ProtectionLevel"`

	// <p>Tag. It is used for permission control and cost allocation of protection instances.<p>You need to first create the corresponding tag in the <a href="https://console.tencentcloud.com/tag/taglist">Tag Console</a> before you can pass in the tag key and tag value here.</p></p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type CreateProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>Protection instance name.</p><p>Input limit: The protection instance name can contain up to 60 characters and must be unique under the same root account.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Protection level of the protection instance.</p><p>Valid values:</p><ul><li>advanced: Advanced protection;</li><li>ultimate: Ultimate protection, available only when the current root account has subscribed to any protection capacity add-on.</li></ul><p>Available protection levels vary by subscription plan, and the types of protected resources and protection capacity that can be connected also vary accordingly. For details, see <a href="https://www.tencentcloud.com/document/product/297/137986?from_cn_redirect=1">DDoS Protection Capacity Description</a>.</p>
	ProtectionLevel *string `json:"ProtectionLevel,omitnil,omitempty" name:"ProtectionLevel"`

	// <p>Tag. It is used for permission control and cost allocation of protection instances.<p>You need to first create the corresponding tag in the <a href="https://console.tencentcloud.com/tag/taglist">Tag Console</a> before you can pass in the tag key and tag value here.</p></p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`
}

func (r *CreateProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "ProtectionLevel")
	delete(f, "Tags")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateProtectionResponseParams struct {
	// <p>Protection instance ID.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateProtectionResponse struct {
	*tchttp.BaseResponse
	Response *CreateProtectionResponseParams `json:"Response"`
}

func (r *CreateProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DDoSBlockRecord struct {
	// <p>Blocked resources, public IP address, for example:</p><ul><li>Public IP address: 117.175.94.231.</li></ul>
	Resource *string `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>The time when it was blocked.</p>
	BlockTime *string `json:"BlockTime,omitnil,omitempty" name:"BlockTime"`

	// <p>Blocking and unblocking status.</p><p>Enumeration value:</p><ul><li>Blocked: Blocked;</li><li>Unblocking: Unblocking;</li><li>Unblocked: Unblocked.</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type DDoSUnblockQuota struct {
	// <p>Total quota of the number of unblocking times.</p>
	TotalQuota *uint64 `json:"TotalQuota,omitnil,omitempty" name:"TotalQuota"`

	// <p>Total quota used.</p>
	UsedQuota *uint64 `json:"UsedQuota,omitnil,omitempty" name:"UsedQuota"`

	// <p>Start time when the quota takes effect.</p>
	QuotaStartTime *string `json:"QuotaStartTime,omitnil,omitempty" name:"QuotaStartTime"`

	// <p>End time when the quota takes effect.</p>
	QuotaEndTime *string `json:"QuotaEndTime,omitnil,omitempty" name:"QuotaEndTime"`
}

type DefaultProtectionConfig struct {
	// <p>DDoS protection sensitivity level configuration, which determines the sensitivity of the cleansing policy.</p><p>Valid values:</p><ul><li>high: High sensitivity. The cleansing policy is relatively strict. It is recommended when attack traffic passes through in normal mode.</li><li>medium: Medium sensitivity (default). The cleansing policy is suitable for most services and can effectively protect against common attacks.</li><li>low: Low sensitivity. The cleansing policy is relatively loose and only protects against attack packets with clear attack characteristics.</li></ul><p>For details, see <a href="https://www.tencentcloud.com/document/product/297/139103?from_cn_redirect=1">Protection Policies for Each Protection Sensitivity Level</a>.</p>
	SensitivityLevel *string `json:"SensitivityLevel,omitnil,omitempty" name:"SensitivityLevel"`
}

// Predefined struct for user
type DeleteProtectionRequestParams struct {
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

type DeleteProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

func (r *DeleteProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteProtectionResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteProtectionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteProtectionResponseParams `json:"Response"`
}

func (r *DeleteProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSBlockRecordsRequestParams struct {
	// <p>Start time of the query. Support up to data query for the past one year.</p><p>Parameter format: 2026-02-04T11:30:00+08:00.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time of query. The query time range (EndTime - StartTime) must be less than or equal to 31 days.</p><p>Parameter format: 2026-03-04T11:30:00+08:00.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Filter criteria. The maximum number of Filters.Values is 20. If this parameter is left empty, return the current list of resources blocked under the appid. Detailed filter criteria:</p><ul><li> Resource: Filter by blocked IP or six-segment resource format;</li><li> Status: Filter by blocked resource status.</li></ul><p>When Filters.Name value is Status, Filters.Values valid values:</p><ul><li>Blocked: blocked;</li><li>Unblocking: unblocking;</li><li>Unblocked: unblocked.</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Paginated query limit count. Maximum value: 100.</p><p>Default value: 20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Paginated query offset.</p><p>Default value: 0.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeDDoSBlockRecordsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Start time of the query. Support up to data query for the past one year.</p><p>Parameter format: 2026-02-04T11:30:00+08:00.</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>End time of query. The query time range (EndTime - StartTime) must be less than or equal to 31 days.</p><p>Parameter format: 2026-03-04T11:30:00+08:00.</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>Filter criteria. The maximum number of Filters.Values is 20. If this parameter is left empty, return the current list of resources blocked under the appid. Detailed filter criteria:</p><ul><li> Resource: Filter by blocked IP or six-segment resource format;</li><li> Status: Filter by blocked resource status.</li></ul><p>When Filters.Name value is Status, Filters.Values valid values:</p><ul><li>Blocked: blocked;</li><li>Unblocking: unblocking;</li><li>Unblocked: unblocked.</li></ul>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Paginated query limit count. Maximum value: 100.</p><p>Default value: 20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Paginated query offset.</p><p>Default value: 0.</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeDDoSBlockRecordsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSBlockRecordsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDDoSBlockRecordsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSBlockRecordsResponseParams struct {
	// <p>Total number of block and unblock records.</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Unblock record.</p>
	BlockRecords []*DDoSBlockRecord `json:"BlockRecords,omitnil,omitempty" name:"BlockRecords"`

	// <p>Quota information of the number of unblocking times.</p>
	UnblockQuotaInfo *DDoSUnblockQuota `json:"UnblockQuotaInfo,omitnil,omitempty" name:"UnblockQuotaInfo"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDDoSBlockRecordsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDDoSBlockRecordsResponseParams `json:"Response"`
}

func (r *DescribeDDoSBlockRecordsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSBlockRecordsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSProtectionPolicyRequestParams struct {
	// <p>Protection instance ID.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

type DescribeDDoSProtectionPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Protection instance ID.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

func (r *DescribeDDoSProtectionPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSProtectionPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeDDoSProtectionPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeDDoSProtectionPolicyResponseParams struct {
	// <p>DDoS protection policy.</p>
	ProtectionPolicy *ProtectionPolicy `json:"ProtectionPolicy,omitnil,omitempty" name:"ProtectionPolicy"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeDDoSProtectionPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeDDoSProtectionPolicyResponseParams `json:"Response"`
}

func (r *DescribeDDoSProtectionPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeDDoSProtectionPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionResourcesRequestParams struct {
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Pagination query offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of results returned by pagination query. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter conditions.<p>The maximum number of elements in the <code>Filters</code> array is 20. If this parameter is not specified, all protected resources under the protection instance are returned.</p><p>Supported filter fields:</p><ul><li><code>ResourceType</code>: Filters by protected resource type. Valid values:<ul><li><code>cvm</code>: CVM instance.</li><li><code>lighthouse</code>: Lighthouse instance.</li><li><code>clb</code>: CLB instance.</li><li><code>eip</code>: EIP.</li><li><code>waf</code>: WAF instance.</li><li><code>teo_l7_domain</code>: EdgeOne domain.</li><li><code>teo_l4_proxy</code>: EdgeOne L4 proxy.</li></ul></li></ul></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeProtectionResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Pagination query offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of results returned by pagination query. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>Filter conditions.<p>The maximum number of elements in the <code>Filters</code> array is 20. If this parameter is not specified, all protected resources under the protection instance are returned.</p><p>Supported filter fields:</p><ul><li><code>ResourceType</code>: Filters by protected resource type. Valid values:<ul><li><code>cvm</code>: CVM instance.</li><li><code>lighthouse</code>: Lighthouse instance.</li><li><code>clb</code>: CLB instance.</li><li><code>eip</code>: EIP.</li><li><code>waf</code>: WAF instance.</li><li><code>teo_l7_domain</code>: EdgeOne domain.</li><li><code>teo_l4_proxy</code>: EdgeOne L4 proxy.</li></ul></li></ul></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeProtectionResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectionResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionResourcesResponseParams struct {
	// <p>Total number of protected resources that meet the conditions.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>List of detailed protected resource information.</p>
	ResourceInfos []*ResourceInfo `json:"ResourceInfos,omitnil,omitempty" name:"ResourceInfos"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectionResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectionResourcesResponseParams `json:"Response"`
}

func (r *DescribeProtectionResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionsRequestParams struct {
	// <p>Filter conditions.<p>The maximum number of elements in the <code>Filters</code> array is 20. If this parameter is not specified, all protection instances that the current account has permission to access are returned.</p><p>Supported filter fields:</p><ul><li><code>Name</code>: Filter by protection instance name.</li><li><code>ProtectionId</code>: Filter by protection instance ID.</li><li><code>ProtectionLevel</code>: Filter by protection instance level. Valid values: <ul><li><code>advanced</code>: Advanced protection.</li><li><code>ultimate</code>: Ultimate protection.</li></ul></li><li><code>Status</code>: Filter by protection instance status. Valid values: <ul><li><code>protecting</code>: Protecting.</li><li><code>processing</code>: Changing.</li><li><code>disabling</code>: Isolating or deleting.</li><li><code>disabled</code>: Isolated.</li></ul></li><li><code>TagKey</code>: Filter by tag key.</li><li><code>TagValue</code>: Filter by tag value.</li></ul><p>Filter field names supported for fuzzy query include <code>Name</code>, <code>ProtectionId</code>, <code>ProtectionLevel</code>, <code>Status</code>, <code>TagKey</code>, and <code>TagValue</code>.</p></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Pagination query offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of results per page for pagination query. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeProtectionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Filter conditions.<p>The maximum number of elements in the <code>Filters</code> array is 20. If this parameter is not specified, all protection instances that the current account has permission to access are returned.</p><p>Supported filter fields:</p><ul><li><code>Name</code>: Filter by protection instance name.</li><li><code>ProtectionId</code>: Filter by protection instance ID.</li><li><code>ProtectionLevel</code>: Filter by protection instance level. Valid values: <ul><li><code>advanced</code>: Advanced protection.</li><li><code>ultimate</code>: Ultimate protection.</li></ul></li><li><code>Status</code>: Filter by protection instance status. Valid values: <ul><li><code>protecting</code>: Protecting.</li><li><code>processing</code>: Changing.</li><li><code>disabling</code>: Isolating or deleting.</li><li><code>disabled</code>: Isolated.</li></ul></li><li><code>TagKey</code>: Filter by tag key.</li><li><code>TagValue</code>: Filter by tag value.</li></ul><p>Filter field names supported for fuzzy query include <code>Name</code>, <code>ProtectionId</code>, <code>ProtectionLevel</code>, <code>Status</code>, <code>TagKey</code>, and <code>TagValue</code>.</p></p>
	Filters []*ProtectionFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>Pagination query offset. Default value: 0.</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Maximum number of results per page for pagination query. Default value: 20. Maximum value: 100.</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeProtectionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeProtectionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeProtectionsResponseParams struct {
	// <p>Number of protection instances that meet the conditions.</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>Detailed information list of protection instances.</p>
	Protections []*ProtectionInfo `json:"Protections,omitnil,omitempty" name:"Protections"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeProtectionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeProtectionsResponseParams `json:"Response"`
}

func (r *DescribeProtectionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeProtectionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceProtectionsRequestParams struct {
	// <p>Protected resource, which must be in the six-segment resource format. The specific formats are as follows:<ul><li>CVM: <code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>Lighthouse: <code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>CLB: <code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>EIP: <code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>WAF: <code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne domain: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne L4 proxy: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>For valid values, see <a href="https://www.tencentcloud.com/document/product/598/67350?from_cn_redirect=1">CAM-enabled APIs</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type DescribeResourceProtectionsRequest struct {
	*tchttp.BaseRequest
	
	// <p>Protected resource, which must be in the six-segment resource format. The specific formats are as follows:<ul><li>CVM: <code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>Lighthouse: <code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>CLB: <code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>EIP: <code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>WAF: <code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne domain: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne L4 proxy: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>For valid values, see <a href="https://www.tencentcloud.com/document/product/598/67350?from_cn_redirect=1">CAM-enabled APIs</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

func (r *DescribeResourceProtectionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceProtectionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Resources")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeResourceProtectionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeResourceProtectionsResponseParams struct {
	// <p>List of protection instances corresponding to the protected resource. If the resource is not bound to any protection instance, an empty array is returned.</p>
	ResourceProtections []*ResourceProtection `json:"ResourceProtections,omitnil,omitempty" name:"ResourceProtections"`

	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeResourceProtectionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeResourceProtectionsResponseParams `json:"Response"`
}

func (r *DescribeResourceProtectionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeResourceProtectionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type Filter struct {
	// <p>Fields to be filtered. Check corresponding API for specific available values.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Field's filter value.</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type GeoBlockingConfig struct {
	// <p>List of regions to block. Two-letter codes compliant with the <a href="https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2"> ISO 3166-1 alpha-2 </a> standard are used.</p>
	GeoCode []*string `json:"GeoCode,omitnil,omitempty" name:"GeoCode"`
}

type IPACLRule struct {
	// <p>Action.</p><p>Valid values:</p><ul><li>drop: blocklist (block).</li><li>allow: allowlist (allow).</li></ul>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>IP list.</p><p>Format: IPv4, IPv6, and CIDR formats are supported.</p>
	IPs []*string `json:"IPs,omitnil,omitempty" name:"IPs"`
}

type IPACLRules struct {
	// <p>List of IP allowlist and blocklist rules.</p>
	Rules []*IPACLRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

// Predefined struct for user
type ModifyDDoSProtectionPolicyRequestParams struct {
	// <p>Protected instance ID.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Protection policy.</p><p>Partial modification is supported: For each sub-policy under <code>ProtectionPolicy</code>, sub-policies not passed in the input parameters remain unchanged.</p>
	ProtectionPolicy *ProtectionPolicy `json:"ProtectionPolicy,omitnil,omitempty" name:"ProtectionPolicy"`
}

type ModifyDDoSProtectionPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>Protected instance ID.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Protection policy.</p><p>Partial modification is supported: For each sub-policy under <code>ProtectionPolicy</code>, sub-policies not passed in the input parameters remain unchanged.</p>
	ProtectionPolicy *ProtectionPolicy `json:"ProtectionPolicy,omitnil,omitempty" name:"ProtectionPolicy"`
}

func (r *ModifyDDoSProtectionPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDDoSProtectionPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "ProtectionPolicy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyDDoSProtectionPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyDDoSProtectionPolicyResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyDDoSProtectionPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyDDoSProtectionPolicyResponseParams `json:"Response"`
}

func (r *ModifyDDoSProtectionPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyDDoSProtectionPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionRequestParams struct {
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Name of the protection instance.</p><p>Input limit: The name can contain up to 60 characters and must be unique under the same root account.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyProtectionRequest struct {
	*tchttp.BaseRequest
	
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Name of the protection instance.</p><p>Input limit: The name can contain up to 60 characters and must be unique under the same root account.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *ModifyProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionResourceRequestParams struct {
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Operation type.</p><p>Valid values:</p><ul><li>APPEND: Adds new protected resources to the protection instance.</li><li>UPDATE: Replaces all protected resources in the protection instance.</li><li>REMOVE: Removes specified protected resources from the protection instance.</li></ul><p>Default value: APPEND</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>Protected resources, which must be in the six-segment resource format. The specific formats are as follows:<ul><li>CVM: <code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>Lighthouse: <code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>CLB: <code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>EIP: <code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>WAF: <code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne domain: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne L4 proxy: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>For valid values, see <a href="https://www.tencentcloud.com/document/product/598/67350?from_cn_redirect=1">CAM-supported APIs</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>Conflict policy.</p><p>Valid values:</p><ul><li>REJECT: Rejects the operation if any protected resource already exists in another protection instance.</li><li>FORCE: Forcibly adds the protected resource to the current instance if it already exists in another protection instance.</li></ul><p>Default value: REJECT</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`
}

type ModifyProtectionResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Operation type.</p><p>Valid values:</p><ul><li>APPEND: Adds new protected resources to the protection instance.</li><li>UPDATE: Replaces all protected resources in the protection instance.</li><li>REMOVE: Removes specified protected resources from the protection instance.</li></ul><p>Default value: APPEND</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>Protected resources, which must be in the six-segment resource format. The specific formats are as follows:<ul><li>CVM: <code>qcs::cvm:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>Lighthouse: <code>qcs::lighthouse:${region}:uin/${uin}:instance/${InstanceId}</code></li><li>CLB: <code>qcs::clb:${region}:uin/${uin}:clb/${LoadBalancerId}</code></li><li>EIP: <code>qcs::cvm:${region}:uin/${uin}:eip/${AddressId}</code></li><li>WAF: <code>qcs::waf:${region}:uin/${uin}:waf/${InstanceId}</code></li><li>EdgeOne domain: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/Domain/${Domain}</code></li><li>EdgeOne L4 proxy: <code>qcs::teo::uin/${uin}:zone/${ZoneId}/L4Proxy/${InstanceId}</code></li></ul></p><p>For valid values, see <a href="https://www.tencentcloud.com/document/product/598/67350?from_cn_redirect=1">CAM-supported APIs</a></p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`

	// <p>Conflict policy.</p><p>Valid values:</p><ul><li>REJECT: Rejects the operation if any protected resource already exists in another protection instance.</li><li>FORCE: Forcibly adds the protected resource to the current instance if it already exists in another protection instance.</li></ul><p>Default value: REJECT</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`
}

func (r *ModifyProtectionResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ProtectionId")
	delete(f, "Mode")
	delete(f, "Resources")
	delete(f, "ConflictStrategy")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyProtectionResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionResourceResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectionResourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectionResourceResponseParams `json:"Response"`
}

func (r *ModifyProtectionResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyProtectionResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyProtectionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyProtectionResponseParams `json:"Response"`
}

func (r *ModifyProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PacketFilterCondition struct {
	// <p>Start position of packet matching.</p><p>Valid values:</p><ul><li>ip_header: Match from the IP header.</li><li>transport_header: Match from the TCP/UDP header.</li><li>payload: Match from the application-layer payload.</li></ul>
	MatchBegin *string `json:"MatchBegin,omitnil,omitempty" name:"MatchBegin"`

	// <p>Packet matching content.</p>
	Content *PacketMatchContent `json:"Content,omitnil,omitempty" name:"Content"`
}

type PacketFilterRule struct {
	// <p>Action to perform after a match.</p><p>Valid values:</p><ul><li>drop: Drop the traffic.</li><li>allow: Allow the traffic.</li><li>drop_and_block: Drop the traffic and block the source.</li><li>forward: Continue protection, that is, continue to execute the next protection sub-policy instead of other rules in feature filtering.</li></ul>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`

	// <p>Protocol type.</p><p>Valid values:</p><ul><li>tcp: TCP protocol.</li><li>udp: UDP protocol.</li><li>all: All protocols.</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Packet length range.</p>
	PacketSizeRange *SizeRange `json:"PacketSizeRange,omitnil,omitempty" name:"PacketSizeRange"`

	// <p>Source port range.</p>
	SourcePortRange *PortRange `json:"SourcePortRange,omitnil,omitempty" name:"SourcePortRange"`

	// <p>Destination port range.</p>
	DestinationPortRange *PortRange `json:"DestinationPortRange,omitnil,omitempty" name:"DestinationPortRange"`

	// <p>List of packet matching conditions.</p>
	PacketFilterConditions []*PacketFilterCondition `json:"PacketFilterConditions,omitnil,omitempty" name:"PacketFilterConditions"`
}

type PacketFilterRules struct {
	// <p>List of feature filtering rules.</p>
	Rules []*PacketFilterRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type PacketMatchContent struct {
	// <p>Format type of the match Value.</p><p>Valid values:</p><ul><li>string: Plaintext string.</li><li>hex: Hexadecimal string.</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Match value. When Type=string, it is a plaintext string, for example, <code>GET /index</code>; When Type=hex, it is a hexadecimal string, for example, <code>0x7e2f68656c6c6f</code>.</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>Match start offset, calculated from the match start position (MatchBegin).</p><p>Value range: [0, 1500]</p><p>Unit: byte</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>Inspection depth, that is, the maximum number of bytes to inspect starting from Offset.</p><p>Value range: [0, 1500]</p><p>Unit: byte</p>
	Depth *uint64 `json:"Depth,omitnil,omitempty" name:"Depth"`
}

type PortACLRule struct {
	// <p>Source port range.</p>
	SourcePortRange *PortRange `json:"SourcePortRange,omitnil,omitempty" name:"SourcePortRange"`

	// <p>Destination port range.</p>
	DestinationPortRange *PortRange `json:"DestinationPortRange,omitnil,omitempty" name:"DestinationPortRange"`

	// <p>Protocol type.</p><p>Valid values:</p><ul><li>all: All protocols.</li><li>tcp: TCP protocol.</li><li>udp: UDP protocol.</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>Action.</p><p>Valid values:</p><ul><li>drop: Drop.</li><li>allow: Allow.</li><li>forward: Continue protection, that is, continue to execute the next protection sub-policy module instead of other rules in port filtering.</li></ul>
	Action *string `json:"Action,omitnil,omitempty" name:"Action"`
}

type PortACLRules struct {
	// <p>List of port filtering rules.</p>
	Rules []*PortACLRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type PortRange struct {
	// <p>Start port.</p><p>Value range: [1, 65535]</p><p>When it is the same as <code>ToPort</code>, it indicates a single port.</p>
	FromPort *uint64 `json:"FromPort,omitnil,omitempty" name:"FromPort"`

	// <p>End port.</p><p>Value range: [1, 65535]</p>
	ToPort *uint64 `json:"ToPort,omitnil,omitempty" name:"ToPort"`
}

type ProtectionFilter struct {
	// <p>Name of the field to filter by.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Filter value of the corresponding field.</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`

	// <p>Whether to enable fuzzy query.</p>
	Fuzzy *bool `json:"Fuzzy,omitnil,omitempty" name:"Fuzzy"`
}

type ProtectionInfo struct {
	// <p>ID of the protection instance.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`

	// <p>Name of the protection instance.</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Protection level of the protection instance.</p><p>Valid values:</p><ul><li>advanced: Advanced protection;</li><li>ultimate: Ultimate protection.</li></ul>
	ProtectionLevel *string `json:"ProtectionLevel,omitnil,omitempty" name:"ProtectionLevel"`

	// <p>Status of the protection instance.</p><p>Valid values:</p><ul><li>protecting: Protecting;</li><li>processing: Processing;</li><li>disabling: Disabling;</li><li>disabled: Disabled.</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>List of resource tags.</p>
	Tags []*TagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>Number of protected resources in the protection instance.</p>
	ResourceCount *int64 `json:"ResourceCount,omitnil,omitempty" name:"ResourceCount"`
}

type ProtectionPolicy struct {
	// <p>Default protection configuration.</p>
	DefaultProtection *DefaultProtectionConfig `json:"DefaultProtection,omitnil,omitempty" name:"DefaultProtection"`

	// <p>List of IP allowlist and blocklist rules.</p>
	IPACLRules *IPACLRules `json:"IPACLRules,omitnil,omitempty" name:"IPACLRules"`

	// <p>List of port filtering rules.</p>
	PortACLRules *PortACLRules `json:"PortACLRules,omitnil,omitempty" name:"PortACLRules"`

	// <p>List of rate limiting rules.</p>
	SpeedLimitRules *SpeedLimitRules `json:"SpeedLimitRules,omitnil,omitempty" name:"SpeedLimitRules"`

	// <p>List of packet feature filtering rules.</p>
	PacketFilterRules *PacketFilterRules `json:"PacketFilterRules,omitnil,omitempty" name:"PacketFilterRules"`

	// <p>Region blocking configuration.</p>
	GeoBlocking *GeoBlockingConfig `json:"GeoBlocking,omitnil,omitempty" name:"GeoBlocking"`

	// <p>Protocol blocking configuration.</p>
	ProtocolBlocking *ProtocolBlockingConfig `json:"ProtocolBlocking,omitnil,omitempty" name:"ProtocolBlocking"`

	// <p>Connection attack protection configuration.</p>
	ConnectionProtection *ConnectionProtectionConfig `json:"ConnectionProtection,omitnil,omitempty" name:"ConnectionProtection"`

	// <p>Traffic signature configuration.</p>
	TrafficSignature *TrafficSignatureConfig `json:"TrafficSignature,omitnil,omitempty" name:"TrafficSignature"`
}

type ProtocolBlockingConfig struct {
	// <p>TCP protocol blocking.</p><p>Valid values:</p><ul><li>on: Enable</li><li>off: Disable</li></ul>
	TCPProtocol *string `json:"TCPProtocol,omitnil,omitempty" name:"TCPProtocol"`

	// <p>UDP protocol blocking.</p><p>Valid values:</p><ul><li>on: Enable</li><li>off: Disable</li></ul>
	UDPProtocol *string `json:"UDPProtocol,omitnil,omitempty" name:"UDPProtocol"`

	// <p>ICMP protocol blocking.</p><p>Valid values:</p><ul><li>on: Enable</li><li>off: Disable</li></ul>
	ICMPProtocol *string `json:"ICMPProtocol,omitnil,omitempty" name:"ICMPProtocol"`

	// <p>Blocking of other protocols (protocols other than TCP/UDP/ICMP).</p><p>Valid values:</p><ul><li>on: Enable</li><li>off: Disable</li></ul>
	OtherProtocol *string `json:"OtherProtocol,omitnil,omitempty" name:"OtherProtocol"`
}

type ResourceInfo struct {
	// <p>Six-segment resource identifier of the protected resource.</p>
	Resource *string `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>Protected resource type.</p><p>Valid values:</p><ul><li>cvm: Cloud Virtual Machine</li><li>lighthouse: Lighthouse</li><li>clb: Cloud Load Balancer</li><li>eip: Elastic IP</li><li>waf: Web Application Firewall</li><li>teo_l7_domain: EdgeOne domain</li><li>teo_l4_proxy: EdgeOne L4 proxy</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>Protection status of the protected resource.</p><p>Valid values:</p><ul><li>protecting: Protection in progress</li><li>processing: Protection change in progress</li><li>disabling: Protection being disabled</li><li>disabled: Protection disabled</li><li>process_failed: Protection change failed</li><li>disabled_failed: Protection disabling failed</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>Region to which the protected resource belongs, for example, <code>ap-beijing</code>.</p><p>If the resource type is EdgeOne-related, valid values of Region are as follows:</p><ul><li>global: Global area.</li><li>mainland: Chinese mainland area.</li><li>overseas: Global area (excluding the Chinese mainland).</li></ul>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// <p>Public access address.</p><ul><li>If the resource type is a cloud asset that provides access through a public IP, the corresponding public IP is returned.</li><li>If the resource type is a cloud asset that provides access through a domain name, the corresponding domain name is returned, for example, <a href="https://www.tencentcloud.com/document/product/214/86948?from_cn_redirect=1">domain-based load balancer instances</a>.</li><li>If the resource type is an EdgeOne L4 proxy or L7 domain, this field is not returned.</li></ul>
	PublicAddresses []*string `json:"PublicAddresses,omitnil,omitempty" name:"PublicAddresses"`
}

type ResourceProtection struct {
	// <p>Six-segment resource identifier of the protected resource.</p>
	Resource *string `json:"Resource,omitnil,omitempty" name:"Resource"`

	// <p>ID of the protection instance bound to the resource.</p>
	ProtectionId *string `json:"ProtectionId,omitnil,omitempty" name:"ProtectionId"`
}

type SizeRange struct {
	// <p>Minimum value.</p><p>When it is equal to <code>Max</code>, it indicates a single value.</p>
	Min *uint64 `json:"Min,omitnil,omitempty" name:"Min"`

	// <p>Maximum value.</p>
	Max *uint64 `json:"Max,omitnil,omitempty" name:"Max"`
}

type SpeedLimitRule struct {
	// <p>IP protocol number. For valid values, see <a href="https://en.wikipedia.org/wiki/List_of_IP_protocol_numbers">List of IP protocol numbers</a>.</p><p>Format: a number in the range of 0-255. A single IP protocol number or an IP protocol number range is supported.</p><p><code>0-255</code> indicates all protocols.</p>
	IPProtocolNumbers []*string `json:"IPProtocolNumbers,omitnil,omitempty" name:"IPProtocolNumbers"`

	// <p>List of destination port ranges.</p>
	DestinationPortRanges []*PortRange `json:"DestinationPortRanges,omitnil,omitempty" name:"DestinationPortRanges"`

	// <p>Rate limiting aggregation dimension.</p><p>Valid values:</p><ul><li>destination_ip: Aggregates by destination IP.</li><li>source_destination_ip: Aggregates by source IP + destination IP.</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>Traffic bandwidth limit.</p><p>Value range: [0, 4294967295]</p><p>Unit: bps</p><p>0 indicates no limit. At least one of BandwidthLimit and PacketRateLimit must be set to a value greater than 0.</p>
	BandwidthLimit *uint64 `json:"BandwidthLimit,omitnil,omitempty" name:"BandwidthLimit"`

	// <p>Packet rate limit.</p><p>Value range: [0, 4294967295]</p><p>Unit: pps</p><p>0 indicates no limit. At least one of BandwidthLimit and PacketRateLimit must be set to a value greater than 0.</p>
	PacketRateLimit *uint64 `json:"PacketRateLimit,omitnil,omitempty" name:"PacketRateLimit"`
}

type SpeedLimitRules struct {
	// <p>List of port rate limiting rules.</p>
	Rules []*SpeedLimitRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type TagInfo struct {
	// <p>Tag key.</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>Tag value.</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TrafficSignatureConfig struct {
	// <p>Switch for traffic signature configuration.</p>
	Switch *string `json:"Switch,omitnil,omitempty" name:"Switch"`

	// <p>Traffic signature key.</p>
	TrafficSignatureKeys []*string `json:"TrafficSignatureKeys,omitnil,omitempty" name:"TrafficSignatureKeys"`

	// <p>Port range for UDP protocol verification. Multiple ports or port ranges are supported.</p>
	UdpCheckPortRanges []*PortRange `json:"UdpCheckPortRanges,omitnil,omitempty" name:"UdpCheckPortRanges"`

	// <p>Port range for TCP protocol verification. Multiple ports or port ranges are supported.</p>
	TcpCheckPortRanges []*PortRange `json:"TcpCheckPortRanges,omitnil,omitempty" name:"TcpCheckPortRanges"`

	// <p>Start offset of the signature in the packet payload for the UDP protocol. The offset ranges from 0 to 100 bytes. Default value: 0.</p>
	UdpTrafficSignatureOffset *uint64 `json:"UdpTrafficSignatureOffset,omitnil,omitempty" name:"UdpTrafficSignatureOffset"`

	// <p>Start offset of the signature in the packet payload for the TCP protocol. The offset ranges from 0 to 100 bytes. Default value: 0.</p>
	TcpTrafficSignatureOffset *int64 `json:"TcpTrafficSignatureOffset,omitnil,omitempty" name:"TcpTrafficSignatureOffset"`
}

// Predefined struct for user
type UnblockResourcesRequestParams struct {
	// <p>List of resources to apply for unblocking. Supports unblocking based on public IP. You can obtain detailed resource information of blocked resources through the DescribeDDoSBlockRecords API. Parameter example:</p><ul><li>Public IP: 117.175.94.230.</li></ul><p>Input parameter limit: Maximum list length is 10.</p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type UnblockResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>List of resources to apply for unblocking. Supports unblocking based on public IP. You can obtain detailed resource information of blocked resources through the DescribeDDoSBlockRecords API. Parameter example:</p><ul><li>Public IP: 117.175.94.230.</li></ul><p>Input parameter limit: Maximum list length is 10.</p>
	Resources []*string `json:"Resources,omitnil,omitempty" name:"Resources"`
}

func (r *UnblockResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnblockResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Resources")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnblockResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnblockResourcesResponseParams struct {
	// The unique request ID, generated by the server, will be returned for every request (if the request fails to reach the server for other reasons, the request will not obtain a RequestId). RequestId is required for locating a problem.
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnblockResourcesResponse struct {
	*tchttp.BaseResponse
	Response *UnblockResourcesResponseParams `json:"Response"`
}

func (r *UnblockResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnblockResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}